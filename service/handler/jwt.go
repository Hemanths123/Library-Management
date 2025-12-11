package handler

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(email string, user_id int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": email,
		"id":    user_id,
		"exp":   time.Now().Add(time.Hour).Unix(),
	})
	secretKey := []byte("Starlord")
	return token.SignedString(secretKey)
}
