package pipeline

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	xdraw "golang.org/x/image/draw"

	"boomboompaste/internal/rules"
	"boomboompaste/internal/upscayl"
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

func TestPreAndPostCropWithRotate(t *testing.T) {
	proc := NewProcessor(nil, t.TempDir())
	src := makeNoisyTestPNG(400, 200)

	// Rotate 90deg -> 200x400, crop center half -> 100x200, then resize to 100x200.
	res, err := proc.Process(context.Background(), Request{
		InputBytes:  src,
		FileName:    "card.png",
		RuleText:    "100x200 <=80kb jpg",
		UpscaleMode: "off",
		RotateDeg:   90,
		PreCrop:     &NormRect{X: 0.25, Y: 0.25, W: 0.5, H: 0.5},
	})
	if err != nil {
		t.Fatalf("PreCrop Process failed: %v", err)
	}
	if res.SourceWidth != 100 || res.SourceHeight != 200 {
		t.Fatalf("rotated+cropped source dims = %dx%d, want 100x200", res.SourceWidth, res.SourceHeight)
	}

	// Post-crop half of processed output -> 50x100.
	postRes, err := proc.CropPost(res, NormRect{X: 0, Y: 0, W: 0.5, H: 0.5}, "<=50kb jpg")
	if err != nil {
		t.Fatalf("CropPost failed: %v", err)
	}
	if postRes.OutputWidth != 50 || postRes.OutputHeight != 100 {
		t.Fatalf("post-crop dims = %dx%d, want 50x100", postRes.OutputWidth, postRes.OutputHeight)
	}
	if postRes.OutputBytes > 50*1024 {
		t.Fatalf("post-crop bytes = %d > 51200", postRes.OutputBytes)
	}
}

func TestStitchA4VerticalWhiteSheet(t *testing.T) {
	proc := NewProcessor(nil, t.TempDir())
	front := makeNoisyTestPNG(600, 380)
	back := makeNoisyTestPNG(600, 380)

	res, err := proc.StitchA4(context.Background(), StitchInput{
		FrontBytes:  front,
		BackBytes:   back,
		FrontName:   "aadhaar_front.png",
		BackName:    "aadhaar_back.png",
		FrontCrop:   &NormRect{X: 0.05, Y: 0.05, W: 0.9, H: 0.9},
		BackCrop:    &NormRect{X: 0.05, Y: 0.05, W: 0.9, H: 0.9},
		Layout:      "vertical",
		RuleText:    "a4 <=200kb jpg",
		UpscaleMode: "off",
		CardScale:   0.78,
		Border:      true,
	})
	if err != nil {
		t.Fatalf("StitchA4 failed: %v", err)
	}
	if res.OutputWidth != 1240 || res.OutputHeight != 1754 {
		t.Fatalf("A4 dims = %dx%d, want 1240x1754", res.OutputWidth, res.OutputHeight)
	}
	if res.OutputBytes > 200*1024 || !res.AllPassed {
		t.Fatalf("A4 spec failed: bytes=%d checks=%+v", res.OutputBytes, res.Checks)
	}

	// Top-left margin pixel of the A4 sheet must be white.
	decoded, _, err := image.Decode(bytes.NewReader(res.EncodedBytes))
	if err != nil {
		t.Fatalf("decode A4 sheet: %v", err)
	}
	r, g, b, _ := decoded.At(5, 5).RGBA()
	if r>>8 < 250 || g>>8 < 250 || b>>8 < 250 {
		t.Fatalf("expected white A4 background at (5,5), got rgb(%d,%d,%d)", r>>8, g>>8, b>>8)
	}
}

func makeSyntheticCardOnTeal(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{65, 165, 155, 255}
	draw.Draw(img, img.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)

	// Inner white card with dark header strip + photo + text bars.
	card := image.Rect(w/6, h/5, w*5/6, h*4/5)
	draw.Draw(img, card, image.NewUniform(color.RGBA{245, 245, 245, 255}), image.Point{}, draw.Src)
	header := image.Rect(card.Min.X, card.Min.Y, card.Max.X, card.Min.Y+card.Dy()/5)
	draw.Draw(img, header, image.NewUniform(color.RGBA{35, 125, 185, 255}), image.Point{}, draw.Src)
	photo := image.Rect(card.Min.X+24, header.Max.Y+24, card.Min.X+card.Dx()/4, card.Max.Y-24)
	draw.Draw(img, photo, image.NewUniform(color.RGBA{40, 90, 170, 255}), image.Point{}, draw.Src)
	for i := 0; i < 4; i++ {
		y0 := header.Max.Y + 30 + i*28
		bar := image.Rect(photo.Max.X+24, y0, card.Max.X-24, y0+14)
		draw.Draw(img, bar, image.NewUniform(color.RGBA{80, 80, 85, 255}), image.Point{}, draw.Src)
	}
	return img
}

