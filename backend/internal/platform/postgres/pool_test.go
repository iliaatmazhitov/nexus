package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/iliaatmazhitov/nexus/internal/platform/postgres"
)

func TestNewPoolInvalidTimeout(t *testing.T) {
	for _, timeout := range []time.Duration{0, -time.Second} {
		t.Run(timeout.String(), func(t *testing.T) {
			pool, err := postgres.NewPool(context.Background(), "", timeout)

			if pool != nil {
				pool.Close()
				t.Error("pool: got non-nil, want nil")
			}
			if !errors.Is(err, postgres.ErrInvalidTimeout) {
				t.Errorf("error: got %v, want %v", err, postgres.ErrInvalidTimeout)
			}
		})
	}
}

func TestNewPoolInvalidDSN(t *testing.T) {
	const (
		secret = "password_must_not_leak"
		dsn    = "postgres://nexus:" + secret + "@localhost:invalid/nexus"
	)

	pool, err := postgres.NewPool(context.Background(), dsn, time.Second)
	if pool != nil {
		pool.Close()
		t.Error("pool: got non-nil, want nil")
	}
	if !errors.Is(err, postgres.ErrCreatePool) {
		t.Fatalf("error: got %v, want %v", err, postgres.ErrCreatePool)
	}
	if strings.Contains(err.Error(), secret) ||
		strings.Contains(err.Error(), dsn) {
		t.Error("error contains database credentials")
	}
}
