package jwt

import (
	"os"

	"github.com/BrunoPolaski/go-chat-app/pkg/utility"
	"github.com/golang-jwt/jwt/v5"
)

type JWTAdapter struct{}

func (ja *JWTAdapter) GenerateToken(claims map[string]interface{}) (string, *utility.RestErr) {
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(claims)).
		SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", utility.NewInternalServerError("error when trying to sign token")
	}

	return token, nil
}

func (ja *JWTAdapter) ParseToken(token string) (map[string]interface{}, *utility.RestErr) {
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !parsed.Valid {
		return nil, utility.NewUnauthorizedError("invalid token")
	}

	return claims, nil
}
