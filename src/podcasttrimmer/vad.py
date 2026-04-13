"""Voice Activity Detection and segment detection logic for PodcastTrimmer."""

import torch
from typing import List, Dict

from silero_vad import load_silero_vad


VAD_SENSITIVITY_MAP = {
    1: 0.1,
    2: 0.3,
    3: 0.5,
}


def load_vad_model():
    """Load Silero VAD model."""
    model = load_silero_vad()
    return model


def get_vad_sensitivity_threshold(sensitivity: int) -> float:
    """Convert VAD sensitivity (1-3) to threshold value."""
    return VAD_SENSITIVITY_MAP.get(sensitivity, 0.3)


def run_vad(
    audio_16kHz_mono,
    vad_model,
    sensitivity: int = 2,
) -> List[Dict[str, float]]:
    """Run VAD on 16kHz mono audio tensor and return speech timestamps."""
    threshold = get_vad_sensitivity_threshold(sensitivity)

    wav_data = audio_16kHz_mono
    if wav_data.ndim == 0:
        raise ValueError("Audio produced empty tensor - file may be corrupted")

    from silero_vad import get_speech_timestamps

    speech_timestamps = get_speech_timestamps(
        wav_data,
        vad_model,
        threshold=threshold,
        sampling_rate=16000,
        return_seconds=True,
    )

    return speech_timestamps


def merge_close_segments(
    segments: List[Dict[str, float]], min_silence_len_ms: int
) -> List[Dict[str, float]]:
    """Merge consecutive speech segments where gap < min_silence_len_ms."""
    if not segments:
        return []

    segments.sort(key=lambda x: x["start"])

    merged = []
    current = segments[0].copy()

    for seg in segments[1:]:
        gap_ms = (seg["start"] - current["end"]) * 1000
        if gap_ms < min_silence_len_ms:
            current["end"] = seg["end"]
        else:
            merged.append(current)
            current = seg.copy()
    merged.append(current)

    return merged


def count_gaps_and_reshaped(
    segments: List[Dict[str, float]], min_silence_len_ms: int
) -> tuple:
    """Count gaps removed vs reshaped."""
    if not segments:
        return 0, 0

    segments.sort(key=lambda x: x["start"])

    gaps_reshaped = 0
    gaps_removed = 0

    for i in range(len(segments) - 1):
        gap = segments[i + 1]["start"] - segments[i]["end"]
        gap_ms = gap * 1000
        if gap_ms >= min_silence_len_ms:
            gaps_reshaped += 1

    return gaps_removed, gaps_reshaped