func TestRemoveBackgroundCardAndSubject(t *testing.T) {
	src := makeSyntheticCardOnTeal(800, 600)
	for _, mode := range []string{"card", "subject"} {
		out, used, err := RemoveBackground(src, mode)
		if err != nil {
			t.Fatalf("RemoveBackground(%s) err = %v", mode, err)
		}
		if out == nil || out.Bounds().Dx() < 100 || out.Bounds().Dy() < 100 {
			t.Fatalf("RemoveBackground(%s) unexpected bounds: %v", mode, out.Bounds())
		}
		// Should be significantly smaller than 800x600 after stripping outer teal margin.
		if out.Bounds().Dx() >= 760 && out.Bounds().Dy() >= 560 {
			t.Fatalf("RemoveBackground(%s) failed to trim outer teal backdrop (%s): %v", mode, used, out.Bounds())
		}
		t.Logf("mode=%s engine=%s out=%dx%d", mode, used, out.Bounds().Dx(), out.Bounds().Dy())
	}

	if samplePath := os.Getenv("BBP_TEST_SAMPLE"); samplePath != "" {
		f, err := os.Open(samplePath)
		if err != nil {
			t.Fatalf("open BBP_TEST_SAMPLE: %v", err)
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			t.Fatalf("decode BBP_TEST_SAMPLE: %v", err)
		}
		outDir := os.Getenv("BBP_TEST_OUTDIR")
		if outDir == "" {
			outDir = t.TempDir()
		}
		for _, mode := range []string{"card", "subject"} {
			out, used, err := RemoveBackground(img, mode)
			if err != nil {
				t.Logf("sample mode=%s err=%v", mode, err)
				continue
			}
			b := out.Bounds()
			chk := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
			for y := 0; y < b.Dy(); y++ {
				for x := 0; x < b.Dx(); x++ {
					if ((x/16)+(y/16))%2 == 0 {
						chk.SetRGBA(x, y, color.RGBA{225, 225, 225, 255})
					} else {
						chk.SetRGBA(x, y, color.RGBA{175, 175, 175, 255})
					}
				}
			}
			draw.Draw(chk, chk.Bounds(), out, b.Min, draw.Over)
			outPath := filepath.Join(outDir, "check_"+mode+".png")
			cf, err := os.Create(outPath)
			if err != nil {
				t.Fatalf("create %s: %v", outPath, err)
			}
			_ = png.Encode(cf, chk)
			cf.Close()
			t.Logf("sample mode=%s engine=%s bounds=%dx%d -> %s", mode, used, b.Dx(), b.Dy(), outPath)
		}
	}
}

func encodeTestPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encodeTestPNG: %v", err)
	}
	return buf.Bytes()
}

func TestProcessRemoveBGTransparentPNG(t *testing.T) {
	proc := NewProcessor(nil, t.TempDir())
	card := makeSyntheticCardOnTeal(800, 600)
	res, err := proc.Process(context.Background(), Request{
		InputBytes:  encodeTestPNG(t, card),
		FileName:    "idcard.png",
		RuleText:    "800x800 png",
		FitMode:     "contain",
		UpscaleMode: "off",
		RemoveBG:    "card",
	})
	if err != nil {
		t.Fatalf("Process RemoveBG=card err = %v", err)
	}
	if res.OutputWidth != 800 || res.OutputHeight != 800 {
		t.Fatalf("unexpected output dims %dx%d", res.OutputWidth, res.OutputHeight)
	}
	decoded, _, err := image.Decode(bytes.NewReader(res.EncodedBytes))
	if err != nil {
		t.Fatalf("decode output png: %v", err)
	}
	// Contain letterbox corner (5,5) must stay transparent for PNG when RemoveBG is enabled.
	_, _, _, a := decoded.At(5, 5).RGBA()
	if a>>8 > 5 {
		t.Fatalf("expected transparent corner in contain PNG output, got alpha=%d", a>>8)
	}
}

