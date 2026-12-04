package upscayl

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"boomboompaste/assets"
)

// ModelInfo describes an available Real-ESRGAN NCNN model.
type ModelInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Dir   string `json:"dir"`
}

// Runner extracts and invokes upscayl-bin.exe using the local Vulkan GPU.
type Runner struct {
	mu         sync.Mutex
	ready      bool
	binPath    string
	modelsDirs []string
	initErr    error
}

// DefaultModelID is the bundled model used unless another is chosen.
const DefaultModelID = "upscayl-lite-4x"

// NewRunner creates an Upscayl GPU runner.
func NewRunner() *Runner {
	return &Runner{}
}

// EnsureReady unpacks the embedded upscayl-bin.exe and default model once.
func (r *Runner) EnsureReady() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ready {
		return r.initErr
	}
	r.ready = true

	if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		if path, err := exec.LookPath("upscayl-bin"); err == nil {
			r.binPath = path
			return nil
		}
		r.initErr = fmt.Errorf("upscayl-bin not available on %s", runtime.GOOS)
		return r.initErr
	}

	baseDir := appRuntimeDir()
	binDir := filepath.Join(baseDir, "bin")
	modelsDir := filepath.Join(baseDir, "models")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		r.initErr = err
		return err
	}
	if err := os.MkdirAll(modelsDir, 0o755); err != nil {
		r.initErr = err
		return err
	}

	binName := "upscayl-bin"
	if runtime.GOOS == "windows" {
		binName = "upscayl-bin.exe"
	}
	r.binPath = filepath.Join(binDir, binName)
	if err := extractIfChanged(assets.EmbeddedRuntime, "upscayl/"+binName, r.binPath); err != nil {
		if path, lookErr := exec.LookPath("upscayl-bin"); lookErr == nil {
			r.binPath = path
		} else {
			r.initErr = err
			return err
		}
	}

	for _, name := range []string{"upscayl-lite-4x.bin", "upscayl-lite-4x.param"} {
		dst := filepath.Join(modelsDir, name)
		if err := extractIfChanged(assets.EmbeddedRuntime, "models/"+name, dst); err != nil {
			r.initErr = err
			return err
		}
	}

	r.modelsDirs = []string{modelsDir}
	if exePath, err := os.Executable(); err == nil {
		exeModels := filepath.Join(filepath.Dir(exePath), "models")
		if info, err := os.Stat(exeModels); err == nil && info.IsDir() {
			r.modelsDirs = append([]string{exeModels}, r.modelsDirs...)
		}
	}
	return nil
}

// AvailableModels returns discovered NCNN model pairs.
func (r *Runner) AvailableModels() []ModelInfo {
	_ = r.EnsureReady()
	seen := make(map[string]bool)
	var models []ModelInfo

	for _, dir := range r.modelsDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".param") {
				continue
			}
			id := strings.TrimSuffix(entry.Name(), ".param")
			if seen[id] {
				continue
			}
			binFile := filepath.Join(dir, id+".bin")
			if _, err := os.Stat(binFile); err != nil {
				continue
			}
			seen[id] = true
			models = append(models, ModelInfo{
				ID:    id,
				Label: humanizeModelName(id),
				Dir:   dir,
			})
		}
	}

	// Default model first: the UI preselects the first entry.
	sort.Slice(models, func(i, j int) bool {
		if (models[i].ID == DefaultModelID) != (models[j].ID == DefaultModelID) {
			return models[i].ID == DefaultModelID
		}
		return models[i].ID < models[j].ID
	})
	return models
}

// Upscale runs upscayl-bin on inputPath and writes the upscaled PNG to outputPath.
func (r *Runner) Upscale(ctx context.Context, inputPath string, outputPath string, modelID string) (string, error) {
	return r.UpscaleWithProgress(ctx, inputPath, outputPath, modelID, nil)
}

// UpscaleWithProgress is Upscale, reporting upscayl-bin's per-tile progress
// (0-100) to onProgress as it runs. onProgress may be nil.
func (r *Runner) UpscaleWithProgress(ctx context.Context, inputPath string, outputPath string, modelID string, onProgress func(pct float64)) (string, error) {
	return r.UpscaleTiled(ctx, inputPath, outputPath, modelID, 0, onProgress)
}

