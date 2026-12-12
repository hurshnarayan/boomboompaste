//go:build windows

package main

import (
	"log"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/jchv/go-webview2"

	"boomboompaste/internal/app"
	"boomboompaste/internal/ui"
	"boomboompaste/internal/winui"
)

type webviewBridge struct {
	wv    webview2.WebView
	notch *winui.NotchController
}

func (b *webviewBridge) HWND() unsafe.Pointer              { return b.wv.Window() }
func (b *webviewBridge) Terminate()                        { b.wv.Terminate() }
func (b *webviewBridge) Dispatch(fn func())                { b.wv.Dispatch(fn) }
func (b *webviewBridge) SetCardDimensions(w int, h int)    { b.notch.SetCardDimensions(w, h) }
func (b *webviewBridge) SetPeekDimensions(w int, h int)    { b.notch.SetPeekDimensions(w, h) }
func (b *webviewBridge) SetPinned(pinned bool)             { b.notch.SetPinned(pinned) }
func (b *webviewBridge) SetLocked(locked bool)             { b.notch.SetLocked(locked) }
func (b *webviewBridge) SetExpanded(open bool)             { b.notch.SetExpanded(open) }
func (b *webviewBridge) SuppressHoverUntilExit()           { b.notch.SuppressHoverUntilExit() }
func (b *webviewBridge) SetOverlayInteractive(active bool) { b.notch.SetOverlayInteractive(active) }
func (b *webviewBridge) SetArcZone(w int, h int)           { b.notch.SetArcZone(w, h) }
func (b *webviewBridge) Eval(js string)                    { b.wv.Dispatch(func() { b.wv.Eval(js) }) }

func main() {
	// Transparent WebView2 surface; the host window behind it is color-keyed out
	// (see winui.StyleNotchCanvas) so the notch floats over the desktop.
	_ = os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "00000000")

	backend, err := app.NewApp(ui.Assets)
	if err != nil {
		log.Fatalf("start backend: %v", err)
	}
	defer backend.Close()

	dataPath := filepath.Join(os.Getenv("LOCALAPPDATA"), "Sizzie", "webview2")
	_ = os.MkdirAll(dataPath, 0o755)

	const canvasW = 860
	const canvasH = 580

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: false,
		DataPath:  dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "Sizzie",
			Width:  canvasW,
			Height: canvasH,
			Center: false,
		},
	})
	if w == nil {
		log.Fatal("failed to initialize WebView2 runtime")
	}
	defer w.Destroy()

	winui.StyleNotchCanvas(w.Window(), canvasW, canvasH)

	notch := winui.NewNotchController(
		w.Window(),
		canvasW,
		canvasH,
		func(fn func()) { w.Dispatch(fn) },
		func(open bool) {
			if open {
				w.Eval("window.__setNotchExpanded && window.__setNotchExpanded(true)")
			} else {
				w.Eval("window.__setNotchExpanded && window.__setNotchExpanded(false)")
			}
		},
	)
	notch.OnPasteHotkey = func() {
		w.Eval("window.__bbpHotkeyPaste && window.__bbpHotkeyPaste()")
	}
	notch.Start()
	defer notch.Stop()

	backend.SetWindow(&webviewBridge{wv: w, notch: notch})
	bindAll(w, backend)
	w.Navigate(backend.BaseURL())
	w.Run()
}

func bindAll(w webview2.WebView, a *app.App) {
	_ = w.Bind("bbpBootstrap", a.Bootstrap)
	_ = w.Bind("bbpParseRule", a.ParseRule)
	_ = w.Bind("bbpSetSourceDataURL", a.SetSourceDataURL)
	_ = w.Bind("bbpPickFile", a.PickFile)
	_ = w.Bind("bbpPasteClipboard", a.PasteFromClipboard)
	_ = w.Bind("bbpProcess", a.Process)
	_ = w.Bind("bbpStartProcess", a.StartProcess)
	_ = w.Bind("bbpCancelProcess", a.CancelProcess)
	_ = w.Bind("bbpPostCrop", a.PostCrop)
	_ = w.Bind("bbpSetSlotDataURL", a.SetSlotDataURL)
	_ = w.Bind("bbpPickSlotFile", a.PickSlotFile)
	_ = w.Bind("bbpPasteSlotClipboard", a.PasteSlotClipboard)
	_ = w.Bind("bbpSwapSlots", a.SwapSlots)
	_ = w.Bind("bbpStartStitchA4", a.StartStitchA4)
	_ = w.Bind("bbpCopyAgain", a.CopyAgain)
	_ = w.Bind("bbpSaveAs", a.SaveAs)
	_ = w.Bind("bbpRevealOutput", a.RevealOutput)
	_ = w.Bind("bbpGetBatch", a.GetBatch)
	_ = w.Bind("bbpPickBatchFiles", a.PickBatchFiles)
	_ = w.Bind("bbpAddBatchFiles", a.AddBatchFiles)
	_ = w.Bind("bbpRerunBatchJob", a.RerunBatchJob)
	_ = w.Bind("bbpApplyRuleToBatch", a.ApplyRuleToBatch)
	_ = w.Bind("bbpSelectBatchJob", a.SelectBatchJob)
	_ = w.Bind("bbpRemoveBatchJob", a.RemoveBatchJob)
	_ = w.Bind("bbpClearBatchDone", a.ClearBatchDone)
	_ = w.Bind("bbpCancelBatch", a.CancelBatch)
	_ = w.Bind("bbpCopyBatchJob", a.CopyBatchJob)
	_ = w.Bind("bbpSaveBatchJob", a.SaveBatchJob)
	_ = w.Bind("bbpRevealBatchJob", a.RevealBatchJob)
	_ = w.Bind("bbpSaveAllBatch", a.SaveAllBatch)
	_ = w.Bind("bbpSetArcZone", a.SetArcZone)
	_ = w.Bind("bbpWindowDrag", a.WindowDrag)
	_ = w.Bind("bbpWindowMinimize", a.WindowMinimize)
	_ = w.Bind("bbpWindowClose", a.WindowClose)
	_ = w.Bind("bbpGetAccountState", a.GetAccountState)
	_ = w.Bind("bbpCreateDodoCustomerPortalSession", a.CreateDodoCustomerPortalSession)
	_ = w.Bind("bbpDownloadDodoInvoice", a.DownloadDodoInvoice)
	_ = w.Bind("bbpSendAuthCode", a.SendAuthCode)
	_ = w.Bind("bbpVerifyAuthCode", a.VerifyAuthCode)
	_ = w.Bind("bbpActivateLicense", a.ActivateLicense)
	_ = w.Bind("bbpSignOut", a.SignOut)
	_ = w.Bind("bbpDeleteAccountData", a.DeleteAccountData)
	_ = w.Bind("bbpUpdateSettings", a.UpdateSettings)
	_ = w.Bind("bbpOpenExternalURL", a.OpenExternalURL)
	_ = w.Bind("bbpSetAlwaysOnTop", a.SetAlwaysOnTop)
	_ = w.Bind("bbpResize", a.ResizeWindow)
	_ = w.Bind("bbpSetPeekSize", a.SetPeekSize)
	_ = w.Bind("bbpSetInteractionLock", a.SetInteractionLock)
	_ = w.Bind("bbpSetExpanded", a.SetExpanded)
	_ = w.Bind("bbpSuppressHoverUntilExit", a.SuppressHoverUntilExit)
	_ = w.Bind("bbpSetOverlayInteractive", a.SetOverlayInteractive)
}
