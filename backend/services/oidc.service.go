package services

import (
	"alexandrie/models"
	"alexandrie/oidc"
	"alexandrie/pkg/logger"
	"alexandrie/pkg/snowflake"
	"alexandrie/repositories"
	"alexandrie/types"
	"alexandrie/utils"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

type StateData struct {
	Expiry time.Time
	IsLink bool
	UserID types.Snowflake
}

type OIDCService interface {
	IsEnabled() bool
	GetProviders() []oidc.PublicProvider
	GenerateAuthURL(providerName, redirectURI string, linkUserID *types.Snowflake) (string, string, error)
	ExchangeCodeForUser(providerName, code, redirectURI string) (*oidc.UserInfo, error)
	LoginOrCreate(providerName string, userInfo *oidc.UserInfo, ip, userAgent string) (*models.User, *models.Session, bool, error)
	LinkProvider(userID types.Snowflake, providerName, providerUserID string) error
	UnlinkProvider(userID types.Snowflake, providerName string) error
	GetUserProviders(userID types.Snowflake) ([]*models.UserOIDCProvider, error)
	ValidateState(state string) (*StateData, error)
}

type oidcService struct {
	oidcRepo    repositories.OIDCProviderRepository
	userRepo    repositories.UserRepository
	userService UserService
	sessionRepo repositories.SessionRepository
	logRepo     repositories.LogRepository
	snowflake   *snowflake.Snowflake
	manager     *oidc.Manager
	client      *http.Client
	states      map[string]*StateData
	statesMu    sync.RWMutex
}

func NewOIDCService(
	oidcRepo repositories.OIDCProviderRepository,
	userRepo repositories.UserRepository,
	userService UserService,
	sessionRepo repositories.SessionRepository,
	logRepo repositories.LogRepository,
	snowflake *snowflake.Snowflake,
) OIDCService {
	svc := &oidcService{
		oidcRepo:    oidcRepo,
		userRepo:    userRepo,
		userService: userService,
		sessionRepo: sessionRepo,
		logRepo:     logRepo,
		snowflake:   snowflake,
		manager:     oidc.GetManager(),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		states: make(map[string]*StateData),
	}

	go svc.cleanupExpiredStates()

	return svc
}

func (s *oidcService) cleanupExpiredStates() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		s.statesMu.Lock()
		now := time.Now()
		for state, data := range s.states {
			if now.After(data.Expiry) {
				delete(s.states, state)
			}
		}
		s.statesMu.Unlock()
	}
}

func (s *oidcService) IsEnabled() bool {
	return s.manager.HasProviders()
}

func (s *oidcService) GetProviders() []oidc.PublicProvider {
	return s.manager.GetProviders()
}

func (s *oidcService) GenerateAuthURL(providerName, redirectURI string, linkUserID *types.Snowflake) (string, string, error) {
	provider, err := s.manager.GetProvider(providerName)
	if err != nil {
		return "", "", err
	}

	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		return "", "", fmt.Errorf("failed to generate state: %w", err)
	}
	state := base64.URLEncoding.EncodeToString(stateBytes)

	stateData := &StateData{
		Expiry: time.Now().Add(10 * time.Minute),
		IsLink: linkUserID != nil,
	}
	if linkUserID != nil {
		stateData.UserID = *linkUserID
	}

	s.statesMu.Lock()
	s.states[state] = stateData
	s.statesMu.Unlock()

	authURL, err := url.Parse(provider.AuthorizationEndpoint)
	if err != nil {
		return "", "", fmt.Errorf("invalid authorization endpoint: %w", err)
	}

	params := url.Values{}
	params.Set("client_id", provider.ClientID)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(provider.Scopes, " "))
	params.Set("redirect_uri", redirectURI)
	params.Set("state", state)
	// Optional: identifies the resource (relying party) the access token is issued for.
	// AD FS then puts that relying party's claims in the access token instead of the
	// defaults of urn:microsoft:userinfo.
	if provider.Resource != "" {
		params.Set("resource", provider.Resource)
	}
	authURL.RawQuery = params.Encode()

	return authURL.String(), state, nil
}

