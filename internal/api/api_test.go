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
		{"/api/library", "", 404, ""},
		{"/.kathy/library.json", "", 404, ""},
		{"/.kathy/library.sqlite", "", 404, ""},
		{"/.kathy/library.sqlite-wal", "", 404, ""},
		{"/.kathy/library.sqlite-shm", "", 404, ""},
		{"/.kathy/sources.json", "", 404, ""},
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

func TestDemoRange(t *testing.T) {
	h := Handler(fstest.MapFS{})
	const path = "/demo.wav?mode=binaural&center=200&stages="
	for _, tt := range []struct {
		stages, span string
		code         int
		body         string
	}{
		{"18000,6,0", "bytes=0-3", 206, "RIFF"},
		{"18000,6,0", "bytes=3456000040-3456000043", 206, string(make([]byte, 4))},
		{"18000,6,0", "bytes=3456000044-", 416, ""},
		{"1,6,0%3B3,10,3", "bytes=8-11", 206, "WAVE"},
		{"18001,6,0", "", 400, ""},
		{"1,6,1", "", 400, ""},
		{"1,NaN,0", "", 400, ""},
		{"1,6", "", 400, ""},
		{"1,6,0&path=other", "", 400, ""},
	} {
		req := httptest.NewRequest("GET", path+tt.stages, nil)
		if tt.span != "" {
			req.Header.Set("Range", tt.span)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tt.code || (tt.body != "" && w.Body.String() != tt.body) {
			t.Fatal(tt, w.Code, w.Body.Len())
		}
	}
	req := httptest.NewRequest("HEAD", path+"18000,6,0", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 || w.Header().Get("Content-Length") != "3456000044" || w.Body.Len() != 0 {
		t.Fatal(w.Code, w.Header())
	}
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
