// Package hls serves seekable synthetic AAC without storing plans or media.
package hls

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/August-Icekimo/kathy-sos/internal/tone"
)

const (
	frame    = 1024 // PCM samples per AAC-LC frame per channel
	fragment = 48 * frame
	segment  = 6 * fragment
)

func Playlist(samples int64) string {
	var b strings.Builder
	b.WriteString("#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-TARGETDURATION:6\n#EXT-X-PLAYLIST-TYPE:VOD\n#EXT-X-MAP:URI=\"init.mp4\"\n")
	for pos := int64(0); pos < samples; pos += segment {
		fmt.Fprintf(&b, "#EXTINF:%.6f,\n%d.m4s\n", float64(min(segment, samples-pos))/tone.Rate, pos/segment)
	}
	b.WriteString("#EXT-X-ENDLIST\n")
	return b.String()
}

// Keep the pure tones independent. Joint stereo exceeded the leakage limit
// on the 197 and 203 Hz pair when encoding short windows.
func encode(ctx context.Context, pcm io.Reader) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-f", "s16le", "-ar", "48000", "-ac", "2", "-i", "pipe:0",
		"-c:a", "aac", "-profile:a", "aac_low", "-b:a", "128k", "-aac_coder", "fast", "-aac_ms", "0", "-aac_is", "0", "-threads", "1", "-movflags", "+empty_moov+default_base_moof+skip_trailer",
		"-brand", "iso6", "-frag_duration", fmt.Sprint(fragment*1000000/tone.Rate), "-f", "mp4", "pipe:1")
	cmd.Stdin = pcm
	return cmd.Output()
}

var errFormat = errors.New("unexpected FFmpeg fragment structure")

// Walk only complete top-level boxes or the children of a known container.
func find(data []byte, kind string) ([]byte, []byte) {
	for len(data) >= 8 {
		size := int(binary.BigEndian.Uint32(data))
		if size < 8 || size > len(data) {
			return nil, nil
		}
		if string(data[4:8]) == kind {
			return data[:size], data[size:]
		}
		data = data[size:]
	}
	return nil, nil
}

func box(data []byte, kind string) []byte {
	b, _ := find(data, kind)
	return b
}

func Init(ctx context.Context) ([]byte, error) {
	data, err := encode(ctx, bytes.NewReader(make([]byte, frame*4)))
	if err != nil {
		return nil, err
	}
	ftyp := box(data, "ftyp")
	moov := box(data, "moov")
	if ftyp == nil || moov == nil {
		return nil, errFormat
	}
	return append(ftyp, moov...), nil
}

func Samples(wav *io.SectionReader) int64 { return (wav.Size() - 44) / 4 }

// Segment encodes a bounded PCM window. FFmpeg adds one AAC priming frame.
// Prefix exactly one fragment minus that frame, then discard the first
// fragment. A little lookahead keeps the encoder from fading at interior cuts.
func Segment(ctx context.Context, wav *io.SectionReader, index int64) ([]byte, error) {
	total := Samples(wav)
	if index < 0 || index > (total-1)/segment {
		return nil, io.EOF
	}
	start := index * segment
	end := min(start+segment, total)
	from := start - (fragment - frame)
	to := min(total, end+4*frame)
	pad := bytes.NewReader(make([]byte, max(0, -from)*4))
	from = max(0, from)
	pcm := io.MultiReader(pad, io.NewSectionReader(wav, 44+from*4, (to-from)*4))
	data, err := encode(ctx, pcm)
	if err != nil {
		return nil, err
	}
	var result bytes.Buffer
	for pos := start - fragment; pos < end; pos += fragment {
		moof, rest := find(data, "moof")
		if moof == nil {
			return nil, errFormat
		}
		// Each moof uses default-base-is-moof and is followed by its mdat.
		mdat, tail := find(rest, "mdat")
		if mdat == nil || len(mdat)+len(tail) != len(rest) {
			return nil, errFormat
		}
		data = tail
		if pos < start {
			continue
		}
		mfhd := box(moof[8:], "mfhd")
		traf := box(moof[8:], "traf")
		if len(mfhd) < 16 || traf == nil {
			return nil, errFormat
		}
		tfdt := box(traf[8:], "tfdt")
		if len(tfdt) != 20 || tfdt[8] != 1 || binary.BigEndian.Uint64(tfdt[12:]) != uint64(pos-start+fragment) {
			return nil, errFormat
		}
		binary.BigEndian.PutUint32(mfhd[12:], uint32(pos/fragment+1))
		binary.BigEndian.PutUint64(tfdt[12:], uint64(pos))
		result.Write(moof)
		result.Write(mdat)
	}
	return result.Bytes(), nil
}