func (s *oidcService) ValidateState(state string) (*StateData, error) {
	s.statesMu.Lock()
	defer s.statesMu.Unlock()

	data, exists := s.states[state]
	if !exists {
		return nil, errors.New("invalid state")
	}

	delete(s.states, state)

	if time.Now().After(data.Expiry) {
		return nil, errors.New("state expired")
	}

	return data, nil
}

func (s *oidcService) ExchangeCodeForUser(providerName, code, redirectURI string) (*oidc.UserInfo, error) {
	provider, err := s.manager.GetProvider(providerName)
	if err != nil {
		return nil, err
	}

	tokenResp, err := s.exchangeCode(provider, code, redirectURI)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	// See resolveUserInfo: providers such as AD FS expose the profile claims in the tokens
	// they issue, not in their userinfo response.
	return s.resolveUserInfo(provider, tokenResp)
}

// The two userinfo failure modes decide whether the ID token may stand in for the endpoint,
// because the subjects the two sources report are not guaranteed to be the same: AD FS
// derives the userinfo subject from the claim rules of the relying party the access token
// was issued for, and the ID token subject from the claim rules of the client.
var (
	// errUserInfoUnsupported marks failures that repeat on every login: the provider
	// advertises no userinfo endpoint, rejects the request (e.g. MSIS9921 for an access
	// token issued for a relying party the endpoint does not serve a userinfo document
	// for), or answers without a subject. Using the ID token subject is stable then,
	// because it is the only subject this provider ever reports.
	errUserInfoUnsupported = errors.New("userinfo endpoint does not serve a subject")
	// errUserInfoTransient marks failures a retry can resolve: network errors, timeouts,
	// rate limiting and server errors. The ID token subject is deliberately not used
	// then. For a provider whose userinfo subject differs from its ID token subject,
	// provisioning an account from the latter would create a duplicate next to the
	// account that the endpoint's subject links to.
	errUserInfoTransient = errors.New("userinfo endpoint temporarily failed")
)

// resolveUserInfo builds the claims used to identify and provision the user.
//
// The UserInfo endpoint is queried first and keeps precedence, so providers that already
// expose the profile there behave exactly as before.
//
// The tokens returned by the token endpoint are then used to complete the claims, since
// some providers never expose the profile through UserInfo: AD FS only serves its userinfo
// endpoint for its built-in urn:microsoft:userinfo relying party (answering MSIS9921
// otherwise, or with a bare subject claim), and a token only carries the claims of the
// relying party it was issued for. The ID token, once its issuer, audience and expiry are
// validated, fills what the UserInfo response does not provide. The access token is read
// only for providers configured with a resource (OIDC_n_RESOURCE): OAuth 2.0 access tokens
// are opaque to the client by design, and it is that option which makes AD FS issue one
// whose payload carries the relying party's claims.
//
// The subject, the key accounts are linked on, is only taken from a source that is stable
// for the provider: the UserInfo subject wins whenever the endpoint answers with one, and
// the ID token subject is used only when the endpoint demonstrably does not serve one at
// all (errUserInfoUnsupported). A failing endpoint never switches the source, because a
// login keyed on one subject and later logins keyed on the other would provision duplicate
// accounts for the same user.
func (s *oidcService) resolveUserInfo(provider *oidc.Provider, tokenResp *oidc.TokenResponse) (*oidc.UserInfo, error) {
	endpointInfo, endpointErr := s.getUserInfo(provider, tokenResp.AccessToken)
	if endpointErr == nil && strings.TrimSpace(endpointInfo.Sub) == "" {
		// Without a subject the response cannot identify anyone on its own. The
		// endpoint answers the same way on every login, so the ID token has to
		// identify the user.
		endpointInfo = nil
		endpointErr = fmt.Errorf("%w: userinfo response did not contain a subject claim", errUserInfoUnsupported)
	}

	idTokenInfo, idTokenErr := claimsFromIDToken(provider, tokenResp.IDToken)
	if idTokenErr != nil && !errors.Is(idTokenErr, errNoIDToken) {
		// The claims of an invalid id_token are never used: the authorization
		// response itself is suspect then.
		return nil, fmt.Errorf("invalid id_token: %w", idTokenErr)
	}

	var userInfo *oidc.UserInfo
	switch {
	case idTokenInfo != nil && endpointInfo != nil:
		// UserInfo keeps precedence, including its subject, so accounts linked by
		// previous logins keep resolving.
		userInfo = mergeUserInfo(endpointInfo, idTokenInfo)
	case idTokenInfo != nil:
		// The ID token can identify the user only when the endpoint does not serve a
		// subject at all. After a failure the endpoint may report its subject on the
		// next attempt, and that is the subject the account must be linked on. Unknown
		// failures are treated as retryable for the same reason.
		if !errors.Is(endpointErr, errUserInfoUnsupported) {
			return nil, fmt.Errorf("refusing the id_token subject as the identity after a userinfo failure, retry the login: %w", endpointErr)
		}
		userInfo = idTokenInfo
	case endpointInfo != nil:
		userInfo = endpointInfo
	default:
		return nil, fmt.Errorf("failed to get user info: %v; id_token claims failed: %w", endpointErr, idTokenErr)
	}

	// The access token is read only for providers configured with a resource. OAuth 2.0
	// leaves the content of access tokens to the provider: they are opaque to the client,
	// and their claims are addressed to the resource server named by their audience.
	// Turning them into a claim source is an AD FS behaviour enabled by OIDC_n_RESOURCE,
	// which selects the relying party whose claim rules are put into the token. The
	// subject is still never copied, so an account can never be re-keyed by this source.
	if provider.Resource != "" {
		if accessTokenInfo, err := claimsFromToken(tokenResp.AccessToken); err == nil {
			userInfo = mergeUserInfo(userInfo, accessTokenInfo)
		}
	}

	// An address the provider marks as unverified is dropped here, before it reaches the
	// account: the email is not display-only, it is an exact-match key of the public user
	// search and the destination of password reset emails, so an address the user has not
	// proven they own must not be attached to their profile. A missing email_verified
	// claim counts as verified, because providers such as AD FS do not publish it.
	if userInfo.EmailVerified != nil && !*userInfo.EmailVerified {
		userInfo.Email = nil
		userInfo.EmailVerified = nil
	}

	if userInfo.Sub == "" {
		return nil, errors.New("no subject claim found in the userinfo response or the id_token")
	}

	return userInfo, nil
}

