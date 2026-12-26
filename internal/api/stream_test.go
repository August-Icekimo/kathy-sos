package api

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"math"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

func TestStream(t *testing.T) {
	h := Handler(fstest.MapFS{})
	const path = "/tones/binaural/200/18000,6,0/"
	for _, tt := range []struct {
		url    string
		status int
	}{
		{path + "2930.m4s", 404}, {path + "-1.m4s", 404}, {path + "file", 404},
		{"/tones/binaural/200/18001,6,0/index.m3u8", 400},
		{"/tones/binaural/200/1,6,1/index.m3u8", 400},
		{"/tones/binaural/200/3,6,0;3,8,2/index.m3u8", 200},
		{path + "index.m3u8", 200}, {path + "2929.m4s", 200},
	} {
		req := httptest.NewRequest("GET", tt.url, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tt.status {
			t.Fatal(tt, w.Code, w.Body.Len())
		}
		if tt.url == path+"index.m3u8" && (!strings.HasSuffix(w.Body.String(), "2929.m4s\n#EXT-X-ENDLIST\n") || strings.Count(w.Body.String(), "#EXTINF:") != 2930) {
			t.Fatal("bad playlist")
		}
	}
	req := httptest.NewRequest("GET", path+"0.m4s", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestConcurrentStream(t *testing.T) {
	h := Handler(fstest.MapFS{})
	const path = "/tones/binaural/200/5,10,0;5,16,4;5,6,4/"
	var wg sync.WaitGroup
	var pieces [2][4][]byte
	for i := range pieces {
		for j, name := range []string{"init.mp4", "0.m4s", "1.m4s", "2.m4s"} {
			wg.Go(func() {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequest("GET", path+name, nil))
				if w.Code != 200 {
					t.Errorf("%s: %d", name, w.Code)
				}
				pieces[i][j] = w.Body.Bytes()
			})
		}
	}
	wg.Wait()
	for i := range pieces[0] {
		if !bytes.Equal(pieces[0][i], pieces[1][i]) {
			t.Fatal("inconsistent segment", i)
		}
	}
	// Decode concatenated fragments and compare to the continuous reference,
	// including the two cuts, both of which occur during frequency ramps.
	cmd := exec.Command("ffmpeg", "-v", "error", "-i", "pipe:0", "-f", "s16le", "pipe:1")
	cmd.Stdin = bytes.NewReader(bytes.Join(pieces[0][:], nil))
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	ref, err := io.ReadAll(demoFile("binaural", "200", "5,10,0;5,16,4;5,6,4"))
	if err != nil {
		t.Fatal(err)
	}
	ref = ref[44:]
	if len(out) < len(ref) || len(out) >= len(ref)+4096 {
		t.Fatal("duration", len(out), len(ref))
	}
	for start := 0; start < len(ref); start += 4096 {
		var sum float64
		for i := start; i < min(start+4096, len(ref)); i += 2 {
			diff := float64(int16(binary.LittleEndian.Uint16(out[i:]))) - float64(int16(binary.LittleEndian.Uint16(ref[i:])))
			sum += diff * diff
		}
		if rms := math.Sqrt(sum / 2048); rms > 250 {
			t.Fatalf("frame %d RMS error %.1f", start/4, rms)
		}
	}
}

func TestCancelledStream(t *testing.T) {
	h := Handler(fstest.MapFS{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequestWithContext(ctx, "GET", "/tones/monaural/200/60,6,0/0.m4s", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}
