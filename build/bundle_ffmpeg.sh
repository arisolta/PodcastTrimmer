#!/bin/bash
set -e

# Bundles ffmpeg and ffprobe into podcasttrimmer.app for standalone distribution
APP_BUNDLE="build/bin/podcasttrimmer.app"
MACOS_DIR="$APP_BUNDLE/Contents/MacOS"

if [ ! -d "$MACOS_DIR" ]; then
    echo "Error: $MACOS_DIR does not exist. Run 'wails build' first."
    exit 1
fi

FFMPEG_SRC=$(which ffmpeg || echo "/opt/homebrew/bin/ffmpeg")
FFPROBE_SRC=$(which ffprobe || echo "/opt/homebrew/bin/ffprobe")

if [ -f "$FFMPEG_SRC" ]; then
    echo "Bundling ffmpeg from $FFMPEG_SRC..."
    cp "$FFMPEG_SRC" "$MACOS_DIR/ffmpeg"
    chmod +x "$MACOS_DIR/ffmpeg"
else
    echo "Warning: ffmpeg binary not found on system."
fi

if [ -f "$FFPROBE_SRC" ]; then
    echo "Bundling ffprobe from $FFPROBE_SRC..."
    cp "$FFPROBE_SRC" "$MACOS_DIR/ffprobe"
    chmod +x "$MACOS_DIR/ffprobe"
else
    echo "Warning: ffprobe binary not found on system."
fi

# Re-sign the app bundle
if command -v codesign &>/dev/null; then
    echo "Signing application bundle..."
    codesign --force --deep --sign - "$APP_BUNDLE"
fi

echo "Successfully bundled standalone FFmpeg into $APP_BUNDLE!"
