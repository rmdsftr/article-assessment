package server

import (
	"database/sql"
	"kumparan/internal/articles"
	"kumparan/internal/authors"
	"net/http"
)

func Routes(db *sql.DB) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	articleRepo := articles.NewRepository(db)
	articleSvc := articles.NewService(articleRepo)
	articleHandler := articles.NewHandler(articleSvc)

	mux.HandleFunc("POST /articles", articleHandler.PostArticle)
	mux.HandleFunc("GET /articles", articleHandler.GetArticles)
	mux.HandleFunc("GET /articles/{id}", articleHandler.GetArticle)
	mux.HandleFunc("PATCH /articles/{id}", articleHandler.PatchArticle)

	authorRepo := authors.NewRepository(db)
	authorSvc := authors.NewService(authorRepo)
	authorHandler := authors.NewHandler(authorSvc)

	mux.HandleFunc("POST /authors", authorHandler.PostAuthor)
	mux.HandleFunc("GET /authors", authorHandler.GetAuthors)

	return mux
}
