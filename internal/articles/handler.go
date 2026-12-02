package articles

import (
	"kumparan/internal/httpx"
	"kumparan/internal/pagination"
	"net/http"
)

type Handler struct {
	Svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{
		Svc: svc,
	}
}

func (h *Handler) PostArticle(w http.ResponseWriter, r *http.Request) {
	var req Input
	if err := httpx.Bind(http.MaxBytesReader(w, r.Body, 1<<20), &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	data, err := h.Svc.AddArticle(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteResponse(w, http.StatusCreated, "Artikel berhasil ditambahkan", data)
}

func (h *Handler) GetArticles(w http.ResponseWriter, r *http.Request) {
	limit, err := pagination.ParseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	var before *pagination.Cursor
	if raw := r.URL.Query().Get("before"); raw != "" {
		c, err := pagination.Decode(raw)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		before = &c
	}

	var after *pagination.Cursor
	if raw := r.URL.Query().Get("after"); raw != "" {
		c, err := pagination.Decode(raw)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		after = &c
	}

	if before != nil && after != nil {
		httpx.WriteError(w, &errQueryCursor)
		return
	}

	data, err := h.Svc.FetchArticles(r.Context(), ArticleFilter{
		Limit:      limit,
		Before:     before,
		After:      after,
		Search:     r.URL.Query().Get("q"),
		AuthorID:   r.URL.Query().Get("author_id"),
		AuthorName: r.URL.Query().Get("author"),
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteResponse(w, http.StatusOK, "Berhasil mengambil list artikel", data)
}

func (h *Handler) PatchArticle(w http.ResponseWriter, r *http.Request) {
	var req UpdateInput
	if err := httpx.Bind(http.MaxBytesReader(w, r.Body, 1<<20), &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	data, err := h.Svc.EditArticle(r.Context(), r.PathValue("id"), req)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteResponse(w, http.StatusOK, "Artikel berhasil diubah", data)
}

func (h *Handler) GetArticle(w http.ResponseWriter, r *http.Request) {
	data, err := h.Svc.FetchArticle(r.Context(), r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteResponse(w, http.StatusOK, "Berhasil mengambil artikel", data)
}
