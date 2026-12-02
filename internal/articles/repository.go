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

func (r *Repository) SelectArticles(ctx context.Context, limit int, before *pagination.Cursor, after *pagination.Cursor) ([]Article, error) {
	const columns = `articles.id, articles.author_id, author.name, articles.title, articles.body, articles.created_at, articles.updated_at`

	const queryFirstPage = `
	SELECT ` + columns + `
	FROM articles
	JOIN authors AS author ON author.id = articles.author_id
	ORDER BY articles.created_at DESC, articles.id DESC
	LIMIT $1`

	const queryAfterCursor = `
	SELECT ` + columns + `
	FROM articles
	JOIN authors AS author ON author.id = articles.author_id
	WHERE (articles.created_at, articles.id) < ($2, $3)
	ORDER BY articles.created_at DESC, articles.id DESC
	LIMIT $1`

	const queryBeforeCursor = `
	SELECT ` + columns + `
	FROM articles
	JOIN authors AS author ON author.id = articles.author_id
	WHERE (articles.created_at, articles.id) > ($2, $3)
	ORDER BY articles.created_at ASC, articles.id ASC
	LIMIT $1`

	query := queryFirstPage
	args := []any{limit}
	if after != nil {
		query = queryAfterCursor
		args = append(args, after.CreatedAt, after.ID)
	} else if before != nil {
		query = queryBeforeCursor
		args = append(args, before.CreatedAt, before.ID)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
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
