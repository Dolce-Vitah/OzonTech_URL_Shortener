package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/service"
)

func TestCreateShortURLReturnsCreated(t *testing.T) {
	handler := newTestHandler(true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/urls", strings.NewReader(`{"url":"https://example.com"}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
	if location := rec.Header().Get("Location"); location != "http://localhost:8080/AAAAAAAAAA" {
		t.Fatalf("unexpected Location header: %s", location)
	}
}

func TestCreateShortURLReturnsOKForExisting(t *testing.T) {
	handler := newTestHandler(false)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/urls", strings.NewReader(`{"url":"https://example.com"}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestCreateShortURLRejectsInvalidJSON(t *testing.T) {
	handler := newTestHandler(true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/urls", bytes.NewBufferString(`{"url":`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateShortURLRejectsTrailingJSON(t *testing.T) {
	handler := newTestHandler(true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/urls", strings.NewReader(`{"url":"https://example.com"} {}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestResolveURLReturnsNotFound(t *testing.T) {
	handler := newTestHandler(true)
	req := httptest.NewRequest(http.MethodGet, "/BBBBBBBBBB", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestResolvePublicShortURL(t *testing.T) {
	handler := newTestHandler(true)
	req := httptest.NewRequest(http.MethodGet, "/AAAAAAAAAA", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestResolveURLRejectsInvalidCode(t *testing.T) {
	handler := newTestHandler(true)
	req := httptest.NewRequest(http.MethodGet, "/abc", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func newTestHandler(created bool) http.Handler {
	return NewHandler(fakeURLService{
		shortenResult: service.ShortenResult{Code: "AAAAAAAAAA", Created: created},
		resolveURL:    "https://example.com",
	}, "http://localhost:8080").Routes()
}

func TestHandlerDoesNotExposeInternalErrors(t *testing.T) {
	err := errors.New("database password leaked in error")
	handler := NewHandler(fakeURLService{shortenErr: err}, "http://localhost:8080").Routes()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/urls", strings.NewReader(`{"url":"https://example.com"}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("response exposes internal error: %s", rec.Body.String())
	}
}

type fakeURLService struct {
	shortenResult service.ShortenResult
	shortenErr    error
	resolveURL    string
	resolveErr    error
}

func (s fakeURLService) Shorten(context.Context, string) (service.ShortenResult, error) {
	return s.shortenResult, s.shortenErr
}

func (s fakeURLService) Resolve(_ context.Context, code string) (string, error) {
	if s.resolveErr != nil {
		return "", s.resolveErr
	}
	if len(code) != 10 {
		return "", domain.ErrInvalidCode
	}
	if code != "AAAAAAAAAA" {
		return "", domain.ErrNotFound
	}
	return s.resolveURL, nil
}
