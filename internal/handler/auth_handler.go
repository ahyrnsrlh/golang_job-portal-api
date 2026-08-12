package handler

import (
	"errors"
	"net/http"

	"job-application-api/internal/dto"
	"job-application-api/internal/middleware"
	"job-application-api/internal/response"
	"job-application-api/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler handles all authentication-related HTTP requests.
// It receives an AuthService via constructor injection.
//
// The handler's only jobs are:
//   1. Parse and validate the HTTP request
//   2. Call the service
//   3. Map the result to an HTTP response
//
// NO business logic here. If you find yourself writing an if-statement
// about business rules in a handler, move it to the service.
type AuthHandler struct {
	authService service.AuthService
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register handles POST /api/v1/auth/register
//
// Request body:
//
//	{ "name": "...", "email": "...", "password": "..." }
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

	// c.ShouldBindJSON() deserializes the request body into the struct.
	// It returns an error if the JSON is malformed (missing required braces,
	// wrong value types, etc.) — NOT if validation rules fail (that's next).
	//
	// Go concept: This is similar to $request->validated() in Laravel or
	// req.body in Express, but we must call it explicitly.
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body", err.Error())
		return
	}

	// Validate the struct fields using go-playground/validator tags.
	// dto.Validate() returns nil if valid, or a slice of field errors.
	if errs := dto.Validate(&req); errs != nil {
		response.BadRequest(c, "validation failed", errs)
		return
	}

	// Call the service — all business logic lives there
	user, err := h.authService.Register(&req)
	if err != nil {
		// Check for specific sentinel errors returned by the service.
		// errors.Is() checks the error chain — works even if the error
		// was wrapped with fmt.Errorf("...: %w", err).
		if errors.Is(err, service.ErrEmailAlreadyTaken) {
			response.Error(c, http.StatusConflict, "email is already registered", nil)
			return
		}
		response.InternalServerError(c, "failed to register user")
		return
	}

	response.Created(c, "registration successful", user)
}

// Login handles POST /api/v1/auth/login
//
// Request body:
//
//	{ "email": "...", "password": "..." }
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body", err.Error())
		return
	}

	if errs := dto.Validate(&req); errs != nil {
		response.BadRequest(c, "validation failed", errs)
		return
	}

	loginResp, err := h.authService.Login(&req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			// Return 401 with a generic message — never reveal whether
			// the email doesn't exist or the password was wrong.
			response.Unauthorized(c, "invalid email or password")
			return
		}
		response.InternalServerError(c, "failed to process login")
		return
	}

	response.Success(c, "login successful", loginResp)
}

// Me handles GET /api/v1/auth/me
// This endpoint is protected by AuthRequired middleware.
// The middleware already validated the JWT and stored user_id in context.
func (h *AuthHandler) Me(c *gin.Context) {
	// middleware.GetUserID() safely extracts the user ID stored by AuthRequired.
	// We don't re-validate the token here — that's the middleware's job.
	userID := middleware.GetUserID(c)

	user, err := h.authService.GetCurrentUser(userID)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, "user not found")
			return
		}
		response.InternalServerError(c, "failed to retrieve user")
		return
	}

	response.Success(c, "user retrieved successfully", user)
}
