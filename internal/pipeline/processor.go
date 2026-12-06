package pipeline

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gen2brain/webp"
	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"

	"boomboompaste/internal/rules"
	"boomboompaste/internal/upscayl"
)

// Request defines an image processing job.
type Request struct {
	InputBytes  []byte  `json:"-"`
	FileName    string  `json:"fileName"`
	RuleText    string  `json:"ruleText"`
	ModelID     string  `json:"modelId"`
	UpscaleMode string  `json:"upscaleMode"` // "", "auto", "always", "off"
	FitMode     string  `json:"fitMode"`     // "", "cover", "contain"
	FocusX      float64   `json:"focusX"` // 0..1 (default 0.5)
	FocusY      float64   `json:"focusY"` // 0..1 (default 0.38 for portrait crop, else 0.5)
	PreCrop     *NormRect `json:"preCrop,omitempty"`
	RotateDeg   int       `json:"rotateDeg"`
	RemoveBG    string    `json:"removeBg"`    // "", "off", "card", "subject"
	FaceRestore string    `json:"faceRestore"` // "", "off", "auto", "on"
	Variation   int       `json:"variation"`   // 0 = default, >0 = alternate pass
	TTAMode     bool      `json:"ttaMode"`
	// Progress, if set, receives Upscayl's progress (0-100) while it runs.
	Progress func(pct float64) `json:"-"`
}

// Result contains the processed image metadata, output path, and rule checks.
type Result struct {
	Spec         rules.RuleSpec    `json:"spec"`
	SourceWidth  int               `json:"sourceWidth"`
	SourceHeight int               `json:"sourceHeight"`
	SourceBytes  int               `json:"sourceBytes"`
	SourceFormat string            `json:"sourceFormat"`
	OutputWidth  int               `json:"outputWidth"`
	OutputHeight int               `json:"outputHeight"`
	OutputBytes  int               `json:"outputBytes"`
	OutputFormat string            `json:"outputFormat"`
	OutputPath   string            `json:"outputPath"`
	Upscaled     bool              `json:"upscaled"`
	UpscaleNote  string            `json:"upscaleNote"`
	QualityUsed  int               `json:"qualityUsed"`
	ElapsedMs    int64             `json:"elapsedMs"`
	AllPassed    bool              `json:"allPassed"`
	Checks       []rules.CheckItem `json:"checks"`
	EncodedBytes []byte            `json:"-"`
	// BeforeImage is the same crop at the same size, resized without Upscayl,
	// for an apples-to-apples before/after comparison.
	BeforeImage image.Image `json:"-"`
	// MasterImage caches the full-resolution AI-enhanced master before target
	// downscaling so post-crop keeps crisp pixels instead of re-cropping JPEG.
	MasterImage image.Image `json:"-"`
	ModelID     string      `json:"-"`
	TTAMode     bool        `json:"-"`
}

// Processor runs decode -> Upscayl GPU -> resize/crop -> KB-target compression.
type Processor struct {
	upscaler *upscayl.Runner
	outDir   string
}

// NewProcessor constructs a Processor storing finished files under outDir.
func NewProcessor(upscaler *upscayl.Runner, outDir string) *Processor {
	return &Processor{
		upscaler: upscaler,
		outDir:   outDir,
	}
}