// errNoIDToken marks a token response without an id_token. OIDC Core requires one in the
// authorization code flow, but some providers omit it; the userinfo response and the
// access token claims are used then.
var errNoIDToken = errors.New("token response did not contain an id_token")

// claimAudience is the aud claim, which is either a single string or an array of strings.
type claimAudience []string

func (a *claimAudience) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*a = claimAudience{single}
		return nil
	}

	var multiple []string
	if err := json.Unmarshal(data, &multiple); err != nil {
		return errors.New("aud is neither a string nor an array of strings")
	}
	*a = multiple
	return nil
}

// idTokenClaims are the profile claims of an id_token together with the registered claims
// that identify the token before its profile is trusted.
type idTokenClaims struct {
	oidc.UserInfo
	Issuer   string        `json:"iss"`
	Audience claimAudience `json:"aud"`
	// NumericDate, which may carry a fraction of a second.
	Expiry          *float64 `json:"exp"`
	AuthorizedParty *string  `json:"azp"`
}

// claimsFromIDToken decodes an id_token and validates the registered claims that OIDC Core
// section 3.1.3.7 requires.
//
// The signature is not verified: the token was received over TLS, in the response to a
// request authenticated with the client credentials, which is what section 3.1.3.7 accepts
// in place of the signature for a token received directly from the token endpoint. The
// issuer, audience and expiry checks are still required, and are what makes the token an
// assertion about this client. No nonce is requested in GenerateAuthURL, so there is none
// to compare: section 3.1.3.7 only requires the nonce check when one was sent, and the
// single-use state parameter binds the callback instead.
func claimsFromIDToken(provider *oidc.Provider, rawToken string) (*oidc.UserInfo, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, errNoIDToken
	}

	payload, err := decodeTokenPayload(rawToken)
	if err != nil {
		return nil, err
	}

	var claims idTokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("failed to decode id_token claims: %w", err)
	}

	// A discovery document always advertises the issuer. When it does not, there is
	// nothing to compare against, but the token endpoint is still authenticated by TLS.
	if provider.Issuer != "" && claims.Issuer != provider.Issuer {
		return nil, fmt.Errorf("id_token issuer %q does not match the issuer %q advertised by the provider", claims.Issuer, provider.Issuer)
	}
	if !slices.Contains([]string(claims.Audience), provider.ClientID) {
		return nil, fmt.Errorf("id_token audience does not contain the client ID %q", provider.ClientID)
	}
	if len(claims.Audience) > 1 && (claims.AuthorizedParty == nil || *claims.AuthorizedParty != provider.ClientID) {
		return nil, errors.New("id_token has several audiences without naming this client as the authorized party")
	}
	if claims.AuthorizedParty != nil && *claims.AuthorizedParty != provider.ClientID {
		return nil, errors.New("id_token authorized party is not this client")
	}
	if claims.Expiry == nil {
		return nil, errors.New("id_token does not contain an expiry claim")
	}
	if float64(time.Now().Unix()) >= *claims.Expiry {
		return nil, errors.New("id_token has expired")
	}

	return &claims.UserInfo, nil
}

