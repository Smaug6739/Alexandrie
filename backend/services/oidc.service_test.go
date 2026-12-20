package services

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"alexandrie/oidc"
)

const (
	testIssuer   = "https://idp.example/adfs"
	testClientID = "alexandrie"

	// The userinfo and id_token subjects differ on purpose: providers such as AD FS derive
	// them from the claim rules of two different relying parties.
	testUserInfoSubject = "userinfo-subject"
	testIDTokenSubject  = "id-token-subject"
	testAccessSubject   = "access-token-subject"
)

// testToken builds a token that decodeTokenPayload can read. The signature is never
// decoded, so its content does not matter. A padded segment mimics issuers that do not
// follow the unpadded base64url requirement of JWS.
func testToken(t *testing.T, claims map[string]any, padded bool) string {
	t.Helper()

	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("failed to encode token claims: %v", err)
	}

	var payloadSegment string
	if padded {
		// Trailing whitespace is valid JSON and makes the encoding need padding.
		for len(payload)%3 == 0 {
			payload = append(payload, ' ')
		}
		payloadSegment = base64.URLEncoding.EncodeToString(payload)
	} else {
		payloadSegment = base64.RawURLEncoding.EncodeToString(payload)
	}

	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`))
	return header + "." + payloadSegment + ".signature"
}

// testIDToken builds a valid id_token for the test provider, completed with extra claims.
func testIDToken(t *testing.T, extra map[string]any, padded bool) string {
	t.Helper()

	claims := map[string]any{
		"sub": testIDTokenSubject,
		"iss": testIssuer,
		"aud": testClientID,
		"exp": float64(time.Now().Add(5 * time.Minute).Unix()),
	}
	for name, value := range extra {
		claims[name] = value
	}

	return testToken(t, claims, padded)
}

func testProvider(userinfoEndpoint string) *oidc.Provider {
	return &oidc.Provider{
		Name:             "test",
		ClientID:         testClientID,
		Issuer:           testIssuer,
		UserinfoEndpoint: userinfoEndpoint,
	}
}

// TestResolveUserInfo covers which claim source identifies and provisions the user, and
// which failures must stop the login instead of switching the identity key.
func TestResolveUserInfo(t *testing.T) {
	tests := []struct {
		name string
		// The userinfo answer. noEndpoint leaves the provider without a userinfo URL and
		// closeServer makes it unreachable instead of answering.
		userInfoStatus int
		userInfoBody   string
		noEndpoint     bool
		closeServer    bool
		// The id_token: noIDToken omits it, rawIDToken replaces the claims, padded encodes
		// both tokens the way issuers that pad base64url do.
		idTokenClaims map[string]any
		rawIDToken    string
		noIDToken     bool
		padded        bool
		// Access token claims, merged only when resource is set.
		resource     string
		accessClaims map[string]any

		wantSubject   string
		wantEmail     string
		wantGivenName string
		wantErr       bool
		wantTransient bool
	}{
		{
			name:          "userinfo subject wins over a differing id_token subject",
			userInfoBody:  `{"sub":"userinfo-subject","email":"userinfo@example.com"}`,
			idTokenClaims: map[string]any{"email": "id@example.com"},
			accessClaims:  map[string]any{"given_name": "Given From Access Token"},
			wantSubject:   testUserInfoSubject,
			wantEmail:     "userinfo@example.com",
		},
		{
			name:          "id_token completes the profile of a bare userinfo subject",
			userInfoBody:  `{"sub":"userinfo-subject"}`,
			idTokenClaims: map[string]any{"email": "id@example.com", "given_name": "Given From IdToken"},
			wantSubject:   testUserInfoSubject,
			wantEmail:     "id@example.com",
			wantGivenName: "Given From IdToken",
		},
		{
			name:           "id_token identifies the user when userinfo rejects the request",
			userInfoStatus: http.StatusBadRequest,
			userInfoBody:   `{"error":"invalid_grant","error_description":"MSIS9921: Received invalid OAuth request."}`,
			idTokenClaims:  map[string]any{"email": "id@example.com"},
			wantSubject:    testIDTokenSubject,
			wantEmail:      "id@example.com",
		},
		{
			name:          "id_token identifies the user when userinfo answers without a subject",
			userInfoBody:  `{"email":"userinfo@example.com"}`,
			idTokenClaims: map[string]any{"email": "id@example.com"},
			wantSubject:   testIDTokenSubject,
			wantEmail:     "id@example.com",
		},
		{
			name:          "id_token identifies the user when no userinfo endpoint is advertised",
			noEndpoint:    true,
			idTokenClaims: map[string]any{"email": "id@example.com"},
			wantSubject:   testIDTokenSubject,
			wantEmail:     "id@example.com",
		},
		{
			name:           "server error fails the login instead of switching the identity",
			userInfoStatus: http.StatusServiceUnavailable,
			userInfoBody:   `{"error":"temporarily_unavailable"}`,
			wantErr:        true,
			wantTransient:  true,
		},
		{
			name:           "rate limiting fails the login instead of switching the identity",
			userInfoStatus: http.StatusTooManyRequests,
			userInfoBody:   `{"error":"slow_down"}`,
			wantErr:        true,
			wantTransient:  true,
		},
		{
			name:          "unreachable userinfo endpoint fails the login instead of switching the identity",
			closeServer:   true,
			wantErr:       true,
			wantTransient: true,
		},
		{
			name:          "undecodable userinfo body fails the login instead of switching the identity",
			userInfoBody:  `<html><body>gateway error</body></html>`,
			wantErr:       true,
			wantTransient: true,
		},
		{
			name:           "userinfo failure without an id_token fails the login",
			userInfoStatus: http.StatusServiceUnavailable,
			userInfoBody:   `{"error":"temporarily_unavailable"}`,
			noIDToken:      true,
			wantErr:        true,
		},
		{
			name:         "malformed id_token fails the login even when userinfo answers",
			userInfoBody: `{"sub":"userinfo-subject"}`,
			rawIDToken:   "opaque",
			wantErr:      true,
		},
		{
			name:          "id_token with the wrong issuer fails the login",
			userInfoBody:  `{"sub":"userinfo-subject"}`,
			idTokenClaims: map[string]any{"iss": "https://evil.example"},
			wantErr:       true,
		},
		{
			name:          "id_token without this client in the audience fails the login",
			userInfoBody:  `{"sub":"userinfo-subject"}`,
			idTokenClaims: map[string]any{"aud": "other-client"},
			wantErr:       true,
		},
		{
			name:          "id_token with several audiences and no authorized party fails the login",
			userInfoBody:  `{"sub":"userinfo-subject"}`,
			idTokenClaims: map[string]any{"aud": []string{testClientID, "other-client"}},
			wantErr:       true,
		},
		{
			name:          "expired id_token fails the login",
			userInfoBody:  `{"sub":"userinfo-subject"}`,
			idTokenClaims: map[string]any{"exp": float64(time.Now().Add(-time.Minute).Unix())},
			wantErr:       true,
		},
		{
			name:          "id_token without an expiry fails the login",
			userInfoBody:  `{"sub":"userinfo-subject"}`,
			idTokenClaims: map[string]any{"exp": nil},
			wantErr:       true,
		},
		{
			name:          "missing id_token is accepted when userinfo identifies the user",
			userInfoBody:  `{"sub":"userinfo-subject","email":"userinfo@example.com"}`,
			noIDToken:     true,
			wantSubject:   testUserInfoSubject,
			wantEmail:     "userinfo@example.com",
		},
		{
			name:           "padded id_token segments are accepted",
			userInfoStatus: http.StatusBadRequest,
			userInfoBody:   `{"error":"invalid_grant","error_description":"MSIS9921"}`,
			idTokenClaims:  map[string]any{"email": "id@example.com"},
			padded:         true,
			wantSubject:    testIDTokenSubject,
			wantEmail:      "id@example.com",
		},
		{
			name:         "access token claims are ignored without a resource",
			userInfoBody: `{"sub":"userinfo-subject"}`,
			accessClaims: map[string]any{"email": "access@example.com", "given_name": "Given From Access Token"},
			wantSubject:  testUserInfoSubject,
		},
		{
			name:          "access token claims complete the profile of a resource provider",
			userInfoBody:  `{"sub":"userinfo-subject"}`,
			resource:      "https://wiki.example/adfs",
			accessClaims:  map[string]any{"email": "access@example.com", "given_name": "Given From Access Token"},
			wantSubject:   testUserInfoSubject,
			wantEmail:     "access@example.com",
			wantGivenName: "Given From Access Token",
		},
		{
			name:          "padded access token segments are accepted",
			userInfoBody:  `{"sub":"userinfo-subject"}`,
			resource:      "https://wiki.example/adfs",
			accessClaims:  map[string]any{"given_name": "Given From Access Token"},
			padded:        true,
			wantSubject:   testUserInfoSubject,
			wantGivenName: "Given From Access Token",
		},
		{
			name:         "unverified userinfo email is dropped",
			userInfoBody: `{"sub":"userinfo-subject","email":"userinfo@example.com","email_verified":false}`,
			wantSubject:  testUserInfoSubject,
		},
		{
			name:         "verified userinfo email is kept",
			userInfoBody: `{"sub":"userinfo-subject","email":"userinfo@example.com","email_verified":true}`,
			wantSubject:  testUserInfoSubject,
			wantEmail:    "userinfo@example.com",
		},
		{
			name:         "userinfo email without a verification claim is kept",
			userInfoBody: `{"sub":"userinfo-subject","email":"userinfo@example.com"}`,
			wantSubject:  testUserInfoSubject,
			wantEmail:    "userinfo@example.com",
		},
		{
			name:           "unverified id_token email is dropped",
			userInfoStatus: http.StatusBadRequest,
			userInfoBody:   `{"error":"invalid_grant","error_description":"MSIS9921"}`,
			idTokenClaims:  map[string]any{"email": "id@example.com", "email_verified": false},
			wantSubject:    testIDTokenSubject,
		},
		{
			name:         "unverified access token email is dropped",
			userInfoBody: `{"sub":"userinfo-subject"}`,
			resource:     "https://wiki.example/adfs",
			accessClaims: map[string]any{"email": "access@example.com", "email_verified": false},
			wantSubject:  testUserInfoSubject,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status := tc.userInfoStatus
			if status == 0 {
				status = http.StatusOK
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(tc.userInfoBody))
			}))
			defer server.Close()

			endpoint := server.URL
			if tc.noEndpoint {
				endpoint = ""
			}
			if tc.closeServer {
				server.Close()
			}

			provider := testProvider(endpoint)
			provider.Resource = tc.resource

			idToken := ""
			switch {
			case tc.noIDToken:
			case tc.rawIDToken != "":
				idToken = tc.rawIDToken
			default:
				idToken = testIDToken(t, tc.idTokenClaims, tc.padded)
			}

			accessClaims := map[string]any{"sub": testAccessSubject}
			for name, value := range tc.accessClaims {
				accessClaims[name] = value
			}

			svc := &oidcService{client: server.Client()}
			userInfo, err := svc.resolveUserInfo(provider, &oidc.TokenResponse{
				IDToken:     idToken,
				AccessToken: testToken(t, accessClaims, tc.padded),
			})

			if tc.wantErr {
				if err == nil {
					t.Fatalf("resolveUserInfo() = %+v, want an error", userInfo)
				}
				if tc.wantTransient && !errors.Is(err, errUserInfoTransient) {
					t.Errorf("error = %v, want a retryable failure (errUserInfoTransient)", err)
				}
				if userInfo != nil {
					t.Errorf("resolveUserInfo() returned claims %+v along with the error", userInfo)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveUserInfo() unexpected error: %v", err)
			}

			if userInfo.Sub != tc.wantSubject {
				t.Errorf("subject = %q, want %q", userInfo.Sub, tc.wantSubject)
			}
			if userInfo.Sub == testAccessSubject {
				t.Errorf("subject %q was taken from the access token", userInfo.Sub)
			}
			assertOptionalString(t, "email", userInfo.Email, tc.wantEmail)
			assertOptionalString(t, "given name", userInfo.GivenName, tc.wantGivenName)
		})
	}
}

// assertOptionalString compares an optional claim value with the expected text, treating an
// empty expectation as "must be absent".
func assertOptionalString(t *testing.T, name string, got *string, want string) {
	t.Helper()

	if want == "" {
		if got != nil {
			t.Errorf("%s = %q, want it to be absent", name, *got)
		}
		return
	}
	if got == nil {
		t.Errorf("%s is absent, want %q", name, want)
		return
	}
	if *got != want {
		t.Errorf("%s = %q, want %q", name, *got, want)
	}
}

// TestUserInfoStatusClassification documents which userinfo answers let the ID token
// identify the user (protocol-level rejections) and which must fail the login instead
// (answers a retry can resolve).
func TestUserInfoStatusClassification(t *testing.T) {
	tests := []struct {
		status    int
		transient bool
	}{
		{http.StatusOK, false},
		{http.StatusBadRequest, false},
		{http.StatusUnauthorized, false},
		{http.StatusForbidden, false},
		{http.StatusNotFound, false},
		{http.StatusRequestTimeout, true},
		{http.StatusTooEarly, true},
		{http.StatusTooManyRequests, true},
		{http.StatusInternalServerError, true},
		{http.StatusBadGateway, true},
		{http.StatusServiceUnavailable, true},
		{http.StatusGatewayTimeout, true},
	}

	for _, tc := range tests {
		if got := isTransientUserInfoStatus(tc.status); got != tc.transient {
			t.Errorf("isTransientUserInfoStatus(%d) = %v, want %v", tc.status, got, tc.transient)
		}
	}
}

// TestDecodeTokenPayload covers the base64url decoding of token segments: JWS requires
// unpadded segments, but some issuers pad them.
func TestDecodeTokenPayload(t *testing.T) {
	claims := map[string]any{"sub": testIDTokenSubject, "email": "id@example.com"}
	unpadded := testToken(t, claims, false)
	padded := testToken(t, claims, true)

	t.Run("unpadded segment", func(t *testing.T) {
		assertTokenPayload(t, unpadded, claims)
	})

	t.Run("padded segment", func(t *testing.T) {
		if !strings.Contains(padded, "=") {
			t.Fatalf("test token %q is not padded", padded)
		}
		assertTokenPayload(t, padded, claims)
	})

	t.Run("padding inside the segment", func(t *testing.T) {
		parts := strings.Split(padded, ".")
		broken := parts[0] + "." + parts[1][:4] + "=" + parts[1][4:] + "." + parts[2]
		if _, err := decodeTokenPayload(broken); err == nil {
			t.Fatal("decodeTokenPayload accepted padding inside the segment")
		}
	})

	t.Run("not a jwt", func(t *testing.T) {
		if _, err := decodeTokenPayload("opaque"); err == nil {
			t.Fatal("decodeTokenPayload accepted a token with a single segment")
		}
	})

	t.Run("empty token", func(t *testing.T) {
		if _, err := decodeTokenPayload(" "); err == nil {
			t.Fatal("decodeTokenPayload accepted an empty token")
		}
	})
}

// assertTokenPayload decodes a token and checks its claims.
func assertTokenPayload(t *testing.T, token string, want map[string]any) {
	t.Helper()

	payload, err := decodeTokenPayload(token)
	if err != nil {
		t.Fatalf("decodeTokenPayload: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("failed to decode payload: %v", err)
	}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s = %v, want %v", name, got[name], value)
		}
	}
}
