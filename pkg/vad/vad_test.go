package vad

import (
	"math"
	"testing"
)

func TestMergeOverlapping(t *testing.T) {
	tests := []struct {
		name     string
		input    []Segment
		expected []Segment
	}{
		{
			name:     "empty",
			input:    nil,
			expected: nil,
		},
		{
			name: "single",
			input: []Segment{
				{Start: 1.0, End: 2.0},
			},
			expected: []Segment{
				{Start: 1.0, End: 2.0},
			},
		},
		{
			name: "overlapping segments",
			input: []Segment{
				{Start: 1.0, End: 2.5},
				{Start: 2.0, End: 4.0},
				{Start: 5.0, End: 6.0},
			},
			expected: []Segment{
				{Start: 1.0, End: 4.0},
				{Start: 5.0, End: 6.0},
			},
		},
		{
			name: "subset segment",
			input: []Segment{
				{Start: 1.0, End: 5.0},
				{Start: 2.0, End: 3.0},
			},
			expected: []Segment{
				{Start: 1.0, End: 5.0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MergeOverlapping(tt.input)
			if len(result) != len(tt.expected) {
				t.Fatalf("expected %d segments, got %d", len(tt.expected), len(result))
			}
			for i := range result {
				if math.Abs(result[i].Start-tt.expected[i].Start) > 1e-4 ||
					math.Abs(result[i].End-tt.expected[i].End) > 1e-4 {
					t.Errorf("segment[%d]: expected %+v, got %+v", i, tt.expected[i], result[i])
				}
			}
		})
	}
}

func TestMergeCloseSegments(t *testing.T) {
	tests := []struct {
		name             string
		input            []Segment
		minSilenceLenSec float64
		expected         []Segment
	}{
		{
			name: "short gaps merged, long gaps kept",
			input: []Segment{
				{Start: 1.0, End: 2.0},
				{Start: 2.5, End: 4.0}, // gap = 0.5s -> merged if minSilence=1.0s
				{Start: 7.0, End: 8.0}, // gap = 3.0s -> kept
			},
			minSilenceLenSec: 1.0,
			expected: []Segment{
				{Start: 1.0, End: 4.0},
				{Start: 7.0, End: 8.0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MergeCloseSegments(tt.input, tt.minSilenceLenSec)
			if len(result) != len(tt.expected) {
				t.Fatalf("expected %d segments, got %d", len(tt.expected), len(result))
			}
			for i := range result {
				if math.Abs(result[i].Start-tt.expected[i].Start) > 1e-4 ||
					math.Abs(result[i].End-tt.expected[i].End) > 1e-4 {
					t.Errorf("segment[%d]: expected %+v, got %+v", i, tt.expected[i], result[i])
				}
			}
		})
	}
}

func TestDetectSpeech(t *testing.T) {
	// 1 second of silence at 16kHz
	silentSamples := make([]float32, 16000)
	config := DefaultVADConfig()

	segments, err := DetectSpeech(silentSamples, config)
	if err != nil {
		t.Fatalf("DetectSpeech failed: %v", err)
	}
	if len(segments) != 0 {
		t.Errorf("expected 0 speech segments on total silence, got %d", len(segments))
	}
}