func TestStitchA4StripBG(t *testing.T) {
	proc := NewProcessor(nil, t.TempDir())
	cardBytes := encodeTestPNG(t, makeSyntheticCardOnTeal(800, 600))
	res, err := proc.StitchA4(context.Background(), StitchInput{
		FrontBytes:  cardBytes,
		BackBytes:   cardBytes,
		FrontName:   "id_front.png",
		BackName:    "id_back.png",
		Layout:      "vertical",
		RuleText:    "1240x1754 <=300kb jpg",
		UpscaleMode: "off",
		CardScale:   0.72,
		Border:      false,
		RemoveBG:    "card",
	})
	if err != nil {
		t.Fatalf("StitchA4 StripBG err = %v", err)
	}
	if res.OutputWidth != 1240 || res.OutputHeight != 1754 {
		t.Fatalf("A4 dims = %dx%d, want 1240x1754", res.OutputWidth, res.OutputHeight)
	}
	// Outer border and margins around extracted card must remain white on A4 sheet.
	decoded, _, err := image.Decode(bytes.NewReader(res.EncodedBytes))
	if err != nil {
		t.Fatalf("decode A4 jpg: %v", err)
	}
	r, g, b, _ := decoded.At(100, 100).RGBA()
	if r>>8 < 245 || g>>8 < 245 || b>>8 < 245 {
		t.Fatalf("expected clean white sheet near (100,100), got rgb(%d,%d,%d)", r>>8, g>>8, b>>8)
	}
}

func TestPostCropKeepsExplicitTargetFromMaster(t *testing.T) {
	proc := NewProcessor(nil, t.TempDir())
	src := makeNoisyTestPNG(1000, 1000)

	res, err := proc.Process(context.Background(), Request{
		InputBytes:  src,
		FileName:    "portrait.png",
		RuleText:    "200x230 20-50kb jpg",
		UpscaleMode: "off",
	})
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}
	if res.MasterImage == nil || res.MasterImage.Bounds().Dx() < 800 {
		t.Fatalf("expected high-res MasterImage cached, got %v", res.MasterImage)
	}

	// Post-crop a 50% sub-region while keeping the 200x230 target rule:
	// must resize cleanly from MasterImage back to 200x230 instead of shrinking to 100x115.
	postRes, err := proc.CropPost(res, NormRect{X: 0.2, Y: 0.1, W: 0.5, H: 0.5}, "200x230 20-50kb jpg")
	if err != nil {
		t.Fatalf("CropPost failed: %v", err)
	}
	if postRes.OutputWidth != 200 || postRes.OutputHeight != 230 {
		t.Fatalf("post-crop dims = %dx%d, want 200x230", postRes.OutputWidth, postRes.OutputHeight)
	}
	if !postRes.AllPassed {
		t.Fatalf("expected AllPassed=true, checks=%+v", postRes.Checks)
	}
}

func TestShouldEnhancePreparedPolicy(t *testing.T) {
	// Standard 1080p image or crop -> must enhance in auto mode.
	smallCrop := image.NewRGBA(image.Rect(0, 0, 600, 700))
	specAuto, _ := rules.Parse("200x230 <=50kb jpg")
	if ok, note := shouldEnhancePrepared(specAuto, smallCrop, 200, 230); !ok {
		t.Fatalf("expected small/medium crop to enhance in auto mode, got skip: %s", note)
	}

	// Massive (>2000px) ultra-sharp image shrunk >2x -> auto bypasses; always runs.
	// Crisp 32px geometric blocks stay razor-sharp in detail analysis (detailFraction=1.0).
	sharpBig := image.NewRGBA(image.Rect(0, 0, 2400, 2400))
	for y := 0; y < 2400; y++ {
		for x := 0; x < 2400; x++ {
			if ((x/32)^(y/32))&1 == 0 {
				sharpBig.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
			} else {
				sharpBig.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
			}
		}
	}
	if ok, _ := shouldEnhancePrepared(specAuto, sharpBig, 200, 230); ok {
		t.Fatal("expected >2000px ultra-sharp image downscaled >2x to bypass in auto mode")
	}
	specAlways := specAuto
	specAlways.UpscaleMode = "always"
	if ok, _ := shouldEnhancePrepared(specAlways, sharpBig, 200, 230); !ok {
		t.Fatal("expected UpscaleMode=always to enhance even >2000px sharp image")
	}
}

