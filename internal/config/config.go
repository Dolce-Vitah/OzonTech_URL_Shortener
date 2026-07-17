package config

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
)

// Config содержит настройки приложения из переменных окружения и флагов запуска.
type Config struct {
	HTTPAddr     string
	BaseURL      string
	StorageType  string
	PostgresDSN  string
	MaxAttempts  int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// Load читает конфигурацию из переменных окружения и флагов запуска.
func Load() (Config, error) {
	maxAttempts, err := getEnvInt("MAX_ATTEMPTS", 5)
	if err != nil {
		return Config{}, err
	}
	readTimeout, err := getEnvDurationSeconds("READ_TIMEOUT_SECONDS", 5*time.Second)
	if err != nil {
		return Config{}, err
	}
	writeTimeout, err := getEnvDurationSeconds("WRITE_TIMEOUT_SECONDS", 10*time.Second)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTPAddr:     getEnv("HTTP_ADDR", ":8080"),
		BaseURL:      getEnv("BASE_URL", "http://localhost:8080"),
		StorageType:  getEnv("STORAGE_TYPE", "memory"),
		PostgresDSN:  os.Getenv("POSTGRES_DSN"),
		MaxAttempts:  maxAttempts,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}

	flag.StringVar(&cfg.HTTPAddr, "http-addr", cfg.HTTPAddr, "HTTP server address")
	flag.StringVar(&cfg.BaseURL, "base-url", cfg.BaseURL, "public base URL")
	flag.StringVar(&cfg.StorageType, "storage", cfg.StorageType, "storage type: memory or postgres")
	flag.StringVar(&cfg.PostgresDSN, "postgres-dsn", cfg.PostgresDSN, "PostgreSQL DSN")
	flag.IntVar(&cfg.MaxAttempts, "max-attempts", cfg.MaxAttempts, "max short code generation attempts")
	flag.DurationVar(&cfg.ReadTimeout, "read-timeout", cfg.ReadTimeout, "HTTP read timeout")
	flag.DurationVar(&cfg.WriteTimeout, "write-timeout", cfg.WriteTimeout, "HTTP write timeout")
	flag.Parse()

	if err := validateBaseURL(cfg.BaseURL); err != nil {
		return Config{}, err
	}
	if cfg.StorageType != "memory" && cfg.StorageType != "postgres" {
		return Config{}, fmt.Errorf("unsupported storage type %q", cfg.StorageType)
	}
	if cfg.StorageType == "postgres" && cfg.PostgresDSN == "" {
		return Config{}, fmt.Errorf("postgres dsn is required for postgres storage")
	}
	if cfg.MaxAttempts <= 0 {
		return Config{}, fmt.Errorf("max attempts must be positive")
	}
	if cfg.ReadTimeout <= 0 {
		return Config{}, fmt.Errorf("read timeout must be positive")
	}
	if cfg.WriteTimeout <= 0 {
		return Config{}, fmt.Errorf("write timeout must be positive")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}

	return parsed, nil
}

func getEnvDurationSeconds(key string, fallback time.Duration) (time.Duration, error) {
	value, err := getEnvInt(key, int(fallback/time.Second))
	if err != nil {
		return 0, err
	}
	return time.Duration(value) * time.Second, nil
}

func validateBaseURL(rawURL string) error {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("base url is invalid: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("base url must use http or https")
	}
	if parsed.Host == "" {
		return fmt.Errorf("base url must include host")
	}
	return nil
}
