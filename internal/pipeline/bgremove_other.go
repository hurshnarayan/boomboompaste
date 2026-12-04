//go:build !darwin

package pipeline

import "image"

func removeBackgroundPlatform(img image.Image, _ string) (image.Image, string, error) {
	return removeUniformBackground(img), "Border cutout", nil
}
