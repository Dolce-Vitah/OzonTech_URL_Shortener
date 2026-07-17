package memory

import (
	"context"
	"sync"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
)

// Storage хранит соответствия URL в памяти и безопасен для конкурентного доступа.
type Storage struct {
	mu             sync.RWMutex
	originalToCode map[string]string
	codeToOriginal map[string]string
}

// New создает пустое in-memory хранилище.
func New() *Storage {
	return &Storage{
		originalToCode: make(map[string]string),
		codeToOriginal: make(map[string]string),
	}
}

// GetOrCreate атомарно возвращает существующий код или сохраняет новое соответствие.
func (s *Storage) GetOrCreate(ctx context.Context, originalURL, candidateCode string) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if code, ok := s.originalToCode[originalURL]; ok {
		return code, false, nil
	}

	if existingURL, ok := s.codeToOriginal[candidateCode]; ok && existingURL != originalURL {
		return "", false, domain.ErrCodeCollision
	}

	s.originalToCode[originalURL] = candidateCode
	s.codeToOriginal[candidateCode] = originalURL

	return candidateCode, true, nil
}

// GetByCode возвращает оригинальный URL по короткому коду.
func (s *Storage) GetByCode(ctx context.Context, code string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	originalURL, ok := s.codeToOriginal[code]
	if !ok {
		return "", domain.ErrNotFound
	}

	return originalURL, nil
}
