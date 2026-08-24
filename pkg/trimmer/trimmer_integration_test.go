package trimmer

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"podcasttrimmer/pkg/audio"
)

func TestTrimmerIntegration(t *testing.T) {
	ffmpegPath, err := audio.FindFFmpeg()
	if err != nil {
		t.Skip("ffmpeg not available for integration test")
	}

	tempDir := t.TempDir()
	phrase1Aiff := filepath.Join(tempDir, "phrase1.aiff")
	phrase2Aiff := filepath.Join(tempDir, "phrase2.aiff")
	inputWav := filepath.Join(tempDir, "test_input.wav")
	outputWav := filepath.Join(tempDir, "test_output.wav")

	// Generate speech audio clips using macOS say command
	if err := exec.Command("say", "-o", phrase1Aiff, "Welcome to the podcast interview today.").Run(); err != nil {
		t.Skip("say command not available")
	}
	if err := exec.Command("say", "-o", phrase2Aiff, "Thank you very much for having me on the show.").Run(); err != nil {
		t.Skip("say command not available")
	}

	// Create test file: Speech 1 (~2.5s) + 5.0s silence + Speech 2 (~2.5s) + 4.0s silence = ~14.0s total
	filter := "[0:a]aresample=16000[s1]; " +
		"aevalsrc=0:d=5:s=16000[gap1]; " +
		"[1:a]aresample=16000[s2]; " +
		"aevalsrc=0:d=4:s=16000[gap2]; " +
		"[s1][gap1][s2][gap2]concat=n=4:v=0:a=1[out]"

	cmd := exec.Command(ffmpegPath,
		"-y",
		"-i", phrase1Aiff,
		"-i", phrase2Aiff,
		"-filter_complex", filter,
		"-map", "[out]",
		inputWav,
	)

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to stitch test audio: %v (%s)", err, string(out))
	}

	opts := ProcessOptions{
		InputPath:       inputWav,
		OutputPath:      outputWav,
		MinSilenceLenMs: 2500, // 2.5s
		PaddingMs:       1000, // 1.0s
		CrossfadeMs:     50,   // 50ms
		VADSensitivity:  2,
		DryRun:          false,
	}

	result, err := Process(opts, func(stage string, percent float64, message string) {
		t.Logf("[%02.0f%%] %s: %s", percent, stage, message)
	})

	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	t.Logf("Original duration: %.2fs, Trimmed duration: %.2fs, Gaps reshaped: %d",
		result.OriginalDuration, result.OutputDuration, result.GapsReshaped)

	if result.OriginalDuration < 10.0 {
		t.Errorf("expected >10s original duration, got %f", result.OriginalDuration)
	}

	if result.OutputDuration >= result.OriginalDuration {
		t.Errorf("expected trimmed duration < original duration, got %f vs %f",
			result.OutputDuration, result.OriginalDuration)
	}

	if result.GapsReshaped < 1 {
		t.Errorf("expected at least 1 reshaped gap, got %d", result.GapsReshaped)
	}

	if _, err := os.Stat(outputWav); os.IsNotExist(err) {
		t.Fatalf("expected output file to exist at %s", outputWav)
	}
}
