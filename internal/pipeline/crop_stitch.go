package pipeline

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"time"

	xdraw "golang.org/x/image/draw"

	"boomboompaste/internal/rules"
)

// NormRect describes a normalized 0..1 crop rectangle relative to an image.
type NormRect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// StitchInput configures a 2-image A4 sheet stitch (e.g. Aadhaar front + back).
type StitchInput struct {
	FrontBytes  []byte    `json:"-"`
	BackBytes   []byte    `json:"-"`
	FrontName   string    `json:"frontName"`
	BackName    string    `json:"backName"`
	FrontCrop   *NormRect `json:"frontCrop,omitempty"`
	BackCrop    *NormRect `json:"backCrop,omitempty"`
	FrontRotate int       `json:"frontRotate"`
	BackRotate  int       `json:"backRotate"`
	Layout      string    `json:"layout"` // "vertical" (default) or "horizontal"
	RuleText    string    `json:"ruleText"`
	ModelID     string    `json:"modelId"`
	UpscaleMode string    `json:"upscaleMode"`
	CardScale   float64   `json:"cardScale"` // 0.50..0.92 (default 0.78)
	Border      bool      `json:"border"`
	RemoveBG    string    `json:"removeBg"` // "", "off", "card", "subject"
	TTAMode     bool      `json:"ttaMode"`
	Progress    func(pct float64) `json:"-"`
}

// ApplyRotateAndCrop rotates img by 0/90/180/270 clockwise degrees and applies
// an optional normalized crop rectangle.
func ApplyRotateAndCrop(img image.Image, rotateDeg int, crop *NormRect) image.Image {
	cur := rotateCW(img, rotateDeg)
	if crop == nil || crop.W <= 0 || crop.H <= 0 {
		return cur
	}
	b := cur.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 1 || h <= 1 {
		return cur
	}

	nx := math.Max(0, math.Min(1, crop.X))
	ny := math.Max(0, math.Min(1, crop.Y))
	nw := math.Max(0.02, math.Min(1-nx, crop.W))
	nh := math.Max(0.02, math.Min(1-ny, crop.H))

	x0 := b.Min.X + int(math.Round(nx*float64(w)))
	y0 := b.Min.Y + int(math.Round(ny*float64(h)))
	cw := max(1, int(math.Round(nw*float64(w))))
	ch := max(1, int(math.Round(nh*float64(h))))
	if x0+cw > b.Max.X {
		cw = b.Max.X - x0
	}
	if y0+ch > b.Max.Y {
		ch = b.Max.Y - y0
	}
	if cw <= 0 || ch <= 0 {
		return cur
	}
	return cropImage(cur, image.Rect(x0, y0, x0+cw, y0+ch))
}

func rotateCW(img image.Image, deg int) image.Image {
	norm := ((deg % 360) + 360) % 360
	switch norm {
	case 90:
		return applyOrientation(img, 6)
	case 180:
		return applyOrientation(img, 3)
	case 270:
		return applyOrientation(img, 8)
	default:
		return img
	}
}

