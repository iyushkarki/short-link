package router

import (
	"github.com/gin-gonic/gin"
	"github.com/iyushkarki/short-link/apps/api/internal/config"
	"github.com/iyushkarki/short-link/apps/api/internal/middleware"
	"github.com/iyushkarki/short-link/apps/api/internal/modules/analytics"
	"github.com/iyushkarki/short-link/apps/api/internal/modules/redirect"
	"github.com/iyushkarki/short-link/apps/api/internal/modules/shortener"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"status": "ok"})
	})

	// Public Routes
	apiGroup := router.Group("/api/v1")

	// Protected Routes (API Key + Rate Limit)
	protected := apiGroup.Group("/")
	protected.Use(middleware.APIKeyAuth())
	protected.Use(middleware.RateLimit(config.AppConfig.RateLimitAPI))
	{
		shortener.RegisterProtectedRoutes(protected)
		analytics.RegisterRoutes(protected)
	}

	// Public Routes (Redirects)
	router.Use(middleware.RateLimit(config.AppConfig.RateLimitPublic))
	redirect.RegisterRoutes(router)

	// Swagger Docs
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