// Process executes the full BoomBoomPaste pipeline and returns the verified result.
func (p *Processor) Process(ctx context.Context, req Request) (Result, error) {
	started := time.Now()

	spec, err := rules.Parse(req.RuleText)
	if err != nil {
		return Result{}, err
	}
	if req.UpscaleMode != "" {
		spec.UpscaleMode = req.UpscaleMode
	}
	if req.FitMode != "" {
		spec.FitMode = req.FitMode
	}

	srcImg, srcFmt, err := DecodeNormalized(req.InputBytes)
	if err != nil {
		return Result{}, fmt.Errorf("could not read image: %w", err)
	}
	srcImg = ApplyRotateAndCrop(srcImg, req.RotateDeg, req.PreCrop)
	bgMode := normalizeRemoveBGMode(req.RemoveBG)
	bgNote := ""
	if bgMode != "" {
		if extracted, eng, bgErr := RemoveBackground(srcImg, bgMode); bgErr == nil && extracted != nil {
			srcImg = extracted
			bgNote = eng
		}
	}
	srcW := srcImg.Bounds().Dx()
	srcH := srcImg.Bounds().Dy()

	targetW, targetH := resolveTargetDimensions(spec, srcW, srcH)
	preserveAlpha := bgMode != "" && (strings.EqualFold(spec.Format, "png") || strings.EqualFold(spec.Format, "webp"))

	focusX, focusY := req.FocusX, req.FocusY
	faceCropped := false
	if req.PreCrop == nil && spec.FitMode != "contain" {
		srcImg, focusX, focusY, faceCropped = faceAwareFocusAndCrop(srcImg, targetW, targetH, spec.FitMode, req.PreCrop, focusX, focusY)
	}
	_ = faceCropped

	// Crop to the target's aspect first (cover mode), so downstream restoration
	// and Upscayl only work on the pixels that end up in the output.
	prepared := srcImg
	if spec.FitMode != "contain" {
		prepared = cropImage(srcImg, coverCropRect(srcImg.Bounds(), targetW, targetH, focusX, focusY))
	}
	baseline := resizeImage(prepared, targetW, targetH, spec.FitMode, focusX, focusY, preserveAlpha)

	faceNote := ""
	if faceImg, ok, note, fErr := RestoreFacesWithVariation(ctx, prepared, req.FaceRestore, req.Variation, nil); fErr == nil && ok && faceImg != nil {
		prepared = faceImg
		faceNote = note
	}

	sharpBoost := sharpenDeltaForVariation(req.Variation)
	masterImg := prepared
	resized := resizeImageWithSharpenDelta(prepared, targetW, targetH, spec.FitMode, focusX, focusY, preserveAlpha, sharpBoost)
	upscaled := false
	enhanceOK, bypassNote := shouldEnhancePrepared(spec, prepared, targetW, targetH)
	upscaleNote := bypassNote
	if p.upscaler == nil && spec.UpscaleMode != "off" {
		upscaleNote = "Bypassed (Upscayl unavailable)"
	}
	if enhanceOK && p.upscaler != nil {
		upImg, note, upErr := p.enhanceWithVariation(ctx, prepared, targetW, targetH, req.ModelID, req.TTAMode, req.Variation, req.Progress)
		if upErr == nil {
			masterImg = upImg
			resized = resizeImageWithSharpenDelta(upImg, targetW, targetH, spec.FitMode, focusX, focusY, preserveAlpha, sharpBoost)
			upscaled = true
			upscaleNote = note
		} else {
			upscaleNote = "Fallback resize (" + upErr.Error() + ")"
		}
	}
	if spec.FitMode == "contain" && masterImg != nil {
		// Align master aspect to target canvas so Post-Crop coordinates match 1:1.
		mb := masterImg.Bounds()
		if mb.Dx() > 0 && mb.Dy() > 0 {
			fitScale := math.Min(float64(targetW)/float64(mb.Dx()), float64(targetH)/float64(mb.Dy()))
			mw := max(targetW, int(math.Round(float64(targetW)/fitScale)))
			mh := max(targetH, int(math.Round(float64(targetH)/fitScale)))
			masterImg = resizeImage(masterImg, mw, mh, "contain", focusX, focusY, preserveAlpha)
		}
	}
	upscaleNote = joinEngineNotes(upscaleNote, upscaled, faceNote, bgNote)
	if req.Variation > 0 {
		varTag := fmt.Sprintf("Pass #%d", req.Variation+1)
		if upscaleNote != "" {
			upscaleNote = upscaleNote + " · " + varTag
		} else {
			upscaleNote = varTag
		}
	}
	if faceNote != "" {
		upscaled = true
	}

	encoded, qualityUsed, encErr := encodeToTarget(resized, spec.Format, spec.MinKB, spec.MaxKB)
	if encErr != nil {
		return Result{}, fmt.Errorf("encode %s: %w", spec.Format, encErr)
	}

	outPath, err := p.saveOutput(req.FileName, spec.Format, encoded)
	if err != nil {
		return Result{}, fmt.Errorf("save output: %w", err)
	}

	outW := resized.Bounds().Dx()
	outH := resized.Bounds().Dy()
	checks := rules.Verify(spec, outW, outH, len(encoded), spec.Format)
	allPassed := true
	for _, c := range checks {
		if !c.Passed {
			allPassed = false
			break
		}
	}

	return Result{
		Spec:         spec,
		SourceWidth:  srcW,
		SourceHeight: srcH,
		SourceBytes:  len(req.InputBytes),
		SourceFormat: srcFmt,
		OutputWidth:  outW,
		OutputHeight: outH,
		OutputBytes:  len(encoded),
		OutputFormat: spec.Format,
		OutputPath:   outPath,
		Upscaled:     upscaled,
		UpscaleNote:  upscaleNote,
		QualityUsed:  qualityUsed,
		ElapsedMs:    time.Since(started).Milliseconds(),
		AllPassed:    allPassed,
		Checks:       checks,
		EncodedBytes: encoded,
		BeforeImage:  baseline,
		MasterImage:  masterImg,
		ModelID:      req.ModelID,
		TTAMode:      req.TTAMode,
	}, nil
}

