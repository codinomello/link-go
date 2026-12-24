package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/codinomello/link-go/internal/repository"
	"github.com/codinomello/link-go/internal/service"
)

type LinkHandler struct {
	service *service.LinkService
	logger  *slog.Logger
}

func NewLinkHandler(
	service *service.LinkService,
	logger *slog.Logger,
) *LinkHandler {
	return &LinkHandler{
		service: service,
		logger:  logger,
	}
}

func (h *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		URL string `json:"url"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	link, err := h.service.Create(r.Context(), input.URL)

	if errors.Is(err, service.ErrInvalidURL) {
		http.Error(w, "invalid URL", http.StatusBadRequest)
		return
	}

	if err != nil {
		h.logger.ErrorContext(r.Context(), "create link failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(struct {
		Code        string `json:"code"`
		OriginalURL string `json:"original_url"`
	}{link.Code, link.OriginalURL})

	if err != nil {
		h.logger.ErrorContext(r.Context(), "encode response failed", "error", err)
	}
}

func (h *LinkHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	originalURL, err := h.service.Resolve(r.Context(), code)

	if errors.Is(err, repository.ErrLinkNotFound) {
		http.NotFound(w, r)
		return
	}

	if err != nil {
		h.logger.ErrorContext(r.Context(), "resolve link failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func (h *LinkHandler) Find(w http.ResponseWriter, r *http.Request) {
	link, err := h.service.Find(r.Context(), r.PathValue("code"))
	if errors.Is(err, repository.ErrLinkNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.logger.ErrorContext(r.Context(), "find link failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(struct {
		ID          int64     `json:"id"`
		Code        string    `json:"code"`
		OriginalURL string    `json:"original_url"`
		CreatedAt   time.Time `json:"created_at"`
	}{link.ID, link.Code, link.OriginalURL, link.CreatedAt})
	if err != nil {
		h.logger.ErrorContext(r.Context(), "encode response failed", "error", err)
	}
}
