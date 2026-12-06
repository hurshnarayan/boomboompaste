package pipeline

import (
	"image"
	"image/color"
	"math"
	"sort"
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

// borderBackdropStats samples the perimeter of src and reports the robust
// median background color and the fraction (0..1) of perimeter samples within
// dist 36 of that median color.
func borderBackdropStats(src image.Image) (rMed, gMed, bMed float64, uniformRatio float64) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 8 || h < 8 {
		return 0, 0, 0, 0
	}
	stepX := max(1, w/32)
	stepY := max(1, h/32)
	var rs, gs, bs []float64
	sample := func(x, y int) {
		r, g, bl, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
		rs = append(rs, float64(r>>8))
		gs = append(gs, float64(g>>8))
		bs = append(bs, float64(bl>>8))
	}
	for x := 0; x < w; x += stepX {
		sample(x, 0)
		sample(x, h-1)
	}
	for y := 0; y < h; y += stepY {
		sample(0, y)
		sample(w-1, y)
	}
	n := len(rs)
	if n == 0 {
		return 0, 0, 0, 0
	}
	sr := append([]float64(nil), rs...)
	sg := append([]float64(nil), gs...)
	sb := append([]float64(nil), bs...)
	sort.Float64s(sr)
	sort.Float64s(sg)
	sort.Float64s(sb)
	rMed, gMed, bMed = sr[n/2], sg[n/2], sb[n/2]

	matches := 0
	for i := 0; i < n; i++ {
		dr := rs[i] - rMed
		dg := gs[i] - gMed
		db := bs[i] - bMed
		if math.Sqrt(dr*dr+dg*dg+db*db) <= 36.0 {
			matches++
		}
	}
	return rMed, gMed, bMed, float64(matches) / float64(n)
}

// removeUniformBackground performs a border-connected flood-fill background
// cutout with shadow-aware chroma matching, soft edge feathering, and tight crop.
func removeUniformBackground(src image.Image) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 4 || h < 4 {
		return src
	}

	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}

	type rgb struct{ r, g, b float64 }
	rMed, gMed, bMed, _ := borderBackdropStats(src)
	bg := rgb{r: rMed, g: gMed, b: bMed}
	bgLuma := 0.299*bg.r + 0.587*bg.g + 0.114*bg.b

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

	colorDist := func(c color.NRGBA, ref rgb) float64 {
		dr := float64(c.R) - ref.r
		dg := float64(c.G) - ref.g
		db := float64(c.B) - ref.b
		return math.Sqrt(dr*dr + dg*dg + db*db)
	}

	// Matches uniform backdrop OR a soft drop-shadow of the exact same backdrop hue.
	isBackdropOrShadow := func(c color.NRGBA, thresh float64) (bool, float64) {
		d := colorDist(c, bg)
		if d <= thresh {
			return true, d
		}
		if bgLuma >= 32 && bgLuma <= 245 {
			pLuma := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
			// Drop shadow is darker than backdrop with matching RGB proportions (chroma).
			if pLuma >= bgLuma*0.42 && pLuma <= bgLuma*1.06 && pLuma > 10 {
				scale := bgLuma / pLuma
				sr := float64(c.R)*scale - bg.r
				sg := float64(c.G)*scale - bg.g
				sb := float64(c.B)*scale - bg.b
				chromaDist := math.Sqrt(sr*sr + sg*sg + sb*sb)
				if chromaDist <= 22.0 {
					return true, chromaDist
				}
			}
		}
		return false, d
	}

	var sumD float64
	var closeCount int
	for _, s := range samples {
		d := math.Sqrt((s.r-bg.r)*(s.r-bg.r) + (s.g-bg.g)*(s.g-bg.g) + (s.b-bg.b)*(s.b-bg.b))
		if d < 55 {
			sumD += d
			closeCount++
		}
	}
	thresh := 30.0
	if closeCount > 0 {
		avg := sumD / float64(closeCount)
		thresh = math.Max(24.0, math.Min(42.0, avg*2.2+16.0))
	}

	bgMask := make([]bool, w*h)
	queue := make([]int, 0, (w+h)*2)
	tryPush := func(x, y int) {
		idx := y*w + x
		if bgMask[idx] {
			return
		}
		if ok, _ := isBackdropOrShadow(dst.NRGBAAt(x, y), thresh); ok {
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
			// Soften 1px boundary pixels partially matching bg or shadow.
			touchesBG := (x > 0 && bgMask[idx-1]) || (x+1 < w && bgMask[idx+1]) ||
				(y > 0 && bgMask[idx-w]) || (y+1 < h && bgMask[idx+w])
			if touchesBG {
				c := dst.NRGBAAt(x, y)
				if _, d := isBackdropOrShadow(c, thresh); d < thresh*1.25 {
					ratio := math.Max(0, math.Min(1, (d-thresh*0.75)/(thresh*0.5)))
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
	dropIsolatedWatermarkSpecks(dst, w, h)
	minX, minY, maxX, maxY = w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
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

// dropIsolatedWatermarkSpecks removes tiny detached edge-text/watermark blobs
// when a single large card/subject dominates the foreground.
func dropIsolatedWatermarkSpecks(dst *image.NRGBA, w, h int) {
	n := w * h
	labels := make([]int32, n)
	var sizes []int
	q := make([]int, 0, 1024)
	maxSize := 0

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if labels[idx] != 0 || dst.NRGBAAt(x, y).A <= 8 {
				continue
			}
			lbl := int32(len(sizes) + 1)
			labels[idx] = lbl
			q = q[:0]
			q = append(q, idx)
			for head := 0; head < len(q); head++ {
				cur := q[head]
				cx, cy := cur%w, cur/w
				for _, nb := range [4][2]int{{cx - 1, cy}, {cx + 1, cy}, {cx, cy - 1}, {cx, cy + 1}} {
					nx, ny := nb[0], nb[1]
					if nx < 0 || nx >= w || ny < 0 || ny >= h {
						continue
					}
					nIdx := ny*w + nx
					if labels[nIdx] == 0 && dst.NRGBAAt(nx, ny).A > 8 {
						labels[nIdx] = lbl
						q = append(q, nIdx)
					}
				}
			}
			sizes = append(sizes, len(q))
			if len(q) > maxSize {
				maxSize = len(q)
			}
		}
	}

	// Only drop tiny detached specs when a clear solid card/object exists.
	if len(sizes) <= 1 || maxSize < n/6 {
		return
	}
	minKeep := maxSize / 50
	for i := 0; i < n; i++ {
		lbl := labels[i]
		if lbl > 0 && sizes[lbl-1] < minKeep {
			c := dst.NRGBAAt(i%w, i/w)
			c.A = 0
			dst.SetNRGBA(i%w, i/w, c)
		}
	}
}
