package audio

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

// SupportedExtensions is the list of recognized audio extensions.
var SupportedExtensions = map[string]bool{
	".mp3":  true,
	".wav":  true,
	".m4a":  true,
	".flac": true,
	".ogg":  true,
	".opus": true,
	".aac":  true,
	".wma":  true,
	".mp4":  true,
	".m4b":  true,
	".aiff": true,
}

// TimeInterval defines a slice of audio in seconds to keep.
type TimeInterval struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

// AudioInfo contains metadata about an audio file.
type AudioInfo struct {
	Path       string  `json:"path"`
	Filename   string  `json:"filename"`
	Duration   float64 `json:"duration"` // in seconds
	SampleRate int     `json:"sample_rate"`
	Channels   int     `json:"channels"`
	Format     string  `json:"format"`
	Bitrate    int64   `json:"bitrate"` // in bits/sec
	SizeBytes  int64   `json:"size_bytes"`
}

// DecodedAudio represents decoded multi-channel PCM float32 samples in memory.
type DecodedAudio struct {
	Samples    []float32
	SampleRate int
	Channels   int
	Duration   float64
}

// getAppBundleCandidates returns possible relative paths for bundled binaries inside a macOS .app or standalone directory.
func getAppBundleCandidates(binaryName string) []string {
	var candidates []string

	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		candidates = append(candidates,
			filepath.Join(exeDir, binaryName),
			filepath.Join(exeDir, "..", "Resources", binaryName),
			filepath.Join(exeDir, "..", "Frameworks", binaryName),
		)
	}

	return candidates
}

// FindFFmpeg checks app bundle, PATH, and standard system locations for ffmpeg.
func FindFFmpeg() (string, error) {
	// 1. Check if bundled inside app bundle
	for _, c := range getAppBundleCandidates("ffmpeg") {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}

	// 2. Check PATH
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path, nil
	}

	// 3. Standard Unix / Homebrew / Windows locations
	candidates := []string{
		"/opt/homebrew/bin/ffmpeg",
		"/usr/local/bin/ffmpeg",
		"/usr/bin/ffmpeg",
		"C:\\ffmpeg\\bin\\ffmpeg.exe",
		"ffmpeg.exe",
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}

	return "", fmt.Errorf("ffmpeg not found. Install it with: brew install ffmpeg or bundle it with the app")
}

// FindFFprobe checks app bundle, PATH, and standard system locations for ffprobe.
func FindFFprobe() (string, error) {
	// 1. Check if bundled inside app bundle
	for _, c := range getAppBundleCandidates("ffprobe") {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}

	// 2. Check PATH
	if path, err := exec.LookPath("ffprobe"); err == nil {
		return path, nil
	}

	// 3. Standard Unix / Homebrew / Windows locations
	candidates := []string{
		"/opt/homebrew/bin/ffprobe",
		"/usr/local/bin/ffprobe",
		"/usr/bin/ffprobe",
		"C:\\ffmpeg\\bin\\ffprobe.exe",
		"ffprobe.exe",
	}

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}

	return "", fmt.Errorf("ffprobe not found. Ensure ffprobe is installed or bundled alongside ffmpeg")
}

