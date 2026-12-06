//go:build !darwin

package pipeline

import "image"

func detectFacesPlatform(_ image.Image) []FaceObs {
	return nil
}
