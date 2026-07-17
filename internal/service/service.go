package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/shortcode"
)

// Store хранит соответствия между оригинальными URL и короткими кодами.
// GetOrCreate должен выполнять операцию атомарно.
type Store interface {
	GetOrCreate(ctx context.Context, originalURL, candidateCode string) (code string, created bool, err error)
	GetByCode(ctx context.Context, code string) (originalURL string, err error)
}

// CodeGenerator генерирует кандидаты коротких кодов.
// Обработка коллизий остается ответственностью Service.
type CodeGenerator interface {
	Generate() (string, error)
}

// Service содержит сценарии создания и получения коротких ссылок.
type Service struct {
	store       Store
	generator   CodeGenerator
	maxAttempts int
}

// ShortenResult описывает результат создания короткой ссылки.
type ShortenResult struct {
	Code    string
	Created bool
}

// New создает Service и задает лимит попыток генерации при коллизиях.
func New(store Store, generator CodeGenerator, maxAttempts int) *Service {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}

	return &Service{
		store:       store,
		generator:   generator,
		maxAttempts: maxAttempts,
	}
}

// Shorten создает короткий код для originalURL или возвращает уже существующий.
func (s *Service) Shorten(ctx context.Context, originalURL string) (ShortenResult, error) {
	if !isValidURL(originalURL) {
		return ShortenResult{}, domain.ErrInvalidURL
	}

	for attempt := 0; attempt < s.maxAttempts; attempt++ {
		code, err := s.generator.Generate()
		if err != nil {
			return ShortenResult{}, fmt.Errorf("generate short code: %w", err)
		}

		savedCode, created, err := s.store.GetOrCreate(ctx, originalURL, code)
		if err == nil {
			return ShortenResult{
				Code:    savedCode,
				Created: created,
			}, nil
		}

		if errors.Is(err, domain.ErrCodeCollision) {
			continue
		}

		return ShortenResult{}, err
	}

	return ShortenResult{}, domain.ErrTooManyCollisions
}

// Resolve возвращает оригинальный URL по короткому коду.
func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	if err := shortcode.Validate(code); err != nil {
		return "", domain.ErrInvalidCode
	}

	return s.store.GetByCode(ctx, code)
}

func isValidURL(rawURL string) bool {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
