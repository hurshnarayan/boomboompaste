//go:build darwin

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"boomboompaste/internal/app"
	"boomboompaste/internal/ui"
	"boomboompaste/internal/winui"
)

func init() {
	runtime.LockOSThread()
}

var runtimeLogFile *os.File

func setupLogFile() {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return
	}
	logDir := filepath.Join(home, "Library", "Logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return
	}
	logPath := filepath.Join(logDir, "Sizzie.log")
	if info, err := os.Stat(logPath); err == nil && info.Size() > 1024*1024 {
		_ = os.Remove(logPath)
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	runtimeLogFile = f
	_ = syscall.Dup2(int(f.Fd()), int(os.Stderr.Fd()))
	log.SetOutput(f)
}

type macWindowBridge struct {
	wv    *winui.WebViewWindow
	notch *winui.NotchController
}

func (b *macWindowBridge) HWND() unsafe.Pointer              { return b.wv.HWND() }
func (b *macWindowBridge) Terminate()                        { b.wv.Terminate() }
func (b *macWindowBridge) Dispatch(fn func())                { b.wv.Dispatch(fn) }
func (b *macWindowBridge) SetCardDimensions(w int, h int)    { b.notch.SetCardDimensions(w, h) }
func (b *macWindowBridge) SetPeekDimensions(w int, h int)    { b.notch.SetPeekDimensions(w, h) }
func (b *macWindowBridge) SetPinned(pinned bool)             { b.notch.SetPinned(pinned) }
func (b *macWindowBridge) SetLocked(locked bool)             { b.notch.SetLocked(locked) }
func (b *macWindowBridge) SetExpanded(open bool)             { b.notch.SetExpanded(open) }
func (b *macWindowBridge) SuppressHoverUntilExit()           { b.notch.SuppressHoverUntilExit() }
func (b *macWindowBridge) SetOverlayInteractive(active bool) { b.notch.SetOverlayInteractive(active) }
func (b *macWindowBridge) SetArcZone(w int, h int)           { b.notch.SetArcZone(w, h) }
func (b *macWindowBridge) Eval(js string)                    { b.wv.Eval(js) }

func main() {
	setupLogFile()
	log.Printf("Sizzie starting (pid=%d)", os.Getpid())
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic in main: %v", r)
		}
		log.Printf("Sizzie exiting (pid=%d)", os.Getpid())
	}()

	backend, err := app.NewApp(ui.Assets)
	if err != nil {
		log.Fatalf("start backend: %v", err)
	}
	defer backend.Close()

	const canvasW = 580
	const canvasH = 400

	var win *winui.WebViewWindow
	win = winui.NewNotchWebView("Sizzie", canvasW, canvasH, func(id uint64, name string, argsJSON string) {
		handleInvoke(win, backend, id, name, argsJSON)
	})

	notch := winui.NewNotchController(
		win.HWND(),
		canvasW,
		canvasH,
		func(fn func()) { win.Dispatch(fn) },
		func(open bool) {
			if open {
				win.Eval("window.__setNotchExpanded && window.__setNotchExpanded(true)")
			} else {
				win.Eval("window.__setNotchExpanded && window.__setNotchExpanded(false)")
			}
		},
	)
	notch.OnPasteHotkey = func() {
		win.Eval("window.__bbpHotkeyPaste && window.__bbpHotkeyPaste()")
	}

	backend.SetWindow(&macWindowBridge{wv: win, notch: notch})
	win.Navigate(backend.BaseURL())
	notch.Start()
	defer notch.Stop()
	win.Run()
}

func handleInvoke(win *winui.WebViewWindow, a *app.App, id uint64, name string, argsJSON string) {
	res, err := dispatchCall(a, name, argsJSON)
	if err != nil {
		errJSON, _ := json.Marshal(err.Error())
		win.Eval(fmt.Sprintf("window.__bbpReject(%d, %s)", id, string(errJSON)))
		return
	}
	payload, mErr := json.Marshal(res)
	if mErr != nil {
		errJSON, _ := json.Marshal(mErr.Error())
		win.Eval(fmt.Sprintf("window.__bbpReject(%d, %s)", id, string(errJSON)))
		return
	}
	win.Eval(fmt.Sprintf("window.__bbpResolve(%d, %s)", id, string(payload)))
}

