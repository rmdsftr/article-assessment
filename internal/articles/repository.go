package articles

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"kumparan/internal/httpx"
	"kumparan/internal/id"
	"strings"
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

const articleColumns = `articles.id, articles.author_id, author.name, articles.title, articles.body, articles.created_at, articles.updated_at`

const lateralColumns = `a.id, a.author_id, author.name, a.title, a.body, a.created_at, a.updated_at`

func buildSelectArticles(f ArticleFilter) (string, []any) {
	var conds []string
	var args []any

	if f.Search != "" {
		args = append(args, f.Search)
		n := len(args)
		conds = append(conds, fmt.Sprintf("(articles.search_vector @@ websearch_to_tsquery('indonesian', $%d) OR articles.search_vector @@ websearch_to_tsquery('english', $%d))", n, n))
	}

	if f.AuthorID != "" {
		args = append(args, f.AuthorID)
		conds = append(conds, fmt.Sprintf("articles.author_id = $%d", len(args)))
	}

	naik := false
	if f.After != nil {
		args = append(args, f.After.CreatedAt, f.After.ID)
		conds = append(conds, fmt.Sprintf("(articles.created_at, articles.id) < ($%d, $%d)", len(args)-1, len(args)))
	} else if f.Before != nil {
		args = append(args, f.Before.CreatedAt, f.Before.ID)
		conds = append(conds, fmt.Sprintf("(articles.created_at, articles.id) > ($%d, $%d)", len(args)-1, len(args)))
		naik = true
	}

	if f.AuthorName != "" {
		args = append(args, "%"+escapeLike(f.AuthorName)+"%")
		phNama := len(args)
		args = append(args, f.Limit)
		return bangunLateral(conds, naik, phNama, len(args)), args
	}

	args = append(args, f.Limit)
	return bangunDatar(conds, naik, len(args)), args
}

func bangunDatar(conds []string, naik bool, phLimit int) string {
	query := `
	SELECT ` + articleColumns + `
	FROM articles
	JOIN authors AS author ON author.id = articles.author_id`

	if len(conds) > 0 {
		query += "\n\tWHERE " + strings.Join(conds, "\n\t  AND ")
	}

	urut := "\n\tORDER BY articles.created_at DESC, articles.id DESC"
	if naik {
		urut = "\n\tORDER BY articles.created_at ASC, articles.id ASC"
	}
	return query + urut + fmt.Sprintf("\n\tLIMIT $%d", phLimit)
}

func bangunLateral(conds []string, naik bool, phNama, phLimit int) string {
	dalam := append([]string{"articles.author_id = author.id"}, conds...)

	urutDalam := "ORDER BY articles.created_at DESC, articles.id DESC"
	urutLuar := "ORDER BY a.created_at DESC, a.id DESC"
	if naik {
		urutDalam = "ORDER BY articles.created_at ASC, articles.id ASC"
		urutLuar = "ORDER BY a.created_at ASC, a.id ASC"
	}

	return fmt.Sprintf(`
	SELECT %s
	FROM authors AS author
	CROSS JOIN LATERAL (
		SELECT articles.id, articles.author_id, articles.title, articles.body,
		       articles.created_at, articles.updated_at
		FROM articles
		WHERE %s
		%s
		LIMIT $%d
	) AS a
	WHERE lower(author.name) LIKE lower($%d) ESCAPE '\'
	%s
	LIMIT $%d`,
		lateralColumns,
		strings.Join(dalam, "\n\t\t  AND "),
		urutDalam, phLimit,
		phNama,
		urutLuar, phLimit)
}

func (r *Repository) SelectArticles(ctx context.Context, f ArticleFilter) ([]Article, error) {
	query, args := buildSelectArticles(f)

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

func (r *Repository) UpdateArticle(ctx context.Context, id string, in UpdateInput) (Article, error) {
	const query = `
	WITH updated AS (
		UPDATE articles
		SET title = COALESCE($1, title),
		    body  = COALESCE($2, body)
		WHERE id = $3
		RETURNING *
	)
	SELECT article.id, article.author_id, author.name,
	       article.title, article.body, article.created_at, article.updated_at
	FROM updated AS article
	JOIN authors AS author ON author.id = article.author_id`

	var data Article
	err := r.DB.QueryRowContext(ctx, query, in.Title, in.Body, id).
		Scan(&data.ID, &data.Author.ID, &data.Author.Name, &data.Title, &data.Body, &data.CreatedAt, &data.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Article{}, &errArticleNotFound
	}
	if err != nil {
		return Article{}, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal mengubah artikel",
			Err:     err,
		}
	}
	return data, nil
}

func (r *Repository) SelectArticleByID(ctx context.Context, id string) (Article, error) {
	const query = `
	SELECT ` + articleColumns + `
	FROM articles
	JOIN authors AS author ON author.id = articles.author_id
	WHERE articles.id = $1`

	var data Article
	err := r.DB.QueryRowContext(ctx, query, id).
		Scan(&data.ID, &data.Author.ID, &data.Author.Name, &data.Title, &data.Body, &data.CreatedAt, &data.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Article{}, &errArticleNotFound
	}
	if err != nil {
		return Article{}, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal mengambil artikel",
			Err:     err,
		}
	}
	return data, nil
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\`)
	s = strings.ReplaceAll(s, "%", `\%`)
	s = strings.ReplaceAll(s, "_", `\_`)
	return s
}