// StitchA4 arranges two cropped/rotated images onto a white A4 sheet,
// optionally enhances small/blurry sources with Upscayl, and encodes to spec.
func (p *Processor) StitchA4(ctx context.Context, req StitchInput) (Result, error) {
	started := time.Now()
	if len(req.FrontBytes) == 0 || len(req.BackBytes) == 0 {
		return Result{}, fmt.Errorf("pass both front and back images first")
	}

	ruleText := strings.TrimSpace(req.RuleText)
	if ruleText == "" {
		ruleText = "1240x1754 <=300kb jpg"
	}
	spec, err := rules.Parse(ruleText)
	if err != nil {
		return Result{}, err
	}
	if spec.Width == 0 && spec.Height == 0 {
		spec.Width, spec.Height = 1240, 1754
	} else if spec.Width == 0 {
		spec.Width = max(1, int(math.Round(float64(spec.Height)*1240.0/1754.0)))
	} else if spec.Height == 0 {
		spec.Height = max(1, int(math.Round(float64(spec.Width)*1754.0/1240.0)))
	}
	if req.UpscaleMode != "" {
		spec.UpscaleMode = req.UpscaleMode
	}

	frontRaw, _, err := DecodeNormalized(req.FrontBytes)
	if err != nil {
		return Result{}, fmt.Errorf("could not read front image: %w", err)
	}
	backRaw, _, err := DecodeNormalized(req.BackBytes)
	if err != nil {
		return Result{}, fmt.Errorf("could not read back image: %w", err)
	}

	front := ApplyRotateAndCrop(frontRaw, req.FrontRotate, req.FrontCrop)
	back := ApplyRotateAndCrop(backRaw, req.BackRotate, req.BackCrop)
	bgNote := ""
	if bgMode := normalizeRemoveBGMode(req.RemoveBG); bgMode != "" {
		if extF, engF, errF := RemoveBackground(front, bgMode); errF == nil && extF != nil {
			front = extF
			bgNote = engF
		}
		if extB, engB, errB := RemoveBackground(back, bgMode); errB == nil && extB != nil {
			back = extB
			if bgNote == "" {
				bgNote = engB
			}
		}
	}

	cardScale := req.CardScale
	if cardScale <= 0.25 || cardScale > 0.94 {
		cardScale = 0.78
	}

	layout := strings.ToLower(strings.TrimSpace(req.Layout))
	if layout != "horizontal" {
		layout = "vertical"
	}

	sheetW, sheetH := spec.Width, spec.Height
	r1, r2 := layoutA4Boxes(sheetW, sheetH, front.Bounds(), back.Bounds(), layout, cardScale)

	baseline := renderWhiteSheet(sheetW, sheetH, front, r1, back, r2, req.Border)
	finalSheet := baseline
	upscaled := false
	upscaleNote := "Bypassed (Fast mode)"

	if shouldUpscale(spec, front.Bounds().Dx(), front.Bounds().Dy()) && p.upscaler != nil {
		upF, noteF, errF := p.enhanceCard(ctx, front, r1.Dx(), r1.Dy(), req.ModelID, req.TTAMode, req.Progress, 0, 50)
		upB, noteB, errB := p.enhanceCard(ctx, back, r2.Dx(), r2.Dy(), req.ModelID, req.TTAMode, req.Progress, 50, 100)
		if errF == nil && errB == nil {
			finalSheet = renderWhiteSheet(sheetW, sheetH, upF, r1, upB, r2, req.Border)
			upscaled = true
			upscaleNote = noteF
			if noteB != "" && noteB != noteF {
				upscaleNote = noteF + " + " + noteB
			}
		} else if errF == nil {
			finalSheet = renderWhiteSheet(sheetW, sheetH, upF, r1, back, r2, req.Border)
			upscaled = true
			upscaleNote = noteF
		} else if errB == nil {
			finalSheet = renderWhiteSheet(sheetW, sheetH, front, r1, upB, r2, req.Border)
			upscaled = true
			upscaleNote = noteB
		} else {
			upscaleNote = "Fallback resize (" + errF.Error() + ")"
		}
	}
	if bgNote != "" {
		if !upscaled {
			upscaleNote = bgNote
		} else {
			upscaleNote = upscaleNote + " · " + bgNote
		}
	}

	encoded, qualityUsed, encErr := encodeToTarget(finalSheet, spec.Format, spec.MinKB, spec.MaxKB)
	if encErr != nil {
		return Result{}, fmt.Errorf("encode %s: %w", spec.Format, encErr)
	}

	outName := req.FrontName
	if outName == "" {
		outName = "a4_stitched"
	}
	outPath, err := p.saveOutput(outName+"_a4", spec.Format, encoded)
	if err != nil {
		return Result{}, fmt.Errorf("save output: %w", err)
	}

	checks := rules.Verify(spec, sheetW, sheetH, len(encoded), spec.Format)
	allPassed := true
	for _, c := range checks {
		if !c.Passed {
			allPassed = false
			break
		}
	}

	return Result{
		Spec:         spec,
		SourceWidth:  frontRaw.Bounds().Dx(),
		SourceHeight: frontRaw.Bounds().Dy(),
		SourceBytes:  len(req.FrontBytes) + len(req.BackBytes),
		SourceFormat: "a4-stitch",
		OutputWidth:  sheetW,
		OutputHeight: sheetH,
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
	}, nil
}

