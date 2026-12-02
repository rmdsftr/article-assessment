package articles

import (
	"context"
	"kumparan/internal/pagination"
	"slices"
	"strings"
)

type repository interface {
	InsertArticle(ctx context.Context, body Input) (Article, error)
	AuthorExists(ctx context.Context, id string) (bool, error)
	SelectArticles(ctx context.Context, limit int, before *pagination.Cursor, after *pagination.Cursor) ([]Article, error)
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

func (s *Service) FetchArticles(ctx context.Context, limit int, before *pagination.Cursor, after *pagination.Cursor) (ArticlePage, error) {
	list, err := s.repo.SelectArticles(ctx, limit+1, before, after)
	if err != nil {
		return ArticlePage{}, err
	}

	hasMore := len(list) > limit
	if hasMore {
		list = list[:limit]
	}
	if before != nil {
		slices.Reverse(list)
	}

	page := ArticlePage{Articles: list}
	if len(list) == 0 {
		return page, nil
	}

	first := list[0]
	last := list[len(list)-1]

	if before != nil || hasMore {
		page.NextCursor = pagination.Encode(pagination.Cursor{
			CreatedAt: last.CreatedAt,
			ID:        last.ID,
		})
	}
	if after != nil || (before != nil && hasMore) {
		page.PrevCursor = pagination.Encode(pagination.Cursor{
			CreatedAt: first.CreatedAt,
			ID:        first.ID,
		})
	}
	return page, nil
}