// claimsFromToken decodes the claims of the access token of a provider configured with a
// resource (see resolveUserInfo); no other access token is read, because OAuth 2.0 leaves
// their content to the provider.
//
// The token was received over TLS, in the response to a request authenticated with the
// client credentials, so it is as trustworthy as those credentials: its signature is not
// verified again here.
func claimsFromToken(rawToken string) (*oidc.UserInfo, error) {
	payload, err := decodeTokenPayload(rawToken)
	if err != nil {
		return nil, err
	}

	var userInfo oidc.UserInfo
	if err := json.Unmarshal(payload, &userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode token claims: %w", err)
	}

	return &userInfo, nil
}

// decodeTokenPayload returns the payload of a JWT-shaped token.
func decodeTokenPayload(rawToken string) ([]byte, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, errors.New("token response did not contain a token")
	}

	parts := strings.Split(rawToken, ".")
	if len(parts) < 2 {
		return nil, errors.New("token is not a JWT")
	}

	// JWS requires unpadded base64url (RFC 7515 section 2), but some issuers pad the
	// segment anyway. '=' can only be padding, never data, so trimming it accepts both
	// forms without loosening the URL-safe alphabet.
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return nil, fmt.Errorf("failed to decode token: %w", err)
	}

	return payload, nil
}

// mergeUserInfo returns the claims of primary completed with the claims only present in
// secondary; the primary source wins when both define a value.
func mergeUserInfo(primary, secondary *oidc.UserInfo) *oidc.UserInfo {
	primary.Email = firstString(primary.Email, secondary.Email)
	primary.PreferredUsername = firstString(primary.PreferredUsername, secondary.PreferredUsername)
	primary.Name = firstString(primary.Name, secondary.Name)
	primary.GivenName = firstString(primary.GivenName, secondary.GivenName)
	primary.FamilyName = firstString(primary.FamilyName, secondary.FamilyName)
	primary.Picture = firstString(primary.Picture, secondary.Picture)
	primary.UPN = firstString(primary.UPN, secondary.UPN)
	primary.UniqueName = firstString(primary.UniqueName, secondary.UniqueName)
	if primary.EmailVerified == nil {
		primary.EmailVerified = secondary.EmailVerified
	}
	return primary
}

func (s *oidcService) exchangeCode(provider *oidc.Provider, code, redirectURI string) (*oidc.TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", redirectURI)
	data.Set("client_id", provider.ClientID)
	data.Set("client_secret", provider.ClientSecret)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, provider.TokenEndpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token endpoint returned status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp oidc.TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}

	return &tokenResp, nil
}

func (s *oidcService) getUserInfo(provider *oidc.Provider, accessToken string) (*oidc.UserInfo, error) {
	if provider.UserinfoEndpoint == "" {
		return nil, errUserInfoUnsupported
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, provider.UserinfoEndpoint, nil)
	if err != nil {
		// A malformed endpoint is a configuration problem, not an outage.
		return nil, fmt.Errorf("%w: invalid userinfo endpoint: %v", errUserInfoUnsupported, err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errUserInfoTransient, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		statusErr := fmt.Errorf("userinfo endpoint returned status %d: %s", resp.StatusCode, string(body))
		if isTransientUserInfoStatus(resp.StatusCode) {
			return nil, fmt.Errorf("%w: %w", errUserInfoTransient, statusErr)
		}
		return nil, fmt.Errorf("%w: %w", errUserInfoUnsupported, statusErr)
	}

	var userInfo oidc.UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		// A body that is not a JSON document is usually a proxy or outage page, so it
		// is treated as retryable.
		return nil, fmt.Errorf("%w: failed to decode user info: %v", errUserInfoTransient, err)
	}

	return &userInfo, nil
}

