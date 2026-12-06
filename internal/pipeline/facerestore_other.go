//go:build !darwin

package pipeline

import (
	"context"
	"fmt"
	"image"
)

func getFaceRestoreStatusPlatform() FaceRestoreStatus {
	return FaceRestoreStatus{
		Ready:     false,
		Supported: false,
	}
}

func ensureFaceRestoreReadyPlatform(_ context.Context, _ func(pct float64)) error {
	return fmt.Errorf("face restoration is only available on macOS currently")
}

func runCodeFormerPatch(_ image.Image, _ float64) (*image.RGBA, error) {
	return nil, fmt.Errorf("face restoration is only available on macOS currently")
}
