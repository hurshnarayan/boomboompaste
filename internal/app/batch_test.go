package app

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strings"
	"testing"
	"time"

	"boomboompaste/internal/ui"
)

func makeBatchTestDataURL(c color.RGBA) string {
	img := image.NewRGBA(image.Rect(0, 0, 120, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 120; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestBatchQueueConcurrentAndSSE(t *testing.T) {
	a, err := NewApp(ui.Assets)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer a.Close()

	// Subscribe to SSE /events/batch before enqueueing jobs.
	sseResp, err := http.Get(a.BaseURL() + "events/batch")
	if err != nil {
		t.Fatalf("SSE connect: %v", err)
	}
	defer sseResp.Body.Close()

	lineCh := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(sseResp.Body)
		for sc.Scan() {
			txt := sc.Text()
			if strings.HasPrefix(txt, "data: ") {
				select {
				case lineCh <- txt:
				default:
				}
			}
		}
	}()

	inputs := []BatchFileInput{
		{FileName: "a.png", DataURL: makeBatchTestDataURL(color.RGBA{220, 60, 60, 255})},
		{FileName: "b.png", DataURL: makeBatchTestDataURL(color.RGBA{60, 200, 90, 255})},
		{FileName: "c.png", DataURL: makeBatchTestDataURL(color.RGBA{60, 100, 230, 255})},
		{FileName: "d.png", DataURL: makeBatchTestDataURL(color.RGBA{230, 180, 40, 255})},
	}

	snap, err := a.AddBatchFiles(inputs, ProcessInput{
		RuleText:    "40x40 50kb jpg",
		UpscaleMode: "off",
	})
	if err != nil {
		t.Fatalf("AddBatchFiles: %v", err)
	}
	if snap.Total != 4 {
		t.Fatalf("expected 4 jobs, got %d", snap.Total)
	}

	// Wait up to 8s for all 4 concurrent batch jobs to finish.
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		cur := a.GetBatch()
		if cur.Done == 4 && cur.Running == 0 && cur.Queued == 0 {
			snap = cur
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if snap.Done != 4 {
		t.Fatalf("batch did not finish in time: done=%d running=%d queued=%d failed=%d", snap.Done, snap.Running, snap.Queued, snap.Failed)
	}

	// Verify SSE pushed at least initial + update events.
	select {
	case msg := <-lineCh:
		if !strings.Contains(msg, `"jobs"`) {
			t.Fatalf("unexpected SSE payload: %s", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("expected SSE batch event")
	}

	// Verify preview HTTP route works for completed job output.
	first := snap.Jobs[0]
	if first.OutputPreviewURL == "" || first.Result == nil || !first.Result.AllPassed {
		t.Fatalf("unexpected first job result: %+v", first)
	}
	prevResp, err := http.Get(first.OutputPreviewURL)
	if err != nil || prevResp.StatusCode != http.StatusOK {
		t.Fatalf("preview output fetch failed: err=%v resp=%v", err, prevResp)
	}
	prevResp.Body.Close()

	// Test RerunBatchJob with variation bump + ClearBatchDone.
	if _, err := a.RerunBatchJob(first.ID, first.Options, true); err != nil {
		t.Fatalf("RerunBatchJob: %v", err)
	}
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		cur := a.GetBatch()
		if cur.Done == 4 && cur.Running == 0 && cur.Queued == 0 {
			snap = cur
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if snap.Jobs[0].Options.Variation != 1 {
		t.Fatalf("expected Variation=1 after rerun, got %d", snap.Jobs[0].Options.Variation)
	}

	// Test ApplyRuleToBatch re-queues every item under the updated spec.
	snap = a.ApplyRuleToBatch(ProcessInput{
		RuleText:    "60x60 50kb png",
		UpscaleMode: "off",
	})
	deadline = time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		cur := a.GetBatch()
		if cur.Done == 4 && cur.Running == 0 && cur.Queued == 0 {
			snap = cur
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if snap.Done != 4 || snap.Jobs[1].Result == nil || snap.Jobs[1].Result.OutputWidth != 60 || snap.Jobs[1].Result.OutputFormat != "png" {
		t.Fatalf("ApplyRuleToBatch did not update all jobs: done=%d job1=%+v", snap.Done, snap.Jobs[1])
	}

	cleared := a.ClearBatchDone()
	if cleared.Total != 0 {
		t.Fatalf("expected empty batch after ClearBatchDone, got %d", cleared.Total)
	}
}