// isTransientUserInfoStatus reports whether a userinfo failure can succeed on a retry.
// Protocol-level rejections, such as the 4xx answer AD FS sends when the access token
// belongs to a relying party it does not serve a userinfo document for, are permanent for
// the login and let the ID token identify the user.
func isTransientUserInfoStatus(status int) bool {
	switch status {
	case http.StatusRequestTimeout, http.StatusTooEarly, http.StatusTooManyRequests:
		return true
	default:
		return status >= 500
	}
}

func (s *oidcService) LoginOrCreate(providerName string, userInfo *oidc.UserInfo, ip, userAgent string) (*models.User, *models.Session, bool, error) {

	providerName = strings.ToLower(providerName)

	link, err := s.oidcRepo.GetByProviderAndSubject(providerName, userInfo.Sub)
	if err != nil {
		return nil, nil, false, fmt.Errorf("failed to check OIDC link: %w", err)
	}
	if link != nil {
		// User already linked, perform login
		user, err := s.userRepo.GetByID(link.UserId, false)
		if err != nil || user == nil {
			return nil, nil, false, errors.New("linked user not found")
		}

		// Accounts created before the provider exposed profile claims (or before a
		// claim rule matched anything) would stay empty forever otherwise, so fill
		// the blanks on every login. Locally edited values are left untouched.
		s.backfillProfileFromClaims(user, userInfo)

		session, err := s.createSession(user, ip, userAgent)
		if err != nil {
			return nil, nil, false, err
		}

		return user, session, false, nil
	}

	// No link exists - create new user

	user, err := s.createUserFromOIDC(userInfo)
	if err != nil {
		return nil, nil, false, fmt.Errorf("failed to create user: %w", err)
	}

	if err := s.LinkProvider(user.Id, providerName, userInfo.Sub); err != nil {
		return nil, nil, false, fmt.Errorf("failed to link provider: %w", err)
	}

	session, err := s.createSession(user, ip, userAgent)
	if err != nil {
		return nil, nil, false, err
	}

	return user, session, true, nil
}

// backfillProfileFromClaims copies provider claims into the profile fields that are
// still empty. Values already stored are never overwritten, so locally edited profiles
// are preserved while accounts provisioned without claims eventually get their name and
// email from the identity provider.
func (s *oidcService) backfillProfileFromClaims(user *models.User, userInfo *oidc.UserInfo) {
	changed := false

	if isBlankString(user.Firstname) && !isBlankString(userInfo.GivenName) {
		user.Firstname = userInfo.GivenName
		changed = true
	}
	if isBlankString(user.Lastname) && !isBlankString(userInfo.FamilyName) {
		user.Lastname = userInfo.FamilyName
		changed = true
	}
	if isBlankString(user.Email) && !isBlankString(userInfo.Email) {
		user.Email = userInfo.Email
		changed = true
	}
	if isBlankString(user.Avatar) {
		if avatar := avatarFromPicture(userInfo.Picture); avatar != nil {
			user.Avatar = avatar
			changed = true
		}
	}

	if !changed {
		return
	}

	user.UpdatedTimestamp = time.Now().UnixMilli()
	if err := s.userRepo.UpdateProfile(user.Id, user); err != nil {
		// A failure here must not block the login: the account is already linked and
		// authenticating, only its profile stays incomplete.
		logger.Warn("OIDC", fmt.Sprintf("Failed to fill profile of user %d from provider claims: %v", user.Id, err))
	}
}

