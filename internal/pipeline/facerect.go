package pipeline

import (
	"image"
	"math"
)

// FaceObs represents a detected face in normalized [0..1] top-left image coordinates.
type FaceObs struct {
	Box      NormRect
	HasEyes  bool
	LeftEye  NormPoint
	RightEye NormPoint
}

// NormPoint is a normalized [0..1] top-left coordinate.
type NormPoint struct {
	X float64
	Y float64
}

// DetectFaces finds faces (with eye landmarks when available) in img.
func DetectFaces(img image.Image) []FaceObs {
	if img == nil || img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		return nil
	}
	return detectFacesPlatform(img)
}

// faceAwareFocusAndCrop computes a tighter portrait crop and focus point when
// no manual PreCrop was given, so small targets (e.g. 40x40 or 200x230) frame
// the face tightly instead of shrinking background/torso.
func faceAwareFocusAndCrop(img image.Image, targetW, targetH int, fitMode string, manualCrop *NormRect, focusX, focusY float64) (image.Image, float64, float64, bool) {
	if img == nil || manualCrop != nil || fitMode == "contain" {
		return img, focusX, focusY, false
	}
	faces := DetectFaces(img)
	if len(faces) == 0 {
		return img, focusX, focusY, false
	}

	// Pick largest face.
	best := faces[0]
	bestArea := best.Box.W * best.Box.H
	for _, f := range faces[1:] {
		if a := f.Box.W * f.Box.H; a > bestArea {
			best = f
			bestArea = a
		}
	}

	cx := best.Box.X + best.Box.W*0.5
	cy := best.Box.Y + best.Box.H*0.44 // slight upward bias for hair/headroom

	// If face is relatively small inside a big photo and output is a small/medium
	// avatar/ID target, crop a clean head-and-shoulders frame (~2.1x face size).
	if (best.Box.W < 0.45 || best.Box.H < 0.45) && max(targetW, targetH) <= 512 {
		b := img.Bounds()
		iw, ih := float64(b.Dx()), float64(b.Dy())
		facePx := math.Max(best.Box.W*iw, best.Box.H*ih)
		frameSide := facePx * 2.15
		dstAspect := float64(targetW) / float64(max(1, targetH))
		var cropW, cropH float64
		if dstAspect >= 1 {
			cropH = frameSide
			cropW = frameSide * dstAspect
		} else {
			cropW = frameSide
			cropH = frameSide / dstAspect
		}
		if cropW < iw*0.92 || cropH < ih*0.92 {
			cw := max(targetW, int(math.Round(cropW)))
			ch := max(targetH, int(math.Round(cropH)))
			cw = min(b.Dx(), cw)
			ch = min(b.Dy(), ch)
			x0 := b.Min.X + int(math.Round(cx*iw)) - cw/2
			y0 := b.Min.Y + int(math.Round(cy*ih)) - ch/2
			x0 = max(b.Min.X, min(b.Max.X-cw, x0))
			y0 = max(b.Min.Y, min(b.Max.Y-ch, y0))
			return cropImage(img, image.Rect(x0, y0, x0+cw, y0+ch)), 0.5, 0.45, true
		}
	}
	return img, cx, cy, true
}
