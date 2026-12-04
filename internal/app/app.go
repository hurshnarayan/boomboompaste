package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"boomboompaste/internal/clipboard"
	"boomboompaste/internal/pipeline"
	"boomboompaste/internal/rules"
	"boomboompaste/internal/upscayl"
	"boomboompaste/internal/winui"
)

// BootstrapData is returned to the UI on initial load.
type BootstrapData struct {
	Presets     []rules.Preset      `json:"presets"`
	Models      []upscayl.ModelInfo `json:"models"`
	DefaultRule string              `json:"defaultRule"`
	AppName     string              `json:"appName"`
	Tagline     string              `json:"tagline"`
}

// ParseRuleResponse returns live validation of the one-line rule input.
type ParseRuleResponse struct {
	OK    bool           `json:"ok"`
	Spec  rules.RuleSpec `json:"spec"`
	Error string         `json:"error,omitempty"`
}

// SourceInfo describes the loaded input image.
type SourceInfo struct {
	FileName   string `json:"fileName"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Bytes      int    `json:"bytes"`
	Format     string `json:"format"`
	PreviewURL string `json:"previewUrl"`
}

// ProcessInput matches the JSON request sent by the UI.
type ProcessInput struct {
	RuleText    string  `json:"ruleText"`
	ModelID     string  `json:"modelId"`
	UpscaleMode string  `json:"upscaleMode"`
	FitMode     string  `json:"fitMode"`
	FocusX      float64 `json:"focusX"`
	FocusY      float64 `json:"focusY"`
}

// ProcessResponse returns the processed metrics, preview URL, and clipboard status.
type ProcessResponse struct {
	Result           pipeline.Result `json:"result"`
	OutputPreviewURL string          `json:"outputPreviewUrl"`
	BeforePreviewURL string          `json:"beforePreviewUrl"`
	ClipboardCopied  bool            `json:"clipboardCopied"`
	ClipboardError   string          `json:"clipboardError,omitempty"`
}

// WindowBridge exposes minimal window actions to App without importing webview2 directly.
type WindowBridge interface {
	HWND() unsafe.Pointer
	Terminate()
	Dispatch(func())
	SetCardDimensions(w int, h int)
	SetPinned(pinned bool)
	SetLocked(locked bool)
	SetExpanded(open bool)
	// Eval runs JavaScript in the page; safe to call from any goroutine.
	Eval(js string)
}

// App coordinates image state, processing, clipboard, and native window actions.
type App struct {
	mu          sync.RWMutex
	upscaler    *upscayl.Runner
	processor   *pipeline.Processor
	window      WindowBridge
	baseURL     string
	server      *http.Server
	sourceBytes []byte
	sourceName  string
	sourcePrev  []byte
	lastResult  *pipeline.Result
	lastPrev    []byte
	beforePrev  []byte
	processing  bool
	prevVersion int64
}

// NewApp constructs the BoomBoomPaste backend and starts local asset serving.
func NewApp(uiFS fs.FS) (*App, error) {
	runner := upscayl.NewRunner()
	go func() {
		_ = runner.EnsureReady()
	}()

	outDir := defaultOutputDir()
	proc := pipeline.NewProcessor(runner, outDir)

	a := &App{
		upscaler:  runner,
		processor: proc,
	}

	if err := a.startLocalServer(uiFS); err != nil {
		return nil, err
	}
	return a, nil
}

// SetWindow attaches the native window bridge after WebView2 creation.
func (a *App) SetWindow(w WindowBridge) {
	a.mu.Lock()
	a.window = w
	a.mu.Unlock()
}

// BaseURL returns the loopback HTTP URL hosting the embedded UI.
func (a *App) BaseURL() string {
	return a.baseURL
}

// Close shuts down the loopback asset server.
func (a *App) Close() {
	if a.server != nil {
		_ = a.server.Close()
	}
}

func (a *App) startLocalServer(uiFS fs.FS) error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(uiFS)))
	mux.HandleFunc("/preview/source", a.handleSourcePreview)
	mux.HandleFunc("/preview/output", a.handleOutputPreview)
	mux.HandleFunc("/preview/before", a.handleBeforePreview)

	a.server = &http.Server{Handler: mux}
	a.baseURL = "http://" + ln.Addr().String() + "/"
	go func() {
		_ = a.server.Serve(ln)
	}()
	return nil
}

func (a *App) handleSourcePreview(w http.ResponseWriter, _ *http.Request) {
	a.mu.RLock()
	data := a.sourcePrev
	a.mu.RUnlock()
	if len(data) == 0 {
		http.NotFound(w, nil)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (a *App) handleOutputPreview(w http.ResponseWriter, _ *http.Request) {
	a.mu.RLock()
	data := a.lastPrev
	a.mu.RUnlock()
	if len(data) == 0 {
		http.NotFound(w, nil)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (a *App) handleBeforePreview(w http.ResponseWriter, _ *http.Request) {
	a.mu.RLock()
	data := a.beforePrev
	a.mu.RUnlock()
	if len(data) == 0 {
		http.NotFound(w, nil)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

// Bootstrap returns initial presets, discovered models, and brand strings.
func (a *App) Bootstrap() BootstrapData {
	return BootstrapData{
		Presets:     rules.Presets(),
		Models:      a.upscaler.AvailableModels(),
		DefaultRule: "200x230 20-50kb jpg",
		AppName:     "BoomBoomPaste",
		Tagline:     "Drop. Fix. Paste",
	}
}

// ParseRule parses a rule string for live UI feedback.
func (a *App) ParseRule(text string) ParseRuleResponse {
	spec, err := rules.Parse(text)
	if err != nil {
		return ParseRuleResponse{OK: false, Error: err.Error()}
	}
	return ParseRuleResponse{OK: true, Spec: spec}
}

// SetSourceDataURL stores an image sent as a data URL or base64 payload from the UI.
func (a *App) SetSourceDataURL(fileName string, dataURL string) (SourceInfo, error) {
	rawBase64 := dataURL
	if idx := strings.Index(dataURL, ","); idx >= 0 {
		rawBase64 = dataURL[idx+1:]
	}
	data, err := base64.StdEncoding.DecodeString(rawBase64)
	if err != nil {
		return SourceInfo{}, fmt.Errorf("invalid image payload: %w", err)
	}
	return a.storeSource(fileName, data)
}

// PickFile opens the native file picker and loads the chosen image.
func (a *App) PickFile() (SourceInfo, error) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()

	var hwnd unsafe.Pointer
	if w != nil {
		hwnd = w.HWND()
		w.SetLocked(true)
		defer w.SetLocked(false)
	}

	path, ok := winui.PickOpenImageFile(hwnd)
	if !ok {
		return SourceInfo{}, fmt.Errorf("cancelled")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return SourceInfo{}, err
	}
	return a.storeSource(filepath.Base(path), data)
}

// PasteFromClipboard loads an image file or screenshot directly from the Windows clipboard.
func (a *App) PasteFromClipboard() (SourceInfo, error) {
	clipImg, err := clipboard.ReadImage()
	if err != nil {
		return SourceInfo{}, err
	}
	return a.storeSource(clipImg.FileName, clipImg.Data)
}

func (a *App) storeSource(fileName string, data []byte) (SourceInfo, error) {
	img, format, err := decodeAny(data)
	if err != nil {
		return SourceInfo{}, fmt.Errorf("unsupported image: %w", err)
	}
	var previewBuf bytes.Buffer
	if err := png.Encode(&previewBuf, img); err != nil {
		return SourceInfo{}, err
	}

	a.mu.Lock()
	a.sourceBytes = data
	a.sourceName = fileName
	a.sourcePrev = previewBuf.Bytes()
	a.lastResult = nil
	a.lastPrev = nil
	a.beforePrev = nil
	a.prevVersion++
	ver := a.prevVersion
	a.mu.Unlock()

	return SourceInfo{
		FileName:   fileName,
		Width:      img.Bounds().Dx(),
		Height:     img.Bounds().Dy(),
		Bytes:      len(data),
		Format:     format,
		PreviewURL: fmt.Sprintf("%spreview/source?v=%d", a.baseURL, ver),
	}, nil
}

// Process runs Upscayl GPU enhancement, resizing, KB targeting, and copies the output file to clipboard.
func (a *App) Process(req ProcessInput) (ProcessResponse, error) {
	return a.process(req, nil)
}

// StartProcess runs Process in the background and returns immediately, so the
// window keeps painting (bindings run on the UI thread). The page receives
// window.__bbpProgress(pct) while Upscayl runs, then exactly one of
// window.__bbpProcessDone(response) or window.__bbpProcessFailed(message).
func (a *App) StartProcess(req ProcessInput) error {
	a.mu.Lock()
	w := a.window
	if a.processing {
		a.mu.Unlock()
		return fmt.Errorf("already processing")
	}
	a.processing = true
	a.mu.Unlock()
	if w == nil {
		a.mu.Lock()
		a.processing = false
		a.mu.Unlock()
		return fmt.Errorf("window not ready")
	}

	go func() {
		lastPct := -1
		resp, err := a.process(req, func(pct float64) {
			if p := int(pct); p != lastPct {
				lastPct = p
				w.Eval(fmt.Sprintf("window.__bbpProgress && window.__bbpProgress(%d)", p))
			}
		})
		a.mu.Lock()
		a.processing = false
		a.mu.Unlock()

		if err != nil {
			msg, _ := json.Marshal(err.Error())
			w.Eval("window.__bbpProcessFailed && window.__bbpProcessFailed(" + string(msg) + ")")
			return
		}
		data, mErr := json.Marshal(resp)
		if mErr != nil {
			msg, _ := json.Marshal(mErr.Error())
			w.Eval("window.__bbpProcessFailed && window.__bbpProcessFailed(" + string(msg) + ")")
			return
		}
		w.Eval("window.__bbpProcessDone && window.__bbpProcessDone(" + string(data) + ")")
	}()
	return nil
}

func (a *App) process(req ProcessInput, onProgress func(pct float64)) (ProcessResponse, error) {
	a.mu.RLock()
	srcBytes := a.sourceBytes
	srcName := a.sourceName
	a.mu.RUnlock()

	if len(srcBytes) == 0 {
		return ProcessResponse{}, fmt.Errorf("drop or paste an image first")
	}

	res, err := a.processor.Process(context.Background(), pipeline.Request{
		InputBytes:  srcBytes,
		FileName:    srcName,
		RuleText:    req.RuleText,
		ModelID:     req.ModelID,
		UpscaleMode: req.UpscaleMode,
		FitMode:     req.FitMode,
		FocusX:      req.FocusX,
		FocusY:      req.FocusY,
		Progress:    onProgress,
	})
	if err != nil {
		return ProcessResponse{}, err
	}

	// Decode output back to PNG preview so WebView2 renders exact compressed pixels cleanly.
	outImg, _, err := decodeAny(res.EncodedBytes)
	var outPrevBytes []byte
	if err == nil {
		var buf bytes.Buffer
		if png.Encode(&buf, outImg) == nil {
			outPrevBytes = buf.Bytes()
		}
	}

	var beforePrevBytes []byte
	if res.BeforeImage != nil {
		var buf bytes.Buffer
		if png.Encode(&buf, res.BeforeImage) == nil {
			beforePrevBytes = buf.Bytes()
		}
	}

	clipErr := clipboard.CopyFile(res.OutputPath)
	clipErrStr := ""
	if clipErr != nil {
		clipErrStr = clipErr.Error()
	}

	a.mu.Lock()
	a.lastResult = &res
	a.lastPrev = outPrevBytes
	a.beforePrev = beforePrevBytes
	a.prevVersion++
	ver := a.prevVersion
	a.mu.Unlock()

	return ProcessResponse{
		Result:           res,
		OutputPreviewURL: fmt.Sprintf("%spreview/output?v=%d", a.baseURL, ver),
		BeforePreviewURL: fmt.Sprintf("%spreview/before?v=%d", a.baseURL, ver),
		ClipboardCopied:  clipErr == nil,
		ClipboardError:   clipErrStr,
	}, nil
}

// CopyAgain copies the latest generated image file back onto the Windows clipboard.
func (a *App) CopyAgain() error {
	a.mu.RLock()
	res := a.lastResult
	a.mu.RUnlock()
	if res == nil || res.OutputPath == "" {
		return fmt.Errorf("nothing processed yet")
	}
	return clipboard.CopyFile(res.OutputPath)
}

// SaveAs lets the user save the exact generated file anywhere on disk.
func (a *App) SaveAs() (string, error) {
	a.mu.RLock()
	res := a.lastResult
	w := a.window
	a.mu.RUnlock()
	if res == nil {
		return "", fmt.Errorf("nothing processed yet")
	}
	var hwnd unsafe.Pointer
	if w != nil {
		hwnd = w.HWND()
		w.SetLocked(true)
		defer w.SetLocked(false)
	}
	suggested := filepath.Base(res.OutputPath)
	dest, ok := winui.PickSaveImageFile(hwnd, suggested, res.OutputFormat)
	if !ok {
		return "", fmt.Errorf("cancelled")
	}
	if err := os.WriteFile(dest, res.EncodedBytes, 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

// RevealOutput opens Explorer at the processed file.
func (a *App) RevealOutput() error {
	a.mu.RLock()
	res := a.lastResult
	a.mu.RUnlock()
	if res == nil || res.OutputPath == "" {
		return fmt.Errorf("nothing processed yet")
	}
	return winui.RevealInExplorer(res.OutputPath)
}

// Window actions invoked from the custom Clicky-style header bar.
func (a *App) WindowDrag() {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.Dispatch(func() { winui.StartDrag(w.HWND()) })
	}
}

func (a *App) WindowMinimize() {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.Dispatch(func() { winui.Minimize(w.HWND()) })
	}
}

func (a *App) WindowClose() {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.Terminate()
	}
}

func (a *App) SetAlwaysOnTop(onTop bool) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.SetPinned(onTop)
	}
}

func (a *App) ResizeWindow(width int, height int) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.SetCardDimensions(width, height)
	}
}

func (a *App) SetInteractionLock(locked bool) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.SetLocked(locked)
	}
}

func (a *App) SetExpanded(open bool) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.SetExpanded(open)
	}
}

func decodeAny(data []byte) (image.Image, string, error) {
	return pipeline.DecodeNormalized(data)
}

func defaultOutputDir() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "BoomBoomPaste", "out")
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		return filepath.Join(cfgDir, "BoomBoomPaste", "out")
	}
	return filepath.Join(os.TempDir(), "BoomBoomPaste", "out")
}
