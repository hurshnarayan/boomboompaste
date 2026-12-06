//go:build darwin

package pipeline

/*
#cgo darwin CFLAGS: -x objective-c -fobjc-arc -Wno-deprecated-declarations
#cgo darwin LDFLAGS: -framework Vision -framework CoreImage -framework CoreVideo -framework AppKit -framework CoreGraphics

#import <AppKit/AppKit.h>
#import <CoreImage/CoreImage.h>
#import <CoreVideo/CoreVideo.h>
#import <Vision/Vision.h>
#include <stdlib.h>
#include <string.h>

static int bbpEncodeCGImageToPNG(CGImageRef cgImg, void **outData, size_t *outLen) {
	if (!cgImg) return 0;
	NSBitmapImageRep *rep = [[NSBitmapImageRep alloc] initWithCGImage:cgImg];
	if (!rep) return 0;
	NSData *png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
	if (!png || [png length] == 0) return 0;
	size_t n = (size_t)[png length];
	void *buf = malloc(n);
	if (!buf) return 0;
	memcpy(buf, [png bytes], n);
	*outData = buf;
	*outLen = n;
	return 1;
}

static CIImage *bbpForegroundMaskCI(CIImage *ciImg, VNImageRequestHandler *handler) {
	if (@available(macOS 14.0, *)) {
		VNGenerateForegroundInstanceMaskRequest *fgReq = [[VNGenerateForegroundInstanceMaskRequest alloc] init];
		NSError *err = nil;
		if (![handler performRequests:@[fgReq] error:&err]) {
			return nil;
		}
		VNInstanceMaskObservation *obs = [fgReq.results firstObject];
		if (!obs || [obs.allInstances count] == 0) {
			return nil;
		}
		CVPixelBufferRef pb = [obs generateMaskedImageOfInstances:obs.allInstances
		                                      fromRequestHandler:handler
		                                croppedToInstancesExtent:YES
		                                                   error:&err];
		if (!pb) {
			return nil;
		}
		CIImage *out = [CIImage imageWithCVPixelBuffer:pb];
		CVPixelBufferRelease(pb);
		return out;
	}
	return nil;
}

static CIImage *bbpDocumentSegmentCI(CIImage *ciImg, VNImageRequestHandler *handler) {
	if (@available(macOS 12.0, *)) {
		VNDetectDocumentSegmentationRequest *docReq = [[VNDetectDocumentSegmentationRequest alloc] init];
		NSError *err = nil;
		if (![handler performRequests:@[docReq] error:&err]) {
			return nil;
		}
		VNRectangleObservation *obs = [docReq.results firstObject];
		if (!obs || obs.confidence < 0.55f) {
			return nil;
		}
		CGSize sz = ciImg.extent.size;
		if (sz.width <= 0 || sz.height <= 0) return nil;

		// Ensure detected document covers meaningful portion of image.
		CGRect bb = obs.boundingBox;
		if (bb.size.width < 0.15 || bb.size.height < 0.15) {
			return nil;
		}

		CIFilter *persp = [CIFilter filterWithName:@"CIPerspectiveCorrection"];
		if (!persp) return nil;
		[persp setValue:ciImg forKey:kCIInputImageKey];
		[persp setValue:[CIVector vectorWithX:obs.topLeft.x * sz.width Y:obs.topLeft.y * sz.height] forKey:@"inputTopLeft"];
		[persp setValue:[CIVector vectorWithX:obs.topRight.x * sz.width Y:obs.topRight.y * sz.height] forKey:@"inputTopRight"];
		[persp setValue:[CIVector vectorWithX:obs.bottomRight.x * sz.width Y:obs.bottomRight.y * sz.height] forKey:@"inputBottomRight"];
		[persp setValue:[CIVector vectorWithX:obs.bottomLeft.x * sz.width Y:obs.bottomLeft.y * sz.height] forKey:@"inputBottomLeft"];
		return persp.outputImage;
	}
	return nil;
}

// mode: 1 = card (foreground mask first if tight, or document perspective + cleanup), 2 = subject
static int bbpVisionExtractPNG(const void *inBytes, size_t inLen, int mode, void **outData, size_t *outLen, char **outMethod) {
	@autoreleasepool {
		if (!inBytes || inLen == 0) return 0;
		NSData *data = [NSData dataWithBytes:inBytes length:inLen];
		CIImage *ciImg = [CIImage imageWithData:data];
		if (!ciImg) return 0;

		VNImageRequestHandler *handler = [[VNImageRequestHandler alloc] initWithCIImage:ciImg options:@{}];
		CIImage *resultCI = nil;
		const char *method = NULL;

		if (mode == 1) {
			// Try Apple Document Segmentation (deskews angled/perspective cards on complex scenes).
			CIImage *docCI = bbpDocumentSegmentCI(ciImg, handler);
			if (docCI) {
				resultCI = docCI;
				method = "Apple Vision Document";
			} else {
				CIImage *fgCI = bbpForegroundMaskCI(ciImg, handler);
				if (fgCI) {
					resultCI = fgCI;
					method = "Apple Vision Subject Mask";
				}
			}
		} else {
			CIImage *fgCI = bbpForegroundMaskCI(ciImg, handler);
			if (fgCI) {
				resultCI = fgCI;
				method = "Apple Vision Subject Mask";
			}
		}

		if (!resultCI) {
			return 0;
		}

		CIContext *ctx = [CIContext contextWithOptions:nil];
		CGImageRef cgOut = [ctx createCGImage:resultCI fromRect:resultCI.extent];
		if (!cgOut) {
			return 0;
		}
		int ok = bbpEncodeCGImageToPNG(cgOut, outData, outLen);
		CGImageRelease(cgOut);
		if (ok && method && outMethod) {
			*outMethod = strdup(method);
		}
		return ok;
	}
}
*/
import "C"

