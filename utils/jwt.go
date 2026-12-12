package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(email string, userId int64) (string, error) {
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"email": email,
			"id":    userId,
			"exp":   time.Now().Add(time.Hour * 3).Unix(),
		},
	)
	return token.SignedString(os.Getenv("JWT_TOKEN_SECRET"))
}
