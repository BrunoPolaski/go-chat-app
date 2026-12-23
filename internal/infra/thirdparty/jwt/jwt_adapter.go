package jwt

import (
	"os"

	"github.com/BrunoPolaski/go-chat-app/pkg/utility"
	"github.com/golang-jwt/jwt/v5"
)

type JWTAdapter struct{}

func secret() ([]byte, *utility.RestErr) {
	key := os.Getenv("JWT_SECRET")
	if key == "" {
		return nil, utility.NewInternalServerError("JWT_SECRET is not set")
	}

	return []byte(key), nil
}

func (ja *JWTAdapter) GenerateToken(claims map[string]interface{}) (string, *utility.RestErr) {
	key, restErr := secret()
	if restErr != nil {
		return "", restErr
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(claims)).
		SignedString(key)
	if err != nil {
		return "", utility.NewInternalServerError("error when trying to sign token")
	}

	return token, nil
}

func (ja *JWTAdapter) ParseToken(token string) (map[string]interface{}, *utility.RestErr) {
	key, restErr := secret()
	if restErr != nil {
		return nil, restErr
	}

	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (interface{}, error) {
		return key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !parsed.Valid {
		return nil, utility.NewUnauthorizedError("invalid token")
	}

	return claims, nil
}
