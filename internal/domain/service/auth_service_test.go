package service

import (
	"net/http"
	"testing"

	"github.com/BrunoPolaski/go-chat-app/internal/domain/entity"
	"github.com/BrunoPolaski/go-chat-app/pkg/utility"
)

type notFoundRepo struct{}

func (notFoundRepo) FindUser(string) (entity.User, *utility.RestErr) {
	return nil, utility.NewNotFoundError("user not found")
}

type countingEncryptor struct{ compares int }

func (c *countingEncryptor) GenerateFromPassword(p []byte, _ int) ([]byte, error) {
	return append([]byte("hash:"), p...), nil
}

func (c *countingEncryptor) CompareHashAndPassword(_, _ []byte) error {
	c.compares++
	return nil
}

func TestSignInUnknownEmailRunsOneComparison(t *testing.T) {
	enc := &countingEncryptor{}
	svc := NewAuthService(notFoundRepo{}, enc, nil)

	token, err := svc.SignIn("nobody@example.com", "secret")

	if token != "" || err == nil || err.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 and no token, got %q %v", token, err)
	}
	if enc.compares != 1 {
		t.Fatalf("expected 1 comparison, got %d", enc.compares)
	}
}
