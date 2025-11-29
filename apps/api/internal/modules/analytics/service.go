package analytics

import (
	"github.com/google/uuid"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) LogVisit(visit *Visit) error {
	return s.Repo.SaveVisit(visit)
}

func (s *Service) GetStats(urlID uuid.UUID) ([]Visit, error) {
	return s.Repo.GetVisitsByUrlID(urlID)
}

func (s *Service) GetGlobalStats() (map[string]int64, error) {
	totalUrls, totalClicks, err := s.Repo.GetGlobalStats()
	if err != nil {
		return nil, err
	}

	return map[string]int64{
		"total_urls":   totalUrls,
		"total_clicks": totalClicks,
	}, nil
}
