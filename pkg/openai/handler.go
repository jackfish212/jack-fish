package openai

import (
	"github.com/gin-gonic/gin"
)

// Handler 聊天请求处理器
func Handler(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	client := NewClient()
	resp, err := client.Chat(req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, resp)
}
