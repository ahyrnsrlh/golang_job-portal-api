package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		duration := time.Since(start)
		statusCode := c.Writer.Status()

		logFn := slog.Info
		if statusCode >= 500 {
			logFn = slog.Error
		} else if statusCode >= 400 {
			logFn = slog.Warn
		}

		fullPath := path
		if query != "" {
			fullPath = path + "?" + query
		}

		logFn("http_request",
			slog.String("method", c.Request.Method),
			slog.String("path", fullPath),
			slog.Int("status", statusCode),
			slog.Duration("duration", duration),
			slog.String("ip", c.ClientIP()),
			slog.String("user_agent", c.Request.UserAgent()),
		)
	}
}
