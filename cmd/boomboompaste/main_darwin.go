//go:build darwin

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"runtime"
	"unsafe"

	"boomboompaste/internal/app"
	"boomboompaste/internal/ui"
	"boomboompaste/internal/winui"
)

func init() {
	runtime.LockOSThread()
}

type macWindowBridge struct {
	wv    *winui.WebViewWindow
	notch *winui.NotchController
}

func (b *macWindowBridge) HWND() unsafe.Pointer            { return b.wv.HWND() }
func (b *macWindowBridge) Terminate()                     { b.wv.Terminate() }
func (b *macWindowBridge) Dispatch(fn func())             { b.wv.Dispatch(fn) }
func (b *macWindowBridge) SetCardDimensions(w int, h int) { b.notch.SetCardDimensions(w, h) }
func (b *macWindowBridge) SetPinned(pinned bool)          { b.notch.SetPinned(pinned) }
func (b *macWindowBridge) SetLocked(locked bool)          { b.notch.SetLocked(locked) }
func (b *macWindowBridge) SetExpanded(open bool)          { b.notch.SetExpanded(open) }
func (b *macWindowBridge) Eval(js string)                 { b.wv.Eval(js) }

func main() {
	backend, err := app.NewApp(ui.Assets)
	if err != nil {
		log.Fatalf("start backend: %v", err)
	}
	defer backend.Close()

	const canvasW = 580
	const canvasH = 400

	var win *winui.WebViewWindow
	win = winui.NewNotchWebView("BoomBoomPaste", canvasW, canvasH, func(id uint64, name string, argsJSON string) {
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
	case "bbpCopyAgain":
		return nil, a.CopyAgain()
	case "bbpSaveAs":
		return a.SaveAs()
	case "bbpRevealOutput":
		return nil, a.RevealOutput()
	case "bbpWindowDrag":
		a.WindowDrag()
		return nil, nil
	case "bbpWindowMinimize":
		a.WindowMinimize()
		return nil, nil
	case "bbpWindowClose":
		a.WindowClose()
		return nil, nil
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
	default:
		return nil, fmt.Errorf("unknown binding: %s", name)
	}
}
