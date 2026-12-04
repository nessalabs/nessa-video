"""Rebuild score.wav from the music box's authored pin positions using Python 3."""

import array
import math
import random
import re
import sys
import wave
from pathlib import Path


HERE = Path(__file__).resolve().parent
RATE = 48_000
# Pitch increases from the leftmost tine to the rightmost using the G major scale.
PITCHES = (67, 69, 71, 72, 74, 76, 78, 79, 81, 83, 84, 86, 88, 90, 91)


def read_score():
    entry = (HERE.parent / "music-box-blue.reel").read_text()
    parts = (HERE / "movement.reel").read_text()
    seconds = float(re.search(r"^scene nocturne ([\d.]+)s", entry, re.M)[1])
    turn = float(re.search(r"use pin-sprocket[^\n]*\n\s+do wind turn=([\d.]+),0,0", parts)[1])
    duration = float(re.search(r"action wind turn\n[^\n]+\n\s+pose ([\d.]+)s", parts)[1])
    pins = int(re.search(r"part pin-sprocket\n\s+radial count=(\d+) axis=x", parts)[1])
    rows = re.findall(r"use tooth-row at=([.\d-]+),0,0 angle=([.\d-]+) pluck=([.\d]+)s", parts)
    strikes = []
    if len(rows) != len(PITCHES):
        raise ValueError(f"Expected {len(PITCHES)} tuned tines, found {len(rows)}")
    for (position, angle, pluck), pitch in zip(rows, PITCHES):
        # The sprung tine faces +Z, a quarter-turn from an upright pin.
        crossing = (90 - float(angle)) % (360 / pins) / (turn / duration)
        if abs(crossing - float(pluck)) > .005:
            raise ValueError(f"Pin at X={position} crosses at {crossing:.3f}s, tine plucks at {pluck}s")
        strikes.append((crossing, float(position), 440 * 2**((pitch - 69) / 12)))
    return seconds, strikes


def render():
    seconds, strikes = read_score()
    frames = round(RATE * seconds)
    left, right = (array.array("d", [0]) * frames for _ in range(2))
    for lane, (crossing, position, frequency) in enumerate(strikes):
        start = round(crossing * RATE)
        rng = random.Random(911 + lane)
        pan = .5 + position * .19
        left_gain, right_gain = math.sqrt(1 - pan), math.sqrt(pan)
        decay = .59 - .10 * lane / 14
        for j in range(min(frames - start, int(2.4 * RATE))):
            t = j / RATE
            phase = 2 * math.pi * frequency * t
            # A tine rings at two close frequencies after the pin slips past.
            tone = .75 * math.sin(phase) * math.exp(-t / decay)
            tone += .22 * math.sin(phase * 1.0013) * math.exp(-t / (.74 * decay))
            tone += .092 * math.sin(phase * 2.015) * math.exp(-t / .13)
            tone += .151 * math.sin(phase * 6.267) * math.exp(-t / .047)
            if frequency * 17.53 < .45 * RATE:
                tone += .044 * math.sin(phase * 17.53) * math.exp(-t / .019)
            tick = (rng.random() * 2 - 1) * .105 * math.exp(-t / .0028)
            body = .16 * math.sin(2 * math.pi * 238 * t) * math.exp(-t / .028)
            note = (1 - math.exp(-t / .0018)) * (tone + body + tick) * (1 - .16 * lane / 14)
            left[start + j] += note * left_gain
            right[start + j] += note * right_gain

    for channel, echoes in ((left, ((.019, .10), (.037, .041), (.081, .025))),
                            (right, ((.023, .093), (.044, .050), (.076, .022)))):
        dry = array.array("d", channel)
        for seconds, strength in echoes:
            delay = round(RATE * seconds)
            for j in range(delay, frames):
                channel[j] += dry[j - delay] * strength

    gain = 10**(-2.5 / 20) / max(max(map(abs, left)), max(map(abs, right)))
    samples = array.array("h")
    for j, (l, r) in enumerate(zip(left, right)):
        fade = min(1.0, (frames - 1 - j) / (.095 * RATE))
        samples.extend((round(32767 * gain * fade * l), round(32767 * gain * fade * r)))
    if sys.byteorder != "little":
        samples.byteswap()
    with wave.open(str(HERE / "score.wav"), "wb") as wav:
        wav.setparams((2, 2, RATE, frames, "NONE", "not compressed"))
        wav.writeframes(samples.tobytes())


if __name__ == "__main__":
    render()
