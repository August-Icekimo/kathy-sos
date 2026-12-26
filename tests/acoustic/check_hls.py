"""Measure the same three stages for static and dynamically encoded HLS."""
import subprocess
import sys

import numpy as np


def check(url, mode, padding=0):
    raw = subprocess.check_output([
        "ffmpeg", "-v", "error", "-xerror", "-i", url, "-f", "f32le", "pipe:1"
    ], timeout=90)
    data = np.frombuffer(raw, "<f4").reshape(-1, 2)
    assert abs(len(data) - 120 * 48000) <= padding, data.shape
    assert 0.05 < np.max(np.abs(data)) < 0.08
    for start, half in [(1, 5), (46, 8), (86, 3)]:
        x = data[start * 48000:(start + 32) * 48000]
        spectrum = np.abs(np.fft.rfft(x, axis=0))
        bins = np.array([200 - half, 200 + half]) * 32
        if mode == "binaural":
            np.testing.assert_array_equal(spectrum.argmax(axis=0), bins)
            ratio = spectrum[bins[::-1], [0, 1]] / spectrum[bins, [0, 1]]
            print(mode, start, 20 * np.log10(ratio), flush=True)
            assert ratio.max() < 0.001
        else:
            for channel in spectrum.T:
                np.testing.assert_array_equal(np.sort(np.argsort(channel)[-2:]), bins)


if __name__ == "__main__":
    for output in ("binaural", "monaural"):
        check(f"{sys.argv[1]}/tones/{output}/200/40,10,0;40,16,5;40,6,5/index.m3u8", output)
