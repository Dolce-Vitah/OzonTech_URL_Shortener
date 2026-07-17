package memory

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
)

func TestGetOrCreateCreatesAndReturnsExisting(t *testing.T) {
	storage := New()
	ctx := context.Background()

	code, created, err := storage.GetOrCreate(ctx, "https://example.com", "AAAAAAAAAA")
	if err != nil {
		t.Fatalf("GetOrCreate returned error: %v", err)
	}
	if code != "AAAAAAAAAA" || !created {
		t.Fatalf("unexpected first result: code=%s created=%v", code, created)
	}

	code, created, err = storage.GetOrCreate(ctx, "https://example.com", "BBBBBBBBBB")
	if err != nil {
		t.Fatalf("GetOrCreate returned error: %v", err)
	}
	if code != "AAAAAAAAAA" || created {
		t.Fatalf("expected existing code, got code=%s created=%v", code, created)
	}
}

func TestGetOrCreateReturnsCollision(t *testing.T) {
	storage := New()
	ctx := context.Background()

	_, _, err := storage.GetOrCreate(ctx, "https://a.example", "AAAAAAAAAA")
	if err != nil {
		t.Fatalf("GetOrCreate returned error: %v", err)
	}

	_, _, err = storage.GetOrCreate(ctx, "https://b.example", "AAAAAAAAAA")
	if !errors.Is(err, domain.ErrCodeCollision) {
		t.Fatalf("expected ErrCodeCollision, got %v", err)
	}
}

func TestGetByCodeReturnsNotFound(t *testing.T) {
	storage := New()

	_, err := storage.GetByCode(context.Background(), "AAAAAAAAAA")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestConcurrentGetOrCreateSameURL(t *testing.T) {
	storage := New()
	ctx := context.Background()

	const workers = 50
	var wg sync.WaitGroup
	results := make(chan string, workers)
	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, _, err := storage.GetOrCreate(ctx, "https://example.com", "AAAAAAAAAA")
			if err != nil {
				errs <- err
				return
			}
			results <- code
		}()
	}

	wg.Wait()
	close(results)
	close(errs)

	for err := range errs {
		t.Fatalf("unexpected error: %v", err)
	}
	for code := range results {
		if code != "AAAAAAAAAA" {
			t.Fatalf("unexpected code: %s", code)
		}
	}
}
