//go:build windows

package winui

import (
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const (
	gwlStyle   = ^uintptr(15) // -16
	gwlExStyle = ^uintptr(19) // -20

	wsCaption  = 0x00C00000
	wsThick    = 0x00040000
	wsPopup    = 0x80000000
	wsSysMenu  = 0x00080000
	wsMinimize = 0x00020000
	wsClipSib  = 0x04000000
	wsVisible  = 0x10000000

	wsExToolWindow  = 0x00000080
	wsExAppWindow   = 0x00040000
	wsExTopMost     = 0x00000008
	wsExTransparent = 0x00000020
	wsExLayered     = 0x00080000

	lwaColorKey = 0x00000001

	// transparentKeyColorRef is the near-black color the host window erases its
	// background with. The layered window keys it out (fully transparent and
	// click-through), and WebView2 renders with a transparent background above
	// it, so everything outside the notch card shows the desktop.
	transparentKeyColorRef = 0x00010001 // COLORREF 0x00BBGGRR = RGB(1, 0, 1)

	gclpHbrBackground = ^uintptr(9) // -10
	rdwInvalidate     = 0x0001
	rdwErase          = 0x0004
	rdwAllChildren    = 0x0080
	rdwUpdateNow      = 0x0100

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020

	hwndTopMost = ^uintptr(0) // -1

	wmNCLButtonDown = 0x00A1
	htCaption       = 2
	swMinimize      = 6

	spiGetWorkArea = 0x0030

	dwmwaNcRenderingPolicy = 2
	dwmncrpDisabled        = 1
	dwmwaDarkMode          = 20
	dwmwaCornerPref        = 33
	dwmwaBackdropType      = 38
	dwmwcpDoNotRound       = 1
	dwmsbtNone             = 1

	ofnFileMustExist = 0x00001000
	ofnPathMustExist = 0x00000800
	ofnOverwrite     = 0x00000002
	ofnNoChangeDir   = 0x00000008
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	gdi32                   = syscall.NewLazyDLL("gdi32.dll")
	dwmapi                  = syscall.NewLazyDLL("dwmapi.dll")
	comdlg32                = syscall.NewLazyDLL("comdlg32.dll")
	procGetWindowLongPtrW   = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW   = user32.NewProc("SetWindowLongPtrW")
	procSetLayeredAttr      = user32.NewProc("SetLayeredWindowAttributes")
	procSetWindowPos        = user32.NewProc("SetWindowPos")
	procSetClassLongPtrW    = user32.NewProc("SetClassLongPtrW")
	procRedrawWindow        = user32.NewProc("RedrawWindow")
	procCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procReleaseCapture      = user32.NewProc("ReleaseCapture")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procShowWindow          = user32.NewProc("ShowWindow")
	procGetDpiForWindow     = user32.NewProc("GetDpiForWindow")
	procSystemParametersW   = user32.NewProc("SystemParametersInfoW")
	procDwmSetWindowAttr    = dwmapi.NewProc("DwmSetWindowAttribute")
	procDwmExtendFrame      = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	procGetOpenFileNameW    = comdlg32.NewProc("GetOpenFileNameW")
	procGetSaveFileNameW    = comdlg32.NewProc("GetSaveFileNameW")
)

type margins struct {
	Left   int32
	Right  int32
	Top    int32
	Bottom int32
}

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type point struct {
	X int32
	Y int32
}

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

// NotchController manages top-edge hover detection and click-through toggling.
type NotchController struct {
	mu            sync.Mutex
	hwnd          uintptr
	canvasW       int
	canvasH       int
	notchW        int
	notchH        int
	cardW         int
	cardH         int
	topOffset     int
	expanded      bool
	pinned        bool
	locked        bool
	clickThrough  bool
	onStateChange func(expanded bool)
	dispatch      func(func())
	stopCh        chan struct{}
}

// NewNotchController creates a controller for a top-edge floating notch HUD.
func NewNotchController(hwnd unsafe.Pointer, canvasW int, canvasH int, dispatch func(func()), onStateChange func(bool)) *NotchController {
	return &NotchController{
		hwnd:          uintptr(hwnd),
		canvasW:       canvasW,
		canvasH:       canvasH,
		notchW:        96,
		notchH:        10,
		cardW:         480,
		cardH:         154,
		topOffset:     8,
		clickThrough:  true,
		dispatch:      dispatch,
		onStateChange: onStateChange,
		stopCh:        make(chan struct{}),
	}
}

// StyleNotchCanvas configures a frameless transparent topmost canvas with zero DWM shadow.
func StyleNotchCanvas(hwnd unsafe.Pointer, canvasW int, canvasH int) {
	if hwnd == nil {
		return
	}
	h := uintptr(hwnd)

	style, _, _ := procGetWindowLongPtrW.Call(h, gwlStyle)
	newStyle := (style &^ (wsCaption | wsThick)) | wsPopup | wsSysMenu | wsMinimize | wsClipSib | wsVisible
	procSetWindowLongPtrW.Call(h, gwlStyle, newStyle)

	exStyle, _, _ := procGetWindowLongPtrW.Call(h, gwlExStyle)
	newEx := (exStyle &^ wsExAppWindow) | wsExToolWindow | wsExTopMost | wsExLayered | wsExTransparent
	procSetWindowLongPtrW.Call(h, gwlExStyle, newEx)
	// go-webview2 registers its window class without a background brush, which
	// leaves the layered surface white. Erase with the key color instead.
	brush, _, _ := procCreateSolidBrush.Call(transparentKeyColorRef)
	procSetClassLongPtrW.Call(h, gclpHbrBackground, brush)
	procSetLayeredAttr.Call(h, transparentKeyColorRef, 0, lwaColorKey)

	// Disable DWM window shadow & rounded frame so there is no rectangular shadow halo.
	ncDisabled := uint32(dwmncrpDisabled)
	procDwmSetWindowAttr.Call(h, dwmwaNcRenderingPolicy, uintptr(unsafe.Pointer(&ncDisabled)), unsafe.Sizeof(ncDisabled))

	noRound := uint32(dwmwcpDoNotRound)
	procDwmSetWindowAttr.Call(h, dwmwaCornerPref, uintptr(unsafe.Pointer(&noRound)), unsafe.Sizeof(noRound))

	noBackdrop := uint32(dwmsbtNone)
	procDwmSetWindowAttr.Call(h, dwmwaBackdropType, uintptr(unsafe.Pointer(&noBackdrop)), unsafe.Sizeof(noBackdrop))

	dark := uint32(1)
	procDwmSetWindowAttr.Call(h, dwmwaDarkMode, uintptr(unsafe.Pointer(&dark)), unsafe.Sizeof(dark))

	m := margins{Left: -1, Right: -1, Top: -1, Bottom: -1}
	procDwmExtendFrame.Call(h, uintptr(unsafe.Pointer(&m)))

	dpi := windowDPI(h)
	pxW := int(uintptr(canvasW) * uintptr(dpi) / 96)
	pxH := int(uintptr(canvasH) * uintptr(dpi) / 96)

	var wa rect
	procSystemParametersW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	workW := int(wa.Right - wa.Left)
	x := int(wa.Left) + (workW-pxW)/2
	y := 0
	if workW <= pxW {
		x = int(wa.Left)
	}

	procSetWindowPos.Call(h, hwndTopMost, uintptr(x), uintptr(y), uintptr(pxW), uintptr(pxH), swpFrameChanged|swpNoActivate)
	procRedrawWindow.Call(h, 0, 0, rdwInvalidate|rdwErase|rdwAllChildren|rdwUpdateNow)
}

// Start begins 60Hz cursor hit-testing so hovering the top edge expands the HUD
// and moving outside restores click-through immediately.
func (nc *NotchController) Start() {
	nc.setClickThrough(true)
	go nc.pollLoop()
}

// Stop terminates cursor polling.
func (nc *NotchController) Stop() {
	select {
	case <-nc.stopCh:
	default:
		close(nc.stopCh)
	}
}

// SetCardDimensions updates the logical size of the expanded card for accurate hit-testing.
func (nc *NotchController) SetCardDimensions(cardW int, cardH int) {
	nc.mu.Lock()
	nc.cardW = cardW
	nc.cardH = cardH
	nc.mu.Unlock()
}

// SetPinned pins or unpins the expanded HUD.
func (nc *NotchController) SetPinned(pinned bool) {
	nc.mu.Lock()
	nc.pinned = pinned
	nc.mu.Unlock()
	if pinned {
		nc.SetExpanded(true)
	}
}

// SetLocked prevents hover-out collapse while typing, processing, or choosing files.
func (nc *NotchController) SetLocked(locked bool) {
	nc.mu.Lock()
	nc.locked = locked
	nc.mu.Unlock()
	if locked {
		nc.SetExpanded(true)
	}
}

// SetExpanded explicitly expands or collapses the notch.
func (nc *NotchController) SetExpanded(open bool) {
	nc.mu.Lock()
	if nc.expanded == open {
		nc.mu.Unlock()
		return
	}
	nc.expanded = open
	nc.mu.Unlock()

	nc.dispatch(func() {
		nc.setClickThrough(!open)
		if nc.onStateChange != nil {
			nc.onStateChange(open)
		}
	})
}

func (nc *NotchController) setClickThrough(passThrough bool) {
	nc.mu.Lock()
	if nc.clickThrough == passThrough {
		nc.mu.Unlock()
		return
	}
	nc.clickThrough = passThrough
	nc.mu.Unlock()

	exStyle, _, _ := procGetWindowLongPtrW.Call(nc.hwnd, gwlExStyle)
	var newEx uintptr
	if passThrough {
		newEx = exStyle | wsExTransparent
	} else {
		newEx = exStyle &^ wsExTransparent
	}
	procSetWindowLongPtrW.Call(nc.hwnd, gwlExStyle, newEx)
}

func (nc *NotchController) pollLoop() {
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	var leaveSince time.Time
	for {
		select {
		case <-nc.stopCh:
			return
		case <-ticker.C:
			var wr rect
			ok, _, _ := procGetWindowRect.Call(nc.hwnd, uintptr(unsafe.Pointer(&wr)))
			if ok == 0 {
				continue
			}
			var pt point
			if okPt, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); okPt == 0 {
				continue
			}

			dpi := windowDPI(nc.hwnd)
			nc.mu.Lock()
			exp := nc.expanded
			pinned := nc.pinned
			locked := nc.locked
			notchW := int32(uintptr(nc.notchW) * uintptr(dpi) / 96)
			notchH := int32(uintptr(nc.notchH) * uintptr(dpi) / 96)
			cardW := int32(uintptr(nc.cardW) * uintptr(dpi) / 96)
			cardH := int32(uintptr(nc.cardH) * uintptr(dpi) / 96)
			topOff := int32(uintptr(nc.topOffset) * uintptr(dpi) / 96)
			nc.mu.Unlock()

			centerX := (wr.Left + wr.Right) / 2
			inNotch := pt.X >= centerX-notchW/2-12 && pt.X <= centerX+notchW/2+12 &&
				pt.Y >= wr.Top && pt.Y <= wr.Top+notchH+6
			inCard := pt.X >= centerX-cardW/2 && pt.X <= centerX+cardW/2 &&
				pt.Y >= wr.Top && pt.Y <= wr.Top+topOff+cardH

			if !exp {
				leaveSince = time.Time{}
				if inNotch {
					nc.SetExpanded(true)
				}
			} else {
				// Dynamically allow clicking outside the visible card even while open,
				// and restore interactive events as soon as the cursor moves back onto the card.
				nc.dispatch(func() {
					nc.setClickThrough(!inCard)
				})
				if inCard || pinned || locked {
					leaveSince = time.Time{}
				} else {
					if leaveSince.IsZero() {
						leaveSince = time.Now()
					} else if time.Since(leaveSince) >= 120*time.Millisecond {
						leaveSince = time.Time{}
						nc.SetExpanded(false)
					}
				}
			}
		}
	}
}

func windowDPI(h uintptr) uint32 {
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(h); d > 0 {
			return uint32(d)
		}
	}
	return 96
}

// StartDrag begins native window dragging from the HUD surface.
func StartDrag(hwnd unsafe.Pointer) {
	if hwnd == nil {
		return
	}
	procReleaseCapture.Call()
	procSendMessageW.Call(uintptr(hwnd), wmNCLButtonDown, htCaption, 0)
}

// Minimize minimizes the window to the Windows taskbar.
func Minimize(hwnd unsafe.Pointer) {
	if hwnd == nil {
		return
	}
	procShowWindow.Call(uintptr(hwnd), swMinimize)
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
