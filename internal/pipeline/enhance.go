package pipeline

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"

	xdraw "golang.org/x/image/draw"

	"boomboompaste/internal/rules"
)

const (
	// upscaylMaxInputSide caps the image fed to Upscayl so large inputs stay
	// responsive on local GPUs (1600 -> 6400 covers full screenshots and crops).
	upscaylMaxInputSide = 1600
	// upscaylSkipHighResSide skips AI enhancement in "auto" mode only when the
	// source is genuinely huge and already razor-sharp while shrinking >2x.
	upscaylSkipHighResSide = 2000
	// upscaylMaxPasses bounds total AI enlargement to 16x.
	upscaylMaxPasses = 2

	// detailPSNR: if shrinking by f and enlarging back changes the image by less
	// than this (dB, luma), the image holds no real detail at that finer scale.
	detailPSNR = 40.0
	// detailAnalysisSide is the long side the detail analysis runs at.
	detailAnalysisSide = 512
)

// detailFraction estimates how much of img's pixel size carries real detail,
// e.g. 0.25 for a 1000px photo that is as soft as a 250px one. Returns 1 when
// the image is sharp at the analysed scale.
func detailFraction(img image.Image) float64 {
	b := img.Bounds()
	long := max(b.Dx(), b.Dy())
	a := math.Min(1, float64(detailAnalysisSide)/float64(long))
	A := scaleImage(img, a)
	ab := A.Bounds()
	ref := luma(A)

	best := 1.0
	for _, f := range []float64{1.5, 2, 3, 4, 6, 8, 12} {
		sw, sh := int(math.Round(float64(ab.Dx())/f)), int(math.Round(float64(ab.Dy())/f))
		if min(sw, sh) < 16 {
			break
		}
		small := image.NewRGBA(image.Rect(0, 0, sw, sh))
		xdraw.CatmullRom.Scale(small, small.Bounds(), A, ab, xdraw.Src, nil)
		back := image.NewRGBA(image.Rect(0, 0, ab.Dx(), ab.Dy()))
		xdraw.CatmullRom.Scale(back, back.Bounds(), small, small.Bounds(), xdraw.Src, nil)
		if psnr(ref, luma(back)) < detailPSNR {
			break
		}
		best = f
	}
	if best == 1 {
		return 1
	}
	return a / best
}

// shouldEnhancePrepared returns whether GPU enhancement should run on prepared.
// Crops, screenshots, small/medium images, and soft/compressed photos always
// run at full resolution; only massive (>2000px) ultra-sharp originals being
// downscaled >2x skip AI in "auto" mode.
func shouldEnhancePrepared(spec rules.RuleSpec, prepared image.Image, targetW, targetH int) (bool, string) {
	if spec.UpscaleMode == "off" {
		return false, "Bypassed (Fast mode)"
	}
	if prepared == nil || prepared.Bounds().Dx() <= 0 || prepared.Bounds().Dy() <= 0 {
		return false, "Bypassed (Empty image)"
	}
	if spec.UpscaleMode == "always" {
		return true, ""
	}
	pb := prepared.Bounds()
	pw, ph := float64(pb.Dx()), float64(pb.Dy())
	fill := math.Min(float64(targetW)/pw, float64(targetH)/ph)
	if math.Max(pw, ph) > upscaylSkipHighResSide && fill < 0.45 && detailFraction(prepared) >= 0.88 {
		return false, "Bypassed (Source already high-res)"
	}
	return true, ""
}

// enhance runs Upscayl on prepared at its full native pixel resolution (never
// pre-shrinking down to small target dimensions or blur estimates), producing a
// crisp high-resolution AI master ready for clean stepped downscaling.
func (p *Processor) enhance(ctx context.Context, prepared image.Image, targetW, targetH int, modelID string, ttaMode bool, onProgress func(float64)) (image.Image, string, error) {
	return p.enhanceWithVariation(ctx, prepared, targetW, targetH, modelID, ttaMode, 0, onProgress)
}

func (p *Processor) enhanceWithVariation(ctx context.Context, prepared image.Image, targetW, targetH int, modelID string, ttaMode bool, variation int, onProgress func(float64)) (image.Image, string, error) {
	pb := prepared.Bounds()
	pw, ph := float64(pb.Dx()), float64(pb.Dy())

	// Keep full native crop/source pixels up to upscaylMaxInputSide so fine
	// strokes, text, and facial detail are preserved before GPU enhancement.
	in := math.Min(1, float64(upscaylMaxInputSide)/math.Max(pw, ph))
	cur := scaleImage(prepared, in)
	inW, inH := cur.Bounds().Dx(), cur.Bounds().Dy()
	flipped := variation > 0 && variation%2 == 1
	if flipped {
		cur = flipImageH(cur)
	}

	passes := 1
	if 4*float64(inW) < float64(targetW)*0.95 && 4*float64(inH) < float64(targetH)*0.95 {
		passes = 2
	}

	var note string
	for pass := 0; pass < passes; pass++ {
		if pass > 0 {
			// Cap pass-2 input so 4x output reaches target cleanly within GPU limits.
			maxIn2 := math.Min(float64(upscaylMaxInputSide), math.Max(float64(targetW), float64(targetH))/3.5)
			longCur := float64(max(cur.Bounds().Dx(), cur.Bounds().Dy()))
			if longCur > maxIn2 && maxIn2 >= 64 {
				cur = scaleImage(cur, maxIn2/longCur)
			}
		}
		var passProgress func(float64)
		if onProgress != nil {
			done := float64(pass)
			passProgress = func(pct float64) { onProgress((done + pct/100) / float64(passes) * 100) }
		}
		out, n, err := p.runUpscayl(ctx, cur, modelID, ttaMode, passProgress)
		if err != nil {
			return nil, "", err
		}
		if passProgress != nil {
			passProgress(100) // upscayl-bin's last report is the final tile's start
		}
		cur, note = out, n
	}
	if flipped {
		cur = flipImageH(cur)
	}
	passWord := "pass"
	if passes > 1 {
		passWord = "passes"
	}
	return cur, fmt.Sprintf("%s, %d %s from %dx%d", note, passes, passWord, inW, inH), nil
}

