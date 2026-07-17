package config

import (
	"flag"
	"os"
	"testing"
	"time"
)

func TestLoadReturnsErrorForInvalidIntegerEnv(t *testing.T) {
	withIsolatedFlags(t)
	t.Setenv("MAX_ATTEMPTS", "not-an-int")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadReturnsErrorForInvalidBaseURL(t *testing.T) {
	withIsolatedFlags(t)
	t.Setenv("BASE_URL", "ftp://example.com")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadReadsTimeoutsFromEnv(t *testing.T) {
	withIsolatedFlags(t)
	t.Setenv("READ_TIMEOUT_SECONDS", "7")
	t.Setenv("WRITE_TIMEOUT_SECONDS", "11")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.ReadTimeout != 7*time.Second {
		t.Fatalf("unexpected read timeout: %s", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout != 11*time.Second {
		t.Fatalf("unexpected write timeout: %s", cfg.WriteTimeout)
	}
}

func withIsolatedFlags(t *testing.T) {
	t.Helper()

	oldCommandLine := flag.CommandLine
	oldArgs := os.Args

	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	os.Args = []string{"test"}

	t.Cleanup(func() {
		flag.CommandLine = oldCommandLine
		os.Args = oldArgs
	})
}
