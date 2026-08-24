package trimmer

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"podcasttrimmer/pkg/audio"
	"podcasttrimmer/pkg/vad"
)

// ProcessOptions holds all parameters for processing an audio file.
type ProcessOptions struct {
	InputPath       string  `json:"input_path"`
	OutputPath      string  `json:"output_path"`
	MinSilenceLenMs int     `json:"min_silence_len_ms"` // Min silence in ms to trigger reshaping (default: 2500)
	PaddingMs       int     `json:"padding_ms"`         // Duration in ms to shorten long pauses to (default: 1000)
	CrossfadeMs     int     `json:"crossfade_ms"`       // Crossfade duration in ms at edit points (default: 100)
	VADSensitivity  int     `json:"vad_sensitivity"`    // 1 (Gentle / 0.20), 2 (Standard / 0.35), 3 (Aggressive / 0.50)
	DryRun          bool    `json:"dry_run"`
}

// DefaultOptions provides sensible defaults for podcast and dialogue audio.
func DefaultOptions() ProcessOptions {
	return ProcessOptions{
		MinSilenceLenMs: 2500,
		PaddingMs:       1000,
		CrossfadeMs:     100,
		VADSensitivity:  2,
		DryRun:          false,
	}
}

// ProcessResult contains statistics and output information.
type ProcessResult struct {
	InputPath           string  `json:"input_path"`
	OutputPath          string  `json:"output_path"`
	OriginalDuration    float64 `json:"original_duration"` // seconds
	OutputDuration      float64 `json:"output_duration"`   // seconds
	TimeRemoved         float64 `json:"time_removed"`      // seconds
	PercentRemoved      float64 `json:"percent_removed"`   // percentage (0-100)
	GapsReshaped        int     `json:"gaps_reshaped"`
	SpeechSegmentsCount int     `json:"speech_segments_count"`
}

// ProgressCallback reports live progress during processing.
type ProgressCallback func(stage string, percent float64, message string)

// MapSensitivityToThreshold converts sensitivity level (1-3) to Silero probability threshold.
func MapSensitivityToThreshold(sensitivity int) float32 {
	switch sensitivity {
	case 1:
		// Gentle / Studio: lower threshold captures whisper / soft speech easily
		return 0.20
	case 3:
		// Aggressive: higher threshold cuts background noise and marginal speech
		return 0.50
	case 2:
		fallthrough
	default:
		// Standard: balanced podcast and interview setting
		return 0.35
	}
}

// ReshapeGaps creates a sequence of audio time intervals to preserve, reshaping long pauses into natural ones.
func ReshapeGaps(
	speechSegments []vad.Segment,
	totalDurationSec float64,
	minSilenceLenSec float64,
	paddingSec float64,
) ([]audio.TimeInterval, int) {
	if len(speechSegments) == 0 {
		return nil, 0
	}

	var intervals []audio.TimeInterval
	gapsReshaped := 0

	// 1. Handle leading silence before first speech segment
	firstStart := speechSegments[0].Start
	if firstStart > 0 {
		if firstStart >= minSilenceLenSec {
			gapsReshaped++
			leadKeepDuration := math.Min(firstStart, paddingSec)
			if leadKeepDuration > 0 {
				intervals = append(intervals, audio.TimeInterval{
					Start: firstStart - leadKeepDuration,
					End:   firstStart,
				})
			}
		} else {
			intervals = append(intervals, audio.TimeInterval{
				Start: 0,
				End:   firstStart,
			})
		}
	}

	// 2. Iterate through speech segments and inter-segment gaps
	for i, seg := range speechSegments {
		// Append speech segment itself
		intervals = append(intervals, audio.TimeInterval{
			Start: seg.Start,
			End:   seg.End,
		})

		// Check gap to next speech segment
		if i < len(speechSegments)-1 {
			nextSeg := speechSegments[i+1]
			gapLen := nextSeg.Start - seg.End

			if gapLen >= minSilenceLenSec {
				gapsReshaped++
				silenceToKeep := math.Min(gapLen, paddingSec)
				if silenceToKeep > 0 {
					intervals = append(intervals, audio.TimeInterval{
						Start: seg.End,
						End:   seg.End + silenceToKeep,
					})
				}
			} else if gapLen > 0 {
				intervals = append(intervals, audio.TimeInterval{
					Start: seg.End,
					End:   nextSeg.Start,
				})
			}
		}
	}

	// 3. Handle trailing silence after last speech segment
	lastEnd := speechSegments[len(speechSegments)-1].End
	if lastEnd < totalDurationSec {
		trailingGap := totalDurationSec - lastEnd
		if trailingGap >= minSilenceLenSec {
			gapsReshaped++
			trailKeepDuration := math.Min(trailingGap, paddingSec)
			if trailKeepDuration > 0 {
				intervals = append(intervals, audio.TimeInterval{
					Start: lastEnd,
					End:   lastEnd + trailKeepDuration,
				})
			}
		} else if trailingGap > 0 {
			intervals = append(intervals, audio.TimeInterval{
				Start: lastEnd,
				End:   totalDurationSec,
			})
		}
	}

	// Combine any adjacent intervals
	var mergedIntervals []audio.TimeInterval
	if len(intervals) > 0 {
		current := intervals[0]
		for _, next := range intervals[1:] {
			if math.Abs(next.Start-current.End) < 1e-4 {
				current.End = next.End
			} else {
				mergedIntervals = append(mergedIntervals, current)
				current = next
			}
		}
		mergedIntervals = append(mergedIntervals, current)
	}

	return mergedIntervals, gapsReshaped
}

