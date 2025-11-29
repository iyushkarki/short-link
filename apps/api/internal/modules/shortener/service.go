package shortener

import (
	"errors"

	"github.com/jaevor/go-nanoid"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) Shorten(originalUrl string) (*Url, error) {
	generator, _ := nanoid.Standard(8)

	for i := 0; i < 3; i++ {
		code := generator()
		url := &Url{
			OriginalURL: originalUrl,
			ShortCode:   code,
		}

		if err := s.Repo.Save(url); err != nil {
			// Retry on collision
			continue
		}

		return url, nil
	}

	return nil, errors.New("failed to generate unique code")
}

func (s *Service) GetUrl(code string) (*Url, error) {
	url, err := s.Repo.FindByCode(code)
	if err != nil {
		return nil, err
	}
	if url == nil {
		return nil, nil
	}

	s.Repo.IncrementClicks(code)
	return url, nil
}
