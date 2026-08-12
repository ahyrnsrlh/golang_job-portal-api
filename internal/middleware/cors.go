package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
)

// CORS returns a Gin middleware that adds Cross-Origin Resource Sharing headers.
//
// In production, replace the wildcard "*" in AllowOrigins with your
// actual frontend domain(s), e.g. "https://yourapp.com".
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
		c.Header("Access-Control-Max-Age", "86400") // 24 hours preflight cache

		// Handle preflight OPTIONS request — browsers send this before the actual request.
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// RateLimiter is a placeholder for future rate limiting middleware.
// In production you would use a sliding window counter backed by Redis.
// For now it is a no-op so the route setup can reference it without errors.
func RateLimiter(maxRequests int, windowDuration time.Duration) gin.HandlerFunc {
	// TODO: implement proper rate limiting in a later phase
	return func(c *gin.Context) {
		c.Next()
	}
}