// DecodeNormalized decodes an image and applies EXIF orientation for JPEG files.
func DecodeNormalized(data []byte) (image.Image, string, error) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		imgW, errW := webp.Decode(bytes.NewReader(data))
		if errW != nil {
			return nil, "", err
		}
		return imgW, "webp", nil
	}
	if format == "jpeg" {
		format = "jpg"
		if orient := readJPEGOrientation(data); orient != 1 {
			img = applyOrientation(img, orient)
		}
	}
	return img, format, nil
}

func shouldUpscale(spec rules.RuleSpec, srcW int, srcH int) bool {
	switch spec.UpscaleMode {
	case "off":
		return false
	default:
		// "auto" and "always": enhance sizes Upscayl's input to the photo's real
		// detail, so it is cheap for any source size and runs unless switched off.
		return srcW > 0 && srcH > 0
	}
}

// cropImage copies r out of img into a new zero-origin image.
func cropImage(img image.Image, r image.Rectangle) image.Image {
	if r == img.Bounds() {
		return img
	}
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(dst, dst.Bounds(), img, r.Min, draw.Src)
	return dst
}

// runUpscayl upscales img and verifies the result still looks like img: on
// Intel iGPUs upscayl-bin can silently write an all-black image. A bad result
// is retried once with small tiles, then reported as an error so the caller
// falls back to a plain resize instead of shipping a blank picture.
func (p *Processor) runUpscayl(ctx context.Context, img image.Image, modelID string, ttaMode bool, onProgress func(float64)) (image.Image, string, error) {
	hasAlpha := hasTransparentPixels(img)
	workImg := img
	if hasAlpha {
		// Upscayl drops or black-fills alpha=0 pixels; upscale over white then restore scaled alpha.
		workImg = flattenWhite(img)
	}
	var lastErr error
	for _, tile := range []int{0, 64} {
		up, note, err := p.runUpscaylOnce(ctx, workImg, modelID, tile, ttaMode, onProgress)
		if err == nil {
			if err = checkUpscaleMatches(workImg, up); err == nil {
				if hasAlpha {
					up = applyScaledAlpha(up, img)
				}
				if tile > 0 {
					note += fmt.Sprintf(" (retried with %dpx tiles)", tile)
				}
				return up, note, nil
			}
		}
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		lastErr = err
	}
	return nil, "", lastErr
}

// checkUpscaleMatches rejects an upscaled image that does not resemble its
// input (blank, black or garbage GPU output).
func checkUpscaleMatches(in, up image.Image) error {
	ib := in.Bounds()
	down := image.NewRGBA(image.Rect(0, 0, ib.Dx(), ib.Dy()))
	xdraw.ApproxBiLinear.Scale(down, down.Bounds(), up, up.Bounds(), xdraw.Src, nil)
	if v := psnr(luma(in), luma(down)); v < 18 {
		return fmt.Errorf("upscayl returned a corrupted image (%.1f dB vs input)", v)
	}
	return nil
}

