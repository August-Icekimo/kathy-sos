package api

import (
	"github.com/go-chi/chi/v5"
	"io/fs"
	"net/http"
	"path"
)

// Handler serves bundled assets and generated test tones. No user media or identity is accepted.
func Handler(assets fs.FS) http.Handler {
	r := chi.NewRouter()
	r.Get("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Get("/demo.wav", demoTone)
	r.Head("/demo.wav", demoTone)
	stream := demoStream(make(chan struct{}, 4))
	r.Get("/tones/{mode}/{center}/{stages}/{part}", stream)
	r.Head("/tones/{mode}/{center}/{stages}/{part}", stream)
	files := http.FileServerFS(assets)
	r.HandleFunc("/hls/*", func(w http.ResponseWriter, r *http.Request) {
		switch path.Ext(r.URL.Path) {
		case ".m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		case ".mp4", ".m4s":
			w.Header().Set("Content-Type", "audio/mp4")
		}
		files.ServeHTTP(w, r)
	})
	r.Handle("/*", files)
	return r
}