import (
	"bytes"
	"image"
	"image/png"
	"unsafe"
)

func removeBackgroundPlatform(img image.Image, mode string) (image.Image, string, error) {
	// For uniform flat studio/digital backdrops (e.g. cards or graphics on a solid color),
	// exact border-connected cutout preserves razor-sharp rounded edges and avoids Vision
	// neural halos or false perspective warps.
	_, _, _, uniformRatio := borderBackdropStats(img)
	isStrictUniform := uniformRatio >= 0.88
	isCardUniform := mode == "card" && uniformRatio >= 0.78
	if isCardUniform || isStrictUniform {
		cut := removeUniformBackground(img)
		cb := cut.Bounds()
		ib := img.Bounds()
		// Keep cutout if it meaningfully trimmed outer margin without collapsing the image.
		trimmed := cb.Dx() < int(float64(ib.Dx())*0.97) || cb.Dy() < int(float64(ib.Dy())*0.97)
		if trimmed && cb.Dx() >= ib.Dx()/5 && cb.Dy() >= ib.Dy()/5 {
			return cut, "Crisp Uniform Cutout", nil
		}
		// Already tightly cropped on uniform margin (e.g. white card icon on white).
		if mode == "card" && uniformRatio >= 0.90 {
			return img, "Clean Card Preserve", nil
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return img, "", err
	}
	inBytes := buf.Bytes()

	modeFlag := C.int(2)
	if mode == "card" {
		modeFlag = C.int(1)
	}

	var outData unsafe.Pointer
	var outLen C.size_t
	var outMethod *C.char
	defer func() {
		if outData != nil {
			C.free(outData)
		}
		if outMethod != nil {
			C.free(unsafe.Pointer(outMethod))
		}
	}()

	ok := C.bbpVisionExtractPNG(
		unsafe.Pointer(&inBytes[0]),
		C.size_t(len(inBytes)),
		modeFlag,
		&outData,
		&outLen,
		&outMethod,
	)
	if ok != 0 && outData != nil && outLen > 0 {
		pngBytes := C.GoBytes(outData, C.int(outLen))
		decoded, err := png.Decode(bytes.NewReader(pngBytes))
		if err == nil {
			method := "Apple Vision"
			if outMethod != nil {
				method = C.GoString(outMethod)
			}
			// If Vision left a uniform opaque outer margin around a card/illustration, strip and tighten it.
			if mode == "card" && (method == "Apple Vision Document" || method == "Apple Vision Subject Mask") {
				decoded = trimUniformMarginIfPresent(decoded)
			}
			return decoded, method, nil
		}
	}

	return removeUniformBackground(img), "Border cutout", nil
}

// trimUniformMarginIfPresent checks if edges still share a uniform outer margin
// (e.g. a drop shadow or tiny rim left by perspective rect) and cleans it.
func trimUniformMarginIfPresent(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 16 || h < 16 {
		return img
	}
	// Only run flood-fill if corners are opaque and visually similar to each other.
	c1 := img.At(b.Min.X, b.Min.Y)
	c2 := img.At(b.Max.X-1, b.Max.Y-1)
	r1, g1, b1, a1 := c1.RGBA()
	r2, g2, b2, a2 := c2.RGBA()
	if a1>>8 < 200 || a2>>8 < 200 {
		return img
	}
	diff := absDiff(r1>>8, r2>>8) + absDiff(g1>>8, g2>>8) + absDiff(b1>>8, b2>>8)
	if diff < 45 {
		cleaned := removeUniformBackground(img)
		cb := cleaned.Bounds()
		if cb.Dx() >= w/3 && cb.Dy() >= h/3 {
			return cleaned
		}
	}
	return img
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}
