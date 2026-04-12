package utils

import (
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// CanVerifyTickets returns true if the user may call gate verify endpoints.
func CanVerifyTickets(role string) bool {
	switch strings.TrimSpace(strings.ToLower(role)) {
	case "admin", "staff", "gatekeeper":
		return true
	default:
		return false
	}
}

// BearerToken returns the raw JWT from Authorization: Bearer <token>.
func BearerToken(r *http.Request) string {
	if r == nil {
		return ""
	}
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(h) < 8 || !strings.EqualFold(h[:7], "bearer ") {
		return ""
	}
	return strings.TrimSpace(h[7:])
}

// RoleFromBearerJWT parses the JWT and returns the role claim, or empty if invalid/expired.
func RoleFromBearerJWT(tokenStr string) (role string, ok bool) {
	tokenStr = strings.TrimSpace(tokenStr)
	if tokenStr == "" {
		return "", false
	}
	tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, algOK := t.Method.(*jwt.SigningMethodHMAC); !algOK {
			return nil, jwt.ErrSignatureInvalid
		}
		return JWTSecretBytes(), nil
	})
	if err != nil || !tok.Valid {
		return "", false
	}
	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return "", false
	}
	raw, _ := claims["role"].(string)
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return "", false
	}
	return raw, true
}

// RequireGateBearer writes 401/403 JSON and returns false if the request is not allowed.
func RequireGateBearer(w http.ResponseWriter, r *http.Request) bool {
	token := BearerToken(r)
	role, ok := RoleFromBearerJWT(token)
	if !ok {
		RespondLocalizedError(w, r, http.StatusUnauthorized, ErrKeyAuthInvalidToken)
		return false
	}
	if !CanVerifyTickets(role) {
		RespondLocalizedError(w, r, http.StatusForbidden, ErrKeyAuthForbidden)
		return false
	}
	return true
}
