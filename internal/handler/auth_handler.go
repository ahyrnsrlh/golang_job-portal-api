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

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request body", err.Error())
		return
	}

	if errs := dto.Validate(&req); errs != nil {
		response.BadRequest(c, "validation failed", errs)
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyTaken) {
			response.Error(c, http.StatusConflict, "email is already registered", nil)
			return
		}
		response.InternalServerError(c, "failed to register user")
		return
	}

	response.Created(c, "registration successful", user)
}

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
			response.Unauthorized(c, "invalid email or password")
			return
		}
		response.InternalServerError(c, "failed to process login")
		return
	}

	response.Success(c, "login successful", loginResp)
}

func (h *AuthHandler) Me(c *gin.Context) {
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
