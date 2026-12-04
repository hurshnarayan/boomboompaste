//go:build !windows

package winui

import "unsafe"

func StyleFloatingWindow(_ unsafe.Pointer)                 {}
func StartDrag(_ unsafe.Pointer)                           {}
func SetAlwaysOnTop(_ unsafe.Pointer, _ bool)              {}
func Minimize(_ unsafe.Pointer)                            {}
func ResizeLogical(_ unsafe.Pointer, _ int, _ int)         {}
func PickOpenImageFile(_ unsafe.Pointer) (string, bool)    { return "", false }
func PickSaveImageFile(_ unsafe.Pointer, _, _ string) (string, bool) { return "", false }
func RevealInExplorer(_ string) error                      { return nil }
