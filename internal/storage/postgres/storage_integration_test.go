package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
)

func TestStorageIntegrationGetOrCreate(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN is not set")
	}

	ctx := context.Background()
	storage, err := Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Connect returned error: %v", err)
	}
	t.Cleanup(storage.Close)

	if err := prepareTestTable(ctx, storage); err != nil {
		t.Fatalf("prepare test table: %v", err)
	}

	code, created, err := storage.GetOrCreate(ctx, "https://example.com/a", "AAAAAAAAAA")
	if err != nil {
		t.Fatalf("GetOrCreate returned error: %v", err)
	}
	if code != "AAAAAAAAAA" || !created {
		t.Fatalf("unexpected create result: code=%s created=%v", code, created)
	}

	code, created, err = storage.GetOrCreate(ctx, "https://example.com/a", "BBBBBBBBBB")
	if err != nil {
		t.Fatalf("GetOrCreate existing returned error: %v", err)
	}
	if code != "AAAAAAAAAA" || created {
		t.Fatalf("expected existing code, got code=%s created=%v", code, created)
	}

	_, _, err = storage.GetOrCreate(ctx, "https://example.com/b", "AAAAAAAAAA")
	if !errors.Is(err, domain.ErrCodeCollision) {
		t.Fatalf("expected ErrCodeCollision, got %v", err)
	}
}

func prepareTestTable(ctx context.Context, storage *Storage) error {
	const query = `
		CREATE TABLE IF NOT EXISTS urls (
			id BIGSERIAL PRIMARY KEY,
			original_url TEXT NOT NULL,
			short_code VARCHAR(10) NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			CONSTRAINT urls_original_url_key UNIQUE (original_url),
			CONSTRAINT urls_short_code_key UNIQUE (short_code),
			CONSTRAINT urls_short_code_length_check CHECK (length(short_code) = 10)
		);
		TRUNCATE TABLE urls;
	`

	_, err := storage.pool.Exec(ctx, query)
	return err
}
