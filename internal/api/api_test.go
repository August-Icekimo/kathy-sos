package api

import (
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	h := Handler(fstest.MapFS{"index.html": {Data: []byte("Kathy")}, "tone.wav": {Data: []byte("RIFFdata")}})
	for _, tt := range []struct {
		path, span string
		code       int
		body       string
	}{
		{"/api/health", "", 200, `{"status":"ok"}`},
		{"/", "", 200, "Kathy"},
		{"/tone.wav", "bytes=0-3", 206, "RIFF"},
		{"/api/media", "", 404, ""},
	} {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			if tt.span != "" {
				req.Header.Set("Range", tt.span)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tt.code || (tt.body != "" && w.Body.String() != tt.body) {
				t.Fatalf("%d %q", w.Code, w.Body.String())
			}
		})
	}
}
