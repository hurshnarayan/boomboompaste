package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"boomboompaste/internal/clipboard"
	"boomboompaste/internal/pipeline"
	"boomboompaste/internal/winui"
)

const maxBatchWorkers = 2

// BatchFileInput describes a single file queued for batch processing via data URL or local path.
type BatchFileInput struct {
	FileName string `json:"fileName"`
	DataURL  string `json:"dataURL"`
	FilePath string `json:"filePath"`
}

// BatchJob holds runtime progress and results for a single batch image.
type BatchJob struct {
	ID               string           `json:"id"`
	FileName         string           `json:"fileName"`
	SourceWidth      int              `json:"sourceWidth"`
	SourceHeight     int              `json:"sourceHeight"`
	SourceBytes      int              `json:"sourceBytes"`
	Status           string           `json:"status"` // "queued" | "running" | "done" | "error"
	Progress         float64          `json:"progress"`
	Error            string           `json:"error,omitempty"`
	Options          ProcessInput     `json:"options"`
	Result           *pipeline.Result `json:"result,omitempty"`
	SourcePreviewURL string           `json:"sourcePreviewUrl"`
	BeforePreviewURL string           `json:"beforePreviewUrl,omitempty"`
	OutputPreviewURL string           `json:"outputPreviewUrl,omitempty"`
	rawBytes         []byte
	srcPrev          []byte
	beforePrev       []byte
	outPrev          []byte
	rev              int64
	canceled         bool
	cancelFn         context.CancelFunc
}

// BatchSnapshot summarizes the entire batch queue and active item for synchronized views.
type BatchSnapshot struct {
	Jobs       []BatchJob `json:"jobs"`
	ActiveID   string     `json:"activeId,omitempty"`
	Total      int        `json:"total"`
	Queued     int        `json:"queued"`
	Running    int        `json:"running"`
	Done       int        `json:"done"`
	Failed     int        `json:"failed"`
	OverallPct int        `json:"overallPct"`
}

// SaveAllResult reports how many batch files were saved into a chosen directory.
type SaveAllResult struct {
	Count int    `json:"count"`
	Dir   string `json:"dir"`
}

type batchManager struct {
	mu       sync.RWMutex
	nextSeq  int64
	activeID string
	jobs     []*BatchJob
	sem      chan struct{}
	subsMu   sync.Mutex
	subs     map[chan []byte]struct{}
}

func newBatchManager() *batchManager {
	return &batchManager{
		sem:  make(chan struct{}, maxBatchWorkers),
		subs: make(map[chan []byte]struct{}),
	}
}

func (a *App) ensureBatch() *batchManager {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.batch == nil {
		a.batch = newBatchManager()
	}
	return a.batch
}

// GetBatch returns the current batch queue snapshot.
func (a *App) GetBatch() BatchSnapshot {
	return a.batchSnapshot()
}

// PickBatchFiles opens a multi-file OS picker and queues all selected images concurrently.
func (a *App) PickBatchFiles(opts ProcessInput) (BatchSnapshot, error) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()

	var hwnd unsafe.Pointer
	if w != nil {
		hwnd = w.HWND()
		w.SetLocked(false)
		w.SetExpanded(false)
	}

	paths, ok := winui.PickOpenImageFiles(hwnd)
	if !ok || len(paths) == 0 {
		return a.batchSnapshot(), fmt.Errorf("cancelled")
	}
	inputs := make([]BatchFileInput, 0, len(paths))
	for _, p := range paths {
		inputs = append(inputs, BatchFileInput{
			FileName: filepath.Base(p),
			FilePath: p,
		})
	}
	return a.AddBatchFiles(inputs, opts)
}

