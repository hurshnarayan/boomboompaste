//go:build darwin

package pipeline

/*
#cgo darwin CFLAGS: -x objective-c -fobjc-arc -Wno-deprecated-declarations
#cgo darwin LDFLAGS: -framework Vision -framework CoreImage -framework AppKit

#import <AppKit/AppKit.h>
#import <CoreImage/CoreImage.h>
#import <Vision/Vision.h>
#include <stdlib.h>

typedef struct {
	double x, y, w, h;
	int hasEyes;
	double lx, ly, rx, ry;
} BBPFaceResult;

static int bbpRegionCenter(VNFaceLandmarkRegion2D *reg, CGRect bb, double *outX, double *outY) {
	if (!reg || reg.pointCount == 0) return 0;
	const CGPoint *pts = reg.normalizedPoints;
	if (!pts) return 0;
	double sx = 0, sy = 0;
	for (NSUInteger i = 0; i < reg.pointCount; i++) {
		sx += pts[i].x;
		sy += pts[i].y;
	}
	double nx = sx / (double)reg.pointCount;
	double ny = sy / (double)reg.pointCount;
	*outX = bb.origin.x + nx * bb.size.width;
	*outY = 1.0 - (bb.origin.y + ny * bb.size.height);
	return 1;
}

static int bbpVisionDetectFaces(const void *inBytes, size_t inLen, BBPFaceResult *outArr, int maxCount) {
	@autoreleasepool {
		if (!inBytes || inLen == 0 || !outArr || maxCount <= 0) return 0;
		NSData *data = [NSData dataWithBytes:inBytes length:inLen];
		CIImage *ciImg = [CIImage imageWithData:data];
		if (!ciImg) return 0;

		VNImageRequestHandler *handler = [[VNImageRequestHandler alloc] initWithCIImage:ciImg options:@{}];
		NSArray<VNFaceObservation *> *results = nil;

		if (@available(macOS 10.13, *)) {
			VNDetectFaceLandmarksRequest *lmReq = [[VNDetectFaceLandmarksRequest alloc] init];
			NSError *err = nil;
			if ([handler performRequests:@[lmReq] error:&err] && lmReq.results.count > 0) {
				results = lmReq.results;
			} else {
				VNDetectFaceRectanglesRequest *rectReq = [[VNDetectFaceRectanglesRequest alloc] init];
				if ([handler performRequests:@[rectReq] error:&err] && rectReq.results.count > 0) {
					results = rectReq.results;
				}
			}
		}
		if (!results || results.count == 0) return 0;

		int count = 0;
		for (VNFaceObservation *obs in results) {
			if (count >= maxCount) break;
			CGRect bb = obs.boundingBox;
			BBPFaceResult r;
			r.x = bb.origin.x;
			r.y = 1.0 - (bb.origin.y + bb.size.height);
			r.w = bb.size.width;
			r.h = bb.size.height;
			r.hasEyes = 0;
			r.lx = 0; r.ly = 0; r.rx = 0; r.ry = 0;
			if (obs.landmarks) {
				double lx = 0, ly = 0, rx = 0, ry = 0;
				if (bbpRegionCenter(obs.landmarks.leftEye, bb, &lx, &ly) &&
				    bbpRegionCenter(obs.landmarks.rightEye, bb, &rx, &ry)) {
					r.hasEyes = 1;
					r.lx = lx; r.ly = ly;
					r.rx = rx; r.ry = ry;
				}
			}
			outArr[count++] = r;
		}
		return count;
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

func detectFacesPlatform(img image.Image) []FaceObs {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	raw := buf.Bytes()
	if len(raw) == 0 {
		return nil
	}
	const maxFaces = 8
	var cFaces [maxFaces]C.BBPFaceResult
	n := int(C.bbpVisionDetectFaces(unsafe.Pointer(&raw[0]), C.size_t(len(raw)), &cFaces[0], C.int(maxFaces)))
	if n <= 0 {
		return nil
	}
	out := make([]FaceObs, 0, n)
	for i := 0; i < n; i++ {
		cf := cFaces[i]
		out = append(out, FaceObs{
			Box: NormRect{
				X: float64(cf.x),
				Y: float64(cf.y),
				W: float64(cf.w),
				H: float64(cf.h),
			},
			HasEyes:  cf.hasEyes != 0,
			LeftEye:  NormPoint{X: float64(cf.lx), Y: float64(cf.ly)},
			RightEye: NormPoint{X: float64(cf.rx), Y: float64(cf.ry)},
		})
	}
	return out
}
