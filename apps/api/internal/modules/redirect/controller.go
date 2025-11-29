package redirect

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iyushkarki/short-link/apps/api/internal/database"
	"github.com/iyushkarki/short-link/apps/api/internal/modules/analytics"
	"github.com/iyushkarki/short-link/apps/api/internal/modules/shortener"
)

type Controller struct {
	ShortenerService *shortener.Service
	AnalyticsService *analytics.Service
}

func NewController() *Controller {
	shortenerRepo := shortener.NewRepository(database.DB, database.Redis)
	shortenerService := shortener.NewService(shortenerRepo)

	analyticsRepo := analytics.NewRepository(database.DB)
	analyticsService := analytics.NewService(analyticsRepo)

	return &Controller{
		ShortenerService: shortenerService,
		AnalyticsService: analyticsService,
	}
}

func RegisterRoutes(router *gin.Engine) {
	controller := NewController()
	router.GET("/:code", controller.Redirect)
}

// Redirect godoc
// @Summary      Redirect to original URL
// @Description  Redirects to the original URL based on the short code
// @Tags         redirect
// @Param        code  path  string  true  "Short Code"
// @Success      302
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /{code} [get]
func (ctrl *Controller) Redirect(ctx *gin.Context) {
	code := ctx.Param("code")
	url, err := ctrl.ShortenerService.GetUrl(code)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if url == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	go func(u *shortener.Url, ip, userAgent, referer string) {
		ctrl.AnalyticsService.LogVisit(&analytics.Visit{
			UrlID:     u.ID,
			IPAddress: ip,
			UserAgent: userAgent,
			Referer:   referer,
		})
	}(url, ctx.ClientIP(), ctx.Request.UserAgent(), ctx.Request.Referer())

	ctx.Redirect(http.StatusFound, url.OriginalURL)
}
