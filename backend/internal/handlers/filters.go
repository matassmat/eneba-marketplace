package handlers

import (
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FilterHandler struct {
	DB *pgxpool.Pool
}

type FilterOptions struct {
	Platforms []string `json:"platforms"`
	Regions   []string `json:"regions"`
	Types     []string `json:"types"`
}

// Unique sorted values per column
const filterOptionsQuery = `
SELECT
    COALESCE((SELECT array_agg(DISTINCT platform ORDER BY platform) FROM products), '{}') AS platforms,
    COALESCE((SELECT array_agg(DISTINCT region   ORDER BY region)   FROM products), '{}') AS regions,
    COALESCE((SELECT array_agg(DISTINCT type     ORDER BY type)     FROM products), '{}') AS types`

// GET /api/filters
func (h *FilterHandler) Get(w http.ResponseWriter, r *http.Request) {
	var opts FilterOptions
	err := h.DB.QueryRow(r.Context(), filterOptionsQuery).Scan(&opts.Platforms, &opts.Regions, &opts.Types)
	if err != nil {
		log.Printf("filters: %v", err)
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, opts)
}
