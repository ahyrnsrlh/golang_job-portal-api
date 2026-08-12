package routes

import (
	"job-application-api/config"
	"job-application-api/internal/handler"
	"job-application-api/internal/middleware"
	"job-application-api/internal/repository"
	"job-application-api/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Setup registers all application routes.
// It receives *gorm.DB so it can construct repositories,
// which are injected into services, which are injected into handlers.
//
// This is the Dependency Injection composition root — the single place
// where all concrete implementations are wired together.
//
// Go concept: Go has no DI framework or service container by default.
// Manual constructor injection like this is idiomatic Go — explicit,
// easy to trace, and no magic. Laravel's service container does the
// same thing automatically; here we do it by hand.
func Setup(router *gin.Engine, cfg *config.AppConfig, db *gorm.DB) {
	// ── Global Middleware ─────────────────────────────────────────────────────
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// ── Dependency Injection: wire everything together ────────────────────────
	// Repositories (depend on *gorm.DB)
	userRepo := repository.NewUserRepository(db)

	// Services (depend on repositories + config)
	authService := service.NewAuthService(userRepo, cfg)

	// Handlers (depend on services)
	healthHandler := handler.NewHealthHandler()
	authHandler := handler.NewAuthHandler(authService)

	// ── Routes ───────────────────────────────────────────────────────────────
	v1 := router.Group("/api/v1")
	{
		// Public: no authentication required
		v1.GET("/health", healthHandler.Check)

		// ── Auth routes ───────────────────────────────────────────────────
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)

			// Protected: requires valid JWT
			// middleware.AuthRequired(cfg) validates the token and stores
			// user_id + user_role in the gin.Context
			auth.GET("/me", middleware.AuthRequired(cfg), authHandler.Me)
		}

		// Future route groups will be registered here in later phases:
		// companies := v1.Group("/companies")
		// jobs      := v1.Group("/jobs")
		// etc.
	}
}
