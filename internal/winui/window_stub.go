//go:build !windows && !darwin

package winui

import (
	"unsafe"
)

type NotchController struct{}

func NewNotchController(_ unsafe.Pointer, _ int, _ int, _ func(func()), _ func(bool)) *NotchController {
	return &NotchController{}
}
func (nc *NotchController) Start()                         {}
func (nc *NotchController) Stop()                          {}
func (nc *NotchController) SetCardDimensions(_ int, _ int) {}
func (nc *NotchController) SetPeekDimensions(_ int, _ int) {}
func (nc *NotchController) SetPinned(_ bool)               {}
func (nc *NotchController) SetLocked(_ bool)               {}
func (nc *NotchController) SetExpanded(_ bool)             {}
func (nc *NotchController) SuppressHoverUntilExit()        {}
func (nc *NotchController) SetOverlayInteractive(_ bool)   {}
func (nc *NotchController) SetArcZone(_ int, _ int)        {}

func StyleNotchCanvas(_ unsafe.Pointer, _ int, _ int)                {}
func StartDrag(_ unsafe.Pointer)                                     {}
func Minimize(_ unsafe.Pointer)                                      {}
func PickOpenImageFile(_ unsafe.Pointer) (string, bool)              { return "", false }
func PickOpenImageFiles(_ unsafe.Pointer) ([]string, bool)           { return nil, false }
func PickOutputFolder(_ unsafe.Pointer) (string, bool)               { return "", false }
func PickSaveImageFile(_ unsafe.Pointer, _, _ string) (string, bool) { return "", false }
func PickSavePDFFile(_ unsafe.Pointer, _ string) (string, bool)      { return "", false }
func RevealInExplorer(_ string) error                                { return nil }