func (p *Processor) runUpscaylOnce(ctx context.Context, img image.Image, modelID string, tileSize int, ttaMode bool, onProgress func(float64)) (image.Image, string, error) {
	tmpDir, err := os.MkdirTemp("", "bbp-up-*")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.png")
	outPath := filepath.Join(tmpDir, "out.png")

	f, err := os.Create(inPath)
	if err != nil {
		return nil, "", err
	}
	encErr := png.Encode(f, img)
	closeErr := f.Close()
	if encErr != nil {
		return nil, "", encErr
	}
	if closeErr != nil {
		return nil, "", closeErr
	}

	note, err := p.upscaler.UpscaleTiled(ctx, inPath, outPath, modelID, tileSize, ttaMode, onProgress)
	if err != nil {
		return nil, "", err
	}

	outBytes, err := os.ReadFile(outPath)
	if err != nil {
		return nil, "", err
	}
	upImg, _, err := image.Decode(bytes.NewReader(outBytes))
	if err != nil {
		return nil, "", err
	}
	return upImg, note, nil
}

func resolveTargetDimensions(spec rules.RuleSpec, srcW int, srcH int) (int, int) {
	if spec.Width > 0 && spec.Height > 0 {
		return spec.Width, spec.Height
	}
	if spec.Width > 0 {
		h := int(math.Round(float64(srcH) * float64(spec.Width) / float64(srcW)))
		if h < 1 {
			h = 1
		}
		return spec.Width, h
	}
	if spec.Height > 0 {
		w := int(math.Round(float64(srcW) * float64(spec.Height) / float64(srcH)))
		if w < 1 {
			w = 1
		}
		return w, spec.Height
	}
	return srcW, srcH
}

func normalizeRemoveBGMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "card", "id", "document":
		return "card"
	case "subject", "fg", "foreground":
		return "subject"
	default:
		return ""
	}
}

func hasTransparentPixels(img image.Image) bool {
	if img == nil {
		return false
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return false
	}
	stepX := max(1, w/32)
	stepY := max(1, h/32)
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			_, _, _, a := img.At(x, y).RGBA()
			if a>>8 < 250 {
				return true
			}
		}
	}
	return false
}

func applyScaledAlpha(rgbSrc, alphaRef image.Image) *image.RGBA {
	ab := alphaRef.Bounds()
	maskSrc := image.NewAlpha(image.Rect(0, 0, ab.Dx(), ab.Dy()))
	for y := 0; y < ab.Dy(); y++ {
		for x := 0; x < ab.Dx(); x++ {
			_, _, _, a := alphaRef.At(ab.Min.X+x, ab.Min.Y+y).RGBA()
			maskSrc.SetAlpha(x, y, color.Alpha{A: uint8(a >> 8)})
		}
	}

	db := rgbSrc.Bounds()
	w, h := db.Dx(), db.Dy()
	scaledMask := image.NewAlpha(image.Rect(0, 0, w, h))
	xdraw.BiLinear.Scale(scaledMask, scaledMask.Bounds(), maskSrc, maskSrc.Bounds(), xdraw.Src, nil)

	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := scaledMask.AlphaAt(x, y).A
			if a == 0 {
				continue
			}
			r, g, b, _ := rgbSrc.At(db.Min.X+x, db.Min.Y+y).RGBA()
			r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)
			out.SetRGBA(x, y, color.RGBA{
				R: uint8((uint16(r8) * uint16(a)) / 255),
				G: uint8((uint16(g8) * uint16(a)) / 255),
				B: uint8((uint16(b8) * uint16(a)) / 255),
				A: a,
			})
		}
	}
	return out
}

func resizeImage(src image.Image, targetW int, targetH int, fitMode string, focusX float64, focusY float64, preserveAlpha bool) image.Image {
	return resizeImageMode(src, targetW, targetH, fitMode, focusX, focusY, preserveAlpha, false, 0)
}

