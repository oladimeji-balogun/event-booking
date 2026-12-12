package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("is-this-even-a-secret?")

func GenerateToken(email string, userId int64) (string, error) {
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"email": email,
			"id":    userId,
			"exp":   time.Now().Add(time.Hour * 3).Unix(),
		},
	)
	return token.SignedString(secretKey)
}
