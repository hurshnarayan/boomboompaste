//go:build darwin

package winui

/*
#cgo darwin CFLAGS: -x objective-c -fobjc-arc -Wno-deprecated-declarations
#cgo darwin LDFLAGS: -framework Cocoa -framework WebKit -framework Carbon -framework UniformTypeIdentifiers -framework QuartzCore

#include <stdlib.h>
#include "window_darwin.h"

extern void goBBPInvoke(uint64_t id, char *name, char *argsJSON, void *ctx);
extern void goBBPDispatch(uint64_t fnID);
extern void goBBPStateChange(int expanded);
extern void goBBPHotkey(void);
*/
import "C"

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"sync"
	"unsafe"
)

type InvokeFunc func(id uint64, name string, argsJSON string)

var (
	invokeMu   sync.RWMutex
	invokeSink InvokeFunc

	dispatchMu   sync.Mutex
	dispatchNext uint64
	dispatchMap  = make(map[uint64]func())

	activeNotchMu sync.RWMutex
	activeNotch   *NotchController
)

//export goBBPInvoke
func goBBPInvoke(id C.uint64_t, name *C.char, argsJSON *C.char, _ unsafe.Pointer) {
	invokeMu.RLock()
	fn := invokeSink
	invokeMu.RUnlock()
	if fn == nil {
		return
	}
	goName := C.GoString(name)
	goArgs := C.GoString(argsJSON)
	go fn(uint64(id), goName, goArgs)
}

//export goBBPDispatch
func goBBPDispatch(fnID C.uint64_t) {
	dispatchMu.Lock()
	fn := dispatchMap[uint64(fnID)]
	delete(dispatchMap, uint64(fnID))
	dispatchMu.Unlock()
	if fn != nil {
		fn()
	}
}

//export goBBPStateChange
func goBBPStateChange(expanded C.int) {
	activeNotchMu.RLock()
	nc := activeNotch
	activeNotchMu.RUnlock()
	if nc != nil && nc.onStateChange != nil {
		nc.onStateChange(expanded != 0)
	}
}

//export goBBPHotkey
func goBBPHotkey() {
	activeNotchMu.RLock()
	nc := activeNotch
	activeNotchMu.RUnlock()
	if nc != nil && nc.OnPasteHotkey != nil {
		nc.OnPasteHotkey()
	}
}

// WebViewWindow hosts Sizzie's macOS WKWebView transparent notch canvas.
type WebViewWindow struct {
	ptr unsafe.Pointer
}

// NewNotchWebView creates the transparent frameless top-center notch canvas.
func NewNotchWebView(title string, canvasW int, canvasH int, onInvoke InvokeFunc) *WebViewWindow {
	invokeMu.Lock()
	invokeSink = onInvoke
	invokeMu.Unlock()

	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))

	ptr := C.bbpCreateNotchWindow(
		cTitle,
		C.int(canvasW),
		C.int(canvasH),
		(*[0]byte)(C.goBBPInvoke),
		nil,
		(*[0]byte)(C.goBBPDispatch),
		(*[0]byte)(C.goBBPStateChange),
		(*[0]byte)(C.goBBPHotkey),
	)
	return &WebViewWindow{ptr: ptr}
}

func (w *WebViewWindow) HWND() unsafe.Pointer { return w.ptr }
func (w *WebViewWindow) Terminate()           { C.bbpTerminateApp() }

func (w *WebViewWindow) Dispatch(fn func()) {
	if fn == nil {
		return
	}
	dispatchMu.Lock()
	dispatchNext++
	id := dispatchNext
	dispatchMap[id] = fn
	dispatchMu.Unlock()
	C.bbpDispatchMain(C.uint64_t(id))
}

func (w *WebViewWindow) Navigate(url string) {
	cURL := C.CString(url)
	defer C.free(unsafe.Pointer(cURL))
	C.bbpNavigate(w.ptr, cURL)
}

func (w *WebViewWindow) Eval(js string) {
	cJS := C.CString(js)
	defer C.free(unsafe.Pointer(cJS))
	C.bbpEval(w.ptr, cJS)
}

func (w *WebViewWindow) Run() {
	C.bbpRunApp(w.ptr)
}

