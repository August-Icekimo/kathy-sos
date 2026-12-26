// Package tone renders a stereo beat timeline without buffering the full session.
package tone

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

const Rate = 48000
const MaxSeconds = 300 * 60

type Stage struct {
	Seconds int     `json:"seconds"`
	Beat    float64 `json:"beatHz"`
	Ramp    int     `json:"rampSeconds"`
}

type Plan struct {
	Center float64 `json:"centerHz"`
	Stages []Stage `json:"stages"`
}

func (p Plan) Duration() (int, error) {
	if len(p.Stages) == 0 {
		return 0, fmt.Errorf("at least one stage required")
	}
	total := 0
	for i, s := range p.Stages {
		if s.Seconds <= 0 || s.Seconds > MaxSeconds-total {
			return 0, fmt.Errorf("stage %d: duration must be positive and total at most %d seconds", i+1, MaxSeconds)
		}
		if s.Ramp < 0 || s.Ramp > s.Seconds || (i == 0 && s.Ramp != 0) {
			return 0, fmt.Errorf("stage %d: invalid ramp duration", i+1)
		}
		if !(s.Beat > 0 && p.Center > s.Beat/2 && p.Center+s.Beat/2 < Rate/2) {
			return 0, fmt.Errorf("stage %d: beat must be positive and both tones between 0 and %d Hz", i+1, Rate/2)
		}
		total += s.Seconds
	}
	return total, nil
}

func (s Stage) beatAt(previous float64, frame int) float64 {
	n := s.Ramp * Rate
	if frame >= n {
		return s.Beat
	}
	// Smoothstep at the sample interval midpoint for phase integration.
	x := (float64(frame) + 0.5) / float64(n)
	return previous + (s.Beat-previous)*x*x*(3-2*x)
}

// Render writes interleaved signed 16-bit little-endian stereo PCM.
func (p Plan) Render(out io.Writer, mode string) error {
	seconds, err := p.Duration()
	if err != nil {
		return err
	}
	if mode != "binaural" && mode != "monaural" {
		return fmt.Errorf("unknown mode %q", mode)
	}
	const tau = 2 * math.Pi
	const fade = Rate / 10
	var left, right, previous float64
	var frame int
	block := make([]byte, 0, 4096*4)
	for _, s := range p.Stages {
		for i := 0; i < s.Seconds*Rate; i++ {
			gain := 0.06 * 32767 * float64(min(fade, frame, seconds*Rate-1-frame)) / fade
			l, r := gain*math.Sin(left), gain*math.Sin(right)
			if mode == "monaural" {
				l = (l + r) / 2
				r = l
			}
			for _, v := range [2]float64{l, r} {
				block = binary.LittleEndian.AppendUint16(block, uint16(int16(math.Round(v))))
			}
			frame++
			if len(block) == cap(block) || frame == seconds*Rate {
				n, err := out.Write(block)
				if err != nil {
					return err
				}
				if n != len(block) {
					return io.ErrShortWrite
				}
				block = block[:0]
			}
			// Keep phase across stage and output block boundaries.
			half := s.beatAt(previous, i) / 2
			left += tau * (p.Center - half) / Rate
			right += tau * (p.Center + half) / Rate
			if left >= tau {
				left -= tau
			}
			if right >= tau {
				right -= tau
			}
		}
		previous = s.Beat
	}
	return nil
}
