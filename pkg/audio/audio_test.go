package audio

import (
	"math"
	"testing"
)

func TestAssembleWithCrossfade(t *testing.T) {
	sampleRate := 1000 // 1000 samples/sec for easy calculation
	channels := 1
	duration := 10.0 // 10 seconds total = 10000 samples

	samples := make([]float32, int(duration*float64(sampleRate)))
	for i := range samples {
		samples[i] = 1.0 // DC test signal
	}

	decoded := &DecodedAudio{
		Samples:    samples,
		SampleRate: sampleRate,
		Channels:   channels,
		Duration:   duration,
	}

	// Keep two intervals: [1.0, 3.0] (2000 samples) and [5.0, 7.0] (2000 samples)
	intervals := []TimeInterval{
		{Start: 1.0, End: 3.0},
		{Start: 5.0, End: 7.0},
	}

	crossfadeMs := 100 // 100ms = 100 samples crossfade

	result, err := AssembleWithCrossfade(decoded, intervals, crossfadeMs)
	if err != nil {
		t.Fatalf("AssembleWithCrossfade failed: %v", err)
	}

	// Total length should be 2000 + 2000 - 100 = 3900 samples
	expectedLen := 3900
	if len(result) != expectedLen {
		t.Errorf("expected %d samples, got %d", expectedLen, len(result))
	}

	// Verify no NaN or Inf in output
	for i, s := range result {
		if math.IsNaN(float64(s)) || math.IsInf(float64(s), 0) {
			t.Fatalf("sample at index %d is invalid: %f", i, s)
		}
	}
}

func TestFindFFmpeg(t *testing.T) {
	path, err := FindFFmpeg()
	if err != nil {
		t.Skipf("ffmpeg not installed in test environment: %v", err)
	}
	if path == "" {
		t.Errorf("expected non-empty ffmpeg path")
	}
}
