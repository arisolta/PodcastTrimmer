# PodcastTrimmer

A sleek, native macOS / cross-platform desktop application built with **Go** and **Wails** that removes dead silence from audio recordings (podcasts, interviews, voiceovers, lectures) while preserving natural human speech rhythm.

Uses pure Go neural **Silero Voice Activity Detection (VAD v5)** to detect speech boundaries, merges close speech segments to maintain sentence flow, and reshapes long awkward pauses into natural breathing room with seamless crossfading.

---

## Key Features

- **Pure Go Neural VAD:** Powered by embedded Silero VAD v5 weights with zero C/CGo runtime dependencies.
- **Natural Gap Reshaping:** Rather than abruptly cutting all silence to zero, long breaks are shortened to a natural breathing room duration (e.g. 1000ms) preserving the speaker's ambient room tone.
- **Seamless Crossfading:** Equal-power cosine/sine crossfades at edit points to prevent clicks, pops, or harsh audio cuts.
- **One-Click Presets:** Instant configuration presets for *Standard Podcast*, *Snappy / YouTube*, and *Story / Lecture*.
- **Interactive Help Tooltips:** In-app `?` explanations for each parameter with tuning guidance.
- **Fast Dry Run Preview:** Instant simulation of time savings, removed silence, and reshaped gaps without writing to disk.
- **Self-Contained & Portable:** Bundles FFmpeg and FFprobe directly inside the `.app` bundle—end users don't need Homebrew or command-line tools installed.
- **Native macOS Drag & Drop:** Drop any audio file directly from Finder into the window.
- **Light & Dark Mode:** Clean Apple-inspired design that matches OS appearance with an instant Sun/Moon toggle.
- **Format Agnostic:** Supports MP3, WAV, M4A, AAC, FLAC, OGG, OPUS, and AIFF.

---

## How It Works

```
Original Audio:
[ Sentence 1 ] ─────── ( 5 seconds of dead silence ) ─────── [ Sentence 2 ]

Trimmed Audio:
[ Sentence 1 ] ─── ( 1 second natural pause ) ─── [ Sentence 2 ]
               ▲                               ▲
      [ 100ms Crossfade ]             [ 100ms Crossfade ]
   (Prevents clicks & pops)        (Prevents clicks & pops)
```

1. **Audio Inspection:** Ingests any audio format and inspects sample rate, channels, bitrate, and duration via FFprobe.
2. **Neural Speech Detection:** Decodes a 16kHz mono stream and processes 512-sample frames through Silero VAD to detect exact speech boundaries.
3. **Natural Sentence Merging:** Pauses shorter than `min_silence_len` within continuous speech are kept intact to preserve natural sentence cadence.
4. **Pause Reshaping:** Pauses $\ge$ `min_silence_len` are truncated to `padding_ms` (preserving the original ambient background pause).
5. **High-Fidelity Assembly & Export:** Master audio is decoded at its native sample rate, sliced, stitched with equal-power crossfading, and encoded directly to the destination format.

---

## Settings & Presets

### Built-in Presets

| Preset | Silence Threshold | Shortened Pause | Crossfade | VAD Sensitivity | Best For |
|---|---|---|---|---|---|
| 🎙️ **Standard Podcast** *(Default)* | `2500 ms` | `1000 ms` | `100 ms` | `2 (Balanced)` | Standard interviews and conversations |
| ⚡ **Snappy / YouTube** | `1800 ms` | `600 ms` | `80 ms` | `2 (Balanced)` | Fast-paced tutorials and video voiceovers |
| 📖 **Story / Lecture** | `3500 ms` | `1200 ms` | `100 ms` | `1 (Gentle)` | Thoughtful storytelling, dramatic reading, academic talks |

### Parameter Details

| Parameter | Default | Purpose & Tuning |
|---|---|---|
| **Min Silence Threshold** | `2500 ms` | Gaps longer than this will be shortened. Lower this (1500–2000ms) for snappy pacing, or raise it (3000–4000ms) to keep dramatic pauses. |
| **Shortened Pause Length (Padding)** | `1000 ms` | The natural room tone duration to keep for long silences. Keeps human cadence instead of robotic zero-silence cuts. |
| **Crossfade Duration** | `100 ms` | Micro-blend at slice points. Eliminates waveform pops and clicks without blurring words. |
| **VAD Sensitivity Mode** | `2 (Balanced)` | **1 (Gentle / 0.20)** for soft voices in a quiet studio, **2 (Balanced / 0.35)** for standard dialogue, **3 (Aggressive / 0.50)** for cutting background noise. |

---

## Building From Source

### Prerequisites
- Go 1.22+
- [Wails v2](https://wails.io/): `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- FFmpeg (for local builds): `brew install ffmpeg`

### Run in Development Mode
```bash
wails dev
```

### Build Standalone macOS App Bundle
```bash
wails build -clean
./build/bundle_ffmpeg.sh
```

The compiled and self-contained macOS app bundle is generated at:
```
build/bin/podcasttrimmer.app
```

---

## Testing

Run unit and integration tests:
```bash
go test -v ./...
```

---

## License

MIT License.
