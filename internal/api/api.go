package api

import (
	"github.com/go-chi/chi/v5"
	"io/fs"
	"net/http"
)

// Handler only serves bundled demo assets. No user media or identity is accepted.
func Handler(assets fs.FS) http.Handler {
	r := chi.NewRouter()
	r.Get("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Handle("/*", http.FileServerFS(assets))
	return r
}