func resizeImageSharp(src image.Image, targetW int, targetH int, fitMode string, focusX float64, focusY float64, preserveAlpha bool) image.Image {
	return resizeImageMode(src, targetW, targetH, fitMode, focusX, focusY, preserveAlpha, true, 0)
}

func resizeImageWithSharpenDelta(src image.Image, targetW int, targetH int, fitMode string, focusX float64, focusY float64, preserveAlpha bool, delta float64) image.Image {
	return resizeImageMode(src, targetW, targetH, fitMode, focusX, focusY, preserveAlpha, true, delta)
}

func resizeImageMode(src image.Image, targetW int, targetH int, fitMode string, focusX float64, focusY float64, preserveAlpha bool, sharp bool, sharpDelta float64) image.Image {
	sb := src.Bounds()
	srcW, srcH := sb.Dx(), sb.Dy()
	if srcW == targetW && srcH == targetH {
		return src
	}

	if fitMode == "contain" {
		dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
		if !preserveAlpha {
			draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
		}

		scale := math.Min(float64(targetW)/float64(srcW), float64(targetH)/float64(srcH))
		drawW := max(1, int(math.Round(float64(srcW)*scale)))
		drawH := max(1, int(math.Round(float64(srcH)*scale)))
		offX := (targetW - drawW) / 2
		offY := (targetH - drawH) / 2
		rect := image.Rect(offX, offY, offX+drawW, offY+drawH)
		if sharp {
			steppedCropScale(dst, rect, src, sb, xdraw.Over)
			if scale < 0.85 && max(targetW, targetH) <= 900 {
				dst = applyCrispSharpen(dst, math.Max(0.15, sharpenAmountForTarget(targetW, targetH)+sharpDelta))
			}
		} else {
			xdraw.CatmullRom.Scale(dst, rect, src, sb, xdraw.Over, nil)
		}
		return dst
	}

	// "cover": crop source cleanly to target aspect ratio, then downsample with CatmullRom.
	cropRect := coverCropRect(sb, targetW, targetH, focusX, focusY)
	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	if sharp {
		steppedCropScale(dst, dst.Bounds(), src, cropRect, xdraw.Src)
		if float64(targetW) < float64(cropRect.Dx())*0.85 && max(targetW, targetH) <= 900 {
			dst = applyCrispSharpen(dst, math.Max(0.15, sharpenAmountForTarget(targetW, targetH)+sharpDelta))
		}
	} else {
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, cropRect, xdraw.Src, nil)
	}
	return dst
}

// coverCropRect returns the region of sb with the target's aspect ratio,
// positioned by the focus point (faces biased upward on portrait crops).
func coverCropRect(sb image.Rectangle, targetW, targetH int, focusX, focusY float64) image.Rectangle {
	srcW, srcH := sb.Dx(), sb.Dy()
	srcAspect := float64(srcW) / float64(srcH)
	dstAspect := float64(targetW) / float64(targetH)

	cropRect := sb
	if math.Abs(srcAspect-dstAspect) > 0.001 {
		fx := clamp01(focusX, 0.5)
		defaultFY := 0.5
		if srcAspect < dstAspect {
			// Cropping height: bias slightly upward so faces/heads stay centered.
			defaultFY = 0.35
		}
		fy := clamp01(focusY, defaultFY)

		if srcAspect > dstAspect {
			cropW := max(1, int(math.Round(float64(srcH)*dstAspect)))
			maxOff := max(0, srcW-cropW)
			x0 := sb.Min.X + int(math.Round(float64(maxOff)*fx))
			cropRect = image.Rect(x0, sb.Min.Y, x0+cropW, sb.Max.Y)
		} else {
			cropH := max(1, int(math.Round(float64(srcW)/dstAspect)))
			maxOff := max(0, srcH-cropH)
			y0 := sb.Min.Y + int(math.Round(float64(maxOff)*fy))
			cropRect = image.Rect(sb.Min.X, y0, sb.Max.X, y0+cropH)
		}
	}

	return cropRect
}

func clamp01(v float64, fallback float64) float64 {
	if v <= 0 || v > 1 {
		return fallback
	}
	return v
}

