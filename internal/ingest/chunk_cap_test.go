package ingest

// chunk_cap_test.go — add-chunked-uploads (Block 5 B5-01b/B5-02/B5-06's
// cheap half), the ingest seam side:
//
//   - the batch cap: Options.MaxBatchFiles refuses an over-cap batch with
//     400 batch-too-large naming the cap + chunking guidance (B5-01b);
//   - LandedHashes: the resume seam answers the run's landed content
//     hashes (stored rows only — noop shadow rows never landed);
//   - batch.ingested: every committed batch emits exactly one summary
//     outbox event with counts (B5-06's additive half).

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// TestBatchCapRefusesOverCapBatch: an over-cap batch is refused BEFORE
// any work (the cap is the first guard after the cheap sanity checks),
// the envelope names the cap and the chunking guidance, and a batch at
// exactly the cap ingests normally.
func TestBatchCapRefusesOverCapBatch(t *testing.T) {
	s := newBareService(t)
	s.opt.MaxBatchFiles = 3
	ctx := context.Background()

	files := []FileInput{
		mkResult("cap-one", "cap-1", "passed"),
		mkResult("cap-two", "cap-2", "passed"),
		mkResult("cap-three", "cap-3", "passed"),
		mkResult("cap-four", "cap-4", "passed"),
	}
	_, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "capped", ExternalRef: "cap#1", Files: files,
	})
	if aerr == nil {
		t.Fatal("an over-cap batch must be refused, got success")
	}
	if aerr.Status != 400 {
		t.Fatalf("status = %d, want 400 (got %+v)", aerr.Status, aerr)
	}
	if aerr.Code != "batch-too-large" {
		t.Fatalf("code = %q, want batch-too-large", aerr.Code)
	}
	if !strings.Contains(aerr.Message, "3") {
		t.Fatalf("message must name the cap (3): %q", aerr.Message)
	}
	if !strings.Contains(aerr.Message+""+aerr.Guidance, "chunk") {
		t.Fatalf("guidance must name the chunking remedy: msg=%q guidance=%q",
			aerr.Message, aerr.Guidance)
	}
	if aerr.BatchCap != 3 {
		t.Fatalf("BatchCap = %d, want 3 (the machine-readable cap for the X-Max-Batch-Files header)", aerr.BatchCap)
	}
	// Nothing landed: the refusal preceded any staging.
	var n int
	if err := s.db.Read.QueryRowContext(ctx,
		s.db.Rebind(`SELECT COUNT(*) FROM testruns WHERE project_id = 'capped'`)).Scan(&n); err != nil || n != 0 {
		t.Fatalf("refused batch must not create runs (count=%d err=%v)", n, err)
	}

	// At exactly the cap: normal ingest.
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "capped", ExternalRef: "cap#2", Files: files[:3],
	})
	if aerr != nil {
		t.Fatalf("a batch at exactly the cap must ingest: %d %s", aerr.Status, aerr.Message)
	}
	if res == nil || len(res.Files) != 3 {
		t.Fatalf("at-cap batch outcome wrong: %+v", res)
	}
}

// TestBatchCapZeroMeansUncapped: the zero value keeps every embedded
// constructor and legacy test shape working — no cap unless wired.
func TestBatchCapZeroMeansUncapped(t *testing.T) {
	s := newBareService(t) // Options.MaxBatchFiles unset
	files := make([]FileInput, 7)
	for i := range files {
		files[i] = mkResult(fmt.Sprintf("uncapped-%d", i), fmt.Sprintf("uc-%d", i), "passed")
	}
	if _, aerr := s.IngestBatch(context.Background(), "", BatchRequest{
		Project: "uncapped", ExternalRef: "uc#1", Files: files,
	}); aerr != nil {
		t.Fatalf("uncapped service refused a 7-file batch: %d %s", aerr.Status, aerr.Message)
	}
}

// TestLandedHashesAnswersStoredOnly: the probe returns exactly the
// hashes whose bytes landed in the named run — a noop shadow row (a
// re-POST of already-landed content) never counts, and another run's
// identical content stays invisible (the per-run identity law).
func TestLandedHashesAnswersStoredOnly(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()

	first := mkResult("lh-one", "lh-1", "passed")
	second := mkResult("lh-two", "lh-2", "failed")
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "lh", ExternalRef: "lh#1", Files: []FileInput{first, second},
	})
	if aerr != nil {
		t.Fatalf("seed batch: %d %s", aerr.Status, aerr.Message)
	}
	byName := map[string]string{}
	for _, oc := range res.Files {
		byName[oc.Filename] = oc.Hash
	}
	hOne, hTwo := byName["lh-one-result.json"], byName["lh-two-result.json"]
	if hOne == "" || hTwo == "" || hOne == hTwo {
		t.Fatalf("fixture hashes missing/colliding: %v", byName)
	}

	// A re-POST of landed content (same bytes) is a noop shadow row —
	// the probe must still answer the hash (it LANDED once) — and a
	// THIRD file's fresh content joins the landed set only after it
	// stores. The probe's contract is: stored-row hashes of THIS run.
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "lh", ExternalRef: "lh#1", Files: []FileInput{first},
	}); aerr != nil {
		t.Fatalf("re-POST: %d %s", aerr.Status, aerr.Message)
	}

	landed, aerr := s.LandedHashes(ctx, "", "lh", res.TestRunID, []string{hOne, hTwo, strings.Repeat("ab", 32)})
	if aerr != nil {
		t.Fatalf("LandedHashes: %v", aerr)
	}
	set := map[string]bool{}
	for _, h := range landed {
		set[h] = true
	}
	if !set[hOne] || !set[hTwo] {
		t.Fatalf("probe must answer both landed hashes, got %v (want %s,%s)", landed, hOne, hTwo)
	}
	if set[strings.Repeat("ab", 32)] {
		t.Fatal("a never-landed hash must not be answered")
	}

	// Another run, same content: the probe stays per-run scoped — run
	// two's probe answers the hash too (it stored there), which is the
	// identity law (fix-upload-dedup: the dir/run is the boundary).
	r2, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "lh", ExternalRef: "lh#2", Files: []FileInput{first},
	})
	if aerr != nil {
		t.Fatalf("second run: %d %s", aerr.Status, aerr.Message)
	}
	landed2, aerr := s.LandedHashes(ctx, "", "lh", r2.TestRunID, []string{hOne, hTwo})
	if aerr != nil {
		t.Fatalf("LandedHashes (run two): %v", aerr)
	}
	if len(landed2) != 1 || landed2[0] != hOne {
		t.Fatalf("run two's probe = %v, want exactly [%s] (its own landing only)", landed2, hOne)
	}
}

