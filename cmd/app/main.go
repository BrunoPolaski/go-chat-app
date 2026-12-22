package main

import (
	"fmt"

	"github.com/BrunoPolaski/go-chat-app/api"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/factory"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	logger := logger.NewZapLoggerAdapter()

	r := gin.Default()
	api.Init(&r.RouterGroup, logger, factory.NewAuthController())

	fmt.Println("Server running on port 8080...")
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
