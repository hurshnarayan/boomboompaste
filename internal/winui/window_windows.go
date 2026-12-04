//go:build windows

package winui

import (
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	gwlStyle   = ^uintptr(15) // -16
	wsCaption  = 0x00C00000
	wsThick    = 0x00040000
	wsPopup    = 0x80000000
	wsSysMenu  = 0x00080000
	wsMinimize = 0x00020000
	wsClipSib  = 0x04000000
	wsVisible  = 0x10000000

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020

	hwndTopMost   = ^uintptr(0) // -1
	hwndNoTopMost = ^uintptr(1) // -2

	wmNCLButtonDown = 0x00A1
	htCaption       = 2
	swMinimize      = 6

	dwmwaDarkMode   = 20
	dwmwaCornerPref = 33
	dwmwaBorderClr  = 34
	dwmwcpRound     = 2

	ofnFileMustExist = 0x00001000
	ofnPathMustExist = 0x00000800
	ofnOverwrite     = 0x00000002
	ofnNoChangeDir   = 0x00000008
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	dwmapi                  = syscall.NewLazyDLL("dwmapi.dll")
	comdlg32                = syscall.NewLazyDLL("comdlg32.dll")
	procGetWindowLongPtrW   = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW   = user32.NewProc("SetWindowLongPtrW")
	procSetWindowPos        = user32.NewProc("SetWindowPos")
	procReleaseCapture      = user32.NewProc("ReleaseCapture")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procShowWindow          = user32.NewProc("ShowWindow")
	procGetDpiForWindow     = user32.NewProc("GetDpiForWindow")
	procDwmSetWindowAttr    = dwmapi.NewProc("DwmSetWindowAttribute")
	procGetOpenFileNameW    = comdlg32.NewProc("GetOpenFileNameW")
	procGetSaveFileNameW    = comdlg32.NewProc("GetSaveFileNameW")
)

type openFileNameW struct {
	LStructSize       uint32
	HwndOwner         uintptr
	HInstance         uintptr
	LpstrFilter       *uint16
	LpstrCustomFilter *uint16
	NMaxCustFilter    uint32
	NFilterIndex      uint32
	LpstrFile         *uint16
	NMaxFile          uint32
	LpstrFileTitle    *uint16
	NMaxFileTitle     uint32
	LpstrInitialDir   *uint16
	LpstrTitle        *uint16
	Flags             uint32
	NFileOffset       uint16
	NFileExtension    uint16
	LpstrDefExt       *uint16
	LCustData         uintptr
	LpfnHook          uintptr
	LpTemplateName    *uint16
	PvReserved        unsafe.Pointer
	DwReserved        uint32
	FlagsEx           uint32
}

// StyleFloatingWindow strips the default Windows caption and applies Windows 11
// rounded corners, dark mode, and subtle border matching the Clicky UI theme.
func StyleFloatingWindow(hwnd unsafe.Pointer) {
	if hwnd == nil {
		return
	}
	h := uintptr(hwnd)

	style, _, _ := procGetWindowLongPtrW.Call(h, gwlStyle)
	newStyle := (style &^ (wsCaption | wsThick)) | wsPopup | wsSysMenu | wsMinimize | wsClipSib | wsVisible
	procSetWindowLongPtrW.Call(h, gwlStyle, newStyle)

	dark := uint32(1)
	procDwmSetWindowAttr.Call(h, dwmwaDarkMode, uintptr(unsafe.Pointer(&dark)), unsafe.Sizeof(dark))

	corner := uint32(dwmwcpRound)
	procDwmSetWindowAttr.Call(h, dwmwaCornerPref, uintptr(unsafe.Pointer(&corner)), unsafe.Sizeof(corner))

	// COLORREF is 0x00BBGGRR -> #373B39
	border := uint32(0x00393B37)
	procDwmSetWindowAttr.Call(h, dwmwaBorderClr, uintptr(unsafe.Pointer(&border)), unsafe.Sizeof(border))

	procSetWindowPos.Call(h, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpFrameChanged)
}

