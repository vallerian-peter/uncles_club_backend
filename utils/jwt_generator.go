package utils

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTSecretBytes returns the signing key (env JWT_SECRET or dev default).
func JWTSecretBytes() []byte {
	s := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if s == "" {
		return []byte("your_secret_key")
	}
	return []byte(s)
}

// jwtExpiryHours returns JWT lifetime in hours from JWT_EXPIRY_HOURS (default 24).
// Align with Next.js SESSION_MAX_AGE_SECONDS in uncles_club_web/lib/auth-session.ts.
func jwtExpiryHours() int {
	const defaultHours = 24
	raw := strings.TrimSpace(os.Getenv("JWT_EXPIRY_HOURS"))
	if raw == "" {
		return defaultHours
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 24*90 {
		return defaultHours
	}
	return n
}

func JwtGenerator(userID uint, role, email, firstName string) (string, error) {
	exp := time.Now().Add(time.Duration(jwtExpiryHours()) * time.Hour).Unix()
	claims := jwt.MapClaims{
		"userID":    userID,
		"role":      role,
		"email":     email,
		"firstName": firstName,
		"exp":       exp,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JWTSecretBytes())
}
