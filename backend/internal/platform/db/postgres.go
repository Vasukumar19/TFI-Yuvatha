package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect creates a pgx connection pool with default pool sizing and retries ping for cold-start databases.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	return ConnectWithPool(ctx, databaseURL, 16)
}

// ConnectWithPool creates a pgx connection pool with the requested max connection count.
// Retries up to 5 times with a 15s per-attempt ping so serverless databases (e.g. Neon free tier)
// have time to wake from scale-to-zero without leaving the server running with a nil pool.
func ConnectWithPool(ctx context.Context, databaseURL string, maxConns int32) (*pgxpool.Pool, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is empty")
	}
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	if maxConns <= 0 {
		maxConns = 32
	}
	cfg.MaxConns = maxConns
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	backoffs := []time.Duration{0, 1 * time.Second, 2 * time.Second, 4 * time.Second, 6 * time.Second}
	var lastErr error
	for _, wait := range backoffs {
		if wait > 0 {
			select {
			case <-ctx.Done():
				pool.Close()
				return nil, fmt.Errorf("ping postgres cancelled: %w", ctx.Err())
			case <-time.After(wait):
			}
		}
		pingCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		lastErr = pool.Ping(pingCtx)
		cancel()
		if lastErr == nil {
			return pool, nil
		}
	}
	pool.Close()
	return nil, fmt.Errorf("ping postgres after %d attempts: %w", len(backoffs), lastErr)
}