package jwt

import (
	"testing"

	golangjwt "github.com/golang-jwt/jwt/v5"
)

func TestEmptySecretIsRejected(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	ja := &JWTAdapter{}

	if _, err := ja.GenerateToken(map[string]interface{}{"sub": "42"}); err == nil {
		t.Fatal("GenerateToken accepted an empty secret")
	}

	forged, _ := golangjwt.NewWithClaims(golangjwt.SigningMethodHS256, golangjwt.MapClaims{"sub": "42"}).SignedString([]byte(""))
	if _, err := ja.ParseToken(forged); err == nil {
		t.Fatal("ParseToken accepted a token signed with an empty key")
	}
}

func TestRoundTrip(t *testing.T) {
	t.Setenv("JWT_SECRET", "s3cret")
	ja := &JWTAdapter{}

	token, err := ja.GenerateToken(map[string]interface{}{"sub": "42"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ja.ParseToken(token)
	if err != nil || claims["sub"] != "42" {
		t.Fatalf("round trip failed: %v %v", claims, err)
	}
}

func TestTamperedTokenIsRejected(t *testing.T) {
	t.Setenv("JWT_SECRET", "s3cret")
	ja := &JWTAdapter{}

	token, err := ja.GenerateToken(map[string]interface{}{"sub": "42"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ja.ParseToken(token + "x"); err == nil {
		t.Fatal("ParseToken accepted a tampered token")
	}
}
