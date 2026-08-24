// PodcastTrimmer Frontend Logic

let loadedFileInfo = null;
let currentSensitivity = 2;
let lastResult = null;

// Format duration helper (H:MM:SS or M:SS)
function formatDuration(seconds) {
  if (isNaN(seconds) || seconds < 0) return "00:00";
  const totalSecs = Math.floor(seconds);
  const hrs = Math.floor(totalSecs / 3600);
  const mins = Math.floor((totalSecs % 3600) / 60);
  const secs = totalSecs % 60;
  if (hrs > 0) {
    return `${hrs}:${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
  }
  return `${mins}:${String(secs).padStart(2, '0')}`;
}

// Format file size helper
function formatBytes(bytes) {
  if (!bytes || bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}

// DOM Elements
const ffmpegWarningEl = document.getElementById('ffmpeg-warning');

const dropzoneEl = document.getElementById('dropzone');
const emptyStateEl = document.getElementById('file-empty-state');
const loadedStateEl = document.getElementById('file-loaded-state');
const fileNameEl = document.getElementById('file-name');
const fileMetaEl = document.getElementById('file-meta');
const btnSelectFile = document.getElementById('btn-select-file');
const btnChangeFile = document.getElementById('btn-change-file');

const minSilenceSlider = document.getElementById('min-silence-slider');
const minSilenceVal = document.getElementById('min-silence-val');
const paddingSlider = document.getElementById('padding-slider');
const paddingVal = document.getElementById('padding-val');
const crossfadeSlider = document.getElementById('crossfade-slider');
const crossfadeVal = document.getElementById('crossfade-val');
const vadSensitivityButtons = document.querySelectorAll('#vad-sensitivity-group .segment-btn');

const outputPathInput = document.getElementById('output-path-input');
const btnBrowseOutput = document.getElementById('btn-browse-output');
const btnProcess = document.getElementById('btn-process');
const btnDryRun = document.getElementById('btn-dry-run');

const progressSection = document.getElementById('progress-section');
const progressTitle = document.getElementById('progress-title');
const progressBar = document.getElementById('progress-bar');
const progressPercent = document.getElementById('progress-percent');
const progressMessage = document.getElementById('progress-message');

const resultSection = document.getElementById('result-section');
const resultTitle = document.getElementById('result-title');
const resultSubtitle = document.getElementById('result-subtitle');
const metricOriginal = document.getElementById('metric-original');
const metricOutput = document.getElementById('metric-output');
const metricSaved = document.getElementById('metric-saved');
const metricGaps = document.getElementById('metric-gaps');
const btnShowFinder = document.getElementById('btn-show-finder');
const btnNewTrim = document.getElementById('btn-new-trim');

const btnThemeToggle = document.getElementById('btn-theme-toggle');
const iconSun = document.getElementById('icon-sun');
const iconMoon = document.getElementById('icon-moon');
const presetButtons = document.querySelectorAll('.preset-btn');

// Theme Management
function applyTheme(theme) {
  document.documentElement.setAttribute('data-theme', theme);
  if (theme === 'light') {
    iconSun.classList.add('hidden');
    iconMoon.classList.remove('hidden');
  } else {
    iconSun.classList.remove('hidden');
    iconMoon.classList.add('hidden');
  }
}

function setupTheme() {
  const saved = localStorage.getItem('podcasttrimmer_theme');
  if (saved === 'light' || saved === 'dark') {
    applyTheme(saved);
  } else {
    const isDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
    applyTheme(isDark ? 'dark' : 'light');
  }

  if (window.matchMedia) {
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (e) => {
      if (!localStorage.getItem('podcasttrimmer_theme')) {
        applyTheme(e.matches ? 'dark' : 'light');
      }
    });
  }

  if (btnThemeToggle) {
    btnThemeToggle.addEventListener('click', () => {
      const current = document.documentElement.getAttribute('data-theme') || 'dark';
      const next = current === 'dark' ? 'light' : 'dark';
      localStorage.setItem('podcasttrimmer_theme', next);
      applyTheme(next);
    });
  }
}

// Presets
const PRESETS = {
  podcast: {
    min_silence: 2500,
    padding: 1000,
    crossfade: 100,
    vad: 2,
  },
  snappy: {
    min_silence: 1800,
    padding: 600,
    crossfade: 80,
    vad: 2,
  },
  lecture: {
    min_silence: 3500,
    padding: 1200,
    crossfade: 100,
    vad: 1,
  },
};

function applyPreset(key) {
  const p = PRESETS[key];
  if (!p) return;

  presetButtons.forEach(b => {
    b.classList.toggle('active', b.getAttribute('data-preset') === key);
  });

  minSilenceSlider.value = p.min_silence;
  minSilenceVal.textContent = `${p.min_silence} ms`;

  paddingSlider.value = p.padding;
  paddingVal.textContent = `${p.padding} ms`;

  crossfadeSlider.value = p.crossfade;
  crossfadeVal.textContent = `${p.crossfade} ms`;

  currentSensitivity = p.vad;
  vadSensitivityButtons.forEach(btn => {
    btn.classList.toggle('active', parseInt(btn.getAttribute('data-value'), 10) === p.vad);
  });
}

function clearActivePreset() {
  presetButtons.forEach(b => b.classList.remove('active'));
}

function setupPresets() {
  presetButtons.forEach(btn => {
    btn.addEventListener('click', () => {
      const presetKey = btn.getAttribute('data-preset');
      applyPreset(presetKey);
    });
  });
}

// Info Popovers
function setupPopovers() {
  document.querySelectorAll('.info-tooltip-wrapper').forEach(wrapper => {
    const btn = wrapper.querySelector('.btn-info');
    if (btn) {
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const isOpen = wrapper.classList.contains('is-open');
        document.querySelectorAll('.info-tooltip-wrapper').forEach(w => w.classList.remove('is-open'));
        if (!isOpen) wrapper.classList.add('is-open');
      });
    }
  });

  document.addEventListener('click', () => {
    document.querySelectorAll('.info-tooltip-wrapper').forEach(w => w.classList.remove('is-open'));
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      document.querySelectorAll('.info-tooltip-wrapper').forEach(w => w.classList.remove('is-open'));
    }
  });
}

// Wails Backend & Runtime Resolvers
async function getApp(maxRetries = 20, delayMs = 50) {
  for (let i = 0; i < maxRetries; i++) {
    if (window.go && window.go.main && window.go.main.App) {
      return window.go.main.App;
    }
    await new Promise(resolve => setTimeout(resolve, delayMs));
  }
  return null;
}

async function getRuntime(maxRetries = 20, delayMs = 50) {
  for (let i = 0; i < maxRetries; i++) {
    if (window.runtime && window.runtime.EventsOn) {
      return window.runtime;
    }
    await new Promise(resolve => setTimeout(resolve, delayMs));
  }
  return null;
}

// Check FFmpeg Status
async function checkSystemStatus() {
  try {
    const app = await getApp();
    if (app) {
      const res = await app.CheckFFmpeg();
      if (res && res.installed) {
        ffmpegWarningEl.classList.add('hidden');
      } else {
        ffmpegWarningEl.classList.remove('hidden');
      }
    }
  } catch (err) {
    console.error('CheckFFmpeg error:', err);
  }
}

// Set Loaded File Details
function setLoadedFile(info) {
  if (!info || !info.path) return;
  loadedFileInfo = info;
  fileNameEl.textContent = info.filename;
  
  const chStr = info.channels === 1 ? 'Mono' : info.channels === 2 ? 'Stereo' : `${info.channels} ch`;
  const srStr = `${(info.sample_rate / 1000).toFixed(1)} kHz`;
  fileMetaEl.textContent = `Duration: ${formatDuration(info.duration)} • ${srStr} • ${chStr} • ${formatBytes(info.size_bytes)}`;

  emptyStateEl.classList.add('hidden');
  loadedStateEl.classList.remove('hidden');

  // Set default output destination path
  const lastDot = info.path.lastIndexOf('.');
  const ext = lastDot !== -1 ? info.path.substring(lastDot) : '.mp3';
  const basePath = lastDot !== -1 ? info.path.substring(0, lastDot) : info.path;
  outputPathInput.value = `${basePath}_trimmed${ext}`;

  btnProcess.disabled = false;
  btnDryRun.disabled = false;

  // Hide any previous results
  resultSection.classList.add('hidden');
  progressSection.classList.add('hidden');
}

// Open File Dialog
async function handleSelectFile() {
  try {
    const app = await getApp();
    if (app) {
      const info = await app.SelectAudioFile();
      if (info) {
        setLoadedFile(info);
      }
    }
  } catch (err) {
    alert("Failed to load audio: " + err);
  }
}

// Browse Output Save Dialog
async function handleBrowseOutput() {
  if (!loadedFileInfo) return;
  try {
    const app = await getApp();
    if (app) {
      const defaultName = outputPathInput.value.split(/[\\/]/).pop() || `${loadedFileInfo.filename}_trimmed.mp3`;
      const selected = await app.SelectOutputLocation(defaultName);
      if (selected) {
        outputPathInput.value = selected;
      }
    }
  } catch (err) {
    console.error('Browse output error:', err);
  }
}

// Process Audio via Backend
async function handleRun(isDryRun) {
  if (!loadedFileInfo || !loadedFileInfo.path) {
    alert("Please select or drop an audio file first.");
    return;
  }

  const opts = {
    input_path: loadedFileInfo.path,
    output_path: outputPathInput.value,
    min_silence_len_ms: parseInt(minSilenceSlider.value, 10),
    padding_ms: parseInt(paddingSlider.value, 10),
    crossfade_ms: parseInt(crossfadeSlider.value, 10),
    vad_sensitivity: currentSensitivity,
    dry_run: isDryRun,
  };

  btnProcess.disabled = true;
  btnDryRun.disabled = true;
  resultSection.classList.add('hidden');
  progressSection.classList.remove('hidden');

  progressTitle.textContent = isDryRun ? "Simulating Audio Trimming (Dry Run)..." : "Trimming Audio Silence...";
  updateProgress("start", 5, "Starting processing pipeline...");

  try {
    const app = await getApp();
    if (!app) throw new Error("Backend connection is not ready.");
    const result = await app.ProcessAudio(opts);
    lastResult = result;
    showResult(result, isDryRun);
  } catch (err) {
    console.error("Audio processing error:", err);
    alert("Audio processing failed:\n" + (err.message || err));
    progressSection.classList.add('hidden');
  } finally {
    btnProcess.disabled = false;
    btnDryRun.disabled = false;
  }
}

// Update Progress UI
function updateProgress(stage, percent, message) {
  const rounded = Math.round(percent);
  progressBar.style.width = `${rounded}%`;
  progressPercent.textContent = `${rounded}%`;
  progressMessage.textContent = message;
}

// Display Result Summary
function showResult(res, isDryRun) {
  progressSection.classList.add('hidden');
  resultSection.classList.remove('hidden');

  if (isDryRun) {
    resultTitle.textContent = "Dry Run Simulation Complete";
    resultSubtitle.textContent = "Preview of time savings (no output file was written).";
    btnShowFinder.classList.add('hidden');
  } else {
    resultTitle.textContent = "Audio Trimming Complete!";
    resultSubtitle.textContent = `Saved to: ${res.output_path.split(/[\\/]/).pop()}`;
    btnShowFinder.classList.remove('hidden');
  }

  metricOriginal.textContent = formatDuration(res.original_duration);
  metricOutput.textContent = formatDuration(res.output_duration);
  metricSaved.textContent = `-${formatDuration(res.time_removed)} (${res.percent_removed.toFixed(1)}%)`;
  metricGaps.textContent = `${res.gaps_reshaped} (${res.speech_segments_count} speech blocks)`;
}

// Show in Finder
async function handleShowFinder() {
  if (lastResult && lastResult.output_path) {
    try {
      const app = await getApp();
      if (app) {
        await app.ShowInFolder(lastResult.output_path);
      }
    } catch (err) {
      console.error('Show in folder error:', err);
    }
  }
}

// Start New Trim
function handleNewTrim() {
  resultSection.classList.add('hidden');
  handleSelectFile();
}

// Setup Drag & Drop Handling
function setupDragAndDrop() {
  ['dragenter', 'dragover'].forEach(name => {
    window.addEventListener(name, (e) => {
      e.preventDefault();
      dropzoneEl.classList.add('drag-over');
    });
  });

  ['dragleave', 'drop'].forEach(name => {
    window.addEventListener(name, (e) => {
      e.preventDefault();
      dropzoneEl.classList.remove('drag-over');
    });
  });
}

// Inspect and Load a file path
async function loadFilePath(filePath) {
  if (!filePath) return;
  try {
    const app = await getApp();
    if (app) {
      const info = await app.InspectAudioPath(filePath);
      if (info) setLoadedFile(info);
    }
  } catch (err) {
    console.error('Error inspecting file path:', err);
    alert('Could not inspect audio file: ' + err);
  }
}

// Initialize Application
async function init() {
  setupTheme();
  setupPresets();
  setupPopovers();
  setupDragAndDrop();

  // Slider UI updates
  minSilenceSlider.addEventListener('input', (e) => {
    clearActivePreset();
    minSilenceVal.textContent = `${e.target.value} ms`;
    if (parseInt(paddingSlider.value) > parseInt(e.target.value)) {
      paddingSlider.value = e.target.value;
      paddingVal.textContent = `${e.target.value} ms`;
    }
  });

  paddingSlider.addEventListener('input', (e) => {
    clearActivePreset();
    if (parseInt(e.target.value) > parseInt(minSilenceSlider.value)) {
      e.target.value = minSilenceSlider.value;
    }
    paddingVal.textContent = `${e.target.value} ms`;

    if (parseInt(crossfadeSlider.value) >= parseInt(e.target.value)) {
      crossfadeSlider.value = Math.max(10, parseInt(e.target.value) - 50);
      crossfadeVal.textContent = `${crossfadeSlider.value} ms`;
    }
  });

  crossfadeSlider.addEventListener('input', (e) => {
    clearActivePreset();
    if (parseInt(e.target.value) >= parseInt(paddingSlider.value)) {
      e.target.value = Math.max(10, parseInt(paddingSlider.value) - 10);
    }
    crossfadeVal.textContent = `${e.target.value} ms`;
  });

  // VAD Sensitivity Buttons
  vadSensitivityButtons.forEach(btn => {
    btn.addEventListener('click', () => {
      clearActivePreset();
      vadSensitivityButtons.forEach(b => b.classList.remove('active'));
      btn.classList.add('active');
      currentSensitivity = parseInt(btn.getAttribute('data-value'), 10);
    });
  });

  // Action Buttons
  btnSelectFile.addEventListener('click', handleSelectFile);
  btnChangeFile.addEventListener('click', handleSelectFile);
  btnBrowseOutput.addEventListener('click', handleBrowseOutput);
  btnProcess.addEventListener('click', () => handleRun(false));
  btnDryRun.addEventListener('click', () => handleRun(true));
  btnShowFinder.addEventListener('click', handleShowFinder);
  btnNewTrim.addEventListener('click', handleNewTrim);

  // Check FFmpeg
  await checkSystemStatus();

  // Register Wails Runtime Events
  const runtimeObj = await getRuntime();
  if (runtimeObj) {
    runtimeObj.EventsOn("trim_progress", (data) => {
      if (data) {
        updateProgress(data.stage, data.percent, data.message);
      }
    });

    runtimeObj.EventsOn("file_dropped", (filePath) => {
      if (filePath) {
        loadFilePath(filePath);
      }
    });

    if (typeof runtimeObj.OnFileDrop === 'function') {
      runtimeObj.OnFileDrop((x, y, paths) => {
        if (paths && paths.length > 0) {
          loadFilePath(paths[0]);
        }
      });
    }
  }
}

document.addEventListener('DOMContentLoaded', init);
