package main

import (
	"jack-fish/pkg/health"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", health.Handler)

	r.Run(":8080")
}