// steppedCropScale downsamples src[srcRect] progressively in <=2x steps into
// dst[dstRect] using CatmullRom to prevent aliasing when shrinking 4x masters.
func steppedCropScale(dst *image.RGBA, dstRect image.Rectangle, src image.Image, srcRect image.Rectangle, op xdraw.Op) {
	dstW, dstH := dstRect.Dx(), dstRect.Dy()
	if dstW <= 0 || dstH <= 0 || srcRect.Dx() <= 0 || srcRect.Dy() <= 0 {
		return
	}
	cur := cropImage(src, srcRect)
	curW, curH := cur.Bounds().Dx(), cur.Bounds().Dy()
	for curW > dstW*2 && curH > dstH*2 {
		nextW := max(dstW, curW/2)
		nextH := max(dstH, curH/2)
		step := image.NewRGBA(image.Rect(0, 0, nextW, nextH))
		xdraw.CatmullRom.Scale(step, step.Bounds(), cur, cur.Bounds(), xdraw.Src, nil)
		cur = step
		curW, curH = nextW, nextH
	}
	xdraw.CatmullRom.Scale(dst, dstRect, cur, cur.Bounds(), op, nil)
}

// applyCrispSharpen applies a subtle edge-preserving unsharp mask after
// downscaling so fine text, signatures, and facial details remain sharp.
func applyCrispSharpen(src *image.RGBA, amount float64) *image.RGBA {
	if src == nil || amount <= 0 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 3 || h < 3 {
		return src
	}

	out := image.NewRGBA(image.Rect(0, 0, w, h))
	const thresh = 2.0
	for y := 0; y < h; y++ {
		y0 := max(0, y-1)
		y2 := min(h-1, y+1)
		for x := 0; x < w; x++ {
			x0 := max(0, x-1)
			x2 := min(w-1, x+1)

			c := src.RGBAAt(b.Min.X+x, b.Min.Y+y)
			if c.A == 0 {
				out.SetRGBA(x, y, c)
				continue
			}

			// 3x3 weighted Gaussian blur (1 2 1 / 2 4 2 / 1 2 1) / 16
			var sr, sg, sb float64
			weights := [3][3]float64{{1, 2, 1}, {2, 4, 2}, {1, 2, 1}}
			ys := [3]int{y0, y, y2}
			xs := [3]int{x0, x, x2}
			for ky := 0; ky < 3; ky++ {
				for kx := 0; kx < 3; kx++ {
					nb := src.RGBAAt(b.Min.X+xs[kx], b.Min.Y+ys[ky])
					wt := weights[ky][kx]
					sr += float64(nb.R) * wt
					sg += float64(nb.G) * wt
					sb += float64(nb.B) * wt
				}
			}
			br, bg, bb := sr/16.0, sg/16.0, sb/16.0
			sharpenChan := func(v uint8, blur float64) uint8 {
				diff := float64(v) - blur
				if math.Abs(diff) < thresh {
					return v
				}
				nv := math.Round(float64(v) + diff*amount)
				if nv < 0 {
					return 0
				}
				if nv > 255 {
					return 255
				}
				return uint8(nv)
			}
			out.SetRGBA(x, y, color.RGBA{
				R: sharpenChan(c.R, br),
				G: sharpenChan(c.G, bg),
				B: sharpenChan(c.B, bb),
				A: c.A,
			})
		}
	}
	return out
}

// scaleImage resizes img by s (CatmullRom); s >= 1 returns img unchanged.
func scaleImage(img image.Image, s float64) image.Image {
	if s >= 1 {
		return img
	}
	b := img.Bounds()
	w := max(1, int(math.Round(float64(b.Dx())*s)))
	h := max(1, int(math.Round(float64(b.Dy())*s)))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
	return dst
}

// flipImageH mirrors img horizontally to vary Upscayl phase alignment across re-runs.
func flipImageH(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out.Set(w-1-x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

func luma(img image.Image) []float64 {
	b := img.Bounds()
	out := make([]float64, 0, b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			out = append(out, (0.299*float64(r)+0.587*float64(g)+0.114*float64(bl))/257)
		}
	}
	return out
}

func psnr(a, b []float64) float64 {
	var se float64
	for i := range a {
		d := a[i] - b[i]
		se += d * d
	}
	mse := se / float64(len(a))
	if mse == 0 {
		return 99
	}
	return 10 * math.Log10(255*255/mse)
}