// GenerateDefaultOutputPath creates a default output file path if none was provided.
func GenerateDefaultOutputPath(inputPath string) string {
	dir := filepath.Dir(inputPath)
	ext := filepath.Ext(inputPath)
	base := strings.TrimSuffix(filepath.Base(inputPath), ext)
	return filepath.Join(dir, fmt.Sprintf("%s_trimmed%s", base, ext))
}

// Process runs the complete trimming workflow.
func Process(opts ProcessOptions, progress ProgressCallback) (*ProcessResult, error) {
	if progress == nil {
		progress = func(string, float64, string) {}
	}

	if opts.CrossfadeMs >= opts.PaddingMs && opts.PaddingMs > 0 {
		return nil, fmt.Errorf("crossfade (%dms) must be strictly less than padding (%dms)", opts.CrossfadeMs, opts.PaddingMs)
	}

	progress("init", 2, "Checking system and audio metadata...")
	info, err := audio.GetAudioInfo(opts.InputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read audio info: %w", err)
	}

	if info.Duration <= 0 {
		return nil, fmt.Errorf("audio file has 0 duration or could not be decoded")
	}

	if opts.OutputPath == "" {
		opts.OutputPath = GenerateDefaultOutputPath(opts.InputPath)
	}

	minSilenceSec := float64(opts.MinSilenceLenMs) / 1000.0
	paddingSec := float64(opts.PaddingMs) / 1000.0
	threshold := MapSensitivityToThreshold(opts.VADSensitivity)

	// Step 1: Decode 16kHz audio for VAD
	progress("decode_vad", 15, "Decoding audio for neural Voice Activity Detection...")
	samples16k, err := audio.DecodeTo16kMono(opts.InputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to decode audio for VAD: %w", err)
	}

	// Step 2: Run Silero VAD
	progress("vad", 40, "Analyzing voice activity and detecting speech boundaries...")
	vadConfig := vad.DefaultVADConfig()
	vadConfig.Threshold = threshold

	rawSegments, err := vad.DetectSpeech(samples16k, vadConfig)
	if err != nil {
		return nil, fmt.Errorf("VAD detection failed: %w", err)
	}

	if len(rawSegments) == 0 {
		return nil, fmt.Errorf("no speech detected in audio file")
	}

	// Step 3: Merge close segments (natural intra-sentence pauses)
	progress("merge", 60, "Merging natural sentence flow...")
	mergedSegments := vad.MergeCloseSegments(rawSegments, minSilenceSec)

	// Step 4: Reshape gaps
	progress("reshape", 70, "Reshaping long pauses...")
	keepIntervals, gapsReshaped := ReshapeGaps(mergedSegments, info.Duration, minSilenceSec, paddingSec)

	// Calculate estimated output duration from keep intervals
	totalKeepDuration := 0.0
	for _, interval := range keepIntervals {
		totalKeepDuration += (interval.End - interval.Start)
	}

	// Subtract crossfade overlap durations
	if len(keepIntervals) > 1 && opts.CrossfadeMs > 0 {
		cfSec := float64(opts.CrossfadeMs) / 1000.0
		totalKeepDuration -= cfSec * float64(len(keepIntervals)-1)
	}
	if totalKeepDuration < 0 {
		totalKeepDuration = 0
	}

	timeRemoved := math.Max(0, info.Duration-totalKeepDuration)
	percentRemoved := 0.0
	if info.Duration > 0 {
		percentRemoved = (timeRemoved / info.Duration) * 100.0
	}

	result := &ProcessResult{
		InputPath:           opts.InputPath,
		OutputPath:          opts.OutputPath,
		OriginalDuration:    info.Duration,
		OutputDuration:      totalKeepDuration,
		TimeRemoved:         timeRemoved,
		PercentRemoved:      percentRemoved,
		GapsReshaped:        gapsReshaped,
		SpeechSegmentsCount: len(mergedSegments),
	}

	if opts.DryRun {
		progress("complete", 100, "Dry run complete")
		return result, nil
	}

	// Step 5: Decode full native audio & assemble with crossfades
	progress("assemble", 80, "Decoding master audio and applying seamless crossfades...")
	decoded, err := audio.DecodeAudioSource(opts.InputPath, info.SampleRate, info.Channels)
	if err != nil {
		return nil, fmt.Errorf("failed to decode source audio: %w", err)
	}

	assembledSamples, err := audio.AssembleWithCrossfade(decoded, keepIntervals, opts.CrossfadeMs)
	if err != nil {
		return nil, fmt.Errorf("failed to assemble audio chunks: %w", err)
	}

	// Step 6: Encode and write output file
	progress("encode", 90, "Exporting trimmed audio...")
	err = audio.EncodeAudio(assembledSamples, info.SampleRate, info.Channels, opts.OutputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to encode output audio: %w", err)
	}

	// Recalculate exact output duration from actual assembled samples
	actualOutputFrames := len(assembledSamples) / info.Channels
	result.OutputDuration = float64(actualOutputFrames) / float64(info.SampleRate)
	result.TimeRemoved = math.Max(0, info.Duration-result.OutputDuration)
	if info.Duration > 0 {
		result.PercentRemoved = (result.TimeRemoved / info.Duration) * 100.0
	}

	progress("complete", 100, "Trimming finished successfully!")
	return result, nil
}