func (p *Processor) enhanceCard(ctx context.Context, card image.Image, dstW, dstH int, modelID string, ttaMode bool, onProgress func(float64), basePct, endPct float64) (image.Image, string, error) {
	var subProg func(float64)
	if onProgress != nil {
		span := endPct - basePct
		subProg = func(pct float64) {
			onProgress(basePct + (pct/100.0)*span)
		}
	}
	return p.enhance(ctx, card, dstW, dstH, modelID, ttaMode, subProg)
}

func layoutA4Boxes(sheetW, sheetH int, b1, b2 image.Rectangle, layout string, cardScale float64) (image.Rectangle, image.Rectangle) {
	if layout == "horizontal" {
		sidePad := int(math.Round(float64(sheetW) * (1.0 - cardScale) * 0.35))
		gap := max(24, int(math.Round(float64(sheetW)*0.03)))
		slotW := max(1, (sheetW-2*sidePad-gap)/2)
		slotH := max(1, int(math.Round(float64(sheetH)*cardScale)))
		w1, h1 := fitWithin(b1.Dx(), b1.Dy(), slotW, slotH)
		w2, h2 := fitWithin(b2.Dx(), b2.Dy(), slotW, slotH)
		totalW := w1 + gap + w2
		x0 := (sheetW - totalW) / 2
		r1 := image.Rect(x0, (sheetH-h1)/2, x0+w1, (sheetH-h1)/2+h1)
		r2 := image.Rect(x0+w1+gap, (sheetH-h2)/2, x0+w1+gap+w2, (sheetH-h2)/2+h2)
		return r1, r2
	}

	maxW := max(1, int(math.Round(float64(sheetW)*cardScale)))
	topPad := max(40, int(math.Round(float64(sheetH)*0.08)))
	gap := max(32, int(math.Round(float64(sheetH)*0.045)))
	slotH := max(1, (sheetH-2*topPad-gap)/2)

	w1, h1 := fitWithin(b1.Dx(), b1.Dy(), maxW, slotH)
	w2, h2 := fitWithin(b2.Dx(), b2.Dy(), maxW, slotH)
	totalH := h1 + gap + h2
	y0 := (sheetH - totalH) / 2
	x1 := (sheetW - w1) / 2
	x2 := (sheetW - w2) / 2

	return image.Rect(x1, y0, x1+w1, y0+h1), image.Rect(x2, y0+h1+gap, x2+w2, y0+h1+gap+h2)
}

func fitWithin(srcW, srcH, maxW, maxH int) (int, int) {
	if srcW <= 0 || srcH <= 0 {
		return maxW, maxH
	}
	scale := math.Min(float64(maxW)/float64(srcW), float64(maxH)/float64(srcH))
	return max(1, int(math.Round(float64(srcW)*scale))), max(1, int(math.Round(float64(srcH)*scale)))
}

func renderWhiteSheet(sheetW, sheetH int, img1 image.Image, r1 image.Rectangle, img2 image.Image, r2 image.Rectangle, border bool) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)

	steppedCropScale(dst, r1, img1, img1.Bounds(), xdraw.Over)
	steppedCropScale(dst, r2, img2, img2.Bounds(), xdraw.Over)

	if border {
		borderCol := color.RGBA{R: 210, G: 216, B: 224, A: 255}
		if !hasTransparentPixels(img1) {
			drawRectOutline(dst, r1, borderCol)
		}
		if !hasTransparentPixels(img2) {
			drawRectOutline(dst, r2, borderCol)
		}
	}
	return dst
}

func drawRectOutline(dst *image.RGBA, r image.Rectangle, c color.RGBA) {
	for x := r.Min.X; x < r.Max.X; x++ {
		dst.SetRGBA(x, r.Min.Y, c)
		if r.Max.Y-1 > r.Min.Y {
			dst.SetRGBA(x, r.Max.Y-1, c)
		}
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		dst.SetRGBA(r.Min.X, y, c)
		if r.Max.X-1 > r.Min.X {
			dst.SetRGBA(r.Max.X-1, y, c)
		}
	}
}

