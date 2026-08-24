package vad

import (
	"fmt"
	"math"
	"sort"

	"github.com/zserge/govad"
)

// Segment represents a continuous time range in seconds.
type Segment struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// VADConfig holds options for voice activity detection.
type VADConfig struct {
	Threshold         float32 `json:"threshold"`           // Speech probability threshold [0.1 - 0.9], default 0.3
	MinSpeechDuration float64 `json:"min_speech_duration"` // Minimum speech segment duration in seconds to keep (e.g. 0.08s)
	SpeechPaddingSec  float64 `json:"speech_padding_sec"`  // Extra padding added around detected speech boundaries (e.g. 0.05s)
}

// DefaultVADConfig returns balanced default settings.
func DefaultVADConfig() VADConfig {
	return VADConfig{
		Threshold:         0.3,
		MinSpeechDuration: 0.08,
		SpeechPaddingSec:  0.05,
	}
}

// DetectSpeech analyzes a 16kHz mono audio slice and returns speech segments in seconds.
func DetectSpeech(samples16k []float32, config VADConfig) ([]Segment, error) {
	if len(samples16k) == 0 {
		return nil, fmt.Errorf("empty audio samples provided")
	}

	detector, err := govad.New()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Silero VAD: %w", err)
	}
	defer detector.Reset()

	const sampleRate = 16000.0
	frameSize := govad.SamplesPerFrame // 512 samples = 32ms
	totalSamples := len(samples16k)
	totalDuration := float64(totalSamples) / sampleRate

	threshold := config.Threshold
	if threshold <= 0 {
		threshold = 0.3
	}

	// Probability threshold for hysteresis release
	releaseThreshold := threshold * 0.75

	var rawSegments []Segment
	inSpeech := false
	speechStartSample := 0

	frame := make([]float32, frameSize)

	for offset := 0; offset < totalSamples; offset += frameSize {
		n := copy(frame, samples16k[offset:])
		for i := n; i < frameSize; i++ {
			frame[i] = 0
		}

		prob := detector.Process(frame)

		if !inSpeech && prob >= threshold {
			inSpeech = true
			speechStartSample = offset
		} else if inSpeech && prob < releaseThreshold {
			inSpeech = false
			speechEndSample := offset + frameSize
			if speechEndSample > totalSamples {
				speechEndSample = totalSamples
			}

			startSec := float64(speechStartSample) / sampleRate
			endSec := float64(speechEndSample) / sampleRate

			// Apply small boundary padding to preserve natural word attacks and decays
			if config.SpeechPaddingSec > 0 {
				startSec = math.Max(0, startSec-config.SpeechPaddingSec)
				endSec = math.Min(totalDuration, endSec+config.SpeechPaddingSec)
			}

			if endSec-startSec >= config.MinSpeechDuration {
				rawSegments = append(rawSegments, Segment{Start: startSec, End: endSec})
			}
		}
	}

	// Handle trailing speech if stream ended while active
	if inSpeech {
		startSec := float64(speechStartSample) / sampleRate
		endSec := totalDuration
		if config.SpeechPaddingSec > 0 {
			startSec = math.Max(0, startSec-config.SpeechPaddingSec)
		}
		if endSec-startSec >= config.MinSpeechDuration {
			rawSegments = append(rawSegments, Segment{Start: startSec, End: endSec})
		}
	}

	// Merge overlapping or adjacent raw segments caused by padding
	return MergeOverlapping(rawSegments), nil
}

// MergeOverlapping combines segments that overlap or touch.
func MergeOverlapping(segments []Segment) []Segment {
	if len(segments) == 0 {
		return nil
	}

	sort.Slice(segments, func(i, j int) bool {
		return segments[i].Start < segments[j].Start
	})

	merged := make([]Segment, 0, len(segments))
	current := segments[0]

	for _, seg := range segments[1:] {
		if seg.Start <= current.End {
			if seg.End > current.End {
				current.End = seg.End
			}
		} else {
			merged = append(merged, current)
			current = seg
		}
	}
	merged = append(merged, current)
	return merged
}

// MergeCloseSegments merges consecutive speech segments separated by less than minSilenceLenSec.
func MergeCloseSegments(segments []Segment, minSilenceLenSec float64) []Segment {
	if len(segments) <= 1 {
		return segments
	}

	sort.Slice(segments, func(i, j int) bool {
		return segments[i].Start < segments[j].Start
	})

	merged := make([]Segment, 0, len(segments))
	current := segments[0]

	for _, seg := range segments[1:] {
		gap := seg.Start - current.End
		if gap < minSilenceLenSec {
			// Merge: gap is short enough to be considered a natural pause within continuous speech
			if seg.End > current.End {
				current.End = seg.End
			}
		} else {
			merged = append(merged, current)
			current = seg
		}
	}
	merged = append(merged, current)
	return merged
}
