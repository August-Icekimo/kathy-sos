package tone

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"
)

func TestWAVContinuityAndSeek(t *testing.T) {
	p := Plan{211.3, []Stage{{1, 6.75, 0}, {3, 10.25, 2}, {1, 7, 1}, {1, 4, 0}}}
	for _, mode := range []string{"binaural", "monaural"} {
		var pcm bytes.Buffer
		if err := p.Render(&pcm, mode); err != nil {
			t.Fatal(err)
		}
		file, err := p.WAV(mode)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(file)
		if err != nil || len(data) != 44+pcm.Len() {
			t.Fatal(err, len(data))
		}
		for i := 0; i < pcm.Len(); i += 2 {
			a := int(int16(binary.LittleEndian.Uint16(pcm.Bytes()[i:])))
			b := int(int16(binary.LittleEndian.Uint16(data[i+44:])))
			if a-b > 1 || b-a > 1 {
				t.Fatalf("%s sample %d: %d vs %d", mode, i/2, a, b)
			}
		}
		for _, off := range []int{1, 43, 45, 44 + Rate*4 - 7, 44 + Rate*16 + 1, len(data) - 13} {
			var buf [257]byte
			n, err := file.ReadAt(buf[:], int64(off))
			if (err != nil && err != io.EOF) || n != min(len(buf), len(data)-off) || !bytes.Equal(buf[:n], data[off:off+n]) {
				t.Fatal(off, n, err)
			}
		}
	}
}
