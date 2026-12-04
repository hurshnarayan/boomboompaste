package pipeline

import (
	"image"
	"image/color"
	"math"
	"strings"
)

// RemoveBackground strips the background from img according to mode:
//   - "card": extracts ID card / document (deskewed / foreground mask)
//   - "subject": isolates foreground subject with transparent alpha
//   - "" or "off": returns img unchanged
func RemoveBackground(img image.Image, mode string) (image.Image, string, error) {
	m := strings.ToLower(strings.TrimSpace(mode))
	if m == "" || m == "off" || m == "none" {
		return img, "", nil
	}
	return removeBackgroundPlatform(img, m)
}

// removeUniformBackground performs a border-connected flood-fill background
// cutout with soft alpha feathering, used as the cross-platform fallback on
// non-macOS systems (and if Vision finds no mask).
func removeUniformBackground(src image.Image) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 4 || h < 4 {
		return src
	}

	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	// Copy pixels into dst first.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}

	// Sample border colors along the perimeter to estimate background color & variance.
	type rgb struct{ r, g, b float64 }
	var samples []rgb
	step := max(1, min(w, h)/32)
	for x := 0; x < w; x += step {
		for _, y := range []int{0, h - 1} {
			c := dst.NRGBAAt(x, y)
			samples = append(samples, rgb{float64(c.R), float64(c.G), float64(c.B)})
		}
	}
	for y := 0; y < h; y += step {
		for _, x := range []int{0, w - 1} {
			c := dst.NRGBAAt(x, y)
			samples = append(samples, rgb{float64(c.R), float64(c.G), float64(c.B)})
		}
	}

	// Median-like robust mean using pixels near the top-left / top-right corners.
	cTL := dst.NRGBAAt(0, 0)
	cTR := dst.NRGBAAt(w-1, 0)
	cBL := dst.NRGBAAt(0, h-1)
	cBR := dst.NRGBAAt(w-1, h-1)
	bg := rgb{
		r: float64(int(cTL.R)+int(cTR.R)+int(cBL.R)+int(cBR.R)) / 4.0,
		g: float64(int(cTL.G)+int(cTR.G)+int(cBL.G)+int(cBR.G)) / 4.0,
		b: float64(int(cTL.B)+int(cTR.B)+int(cBL.B)+int(cBR.B)) / 4.0,
	}

	colorDist := func(c color.NRGBA, ref rgb) float64 {
		dr := float64(c.R) - ref.r
		dg := float64(c.G) - ref.g
		db := float64(c.B) - ref.b
		return math.Sqrt(dr*dr + dg*dg + db*db)
	}

	// Adaptive threshold based on border spread (handles watermarks/compression).
	var sumD float64
	var closeCount int
	for _, s := range samples {
		d := math.Sqrt((s.r-bg.r)*(s.r-bg.r) + (s.g-bg.g)*(s.g-bg.g) + (s.b-bg.b)*(s.b-bg.b))
		if d < 65 {
			sumD += d
			closeCount++
		}
	}
	thresh := 34.0
	if closeCount > 0 {
		avg := sumD / float64(closeCount)
		thresh = math.Max(26.0, math.Min(62.0, avg*2.4+20.0))
	}

	// BFS flood-fill from all four edges.
	bgMask := make([]bool, w*h)
	queue := make([]int, 0, (w+h)*2)
	tryPush := func(x, y int) {
		idx := y*w + x
		if bgMask[idx] {
			return
		}
		if colorDist(dst.NRGBAAt(x, y), bg) <= thresh {
			bgMask[idx] = true
			queue = append(queue, idx)
		}
	}
	for x := 0; x < w; x++ {
		tryPush(x, 0)
		tryPush(x, h-1)
	}
	for y := 0; y < h; y++ {
		tryPush(0, y)
		tryPush(w-1, y)
	}
	for head := 0; head < len(queue); head++ {
		idx := queue[head]
		x, y := idx%w, idx/w
		if x > 0 {
			tryPush(x-1, y)
		}
		if x+1 < w {
			tryPush(x+1, y)
		}
		if y > 0 {
			tryPush(x, y-1)
		}
		if y+1 < h {
			tryPush(x, y+1)
		}
	}

	// Apply transparency + 1px soft edge feathering + tight foreground crop.
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if bgMask[idx] {
				c := dst.NRGBAAt(x, y)
				c.A = 0
				dst.SetNRGBA(x, y, c)
				continue
			}
			// Soften 1px boundary pixels partially matching bg.
			touchesBG := (x > 0 && bgMask[idx-1]) || (x+1 < w && bgMask[idx+1]) ||
				(y > 0 && bgMask[idx-w]) || (y+1 < h && bgMask[idx+w])
			if touchesBG {
				c := dst.NRGBAAt(x, y)
				d := colorDist(c, bg)
				if d < thresh*1.35 {
					ratio := math.Max(0, math.Min(1, (d-thresh*0.85)/(thresh*0.5)))
					c.A = uint8(math.Round(float64(c.A) * ratio))
					dst.SetNRGBA(x, y, c)
				}
			}
			if dst.NRGBAAt(x, y).A > 8 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	if maxX < minX || maxY < minY {
		return src
	}
	return cropImage(dst, image.Rect(minX, minY, maxX+1, maxY+1))
}