func encodeToTarget(img image.Image, format string, minKB float64, maxKB float64) ([]byte, int, error) {
	minBytes := int(math.Ceil(minKB * 1024))
	maxBytes := int(math.Floor(maxKB * 1024))

	switch strings.ToLower(format) {
	case "png":
		return encodePNGToTarget(img, maxBytes)
	case "webp":
		return encodeLossyToTarget(maxBytes, minBytes, 92, func(q int) ([]byte, error) {
			var buf bytes.Buffer
			err := webp.Encode(&buf, img, webp.Options{Quality: q, Method: 4})
			return buf.Bytes(), err
		})
	default:
		opaque := flattenWhite(img)
		use444 := max(opaque.Bounds().Dx(), opaque.Bounds().Dy()) <= 256
		var data []byte
		var q int
		var err error
		if use444 {
			data, q, err = encodeLossyToTarget(maxBytes, minBytes, 92, func(q int) ([]byte, error) {
				var buf bytes.Buffer
				encErr := encodeJPEG444(&buf, opaque, q)
				return buf.Bytes(), encErr
			})
			// Fall back to 4:2:0 only if strict maxBytes forces ultra-low quality under 4:4:4.
			if err == nil && maxBytes > 0 && (len(data) > maxBytes || q < 45) {
				d420, q420, e420 := encodeLossyToTarget(maxBytes, minBytes, 92, func(q int) ([]byte, error) {
					var buf bytes.Buffer
					encErr := jpeg.Encode(&buf, opaque, &jpeg.Options{Quality: q})
					return buf.Bytes(), encErr
				})
				if e420 == nil && len(d420) <= maxBytes && (len(data) > maxBytes || q420 > q+10) {
					data, q = d420, q420
				}
			}
		} else {
			data, q, err = encodeLossyToTarget(maxBytes, minBytes, 92, func(q int) ([]byte, error) {
				var buf bytes.Buffer
				encErr := jpeg.Encode(&buf, opaque, &jpeg.Options{Quality: q})
				return buf.Bytes(), encErr
			})
		}
		if err != nil {
			return nil, 0, err
		}
		if minBytes > 0 && len(data) < minBytes {
			padTarget := minBytes + 512
			if maxBytes > 0 && padTarget > maxBytes {
				padTarget = (minBytes + maxBytes) / 2
			}
			data = padJPEGComment(data, padTarget)
		}
		return data, q, nil
	}
}

