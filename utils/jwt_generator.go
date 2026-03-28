package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("your_secret_key")

func JwtGenerator(userID uint, role, email, firstName string) (string, error) {
    claims := jwt.MapClaims{
        "userID":    userID,
        "role":      role,
        "email":     email,
        "firstName": firstName,
        "exp":       time.Now().Add(time.Hour * 24).Unix(), // Token expiration time
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}