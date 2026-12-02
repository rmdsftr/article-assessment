package articles

import (
	"kumparan/internal/authors"
	"kumparan/internal/pagination"
	"time"
)

type Article struct {
	ID        string         `json:"id"`
	Author    authors.Author `json:"author"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Input struct {
	AuthorID string `json:"author_id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
}

type ArticlePage struct {
	Articles   []Article `json:"articles"`
	PrevCursor string    `json:"prev_cursor"`
	NextCursor string    `json:"next_cursor"`
}

type ArticleFilter struct {
	Limit      int
	Before     *pagination.Cursor
	After      *pagination.Cursor
	Search     string
	AuthorID   string
	AuthorName string
}

type UpdateInput struct {
	Title *string `json:"title"`
	Body  *string `json:"body"`
}
