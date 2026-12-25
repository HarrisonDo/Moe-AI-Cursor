#!/usr/bin/env python3
"""Synthesizes a 16.0s stereo anime music-box / lo-fi soundtrack synchronized with the promo storyboard cues."""
import array, math, os, sys, wave

SR = 48000
DUR = 16.0
N = int(SR * DUR)

def hz(midi):
    return 440.0 * (2.0 ** ((midi - 69.0) / 12.0))

def load_mono_wav(path):
    if not os.path.exists(path):
        return []
    with wave.open(path, "rb") as w:
        raw = w.readframes(w.getnframes())
        arr = array.array("h")
        arr.frombytes(raw)
        return [x / 32768.0 for x in arr]

def main():
    out_wav = sys.argv[1]
    sounds_dir = sys.argv[2]
    left = [0.0] * N
    right = [0.0] * N

    def mix_stereo(t0, mono, gain=0.5, pan=0.0):
        idx = int(t0 * SR)
        gl = gain * math.sqrt(max(0.0, 1.0 - pan) * 0.5) * 1.414
        gr = gain * math.sqrt(max(0.0, 1.0 + pan) * 0.5) * 1.414
        lim = min(len(mono), N - idx)
        for i in range(max(0, lim)):
            v = mono[i]
            left[idx + i] += v * gl
            right[idx + i] += v * gr

    def music_box_note(midi, dur=0.55):
        cnt = int(SR * dur)
        f = hz(midi)
        buf = [0.0] * cnt
        w1 = 2 * math.pi * f / SR
        w2 = 2 * math.pi * f * 2.0 / SR
        w3 = 2 * math.pi * f * 3.01 / SR
        for i in range(cnt):
            t = i / SR
            att = min(1.0, i / (0.004 * SR))
            env = att * math.exp(-t * 4.8)
            buf[i] = (math.sin(w1 * i) + 0.28 * math.sin(w2 * i) * math.exp(-t * 3.0) + 0.09 * math.sin(w3 * i) * math.exp(-t * 8.0)) * env
        return buf

    def warm_pad_chord(midis, dur=2.0):
        cnt = int(SR * dur)
        buf = [0.0] * cnt
        omegas = [2 * math.pi * hz(m) / SR for m in midis]
        for i in range(cnt):
            t = i / SR
            u = i / max(1, cnt - 1)
            env = math.sin(u * math.pi) ** 0.65
            s = 0.0
            for w in omegas:
                s += math.sin(w * i) + 0.2 * math.sin(w * 2 * i)
            buf[i] = (s / len(omegas)) * env
        return buf

    # Upbeat anime progression (Fmaj7 -> G6 -> Em7 -> Am7 -> Dm7 -> G7 -> Cmaj9) over 16.0s (32 eighth-note steps per 8s)
    chords = [
        (0.0, [65, 69, 72, 76]),
        (2.0, [67, 71, 74, 76]),
        (4.0, [64, 67, 71, 74]),
        (6.0, [69, 72, 76, 79]),
        (8.0, [65, 69, 72, 76]),
        (10.0, [67, 71, 74, 79]),
        (12.0, [60, 64, 67, 71]),
        (14.0, [60, 67, 72, 76]),
    ]
    for t0, ch in chords:
        mix_stereo(t0, warm_pad_chord(ch, 2.05), gain=0.11, pan=0.0)
        mix_stereo(t0, music_box_note(ch[0] - 12, 0.9), gain=0.16, pan=-0.1)

    melody = [
        # Scene 1 (0..4s)
        (0.00, 76), (0.25, 79), (0.50, 81), (0.75, 84), (1.25, 81), (1.50, 79),
        (2.00, 79), (2.25, 83), (2.50, 86), (2.78, 88), (3.25, 86), (3.50, 83),
        # Scene 2 (4..8s)
        (4.00, 76), (4.25, 79), (4.50, 83), (5.00, 84), (5.50, 83), (5.75, 79),
        (6.00, 81), (6.25, 84), (6.50, 88), (7.00, 86), (7.50, 84),
        # Scene 3 (8..12s) - 4 rapid character relays
        (7.85, 81), (8.10, 84), (8.35, 88),
        (8.85, 79), (9.10, 83), (9.35, 86),
        (9.85, 81), (10.10, 84), (10.35, 91),
        (10.85, 83), (11.10, 86), (11.35, 88),
        # Scene 4 (12..16s) - Grand parade finale
        (11.85, 84), (12.10, 88), (12.35, 91), (12.60, 96),
        (13.10, 91), (13.35, 88), (13.60, 84), (13.85, 86),
        (14.10, 88), (14.60, 91), (15.10, 96),
    ]
    note_cache = {}
    for i, (t0, m) in enumerate(melody):
        if m not in note_cache:
            note_cache[m] = music_box_note(m, 0.52)
        mix_stereo(t0, note_cache[m], gain=0.19, pan=0.22 * ((i % 3) - 1))

    # Synchronize real app sound effects to exact storyboard timestamps!
    sfx_cues = [
        (2.78, "tap", 0.55, 0.25),          # Scene 1 button click
        (4.15, "purr", 0.50, -0.20),        # Scene 2 gentle patting
        (4.30, "voice-genki", 0.48, -0.20), # DeepSeek Maid bubble
        (6.46, "fall", 0.48, 0.30),         # DeepSeek Sign Girl dizzy shake
        (8.18, "voice-tsun", 0.46, -0.35),  # ChatGPT White Dragon
        (9.18, "voice-soft", 0.46, -0.10),  # Claude Orange Scholar
        (10.18, "tap2", 0.50, 0.15),        # Gemini Starcat hop
        (10.25, "voice-genki", 0.42, 0.15),
        (11.18, "voice-cool", 0.46, 0.35),  # Grok Gothic
        (11.85, "roll", 0.42, 0.0),         # Grand Parade entrance chime
    ]
    for t0, name, g, pan in sfx_cues:
        wav = load_mono_wav(os.path.join(sounds_dir, f"{name}.wav"))
        if wav:
            mix_stereo(t0, wav, gain=g, pan=pan)

    # Smooth master fade-in / fade-out & soft limiter
    pcm = array.array("h", [0] * (N * 2))
    fade_out_start = int((DUR - 0.45) * SR)
    for i in range(N):
        env = 1.0
        if i < int(0.08 * SR):
            env = i / (0.08 * SR)
        elif i > fade_out_start:
            env = max(0.0, (N - 1 - i) / max(1, N - 1 - fade_out_start))
        l = math.tanh(left[i] * env * 1.15)
        r = math.tanh(right[i] * env * 1.15)
        pcm[i * 2] = int(max(-32767, min(32767, l * 31000)))
        pcm[i * 2 + 1] = int(max(-32767, min(32767, r * 31000)))

    with wave.open(out_wav, "wb") as w:
        w.setnchannels(2)
        w.setsampwidth(2)
        w.setframerate(SR)
        w.writeframes(pcm.tobytes())

if __name__ == "__main__":
    main()
