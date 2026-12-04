//go:build windows

package clipboard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyFileAndReadImageRoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	sample := filepath.Join(tmpDir, "sample.png")
	want := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if err := os.WriteFile(sample, want, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := CopyFile(sample); err != nil {
		t.Fatalf("CopyFile failed: %v", err)
	}

	got, err := ReadImage()
	if err != nil {
		t.Fatalf("ReadImage failed: %v", err)
	}
	if got.FileName != "sample.png" {
		t.Fatalf("FileName = %q, want sample.png", got.FileName)
	}
	if len(got.Data) != len(want) {
		t.Fatalf("Data len = %d, want %d", len(got.Data), len(want))
	}
}
