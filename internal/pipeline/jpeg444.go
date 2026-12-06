// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// Adapted from Go standard library image/jpeg to encode baseline 4:4:4 JPEG
// (no chroma subsampling) for razor-sharp color fidelity on small avatars,
// signatures, and UI thumbnails.

package pipeline

import (
	"bufio"
	"errors"
	"image"
	"image/color"
	"io"
)

const jpegBlockSize = 64

type jpegBlock [jpegBlockSize]int32

var jpegUnzig = [jpegBlockSize]int{
	0, 1, 8, 16, 9, 2, 3, 10,
	17, 24, 32, 25, 18, 11, 4, 5,
	12, 19, 26, 33, 40, 48, 41, 34,
	27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36,
	29, 22, 15, 23, 30, 37, 44, 51,
	58, 59, 52, 45, 38, 31, 39, 46,
	53, 60, 61, 54, 47, 55, 62, 63,
}

var jpegBitCount = [256]byte{
	0, 1, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4,
	5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5,
	6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6,
	6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6,
	7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7,
	7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7,
	7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7,
	7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8,
	8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8, 8,
}

var jpegUnscaledQuant = [2][jpegBlockSize]byte{
	{
		16, 11, 12, 14, 12, 10, 16, 14,
		13, 14, 18, 17, 16, 19, 24, 40,
		26, 24, 22, 22, 24, 49, 35, 37,
		29, 40, 58, 51, 61, 60, 57, 51,
		56, 55, 64, 72, 92, 78, 64, 68,
		87, 69, 55, 56, 80, 109, 81, 87,
		95, 98, 103, 104, 103, 62, 77, 113,
		121, 112, 100, 120, 92, 101, 103, 99,
	},
	{
		17, 18, 18, 24, 21, 24, 47, 26,
		26, 47, 99, 66, 56, 66, 99, 99,
		99, 99, 99, 99, 99, 99, 99, 99,
		99, 99, 99, 99, 99, 99, 99, 99,
		99, 99, 99, 99, 99, 99, 99, 99,
		99, 99, 99, 99, 99, 99, 99, 99,
		99, 99, 99, 99, 99, 99, 99, 99,
		99, 99, 99, 99, 99, 99, 99, 99,
	},
}

type jpegHuffSpec struct {
	count [16]byte
	value []byte
}

var jpegHuffmanSpecs = [4]jpegHuffSpec{
	{
		[16]byte{0, 1, 5, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0},
		[]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
	},
	{
		[16]byte{0, 2, 1, 3, 3, 2, 4, 3, 5, 5, 4, 4, 0, 0, 1, 125},
		[]byte{
			0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12,
			0x21, 0x31, 0x41, 0x06, 0x13, 0x51, 0x61, 0x07,
			0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xa1, 0x08,
			0x23, 0x42, 0xb1, 0xc1, 0x15, 0x52, 0xd1, 0xf0,
			0x24, 0x33, 0x62, 0x72, 0x82, 0x09, 0x0a, 0x16,
			0x17, 0x18, 0x19, 0x1a, 0x25, 0x26, 0x27, 0x28,
			0x29, 0x2a, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39,
			0x3a, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49,
			0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59,
			0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69,
			0x6a, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79,
			0x7a, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89,
			0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98,
			0x99, 0x9a, 0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7,
			0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4, 0xb5, 0xb6,
			0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4, 0xc5,
			0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xd2, 0xd3, 0xd4,
			0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda, 0xe1, 0xe2,
			0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea,
			0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8,
			0xf9, 0xfa,
		},
	},
	{
		[16]byte{0, 3, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0},
		[]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
	},
	{
		[16]byte{0, 2, 1, 2, 4, 4, 3, 4, 7, 5, 4, 4, 0, 1, 2, 119},
		[]byte{
			0x00, 0x01, 0x02, 0x03, 0x11, 0x04, 0x05, 0x21,
			0x31, 0x06, 0x12, 0x41, 0x51, 0x07, 0x61, 0x71,
			0x13, 0x22, 0x32, 0x81, 0x08, 0x14, 0x42, 0x91,
			0xa1, 0xb1, 0xc1, 0x09, 0x23, 0x33, 0x52, 0xf0,
			0x15, 0x62, 0x72, 0xd1, 0x0a, 0x16, 0x24, 0x34,
			0xe1, 0x25, 0xf1, 0x17, 0x18, 0x19, 0x1a, 0x26,
			0x27, 0x28, 0x29, 0x2a, 0x35, 0x36, 0x37, 0x38,
			0x39, 0x3a, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48,
			0x49, 0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58,
			0x59, 0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68,
			0x69, 0x6a, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78,
			0x79, 0x7a, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87,
			0x88, 0x89, 0x8a, 0x92, 0x93, 0x94, 0x95, 0x96,
			0x97, 0x98, 0x99, 0x9a, 0xa2, 0xa3, 0xa4, 0xa5,
			0xa6, 0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4,
			0xb5, 0xb6, 0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3,
			0xc4, 0xc5, 0xc6, 0xc7, 0xc8, 0xc9, 0xca, 0xd2,
			0xd3, 0xd4, 0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda,
			0xe2, 0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9,
			0xea, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8,
			0xf9, 0xfa,
		},
	},
}

