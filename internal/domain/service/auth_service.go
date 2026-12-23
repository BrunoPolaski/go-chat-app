package service

import (
	"net/http"
	"time"

	"github.com/BrunoPolaski/go-chat-app/internal/domain/repository/contracts"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/thirdparty_contract"
	"github.com/BrunoPolaski/go-chat-app/pkg/utility"
)

const (
	tokenTTL   = time.Hour
	dummyCost  = 10
	dummyInput = "dummy-password"
)

type AuthService interface {
	SignIn(email, password string) (string, *utility.RestErr)
}

type authService struct {
	authRepository contracts.AuthRepositoryContract
	encryptor      thirdparty_contract.EncryptorContract
	jwt            thirdparty_contract.JWTContract
	dummyHash      []byte
}

func NewAuthService(
	authRepository contracts.AuthRepositoryContract,
	encryptor thirdparty_contract.EncryptorContract,
	jwt thirdparty_contract.JWTContract,
) AuthService {
	dummyHash, _ := encryptor.GenerateFromPassword([]byte(dummyInput), dummyCost)

	return &authService{
		authRepository: authRepository,
		encryptor:      encryptor,
		jwt:            jwt,
		dummyHash:      dummyHash,
	}
}

func (as *authService) SignIn(email, password string) (string, *utility.RestErr) {
	user, err := as.authRepository.FindUser(email)
	if err != nil {
		if err.Code == http.StatusNotFound {
			as.encryptor.CompareHashAndPassword(as.dummyHash, []byte(password))
			return "", utility.NewUnauthorizedError("invalid credentials")
		}
		return "", err
	}

	if as.encryptor.CompareHashAndPassword([]byte(user.GetPassword()), []byte(password)) != nil {
		return "", utility.NewUnauthorizedError("invalid credentials")
	}

	return as.jwt.GenerateToken(map[string]interface{}{
		"sub":   user.GetID(),
		"email": user.GetEmail(),
		"exp":   time.Now().Add(tokenTTL).Unix(),
	})
}