// NotchController mirrors the Windows top-edge hover controller on macOS.
type NotchController struct {
	ptr           unsafe.Pointer
	onStateChange func(expanded bool)
	OnPasteHotkey func()
}

func NewNotchController(hwnd unsafe.Pointer, _ int, _ int, _ func(func()), onStateChange func(bool)) *NotchController {
	nc := &NotchController{
		ptr:           hwnd,
		onStateChange: onStateChange,
	}
	activeNotchMu.Lock()
	activeNotch = nc
	activeNotchMu.Unlock()
	return nc
}

func (nc *NotchController) Start() { C.bbpNotchStart(nc.ptr) }
func (nc *NotchController) Stop()  { C.bbpNotchStop(nc.ptr) }
func (nc *NotchController) SetCardDimensions(w int, h int) {
	C.bbpNotchSetCardDimensions(nc.ptr, C.int(w), C.int(h))
}
func (nc *NotchController) SetPeekDimensions(w int, h int) {
	C.bbpNotchSetPeekDimensions(nc.ptr, C.int(w), C.int(h))
}
func (nc *NotchController) SetPinned(pinned bool) {
	v := 0
	if pinned {
		v = 1
	}
	C.bbpNotchSetPinned(nc.ptr, C.int(v))
}
func (nc *NotchController) SetLocked(locked bool) {
	v := 0
	if locked {
		v = 1
	}
	C.bbpNotchSetLocked(nc.ptr, C.int(v))
}
func (nc *NotchController) SetExpanded(open bool) {
	v := 0
	if open {
		v = 1
	}
	C.bbpNotchSetExpanded(nc.ptr, C.int(v))
}
func (nc *NotchController) SuppressHoverUntilExit() {
	C.bbpNotchSuppressHoverUntilExit(nc.ptr)
}
func (nc *NotchController) SetOverlayInteractive(active bool) {
	v := 0
	if active {
		v = 1
	}
	C.bbpNotchSetOverlayInteractive(nc.ptr, C.int(v))
}
func (nc *NotchController) SetArcZone(wingW int, wingH int) {
	C.bbpNotchSetArcZone(nc.ptr, C.int(wingW), C.int(wingH))
}

func StyleNotchCanvas(_ unsafe.Pointer, _ int, _ int) {}
func StartDrag(hwnd unsafe.Pointer)                   { C.bbpStartDrag(hwnd) }
func Minimize(hwnd unsafe.Pointer)                    { C.bbpMinimizeWindow(hwnd) }

func PickOpenImageFile(hwnd unsafe.Pointer) (string, bool) {
	cPath := C.bbpPickOpenImageFile(hwnd)
	if cPath == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(cPath))
	return C.GoString(cPath), true
}

func PickOpenImageFiles(hwnd unsafe.Pointer) ([]string, bool) {
	cJSON := C.bbpPickOpenImageFiles(hwnd)
	if cJSON == nil {
		return nil, false
	}
	defer C.free(unsafe.Pointer(cJSON))
	var paths []string
	if err := json.Unmarshal([]byte(C.GoString(cJSON)), &paths); err != nil || len(paths) == 0 {
		return nil, false
	}
	return paths, true
}

func PickOutputFolder(hwnd unsafe.Pointer) (string, bool) {
	cPath := C.bbpPickOutputFolder(hwnd)
	if cPath == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(cPath))
	return C.GoString(cPath), true
}

func PickSaveImageFile(hwnd unsafe.Pointer, suggestedName string, ext string) (string, bool) {
	cName := C.CString(suggestedName)
	cExt := C.CString(ext)
	defer C.free(unsafe.Pointer(cName))
	defer C.free(unsafe.Pointer(cExt))

	cPath := C.bbpPickSaveImageFile(hwnd, cName, cExt)
	if cPath == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(cPath))
	return C.GoString(cPath), true
}

func PickSavePDFFile(hwnd unsafe.Pointer, suggestedName string) (string, bool) {
	cName := C.CString(suggestedName)
	defer C.free(unsafe.Pointer(cName))

	cPath := C.bbpPickSavePDFFile(hwnd, cName)
	if cPath == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(cPath))
	return C.GoString(cPath), true
}

func RevealInExplorer(filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}
	return exec.Command("open", "-R", absPath).Start()
}
