// Package db creates the Postgres connection pool.
package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens a connection pool and checks that the database answers.
// A pool keeps a few connections open and reuses them, so each HTTP request
// does not have to open a new (slow, TLS) connection to Neon.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	// pgxpool.New does not connect yet, so Ping to fail fast on a bad URL.
	// Neon may need a few seconds to wake up a suspended database.
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}
