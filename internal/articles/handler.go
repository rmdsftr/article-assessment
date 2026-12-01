package articles

import (
	"kumparan/internal/httpx"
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
	limit := r.URL.Query().Get("limit")
	cursor := r.URL.Query().Get("cursor")

	data, err := h.Svc.FetchArticles(r.Context(), limit, cursor)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteResponse(w, http.StatusOK, "Berhasil mengambil list artikel", data)
}
