package articles

import (
	"context"
	"database/sql"
	"kumparan/internal/httpx"
	"kumparan/internal/id"
	"kumparan/internal/pagination"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) InsertArticle(ctx context.Context, body Input) (Article, error) {
	const query = `
    WITH inserted_article AS (
        INSERT INTO articles (id, author_id, title, body)
        VALUES ($1, $2, $3, $4)
        RETURNING *
    )
    SELECT
        article.id,
        author.id AS author_id,
        author.name AS author_name,
        article.title,
        article.body,
        article.created_at,
        article.updated_at
    FROM inserted_article AS article
    JOIN authors AS author
        ON article.author_id = author.id`

	articleID, err := id.UUIDv7()
	if err != nil {
		return Article{}, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal membuat UUID",
			Err:     err,
		}
	}
	var data Article
	if err := r.DB.QueryRowContext(ctx, query, articleID, body.AuthorID, body.Title, body.Body).Scan(&data.ID, &data.Author.ID, &data.Author.Name, &data.Title, &data.Body, &data.CreatedAt, &data.UpdatedAt); err != nil {
		return Article{}, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal mendapatkan data input article",
			Err:     err,
		}
	}
	return data, nil
}

func (r *Repository) AuthorExists(ctx context.Context, id string) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM authors WHERE id=$1)`

	var found bool
	if err := r.DB.QueryRowContext(ctx, query, id).Scan(&found); err != nil {
		return false, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal mendapatkan data exist",
			Err:     err,
		}
	}
	return found, nil
}

func (r *Repository) SelectArticles(ctx context.Context, limit int, cursor *pagination.Cursor) ([]Article, error) {
	var query string
	var input []any

	if cursor == nil {
		query = `
		SELECT articles.id, author_id, name, title, body, created_at, updated_at FROM articles
		JOIN authors AS author ON author.id=articles.author_id
		ORDER BY created_at DESC, articles.id DESC
		LIMIT $1
		`
		input = append(input, limit+1)
	} else {
		query = `
		SELECT articles.id, author_id, name, title, body, created_at, updated_at FROM articles
		JOIN authors AS author ON author.id=articles.author_id
		WHERE (articles.created_at, articles.id) < ($1, $2)
		ORDER BY created_at DESC, articles.id DESC
		LIMIT $3
		`
		input = append(input, cursor.CreatedAt, cursor.ID, limit+1)
	}

	rows, err := r.DB.QueryContext(ctx, query, input...)
	if err != nil {
		return nil, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal mengambil list artikel",
			Err:     err,
		}
	}
	defer rows.Close()

	list := []Article{}
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.Author.ID, &a.Author.Name, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, &httpx.AppError{
				Kind:    httpx.KindInternalServer,
				Message: "Gagal mengambil list artikel",
				Err:     err,
			}
		}
		list = append(list, a)
	}

	if err := rows.Err(); err != nil {
		return nil, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal mengambil list artikel",
			Err:     err,
		}
	}
	return list, nil
}
