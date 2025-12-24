package handlers

import (
	"net/http"
	"path/filepath"
)

// ServePage serves static HTML files
func ServePage(filename string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join("static", filename))
	}
}
