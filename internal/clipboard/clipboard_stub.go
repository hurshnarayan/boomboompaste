//go:build !windows && !darwin

package clipboard

import "fmt"

// ClipboardImage holds raw image bytes read from the system clipboard.
type ClipboardImage struct {
	FileName string
	Data     []byte
}

// CopyFile is a no-op stub on non-Windows platforms.
func CopyFile(_ string) error {
	return fmt.Errorf("windows clipboard unavailable on this platform")
}

// ReadImage is a no-op stub on non-Windows platforms.
func ReadImage() (ClipboardImage, error) {
	return ClipboardImage{}, fmt.Errorf("windows clipboard unavailable on this platform")
}
