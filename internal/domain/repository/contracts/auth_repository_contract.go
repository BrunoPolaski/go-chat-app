package contracts

import (
	"github.com/BrunoPolaski/go-chat-app/internal/domain/entity"
	"github.com/BrunoPolaski/go-chat-app/pkg/utility"
)

type AuthRepositoryContract interface {
	FindUser(email string) (entity.User, *utility.RestErr)
}
