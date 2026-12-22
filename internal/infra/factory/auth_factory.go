package factory

import (
	"github.com/BrunoPolaski/go-chat-app/internal/controller"
	"github.com/BrunoPolaski/go-chat-app/internal/domain/repository"
	"github.com/BrunoPolaski/go-chat-app/internal/domain/service"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/bcrypt"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/jwt"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/mysql"
)

func NewAuthController() *controller.AuthController {
	repo := repository.NewAuthRepository(mysql.NewMySQLAdapter())
	return controller.NewAuthController(service.NewAuthService(repo, &bcrypt.BcryptAdapter{}, &jwt.JWTAdapter{}))
}
