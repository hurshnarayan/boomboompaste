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

	if runtime.GOOS != "windows" {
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

	r.binPath = filepath.Join(binDir, "upscayl-bin.exe")
	if err := extractIfChanged(assets.EmbeddedRuntime, "upscayl/upscayl-bin.exe", r.binPath); err != nil {
		r.initErr = err
		return err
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

	sort.Slice(models, func(i, j int) bool {
		return models[i].ID < models[j].ID
	})
	return models
}

// Upscale runs upscayl-bin.exe on inputPath and writes the upscaled PNG to outputPath.
func (r *Runner) Upscale(ctx context.Context, inputPath string, outputPath string, modelID string) (string, error) {
	if err := r.EnsureReady(); err != nil {
		return "", err
	}

	models := r.AvailableModels()
	selected := ModelInfo{ID: "upscayl-lite-4x"}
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

	runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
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

	cmd := exec.CommandContext(runCtx, r.binPath, args...)
	hideConsoleWindow(cmd)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("upscayl failed (%w): %s", err, strings.TrimSpace(out.String()))
	}

	gpuLine := parseGPUInfo(out.String())
	if gpuLine != "" {
		return fmt.Sprintf("%s on %s", selected.ID, gpuLine), nil
	}
	return selected.ID, nil
}

func appRuntimeDir() string {
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		return filepath.Join(localAppData, "BoomBoomPaste", "runtime")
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
