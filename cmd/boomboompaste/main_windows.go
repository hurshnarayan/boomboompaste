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
	wv webview2.WebView
}

func (b *webviewBridge) HWND() unsafe.Pointer { return b.wv.Window() }
func (b *webviewBridge) Terminate()          { b.wv.Terminate() }
func (b *webviewBridge) Dispatch(fn func())  { b.wv.Dispatch(fn) }

func main() {
	backend, err := app.NewApp(ui.Assets)
	if err != nil {
		log.Fatalf("start backend: %v", err)
	}
	defer backend.Close()

	dataPath := filepath.Join(os.Getenv("LOCALAPPDATA"), "BoomBoomPaste", "webview2")
	_ = os.MkdirAll(dataPath, 0o755)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "BoomBoomPaste",
			Width:  410,
			Height: 455,
			Center: true,
		},
	})
	if w == nil {
		log.Fatal("failed to initialize WebView2 runtime")
	}
	defer w.Destroy()

	winui.StyleFloatingWindow(w.Window())
	backend.SetWindow(&webviewBridge{wv: w})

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
	_ = w.Bind("bbpCopyAgain", a.CopyAgain)
	_ = w.Bind("bbpSaveAs", a.SaveAs)
	_ = w.Bind("bbpRevealOutput", a.RevealOutput)
	_ = w.Bind("bbpWindowDrag", a.WindowDrag)
	_ = w.Bind("bbpWindowMinimize", a.WindowMinimize)
	_ = w.Bind("bbpWindowClose", a.WindowClose)
	_ = w.Bind("bbpSetAlwaysOnTop", a.SetAlwaysOnTop)
	_ = w.Bind("bbpResize", a.ResizeWindow)
}
