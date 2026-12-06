package pipeline

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	xdraw "golang.org/x/image/draw"
)

const (
	codeformerModelURL = "https://huggingface.co/facefusion/models-3.0.0/resolve/main/codeformer.onnx"
	codeformerFileName = "codeformer.onnx"
	codeformerWeight   = 0.55
)

// FaceRestoreStatus reports whether local CodeFormer + ONNX Runtime are ready.
type FaceRestoreStatus struct {
	Ready      bool   `json:"ready"`
	Supported  bool   `json:"supported"`
	ModelPath  string `json:"modelPath"`
	RuntimeLib string `json:"runtimeLib"`
}

func faceRuntimeBaseDir() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "BoomBoomPaste", "runtime")
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		return filepath.Join(cfgDir, "BoomBoomPaste", "runtime")
	}
	return filepath.Join(os.TempDir(), "BoomBoomPaste", "runtime")
}

func codeformerModelPath() string {
	return filepath.Join(faceRuntimeBaseDir(), "face_models", codeformerFileName)
}

func normalizeFaceRestoreMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "on", "always", "true":
		return "on"
	case "auto":
		return "auto"
	default:
		return "off"
	}
}

// GetFaceRestoreStatus returns availability of CodeFormer + ONNX Runtime on this system.
func GetFaceRestoreStatus() FaceRestoreStatus {
	return getFaceRestoreStatusPlatform()
}

// EnsureFaceRestoreReady makes sure CodeFormer + ONNX Runtime are available locally,
// downloading them into BoomBoomPaste's runtime directory on demand if missing.
func EnsureFaceRestoreReady(ctx context.Context, onProgress func(pct float64)) error {
	return ensureFaceRestoreReadyPlatform(ctx, onProgress)
}

// RestoreFaces runs CodeFormer face restoration when faces are detected and mode allows.
func RestoreFaces(ctx context.Context, img image.Image, mode string, onProgress func(pct float64)) (image.Image, bool, string, error) {
	return RestoreFacesWithVariation(ctx, img, mode, 0, onProgress)
}

func codeformerWeightForVariation(variation int) float64 {
	if variation <= 0 {
		return codeformerWeight
	}
	weights := []float64{codeformerWeight, 0.35, 0.72, 0.22, 0.85}
	return weights[variation%len(weights)]
}

// RestoreFacesWithVariation runs CodeFormer with a curated fidelity weight determined by variation pass.
func RestoreFacesWithVariation(ctx context.Context, img image.Image, mode string, variation int, onProgress func(pct float64)) (image.Image, bool, string, error) {
	m := normalizeFaceRestoreMode(mode)
	if m == "off" || img == nil {
		return img, false, "", nil
	}
	if runtime.GOOS != "darwin" {
		return img, false, "", nil
	}

	faces := DetectFaces(img)
	if len(faces) == 0 {
		return img, false, "", nil
	}

	status := GetFaceRestoreStatus()
	if !status.Ready {
		if m == "auto" {
			return img, false, "", nil
		}
		if err := EnsureFaceRestoreReady(ctx, func(p float64) {
			if onProgress != nil {
				onProgress(p * 0.4)
			}
		}); err != nil {
			return img, false, "", err
		}
	}

	b := img.Bounds()
	iw, ih := float64(b.Dx()), float64(b.Dy())

	// In auto mode, skip if all detected faces are already very large & sharp.
	if m == "auto" {
		needsRestore := false
		for _, f := range faces {
			facePx := math.Max(f.Box.W*iw, f.Box.H*ih)
			if facePx < 900 || detailFraction(img) < 0.86 {
				needsRestore = true
				break
			}
		}
		if !needsRestore {
			return img, false, "", nil
		}
	}

	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)

	weight := codeformerWeightForVariation(variation)
	limit := min(4, len(faces))
	restoredCount := 0
	for i := 0; i < limit; i++ {
		rect := facePatchRect(b, faces[i])
		if rect.Dx() < 24 || rect.Dy() < 24 {
			continue
		}
		patch := cropImage(out, rect)
		restored512, err := runCodeFormerPatch(patch, weight)
		if err != nil {
			if restoredCount == 0 {
				return img, false, "", err
			}
			break
		}
		scaled := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), restored512, restored512.Bounds(), xdraw.Src, nil)
		featherBlendPatch(out, rect, scaled)
		restoredCount++
		if onProgress != nil {
			onProgress(float64(i+1) / float64(limit) * 100)
		}
	}

	if restoredCount == 0 {
		return img, false, "", nil
	}
	if variation > 0 {
		return out, true, fmt.Sprintf("CodeFormer Face Restore (w=%.2f)", weight), nil
	}
	return out, true, "CodeFormer Face Restore", nil
}

