"""Verify the exact demo assets served by Kathy, excluding edge fades."""
import subprocess
import unittest
from pathlib import Path

import numpy as np
from scipy.io import wavfile
from scipy.signal import hilbert


def load(mode):
    path = Path("web/dist") / (mode + ".wav")
    codec = subprocess.check_output([
        "ffprobe", "-v", "error", "-select_streams", "a:0",
        "-show_entries", "stream=codec_name", "-of", "csv=p=0", str(path)
    ], text=True)
    assert codec.strip() == "pcm_s16le"
    rate, samples = wavfile.read(path)
    assert rate == 48000 and samples.shape == (6 * rate, 2)
    audio = samples.astype(float) / 32768
    assert 0.05 < np.max(np.abs(audio)) < 0.061
    return audio[rate:-rate].T


class AcousticTest(unittest.TestCase):
    def test_headphones(self):
        for channel, peak, other in zip(load("binaural"), (197, 203), (203, 197)):
            spectrum = np.abs(np.fft.rfft(channel))
            self.assertEqual(spectrum.argmax() / 4, peak)
            self.assertLess(spectrum[4 * other], spectrum.max() * 0.001)

    def test_speakers(self):
        left, right = load("monaural")
        np.testing.assert_array_equal(left, right)
        spectrum = np.abs(np.fft.rfft(left))
        self.assertEqual(set(np.argsort(spectrum)[-2:] / 4), {197, 203})
        envelope = np.abs(hilbert(left))
        power = np.abs(np.fft.rfft(envelope - envelope.mean()))
        self.assertEqual(power.argmax() / 4, 6)


if __name__ == "__main__":
    unittest.main()
