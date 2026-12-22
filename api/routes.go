package api

import (
	"github.com/BrunoPolaski/go-chat-app/internal/controller"
	"github.com/BrunoPolaski/go-chat-app/internal/controller/handler"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/jwt"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/thirdparty_contract"
	"github.com/gin-gonic/gin"
)

func Init(r *gin.RouterGroup, logger thirdparty_contract.LoggerContract, authController *controller.AuthController) {
	handleMessages := handler.NewHandleMessages(logger)
	handleConnections := handler.NewHandleConnections(
		logger,
		handleMessages,
		&jwt.JWTAdapter{},
	)
	r.GET("/ws", gin.WrapF(handleConnections.Handle))

	authentication := r.Group("/auth")
	{
		authentication.POST("/login", authController.SignIn)
	}
}