func dispatchCall(a *app.App, name string, argsJSON string) (any, error) {
	var raw []json.RawMessage
	if argsJSON != "" {
		if err := json.Unmarshal([]byte(argsJSON), &raw); err != nil {
			return nil, fmt.Errorf("invalid args: %w", err)
		}
	}

	switch name {
	case "bbpBootstrap":
		return a.Bootstrap(), nil
	case "bbpParseRule":
		var text string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &text)
		}
		return a.ParseRule(text), nil
	case "bbpSetSourceDataURL":
		var fileName, dataURL string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &fileName)
		}
		if len(raw) > 1 {
			_ = json.Unmarshal(raw[1], &dataURL)
		}
		return a.SetSourceDataURL(fileName, dataURL)
	case "bbpPickFile":
		return a.PickFile()
	case "bbpPasteClipboard":
		return a.PasteFromClipboard()
	case "bbpProcess":
		var req app.ProcessInput
		if len(raw) > 0 {
			if err := json.Unmarshal(raw[0], &req); err != nil {
				return nil, err
			}
		}
		return a.Process(req)
	case "bbpStartProcess":
		var req app.ProcessInput
		if len(raw) > 0 {
			if err := json.Unmarshal(raw[0], &req); err != nil {
				return nil, err
			}
		}
		return nil, a.StartProcess(req)
	case "bbpCancelProcess":
		a.CancelProcess()
		return nil, nil
	case "bbpPostCrop":
		var req app.PostCropInput
		if len(raw) > 0 {
			if err := json.Unmarshal(raw[0], &req); err != nil {
				return nil, err
			}
		}
		return a.PostCrop(req)
	case "bbpSetSlotDataURL":
		var slot, fileName, dataURL string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &slot)
		}
		if len(raw) > 1 {
			_ = json.Unmarshal(raw[1], &fileName)
		}
		if len(raw) > 2 {
			_ = json.Unmarshal(raw[2], &dataURL)
		}
		return a.SetSlotDataURL(slot, fileName, dataURL)
	case "bbpPickSlotFile":
		var slot string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &slot)
		}
		return a.PickSlotFile(slot)
	case "bbpPasteSlotClipboard":
		var slot string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &slot)
		}
		return a.PasteSlotClipboard(slot)
	case "bbpSwapSlots":
		return nil, a.SwapSlots()
	case "bbpStartStitchA4":
		var req app.StitchA4Input
		if len(raw) > 0 {
			if err := json.Unmarshal(raw[0], &req); err != nil {
				return nil, err
			}
		}
		return nil, a.StartStitchA4(req)
	case "bbpCopyAgain":
		return nil, a.CopyAgain()
	case "bbpSaveAs":
		return a.SaveAs()
	case "bbpRevealOutput":
		return nil, a.RevealOutput()
	case "bbpGetBatch":
		return a.GetBatch(), nil
	case "bbpPickBatchFiles":
		var opts app.ProcessInput
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &opts)
		}
		return a.PickBatchFiles(opts)
	case "bbpAddBatchFiles":
		var files []app.BatchFileInput
		var opts app.ProcessInput
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &files)
		}
		if len(raw) > 1 {
			_ = json.Unmarshal(raw[1], &opts)
		}
		return a.AddBatchFiles(files, opts)
	case "bbpRerunBatchJob":
		var jobID string
		var opts app.ProcessInput
		var nextVar bool
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &jobID)
		}
		if len(raw) > 1 {
			_ = json.Unmarshal(raw[1], &opts)
		}
		if len(raw) > 2 {
			_ = json.Unmarshal(raw[2], &nextVar)
		}
		return a.RerunBatchJob(jobID, opts, nextVar)
	case "bbpApplyRuleToBatch":
		var opts app.ProcessInput
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &opts)
		}
		return a.ApplyRuleToBatch(opts), nil
	case "bbpSelectBatchJob":
		var jobID string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &jobID)
		}
		return a.SelectBatchJob(jobID), nil
	case "bbpRemoveBatchJob":
		var jobID string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &jobID)
		}
		return a.RemoveBatchJob(jobID), nil
	case "bbpClearBatchDone":
		return a.ClearBatchDone(), nil
	case "bbpCancelBatch":
		return a.CancelBatch(), nil
	case "bbpCopyBatchJob":
		var jobID string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &jobID)
		}
		return nil, a.CopyBatchJob(jobID)
	case "bbpSaveBatchJob":
		var jobID string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &jobID)
		}
		return a.SaveBatchJob(jobID)
	case "bbpRevealBatchJob":
		var jobID string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &jobID)
		}
		return nil, a.RevealBatchJob(jobID)
	case "bbpSaveAllBatch":
		return a.SaveAllBatch()
	case "bbpSetArcZone":
		var w, h int
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &w)
		}
		if len(raw) > 1 {
			_ = json.Unmarshal(raw[1], &h)
		}
		a.SetArcZone(w, h)
		return nil, nil
	case "bbpWindowDrag":
		a.WindowDrag()
		return nil, nil
	case "bbpWindowMinimize":
		a.WindowMinimize()
		return nil, nil
	case "bbpWindowClose":
		a.WindowClose()
		return nil, nil
	case "bbpGetAccountState":
		return a.GetAccountState(), nil
	case "bbpCreateDodoCustomerPortalSession":
		return a.CreateDodoCustomerPortalSession()
	case "bbpDownloadDodoInvoice":
		var invoiceID string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &invoiceID)
		}
		return a.DownloadDodoInvoice(invoiceID)
	case "bbpSendAuthCode":
		var email string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &email)
		}
		return a.SendAuthCode(email)
	case "bbpVerifyAuthCode":
		var email, code string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &email)
		}
		if len(raw) > 1 {
			_ = json.Unmarshal(raw[1], &code)
		}
		return a.VerifyAuthCode(email, code)
	case "bbpActivateLicense":
		var key string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &key)
		}
		return a.ActivateLicense(key)
	case "bbpSignOut":
		return a.SignOut()
	case "bbpDeleteAccountData":
		return a.DeleteAccountData()
	case "bbpUpdateSettings":
		var cfg app.AppSettings
		if len(raw) > 0 {
			if err := json.Unmarshal(raw[0], &cfg); err != nil {
				return nil, err
			}
		}
		return a.UpdateSettings(cfg)
	case "bbpOpenExternalURL":
		var rawURL string
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &rawURL)
		}
		return nil, a.OpenExternalURL(rawURL)
	case "bbpStartBrowserSignIn":
		return a.StartBrowserSignIn()
	case "bbpStartGoogleSignIn":
		return a.StartGoogleSignIn()
	case "bbpSetAlwaysOnTop":
		var onTop bool
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &onTop)
		}
		a.SetAlwaysOnTop(onTop)
		return nil, nil
	case "bbpResize":
		var w, h int
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &w)
		}
		if len(raw) > 1 {
			_ = json.Unmarshal(raw[1], &h)
		}
		a.ResizeWindow(w, h)
		return nil, nil
	case "bbpSetPeekSize":
		var w, h int
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &w)
		}
		if len(raw) > 1 {
			_ = json.Unmarshal(raw[1], &h)
		}
		a.SetPeekSize(w, h)
		return nil, nil
	case "bbpSetInteractionLock":
		var locked bool
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &locked)
		}
		a.SetInteractionLock(locked)
		return nil, nil
	case "bbpSetExpanded":
		var open bool
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &open)
		}
		a.SetExpanded(open)
		return nil, nil
	case "bbpSuppressHoverUntilExit":
		a.SuppressHoverUntilExit()
		return nil, nil
	case "bbpSetOverlayInteractive":
		var active bool
		if len(raw) > 0 {
			_ = json.Unmarshal(raw[0], &active)
		}
		a.SetOverlayInteractive(active)
		return nil, nil
	default:
		return nil, fmt.Errorf("unknown binding: %s", name)
	}
}
