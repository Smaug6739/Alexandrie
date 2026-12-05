package oidc

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// claimAliases maps the standard claim names used by UserInfo to the other names providers
// publish the same information under: the WS-Federation claim type URIs and the LDAP
// attribute names used by manually written claim rules (AD FS emits either form).
//
// The subject is deliberately absent: some providers map their subject claim to an account
// name, and accounts are linked on the identifier carried by the UserInfo response or the
// ID token.
var claimAliases = map[string][]string{
	"email": {
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress",
		"http://schemas.microsoft.com/ws/2008/06/identity/claims/emailaddress",
		"emailaddress",
		"mail",
	},
	"given_name": {
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/givenname",
		"givenname",
	},
	"family_name": {
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/surname",
		"surname",
		"sn",
	},
	"name": {
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name",
		"displayname",
	},
	"upn": {
		"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/upn",
	},
	"preferred_username": {
		"samaccountname",
	},
}

// stringClaims lists the UserInfo fields that must be plain strings.
var stringClaims = []string{
	"sub", "email", "preferred_username", "name", "given_name", "family_name", "picture",
	"upn", "unique_name",
}

// DecodeTokenPayload decodes the payload of a token issued by a token endpoint.
//
// The token is received over TLS in the response to a request authenticated with the client
// credentials, so it is as trustworthy as those credentials and its signature is not
// verified again here.
func DecodeTokenPayload(rawToken string) (map[string]any, error) {
	parts := strings.Split(rawToken, ".")
	if len(parts) < 2 {
		return nil, errors.New("malformed token")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode token payload: %w", err)
	}

	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("failed to decode token claims: %w", err)
	}

	return claims, nil
}

// ClaimsToUserInfo maps raw token or UserInfo claims onto the UserInfo shape, applying the
// claim type aliases so rules written against non-OIDC claim names still resolve.
func ClaimsToUserInfo(claims map[string]any) (*UserInfo, error) {
	normalized := normalizeClaimNames(claims)
	for _, name := range stringClaims {
		if value, exists := normalized[name]; exists {
			normalized[name] = flattenClaimValue(value)
		}
	}

	payload, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("failed to decode claims: %w", err)
	}

	var userInfo UserInfo
	if err := json.Unmarshal(payload, &userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode claims: %w", err)
	}

	return &userInfo, nil
}

// normalizeClaimNames copies claims published under an alternative claim type into the
// standard claim name, without ever overwriting a claim that is already present.
func normalizeClaimNames(claims map[string]any) map[string]any {
	for standard, aliases := range claimAliases {
		if _, exists := claims[standard]; exists {
			continue
		}
		for _, alias := range aliases {
			if value, found := claims[alias]; found {
				claims[standard] = value
				break
			}
		}
	}
	return claims
}

// flattenClaimValue reduces a multi-valued claim to its first string value: LDAP attributes
// are often multi-valued, and AD FS then publishes them as JSON arrays.
func flattenClaimValue(value any) any {
	values, ok := value.([]any)
	if !ok || len(values) == 0 {
		return value
	}
	for _, item := range values {
		if text, ok := item.(string); ok {
			return text
		}
	}
	return value
}
