package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger returns a Gin middleware that logs every HTTP request using
// Go 1.21+'s structured logging package (log/slog).
//
// Go concept: A middleware in Gin is a function that returns a gin.HandlerFunc.
// gin.HandlerFunc is just a type alias for func(*gin.Context).
// This is exactly like Express.js middleware: (req, res, next) => { ... next() }
// In Gin, the equivalent of next() is c.Next().
//
// Why log/slog instead of fmt.Println?
// Structured logging (key=value pairs or JSON) is far easier to parse, search,
// and aggregate in production log systems (Datadog, Loki, CloudWatch, etc.)
// than unstructured printf strings.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// c.Next() passes control to the next handler in the chain.
		// Code BEFORE c.Next() runs before the handler (like "before" middleware).
		// Code AFTER c.Next() runs after the handler (like "after" middleware).
		c.Next()

		duration := time.Since(start)
		statusCode := c.Writer.Status()

		// Choose log level based on HTTP status code.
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