func TestScreenshotPipelineWithGPU(t *testing.T) {
	sample := os.Getenv("BBP_E2E_SCREENSHOT")
	if sample == "" {
		t.Skip("set BBP_E2E_SCREENSHOT to run live GPU screenshot verification")
	}
	data, err := os.ReadFile(sample)
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}
	outDir := os.Getenv("BBP_TEST_OUTDIR")
	if outDir == "" {
		outDir = t.TempDir()
	}

	runner := upscayl.NewRunner()
	if err := runner.EnsureReady(); err != nil {
		t.Fatalf("EnsureReady: %v", err)
	}
	proc := NewProcessor(runner, outDir)

	// 1. Tiny tilted card crop ("Probability Scribe") -> 200x230 20-50kb jpg
	probRes, err := proc.Process(context.Background(), Request{
		InputBytes: data,
		FileName:   "prob.jpg",
		RuleText:   "200x230 20-50kb jpg",
		PreCrop:    &NormRect{X: 535.0 / 1920, Y: 90.0 / 1080, W: 145.0 / 1920, H: 105.0 / 1080},
	})
	if err != nil {
		t.Fatalf("prob crop failed: %v", err)
	}
	t.Logf("prob_200x230: %dx%d %dB Q=%d upscaled=%v (%s) master=%v elapsed=%dms path=%s",
		probRes.OutputWidth, probRes.OutputHeight, probRes.OutputBytes, probRes.QualityUsed,
		probRes.Upscaled, probRes.UpscaleNote, probRes.MasterImage.Bounds().Size(), probRes.ElapsedMs, probRes.OutputPath)

	// 2. Center window crop ("Circular Queue") -> 400x260 <=80kb jpg + Post-Crop zoom into button
	cqRes, err := proc.Process(context.Background(), Request{
		InputBytes: data,
		FileName:   "cq.jpg",
		RuleText:   "400x260 <=80kb jpg",
		PreCrop:    &NormRect{X: 785.0 / 1920, Y: 110.0 / 1080, W: 350.0 / 1920, H: 225.0 / 1080},
	})
	if err != nil {
		t.Fatalf("cq crop failed: %v", err)
	}
	t.Logf("cq_400x260: %dx%d %dB Q=%d upscaled=%v (%s) master=%v elapsed=%dms path=%s",
		cqRes.OutputWidth, cqRes.OutputHeight, cqRes.OutputBytes, cqRes.QualityUsed,
		cqRes.Upscaled, cqRes.UpscaleNote, cqRes.MasterImage.Bounds().Size(), cqRes.ElapsedMs, cqRes.OutputPath)

	postRes, err := proc.CropPost(cqRes, NormRect{X: 0.02, Y: 0.72, W: 0.56, H: 0.25}, "260x80 <=60kb jpg")
	if err != nil {
		t.Fatalf("cq post-crop failed: %v", err)
	}
	t.Logf("cq_postcrop: %dx%d %dB Q=%d upscaled=%v (%s) master=%v elapsed=%dms path=%s",
		postRes.OutputWidth, postRes.OutputHeight, postRes.OutputBytes, postRes.QualityUsed,
		postRes.Upscaled, postRes.UpscaleNote, postRes.MasterImage.Bounds().Size(), postRes.ElapsedMs, postRes.OutputPath)

	// 3. Full uncropped screenshot -> 600x340 <=150kb jpg
	fullRes, err := proc.Process(context.Background(), Request{
		InputBytes: data,
		FileName:   "full.jpg",
		RuleText:   "600x340 <=150kb jpg",
	})
	if err != nil {
		t.Fatalf("full screenshot failed: %v", err)
	}
	t.Logf("full_600x340: %dx%d %dB Q=%d upscaled=%v (%s) master=%v elapsed=%dms path=%s",
		fullRes.OutputWidth, fullRes.OutputHeight, fullRes.OutputBytes, fullRes.QualityUsed,
		fullRes.Upscaled, fullRes.UpscaleNote, fullRes.MasterImage.Bounds().Size(), fullRes.ElapsedMs, fullRes.OutputPath)
}

