package authors

import (
	"context"
	"database/sql"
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

func (r *Repository) InsertAuthor(ctx context.Context, name string) (Author, error) {
	const query = `INSERT INTO authors (id,name) VALUES ($1,$2) RETURNING id, name`
	authorID, err := id.UUIDv7()
	if err != nil {
		return Author{}, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal membuat ID author",
			Err:     err,
		}
	}

	var res Author
	if err := r.DB.QueryRowContext(ctx, query, authorID, name).Scan(&res.ID, &res.Name); err != nil {
		return Author{}, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal mendapatkan data input author",
			Err:     err,
		}
	}
	return res, nil
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "%", `\%`)
	s = strings.ReplaceAll(s, "_", `\_`)
	return s
}

func (r *Repository) SelectAuthors(ctx context.Context, nama string) ([]Author, error) {
	const queryAll = `
	SELECT id, name
	FROM authors
	ORDER BY lower(name), id`

	const querySearch = `
	SELECT id, name
	FROM authors
	WHERE lower(name) LIKE lower($1) ESCAPE '\'
	ORDER BY lower(name), id`

	query := queryAll
	var args []any
	if nama != "" {
		query = querySearch
		args = append(args, "%"+escapeLike(nama)+"%")
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal mengambil list authors",
			Err:     err,
		}
	}
	defer rows.Close()

	list := []Author{}
	for rows.Next() {
		var a Author
		if err := rows.Scan(&a.ID, &a.Name); err != nil {
			return nil, &httpx.AppError{
				Kind:    httpx.KindInternalServer,
				Message: "Gagal membaca data author",
				Err:     err,
			}
		}
		list = append(list, a)
	}

	if err := rows.Err(); err != nil {
		return nil, &httpx.AppError{
			Kind:    httpx.KindInternalServer,
			Message: "Gagal membaca data author",
			Err:     err,
		}
	}
	return list, nil
}
