package tone

import (
	"bytes"
	"io"
	"math"
	"testing"
)

func TestDuration(t *testing.T) {
	for _, seconds := range []int{1, MaxSeconds} {
		p := Plan{200, []Stage{{seconds, 6, 0}}}
		if n, err := p.Duration(); n != seconds || err != nil {
			t.Fatal(n, err)
		}
	}
	p := Plan{200, []Stage{{300, 10, 0}, {600, 16, 30}, {7200, 6, 60}}}
	if n, err := p.Duration(); n != 8100 || err != nil {
		t.Fatal(n, err)
	}
}
func TestRejectBeforeOutput(t *testing.T) {
	for _, p := range []Plan{
		{}, {200, []Stage{{0, 6, 0}}}, {200, []Stage{{1, 6, 1}}},
		{200, []Stage{{1, 6, 0}, {1, 10, 2}}}, {200, []Stage{{1, 6, 0}, {MaxSeconds, 10, 0}}},
		{200, []Stage{{1, 0, 0}}}, {3, []Stage{{1, 6, 0}}}, {Rate/2 - 3, []Stage{{1, 6, 0}}},
	} {
		var b bytes.Buffer
		if p.Render(&b, "binaural") == nil || b.Len() != 0 {
			t.Fatal(p)
		}
	}
}
func TestRamp(t *testing.T) {
	s := Stage{2, 16, 2}
	if math.Abs(s.beatAt(10, Rate)-13) > 0.001 || s.beatAt(10, 2*Rate) != 16 {
		t.Fatal("ramp")
	}
}
func TestStopOnWriteError(t *testing.T) {
	p := Plan{200, []Stage{{MaxSeconds, 6, 0}}}
	if p.Render(io.Discard, "unknown") == nil {
		t.Fatal("invalid mode")
	}
	if err := p.Render(shortWriter{}, "binaural"); err != io.ErrShortWrite {
		t.Fatal(err)
	}
}

type shortWriter struct{}

func (shortWriter) Write(b []byte) (int, error) { return len(b) - 1, nil }
