package middleware

import (
	"github.com/gin-gonic/gin"
)

// WithHeaders is a middleware function that adds specific headers from the incoming request to the gin context.
//
// Returns:
// - A gin.HandlerFunc that processes the request with the added headers in the context.
func WithHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Store headers in gin context
		c.Set("route", c.Request.URL.Path)
		c.Set("user-agent", c.GetHeader("User-Agent"))
		c.Set("x-forwarded-for", c.GetHeader("X-Forwarded-For"))
		c.Set("remote-addr", c.GetHeader("Remote-Addr"))
		c.Set("Authorization", c.GetHeader("Authorization"))

		c.Next()
	}
}
