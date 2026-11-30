// Applies database migrations: every .sql file in ./migrations, in name order
// (001_..., 002_...), each one ONLY ONCE. Applied files are recorded in the
// schema_migrations table. Run from the backend folder: go run ./cmd/migrate
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/matassmat/eneba-marketplace/backend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	// The bookkeeping table: one row per migration file that has been applied.
	_, err = conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,                  -- file name, e.g. "001_schema.sql"
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`)
	if err != nil {
		log.Fatalf("create schema_migrations: %v", err)
	}

	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		log.Fatal(err)
	}
	sort.Strings(files)

	applied := 0
	for _, file := range files {
		version := filepath.Base(file)

		var done bool
		err := conn.QueryRow(ctx,
			"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", version).Scan(&done)
		if err != nil {
			log.Fatalf("check %s: %v", version, err)
		}
		if done {
			continue // already applied earlier, never run it again
		}

		sql, err := os.ReadFile(file)
		if err != nil {
			log.Fatal(err)
		}
		if err := apply(ctx, conn, version, string(sql)); err != nil {
			log.Fatalf("%s: %v", version, err)
		}
		log.Printf("applied %s", version)
		applied++
	}
	log.Printf("done: %d new migration(s) applied", applied)
}

// apply runs one migration file and records it, inside ONE transaction:
// either both happen, or (on any error) neither does, so a half-applied
// migration is never marked as done.
func apply(ctx context.Context, conn *pgx.Conn, version, sql string) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // does nothing if Commit already succeeded

	// Exec with no arguments uses Postgres' "simple protocol",
	// which allows many statements in one string (a whole .sql file).
	if _, err := tx.Exec(ctx, sql); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
