// A small helper that runs every .sql file in ./migrations in name order
// (001_..., 002_...). Run it from the backend folder: go run ./cmd/migrate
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

	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		log.Fatal(err)
	}
	sort.Strings(files)

	for _, file := range files {
		sql, err := os.ReadFile(file)
		if err != nil {
			log.Fatal(err)
		}
		// Exec with no arguments uses Postgres' "simple protocol",
		// which allows many statements in one string (a whole .sql file).
		if _, err := conn.Exec(ctx, string(sql)); err != nil {
			log.Fatalf("%s: %v", file, err)
		}
		log.Printf("applied %s", file)
	}
}