func (s *oidcService) createSession(user *models.User, ip, userAgent string) (*models.Session, error) {

	session := &models.Session{
		Id:                   s.snowflake.Generate(),
		UserId:               user.Id,
		RefreshToken:         signRefreshToken(),
		ExpireToken:          time.Now().Add(30 * 24 * time.Hour).UnixMilli(),
		LastRefreshTimestamp: time.Now().UnixMilli(),
		Active:               1,
		IpAddr:               &ip,
		UserAgent:            &userAgent,
		Location:             utils.PtrString(s.logRepo.GetLocationFromIP(ip)),
		Type:                 utils.PtrString("login_oidc"),
		LoginTimestamp:       time.Now().UnixMilli(),
		LogoutTimestamp:      0,
	}

	if _, err := s.sessionRepo.Create(session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

// maxAvatarURLLength keeps the value well inside the users.avatar TEXT column.
const maxAvatarURLLength = 2048

// avatarFromPicture returns the OIDC picture claim when it is an http(s) URL of a sane length.
// Providers such as Authentik send a base64 data URI by default; the frontend only renders
// http(s) avatars or CDN uploads, so those values are skipped instead of stored.
func avatarFromPicture(picture *string) *string {
	if picture == nil || len(*picture) > maxAvatarURLLength {
		return nil
	}
	if !strings.HasPrefix(*picture, "https://") && !strings.HasPrefix(*picture, "http://") {
		return nil
	}
	return picture
}

func (s *oidcService) createUserFromOIDC(userInfo *oidc.UserInfo) (*models.User, error) {

	userID := s.snowflake.Generate()
	// AD FS usually exposes the account name through the upn (or unique_name) claim
	// instead of the standard preferred_username claim, so all of them are considered.
	username := s.userService.GenerateUniqueUsername(
		firstString(userInfo.PreferredUsername, userInfo.UPN, userInfo.UniqueName), userID)
	now := time.Now().UnixMilli()
	user := &models.User{
		Id:               userID,
		Username:         username,
		Email:            userInfo.Email,
		Role:             1,
		CreatedTimestamp: now,
		UpdatedTimestamp: now,
	}
	// Set optional fields
	if userInfo.GivenName != nil && *userInfo.GivenName != "" {
		user.Firstname = userInfo.GivenName
	}
	if userInfo.FamilyName != nil && *userInfo.FamilyName != "" {
		user.Lastname = userInfo.FamilyName
	}
	user.Avatar = avatarFromPicture(userInfo.Picture)
	createdUser, err := s.userRepo.Create(user)

	if err != nil {
		return nil, err
	}

	return createdUser, nil
}

func (s *oidcService) LinkProvider(userID types.Snowflake, providerName, providerUserID string) error {
	providerName = strings.ToLower(providerName)

	existing, err := s.oidcRepo.GetByProviderAndSubject(providerName, providerUserID)
	if err != nil {
		return fmt.Errorf("failed to check existing link: %w", err)
	}
	if existing != nil {
		if existing.UserId == userID {
			return nil // Already linked to this user
		}
		return errors.New("this OIDC account is already linked to another user")
	}

	now := time.Now().UnixMilli()
	link := &models.UserOIDCProvider{
		Id:               s.snowflake.Generate(),
		UserId:           userID,
		ProviderName:     providerName,
		ProviderUserId:   providerUserID,
		CreatedTimestamp: now,
		UpdatedTimestamp: now,
	}

	_, err = s.oidcRepo.Create(link)
	return err
}

func (s *oidcService) UnlinkProvider(userID types.Snowflake, providerName string) error {
	providerName = strings.ToLower(providerName)

	links, err := s.oidcRepo.GetByUserID(userID)
	if err != nil {
		return fmt.Errorf("failed to get user OIDC links: %w", err)
	}
	userPassword, err := s.userRepo.HasPassword(userID)
	if err != nil {
		return errors.New("failed to get user password status")
	}
	if !userPassword && len(links) <= 1 {
		return errors.New("cannot unlink the only login method")
	}

	for _, link := range links {
		if strings.ToLower(link.ProviderName) == providerName {
			return s.oidcRepo.Delete(link.Id)
		}
	}

	return errors.New("provider link not found")
}

func (s *oidcService) GetUserProviders(userID types.Snowflake) ([]*models.UserOIDCProvider, error) {
	return s.oidcRepo.GetByUserID(userID)
}

// firstString returns the first non-blank pointer, which lets claims with different
// names (preferred_username, upn, unique_name, ...) be used in order of preference.
func firstString(values ...*string) *string {
	for _, value := range values {
		if !isBlankString(value) {
			return value
		}
	}
	return nil
}

// isBlankString reports whether a claim or profile value is missing or only whitespace.
func isBlankString(value *string) bool {
	return value == nil || strings.TrimSpace(*value) == ""
}
