//go:build !windows

package upscayl

import "os/exec"

func hideConsoleWindow(_ *exec.Cmd) {}
