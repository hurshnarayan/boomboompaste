//go:build windows

package upscayl

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunnerExtractsAndUpscalesOnWindowsGPU(t *testing.T) {
	r := NewRunner()
	if err := r.EnsureReady(); err != nil {
		t.Fatalf("EnsureReady failed: %v", err)
	}
	models := r.AvailableModels()
	if len(models) == 0 {
		t.Fatal("expected at least one embedded model")
	}

	tmpDir := t.TempDir()
	inPath := filepath.Join(tmpDir, "in.png")
	outPath := filepath.Join(tmpDir, "out.png")

	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 8), G: uint8(y * 8), B: 180, A: 255})
		}
	}
	f, err := os.Create(inPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	note, err := r.Upscale(context.Background(), inPath, outPath, "upscayl-lite-4x")
	if err != nil {
		t.Fatalf("Upscale failed: %v", err)
	}
	if !strings.Contains(note, "upscayl-lite-4x") {
		t.Fatalf("unexpected note: %q", note)
	}

	outFile, err := os.Open(outPath)
	if err != nil {
		t.Fatalf("open upscaled file: %v", err)
	}
	defer outFile.Close()
	outImg, err := png.Decode(outFile)
	if err != nil {
		t.Fatalf("decode upscaled png: %v", err)
	}
	if outImg.Bounds().Dx() != 128 || outImg.Bounds().Dy() != 128 {
		t.Fatalf("expected 128x128 upscaled output, got %dx%d", outImg.Bounds().Dx(), outImg.Bounds().Dy())
	}
}