// TestLandedHashesUnknownRun: the probe on a run that does not exist
// answers the run-not-found envelope, not an empty set (a resume against
// a typo'd ref must be loud).
func TestLandedHashesUnknownRun(t *testing.T) {
	s := newBareService(t)
	_, aerr := s.LandedHashes(context.Background(), "", "lh", "run_does_not_exist",
		[]string{strings.Repeat("ab", 32)})
	if aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown run must answer 404, got %+v", aerr)
	}
}

// TestBatchIngestedEvent: every committed batch emits exactly ONE
// batch.ingested outbox event carrying the batch id, the file/result
// counts and the run's counters (B5-06's additive summary half).
func TestBatchIngestedEvent(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "ev", ExternalRef: "ev#1",
		Files: []FileInput{mkResult("ev-one", "ev-1", "passed"), mkResult("ev-two", "ev-2", "failed")},
	})
	if aerr != nil {
		t.Fatalf("seed: %d %s", aerr.Status, aerr.Message)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT payload FROM event_outbox WHERE testrun_id = ? AND event_type = 'batch.ingested'`),
		res.TestRunID)
	if err != nil {
		t.Fatalf("outbox query: %v", err)
	}
	defer rows.Close()
	var payloads []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			t.Fatalf("scan: %v", err)
		}
		payloads = append(payloads, p)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(payloads) != 1 {
		t.Fatalf("batch.ingested events = %d, want exactly 1 (payloads: %v)", len(payloads), payloads)
	}
	var ev struct {
		Batch  string `json:"batch"`
		Files  int    `json:"files"`
		Result int    `json:"results"`
		Counts struct {
			Total int `json:"total"`
		} `json:"counters"`
	}
	if err := json.Unmarshal([]byte(payloads[0]), &ev); err != nil {
		t.Fatalf("payload not the summary shape: %v (%s)", err, payloads[0])
	}
	if ev.Batch != res.BatchID || ev.Files != 2 || ev.Result != 2 || ev.Counts.Total != 2 {
		t.Fatalf("summary payload wrong: %+v (batch %s)", ev, res.BatchID)
	}
}

// guard: model import stays used if fixtures change shape.
var _ = model.DefaultOrgID

// TestBatchCapLiveFnWinsAndTracksRaise (the chunking review's must-fix):
// the hot-reloadable promise holds at the SEAM — a runtime RAISE (or a
// 0-uncap) through MaxBatchFilesFn reaches every check, not just the
// routes. The static int stays the embedder fallback; the Fn wins.
func TestBatchCapLiveFnWinsAndTracksRaise(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := []FileInput{
		mkResult("live-one", "live-1", "passed"),
		mkResult("live-two", "live-2", "passed"),
		mkResult("live-three", "live-3", "passed"),
	}
	// The static int says 2 (a stale boot snapshot); the live Fn says 10
	// (a reload RAISE) — the Fn must win.
	s.opt.MaxBatchFiles = 2
	s.opt.MaxBatchFilesFn = func() int { return 10 }
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "livecap", ExternalRef: "live#raise", Files: files,
	}); aerr != nil {
		t.Fatalf("3 files under the RAISED live cap (10) must pass, got %d %s", aerr.Status, aerr.Code)
	}
	// Reload back DOWN to 2: the same seam now refuses.
	s.opt.MaxBatchFilesFn = func() int { return 2 }
	_, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "livecap", ExternalRef: "live#lower", Files: files,
	})
	if aerr == nil || aerr.Code != "batch-too-large" || aerr.BatchCap != 2 {
		t.Fatalf("the lowered live cap (2) must refuse at the seam: %+v", aerr)
	}
	// Reload to 0 (uncapped): the seam accepts again.
	s.opt.MaxBatchFilesFn = func() int { return 0 }
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "livecap", ExternalRef: "live#uncap", Files: files,
	}); aerr != nil {
		t.Fatalf("the 0-uncap live view must accept: %d %s", aerr.Status, aerr.Code)
	}
}
