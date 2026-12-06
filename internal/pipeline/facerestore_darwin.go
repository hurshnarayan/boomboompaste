//go:build darwin

package pipeline

/*
#cgo darwin LDFLAGS: -ldl

#include <dlfcn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "ort_inc/onnxruntime_c_api.h"

typedef const OrtApiBase *(*BBPOrtGetApiBaseFn)(void);
typedef OrtStatus *(*BBPCoreMLAppendFn)(OrtSessionOptions *options, uint32_t coreml_flags);

typedef struct {
	void *dl;
	const OrtApi *ort;
	OrtEnv *env;
	OrtSession *session;
	char modelPath[2048];
} BBPCodeFormerCtx;

static BBPCodeFormerCtx gCF = {0};

static void bbpCloseCodeFormer(void) {
	if (gCF.ort) {
		if (gCF.session) { gCF.ort->ReleaseSession(gCF.session); gCF.session = NULL; }
		if (gCF.env) { gCF.ort->ReleaseEnv(gCF.env); gCF.env = NULL; }
	}
	if (gCF.dl) { dlclose(gCF.dl); gCF.dl = NULL; }
	gCF.ort = NULL;
	gCF.modelPath[0] = '\0';
}

static int bbpEnsureCodeFormerLoaded(const char *libPath, const char *modelPath, char *errBuf, size_t errCap) {
	if (gCF.session && strcmp(gCF.modelPath, modelPath) == 0) {
		return 1;
	}
	bbpCloseCodeFormer();

	void *dl = dlopen(libPath, RTLD_LAZY | RTLD_LOCAL);
	if (!dl) {
		snprintf(errBuf, errCap, "dlopen %s: %s", libPath, dlerror() ?: "failed");
		return 0;
	}
	BBPOrtGetApiBaseFn getBase = (BBPOrtGetApiBaseFn)dlsym(dl, "OrtGetApiBase");
	if (!getBase) {
		snprintf(errBuf, errCap, "OrtGetApiBase symbol missing");
		dlclose(dl);
		return 0;
	}
	const OrtApiBase *base = getBase();
	const OrtApi *ort = NULL;
	// Try API versions from 20 down to 18 for broad ORT dylib compatibility;
	// if that fails, try header ORT_API_VERSION.
	for (uint32_t v = 20; v >= 18; v--) {
		ort = base->GetApi(v);
		if (ort) break;
	}
	if (!ort) {
		ort = base->GetApi(ORT_API_VERSION);
	}
	if (!ort) {
		snprintf(errBuf, errCap, "incompatible onnxruntime API version");
		dlclose(dl);
		return 0;
	}

	OrtEnv *env = NULL;
	OrtStatus *st = ort->CreateEnv(ORT_LOGGING_LEVEL_ERROR, "boomboompaste", &env);
	if (st) {
		snprintf(errBuf, errCap, "CreateEnv: %s", ort->GetErrorMessage(st));
		ort->ReleaseStatus(st);
		dlclose(dl);
		return 0;
	}

	OrtSessionOptions *opts = NULL;
	st = ort->CreateSessionOptions(&opts);
	if (st) {
		snprintf(errBuf, errCap, "CreateSessionOptions: %s", ort->GetErrorMessage(st));
		ort->ReleaseStatus(st);
		ort->ReleaseEnv(env);
		dlclose(dl);
		return 0;
	}

	BBPCoreMLAppendFn appendCoreML = (BBPCoreMLAppendFn)dlsym(dl, "OrtSessionOptionsAppendExecutionProvider_CoreML");
	if (appendCoreML) {
		OrtStatus *cst = appendCoreML(opts, 0);
		if (cst) ort->ReleaseStatus(cst);
	}

	OrtSession *sess = NULL;
	st = ort->CreateSession(env, modelPath, opts, &sess);
	ort->ReleaseSessionOptions(opts);
	if (st) {
		snprintf(errBuf, errCap, "CreateSession: %s", ort->GetErrorMessage(st));
		ort->ReleaseStatus(st);
		ort->ReleaseEnv(env);
		dlclose(dl);
		return 0;
	}

	gCF.dl = dl;
	gCF.ort = ort;
	gCF.env = env;
	gCF.session = sess;
	snprintf(gCF.modelPath, sizeof(gCF.modelPath), "%s", modelPath);
	return 1;
}

static int bbpRunCodeFormer512(const char *libPath, const char *modelPath, const float *inData, float *outData, double weight, char *errBuf, size_t errCap) {
	if (!bbpEnsureCodeFormerLoaded(libPath, modelPath, errBuf, errCap)) {
		return 0;
	}
	const OrtApi *ort = gCF.ort;
	OrtMemoryInfo *mem = NULL;
	OrtStatus *st = ort->CreateCpuMemoryInfo(OrtArenaAllocator, OrtMemTypeDefault, &mem);
	if (st) {
		snprintf(errBuf, errCap, "CreateCpuMemoryInfo: %s", ort->GetErrorMessage(st));
		ort->ReleaseStatus(st);
		return 0;
	}

	const size_t nFloats = 3 * 512 * 512;
	int64_t dims[4] = {1, 3, 512, 512};
	OrtValue *inTensor = NULL;
	st = ort->CreateTensorWithDataAsOrtValue(mem, (void *)inData, nFloats * sizeof(float), dims, 4, ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT, &inTensor);
	if (st) {
		snprintf(errBuf, errCap, "CreateTensor(in): %s", ort->GetErrorMessage(st));
		ort->ReleaseStatus(st);
		ort->ReleaseMemoryInfo(mem);
		return 0;
	}

	double wVal = weight;
	OrtValue *wTensor = NULL;
	st = ort->CreateTensorWithDataAsOrtValue(mem, &wVal, sizeof(double), NULL, 0, ONNX_TENSOR_ELEMENT_DATA_TYPE_DOUBLE, &wTensor);
	if (st) {
		snprintf(errBuf, errCap, "CreateTensor(weight): %s", ort->GetErrorMessage(st));
		ort->ReleaseStatus(st);
		ort->ReleaseValue(inTensor);
		ort->ReleaseMemoryInfo(mem);
		return 0;
	}

	const char *inNames[2] = {"input", "weight"};
	const char *outNames[1] = {"output"};
	const OrtValue *inputs[2] = {inTensor, wTensor};
	OrtValue *outTensor = NULL;

	st = ort->Run(gCF.session, NULL, inNames, inputs, 2, outNames, 1, &outTensor);
	ort->ReleaseValue(wTensor);
	ort->ReleaseValue(inTensor);
	ort->ReleaseMemoryInfo(mem);

	if (st) {
		snprintf(errBuf, errCap, "Run: %s", ort->GetErrorMessage(st));
		ort->ReleaseStatus(st);
		return 0;
	}

	float *ptr = NULL;
	st = ort->GetTensorMutableData(outTensor, (void **)&ptr);
	if (st || !ptr) {
		snprintf(errBuf, errCap, "GetTensorMutableData: %s", st ? ort->GetErrorMessage(st) : "null");
		if (st) ort->ReleaseStatus(st);
		ort->ReleaseValue(outTensor);
		return 0;
	}
	memcpy(outData, ptr, nFloats * sizeof(float));
	ort->ReleaseValue(outTensor);
	return 1;
}
*/
import "C"

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	xdraw "golang.org/x/image/draw"
)

