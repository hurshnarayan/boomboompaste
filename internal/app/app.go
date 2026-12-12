package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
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

	"golang.org/x/image/draw"

	"boomboompaste/internal/clipboard"
	"boomboompaste/internal/pipeline"
	"boomboompaste/internal/rules"
	"boomboompaste/internal/upscayl"
	"boomboompaste/internal/winui"
)

// BootstrapData is returned to the UI on initial load.
type BootstrapData struct {
	Presets     []rules.Preset             `json:"presets"`
	Models      []upscayl.ModelInfo        `json:"models"`
	DefaultRule string                     `json:"defaultRule"`
	AppName     string                     `json:"appName"`
	Tagline     string                     `json:"tagline"`
	FaceRestore pipeline.FaceRestoreStatus `json:"faceRestore"`
	Account     AccountState               `json:"account"`
	Settings    AppSettings                `json:"settings"`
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
	RuleText    string             `json:"ruleText"`
	ModelID     string             `json:"modelId"`
	UpscaleMode string             `json:"upscaleMode"`
	FitMode     string             `json:"fitMode"`
	FocusX      float64            `json:"focusX"`
	FocusY      float64            `json:"focusY"`
	PreCrop     *pipeline.NormRect `json:"preCrop,omitempty"`
	RotateDeg   int                `json:"rotateDeg"`
	RemoveBG    string             `json:"removeBg"`
	FaceRestore string             `json:"faceRestore"`
	Variation   int                `json:"variation"`
	TTAMode     bool               `json:"ttaMode"`
}

// PostCropInput crops the latest processed output image.
type PostCropInput struct {
	Crop     pipeline.NormRect `json:"crop"`
	RuleText string            `json:"ruleText"`
}

// StitchA4Input configures two-image A4 sheet stitching.
type StitchA4Input struct {
	FrontCrop   *pipeline.NormRect `json:"frontCrop,omitempty"`
	BackCrop    *pipeline.NormRect `json:"backCrop,omitempty"`
	FrontRotate int                `json:"frontRotate"`
	BackRotate  int                `json:"backRotate"`
	Layout      string             `json:"layout"`
	RuleText    string             `json:"ruleText"`
	ModelID     string             `json:"modelId"`
	UpscaleMode string             `json:"upscaleMode"`
	CardScale   float64            `json:"cardScale"`
	Border      bool               `json:"border"`
	RemoveBG    string             `json:"removeBg"`
	FaceRestore string             `json:"faceRestore"`
	Variation   int                `json:"variation"`
	TTAMode     bool               `json:"ttaMode"`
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
	SetPeekDimensions(w int, h int)
	SetPinned(pinned bool)
	SetLocked(locked bool)
	SetExpanded(open bool)
	SuppressHoverUntilExit()
	SetOverlayInteractive(active bool)
	SetArcZone(w int, h int)
	// Eval runs JavaScript in the page; safe to call from any goroutine.
	Eval(js string)
}

// App coordinates image state, processing, clipboard, and native window actions.
type App struct {
	mu            sync.RWMutex
	upscaler      *upscayl.Runner
	processor     *pipeline.Processor
	window        WindowBridge
	baseURL       string
	server        *http.Server
	sourceBytes   []byte
	sourceName    string
	sourcePrev    []byte
	frontBytes    []byte
	frontName     string
	frontPrev     []byte
	backBytes     []byte
	backName      string
	backPrev      []byte
	lastResult    *pipeline.Result
	lastPrev      []byte
	beforePrev    []byte
	processing    bool
	cancelProcess context.CancelFunc
	prevVersion   int64
	batch         *batchManager
	configDir     string
	account       AccountState
	settings      AppSettings
	pendingAuth   *pendingAuthChallenge
	dodo          *dodoPayments
}

