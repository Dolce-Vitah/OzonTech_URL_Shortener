package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
)

type fakeStore struct {
	getOrCreate func(ctx context.Context, originalURL, candidateCode string) (string, bool, error)
	getByCode   func(ctx context.Context, code string) (string, error)
}

func (f fakeStore) GetOrCreate(ctx context.Context, originalURL, candidateCode string) (string, bool, error) {
	return f.getOrCreate(ctx, originalURL, candidateCode)
}

func (f fakeStore) GetByCode(ctx context.Context, code string) (string, error) {
	return f.getByCode(ctx, code)
}

type fakeGenerator struct {
	codes []string
	err   error
}

func (g *fakeGenerator) Generate() (string, error) {
	if g.err != nil {
		return "", g.err
	}
	code := g.codes[0]
	g.codes = g.codes[1:]
	return code, nil
}

func TestShortenReturnsCreatedResult(t *testing.T) {
	store := fakeStore{
		getOrCreate: func(_ context.Context, originalURL, candidateCode string) (string, bool, error) {
			if originalURL != "https://example.com" {
				t.Fatalf("unexpected original url: %s", originalURL)
			}
			return candidateCode, true, nil
		},
	}
	svc := New(store, &fakeGenerator{codes: []string{"AAAAAAAAAA"}}, 5)

	result, err := svc.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("Shorten returned error: %v", err)
	}
	if result.Code != "AAAAAAAAAA" || !result.Created {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestShortenRetriesCodeCollision(t *testing.T) {
	calls := 0
	store := fakeStore{
		getOrCreate: func(_ context.Context, _ string, candidateCode string) (string, bool, error) {
			calls++
			if calls == 1 {
				return "", false, domain.ErrCodeCollision
			}
			return candidateCode, true, nil
		},
	}
	svc := New(store, &fakeGenerator{codes: []string{"AAAAAAAAAA", "BBBBBBBBBB"}}, 5)

	result, err := svc.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("Shorten returned error: %v", err)
	}
	if result.Code != "BBBBBBBBBB" {
		t.Fatalf("expected retry code, got %s", result.Code)
	}
}

func TestShortenReturnsTooManyCollisions(t *testing.T) {
	store := fakeStore{
		getOrCreate: func(context.Context, string, string) (string, bool, error) {
			return "", false, domain.ErrCodeCollision
		},
	}
	svc := New(store, &fakeGenerator{codes: []string{"AAAAAAAAAA", "BBBBBBBBBB"}}, 2)

	_, err := svc.Shorten(context.Background(), "https://example.com")
	if !errors.Is(err, domain.ErrTooManyCollisions) {
		t.Fatalf("expected ErrTooManyCollisions, got %v", err)
	}
}

func TestShortenRejectsInvalidURL(t *testing.T) {
	svc := New(fakeStore{}, &fakeGenerator{}, 5)

	_, err := svc.Shorten(context.Background(), "not-a-url")
	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}

func TestResolveRejectsInvalidCode(t *testing.T) {
	svc := New(fakeStore{}, &fakeGenerator{}, 5)

	_, err := svc.Resolve(context.Background(), "abc")
	if !errors.Is(err, domain.ErrInvalidCode) {
		t.Fatalf("expected ErrInvalidCode, got %v", err)
	}
}
