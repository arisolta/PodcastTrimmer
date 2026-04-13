# PodcastTrimmer

A macOS command-line tool that removes dead silence from audio recordings (podcasts, interviews, lectures) while preserving natural speech rhythm. Uses neural Voice Activity Detection (VAD) to distinguish real speech from silence, then reshapes long pauses into short natural ones rather than cutting them entirely.

---

## Requirements

- Python 3.9+
- [uv](https://github.com/astral-sh/uv) package manager
- [ffmpeg](https://ffmpeg.org/) via Homebrew

---

## Installation

```bash
brew install ffmpeg
git clone <repo>
cd podcasttrimmer
uv sync
```

---

## Usage

```bash
uv run podcasttrimmer <input_file> [options]
```

### Positional Arguments

| Argument | Description |
|---|---|
| `input` | Path to the input audio file |

### Options

| Flag | Default | Description |
|---|---|---|
| `--output`, `-o` | `<input_name>_trimmed.<ext>` | Output file path |
| `--min-silence-len` | `2500` | Minimum gap duration in ms eligible for reshaping |
| `--padding` | `1000` | Minimum pause duration in ms between speech segments |
| `--crossfade` | `100` | Crossfade duration in ms at edit joins |
| `--vad-sensitivity` | `2` | VAD aggressiveness 1-3 |
| `--dry-run` | `false` | Preview detected segments without writing file |
| `--verbose` | `false` | Print detailed per-segment processing info |

### Examples

```bash
uv run podcasttrimmer podcast.mp3
uv run podcasttrimmer interview.m4a --output trimmed.m4a
uv run podcasttrimmer audio.wav --min-silence-len 3000 --vad-sensitivity 3
uv run podcasttrimmer recording.flac --dry-run
```

---

## How It Works

1. **Voice Activity Detection (VAD)**: Uses Silero-VAD, a neural network model, to identify regions of speech vs silence in your audio.

2. **Segment Merging**: Consecutive speech segments with gaps shorter than `--min-silence-len` are merged together. This preserves natural pauses within sentences.

3. **Gap Reshaping**: For gaps longer than `--min-silence-len`, instead of cutting to zero silence, the gap is reshaped to a natural pause of at least `--padding` ms. This maintains the natural rhythm of conversation.

---

## Tuning Tips

- **`--min-silence-len`**: Increase if the tool is cutting too aggressively (e.g., 3500-4000ms for content with lots of natural pauses). Decrease if it's leaving too much dead air (e.g., 1500-2000ms for fast-paced content).

- **`--vad-sensitivity`**: Set to 1 for clean studio recordings, 2 for typical podcast/interview audio, 3 for noisy recordings where speech might be missed.
