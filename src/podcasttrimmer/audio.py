"""Audio loading, editing, and export logic for PodcastTrimmer."""

import os
from typing import Tuple

import soundfile as sf
import torch
import torchaudio
from pydub import AudioSegment


SUPPORTED_EXTENSIONS = frozenset(
    {"mp3", "wav", "m4a", "flac", "ogg", "opus", "aac", "mp4", "wma"}
)


def check_ffmpeg() -> None:
    """Check if ffmpeg is available in PATH."""
    import shutil

    if shutil.which("ffmpeg") is None:
        print("Error: ffmpeg not found. Install it with: brew install ffmpeg")
        exit(1)


def check_input_file(file_path: str) -> None:
    """Verify input file exists and has a supported extension."""
    if not os.path.exists(file_path):
        print(f"Error: Input file not found: {file_path}")
        exit(1)

    ext = os.path.splitext(file_path)[1].lstrip(".").lower()
    if ext not in SUPPORTED_EXTENSIONS:
        print(
            f"Error: Unsupported file format '{ext}'. Supported formats: {', '.join(sorted(SUPPORTED_EXTENSIONS))}"
        )
        exit(1)


def load_audio(file_path: str) -> Tuple[AudioSegment, torch.Tensor]:
    """Load audio file and return (original AudioSegment, 16kHz mono tensor for VAD)."""
    original = AudioSegment.from_file(file_path)

    audio_16k = original.set_frame_rate(16000).set_channels(1)
    samples = audio_16k.get_array_of_samples()
    wav_data = torch.tensor(list(samples), dtype=torch.float32) / 32768.0

    return original, wav_data


def reshape_gaps(
    original: AudioSegment, segments: list, min_silence_len_ms: int, padding_ms: int
) -> Tuple[AudioSegment, int, int]:
    """Reshape gaps between speech segments.

    Returns (result_audio, gaps_removed, gaps_reshaped).
    """
    if not segments:
        return original, 0, 0

    segments_ms = [(s["start"] * 1000, s["end"] * 1000) for s in segments]
    segments_ms.sort(key=lambda x: x[0])

    merged = []
    current_start, current_end = segments_ms[0]
    for start, end in segments_ms[1:]:
        gap = start - current_end
        if gap < min_silence_len_ms:
            current_end = end
        else:
            merged.append((current_start, current_end))
            current_start, current_end = start, end
    merged.append((current_start, current_end))

    MIN_NATURAL_PAUSE_MS = 1000

    result = AudioSegment.empty()
    gaps_removed = 0
    gaps_reshaped = 0
    prev_end = 0

    for i, (start, end) in enumerate(merged):
        start_ms = start
        end_ms = end

        if prev_end < start_ms:
            gap_len = start_ms - prev_end
            if gap_len >= min_silence_len_ms:
                gaps_reshaped += 1
                silence_len = max(padding_ms, MIN_NATURAL_PAUSE_MS)
                result += original[prev_end : prev_end + silence_len]
            else:
                result += original[prev_end:start_ms]

        result += original[start_ms:end_ms]
        prev_end = end_ms

    return result, gaps_removed, gaps_reshaped


def assemble_with_crossfade(
    segments: list, original: AudioSegment, crossfade_ms: int
) -> AudioSegment:
    """Concatenate audio segments with crossfades."""
    if not segments:
        return AudioSegment.empty()

    result = AudioSegment.empty()
    for i, seg in enumerate(segments):
        start_ms = int(seg["start"] * 1000)
        end_ms = int(seg["end"] * 1000)
        chunk = original[start_ms / 1000 : end_ms / 1000]

        if i == 0:
            result = chunk
        else:
            result = result.append(chunk, crossfade=crossfade_ms)

    return result


def export_audio(
    audio: AudioSegment, output_path: str, original_bitrate: str = None
) -> None:
    """Export audio to file, inferring format from extension."""
    ext = os.path.splitext(output_path)[1].lstrip(".").lower()
    export_format = "mp4" if ext in ("m4a", "mp4", "wma") else ext

    if ext == "mp3":
        bitrate = (
            original_bitrate
            if original_bitrate and original_bitrate != "N/A"
            else "192k"
        )
    else:
        bitrate = original_bitrate if original_bitrate else None

    audio.export(output_path, format=export_format, bitrate=bitrate)


def get_duration_str(seconds: float) -> str:
    """Format seconds as H:MM:SS or M:SS."""
    total_secs = int(seconds)
    mins, secs = divmod(total_secs, 60)
    hours, mins = divmod(mins, 60)
    if hours > 0:
        return f"{hours}:{mins:02d}:{secs:02d}"
    return f"{mins}:{secs:02d}"


def get_original_bitrate(file_path: str) -> str:
    """Try to get original file bitrate."""
    try:
        audio = AudioSegment.from_file(file_path)
        if hasattr(audio, "frame_rate"):
            return f"{audio.frame_rate}"
    except Exception:
        pass
    return None
