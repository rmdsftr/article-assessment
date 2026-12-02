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
	SelectArticles(ctx context.Context, f ArticleFilter) ([]Article, error)
	UpdateArticle(ctx context.Context, id string, in UpdateInput) (Article, error)
	SelectArticleByID(ctx context.Context, id string) (Article, error)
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

func (s *Service) FetchArticles(ctx context.Context, f ArticleFilter) (ArticlePage, error) {
	f.Search = strings.TrimSpace(f.Search)
	f.AuthorID = strings.TrimSpace(f.AuthorID)
	f.AuthorName = strings.TrimSpace(f.AuthorName)
	if len([]rune(f.Search)) > 100 {
		return ArticlePage{}, &errSearchLength
	}

	limit := f.Limit
	f.Limit = limit + 1

	list, err := s.repo.SelectArticles(ctx, f)
	if err != nil {
		return ArticlePage{}, err
	}

	hasMore := len(list) > limit
	if hasMore {
		list = list[:limit]
	}
	if f.Before != nil {
		slices.Reverse(list)
	}

	page := ArticlePage{Articles: list}
	if len(list) == 0 {
		return page, nil
	}

	first := list[0]
	last := list[len(list)-1]

	if f.Before != nil || hasMore {
		page.NextCursor = pagination.Encode(pagination.Cursor{
			CreatedAt: last.CreatedAt,
			ID:        last.ID,
		})
	}
	if f.After != nil || (f.Before != nil && hasMore) {
		page.PrevCursor = pagination.Encode(pagination.Cursor{
			CreatedAt: first.CreatedAt,
			ID:        first.ID,
		})
	}
	return page, nil
}

func (s *Service) EditArticle(ctx context.Context, id string, in UpdateInput) (Article, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Article{}, &errArticleIDRequired
	}

	if in.Title != nil {
		judul := strings.TrimSpace(*in.Title)
		in.Title = &judul
	}
	if in.Body != nil {
		isi := strings.TrimSpace(*in.Body)
		in.Body = &isi
	}

	if err := in.Validate(); err != nil {
		return Article{}, err
	}

	data, err := s.repo.UpdateArticle(ctx, id, in)
	if err != nil {
		return Article{}, err
	}
	return data, nil
}

func (s *Service) FetchArticle(ctx context.Context, id string) (Article, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Article{}, &errArticleIDRequired
	}

	data, err := s.repo.SelectArticleByID(ctx, id)
	if err != nil {
		return Article{}, err
	}
	return data, nil
}
