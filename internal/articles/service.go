package articles

import (
	"context"
	"kumparan/internal/pagination"
	"strings"
)

type repository interface {
	InsertArticle(ctx context.Context, body Input) (Article, error)
	AuthorExists(ctx context.Context, id string) (bool, error)
	SelectArticles(ctx context.Context, limit int, cursor *pagination.Cursor) ([]Article, error)
}

type Service struct {
	repo repository
}

func NewService(repo repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) AddArticle(ctx context.Context, body Input) (Article, error) {
	if err := body.Validate(); err != nil {
		return Article{}, err
	}

	authorID := strings.TrimSpace(body.AuthorID)
	cek, err := s.repo.AuthorExists(ctx, authorID)
	if err != nil {
		return Article{}, err
	}
	if !cek {
		return Article{}, &errAuthorNotFound
	}

	data, err := s.repo.InsertArticle(ctx, body)
	if err != nil {
		return Article{}, err
	}
	return data, nil
}

func (s *Service) FetchArticles(ctx context.Context, limit int, cursor *pagination.Cursor) (ArticlePage, error) {
	list, err := s.repo.SelectArticles(ctx, limit+1, cursor)
	if err != nil {
		return ArticlePage{}, err
	}

	if len(list) <= limit {
		return ArticlePage{Articles: list}, nil
	}

	anchor := list[limit-1]
	next := pagination.Encode(pagination.Cursor{
		CreatedAt: anchor.CreatedAt,
		ID:        anchor.ID,
	})
	return ArticlePage{Articles: list[:limit], NextCursor: next}, nil
}