type ffprobeOutput struct {
	Streams []struct {
		SampleRate string `json:"sample_rate"`
		Channels   int    `json:"channels"`
		CodecName  string `json:"codec_name"`
		Duration   string `json:"duration"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
		BitRate  string `json:"bit_rate"`
		Format   string `json:"format_name"`
	} `json:"format"`
}

// GetAudioInfo queries ffprobe for audio metadata.
func GetAudioInfo(filePath string) (*AudioInfo, error) {
	ffprobePath, err := FindFFprobe()
	if err != nil {
		return nil, err
	}

	stat, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	cmd := exec.Command(ffprobePath,
		"-v", "error",
		"-show_entries", "stream=sample_rate,channels,codec_name,duration:format=duration,bit_rate,format_name",
		"-of", "json",
		filePath,
	)

	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffprobe failed on %s: %w", filePath, err)
	}

	var probe ffprobeOutput
	if err := json.Unmarshal(out.Bytes(), &probe); err != nil {
		return nil, fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	duration := 0.0
	if probe.Format.Duration != "" {
		duration, _ = strconv.ParseFloat(probe.Format.Duration, 64)
	} else if len(probe.Streams) > 0 && probe.Streams[0].Duration != "" {
		duration, _ = strconv.ParseFloat(probe.Streams[0].Duration, 64)
	}

	sampleRate := 44100
	channels := 2
	codec := "audio"

	if len(probe.Streams) > 0 {
		if probe.Streams[0].SampleRate != "" {
			sampleRate, _ = strconv.Atoi(probe.Streams[0].SampleRate)
		}
		if probe.Streams[0].Channels > 0 {
			channels = probe.Streams[0].Channels
		}
		if probe.Streams[0].CodecName != "" {
			codec = probe.Streams[0].CodecName
		}
	}

	var bitRate int64
	if probe.Format.BitRate != "" {
		bitRate, _ = strconv.ParseInt(probe.Format.BitRate, 10, 64)
	}

	return &AudioInfo{
		Path:       filePath,
		Filename:   filepath.Base(filePath),
		Duration:   duration,
		SampleRate: sampleRate,
		Channels:   channels,
		Format:     codec,
		Bitrate:    bitRate,
		SizeBytes:  stat.Size(),
	}, nil
}

// DecodeTo16kMono decodes an audio file into a 16kHz mono float32 slice for VAD analysis.
func DecodeTo16kMono(filePath string) ([]float32, error) {
	ffmpegPath, err := FindFFmpeg()
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(ffmpegPath,
		"-i", filePath,
		"-vn",
		"-f", "f32le",
		"-ac", "1",
		"-ar", "16000",
		"-v", "error",
		"pipe:1",
	)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to open stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start ffmpeg: %w", err)
	}

	rawBytes, err := io.ReadAll(stdout)
	if err != nil {
		_ = cmd.Wait()
		return nil, fmt.Errorf("failed to read decoded audio: %w", err)
	}

	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("ffmpeg decode failed: %w", err)
	}

	numSamples := len(rawBytes) / 4
	samples := make([]float32, numSamples)
	for i := 0; i < numSamples; i++ {
		bits := binary.LittleEndian.Uint32(rawBytes[i*4 : (i+1)*4])
		samples[i] = math.Float32frombits(bits)
	}

	return samples, nil
}

// DecodeAudioSource decodes the audio file into memory at its native sample rate and channel count.
func DecodeAudioSource(filePath string, sampleRate int, channels int) (*DecodedAudio, error) {
	ffmpegPath, err := FindFFmpeg()
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(ffmpegPath,
		"-i", filePath,
		"-vn",
		"-f", "f32le",
		"-ac", strconv.Itoa(channels),
		"-ar", strconv.Itoa(sampleRate),
		"-v", "error",
		"pipe:1",
	)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to open stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start ffmpeg: %w", err)
	}

	rawBytes, err := io.ReadAll(stdout)
	if err != nil {
		_ = cmd.Wait()
		return nil, fmt.Errorf("failed to read decoded audio: %w", err)
	}

	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("ffmpeg decode failed: %w", err)
	}

	numSamples := len(rawBytes) / 4
	samples := make([]float32, numSamples)
	for i := 0; i < numSamples; i++ {
		bits := binary.LittleEndian.Uint32(rawBytes[i*4 : (i+1)*4])
		samples[i] = math.Float32frombits(bits)
	}

	totalFrames := numSamples / channels
	duration := float64(totalFrames) / float64(sampleRate)

	return &DecodedAudio{
		Samples:    samples,
		SampleRate: sampleRate,
		Channels:   channels,
		Duration:   duration,
	}, nil
}

// AssembleWithCrossfade stitches the requested time intervals together with smooth equal-power crossfading.
func AssembleWithCrossfade(audio *DecodedAudio, intervals []TimeInterval, crossfadeMs int) ([]float32, error) {
	if len(intervals) == 0 {
		return []float32{}, nil
	}

	sr := audio.SampleRate
	ch := audio.Channels
	totalFrames := len(audio.Samples) / ch

	// Convert intervals to sample indices
	type chunkRange struct {
		startSample int
		endSample   int
	}

	var chunks []chunkRange
	for _, interval := range intervals {
		startFrame := int(math.Round(interval.Start * float64(sr)))
		endFrame := int(math.Round(interval.End * float64(sr)))

		if startFrame < 0 {
			startFrame = 0
		}
		if endFrame > totalFrames {
			endFrame = totalFrames
		}
		if endFrame > startFrame {
			chunks = append(chunks, chunkRange{
				startSample: startFrame * ch,
				endSample:   endFrame * ch,
			})
		}
	}

	if len(chunks) == 0 {
		return []float32{}, nil
	}

	// Calculate maximum crossfade frame count
	crossfadeFrames := (crossfadeMs * sr) / 1000
	if crossfadeFrames < 0 {
		crossfadeFrames = 0
	}

	var result []float32

	for i, chunk := range chunks {
		currentChunkSamples := audio.Samples[chunk.startSample:chunk.endSample]
		currentChunkFrames := len(currentChunkSamples) / ch

		if i == 0 || crossfadeFrames == 0 {
			result = append(result, currentChunkSamples...)
			continue
		}

		// Calculate actual crossfade length bounded by chunk sizes
		resultFrames := len(result) / ch
		cfFrames := crossfadeFrames
		if cfFrames > resultFrames {
			cfFrames = resultFrames
		}
		if cfFrames > currentChunkFrames {
			cfFrames = currentChunkFrames
		}

		if cfFrames == 0 {
			result = append(result, currentChunkSamples...)
			continue
		}

		overlapStartSample := len(result) - (cfFrames * ch)

		// Apply equal-power crossfade across the overlap
		for f := 0; f < cfFrames; f++ {
			t := float64(f) / float64(cfFrames)
			// Equal-power crossfade curve
			fadeOut := float32(math.Cos(t * math.Pi * 0.5))
			fadeIn := float32(math.Sin(t * math.Pi * 0.5))

			for c := 0; c < ch; c++ {
				outIdx := overlapStartSample + (f * ch) + c
				inIdx := (f * ch) + c

				existingVal := result[outIdx]
				newVal := currentChunkSamples[inIdx]

				result[outIdx] = (existingVal * fadeOut) + (newVal * fadeIn)
			}
		}

		// Append the remainder of current chunk after the crossfade region
		remainingStartSample := cfFrames * ch
		if remainingStartSample < len(currentChunkSamples) {
			result = append(result, currentChunkSamples[remainingStartSample:]...)
		}
	}

	return result, nil
}

// EncodeAudio pipes the output float32 PCM samples into ffmpeg to produce the final output audio file.
func EncodeAudio(pcmSamples []float32, sampleRate int, channels int, outputPath string) error {
	ffmpegPath, err := FindFFmpeg()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	ext := filepath.Ext(outputPath)
	args := []string{
		"-y",
		"-f", "f32le",
		"-ar", strconv.Itoa(sampleRate),
		"-ac", strconv.Itoa(channels),
		"-i", "pipe:0",
	}

	// Choose appropriate encoding flags based on format
	switch ext {
	case ".mp3":
		args = append(args, "-c:a", "libmp3lame", "-q:a", "2") // High quality VBR MP3 (~190-250 kbps)
	case ".m4a", ".aac", ".mp4", ".m4b":
		args = append(args, "-c:a", "aac", "-b:a", "256k")
	case ".flac":
		args = append(args, "-c:a", "flac")
	case ".wav":
		args = append(args, "-c:a", "pcm_s16le")
	case ".ogg", ".opus":
		args = append(args, "-c:a", "libopus", "-b:a", "160k")
	default:
		// Let ffmpeg infer from extension
	}

	args = append(args, outputPath)

	cmd := exec.Command(ffmpegPath, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to open stdin pipe: %w", err)
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start ffmpeg encode: %w", err)
	}

	// Write raw float32 little endian bytes in chunks
	buf := make([]byte, 4096)
	bufIdx := 0

	for _, sample := range pcmSamples {
		bits := math.Float32bits(sample)
		binary.LittleEndian.PutUint32(buf[bufIdx:bufIdx+4], bits)
		bufIdx += 4
		if bufIdx >= len(buf) {
			if _, err := stdin.Write(buf); err != nil {
				_ = stdin.Close()
				_ = cmd.Wait()
				return fmt.Errorf("error writing audio to ffmpeg stdin: %w", err)
			}
			bufIdx = 0
		}
	}

	if bufIdx > 0 {
		if _, err := stdin.Write(buf[:bufIdx]); err != nil {
			_ = stdin.Close()
			_ = cmd.Wait()
			return fmt.Errorf("error writing audio to ffmpeg stdin: %w", err)
		}
	}

	_ = stdin.Close()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg encode failed (%s): %s", err, stderr.String())
	}

	return nil
}
