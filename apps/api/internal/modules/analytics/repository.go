package analytics

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

func (repo *Repository) SaveVisit(visit *Visit) error {
	return repo.DB.Create(visit).Error
}

func (repo *Repository) GetVisitsByUrlID(urlID uuid.UUID) ([]Visit, error) {
	var visits []Visit
	err := repo.DB.Where("url_id = ?", urlID).Find(&visits).Error
	return visits, err
}

func (repo *Repository) GetGlobalStats() (int64, int64, error) {
	var totalUrls int64
	var totalClicks int64

	// total URLs
	if err := repo.DB.Table("urls").Count(&totalUrls).Error; err != nil {
		return 0, 0, err
	}

	// just click counts sum:)
	if err := repo.DB.Table("urls").Select("COALESCE(SUM(click_count), 0)").Scan(&totalClicks).Error; err != nil {
		return 0, 0, err
	}

	return totalUrls, totalClicks, nil
}
