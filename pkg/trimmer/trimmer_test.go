package trimmer

import (
	"math"
	"testing"

	"podcasttrimmer/pkg/vad"
)

func TestReshapeGaps(t *testing.T) {
	// Total audio duration: 20 seconds
	// Speech 1: [2.0, 5.0] (3.0s)
	// Gap 1: [5.0, 10.0] (5.0s silence >= 2.0s minSilence -> reshaped to 0.5s padding)
	// Speech 2: [10.0, 12.0] (2.0s)
	// Gap 2: [12.0, 13.0] (1.0s silence < 2.0s minSilence -> preserved as 1.0s natural gap)
	// Speech 3: [13.0, 15.0] (2.0s)
	// Trailing gap: [15.0, 20.0] (5.0s silence >= 2.0s minSilence -> reshaped to 0.5s padding)

	speechSegments := []vad.Segment{
		{Start: 2.0, End: 5.0},
		{Start: 10.0, End: 12.0},
		{Start: 13.0, End: 15.0},
	}

	totalDuration := 20.0
	minSilenceLenSec := 2.0
	paddingSec := 0.5 // testing short padding (< 1.0s)

	intervals, reshapedCount := ReshapeGaps(speechSegments, totalDuration, minSilenceLenSec, paddingSec)

	// 1. Leading silence: 2.0s >= 2.0s minSilence -> keep [1.5, 2.0] (0.5s)
	// 2. Speech 1: [2.0, 5.0] (combined with [1.5, 2.0] -> [1.5, 5.0])
	// 3. Gap 1: [5.0, 5.5] (0.5s padding)
	// 4. Speech 2: [10.0, 12.0]
	// 5. Gap 2: [12.0, 13.0] (1.0s natural pause preserved)
	// 6. Speech 3: [13.0, 15.0] (combined with Gap 2 -> [10.0, 15.0])
	// 7. Trailing gap: [15.0, 15.5] (0.5s padding, combined with [10.0, 15.0] -> [10.0, 15.5])

	if reshapedCount != 3 { // leading, middle gap 1, and trailing gap reshaped
		t.Errorf("expected 3 reshaped gaps, got %d", reshapedCount)
	}

	// Verify intervals are properly shaped
	totalKept := 0.0
	for _, in := range intervals {
		totalKept += (in.End - in.Start)
	}

	// Expected total kept:
	// Lead: 0.5s + Speech1: 3.0s + Gap1: 0.5s + Speech2: 2.0s + Gap2: 1.0s + Speech3: 2.0s + Trail: 0.5s = 9.5s
	expectedTotal := 9.5
	if math.Abs(totalKept-expectedTotal) > 1e-4 {
		t.Errorf("expected total kept %f seconds, got %f (intervals: %+v)", expectedTotal, totalKept, intervals)
	}
}

func TestMapSensitivityToThreshold(t *testing.T) {
	if MapSensitivityToThreshold(1) != 0.20 {
		t.Errorf("expected sensitivity 1 to be 0.20")
	}
	if MapSensitivityToThreshold(2) != 0.35 {
		t.Errorf("expected sensitivity 2 to be 0.35")
	}
	if MapSensitivityToThreshold(3) != 0.50 {
		t.Errorf("expected sensitivity 3 to be 0.50")
	}
}
