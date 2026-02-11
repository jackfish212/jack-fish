package main

import (
	"jack-fish/pkg/health"
	"jack-fish/pkg/openai"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", health.Handler)
	r.POST("/v1/chat/completions", openai.Handler)

	r.Run(":8080")
}
