package shortener

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iyushkarki/short-link/apps/api/internal/config"
	"github.com/iyushkarki/short-link/apps/api/internal/database"
)

type Controller struct {
	Service *Service
}

func NewController() *Controller {
	repo := NewRepository(database.DB, database.Redis)
	service := NewService(repo)
	return &Controller{Service: service}
}

func RegisterProtectedRoutes(router *gin.RouterGroup) {
	c := NewController()
	router.POST("/shorten", c.ShortenURL)
}

type ShortenRequest struct {
	URL string `json:"url" binding:"required,url"`
}

// ShortenURL godoc
// @Summary      Shorten a URL
// @Description  Generates a short code for a given URL
// @Tags         shortener
// @Accept       json
// @Produce      json
// @Param        request body ShortenRequest true "URL to shorten"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Security     ApiKeyAuth
// @Router       /shorten [post]
func (ctrl *Controller) ShortenURL(ctx *gin.Context) {
	var req ShortenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	url, err := ctrl.Service.Shorten(req.URL)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to shorten URL"})
		return
	}

	shortUrl := config.AppConfig.BaseUrl + "/" + url.ShortCode
	ctx.JSON(http.StatusOK, gin.H{
		"short_url":    shortUrl,
		"short_code":   url.ShortCode,
		"original_url": url.OriginalURL,
	})
}