func facePatchRect(b image.Rectangle, f FaceObs) image.Rectangle {
	iw, ih := float64(b.Dx()), float64(b.Dy())
	facePx := math.Max(f.Box.W*iw, f.Box.H*ih)
	side := int(math.Round(facePx * 1.90))
	side = max(64, min(side, min(b.Dx(), b.Dy())))

	cx := b.Min.X + int(math.Round((f.Box.X+f.Box.W*0.5)*iw))
	cy := b.Min.Y + int(math.Round((f.Box.Y+f.Box.H*0.44)*ih))

	x0 := max(b.Min.X, min(b.Max.X-side, cx-side/2))
	y0 := max(b.Min.Y, min(b.Max.Y-side, cy-side/2))
	return image.Rect(x0, y0, x0+side, y0+side)
}

func featherBlendPatch(dst *image.RGBA, rect image.Rectangle, patch *image.RGBA) {
	w, h := rect.Dx(), rect.Dy()
	if w <= 0 || h <= 0 {
		return
	}
	marginX := math.Max(4, float64(w)*0.14)
	marginY := math.Max(4, float64(h)*0.14)

	for y := 0; y < h; y++ {
		wy := 1.0
		if float64(y) < marginY {
			wy = 0.5 - 0.5*math.Cos(math.Pi*float64(y)/marginY)
		} else if float64(h-1-y) < marginY {
			wy = 0.5 - 0.5*math.Cos(math.Pi*float64(h-1-y)/marginY)
		}
		for x := 0; x < w; x++ {
			wx := 1.0
			if float64(x) < marginX {
				wx = 0.5 - 0.5*math.Cos(math.Pi*float64(x)/marginX)
			} else if float64(w-1-x) < marginX {
				wx = 0.5 - 0.5*math.Cos(math.Pi*float64(w-1-x)/marginX)
			}
			alpha := wx * wy
			if alpha <= 0.001 {
				continue
			}
			bg := dst.RGBAAt(rect.Min.X+x, rect.Min.Y+y)
			fg := patch.RGBAAt(x, y)
			if alpha >= 0.999 {
				dst.SetRGBA(rect.Min.X+x, rect.Min.Y+y, color.RGBA{R: fg.R, G: fg.G, B: fg.B, A: bg.A})
				continue
			}
			inv := 1.0 - alpha
			dst.SetRGBA(rect.Min.X+x, rect.Min.Y+y, color.RGBA{
				R: uint8(math.Round(float64(fg.R)*alpha + float64(bg.R)*inv)),
				G: uint8(math.Round(float64(fg.G)*alpha + float64(bg.G)*inv)),
				B: uint8(math.Round(float64(fg.B)*alpha + float64(bg.B)*inv)),
				A: bg.A,
			})
		}
	}
}

func downloadFileAtomic(ctx context.Context, url string, dstPath string, onProgress func(pct float64)) error {
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download %s: HTTP %d", filepath.Base(dstPath), resp.StatusCode)
	}

	tmpPath := dstPath + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	total := resp.ContentLength
	var written int64
	buf := make([]byte, 64*1024)
	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				f.Close()
				_ = os.Remove(tmpPath)
				return wErr
			}
			written += int64(n)
			if onProgress != nil && total > 0 {
				onProgress(math.Min(100, float64(written)*100/float64(total)))
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			f.Close()
			_ = os.Remove(tmpPath)
			return rErr
		}
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, dstPath)
}

func downloadONNXRuntimeDylibMac(ctx context.Context, dstLib string) error {
	const ver = "1.20.1"
	arch := "arm64"
	if runtime.GOARCH == "amd64" {
		arch = "x86_64"
	}
	tgzURL := fmt.Sprintf("https://github.com/microsoft/onnxruntime/releases/download/v%s/onnxruntime-osx-%s-%s.tgz", ver, arch, ver)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tgzURL, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download onnxruntime: HTTP %d", resp.StatusCode)
	}
	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	defer gz.Close()

	if err := os.MkdirAll(filepath.Dir(dstLib), 0o755); err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		base := filepath.Base(hdr.Name)
		if hdr.Typeflag == tar.TypeReg && strings.HasPrefix(base, "libonnxruntime.") && strings.HasSuffix(base, ".dylib") {
			tmpPath := dstLib + ".tmp"
			f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				_ = os.Remove(tmpPath)
				return err
			}
			if err := f.Close(); err != nil {
				_ = os.Remove(tmpPath)
				return err
			}
			return os.Rename(tmpPath, dstLib)
		}
	}
	return fmt.Errorf("libonnxruntime.dylib not found in archive")
}