// NewApp constructs the Sizzie backend and starts local asset serving.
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
		batch:     newBatchManager(),
		configDir: defaultConfigDir(),
		dodo:      newDodoPaymentsFromEnv(),
	}
	a.loadPersistedState()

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
	mux.HandleFunc("/preview/source", a.handlePreview(func() []byte { return a.sourcePrev }))
	mux.HandleFunc("/preview/output", a.handlePreview(func() []byte { return a.lastPrev }))
	mux.HandleFunc("/preview/before", a.handlePreview(func() []byte { return a.beforePrev }))
	mux.HandleFunc("/preview/front", a.handlePreview(func() []byte { return a.frontPrev }))
	mux.HandleFunc("/preview/back", a.handlePreview(func() []byte { return a.backPrev }))
	mux.HandleFunc("/preview/job/", a.handleJobPreview)
	mux.HandleFunc("/events/batch", a.handleBatchEvents)
	mux.HandleFunc("/auth/login", a.handleAuthLogin)
	mux.HandleFunc("/auth/callback", a.handleAuthCallback)
	mux.HandleFunc("/billing/checkout", a.handleDodoCheckout)
	mux.HandleFunc("/billing/status", a.handleDodoCheckoutStatus)
	mux.HandleFunc("/billing/return", a.handleDodoReturn)
	mux.HandleFunc("/billing/cancel", a.handleDodoCancel)

	a.server = &http.Server{Handler: mux}
	a.baseURL = "http://" + ln.Addr().String() + "/"
	go func() {
		_ = a.server.Serve(ln)
	}()
	return nil
}

func (a *App) handlePreview(getter func() []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		a.mu.RLock()
		data := getter()
		a.mu.RUnlock()
		if len(data) == 0 {
			http.NotFound(w, nil)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	}
}