// UpscaleTiled is UpscaleWithProgress with an explicit GPU tile size (-t);
// 0 lets upscayl-bin choose from available VRAM.
func (r *Runner) UpscaleTiled(ctx context.Context, inputPath string, outputPath string, modelID string, tileSize int, onProgress func(pct float64)) (string, error) {
	if err := r.EnsureReady(); err != nil {
		return "", err
	}

	models := r.AvailableModels()
	selected := ModelInfo{ID: DefaultModelID}
	if len(models) > 0 {
		selected = models[0]
		for _, m := range models {
			if m.ID == modelID {
				selected = m
				break
			}
		}
	}
	if selected.Dir == "" && len(r.modelsDirs) > 0 {
		selected.Dir = r.modelsDirs[0]
	}

	runCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	args := []string{
		"-i", inputPath,
		"-o", outputPath,
		"-m", selected.Dir,
		"-n", selected.ID,
		"-z", "4",
		"-s", "4",
		"-f", "png",
		"-v",
	}
	if tileSize > 0 {
		args = append(args, "-t", strconv.Itoa(tileSize))
	}

	cmd := exec.CommandContext(runCtx, r.binPath, args...)
	hideConsoleWindow(cmd)

	var out bytes.Buffer
	pw := &progressWriter{buf: &out, onProgress: onProgress}
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("upscayl failed (%w): %s", err, strings.TrimSpace(out.String()))
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.Contains(line, inputPath) {
			continue
		}
		if l := strings.ToLower(line); strings.Contains(l, "error") || strings.Contains(l, "failed") {
			return "", fmt.Errorf("upscayl reported: %s", strings.TrimSpace(line))
		}
	}

	gpuLine := parseGPUInfo(out.String())
	if gpuLine != "" {
		return fmt.Sprintf("%s on %s", selected.ID, gpuLine), nil
	}
	return selected.ID, nil
}

type progressWriter struct {
	mu         sync.Mutex
	buf        *bytes.Buffer
	line       []byte
	onProgress func(pct float64)
}

func (w *progressWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf.Write(p)
	for _, c := range p {
		if c != '\n' && c != '\r' {
			w.line = append(w.line, c)
			continue
		}
		if s := strings.TrimSpace(string(w.line)); w.onProgress != nil && strings.HasSuffix(s, "%") {
			if pct, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64); err == nil {
				w.onProgress(pct)
			}
		}
		w.line = w.line[:0]
	}
	return len(p), nil
}

func appRuntimeDir() string {
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		return filepath.Join(localAppData, "BoomBoomPaste", "runtime")
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		return filepath.Join(cfgDir, "BoomBoomPaste", "runtime")
	}
	return filepath.Join(os.TempDir(), "BoomBoomPaste", "runtime")
}

func extractIfChanged(fsys fs.FS, srcPath string, dstPath string) error {
	data, err := fs.ReadFile(fsys, srcPath)
	if err != nil {
		return fmt.Errorf("read embedded %s: %w", srcPath, err)
	}
	if info, err := os.Stat(dstPath); err == nil && info.Size() == int64(len(data)) {
		return nil
	}
	tmpPath := dstPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o755); err != nil {
		return fmt.Errorf("write %s: %w", dstPath, err)
	}
	return os.Rename(tmpPath, dstPath)
}

func humanizeModelName(id string) string {
	switch id {
	case "upscayl-lite-4x":
		return "Upscayl Lite 4x (Fast GPU)"
	case "upscayl-standard-4x":
		return "Upscayl Standard 4x"
	case "ultrasharp-4x":
		return "UltraSharp 4x"
	default:
		return id
	}
}

func parseGPUInfo(log string) string {
	for _, line := range strings.Split(log, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[0 ") {
			if idx := strings.Index(line, "]"); idx > 3 {
				return strings.TrimSpace(line[3:idx])
			}
		}
	}
	return ""
}
