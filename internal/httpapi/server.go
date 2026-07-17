package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/service"
)

// URLService описывает сценарии, необходимые HTTP-обработчикам.
type URLService interface {
	Shorten(ctx context.Context, originalURL string) (service.ShortenResult, error)
	Resolve(ctx context.Context, code string) (string, error)
}

// Handler предоставляет HTTP API сервиса сокращения ссылок.
type Handler struct {
	service URLService
	baseURL string
}

// NewHandler создает HTTP-обработчик с публичным base URL для ответов.
func NewHandler(service URLService, baseURL string) *Handler {
	return &Handler{
		service: service,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// Routes возвращает все HTTP-маршруты сервиса.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/urls", h.createShortURL)
	mux.HandleFunc("GET /{code}", h.resolveURL)
	mux.HandleFunc("GET /health", h.health)
	return mux
}

type createRequest struct {
	URL string `json:"url"`
}

type createResponse struct {
	URL      string `json:"url"`
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
}

type resolveResponse struct {
	URL string `json:"url"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) createShortURL(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req createRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	result, err := h.service.Shorten(r.Context(), req.URL)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	status := http.StatusOK
	if result.Created {
		status = http.StatusCreated
		w.Header().Set("Location", h.shortURL(result.Code))
	}

	writeJSON(w, status, createResponse{
		URL:      req.URL,
		Code:     result.Code,
		ShortURL: h.shortURL(result.Code),
	})
}

func (h *Handler) resolveURL(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	originalURL, err := h.service.Resolve(r.Context(), code)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resolveResponse{URL: originalURL})
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) shortURL(code string) string {
	return h.baseURL + "/" + code
}

func (h *Handler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidURL):
		writeError(w, http.StatusBadRequest, "invalid url")
	case errors.Is(err, domain.ErrInvalidCode):
		writeError(w, http.StatusBadRequest, "invalid short code")
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "short code not found")
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
