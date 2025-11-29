package config

import (
	"log"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	Port            string `validate:"required"`
	AppEnv          string `validate:"required,oneof=dev prod"`
	DBUrl           string `validate:"required"`
	RedisUrl        string `validate:"required"`
	ApiKey          string `validate:"required"`
	BaseUrl         string `validate:"required"`
	RateLimitAPI    string `validate:"required"`
	RateLimitPublic string `validate:"required"`
}

var AppConfig *Config

func LoadConfig() {
	// loads environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	config := &Config{
		Port:            getEnv("PORT", "4000"),
		AppEnv:          getEnv("APP_ENV", "dev"),
		DBUrl:           getEnv("DATABASE_URL", ""),
		RedisUrl:        getEnv("REDIS_URL", ""),
		ApiKey:          getEnv("API_KEY", ""),
		BaseUrl:         getEnv("BASE_URL", "http://localhost:4000"),
		RateLimitAPI:    getEnv("RATE_LIMIT_API", "20-M"),
		RateLimitPublic: getEnv("RATE_LIMIT_PUBLIC", "120-M"),
	}

	validate := validator.New()
	if err := validate.Struct(config); err != nil {
		log.Fatalf("Config validation failed: %v", err)
	}

	AppConfig = config
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