// CropPost crops from the cached high-resolution master (falling back to the
// encoded output only when no master is cached), re-enhances if the cropped
// patch is smaller than the target, and encodes once to target KB limits.
func (p *Processor) CropPost(prev Result, crop NormRect, ruleText string) (Result, error) {
	started := time.Now()
	if prev.MasterImage == nil && len(prev.EncodedBytes) == 0 {
		return Result{}, fmt.Errorf("nothing processed yet")
	}

	masterSrc := prev.MasterImage
	if masterSrc == nil {
		decoded, _, err := DecodeNormalized(prev.EncodedBytes)
		if err != nil {
			return Result{}, fmt.Errorf("decode output: %w", err)
		}
		masterSrc = decoded
	}

	croppedMaster := ApplyRotateAndCrop(masterSrc, 0, &crop)

	spec := prev.Spec
	hasExplicitDims := false
	if strings.TrimSpace(ruleText) != "" {
		if parsed, pErr := rules.Parse(ruleText); pErr == nil {
			spec = parsed
			hasExplicitDims = parsed.Width > 0 || parsed.Height > 0
		}
	}

	preserveAlpha := strings.EqualFold(spec.Format, "png") || strings.EqualFold(spec.Format, "webp")
	workMaster := croppedMaster
	var finalImg image.Image
	upscaled := prev.Upscaled
	upscaleNote := "Post-crop (from master)"

	if hasExplicitDims {
		targetW, targetH := resolveTargetDimensions(spec, workMaster.Bounds().Dx(), workMaster.Bounds().Dy())
		spec.Width = targetW
		spec.Height = targetH
		if spec.UpscaleMode != "off" && p.upscaler != nil {
			wb := workMaster.Bounds()
			if wb.Dx() < targetW || wb.Dy() < targetH || max(wb.Dx(), wb.Dy()) < 600 {
				if up, note, upErr := p.enhance(context.Background(), workMaster, targetW, targetH, prev.ModelID, prev.TTAMode, nil); upErr == nil {
					workMaster = up
					upscaled = true
					upscaleNote = "Post-crop · " + note
				}
			}
		}
		finalImg = resizeImageSharp(workMaster, targetW, targetH, spec.FitMode, 0.5, 0.5, preserveAlpha)
	} else if prev.MasterImage != nil && prev.OutputWidth > 0 && prev.OutputHeight > 0 {
		targetW := max(1, int(math.Round(float64(prev.OutputWidth)*crop.W)))
		targetH := max(1, int(math.Round(float64(prev.OutputHeight)*crop.H)))
		spec.Width = targetW
		spec.Height = targetH
		finalImg = resizeImageSharp(workMaster, targetW, targetH, "cover", 0.5, 0.5, preserveAlpha)
	} else {
		spec.Width = workMaster.Bounds().Dx()
		spec.Height = workMaster.Bounds().Dy()
		finalImg = workMaster
	}

	beforeImg := prev.BeforeImage
	if beforeImg != nil {
		beforeCrop := ApplyRotateAndCrop(beforeImg, 0, &crop)
		beforeImg = resizeImage(beforeCrop, spec.Width, spec.Height, spec.FitMode, 0.5, 0.5, preserveAlpha)
	} else {
		beforeImg = finalImg
	}

	encoded, qualityUsed, encErr := encodeToTarget(finalImg, spec.Format, spec.MinKB, spec.MaxKB)
	if encErr != nil {
		return Result{}, fmt.Errorf("encode %s: %w", spec.Format, encErr)
	}

	outPath, err := p.saveOutput("cropped", spec.Format, encoded)
	if err != nil {
		return Result{}, fmt.Errorf("save output: %w", err)
	}

	outW := finalImg.Bounds().Dx()
	outH := finalImg.Bounds().Dy()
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
		SourceWidth:  prev.OutputWidth,
		SourceHeight: prev.OutputHeight,
		SourceBytes:  len(prev.EncodedBytes),
		SourceFormat: prev.OutputFormat,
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
		BeforeImage:  beforeImg,
		MasterImage:  workMaster,
		ModelID:      prev.ModelID,
		TTAMode:      prev.TTAMode,
	}, nil
}