// AddBatchFiles decodes, enqueues, and immediately starts background workers for all input images.
func (a *App) AddBatchFiles(inputs []BatchFileInput, opts ProcessInput) (BatchSnapshot, error) {
	if len(inputs) == 0 {
		return a.batchSnapshot(), fmt.Errorf("no files provided")
	}
	bm := a.ensureBatch()

	var created []*BatchJob
	for _, in := range inputs {
		var raw []byte
		var err error
		name := strings.TrimSpace(in.FileName)
		if in.DataURL != "" {
			raw, err = decodeDataURL(in.DataURL)
		} else if in.FilePath != "" {
			raw, err = os.ReadFile(in.FilePath)
			if name == "" {
				name = filepath.Base(in.FilePath)
			}
		} else {
			continue
		}
		if err != nil || len(raw) == 0 {
			continue
		}
		if name == "" {
			name = "image.png"
		}
		sw, sh, _, srcPrev, err := encodeSourcePreview(raw)
		if err != nil {
			continue
		}

		bm.mu.Lock()
		bm.nextSeq++
		id := fmt.Sprintf("job-%d-%d", time.Now().UnixMilli()%100000, bm.nextSeq)
		job := &BatchJob{
			ID:               id,
			FileName:         name,
			SourceWidth:      sw,
			SourceHeight:     sh,
			SourceBytes:      len(raw),
			Status:           "queued",
			Progress:         0,
			Options:          opts,
			SourcePreviewURL: fmt.Sprintf("%spreview/job/%s/source?v=1", a.baseURL, id),
			rawBytes:         raw,
			srcPrev:          srcPrev,
			rev:              1,
		}
		bm.jobs = append(bm.jobs, job)
		bm.activeID = id
		bm.mu.Unlock()
		created = append(created, job)
	}

	if len(created) == 0 {
		return a.batchSnapshot(), fmt.Errorf("no supported images found")
	}

	snap := a.batchSnapshot()
	a.broadcastBatch(snap)

	for _, job := range created {
		go a.runBatchJob(job)
	}
	return snap, nil
}

// RerunBatchJob re-processes a single batch job with the provided options and optional next variation pass.
func (a *App) RerunBatchJob(jobID string, opts ProcessInput, nextVariation bool) (BatchSnapshot, error) {
	bm := a.ensureBatch()
	bm.mu.Lock()
	var target *BatchJob
	for _, j := range bm.jobs {
		if j.ID == jobID {
			target = j
			break
		}
	}
	if target == nil {
		bm.mu.Unlock()
		return a.batchSnapshot(), fmt.Errorf("batch item not found")
	}
	if target.Status == "running" {
		bm.mu.Unlock()
		return a.batchSnapshot(), nil
	}
	if nextVariation {
		opts.Variation = target.Options.Variation + 1
	} else {
		opts.Variation = 0
	}
	target.Options = opts
	target.Status = "queued"
	target.Progress = 0
	target.Error = ""
	bm.activeID = target.ID
	bm.mu.Unlock()

	snap := a.batchSnapshot()
	a.broadcastBatch(snap)
	go a.runBatchJob(target)
	return snap, nil
}

// SelectBatchJob focuses a job as active center card in the Ferris wheel and syncs single clipboard state.
func (a *App) SelectBatchJob(jobID string) BatchSnapshot {
	bm := a.ensureBatch()
	bm.mu.Lock()
	for _, j := range bm.jobs {
		if j.ID == jobID {
			bm.activeID = j.ID
			break
		}
	}
	bm.mu.Unlock()
	snap := a.batchSnapshot()
	a.broadcastBatch(snap)
	return snap
}

// RemoveBatchJob removes a non-running item from the batch queue.
func (a *App) RemoveBatchJob(jobID string) BatchSnapshot {
	bm := a.ensureBatch()
	bm.mu.Lock()
	filtered := bm.jobs[:0]
	for _, j := range bm.jobs {
		if j.ID == jobID && j.Status != "running" {
			continue
		}
		filtered = append(filtered, j)
	}
	bm.jobs = filtered
	if bm.activeID == jobID {
		if len(bm.jobs) > 0 {
			bm.activeID = bm.jobs[len(bm.jobs)-1].ID
		} else {
			bm.activeID = ""
		}
	}
	bm.mu.Unlock()
	snap := a.batchSnapshot()
	a.broadcastBatch(snap)
	return snap
}

