package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"podcasttrimmer/pkg/audio"
	"podcasttrimmer/pkg/trimmer"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Handle native file drops from macOS Finder
	wailsRuntime.OnFileDrop(ctx, func(x, y int, paths []string) {
		if len(paths) > 0 {
			wailsRuntime.EventsEmit(ctx, "file_dropped", paths[0])
		}
	})
}

// CheckFFmpeg verifies that ffmpeg and ffprobe are available.
func (a *App) CheckFFmpeg() (map[string]interface{}, error) {
	ffmpegPath, err := audio.FindFFmpeg()
	if err != nil {
		return map[string]interface{}{
			"installed": false,
			"path":      "",
			"error":     err.Error(),
		}, nil
	}
	return map[string]interface{}{
		"installed": true,
		"path":      ffmpegPath,
		"error":     "",
	}, nil
}

// SelectAudioFile opens a native file dialog for selecting an audio file.
func (a *App) SelectAudioFile() (*audio.AudioInfo, error) {
	filePath, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Audio Recording",
		Filters: []wailsRuntime.FileFilter{
			{
				DisplayName: "Audio Files (*.mp3, *.wav, *.m4a, *.flac, *.ogg, *.opus, *.aac)",
				Pattern:     "*.mp3;*.wav;*.m4a;*.flac;*.ogg;*.opus;*.aac;*.mp4;*.wma;*.aiff",
			},
			{
				DisplayName: "All Files (*.*)",
				Pattern:     "*.*",
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("error opening file dialog: %w", err)
	}
	if filePath == "" {
		return nil, nil // User cancelled
	}

	info, err := audio.GetAudioInfo(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect file: %w", err)
	}

	return info, nil
}

// InspectAudioPath inspects an audio file path directly (e.g. from drag & drop).
func (a *App) InspectAudioPath(filePath string) (*audio.AudioInfo, error) {
	info, err := audio.GetAudioInfo(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect file: %w", err)
	}
	return info, nil
}

// SelectOutputLocation opens a native save dialog to specify where the trimmed audio should be written.
func (a *App) SelectOutputLocation(defaultFilename string) (string, error) {
	ext := filepath.Ext(defaultFilename)
	if ext == "" {
		ext = ".mp3"
	}
	pattern := fmt.Sprintf("*%s", ext)

	filePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "Save Trimmed Audio",
		DefaultFilename: defaultFilename,
		Filters: []wailsRuntime.FileFilter{
			{
				DisplayName: fmt.Sprintf("Audio File (%s)", pattern),
				Pattern:     pattern,
			},
			{
				DisplayName: "All Files (*.*)",
				Pattern:     "*.*",
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("error opening save dialog: %w", err)
	}
	return filePath, nil
}

// TrimProgressEvent represents a progress update payload sent to the frontend.
type TrimProgressEvent struct {
	Stage   string  `json:"stage"`
	Percent float64 `json:"percent"`
	Message string  `json:"message"`
}

// ProcessAudio processes the specified audio file with given options and emits progress events.
func (a *App) ProcessAudio(opts trimmer.ProcessOptions) (*trimmer.ProcessResult, error) {
	progressCb := func(stage string, percent float64, message string) {
		wailsRuntime.EventsEmit(a.ctx, "trim_progress", TrimProgressEvent{
			Stage:   stage,
			Percent: percent,
			Message: message,
		})
	}

	result, err := trimmer.Process(opts, progressCb)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ShowInFolder reveals the output file in Finder (macOS) or Explorer (Windows).
func (a *App) ShowInFolder(filePath string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", "-R", filePath)
	case "windows":
		cmd = exec.Command("explorer", "/select,", filePath)
	default: // linux / bsd
		cmd = exec.Command("xdg-open", filepath.Dir(filePath))
	}
	return cmd.Run()
}