var cfMu sync.Mutex

func findONNXRuntimeDylib() string {
	candidates := []string{
		filepath.Join(faceRuntimeBaseDir(), "lib", "libonnxruntime.dylib"),
		"/opt/homebrew/opt/onnxruntime/lib/libonnxruntime.dylib",
		"/usr/local/opt/onnxruntime/lib/libonnxruntime.dylib",
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "libonnxruntime.dylib"))
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() && info.Size() > 100*1024 {
			return p
		}
	}
	return ""
}

func getFaceRestoreStatusPlatform() FaceRestoreStatus {
	modelPath := codeformerModelPath()
	libPath := findONNXRuntimeDylib()
	modelOK := false
	if info, err := os.Stat(modelPath); err == nil && info.Size() > 50*1024*1024 {
		modelOK = true
	}
	return FaceRestoreStatus{
		Ready:      modelOK && libPath != "",
		Supported:  true,
		ModelPath:  modelPath,
		RuntimeLib: libPath,
	}
}

func ensureFaceRestoreReadyPlatform(ctx context.Context, onProgress func(pct float64)) error {
	if findONNXRuntimeDylib() == "" {
		dstLib := filepath.Join(faceRuntimeBaseDir(), "lib", "libonnxruntime.dylib")
		if err := downloadONNXRuntimeDylibMac(ctx, dstLib); err != nil {
			return fmt.Errorf("download ONNX Runtime: %w", err)
		}
	}
	modelPath := codeformerModelPath()
	if info, err := os.Stat(modelPath); err != nil || info.Size() < 50*1024*1024 {
		if err := downloadFileAtomic(ctx, codeformerModelURL, modelPath, onProgress); err != nil {
			return fmt.Errorf("download CodeFormer model: %w", err)
		}
	}
	return nil
}

