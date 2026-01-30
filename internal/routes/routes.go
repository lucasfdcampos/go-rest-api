package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/lucas/go-rest-api/internal/handler"
	"github.com/lucas/go-rest-api/internal/health"
	"github.com/lucas/go-rest-api/internal/middleware"
	"github.com/lucas/go-rest-api/internal/service"
	"gorm.io/gorm"
)

// SetupRoutes configura todas as rotas da aplicação
func SetupRoutes(router *gin.Engine, handlers *handler.Handlers, services *service.Services, db *gorm.DB) {
	// Health checks
	healthHandler := health.NewHandler(db)
	router.GET("/health", healthHandler.Check)
	router.GET("/health/liveness", healthHandler.Liveness)
	router.GET("/health/readiness", healthHandler.Readiness)

	// Root
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "🎮 API de Personagens",
			"version": "1.0.0",
			"endpoints": gin.H{
				"health":     "/health",
				"auth":       "/api/v1/auth/*",
				"characters": "/api/v1/characters/*",
				"docs":       "Veja README.md",
			},
		})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Rotas públicas de autenticação
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handlers.Auth.Register)
			auth.POST("/login", handlers.Auth.Login)
		}

		// Rotas protegidas (requer autenticação)
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(services.Auth))
		{
			// Personagens
			protected.GET("/characters", handlers.Character.List)
			protected.GET("/characters/:id", handlers.Character.GetByID)
			protected.GET("/characters/my", handlers.Character.GetMyCharacters)
			protected.POST("/characters", handlers.Character.Create)
			protected.PUT("/characters/:id", handlers.Character.Update)
			protected.DELETE("/characters/:id", handlers.Character.Delete)
		}
	}
}
