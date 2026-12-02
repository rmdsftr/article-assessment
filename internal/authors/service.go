package authors

import (
	"context"
	"strings"
)

type repository interface {
	InsertAuthor(ctx context.Context, name string) (Author, error)
	SelectAuthors(ctx context.Context, nama string) ([]Author, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) AddAuthor(ctx context.Context, body Input) (Author, error) {
	if err := body.Validate(); err != nil {
		return Author{}, err
	}

	name := strings.TrimSpace(body.Name)
	data, err := s.repo.InsertAuthor(ctx, name)
	if err != nil {
		return Author{}, err
	}
	return data, nil
}

func (s *Service) FetchAuthors(ctx context.Context, nama string) ([]Author, error) {
	nama = strings.TrimSpace(nama)
	if len([]rune(nama)) > 100 {
		return nil, &errNameSearchLength
	}

	data, err := s.repo.SelectAuthors(ctx, nama)
	if err != nil {
		return nil, err
	}
	return data, nil
}
