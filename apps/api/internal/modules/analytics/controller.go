package analytics

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iyushkarki/short-link/apps/api/internal/database"
)

type Controller struct {
	Service *Service
}

func NewController() *Controller {
	repo := NewRepository(database.DB)
	service := NewService(repo)
	return &Controller{Service: service}
}

func RegisterRoutes(router *gin.RouterGroup) {
	c := NewController()
	router.GET("/stats/:url_id", c.GetStats)
	router.GET("/analytics/global", c.GetGlobalStats)
}

// GetGlobalStats godoc
// @Summary      Get Global Stats
// @Description  Get total URLs and total clicks across the system
// @Tags         analytics
// @Success      200  {object}  map[string]int64
// @Failure      500  {object}  map[string]string
// @Security     ApiKeyAuth
// @Router       /analytics/global [get]
func (ctrl *Controller) GetGlobalStats(c *gin.Context) {
	stats, err := ctrl.Service.GetGlobalStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch global stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetStats godoc
// @Summary      Get URL Stats
// @Description  Get click stats and visit logs for a URL
// @Tags         analytics
// @Param        url_id  path  string  true  "URL ID (UUID)"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Security     ApiKeyAuth
// @Router       /stats/{url_id} [get]
func (ctrl *Controller) GetStats(c *gin.Context) {
	urlIDStr := c.Param("url_id")
	urlID, err := uuid.Parse(urlIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL ID format"})
		return
	}

	visits, err := ctrl.Service.GetStats(urlID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"visits": visits})
}
