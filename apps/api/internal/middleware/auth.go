package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iyushkarki/short-link/apps/api/internal/config"
)

func APIKeyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" || apiKey != config.AppConfig.ApiKey {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: Invalid or missing API Key"})
			return
		}
		c.Next()
	}
}
