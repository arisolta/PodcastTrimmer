"""CLI entrypoint for PodcastTrimmer."""

import argparse
import os
import sys
import time
from typing import Optional

from podcasttrimmer import __version__
from podcasttrimmer.audio import (
    check_ffmpeg,
    check_input_file,
    load_audio,
    reshape_gaps,
    export_audio,
    get_duration_str,
)
from podcasttrimmer.vad import (
    load_vad_model,
    run_vad,
    merge_close_segments,
    count_gaps_and_reshaped,
)


def format_duration(seconds: float) -> str:
    """Format seconds as H:MM:SS or M:SS."""
    total_secs = int(seconds)
    mins, secs = divmod(total_secs, 60)
    hours, mins = divmod(mins, 60)
    if hours > 0:
        return f"{hours}:{mins:02d}:{secs:02d}"
    return f"{mins}:{secs:02d}"


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        prog="podcasttrimmer",
        description="Remove dead silence from audio recordings while preserving natural speech rhythm.",
    )
    parser.add_argument("input", help="Path to the input audio file")
    parser.add_argument("--output", "-o", help="Output file path")
    parser.add_argument(
        "--min-silence-len",
        type=int,
        default=2500,
        help="Minimum gap duration in ms eligible for reshaping (default: 2500)",
    )
    parser.add_argument(
        "--padding",
        type=int,
        default=300,
        help="Silence preserved around edit points in ms (default: 300)",
    )
    parser.add_argument(
        "--crossfade",
        type=int,
        default=100,
        help="Crossfade duration in ms at edit joins (default: 100)",
    )
    parser.add_argument(
        "--vad-sensitivity",
        type=int,
        default=2,
        choices=[1, 2, 3],
        help="VAD aggressiveness 1-3 (default: 2)",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="Preview detected segments without writing file",
    )
    parser.add_argument(
        "--verbose",
        action="store_true",
        help="Print detailed per-segment processing info",
    )
    return parser.parse_args()


def print_header(input_file: str, output_file: str, input_duration: float) -> None:
    print("PodcastTrimmer")
    print("\u2500" * 30)
    print(
        f"Input:      {os.path.basename(input_file)}  ({format_duration(input_duration)})"
    )
    print(f"Output:     {os.path.basename(output_file)}")
    print()


def print_progress(
    step: int, total: int, message: str, done: bool = False, extra: str = ""
) -> None:
    bar = f"[{step}/{total}]"
    status = "done" if done else "..."
    print(f"  {bar} {message.ljust(25)} {status} {extra}")


def print_summary(
    original_duration: float,
    output_duration: float,
    output_file: str,
) -> None:
    removed = original_duration - output_duration
    pct = (removed / original_duration * 100) if original_duration > 0 else 0
    print()
    print("\u2500" * 30)
    print(f"Original duration:   {format_duration(original_duration)}")
    print(f"Output duration:      {format_duration(output_duration)}")
    print(f"Time removed:        {format_duration(removed)}  ({pct:.1f}%)")
    print(f"Saved to: {output_file}")


def main():
    args = parse_args()

    check_ffmpeg()
    check_input_file(args.input)

    if args.crossfade >= args.padding:
        print("Error: crossfade must be less than padding")
        exit(1)

    input_file = args.input
    input_basename = os.path.splitext(os.path.basename(input_file))[0]
    input_ext = os.path.splitext(input_file)[1]

    if args.output:
        output_file = args.output
    else:
        output_dir = os.path.dirname(input_file) or "."
        output_file = os.path.join(output_dir, f"{input_basename}_trimmed{input_ext}")

    start_time = time.time()

    print("PodcastTrimmer")
    print("\u2500" * 30)

    print(f"Input:      {os.path.basename(input_file)}")
    print(f"Output:     {os.path.basename(output_file)}")
    print()

    t0 = time.time()
    print_progress(1, 5, "Loading audio...", done=False)
    original_audio, audio_16k = load_audio(input_file)
    original_duration = len(original_audio) / 1000.0
    print_progress(1, 5, "Loading audio...", done=True)

    t1 = time.time()
    print_progress(2, 5, "Running VAD...", done=False)
    vad_model = load_vad_model()
    speech_timestamps = run_vad(audio_16k, vad_model, sensitivity=args.vad_sensitivity)
    print_progress(2, 5, "Running VAD...", done=True)

    if not speech_timestamps:
        print("Error: No speech detected. Is the audio silent or corrupted?")
        exit(1)

    t2 = time.time()
    print_progress(3, 5, "Merging segments...", done=False)
    merged_segments = merge_close_segments(speech_timestamps, args.min_silence_len)
    num_segments = len(merged_segments)
    print_progress(
        3,
        5,
        "Merging segments...",
        done=True,
        extra=f"\u2192  {num_segments} segments found",
    )

    t3 = time.time()
    print_progress(4, 5, "Reshaping gaps...", done=False)
    gaps_removed, gaps_reshaped = count_gaps_and_reshaped(
        merged_segments, args.min_silence_len
    )
    print_progress(
        4,
        5,
        "Reshaping gaps...",
        done=True,
        extra=f"\u2192  {gaps_reshaped} gaps reshaped",
    )

    result_audio, _, _ = reshape_gaps(
        original_audio,
        merged_segments,
        args.min_silence_len,
        args.padding,
    )
    output_duration = len(result_audio) / 1000.0

    if args.verbose:
        print()
        print("Segments:")
        for i, seg in enumerate(merged_segments):
            start_str = format_duration(seg["start"])
            end_str = format_duration(seg["end"])
            print(f"  [{i + 1}] {start_str} - {end_str}  kept")

    if args.dry_run:
        print()
        print("\u2500" * 30)
        print(f"DRY RUN - Would produce {format_duration(output_duration)} output")
        print(f"  ({num_segments} speech segments)")
        return

    t4 = time.time()
    print_progress(5, 5, "Exporting...", done=False)
    export_audio(result_audio, output_file)
    print_progress(5, 5, "Exporting...", done=True)

    print_summary(original_duration, output_duration, output_file)

    total_time = time.time() - start_time
    if args.verbose:
        print(f"\nTotal processing time: {total_time:.1f}s")


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        print("\n\nInterrupted by user")
        exit(130)
    except Exception as e:
        if "--verbose" in sys.argv or "-v" in sys.argv:
            raise
        print(f"Error: {e}")
        exit(1)
