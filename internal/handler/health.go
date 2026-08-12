package handler

import (
	"job-application-api/internal/response"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthResponse is the data payload returned by the health check endpoint.
//
// Go concept: We define a dedicated struct for the response rather than
// using map[string]interface{}. This gives us:
//   - Type safety (the compiler catches field name typos)
//   - Self-documenting code
//   - Consistent JSON serialization
//   - Swagger-friendly (tools can introspect the struct)
//
// In Express you'd typically return a plain JS object. In Go, always prefer
// a named struct for structured data.
type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

// HealthHandler groups all health-related HTTP handlers.
//
// Go concept: This is a "handler struct" pattern — grouping related handlers
// under a struct so they can share dependencies (like a DB connection or
// logger) injected via the constructor. This is Go's answer to dependency
// injection without a framework.
//
// Compare with Laravel: think of this as a Controller class where __construct
// receives injected services.
// Compare with Express: like a class-based controller in NestJS.
type HealthHandler struct {
	startTime time.Time
}

// NewHealthHandler creates and returns a new HealthHandler.
//
// Go convention: Constructor functions are named New<TypeName>. They return
// a pointer (*HealthHandler) so that the caller and all methods share the
// same instance in memory rather than working on copies.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{
		startTime: time.Now(),
	}
}

// Check handles GET /api/v1/health.
//
// Go concept: A method in Go is a function with a receiver.
// `func (h *HealthHandler) Check(...)` means:
//   - h is the receiver (like $this in PHP, or this in JS)
//   - *HealthHandler means the method operates on a pointer to HealthHandler
//
// gin.Context is Gin's request/response container — similar to (req, res) in
// Express combined into a single object, or Laravel's Request + Response.
func (h *HealthHandler) Check(c *gin.Context) {
	response.Success(c, "Service is healthy", HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	})
}