var jpegHuffLUT [4][]uint32

func init() {
	for idx, s := range jpegHuffmanSpecs {
		maxV := 0
		for _, v := range s.value {
			if int(v) > maxV {
				maxV = int(v)
			}
		}
		lut := make([]uint32, maxV+1)
		code, k := uint32(0), 0
		for i := 0; i < len(s.count); i++ {
			nBits := uint32(i+1) << 24
			for j := uint8(0); j < s.count[i]; j++ {
				lut[s.value[k]] = nBits | code
				code++
				k++
			}
			code <<= 1
		}
		jpegHuffLUT[idx] = lut
	}
}

type jpeg444Writer interface {
	Flush() error
	io.Writer
	io.ByteWriter
}

type jpeg444Encoder struct {
	w           jpeg444Writer
	err         error
	buf         [16]byte
	bits, nBits uint32
	quant       [2][jpegBlockSize]byte
}

func (e *jpeg444Encoder) flush() {
	if e.err == nil {
		e.err = e.w.Flush()
	}
}

func (e *jpeg444Encoder) write(p []byte) {
	if e.err == nil {
		_, e.err = e.w.Write(p)
	}
}

func (e *jpeg444Encoder) writeByte(b byte) {
	if e.err == nil {
		e.err = e.w.WriteByte(b)
	}
}

func (e *jpeg444Encoder) emit(bits, nBits uint32) {
	nBits += e.nBits
	bits <<= 32 - nBits
	bits |= e.bits
	for nBits >= 8 {
		b := uint8(bits >> 24)
		e.writeByte(b)
		if b == 0xff {
			e.writeByte(0x00)
		}
		bits <<= 8
		nBits -= 8
	}
	e.bits, e.nBits = bits, nBits
}

func (e *jpeg444Encoder) emitHuff(hIdx int, value int32) {
	x := jpegHuffLUT[hIdx][value]
	e.emit(x&(1<<24-1), x>>24)
}

func (e *jpeg444Encoder) emitHuffRLE(hIdx int, runLength, value int32) {
	a, b := value, value
	if a < 0 {
		a, b = -value, value-1
	}
	var nBits uint32
	if a < 0x100 {
		nBits = uint32(jpegBitCount[a])
	} else {
		nBits = 8 + uint32(jpegBitCount[a>>8])
	}
	e.emitHuff(hIdx, runLength<<4|int32(nBits))
	if nBits > 0 {
		e.emit(uint32(b)&(1<<nBits-1), nBits)
	}
}

func (e *jpeg444Encoder) writeMarkerHeader(marker uint8, markerlen int) {
	e.buf[0] = 0xff
	e.buf[1] = marker
	e.buf[2] = uint8(markerlen >> 8)
	e.buf[3] = uint8(markerlen & 0xff)
	e.write(e.buf[:4])
}

func jpegDiv(a, b int32) int32 {
	if a >= 0 {
		return (a + (b >> 1)) / b
	}
	return -((-a + (b >> 1)) / b)
}

func jpegDctBox(x0, x1, kcos, ksin int32) (int32, int32) {
	ksum := kcos * (x0 + x1)
	return ksum + (ksin-kcos)*x1, ksum - (kcos+ksin)*x0
}

func jpegFix(x uint64, bits int) int32 {
	return int32((x + (1 << (59 - bits))) >> (60 - bits))
}

