package main

import (
	"fmt"
	"io"

	"github.com/BrunoPolaski/go-chat-app/api"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/factory"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/logger"
	"github.com/gin-gonic/gin"
)

func newRouter() *gin.Engine {
	return newRouterWithLogOutput(gin.DefaultWriter)
}

func newRouterWithLogOutput(w io.Writer) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), gin.LoggerWithConfig(gin.LoggerConfig{
		Output: w,
		Formatter: func(p gin.LogFormatterParams) string {
			return fmt.Sprintf("%s %s %d %s\n", p.Method, p.Request.URL.Path, p.StatusCode, p.Latency)
		},
	}))
	return r
}

func main() {
	logger := logger.NewZapLoggerAdapter()

	r := newRouter()
	api.Init(&r.RouterGroup, logger, factory.NewAuthController())

	fmt.Println("Server running on port 8080...")
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
