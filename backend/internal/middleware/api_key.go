package middleware

import (
	"os"

	"github.com/gin-gonic/gin"
)

func ApiKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if os.Getenv("API_KEY") == "" {
			c.AbortWithStatusJSON(500, gin.H{
				"error": "API_KEY is not set",
			})
			return
		}

		apiKey := c.GetHeader("X-API-KEY")
		if apiKey != os.Getenv("API_KEY") {
			c.AbortWithStatus(401)
			return
		}

		c.Next()
	}
}
