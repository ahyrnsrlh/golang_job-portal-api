package routes

import (
	"job-application-api/config"
	"job-application-api/internal/handler"
	"job-application-api/internal/middleware"
	"job-application-api/internal/model"
	"job-application-api/internal/repository"
	"job-application-api/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Setup is the Dependency Injection composition root.
// All concrete implementations are wired here: repository → service → handler.
func Setup(router *gin.Engine, cfg *config.AppConfig, db *gorm.DB) {
	// ── Global Middleware ─────────────────────────────────────────────────────
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// ── Repositories ──────────────────────────────────────────────────────────
	userRepo    := repository.NewUserRepository(db)
	companyRepo := repository.NewCompanyRepository(db)
	jobRepo     := repository.NewJobRepository(db)

	// ── Services ──────────────────────────────────────────────────────────────
	authService    := service.NewAuthService(userRepo, cfg)
	companyService := service.NewCompanyService(companyRepo)
	jobService     := service.NewJobService(jobRepo, companyRepo)

	// ── Handlers ──────────────────────────────────────────────────────────────
	healthHandler  := handler.NewHealthHandler()
	authHandler    := handler.NewAuthHandler(authService)
	companyHandler := handler.NewCompanyHandler(companyService)
	jobHandler     := handler.NewJobHandler(jobService)

	// ── Middleware groups (reusable) ──────────────────────────────────────────
	authMW      := middleware.AuthRequired(cfg)
	adminMW     := middleware.RequireRole(model.RoleAdmin)

	// ── Routes ───────────────────────────────────────────────────────────────
	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)

		// ── Auth ──────────────────────────────────────────────────────────
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/me", authMW, authHandler.Me)
		}

		// ── Companies ─────────────────────────────────────────────────────
		// Public: GET (anyone can browse companies)
		// Protected + Admin: POST, PUT, DELETE
		companies := v1.Group("/companies")
		{
			companies.GET("", companyHandler.GetAll)
			companies.GET("/:id", companyHandler.GetByID)
			companies.POST("", authMW, adminMW, companyHandler.Create)
			companies.PUT("/:id", authMW, adminMW, companyHandler.Update)
			companies.DELETE("/:id", authMW, adminMW, companyHandler.Delete)
		}

		// ── Jobs ──────────────────────────────────────────────────────────
		// Public: GET (anyone can browse and search jobs)
		// Protected + Admin: POST, PUT, DELETE
		jobs := v1.Group("/jobs")
		{
			jobs.GET("", jobHandler.GetAll)
			jobs.GET("/:id", jobHandler.GetByID)
			jobs.POST("", authMW, adminMW, jobHandler.Create)
			jobs.PUT("/:id", authMW, adminMW, jobHandler.Update)
			jobs.DELETE("/:id", authMW, adminMW, jobHandler.Delete)
		}

		// Future: applications, interviews (Phase 5 & 6)
	}
}
