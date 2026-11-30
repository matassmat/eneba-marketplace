// Checks that every product and banner image URL in the database still works.
// It sends an HTTP HEAD request (asks only for the headers, not the image itself)
// and prints OK or BROKEN for each one. Run: go run ./cmd/checkimages
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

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

	// Both tables in one list. UNION ALL just appends the second result to the first.
	rows, err := conn.Query(ctx, `
		SELECT 'product', name, image_url FROM products
		UNION ALL
		SELECT 'banner', title, image_url FROM banners
		ORDER BY 1 DESC, 2`)
	if err != nil {
		log.Fatalf("query: %v", err)
	}
	defer rows.Close()

	client := &http.Client{Timeout: 10 * time.Second} // never hang on a slow server
	ok, broken := 0, 0

	for rows.Next() {
		var kind, name, url string
		if err := rows.Scan(&kind, &name, &url); err != nil {
			log.Fatal(err)
		}

		result := check(client, url)
		if result == "" {
			ok++
			fmt.Printf("OK      %-7s %s\n", kind, name)
		} else {
			broken++
			fmt.Printf("BROKEN  %-7s %s  (%s)  %s\n", kind, name, result, url)
		}
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n%d OK, %d BROKEN\n", ok, broken)
	if broken > 0 {
		os.Exit(1) // non-zero exit code = "something is wrong" for scripts/CI
	}
}

// check returns "" if the URL answers 2xx with an image, otherwise the reason.
// Redirects are followed automatically by http.Client.
func check(client *http.Client, url string) string {
	resp, err := client.Head(url)
	if err != nil {
		return err.Error() // DNS error, timeout, connection refused, ...
	}
	resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return resp.Status // e.g. "404 Not Found"
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "image/") {
		return "not an image: " + ct // e.g. an HTML error page returned with 200
	}
	return ""
}
