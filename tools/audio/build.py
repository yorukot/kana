"""Builds web/public/audio/<voice>/*.mp3 from the original recordings.

    pip install numpy scipy            (ffmpeg with libmp3lame must be installed)
    python tools/audio/build.py <folder>

The folder receives the originals listed in sources.json; missing ones are
downloaded slowly, because Wikimedia limits the rate. Every file is checked
against its SHA-256 before use.

Both voices: rumble below the voice is filtered out, silence is trimmed, the
cut edges are faded, loudness is matched, and the result is a mono MP3.

The "archive" originals are noisy and hold each syllable three times, so there
the cleanest take is chosen (distance to the noise, clipped peaks, clicks),
clipped peaks are rebuilt, and the steady background noise, measured beside
the voice, is reduced by 12 dB.

Nothing changes the pitch, the speed or the order of the sounds.
"""
import hashlib
import json
import subprocess
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

import numpy as np
import scipy.signal as ss

HERE = Path(__file__).parent
OUTPUT = HERE.parents[1] / "web/public/audio"
RATE = 44100
TARGET_DB = -19.0  # loudness of the loudest 60 ms, K-weighted
PEAK_DB = -1.5


def fetch(url: str, to: Path) -> None:
    request = urllib.request.Request(url, headers={"User-Agent": "KanaAudioBuild/1.0 (python-urllib)"})
    while True:
        try:
            to.write_bytes(urllib.request.urlopen(request, timeout=60).read())
            time.sleep(8)
            return
        except urllib.error.HTTPError as e:
            if e.code != 429:
                raise
            wait = int(e.headers.get("retry-after") or 60)
            print(f"rate limited, waiting {wait} s", flush=True)
            time.sleep(wait)


def decode(path: Path) -> np.ndarray:
    raw = subprocess.run(
        ["ffmpeg", "-v", "error", "-i", str(path), "-ac", "1", "-ar", str(RATE), "-f", "f32le", "-"],
        check=True, capture_output=True,
    ).stdout  # fmt: skip
    return np.frombuffer(raw, np.float32).astype(float)


def db(x) -> float:
    return 20 * np.log10(np.sqrt(np.mean(np.square(x))) + 1e-9)