func assertJPEG444SOF0(t *testing.T, data []byte) {
	t.Helper()
	for i := 0; i+17 < len(data); i++ {
		if data[i] == 0xFF && data[i+1] == 0xC0 {
			nComp := data[i+9]
			if nComp != 3 {
				t.Fatalf("expected 3 JPEG components, got %d", nComp)
			}
			for c := 0; c < 3; c++ {
				samp := data[i+11+c*3]
				if samp != 0x11 {
					t.Fatalf("component %d sampling = 0x%02x, want 0x11 (4:4:4)", c+1, samp)
				}
			}
			return
		}
	}
	t.Fatalf("SOF0 marker not found in JPEG")
}

func TestEncodeJPEG444AndSmallCrispProcess(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x * 6) % 256),
				G: uint8((y * 6) % 256),
				B: uint8(((x ^ y) * 7) % 256),
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	if err := encodeJPEG444(&buf, img, 92); err != nil {
		t.Fatalf("encodeJPEG444: %v", err)
	}
	assertJPEG444SOF0(t, buf.Bytes())
	decoded, fmtName, err := image.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("decode 444 jpeg: %v", err)
	}
	if fmtName != "jpeg" || decoded.Bounds().Dx() != 40 || decoded.Bounds().Dy() != 40 {
		t.Fatalf("unexpected decoded format=%s bounds=%v", fmtName, decoded.Bounds())
	}

	raw := makeNoisyTestPNG(320, 320)
	proc := NewProcessor(nil, t.TempDir())
	res, err := proc.Process(context.Background(), Request{
		InputBytes: raw,
		FileName:   "tiny.png",
		RuleText:   "40x40 50kb jpg",
	})
	if err != nil {
		t.Fatalf("Process 40x40: %v", err)
	}
	if !res.AllPassed || res.OutputWidth != 40 || res.OutputHeight != 40 {
		t.Fatalf("unexpected result: passed=%v size=%dx%d", res.AllPassed, res.OutputWidth, res.OutputHeight)
	}
	assertJPEG444SOF0(t, res.EncodedBytes)
}

func TestUploadedFaceRestoreE2E(t *testing.T) {
	imgPath := os.Getenv("BBP_FACE_E2E_IMG")
	if imgPath == "" {
		t.Skip("set BBP_FACE_E2E_IMG to run uploaded blurry portrait E2E verification")
	}
	data, err := os.ReadFile(imgPath)
	if err != nil {
		t.Fatalf("read input: %v", err)
	}
	outDir := os.Getenv("BBP_FACE_E2E_OUT")
	if outDir == "" {
		outDir = t.TempDir()
	}
	_ = os.MkdirAll(outDir, 0o755)

	st := GetFaceRestoreStatus()
	t.Logf("FaceRestoreStatus: %+v", st)

	up := upscayl.NewRunner()
	proc := NewProcessor(up, outDir)

	for _, tc := range []struct {
		name string
		rule string
	}{
		{"girl_40x40", "40x40 50kb jpg"},
		{"girl_200x230", "200x230 20-50kb jpg"},
	} {
		res, err := proc.Process(context.Background(), Request{
			InputBytes:  data,
			FileName:    tc.name + ".jpg",
			RuleText:    tc.rule,
			ModelID:     "ultrasharp-4x",
			UpscaleMode: "auto",
			FaceRestore: "auto",
		})
		if err != nil {
			t.Fatalf("%s failed: %v", tc.name, err)
		}
		if !res.AllPassed {
			t.Fatalf("%s did not pass all checks: %+v", tc.name, res.Checks)
		}
		fixedPath := filepath.Join(outDir, tc.name+"_fixed.jpg")
		_ = os.WriteFile(fixedPath, res.EncodedBytes, 0o644)
		beforePath := filepath.Join(outDir, tc.name+"_before.png")
		if bf, err := os.Create(beforePath); err == nil {
			_ = png.Encode(bf, res.BeforeImage)
			_ = bf.Close()
		}
		t.Logf("%s: passed=%v out=%dx%d %dB Q=%d note=%q elapsed=%dms fixed=%s before=%s",
			tc.name, res.AllPassed, res.OutputWidth, res.OutputHeight, res.OutputBytes, res.QualityUsed, res.UpscaleNote, res.ElapsedMs, fixedPath, beforePath)
	}
}
