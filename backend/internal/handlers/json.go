package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON sends any Go value as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // keep "<", ">" and "&" readable instead of \u003c etc.
	if err := enc.Encode(v); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}

// writeError sends {"error": "..."} so the frontend always gets the same error shape.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
