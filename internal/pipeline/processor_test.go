package pipeline

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"os"
	"testing"

	xdraw "golang.org/x/image/draw"
)

func makeNoisyTestPNG(w, h int) []byte {
	rng := rand.New(rand.NewSource(42))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x*3 + rng.Intn(40)) % 256),
				G: uint8((y*3 + rng.Intn(40)) % 256),
				B: uint8(((x + y) + rng.Intn(40)) % 256),
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func TestProcessExactDimensionsAndRange(t *testing.T) {
	outDir := t.TempDir()
	proc := NewProcessor(nil, outDir)

	src := makeNoisyTestPNG(800, 800)
	res, err := proc.Process(context.Background(), Request{
		InputBytes:  src,
		FileName:    "photo.png",
		RuleText:    "200x230 20-50kb jpg",
		UpscaleMode: "off",
	})
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}

	if res.OutputWidth != 200 || res.OutputHeight != 230 {
		t.Fatalf("dims = %dx%d, want 200x230", res.OutputWidth, res.OutputHeight)
	}
	if res.OutputBytes < 20*1024 || res.OutputBytes > 50*1024 {
		t.Fatalf("bytes = %d, want 20480..51200", res.OutputBytes)
	}
	if !res.AllPassed {
		t.Fatalf("expected AllPassed=true, checks=%+v", res.Checks)
	}
	if _, err := os.Stat(res.OutputPath); err != nil {
		t.Fatalf("expected output file on disk: %v", err)
	}

	// Ensure padded/encoded JPEG is still cleanly decodable.
	decoded, fmtName, err := image.Decode(bytes.NewReader(res.EncodedBytes))
	if err != nil {
		t.Fatalf("decode output jpeg failed: %v", err)
	}
	if fmtName != "jpeg" {
		t.Fatalf("format = %q, want jpeg", fmtName)
	}
	if decoded.Bounds().Dx() != 200 || decoded.Bounds().Dy() != 230 {
		t.Fatalf("decoded dims = %dx%d, want 200x230", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}
}

func TestProcessWebP(t *testing.T) {
	proc := NewProcessor(nil, t.TempDir())
	src := makeNoisyTestPNG(600, 600)

	res, err := proc.Process(context.Background(), Request{
		InputBytes:  src,
		FileName:    "avatar.png",
		RuleText:    "256x256 <=30kb webp",
		UpscaleMode: "off",
	})
	if err != nil {
		t.Fatalf("WebP Process failed: %v", err)
	}
	if res.OutputWidth != 256 || res.OutputHeight != 256 {
		t.Fatalf("dims = %dx%d, want 256x256", res.OutputWidth, res.OutputHeight)
	}
	if res.OutputBytes > 30*1024 {
		t.Fatalf("bytes = %d > 30720", res.OutputBytes)
	}
	if !res.AllPassed {
		t.Fatalf("expected AllPassed=true, checks=%+v", res.Checks)
	}
}

func TestCheckUpscaleMatchesRejectsBlankOutput(t *testing.T) {
	in, _ := png.Decode(bytes.NewReader(makeNoisyTestPNG(64, 64)))

	good := image.NewRGBA(image.Rect(0, 0, 256, 256))
	xdraw.CatmullRom.Scale(good, good.Bounds(), in, in.Bounds(), xdraw.Src, nil)
	if err := checkUpscaleMatches(in, good); err != nil {
		t.Fatalf("faithful upscale rejected: %v", err)
	}

	black := image.NewRGBA(image.Rect(0, 0, 256, 256)) // all zero = black
	if err := checkUpscaleMatches(in, black); err == nil {
		t.Fatal("black upscale accepted")
	}
}