// Bootstrap returns initial presets, discovered models, account state, and preferences.
func (a *App) Bootstrap() BootstrapData {
	acc := a.GetAccountState()
	cfg := a.GetSettings()
	defRule := cfg.DefaultRule
	if defRule == "" {
		defRule = defaultRuleText
	}
	return BootstrapData{
		Presets:     rules.Presets(),
		Models:      a.upscaler.AvailableModels(),
		DefaultRule: defRule,
		AppName:     "Sizzie",
		Tagline:     "Drop. Fix. Paste",
		FaceRestore: pipeline.GetFaceRestoreStatus(),
		Account:     acc,
		Settings:    cfg,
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

// SetSlotDataURL stores an image for an A4 stitch slot ("front" or "back").
func (a *App) SetSlotDataURL(slot string, fileName string, dataURL string) (SourceInfo, error) {
	data, err := decodeDataURL(dataURL)
	if err != nil {
		return SourceInfo{}, err
	}
	return a.storeSlot(slot, fileName, data)
}

// PickSlotFile opens the native file picker for an A4 stitch slot ("front" or "back").
func (a *App) PickSlotFile(slot string) (SourceInfo, error) {
	fileName, data, err := a.pickImageBytes()
	if err != nil {
		return SourceInfo{}, err
	}
	return a.storeSlot(slot, fileName, data)
}

// PasteSlotClipboard loads a clipboard image into an A4 stitch slot ("front" or "back").
func (a *App) PasteSlotClipboard(slot string) (SourceInfo, error) {
	clipImg, err := clipboard.ReadImage()
	if err != nil {
		return SourceInfo{}, err
	}
	return a.storeSlot(slot, clipImg.FileName, clipImg.Data)
}

// SwapSlots exchanges the loaded front and back A4 stitch images.
func (a *App) SwapSlots() error {
	a.mu.Lock()
	a.frontBytes, a.backBytes = a.backBytes, a.frontBytes
	a.frontName, a.backName = a.backName, a.frontName
	a.frontPrev, a.backPrev = a.backPrev, a.frontPrev
	a.mu.Unlock()
	return nil
}

// SetSourceDataURL stores an image sent as a data URL or base64 payload from the UI.
func (a *App) SetSourceDataURL(fileName string, dataURL string) (SourceInfo, error) {
	data, err := decodeDataURL(dataURL)
	if err != nil {
		return SourceInfo{}, err
	}
	return a.storeSource(fileName, data)
}

func decodeDataURL(dataURL string) ([]byte, error) {
	rawBase64 := dataURL
	if idx := strings.Index(dataURL, ","); idx >= 0 {
		rawBase64 = dataURL[idx+1:]
	}
	data, err := base64.StdEncoding.DecodeString(rawBase64)
	if err != nil {
		return nil, fmt.Errorf("invalid image payload: %w", err)
	}
	return data, nil
}

// PickFile opens the native file picker and loads the chosen image.
func (a *App) PickFile() (SourceInfo, error) {
	fileName, data, err := a.pickImageBytes()
	if err != nil {
		return SourceInfo{}, err
	}
	return a.storeSource(fileName, data)
}

func (a *App) pickImageBytes() (string, []byte, error) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()

	var hwnd unsafe.Pointer
	keepLocked := false
	if w != nil {
		hwnd = w.HWND()
		w.SetLocked(false)
		w.SetExpanded(false)
		defer func() {
			if !keepLocked {
				w.SetLocked(false)
			}
		}()
	}

	path, ok := winui.PickOpenImageFile(hwnd)
	if !ok {
		return "", nil, fmt.Errorf("cancelled")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}
	keepLocked = true
	return filepath.Base(path), data, nil
}

// PasteFromClipboard loads an image file or screenshot directly from the Windows clipboard.
func (a *App) PasteFromClipboard() (SourceInfo, error) {
	clipImg, err := clipboard.ReadImage()
	if err != nil {
		return SourceInfo{}, err
	}
	return a.storeSource(clipImg.FileName, clipImg.Data)
}

func encodeSourcePreview(data []byte) (int, int, string, []byte, error) {
	img, format, err := decodeAny(data)
	if err != nil {
		return 0, 0, "", nil, fmt.Errorf("unsupported image: %w", err)
	}
	prevImg := makePreviewImage(img, 800)
	var previewBuf bytes.Buffer
	if err := png.Encode(&previewBuf, prevImg); err != nil {
		return 0, 0, "", nil, err
	}
	return img.Bounds().Dx(), img.Bounds().Dy(), format, previewBuf.Bytes(), nil
}

func (a *App) storeSlot(slot string, fileName string, data []byte) (SourceInfo, error) {
	w, h, format, prev, err := encodeSourcePreview(data)
	if err != nil {
		return SourceInfo{}, err
	}
	a.mu.Lock()
	a.prevVersion++
	ver := a.prevVersion
	route := "front"
	if strings.EqualFold(slot, "back") {
		a.backBytes = data
		a.backName = fileName
		a.backPrev = prev
		route = "back"
	} else {
		a.frontBytes = data
		a.frontName = fileName
		a.frontPrev = prev
	}
	a.mu.Unlock()

	return SourceInfo{
		FileName:   fileName,
		Width:      w,
		Height:     h,
		Bytes:      len(data),
		Format:     format,
		PreviewURL: fmt.Sprintf("%spreview/%s?v=%d", a.baseURL, route, ver),
	}, nil
}

func (a *App) storeSource(fileName string, data []byte) (SourceInfo, error) {
	w, h, format, prev, err := encodeSourcePreview(data)
	if err != nil {
		return SourceInfo{}, err
	}

	a.mu.Lock()
	a.sourceBytes = data
	a.sourceName = fileName
	a.sourcePrev = prev
	a.lastResult = nil
	a.lastPrev = nil
	a.beforePrev = nil
	a.prevVersion++
	ver := a.prevVersion
	a.mu.Unlock()

	return SourceInfo{
		FileName:   fileName,
		Width:      w,
		Height:     h,
		Bytes:      len(data),
		Format:     format,
		PreviewURL: fmt.Sprintf("%spreview/source?v=%d", a.baseURL, ver),
	}, nil
}

// Process runs Upscayl GPU enhancement, resizing, KB targeting, and copies the output file to clipboard.
func (a *App) Process(req ProcessInput) (ProcessResponse, error) {
	return a.process(context.Background(), req, nil)
}

// StartProcess runs Process in the background and returns immediately.
func (a *App) StartProcess(req ProcessInput) error {
	return a.runBackground(func(ctx context.Context, onProgress func(pct float64)) (ProcessResponse, error) {
		return a.process(ctx, req, onProgress)
	})
}

// StartStitchA4 arranges front + back slots on a white A4 sheet in the background.
func (a *App) StartStitchA4(req StitchA4Input) error {
	return a.runBackground(func(ctx context.Context, onProgress func(pct float64)) (ProcessResponse, error) {
		a.mu.RLock()
		frontBytes, frontName := a.frontBytes, a.frontName
		backBytes, backName := a.backBytes, a.backName
		a.mu.RUnlock()

		res, err := a.processor.StitchA4(ctx, pipeline.StitchInput{
			FrontBytes:  frontBytes,
			BackBytes:   backBytes,
			FrontName:   frontName,
			BackName:    backName,
			FrontCrop:   req.FrontCrop,
			BackCrop:    req.BackCrop,
			FrontRotate: req.FrontRotate,
			BackRotate:  req.BackRotate,
			Layout:      req.Layout,
			RuleText:    req.RuleText,
			ModelID:     req.ModelID,
			UpscaleMode: req.UpscaleMode,
			CardScale:   req.CardScale,
			Border:      req.Border,
			RemoveBG:    req.RemoveBG,
			TTAMode:     req.TTAMode,
			Progress:    onProgress,
		})
		if err != nil {
			return ProcessResponse{}, err
		}
		return a.finalizeResult(res), nil
	})
}

// PostCrop crops the latest processed output image and copies the cropped file to clipboard.
func (a *App) PostCrop(req PostCropInput) (ProcessResponse, error) {
	a.mu.RLock()
	prev := a.lastResult
	a.mu.RUnlock()
	if prev == nil {
		return ProcessResponse{}, fmt.Errorf("nothing processed yet")
	}
	res, err := a.processor.CropPost(*prev, req.Crop, req.RuleText)
	if err != nil {
		return ProcessResponse{}, err
	}
	return a.finalizeResult(res), nil
}

// CancelProcess cancels any in-flight single or A4 stitch job.
func (a *App) CancelProcess() {
	a.mu.Lock()
	cancel := a.cancelProcess
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) runBackground(work func(ctx context.Context, onProgress func(pct float64)) (ProcessResponse, error)) error {
	a.mu.Lock()
	w := a.window
	if a.processing {
		a.mu.Unlock()
		return fmt.Errorf("already processing")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.processing = true
	a.cancelProcess = cancel
	a.mu.Unlock()
	if w == nil {
		cancel()
		a.mu.Lock()
		a.processing = false
		a.cancelProcess = nil
		a.mu.Unlock()
		return fmt.Errorf("window not ready")
	}

	go func() {
		defer cancel()
		lastPct := -1
		resp, err := work(ctx, func(pct float64) {
			if p := int(pct); p != lastPct {
				lastPct = p
				w.Eval(fmt.Sprintf("window.__bbpProgress && window.__bbpProgress(%d)", p))
			}
		})
		a.mu.Lock()
		a.processing = false
		a.cancelProcess = nil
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

func (a *App) process(ctx context.Context, req ProcessInput, onProgress func(pct float64)) (ProcessResponse, error) {
	a.mu.RLock()
	srcBytes := a.sourceBytes
	srcName := a.sourceName
	a.mu.RUnlock()

	if len(srcBytes) == 0 {
		return ProcessResponse{}, fmt.Errorf("drop or paste an image first")
	}

	res, err := a.processor.Process(ctx, pipeline.Request{
		InputBytes:  srcBytes,
		FileName:    srcName,
		RuleText:    req.RuleText,
		ModelID:     req.ModelID,
		UpscaleMode: req.UpscaleMode,
		FitMode:     req.FitMode,
		FocusX:      req.FocusX,
		FocusY:      req.FocusY,
		PreCrop:     req.PreCrop,
		RotateDeg:   req.RotateDeg,
		RemoveBG:    req.RemoveBG,
		FaceRestore: req.FaceRestore,
		Variation:   req.Variation,
		TTAMode:     req.TTAMode,
		Progress:    onProgress,
	})
	if err != nil {
		return ProcessResponse{}, err
	}
	return a.finalizeResult(res), nil
}

func (a *App) finalizeResult(res pipeline.Result) ProcessResponse {
	outImg, _, err := decodeAny(res.EncodedBytes)
	var outPrevBytes []byte
	if err == nil {
		prev := makePreviewImage(outImg, 1000)
		var buf bytes.Buffer
		if png.Encode(&buf, prev) == nil {
			outPrevBytes = buf.Bytes()
		}
	}

	var beforePrevBytes []byte
	if res.BeforeImage != nil {
		prev := makePreviewImage(res.BeforeImage, 1000)
		var buf bytes.Buffer
		if png.Encode(&buf, prev) == nil {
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
	}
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
		w.SetLocked(false)
		w.SetExpanded(false)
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

// DownloadDodoInvoice saves a customer's Dodo invoice PDF through the native save dialog.
func (a *App) DownloadDodoInvoice(invoiceID string) (string, error) {
	if !validDodoID(invoiceID) {
		return "", errors.New("invalid invoice ID")
	}
	a.mu.RLock()
	account := a.account
	window := a.window
	var invoice InvoiceItem
	found := false
	for _, item := range account.Invoices {
		if item.ID == invoiceID {
			invoice = item
			found = true
			break
		}
	}
	a.mu.RUnlock()
	if !account.SignedIn {
		return "", errors.New("sign in before downloading invoices")
	}
	if !found {
		return "", errors.New("invoice does not belong to the signed-in account")
	}
	if a.dodo == nil {
		return "", errors.New("Dodo Payments is not configured")
	}
	paymentID, err := a.dodo.paymentIDForInvoice(context.Background(), invoice)
	if err != nil {
		return "", err
	}
	pdf, err := a.dodo.paymentInvoicePDF(context.Background(), paymentID)
	if err != nil {
		return "", fmt.Errorf("download Dodo invoice: %w", err)
	}
	var hwnd unsafe.Pointer
	if window != nil {
		hwnd = window.HWND()
		window.SetLocked(false)
		window.SetExpanded(false)
	}
	dest, ok := winui.PickSavePDFFile(hwnd, "Sizzie-invoice.pdf")
	if !ok {
		return "", errors.New("cancelled")
	}
	if err := os.WriteFile(dest, pdf, 0o644); err != nil {
		return "", fmt.Errorf("save invoice PDF: %w", err)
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

func (a *App) SetPeekSize(width int, height int) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.SetPeekDimensions(width, height)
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

func (a *App) SuppressHoverUntilExit() {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.SuppressHoverUntilExit()
	}
}

func (a *App) SetOverlayInteractive(active bool) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.SetOverlayInteractive(active)
	}
}

func (a *App) SetArcZone(wingW int, wingH int) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	if w != nil {
		w.SetArcZone(wingW, wingH)
	}
}

func decodeAny(data []byte) (image.Image, string, error) {
	return pipeline.DecodeNormalized(data)
}

func makePreviewImage(img image.Image, maxSide int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxSide && h <= maxSide {
		return img
	}
	nw, nh := maxSide, maxSide
	if w >= h {
		nh = max(1, h*maxSide/w)
	} else {
		nw = max(1, w*maxSide/h)
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.BiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}

func defaultOutputDir() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "Sizzie", "out")
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		return filepath.Join(cfgDir, "Sizzie", "out")
	}
	return filepath.Join(os.TempDir(), "Sizzie", "out")
}
