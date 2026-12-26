"""Offline comparison of generated Kathy signals. Run after make build."""
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory

import numpy as np
from scipy.io import wavfile
from scipy.signal import hilbert, butter, sosfilt

RATE = 48000
FORMATS = [
    ("AAC-LC", "m4a", ["-c:a", "aac", "-profile:a", "aac_low", "-movflags", "+faststart"]),
    ("MP3", "mp3", ["-c:a", "libmp3lame"]),
    ("Opus", "webm", ["-c:a", "libopus", "-vbr", "constrained"]),
]


def source(name):
    rate, data = wavfile.read(Path("web/dist") / (name + ".wav"))
    assert rate == RATE and data.shape[1] == 2
    return data.astype(float) / 32768


def encode(path, args, signal):
    ff = ["ffmpeg", "-nostdin", "-v", "error"]
    subprocess.run(ff + ["-y", "-f", "f32le", "-ar", str(RATE), "-ac", "2",
                         "-i", "pipe:0", *args, str(path)],
                   input=signal.astype("<f4").tobytes(), check=True)
    pcm = subprocess.check_output(ff + ["-i", str(path), "-f", "f32le", "pipe:1"])
    audio = np.frombuffer(pcm, "<f4").reshape(-1, 2).astype(float)
    assert len(audio) >= len(signal) and np.isfinite(audio).all()
    return audio[:len(signal)], path.stat().st_size * 8 * RATE / len(signal) / 1000


def leakage(audio):
    spectrum = np.abs(np.fft.rfft(audio[RATE:-RATE], axis=0))
    peaks = np.array([197, 203]) * 4
    assert np.array_equal(spectrum.argmax(axis=0), peaks)
    return 20 * np.log10(max(spectrum[peaks[::-1], [0, 1]] / spectrum[peaks, [0, 1]]))


def beat(audio):
    env = np.abs(hilbert(audio[RATE:-RATE], axis=0))
    peaks = np.abs(np.fft.rfft(env - env.mean(axis=0), axis=0)).argmax(axis=0)
    assert np.all(peaks == 6 * 4)
    return peaks[0] / 4


def snr(ref, decoded):
    return 10 * np.log10(np.mean(ref**2) / np.mean((decoded - ref)**2))


def main():
    stereo, mono, sweep = map(source, ["binaural", "monaural", "binaural-sweep"])
    # Repeatable broadband stereo load, not a listening-quality score.
    noise = np.random.default_rng(42).normal(size=sweep.shape)
    bed = sosfilt(butter(4, [400, 16000], fs=RATE, btype="bandpass", output="sos"), noise, axis=0)
    mix = sweep + 0.05 * bed
    print("format target steady_kbps mix_kbps leakage_dB beat_Hz sweep_SNR_dB mix_SNR_dB")
    with TemporaryDirectory() as folder:
        for name, ext, options in FORMATS:
            for target in (96, 128, 160, 192):
                args = options + ["-b:a", f"{target}k"]
                (a, size), (b, _), (c, _), (d, mixed) = [
                    encode(Path(folder) / ("test." + ext), args, x)
                    for x in (stereo, mono, sweep, mix)]
                print(name, target, *(f"{v:.1f}" for v in
                      (size, mixed, leakage(a), beat(b), snr(sweep, c), snr(mix, d))), flush=True)


if __name__ == "__main__":
    main()
