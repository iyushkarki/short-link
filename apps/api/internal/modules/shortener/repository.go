package shortener

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Repository struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func NewRepository(db *gorm.DB, redis *redis.Client) *Repository {
	return &Repository{DB: db, Redis: redis}
}

func (repo *Repository) Save(url *Url) error {
	if err := repo.DB.Create(url).Error; err != nil {
		return err
	}

	data, _ := json.Marshal(url)
	return repo.Redis.Set(context.Background(), "url:"+url.ShortCode, data, 24*time.Hour).Err()
}

func (repo *Repository) FindByCode(code string) (*Url, error) {
	var url Url

	val, err := repo.Redis.Get(context.Background(), "url:"+code).Result()
	if err == nil {
		json.Unmarshal([]byte(val), &url)
		return &url, nil
	}

	if err := repo.DB.Where("short_code = ?", code).First(&url).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	data, _ := json.Marshal(url)
	repo.Redis.Set(context.Background(), "url:"+code, data, 24*time.Hour)

	return &url, nil
}

func (repo *Repository) IncrementClicks(code string) {
	go func() {
		repo.DB.Model(&Url{}).Where("short_code = ?", code).UpdateColumn("click_count", gorm.Expr("click_count + ?", 1))
	}()
}
