package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	uniqueShortCode = "urls_short_code_key"
)

// Storage хранит соответствия URL в PostgreSQL.
type Storage struct {
	pool *pgxpool.Pool
}

// New создает хранилище на основе существующего пула соединений PostgreSQL.
func New(pool *pgxpool.Pool) *Storage {
	return &Storage{pool: pool}
}

// Connect создает пул соединений PostgreSQL и проверяет доступность базы.
func Connect(ctx context.Context, dsn string) (*Storage, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create pg pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return New(pool), nil
}

// Close закрывает пул соединений PostgreSQL.
func (s *Storage) Close() {
	s.pool.Close()
}

// GetOrCreate атомарно возвращает существующий код или сохраняет новое соответствие.
func (s *Storage) GetOrCreate(ctx context.Context, originalURL, candidateCode string) (string, bool, error) {
	code, found, err := s.findCodeByOriginalURL(ctx, originalURL)
	if err != nil {
		return "", false, err
	}
	if found {
		return code, false, nil
	}

	const query = `
		INSERT INTO urls (original_url, short_code)
		VALUES ($1, $2)
		ON CONFLICT (original_url) DO NOTHING
		RETURNING short_code
	`

	var insertedCode string
	err = s.pool.QueryRow(ctx, query, originalURL, candidateCode).Scan(&insertedCode)
	if err == nil {
		return insertedCode, true, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		code, found, err := s.findCodeByOriginalURL(ctx, originalURL)
		if err != nil {
			return "", false, err
		}
		if found {
			return code, false, nil
		}
		return "", false, fmt.Errorf("insert url mapping returned no rows")
	}

	if isUniqueViolation(err, uniqueShortCode) {
		return "", false, domain.ErrCodeCollision
	}

	return "", false, fmt.Errorf("insert url mapping: %w", err)
}

// GetByCode возвращает оригинальный URL по короткому коду.
func (s *Storage) GetByCode(ctx context.Context, code string) (string, error) {
	const query = `SELECT original_url FROM urls WHERE short_code = $1`

	var originalURL string
	err := s.pool.QueryRow(ctx, query, code).Scan(&originalURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("select original url by code: %w", err)
	}

	return originalURL, nil
}

func (s *Storage) findCodeByOriginalURL(ctx context.Context, originalURL string) (string, bool, error) {
	const query = `SELECT short_code FROM urls WHERE original_url = $1`

	var code string
	err := s.pool.QueryRow(ctx, query, originalURL).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("select short code by original url: %w", err)
	}

	return code, true, nil
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == constraint
}
