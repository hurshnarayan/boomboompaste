//go:build windows

package clipboard

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	cfDIB      = 8
	cfHDROP    = 15
	gmemMove   = 0x0002
	gmemZero   = 0x0040
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	shell32              = syscall.NewLazyDLL("shell32.dll")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")
	procGetClipboardData = user32.NewProc("GetClipboardData")
	procIsClipboardAvail = user32.NewProc("IsClipboardFormatAvailable")
	procGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procGlobalSize       = kernel32.NewProc("GlobalSize")
	procGlobalFree       = kernel32.NewProc("GlobalFree")
	procRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
	procDragQueryFileW   = shell32.NewProc("DragQueryFileW")
)

// ClipboardImage holds raw image bytes read from the Windows clipboard.
type ClipboardImage struct {
	FileName string
	Data     []byte
}

// CopyFile puts a file path onto the Windows clipboard as CF_HDROP
// so Ctrl+V pastes the exact processed file into portals and Explorer.
func CopyFile(filePath string) error {
	// OpenClipboard/CloseClipboard must run on the same OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}

	utf16Path := utf16.Encode([]rune(absPath))
	const headerSize = 20 // sizeof(DROPFILES)
	totalBytes := headerSize + (len(utf16Path)+2)*2
	payload := make([]byte, totalBytes)
	binary.LittleEndian.PutUint32(payload[0:4], headerSize) // pFiles
	binary.LittleEndian.PutUint32(payload[16:20], 1)         // fWide = TRUE
	for i, ch := range utf16Path {
		binary.LittleEndian.PutUint16(payload[headerSize+i*2:headerSize+i*2+2], ch)
	}

	hMem, _, err := procGlobalAlloc.Call(gmemMove|gmemZero, uintptr(totalBytes))
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed: %w", err)
	}

	ptr, _, err := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed: %w", err)
	}
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&payload[0])), uintptr(len(payload)))
	procGlobalUnlock.Call(hMem)

	if ok, _, err := procOpenClipboard.Call(0); ok == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("OpenClipboard failed: %w", err)
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()
	ret, _, err := procSetClipboardData.Call(cfHDROP, hMem)
	if ret == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData failed: %w", err)
	}
	return nil
}

// ReadImage reads either a copied image file (CF_HDROP) or a screenshot bitmap (CF_DIB)
// from the Windows clipboard.
func ReadImage() (ClipboardImage, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if ok, _, _ := procOpenClipboard.Call(0); ok == 0 {
		return ClipboardImage{}, fmt.Errorf("could not open clipboard")
	}
	defer procCloseClipboard.Call()

	if avail, _, _ := procIsClipboardAvail.Call(cfHDROP); avail != 0 {
		hDrop, _, _ := procGetClipboardData.Call(cfHDROP)
		if hDrop != 0 {
			if path := firstDroppedFile(hDrop); path != "" && isImageExt(path) {
				data, err := os.ReadFile(path)
				if err == nil {
					return ClipboardImage{
						FileName: filepath.Base(path),
						Data:     data,
					}, nil
				}
			}
		}
	}

	if avail, _, _ := procIsClipboardAvail.Call(cfDIB); avail != 0 {
		hMem, _, _ := procGetClipboardData.Call(cfDIB)
		if hMem != 0 {
			bmpBytes, err := dibHandleToBMP(hMem)
			if err == nil {
				return ClipboardImage{
					FileName: "clipboard_capture.bmp",
					Data:     bmpBytes,
				}, nil
			}
		}
	}

	return ClipboardImage{}, fmt.Errorf("no image found in clipboard")
}

func firstDroppedFile(hDrop uintptr) string {
	length, _, _ := procDragQueryFileW.Call(hDrop, 0, 0, 0)
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	procDragQueryFileW.Call(hDrop, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func dibHandleToBMP(hMem uintptr) ([]byte, error) {
	size, _, _ := procGlobalSize.Call(hMem)
	if size < 40 {
		return nil, fmt.Errorf("invalid DIB clipboard size")
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return nil, fmt.Errorf("GlobalLock DIB failed")
	}
	defer procGlobalUnlock.Call(hMem)

	dib := make([]byte, size)
	procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&dib[0])), ptr, size)
	headerSize := binary.LittleEndian.Uint32(dib[0:4])
	bpp := binary.LittleEndian.Uint16(dib[14:16])
	clrUsed := binary.LittleEndian.Uint32(dib[32:36])

	paletteBytes := uint32(0)
	if bpp <= 8 {
		if clrUsed == 0 {
			clrUsed = 1 << bpp
		}
		paletteBytes = clrUsed * 4
	}
	pixelOffset := 14 + headerSize + paletteBytes

	var out bytes.Buffer
	out.Grow(14 + len(dib))
	out.WriteString("BM")
	_ = binary.Write(&out, binary.LittleEndian, uint32(14+len(dib)))
	_ = binary.Write(&out, binary.LittleEndian, uint32(0))
	_ = binary.Write(&out, binary.LittleEndian, pixelOffset)
	out.Write(dib)
	return out.Bytes(), nil
}

func isImageExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".bmp", ".gif":
		return true
	default:
		return false
	}
}
