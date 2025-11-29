package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/iyushkarki/short-link/apps/api/internal/database"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	sredis "github.com/ulule/limiter/v3/drivers/store/redis"
)

func RateLimit(rate string) gin.HandlerFunc {
	parsedRate, err := limiter.NewRateFromFormatted(rate)
	if err != nil {
		log.Fatalf("Failed to parse rate limit: %v", err)
	}

	store, err := sredis.NewStoreWithOptions(database.Redis, limiter.StoreOptions{
		Prefix: "limiter:",
	})
	if err != nil {
		log.Fatalf("Failed to create limiter store: %v", err)
	}

	middleware := mgin.NewMiddleware(limiter.New(store, parsedRate))

	return middleware
}
