package tone

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"
)

// A WAV is a virtual file. A range request needs only the stage offsets and
// a single output frame, even when seeking to the end of a five-hour plan.
type wav struct {
	header [44]byte
	stages []segment
	center float64
	frames int
	mono   bool
}

type segment struct {
	start, end       int
	previous, cycles float64
	Stage
}

// Sum smoothstep at the same sample midpoints as Render. The closed form
// lets a new request recover phase without replaying preceding samples.
func (s segment) beatCycles(n int) float64 {
	ramp := s.Ramp * Rate
	if ramp == 0 {
		return float64(n) * s.Beat / Rate
	}
	k, r := float64(min(n, ramp)), float64(ramp)
	squares := k * (4*k*k - 1) / 12
	cubes := k * k * (2*k*k - 1) / 8
	weight := (3*squares - 2*cubes/r) / (r * r)
	return (k*s.previous + weight*(s.Beat-s.previous) + float64(max(0, n-ramp))*s.Beat) / Rate
}

func (p Plan) WAV(mode string) (*io.SectionReader, error) {
	seconds, err := p.Duration()
	if err != nil {
		return nil, err
	}
	if mode != "binaural" && mode != "monaural" {
		return nil, fmt.Errorf("invalid mode")
	}
	w := &wav{center: p.Center, frames: seconds * Rate, mono: mode == "monaural"}
	var start int
	var previous, cycles float64
	for _, stage := range p.Stages {
		s := segment{start, start + stage.Seconds*Rate, previous, cycles, stage}
		w.stages = append(w.stages, s)
		start, previous = s.end, stage.Beat
		cycles = math.Mod(cycles+s.beatCycles(s.end-s.start), 2)
	}
	size := uint32(w.frames) * 4
	h := w.header[:]
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], size+36)
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 2)
	binary.LittleEndian.PutUint32(h[24:], Rate)
	binary.LittleEndian.PutUint32(h[28:], Rate*4)
	binary.LittleEndian.PutUint16(h[32:], 4)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], size)
	return io.NewSectionReader(w, 0, int64(size)+44), nil
}

func (w *wav) ReadAt(b []byte, off int64) (int, error) {
	n := 0
	if off < 44 {
		n = copy(b, w.header[off:])
		off += int64(n)
		if n == len(b) {
			return n, nil
		}
	}
	frame, skip := int((off-44)/4), int((off-44)%4)
	i := sort.Search(len(w.stages), func(i int) bool { return w.stages[i].end > frame })
	const fade = Rate / 10
	var sample [4]byte
	for n < len(b) && frame < w.frames {
		s := &w.stages[i]
		half := (s.cycles + s.beatCycles(frame-s.start)) / 2
		center := float64(frame) * w.center / Rate
		gain := 0.06 * 32767 * float64(min(fade, frame, w.frames-1-frame)) / fade
		l, r := gain*math.Sin(2*math.Pi*(center-half)), gain*math.Sin(2*math.Pi*(center+half))
		if w.mono {
			l = (l + r) / 2
			r = l
		}
		binary.LittleEndian.PutUint16(sample[:], uint16(int16(math.Round(l))))
		binary.LittleEndian.PutUint16(sample[2:], uint16(int16(math.Round(r))))
		n += copy(b[n:], sample[skip:])
		skip = 0
		frame++
		if frame == s.end {
			i++
		}
	}
	if n < len(b) {
		return n, io.EOF
	}
	return n, nil
}