func encodeLossyToTarget(maxBytes int, minBytes int, defaultQ int, encoder func(q int) ([]byte, error)) ([]byte, int, error) {
	if maxBytes <= 0 && minBytes <= 0 {
		b, err := encoder(defaultQ)
		return b, defaultQ, err
	}

	// Aim near 85% of maxBytes when only max is specified, or upper-mid of range for sharpest visual quality.
	targetGoal := maxBytes
	if maxBytes > 0 && minBytes > 0 {
		targetGoal = minBytes + int(float64(maxBytes-minBytes)*0.65)
	} else if maxBytes > 0 {
		targetGoal = int(float64(maxBytes) * 0.90)
	}

	lo, hi := 5, 100
	var bestBytes []byte
	bestQ := lo

	for lo <= hi {
		mid := (lo + hi) / 2
		b, err := encoder(mid)
		if err != nil {
			return nil, 0, err
		}

		withinMax := maxBytes == 0 || len(b) <= maxBytes
		if withinMax {
			bestBytes = b
			bestQ = mid
			if len(b) >= targetGoal {
				break
			}
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}

	if bestBytes == nil {
		b, err := encoder(1)
		return b, 1, err
	}
	return bestBytes, bestQ, nil
}

func encodePNGToTarget(img image.Image, maxBytes int) ([]byte, int, error) {
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	var buf bytes.Buffer
	if err := enc.Encode(&buf, img); err != nil {
		return nil, 0, err
	}
	if maxBytes <= 0 || buf.Len() <= maxBytes {
		return buf.Bytes(), 100, nil
	}

	for _, levels := range []int{256, 128, 64, 32, 16} {
		paletted := quantizeUniform(img, levels)
		buf.Reset()
		if err := enc.Encode(&buf, paletted); err != nil {
			return nil, 0, err
		}
		if buf.Len() <= maxBytes {
			return buf.Bytes(), levels, nil
		}
	}
	return buf.Bytes(), 16, nil
}

func quantizeUniform(src image.Image, maxColors int) *image.Paletted {
	steps := 6
	switch {
	case maxColors <= 16:
		steps = 2
	case maxColors <= 32:
		steps = 3
	case maxColors <= 64:
		steps = 4
	case maxColors <= 128:
		steps = 5
	}

	pal := make(color.Palette, 0, steps*steps*steps)
	for r := 0; r < steps; r++ {
		for g := 0; g < steps; g++ {
			for b := 0; b < steps; b++ {
				pal = append(pal, color.RGBA{
					R: uint8(r * 255 / max(1, steps-1)),
					G: uint8(g * 255 / max(1, steps-1)),
					B: uint8(b * 255 / max(1, steps-1)),
					A: 255,
				})
			}
		}
	}
	dst := image.NewPaletted(src.Bounds(), pal)
	draw.FloydSteinberg.Draw(dst, dst.Bounds(), src, src.Bounds().Min)
	return dst
}

func flattenWhite(src image.Image) image.Image {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
	return dst
}

// padJPEGComment inserts valid JPEG COM (0xFF 0xFE) segments right after SOI
// when a portal requires a minimum KB floor above Q=100 output size.
func padJPEGComment(jpegData []byte, targetBytes int) []byte {
	if len(jpegData) < 4 || jpegData[0] != 0xFF || jpegData[1] != 0xD8 || len(jpegData) >= targetBytes {
		return jpegData
	}
	needed := targetBytes - len(jpegData)
	var out bytes.Buffer
	out.Write(jpegData[:2])
	for needed > 0 {
		// Each COM segment adds 4 header bytes + payloadLen bytes (max payload 65531).
		if needed <= 4 {
			break
		}
		payloadLen := min(needed-4, 65000)
		segLen := uint16(payloadLen + 2)
		out.WriteByte(0xFF)
		out.WriteByte(0xFE)
		_ = binary.Write(&out, binary.BigEndian, segLen)
		out.Write(bytes.Repeat([]byte(" "), payloadLen))
		needed -= 4 + payloadLen
	}
	out.Write(jpegData[2:])
	return out.Bytes()
}

func (p *Processor) saveOutput(origName string, format string, data []byte) (string, error) {
	if err := os.MkdirAll(p.outDir, 0o755); err != nil {
		return "", err
	}
	base := strings.TrimSuffix(filepath.Base(origName), filepath.Ext(origName))
	if base == "" || base == "." {
		base = "image"
	}
	safeBase := sanitizeFileBase(base)
	fileName := fmt.Sprintf("%s_bbp_%d.%s", safeBase, time.Now().UnixMilli()%100000, format)
	fullPath := filepath.Join(p.outDir, fileName)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return "", err
	}
	return fullPath, nil
}

func sanitizeFileBase(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if len(out) > 32 {
		out = out[:32]
	}
	if out == "" {
		return "image"
	}
	return out
}

func sharpenAmountForTarget(targetW, targetH int) float64 {
	m := max(targetW, targetH)
	switch {
	case m <= 96:
		return 0.55
	case m <= 220:
		return 0.42
	default:
		return 0.30
	}
}

func sharpenDeltaForVariation(variation int) float64 {
	if variation <= 0 {
		return 0
	}
	switch variation % 3 {
	case 1:
		return 0.14
	case 2:
		return -0.10
	default:
		return 0.05
	}
}

func joinEngineNotes(upscaleNote string, upscaled bool, faceNote string, bgNote string) string {
	var parts []string
	if upscaled && upscaleNote != "" {
		parts = append(parts, upscaleNote)
	}
	if faceNote != "" {
		parts = append(parts, faceNote)
	}
	if bgNote != "" {
		parts = append(parts, bgNote)
	}
	if len(parts) > 0 {
		return strings.Join(parts, " · ")
	}
	return upscaleNote
}
