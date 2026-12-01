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

func (s *Service) FetchArticles(ctx context.Context, limit string, cursor string) (ListArticles, error) {
	lim, err := pagination.ParseLimit(limit)
	if err != nil {
		return ListArticles{}, err
	}

	list := []Article{}
	if cursor != "" {
		dec, err := pagination.Decode(cursor)
		if err != nil {
			return ListArticles{}, err
		}
		l, err := s.repo.SelectArticles(ctx, lim, &dec)
		if err != nil {
			return ListArticles{}, err
		}
		list = append(list, l...)

	} else {
		l, err := s.repo.SelectArticles(ctx, lim, nil)
		if err != nil {
			return ListArticles{}, err
		}
		list = append(list, l...)
	}

	if len(list) > lim {
		newList := list[:lim]
		lastID := list[lim-1].ID
		lastCreated := list[lim-1].CreatedAt

		var cur = pagination.Cursor{
			ID:        lastID,
			CreatedAt: lastCreated,
		}
		enc := pagination.Encode(cur)
		var res = ListArticles{
			Articles:   newList,
			NextCursor: enc,
		}
		return res, nil
	}

	var res = ListArticles{
		Articles:   list,
		NextCursor: "",
	}
	return res, nil
}
