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
	FocusX      float64 `json:"focusX"`      // 0..1 (default 0.5)
	FocusY      float64 `json:"focusY"`      // 0..1 (default 0.38 for portrait crop, else 0.5)
}

// Result contains the processed image metadata, output path, and rule checks.
type Result struct {
	Spec          rules.RuleSpec    `json:"spec"`
	SourceWidth   int               `json:"sourceWidth"`
	SourceHeight  int               `json:"sourceHeight"`
	SourceBytes   int               `json:"sourceBytes"`
	SourceFormat  string            `json:"sourceFormat"`
	OutputWidth   int               `json:"outputWidth"`
	OutputHeight  int               `json:"outputHeight"`
	OutputBytes   int               `json:"outputBytes"`
	OutputFormat  string            `json:"outputFormat"`
	OutputPath    string            `json:"outputPath"`
	Upscaled      bool              `json:"upscaled"`
	UpscaleNote   string            `json:"upscaleNote"`
	QualityUsed   int               `json:"qualityUsed"`
	ElapsedMs     int64             `json:"elapsedMs"`
	AllPassed     bool              `json:"allPassed"`
	Checks        []rules.CheckItem `json:"checks"`
	EncodedBytes  []byte            `json:"-"`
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
	srcW := srcImg.Bounds().Dx()
	srcH := srcImg.Bounds().Dy()

	workImg := srcImg
	upscaled := false
	upscaleNote := "Skipped (already high resolution)"

	if shouldUpscale(spec, srcW, srcH) && p.upscaler != nil {
		upImg, note, upErr := p.runUpscayl(ctx, srcImg, req.ModelID)
		if upErr == nil {
			workImg = upImg
			upscaled = true
			upscaleNote = note
		} else {
			upscaleNote = "Fallback resize (" + upErr.Error() + ")"
		}
	} else if spec.UpscaleMode == "off" {
		upscaleNote = "Bypassed (Fast mode)"
	}

	targetW, targetH := resolveTargetDimensions(spec, workImg.Bounds().Dx(), workImg.Bounds().Dy())
	resized := resizeImage(workImg, targetW, targetH, spec.FitMode, req.FocusX, req.FocusY)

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
	case "always":
		return srcW <= 2000 && srcH <= 2000
	default:
		if spec.Width > 0 && srcW < spec.Width*2 {
			return true
		}
		if spec.Height > 0 && srcH < spec.Height*2 {
			return true
		}
		return srcW < 700 && srcH < 700
	}
}

func (p *Processor) runUpscayl(ctx context.Context, img image.Image, modelID string) (image.Image, string, error) {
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

	note, err := p.upscaler.Upscale(ctx, inPath, outPath, modelID)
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

func resizeImage(src image.Image, targetW int, targetH int, fitMode string, focusX float64, focusY float64) image.Image {
	sb := src.Bounds()
	srcW, srcH := sb.Dx(), sb.Dy()
	if srcW == targetW && srcH == targetH {
		return src
	}

	if fitMode == "contain" {
		dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
		draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)

		scale := math.Min(float64(targetW)/float64(srcW), float64(targetH)/float64(srcH))
		drawW := max(1, int(math.Round(float64(srcW)*scale)))
		drawH := max(1, int(math.Round(float64(srcH)*scale)))
		offX := (targetW - drawW) / 2
		offY := (targetH - drawH) / 2
		rect := image.Rect(offX, offY, offX+drawW, offY+drawH)
		xdraw.CatmullRom.Scale(dst, rect, src, sb, xdraw.Over, nil)
		return dst
	}

	// "cover": crop source cleanly to target aspect ratio, then downsample with CatmullRom.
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

	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, cropRect, xdraw.Src, nil)
	return dst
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
		data, q, err := encodeLossyToTarget(maxBytes, minBytes, 92, func(q int) ([]byte, error) {
			var buf bytes.Buffer
			err := jpeg.Encode(&buf, opaque, &jpeg.Options{Quality: q})
			return buf.Bytes(), err
		})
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
