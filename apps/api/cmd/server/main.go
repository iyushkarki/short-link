package main

import (
	_ "github.com/iyushkarki/short-link/apps/api/docs" // Import generated docs
	"github.com/iyushkarki/short-link/apps/api/internal/config"
	"github.com/iyushkarki/short-link/apps/api/internal/database"
	"github.com/iyushkarki/short-link/apps/api/internal/modules/analytics"
	"github.com/iyushkarki/short-link/apps/api/internal/modules/shortener"
	"github.com/iyushkarki/short-link/apps/api/router"
)

// @title           ShortLink API
// @version         1.0
// @description     A robust URL shortener API in Go.
// @host            localhost:4000
// @BasePath        /api/v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func main() {
	config.LoadConfig()

	database.ConnectDB()
	database.ConnectRedis()

	database.AutoMigrate(&shortener.Url{}, &analytics.Visit{})

	appRouter := router.SetupRouter()

	appRouter.Run(":" + config.AppConfig.Port)
}
