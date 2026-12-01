package articles

import (
	"kumparan/internal/authors"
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

type ListArticles struct {
	Articles   []Article `json:"articles"`
	NextCursor string    `json:"next_cursor"`
}
