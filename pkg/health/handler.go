package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler returns a health check handler
func Handler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