func runCodeFormerPatch(patch image.Image, weight float64) (*image.RGBA, error) {
	status := getFaceRestoreStatusPlatform()
	if !status.Ready {
		return nil, fmt.Errorf("CodeFormer not installed yet")
	}

	const size = 512
	sq := image.NewRGBA(image.Rect(0, 0, size, size))
	xdraw.CatmullRom.Scale(sq, sq.Bounds(), patch, patch.Bounds(), xdraw.Src, nil)

	const plane = size * size
	inBuf := make([]float32, 3*plane)
	outBuf := make([]float32, 3*plane)

	for y := 0; y < size; y++ {
		off := y * sq.Stride
		row := y * size
		for x := 0; x < size; x++ {
			pix := sq.Pix[off+x*4:]
			idx := row + x
			inBuf[idx] = float32(pix[0])/127.5 - 1.0
			inBuf[plane+idx] = float32(pix[1])/127.5 - 1.0
			inBuf[2*plane+idx] = float32(pix[2])/127.5 - 1.0
		}
	}

	cLib := C.CString(status.RuntimeLib)
	cModel := C.CString(status.ModelPath)
	defer C.free(unsafe.Pointer(cLib))
	defer C.free(unsafe.Pointer(cModel))

	var errBuf [512]C.char

	cfMu.Lock()
	ok := C.bbpRunCodeFormer512(
		cLib,
		cModel,
		(*C.float)(unsafe.Pointer(&inBuf[0])),
		(*C.float)(unsafe.Pointer(&outBuf[0])),
		C.double(weight),
		&errBuf[0],
		C.size_t(len(errBuf)),
	)
	cfMu.Unlock()

	if ok == 0 {
		return nil, fmt.Errorf("codeformer inference: %s", C.GoString(&errBuf[0]))
	}

	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	clamp8 := func(v float32) uint8 {
		n := math.Round((float64(v)*0.5 + 0.5) * 255.0)
		if n < 0 {
			return 0
		}
		if n > 255 {
			return 255
		}
		return uint8(n)
	}
	for y := 0; y < size; y++ {
		row := y * size
		for x := 0; x < size; x++ {
			idx := row + x
			dst.SetRGBA(x, y, color.RGBA{
				R: clamp8(outBuf[idx]),
				G: clamp8(outBuf[plane+idx]),
				B: clamp8(outBuf[2*plane+idx]),
				A: 255,
			})
		}
	}
	return dst, nil
}