def envelope(x: np.ndarray, ms: float = 5) -> np.ndarray:
    n = int(RATE * ms / 1000)
    frames = x[: len(x) // n * n].reshape(-1, n)
    return 20 * np.log10(np.sqrt((frames**2).mean(1)) + 1e-9)


def takes(x: np.ndarray) -> list[np.ndarray]:
    """The originals have digital silence between the three takes."""
    loud = np.where(np.abs(x) > 1e-4)[0]
    breaks = np.where(np.diff(loud) > RATE * 0.15)[0]
    starts, ends = np.r_[loud[0], loud[breaks + 1]], np.r_[loud[breaks], loud[-1]]
    return [x[s : e + 1] for s, e in zip(starts, ends) if e - s > RATE * 0.06]


def voice(x: np.ndarray) -> tuple[int, int]:
    """First and last sample of the syllable itself."""
    band = ss.sosfiltfilt(ss.butter(4, [150, 9000], "band", fs=RATE, output="sos"), x)
    e = envelope(band)
    on = np.where(e > max(np.percentile(e, 8) + 7, e.max() - 34))[0]
    n = int(RATE * 0.005)
    return on[0] * n, min(len(x), (on[-1] + 1) * n)


def flat_tops(x: np.ndarray) -> int:
    """Counts samples in runs that stay within 1% of the maximum, i.e. clipping."""
    near = np.abs(x) > np.abs(x).max() * 0.99
    runs = np.diff(np.flatnonzero(np.diff(np.r_[0, near.astype(int), 0])))[::2]
    return int(runs[runs >= 3].sum())


def score(x: np.ndarray, usual: float) -> float:
    s, e = voice(x)
    level = np.percentile(envelope(x[s:e]), 80)
    beside = np.r_[x[: max(1, s - 200)], x[e + 200 :]]
    noise = db(beside) if len(beside) > RATE * 0.01 else level - 15
    high = np.abs(ss.sosfilt(ss.butter(4, 12000, "high", fs=RATE, output="sos"), x[s:e]))
    click = np.log10(high.max() / (np.median(high) + 1e-9))
    room = min(s, RATE * 0.02) / (RATE * 0.02) + min(len(x) - e, RATE * 0.02) / (RATE * 0.02)
    length = (e - s) / RATE
    return min(level - noise, 32) + 4 * room - 0.4 * flat_tops(x) - 6 * click - 60 * max(0, usual - length)


def declip(x: np.ndarray) -> np.ndarray:
    """Rebuilds flattened peaks with a cubic spline through their shoulders."""
    if flat_tops(x) == 0:
        return x
    from scipy.interpolate import CubicSpline

    bad = np.abs(x) > np.abs(x).max() * 0.97
    bad = np.convolve(bad, np.ones(3), "same") > 0
    y, edges = x.copy(), np.flatnonzero(np.diff(np.r_[0, bad.astype(int), 0]))
    for a, b in zip(edges[::2], edges[1::2]):
        left, right = np.arange(a - 4, a), np.arange(b, b + 4)
        if left[0] < 0 or right[-1] >= len(x) or b - a > 60:
            continue
        around = np.r_[left, right]
        peak = CubicSpline(around, x[around])(np.arange(a, b))
        sign = np.sign(x[a:b].sum())
        y[a:b] = sign * np.clip(np.maximum(sign * peak, sign * x[a:b]), 0, np.abs(x).max() * 1.6)
    return y


def denoise(x: np.ndarray, noise: np.ndarray, floor_db: float = -12) -> np.ndarray:
    """Wiener gain from the noise spectrum beside the voice, smoothed to avoid musical noise."""
    size, hop = 1024, 128
    window = ss.get_window("hann", size)
    if len(noise) < size:
        return x
    noise_power = np.median(np.abs(ss.stft(noise, RATE, window, size, size - hop, boundary=None, padded=False)[2]) ** 2, 1) / np.log(2)
    noise_power = ss.savgol_filter(noise_power, 9, 1).clip(1e-14)
    pad = np.pad(x, size)
    _, _, z = ss.stft(pad, RATE, window, size, size - hop)
    ratio = np.abs(z) ** 2 / noise_power[:, None]
    ratio = ss.convolve(ratio, np.ones((3, 5)) / 15, "same")
    gain = np.clip(1 - 1.6 / np.maximum(ratio, 1e-9), 10 ** (floor_db / 20), 1)
    _, y = ss.istft(z * gain, RATE, window, size, size - hop)
    return y[size : size + len(x)]


def loudness(x: np.ndarray) -> float:
    """Level of the loudest 60 ms after a K-weighting-like filter."""
    k = ss.sosfilt(ss.butter(2, 60, "high", fs=RATE, output="sos"), x)
    k = k + 0.58 * ss.sosfilt(ss.butter(1, 1500, "high", fs=RATE, output="sos"), k)
    n = int(RATE * 0.06)
    return 10 * np.log10(np.convolve(k**2, np.ones(n) / n, "valid").max())


RUMBLE = ss.butter(4, 85, "high", fs=RATE, output="sos")


def clean(x: np.ndarray) -> np.ndarray:
    return ss.sosfiltfilt(RUMBLE, np.pad(x, 4000))[4000:-4000]


def best_take(x: np.ndarray) -> tuple[np.ndarray, int, int]:
    all_takes = takes(x)
    spans = [voice(t) for t in all_takes]
    usual = float(np.median([e - s for s, e in spans])) / RATE
    best = int(np.argmax([score(t, usual) for t in all_takes]))
    beside = [p for t, (s, e) in zip(all_takes, spans) for p in (t[300 : s - 300], t[e + 300 : -300]) if len(p) > 1200]
    take = clean(declip(all_takes[best]))
    if beside:
        take = denoise(take, np.concatenate([ss.sosfiltfilt(RUMBLE, p) for p in beside]))
    return take, *spans[best]


def whole(x: np.ndarray) -> tuple[np.ndarray, int, int]:
    """For clean recordings: everything within 45 dB of the loudest moment."""
    y = clean(x)
    e = envelope(y)
    on, n = np.flatnonzero(e > e.max() - 45), int(RATE * 0.005)
    return y, on[0] * n, (on[-1] + 1) * n


def process(x: np.ndarray, voice_name: str) -> np.ndarray:
    take, s, e = (best_take if voice_name == "archive" else whole)(x)
    s, e = max(0, s - int(0.015 * RATE)), min(len(take), e + int(0.03 * RATE))
    y = take[s:e].copy()
    fade_in, fade_out = int(0.006 * RATE), int(0.03 * RATE)
    y[:fade_in] *= np.sin(np.linspace(0, np.pi / 2, fade_in)) ** 2
    y[-fade_out:] *= np.cos(np.linspace(0, np.pi / 2, fade_out)) ** 2
    y *= 10 ** ((TARGET_DB - loudness(y)) / 20)
    limit = 10 ** (PEAK_DB / 20)
    if np.abs(y).max() > limit:  # round only the peaks that stick out
        knee = limit * 0.7
        over = np.abs(y) > knee
        y[over] = np.sign(y[over]) * (knee + (limit - knee) * np.tanh((np.abs(y[over]) - knee) / (limit - knee)))
    return np.r_[np.zeros(int(0.02 * RATE)), y, np.zeros(int(0.08 * RATE))]


def main() -> None:
    folder = Path(sys.argv[1])
    folder.mkdir(parents=True, exist_ok=True)
    for source in json.loads((HERE / "sources.json").read_text()):
        path = folder / source["file"].replace(" ", "_")
        if not path.exists():
            fetch(source["url"], path)
        if hashlib.sha256(path.read_bytes()).hexdigest() != source["sha256"]:
            sys.exit(f"{path} is not the file this build was made from")
        y = process(decode(path), source["voice"])
        output = OUTPUT / source["voice"] / f"{source['sound']}.mp3"
        output.parent.mkdir(parents=True, exist_ok=True)
        subprocess.run(
            ["ffmpeg", "-v", "error", "-y", "-f", "f32le", "-ar", str(RATE), "-ac", "1", "-i", "-",
             "-map_metadata", "-1", "-c:a", "libmp3lame", "-b:a", "96k", str(output)],
            input=y.astype(np.float32).tobytes(), check=True,
        )  # fmt: skip
        print(f"{source['voice']:8}{source['sound']:4}{len(y) / RATE * 1000:4.0f} ms")


if __name__ == "__main__":
    main()