func jpegFDCT(b *jpegBlock) {
	const (
		cos1       = 1130768441178740757
		sin1       = 224923827593068887
		cos3       = 958619196450722178
		sin3       = 640528868967736374
		sqrt2      = 1630477228166597777
		sqrt2_cos6 = 623956622067911264
		sqrt2_sin6 = 1506364539328854985
	)
	for i := 0; i < 8; i++ {
		x0, x1, x2, x3 := b[0*8+i], b[1*8+i], b[2*8+i], b[3*8+i]
		x4, x5, x6, x7 := b[4*8+i], b[5*8+i], b[6*8+i], b[7*8+i]
		x0, x7 = x0+x7, x0-x7
		x1, x6 = x1+x6, x1-x6
		x2, x5 = x2+x5, x2-x5
		x3, x4 = x3+x4, x3-x4
		x4, x7 = jpegDctBox(x4, x7, jpegFix(cos3, 18), jpegFix(sin3, 18))
		x5, x6 = jpegDctBox(x5, x6, jpegFix(cos1, 18), jpegFix(sin1, 18))
		x0, x3 = x0+x3, x0-x3
		x1, x2 = x1+x2, x1-x2
		x2, x3 = jpegDctBox(x2, x3, jpegFix(sqrt2_cos6, 18), jpegFix(sqrt2_sin6, 18))
		x0, x1 = x0+x1, x0-x1
		b[0*8+i] = (x0 - 128*8) << 18
		b[4*8+i] = x1 << 18
		b[2*8+i] = x2
		b[6*8+i] = x3
		x4, x6 = x4+x6, x4-x6
		x7, x5 = x7+x5, x7-x5
		x5 = (x5 >> 12) * jpegFix(sqrt2, 12)
		x6 = (x6 >> 12) * jpegFix(sqrt2, 12)
		x7, x4 = x7+x4, x7-x4
		b[1*8+i] = x7
		b[3*8+i] = x5
		b[5*8+i] = x6
		b[7*8+i] = x4
	}
	for i := 0; i < 8; i++ {
		x := b[8*i : 8*i+8 : 8*i+8]
		x0, x1, x2, x3 := x[0], x[1], x[2], x[3]
		x4, x5, x6, x7 := x[4], x[5], x[6], x[7]
		x0, x7 = x0+x7, x0-x7
		x1, x6 = x1+x6, x1-x6
		x2, x5 = x2+x5, x2-x5
		x3, x4 = x3+x4, x3-x4
		x4, x7 = jpegDctBox(x4>>14, x7>>14, jpegFix(cos3, 14), jpegFix(sin3, 14))
		x5, x6 = jpegDctBox(x5>>14, x6>>14, jpegFix(cos1, 14), jpegFix(sin1, 14))
		x0, x3 = x0+x3, x0-x3
		x1, x2 = x1+x2, x1-x2
		x2, x3 = jpegDctBox(x2>>14, x3>>14, jpegFix(sqrt2_cos6, 14), jpegFix(sqrt2_sin6, 14))
		x0, x1 = x0+x1, x0-x1
		x4, x6 = x4+x6, x4-x6
		x7, x5 = x7+x5, x7-x5
		x5 = (x5 >> 14) * jpegFix(sqrt2, 14)
		x6 = (x6 >> 14) * jpegFix(sqrt2, 14)
		x7, x4 = x7+x4, x7-x4
		x[0] = (x0 + 1<<17) >> 18
		x[1] = (x7 + 1<<17) >> 18
		x[2] = (x2 + 1<<17) >> 18
		x[3] = (x5 + 1<<17) >> 18
		x[4] = (x1 + 1<<17) >> 18
		x[5] = (x6 + 1<<17) >> 18
		x[6] = (x3 + 1<<17) >> 18
		x[7] = (x4 + 1<<17) >> 18
	}
}

func (e *jpeg444Encoder) writeBlock(b *jpegBlock, q int, prevDC int32) int32 {
	jpegFDCT(b)
	dc := jpegDiv(b[0], 8*int32(e.quant[q][0]))
	e.emitHuffRLE(2*q+0, 0, dc-prevDC)
	h, runLength := 2*q+1, int32(0)
	for zig := 1; zig < jpegBlockSize; zig++ {
		ac := jpegDiv(b[jpegUnzig[zig]], 8*int32(e.quant[q][zig]))
		if ac == 0 {
			runLength++
		} else {
			for runLength > 15 {
				e.emitHuff(h, 0xf0)
				runLength -= 16
			}
			e.emitHuffRLE(h, runLength, ac)
			runLength = 0
		}
	}
	if runLength > 0 {
		e.emitHuff(h, 0x00)
	}
	return dc
}

