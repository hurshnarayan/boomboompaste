package pipeline

import (
	"context"
	"fmt"
	"image"
	"math"

	xdraw "golang.org/x/image/draw"
)

const (
	// upscaylMaxInputSide caps the image fed to Upscayl so large targets stay
	// fast on integrated GPUs (1024 -> 4096 covers them).
	upscaylMaxInputSide = 1024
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

// enhance runs Upscayl so the result reaches targetW x targetH (the size at
// which prepared fills the target) as crisp as possible, then returns that
// AI-enlarged image for the final exact resize.
//
// Upscayl models rebuild detail lost to small-image enlargement, not heavy
// blur, so a blurry input is shrunk toward its real detail size first, but no
// further than one 4x pass can recover. A second pass runs only when the
// source itself is under a quarter of the target, from a quarter-target-size
// copy of the first result (crisp, and far faster than enlarging all of it).
func (p *Processor) enhance(ctx context.Context, prepared image.Image, targetW, targetH int, modelID string, onProgress func(float64)) (image.Image, string, error) {
	pb := prepared.Bounds()
	pw, ph := float64(pb.Dx()), float64(pb.Dy())
	fill := math.Min(float64(targetW)/pw, float64(targetH)/ph) // scale where prepared fills the target

	// Shrink toward the photo's real detail size, but never below what one 4x
	// pass can bring back to the target: smaller inputs make the model invent
	// features (eyes a few pixels wide come back wrong).
	in := math.Min(1, math.Min(fill, detailFraction(prepared)))
	in = math.Max(in, math.Min(1, fill/4))
	in = math.Min(in, float64(upscaylMaxInputSide)/math.Max(pw, ph))

	passes := 1
	if 4*in < fill*0.95 {
		passes = 2
	}

	cur := scaleImage(prepared, in)
	inW, inH := cur.Bounds().Dx(), cur.Bounds().Dy()
	var note string
	for pass := 0; pass < passes; pass++ {
		if pass > 0 {
			// Second pass from a copy at a quarter of the target size: its 4x
			// output lands right at the target.
			cur = scaleImage(cur, (fill/4)*pw/float64(cur.Bounds().Dx()))
		}
		var passProgress func(float64)
		if onProgress != nil {
			done := float64(pass)
			passProgress = func(pct float64) { onProgress((done + pct/100) / float64(passes) * 100) }
		}
		out, n, err := p.runUpscayl(ctx, cur, modelID, passProgress)
		if err != nil {
			return nil, "", err
		}
		if passProgress != nil {
			passProgress(100) // upscayl-bin's last report is the final tile's start
		}
		cur, note = out, n
	}
	passWord := "pass"
	if passes > 1 {
		passWord = "passes"
	}
	return cur, fmt.Sprintf("%s, %d %s from %dx%d", note, passes, passWord, inW, inH), nil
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
