//go:build windows

package pipeline

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"strings"
	"testing"

	xdraw "golang.org/x/image/draw"

	"boomboompaste/internal/upscayl"
)

// Large photos must still go through Upscayl (not just a plain shrink) and
// land exactly on the requested spec.
func TestProcessUpscaylEnhancesAnySourceSize(t *testing.T) {
	r := upscayl.NewRunner()
	if err := r.EnsureReady(); err != nil {
		t.Fatalf("EnsureReady: %v", err)
	}
	proc := NewProcessor(r, t.TempDir())

	cases := []struct {
		name, rule string
		srcW, srcH int
		w, h       int
	}{
		{"large landscape to small portrait", "200x230 20-50kb jpg", 1600, 1100, 200, 230},
		{"small source enlarged", "512x512 <=200kb webp", 90, 100, 512, 512},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := proc.Process(context.Background(), Request{
				InputBytes: makeNoisyTestPNG(c.srcW, c.srcH), FileName: "src.png",
				RuleText: c.rule, UpscaleMode: "auto",
			})
			if err != nil {
				t.Fatalf("Process: %v", err)
			}
			t.Logf("%dx%d -> %dx%d %s %.1fKB note=%q %dms", res.SourceWidth, res.SourceHeight,
				res.OutputWidth, res.OutputHeight, res.OutputFormat, float64(res.OutputBytes)/1024, res.UpscaleNote, res.ElapsedMs)
			if !res.Upscaled {
				t.Fatalf("Upscayl did not run: %s", res.UpscaleNote)
			}
			if res.OutputWidth != c.w || res.OutputHeight != c.h || !res.AllPassed {
				t.Fatalf("spec not met: %dx%d checks=%+v", res.OutputWidth, res.OutputHeight, res.Checks)
			}
			if b := res.BeforeImage.Bounds(); b.Dx() != c.w || b.Dy() != c.h {
				t.Fatalf("before preview %dx%d, want %dx%d", b.Dx(), b.Dy(), c.w, c.h)
			}
		})
	}
}

// A large but blurry photo (a small image blown up) is shrunk toward its real
// detail size, but only as far as one 4x pass can recover (a quarter of the
// target), so the model rebuilds rather than invents features.
func TestProcessBlurrySourceShrinksForOnePass(t *testing.T) {
	r := upscayl.NewRunner()
	if err := r.EnsureReady(); err != nil {
		t.Fatalf("EnsureReady: %v", err)
	}
	proc := NewProcessor(r, t.TempDir())

	small, _ := png.Decode(bytes.NewReader(makeNoisyTestPNG(120, 120)))
	blurry := image.NewRGBA(image.Rect(0, 0, 1000, 1000))
	xdraw.CatmullRom.Scale(blurry, blurry.Bounds(), small, small.Bounds(), xdraw.Src, nil)
	if f := detailFraction(blurry); f > 0.3 {
		t.Fatalf("detailFraction(blurry) = %.2f, want <= 0.3", f)
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, blurry)

	lastPct := -1.0
	res, err := proc.Process(context.Background(), Request{
		InputBytes: buf.Bytes(), FileName: "blurry.png",
		RuleText: "1080x1080 300-900kb jpg", UpscaleMode: "auto",
		Progress: func(p float64) { lastPct = p },
	})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	t.Logf("note=%q %dms", res.UpscaleNote, res.ElapsedMs)
	if !res.Upscaled || !strings.Contains(res.UpscaleNote, "1 pass from 270x270") {
		t.Fatalf("want 1 Upscayl pass from 270x270, got upscaled=%v note=%q", res.Upscaled, res.UpscaleNote)
	}
	if res.OutputWidth != 1080 || res.OutputHeight != 1080 || !res.AllPassed {
		t.Fatalf("spec not met: %dx%d checks=%+v", res.OutputWidth, res.OutputHeight, res.Checks)
	}
	if lastPct < 99 {
		t.Fatalf("progress ended at %.0f%%, want ~100", lastPct)
	}
}