func sample8x8(m image.Image, p image.Point, yBlock, cbBlock, crBlock *jpegBlock) {
	b := m.Bounds()
	xmax := b.Max.X - 1
	ymax := b.Max.Y - 1
	if rgba, ok := m.(*image.RGBA); ok {
		for j := 0; j < 8; j++ {
			sj := min(p.Y+j, ymax)
			offset := (sj-b.Min.Y)*rgba.Stride - b.Min.X*4
			for i := 0; i < 8; i++ {
				sx := min(p.X+i, xmax)
				pix := rgba.Pix[offset+sx*4:]
				yy, cb, cr := color.RGBToYCbCr(pix[0], pix[1], pix[2])
				yBlock[8*j+i] = int32(yy)
				cbBlock[8*j+i] = int32(cb)
				crBlock[8*j+i] = int32(cr)
			}
		}
		return
	}
	for j := 0; j < 8; j++ {
		sj := min(p.Y+j, ymax)
		for i := 0; i < 8; i++ {
			sx := min(p.X+i, xmax)
			r, g, bl, _ := m.At(sx, sj).RGBA()
			yy, cb, cr := color.RGBToYCbCr(uint8(r>>8), uint8(g>>8), uint8(bl>>8))
			yBlock[8*j+i] = int32(yy)
			cbBlock[8*j+i] = int32(cb)
			crBlock[8*j+i] = int32(cr)
		}
	}
}

// encodeJPEG444 encodes m in 4:4:4 baseline JPEG (no chroma subsampling).
func encodeJPEG444(w io.Writer, m image.Image, quality int) error {
	b := m.Bounds()
	if b.Dx() >= 1<<16 || b.Dy() >= 1<<16 {
		return errors.New("jpeg444: image is too large to encode")
	}
	if quality < 1 {
		quality = 1
	} else if quality > 100 {
		quality = 100
	}
	var e jpeg444Encoder
	if ww, ok := w.(jpeg444Writer); ok {
		e.w = ww
	} else {
		e.w = bufio.NewWriter(w)
	}
	scale := 200 - quality*2
	if quality < 50 {
		scale = 5000 / quality
	}
	for i := range e.quant {
		for j := range e.quant[i] {
			x := (int(jpegUnscaledQuant[i][j])*scale + 50) / 100
			if x < 1 {
				x = 1
			} else if x > 255 {
				x = 255
			}
			e.quant[i][j] = uint8(x)
		}
	}

	// SOI
	e.write([]byte{0xff, 0xd8})
	// DQT
	e.writeMarkerHeader(0xdb, 2+2*(1+jpegBlockSize))
	for i := range e.quant {
		e.writeByte(uint8(i))
		e.write(e.quant[i][:])
	}
	// SOF0 with 4:4:4 sampling (0x11 for Y, Cb, Cr)
	e.writeMarkerHeader(0xc0, 8+3*3)
	e.buf[0] = 8
	e.buf[1] = uint8(b.Dy() >> 8)
	e.buf[2] = uint8(b.Dy() & 0xff)
	e.buf[3] = uint8(b.Dx() >> 8)
	e.buf[4] = uint8(b.Dx() & 0xff)
	e.buf[5] = 3
	for i := 0; i < 3; i++ {
		e.buf[3*i+6] = uint8(i + 1)
		e.buf[3*i+7] = 0x11
		e.buf[3*i+8] = "\x00\x01\x01"[i]
	}
	e.write(e.buf[:15])
	// DHT
	dhtLen := 2
	for _, s := range jpegHuffmanSpecs {
		dhtLen += 1 + 16 + len(s.value)
	}
	e.writeMarkerHeader(0xc4, dhtLen)
	for i, s := range jpegHuffmanSpecs {
		e.writeByte("\x00\x10\x01\x11"[i])
		e.write(s.count[:])
		e.write(s.value)
	}
	// SOS
	e.write([]byte{0xff, 0xda, 0x00, 0x0c, 0x03, 0x01, 0x00, 0x02, 0x11, 0x03, 0x11, 0x00, 0x3f, 0x00})

	var yb, cbb, crb jpegBlock
	var prevDCY, prevDCCb, prevDCCr int32
	for y := b.Min.Y; y < b.Max.Y; y += 8 {
		for x := b.Min.X; x < b.Max.X; x += 8 {
			sample8x8(m, image.Pt(x, y), &yb, &cbb, &crb)
			prevDCY = e.writeBlock(&yb, 0, prevDCY)
			prevDCCb = e.writeBlock(&cbb, 1, prevDCCb)
			prevDCCr = e.writeBlock(&crb, 1, prevDCCr)
		}
	}
	e.emit(0x7f, 7)
	e.write([]byte{0xff, 0xd9})
	e.flush()
	return e.err
}
