package authors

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

func (h *Handler) PostAuthor(w http.ResponseWriter, r *http.Request) {
	var req Input
	if err := httpx.Bind(r.Body, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}

	data, err := h.Svc.AddAuthor(r.Context(), req)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Berhasil menambahkan author", data)
}

func (h *Handler) GetAuthors(w http.ResponseWriter, r *http.Request) {
	data, err := h.Svc.FetchAuthors(r.Context(), r.URL.Query().Get("nama"))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteResponse(w, http.StatusOK, "Berhasil mengambil data author", data)
}