// StartDrag begins native window dragging from the custom UI header bar.
func StartDrag(hwnd unsafe.Pointer) {
	if hwnd == nil {
		return
	}
	procReleaseCapture.Call()
	procSendMessageW.Call(uintptr(hwnd), wmNCLButtonDown, htCaption, 0)
}

// SetAlwaysOnTop toggles the HWND_TOPMOST window flag.
func SetAlwaysOnTop(hwnd unsafe.Pointer, onTop bool) {
	if hwnd == nil {
		return
	}
	z := hwndNoTopMost
	if onTop {
		z = hwndTopMost
	}
	procSetWindowPos.Call(uintptr(hwnd), z, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
}

// Minimize minimizes the window to the Windows taskbar.
func Minimize(hwnd unsafe.Pointer) {
	if hwnd == nil {
		return
	}
	procShowWindow.Call(uintptr(hwnd), swMinimize)
}

// ResizeLogical resizes the window using logical CSS pixels scaled by window DPI.
func ResizeLogical(hwnd unsafe.Pointer, logicalW int, logicalH int) {
	if hwnd == nil {
		return
	}
	h := uintptr(hwnd)
	dpi := uint32(96)
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(h); d > 0 {
			dpi = uint32(d)
		}
	}
	pxW := int(uintptr(logicalW) * uintptr(dpi) / 96)
	pxH := int(uintptr(logicalH) * uintptr(dpi) / 96)
	procSetWindowPos.Call(h, 0, 0, 0, uintptr(pxW), uintptr(pxH), swpNoMove|swpNoZOrder|swpNoActivate)
}

// PickOpenImageFile shows a native Windows Open File dialog for images.
func PickOpenImageFile(hwnd unsafe.Pointer) (string, bool) {
	buf := make([]uint16, 1024)
	filter := utf16Filter("Images (*.jpg;*.jpeg;*.png;*.webp;*.bmp)", "*.jpg;*.jpeg;*.png;*.webp;*.bmp", "All Files (*.*)", "*.*")
	title, _ := syscall.UTF16PtrFromString("Select Image")

	ofn := openFileNameW{
		LStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		HwndOwner:   uintptr(hwnd),
		LpstrFilter: &filter[0],
		LpstrFile:   &buf[0],
		NMaxFile:    uint32(len(buf)),
		LpstrTitle:  title,
		Flags:       ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir,
	}
	ret, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if ret == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

// PickSaveImageFile shows a native Windows Save File dialog.
func PickSaveImageFile(hwnd unsafe.Pointer, suggestedName string, ext string) (string, bool) {
	buf := make([]uint16, 1024)
	if suggestedName != "" {
		u := utf16.Encode([]rune(suggestedName))
		copy(buf, u)
	}
	cleanExt := strings.TrimPrefix(strings.ToLower(ext), ".")
	filter := utf16Filter(strings.ToUpper(cleanExt)+" Image (*."+cleanExt+")", "*."+cleanExt, "All Files (*.*)", "*.*")
	title, _ := syscall.UTF16PtrFromString("Save Processed Image")
	defExt, _ := syscall.UTF16PtrFromString(cleanExt)

	ofn := openFileNameW{
		LStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		HwndOwner:   uintptr(hwnd),
		LpstrFilter: &filter[0],
		LpstrFile:   &buf[0],
		NMaxFile:    uint32(len(buf)),
		LpstrTitle:  title,
		LpstrDefExt: defExt,
		Flags:       ofnOverwrite | ofnPathMustExist | ofnNoChangeDir,
	}
	ret, _, _ := procGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if ret == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

// RevealInExplorer opens Windows Explorer selecting the generated file.
func RevealInExplorer(filePath string) error {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}
	cmd := exec.Command("explorer.exe", "/select,"+absPath)
	return cmd.Start()
}

func utf16Filter(pairs ...string) []uint16 {
	var out []uint16
	for _, s := range pairs {
		out = append(out, utf16.Encode([]rune(s))...)
		out = append(out, 0)
	}
	out = append(out, 0)
	return out
}