// ClearBatchDone clears completed and errored items while leaving queued/running items active.
func (a *App) ClearBatchDone() BatchSnapshot {
	bm := a.ensureBatch()
	bm.mu.Lock()
	kept := bm.jobs[:0]
	activeAlive := false
	for _, j := range bm.jobs {
		if j.Status == "queued" || j.Status == "running" {
			kept = append(kept, j)
			if j.ID == bm.activeID {
				activeAlive = true
			}
		}
	}
	bm.jobs = kept
	if !activeAlive {
		if len(bm.jobs) > 0 {
			bm.activeID = bm.jobs[0].ID
		} else {
			bm.activeID = ""
		}
	}
	bm.mu.Unlock()
	snap := a.batchSnapshot()
	a.broadcastBatch(snap)
	return snap
}

// CopyBatchJob places a finished batch job's output image onto the clipboard.
func (a *App) CopyBatchJob(jobID string) error {
	job := a.findBatchJob(jobID)
	if job == nil || job.Result == nil || job.Result.OutputPath == "" {
		return fmt.Errorf("item has no processed output yet")
	}
	return clipboard.CopyFile(job.Result.OutputPath)
}

// SaveBatchJob prompts for a file location and writes a specific finished batch output.
func (a *App) SaveBatchJob(jobID string) (string, error) {
	job := a.findBatchJob(jobID)
	if job == nil || job.Result == nil {
		return "", fmt.Errorf("item has no processed output yet")
	}
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()
	var hwnd unsafe.Pointer
	if w != nil {
		hwnd = w.HWND()
		w.SetLocked(false)
		w.SetExpanded(false)
	}
	suggested := filepath.Base(job.Result.OutputPath)
	dest, ok := winui.PickSaveImageFile(hwnd, suggested, job.Result.OutputFormat)
	if !ok {
		return "", fmt.Errorf("cancelled")
	}
	if err := os.WriteFile(dest, job.Result.EncodedBytes, 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

// RevealBatchJob highlights a finished batch output in Finder / Explorer.
func (a *App) RevealBatchJob(jobID string) error {
	job := a.findBatchJob(jobID)
	if job == nil || job.Result == nil || job.Result.OutputPath == "" {
		return fmt.Errorf("item has no processed output yet")
	}
	return winui.RevealInExplorer(job.Result.OutputPath)
}

// SaveAllBatch prompts for a folder and exports every completed batch file into it.
func (a *App) SaveAllBatch() (SaveAllResult, error) {
	a.mu.RLock()
	w := a.window
	a.mu.RUnlock()

	var hwnd unsafe.Pointer
	if w != nil {
		hwnd = w.HWND()
		w.SetLocked(false)
		w.SetExpanded(false)
	}
	dir, ok := winui.PickOutputFolder(hwnd)
	if !ok || dir == "" {
		return SaveAllResult{}, fmt.Errorf("cancelled")
	}

	bm := a.ensureBatch()
	bm.mu.RLock()
	jobs := append([]*BatchJob(nil), bm.jobs...)
	bm.mu.RUnlock()

	saved := 0
	for idx, j := range jobs {
		if j.Status != "done" || j.Result == nil || len(j.Result.EncodedBytes) == 0 {
			continue
		}
		base := strings.TrimSuffix(filepath.Base(j.FileName), filepath.Ext(j.FileName))
		if base == "" {
			base = fmt.Sprintf("image_%d", idx+1)
		}
		outName := fmt.Sprintf("%s_%dx%d.%s", base, j.Result.OutputWidth, j.Result.OutputHeight, j.Result.OutputFormat)
		outPath := filepath.Join(dir, outName)
		if _, err := os.Stat(outPath); err == nil {
			outPath = filepath.Join(dir, fmt.Sprintf("%s_%d_%dx%d.%s", base, idx+1, j.Result.OutputWidth, j.Result.OutputHeight, j.Result.OutputFormat))
		}
		if err := os.WriteFile(outPath, j.Result.EncodedBytes, 0o644); err == nil {
			saved++
		}
	}
	if saved == 0 {
		return SaveAllResult{}, fmt.Errorf("no completed items to export")
	}
	_ = winui.RevealInExplorer(dir)
	return SaveAllResult{Count: saved, Dir: dir}, nil
}

// ApplyRuleToBatch re-queues every idle/finished item in the batch with new rule & options.
func (a *App) ApplyRuleToBatch(opts ProcessInput) BatchSnapshot {
	bm := a.ensureBatch()
	bm.mu.Lock()
	var toRun []*BatchJob
	for _, j := range bm.jobs {
		if j.Status == "running" {
			continue
		}
		o := opts
		o.Variation = 0
		j.Options = o
		j.Status = "queued"
		j.Progress = 0
		j.Error = ""
		toRun = append(toRun, j)
	}
	bm.mu.Unlock()

	snap := a.batchSnapshot()
	a.broadcastBatch(snap)
	for _, j := range toRun {
		go a.runBatchJob(j)
	}
	return snap
}

// CancelBatch cancels every queued or running batch item cleanly.
func (a *App) CancelBatch() BatchSnapshot {
	bm := a.ensureBatch()
	var cancels []context.CancelFunc
	bm.mu.Lock()
	for _, j := range bm.jobs {
		if j.Status == "queued" || j.Status == "running" {
			j.canceled = true
			if j.cancelFn != nil {
				cancels = append(cancels, j.cancelFn)
			}
			if j.Status == "queued" {
				j.Status = "error"
				j.Error = "Canceled"
			}
		}
	}
	bm.mu.Unlock()
	for _, fn := range cancels {
		fn()
	}
	snap := a.batchSnapshot()
	a.broadcastBatch(snap)
	return snap
}

func (a *App) findBatchJob(jobID string) *BatchJob {
	bm := a.ensureBatch()
	bm.mu.RLock()
	defer bm.mu.RUnlock()
	for _, j := range bm.jobs {
		if j.ID == jobID {
			return j
		}
	}
	return nil
}

func (a *App) runBatchJob(job *BatchJob) {
	bm := a.ensureBatch()
	bm.sem <- struct{}{}
	defer func() { <-bm.sem }()

	bm.mu.Lock()
	if job.canceled {
		job.Status = "error"
		job.Error = "Canceled"
		bm.mu.Unlock()
		a.broadcastBatch(a.batchSnapshot())
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	job.cancelFn = cancel
	job.Status = "running"
	job.Progress = 2
	opts := job.Options
	raw := job.rawBytes
	name := job.FileName
	bm.mu.Unlock()
	defer func() {
		cancel()
		bm.mu.Lock()
		job.cancelFn = nil
		bm.mu.Unlock()
	}()
	a.broadcastBatch(a.batchSnapshot())

	lastPct := 0
	res, err := a.processor.Process(ctx, pipeline.Request{
		InputBytes:  raw,
		FileName:    name,
		RuleText:    opts.RuleText,
		ModelID:     opts.ModelID,
		UpscaleMode: opts.UpscaleMode,
		FitMode:     opts.FitMode,
		FocusX:      opts.FocusX,
		FocusY:      opts.FocusY,
		PreCrop:     opts.PreCrop,
		RotateDeg:   opts.RotateDeg,
		RemoveBG:    opts.RemoveBG,
		FaceRestore: opts.FaceRestore,
		Variation:   opts.Variation,
		TTAMode:     opts.TTAMode,
		Progress: func(pct float64) {
			p := int(pct)
			if p > lastPct+4 || (p >= 99 && lastPct < 99) {
				lastPct = p
				bm.mu.Lock()
				job.Progress = pct
				bm.mu.Unlock()
				a.broadcastBatch(a.batchSnapshot())
			}
		},
	})

	if err != nil {
		bm.mu.Lock()
		job.Status = "error"
		if job.canceled || errors.Is(err, context.Canceled) {
			job.Error = "Canceled"
		} else {
			job.Error = err.Error()
		}
		job.Progress = 100
		bm.mu.Unlock()
		a.broadcastBatch(a.batchSnapshot())
		return
	}

	var outPrev, beforePrev []byte
	if outImg, _, decErr := decodeAny(res.EncodedBytes); decErr == nil {
		prev := makePreviewImage(outImg, 900)
		var buf bytes.Buffer
		if png.Encode(&buf, prev) == nil {
			outPrev = buf.Bytes()
		}
	}
	if res.BeforeImage != nil {
		prev := makePreviewImage(res.BeforeImage, 900)
		var buf bytes.Buffer
		if png.Encode(&buf, prev) == nil {
			beforePrev = buf.Bytes()
		}
	}

	bm.mu.Lock()
	job.rev++
	ver := job.rev
	job.Status = "done"
	job.Progress = 100
	job.Error = ""
	job.Result = &res
	job.outPrev = outPrev
	job.beforePrev = beforePrev
	job.OutputPreviewURL = fmt.Sprintf("%spreview/job/%s/output?v=%d", a.baseURL, job.ID, ver)
	job.BeforePreviewURL = fmt.Sprintf("%spreview/job/%s/before?v=%d", a.baseURL, job.ID, ver)
	bm.mu.Unlock()

	snap := a.batchSnapshot()
	a.broadcastBatch(snap)
}

func (a *App) batchSnapshot() BatchSnapshot {
	bm := a.ensureBatch()
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	out := BatchSnapshot{
		Jobs:     make([]BatchJob, 0, len(bm.jobs)),
		ActiveID: bm.activeID,
		Total:    len(bm.jobs),
	}
	sumPct := 0.0
	for _, j := range bm.jobs {
		cp := *j
		out.Jobs = append(out.Jobs, cp)
		switch j.Status {
		case "queued":
			out.Queued++
		case "running":
			out.Running++
			sumPct += j.Progress
		case "done":
			out.Done++
			sumPct += 100
		case "error":
			out.Failed++
			sumPct += 100
		}
	}
	if out.Total > 0 {
		out.OverallPct = int(sumPct / float64(out.Total))
	}
	return out
}

func (a *App) broadcastBatch(snap BatchSnapshot) {
	payload, err := json.Marshal(snap)
	if err != nil {
		return
	}
	bm := a.ensureBatch()
	bm.subsMu.Lock()
	for ch := range bm.subs {
		select {
		case ch <- payload:
		default:
			// Drop stale frame if slow client already has an unread update queued.
		}
	}
	bm.subsMu.Unlock()
}

func (a *App) handleBatchEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")

	bm := a.ensureBatch()
	ch := make(chan []byte, 16)
	bm.subsMu.Lock()
	bm.subs[ch] = struct{}{}
	bm.subsMu.Unlock()
	defer func() {
		bm.subsMu.Lock()
		delete(bm.subs, ch)
		bm.subsMu.Unlock()
	}()

	// Send initial snapshot right away so newly opened detached windows hydrate cleanly.
	if initData, err := json.Marshal(a.batchSnapshot()); err == nil {
		_, _ = fmt.Fprintf(w, "data: %s\n\n", initData)
		flusher.Flush()
	}

	keepAlive := time.NewTicker(20 * time.Second)
	defer keepAlive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-keepAlive.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func (a *App) handleJobPreview(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/preview/job/")
	parts := strings.Split(trimmed, "/")
	if len(parts) < 2 {
		http.NotFound(w, r)
		return
	}
	jobID, kind := parts[0], parts[1]
	bm := a.ensureBatch()
	bm.mu.RLock()
	var data []byte
	for _, j := range bm.jobs {
		if j.ID == jobID {
			switch kind {
			case "source":
				data = j.srcPrev
			case "before":
				data = j.beforePrev
			case "output":
				data = j.outPrev
			}
			break
		}
	}
	bm.mu.RUnlock()
	if len(data) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}
