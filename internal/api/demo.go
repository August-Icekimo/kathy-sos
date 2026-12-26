package api

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/August-Icekimo/kathy-sos/internal/hls"
	"github.com/August-Icekimo/kathy-sos/internal/tone"
	"github.com/go-chi/chi/v5"
)

// Both demo routes accept only numeric synthesis parameters and output mode.
// No account, stored plan, filesystem path or media source can be selected.
func allowDemo(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "cross-site request", http.StatusForbidden)
		return false
	}
	return true
}

func demoFile(mode, center, stages string) *io.SectionReader {
	hz, err := strconv.ParseFloat(center, 64)
	if err != nil {
		return nil
	}
	plan := tone.Plan{Center: hz}
	for part := range strings.SplitSeq(stages, ";") {
		fields := strings.SplitN(part, ",", 3)
		if len(fields) != 3 || len(plan.Stages) >= tone.MaxSeconds {
			return nil
		}
		seconds, e1 := strconv.Atoi(fields[0])
		beat, e2 := strconv.ParseFloat(fields[1], 64)
		ramp, e3 := strconv.Atoi(fields[2])
		if e1 != nil || e2 != nil || e3 != nil {
			return nil
		}
		plan.Stages = append(plan.Stages, tone.Stage{Seconds: seconds, Beat: beat, Ramp: ramp})
	}
	file, err := plan.WAV(mode)
	if err != nil {
		return nil
	}
	return file
}

func demoTone(w http.ResponseWriter, r *http.Request) {
	if !allowDemo(w, r) {
		return
	}
	q := r.URL.Query()
	if len(q) != 3 || len(q["center"]) != 1 || len(q["mode"]) != 1 || len(q["stages"]) != 1 {
		http.Error(w, "invalid parameters", 400)
		return
	}
	file := demoFile(q.Get("mode"), q.Get("center"), q.Get("stages"))
	if file == nil {
		http.Error(w, "invalid plan", 400)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	http.ServeContent(w, r, "demo.wav", time.Time{}, file)
}

func demoStream(slots chan struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !allowDemo(w, r) {
			return
		}
		file := demoFile(chi.URLParam(r, "mode"), chi.URLParam(r, "center"), chi.URLParam(r, "stages"))
		if file == nil {
			http.Error(w, "invalid plan", 400)
			return
		}
		name := chi.URLParam(r, "part")
		if name == "index.m3u8" {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			http.ServeContent(w, r, name, time.Time{}, strings.NewReader(hls.Playlist(hls.Samples(file))))
			return
		}
		index, err := strconv.ParseUint(strings.TrimSuffix(name, ".m4s"), 10, 32)
		if name != "init.mp4" && (err != nil || !strings.HasSuffix(name, ".m4s")) {
			http.NotFound(w, r)
			return
		}

		// Release the slot before writing to a potentially slow client.
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			http.Error(w, "encoder busy", 503)
			return
		}
		var data []byte
		if name == "init.mp4" {
			data, err = hls.Init(ctx)
		} else {
			data, err = hls.Segment(ctx, file, int64(index))
		}
		<-slots
		if err == io.EOF {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "encoder unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "audio/mp4")
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	}
}
