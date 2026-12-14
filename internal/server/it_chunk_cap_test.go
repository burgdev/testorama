// Batch-cap + landed-hash-probe e2e (openspec change add-chunked-uploads,
// Block 5 B5-01b/B5-02): the upload routes refuse an over-cap decoded
// batch with a 400 that names the cap, carries X-Max-Batch-Files, and
// points the client at chunking; the landed-hash probe route answers
// the run's landed subset for the CLI's resume seam.
package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// capResults builds n result files (distinct historyIds) for cap probes.
func capResults(n int) map[string][]byte {
	files := map[string][]byte{}
	for i := 0; i < n; i++ {
		files[fmt.Sprintf("cap-%04d-result.json", i)] = []byte(fmt.Sprintf(
			`{"historyId":"cap-h-%d","name":"cap %d","fullName":"Cap.case%d","status":"passed","start":1000,"stop":1500}`,
			i, i, i))
	}
	return files
}

// TestUploadRouteBatchCap pins B5-01b at the route: a decoded batch
// above limits.max_batch_files is refused 400 batch-too-large with the
// cap named, the chunking guidance, and the X-Max-Batch-Files header; a
// batch at the cap ingests normally. Route-level (not only the ingest
// options) so the knob hot-reloads through the limits manager.
func TestUploadRouteBatchCap(t *testing.T) {
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Limits.MaxBatchFiles = 5
	})
	// The project-level lane (zip POST — the CLI's transport).
	over := capResults(6)
	resp, body := e.postZip(t, "/api/v1/projects/capped/uploads?testrun_ref=cap%231", buildZip(t, over), nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("over-cap zip batch status = %d, want 400 (body %v)", resp.StatusCode, body)
	}
	if body["error"] != "batch-too-large" {
		t.Fatalf("code = %v, want batch-too-large", body["error"])
	}
	msg := fmt.Sprint(body["message"], body["guidance"])
	if !strings.Contains(msg, "5") || !strings.Contains(strings.ToLower(msg), "chunk") {
		t.Fatalf("envelope must name the cap (5) and the chunking remedy: %v", body)
	}
	if got := resp.Header.Get("X-Max-Batch-Files"); got != "5" {
		t.Fatalf("X-Max-Batch-Files = %q, want 5", got)
	}
	// Multipart transport answers the same refusal (curl-style dir upload).
	resp2, body2 := e.postMultipart(t, "/api/v1/projects/capped/uploads?testrun_ref=cap%231", over, nil)
	if resp2.StatusCode != http.StatusBadRequest || body2["error"] != "batch-too-large" {
		t.Fatalf("over-cap multipart = %d %v, want 400 batch-too-large", resp2.StatusCode, body2["error"])
	}
	// Nothing landed from the refusals.
	if n := e.countTestRuns(t, "capped"); n != 0 {
		t.Fatalf("refused batches created %d runs, want 0", n)
	}
	// At exactly the cap: normal ingest.
	resp3, body3 := e.postZip(t, "/api/v1/projects/capped/uploads?testrun_ref=cap%232", buildZip(t, capResults(5)), nil)
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("at-cap batch status = %d, want 200 (body %v)", resp3.StatusCode, body3)
	}
}

// TestUploadRouteBatchCapZeroUncapped: a hand-built config without the
// knob (0) keeps the classic uncapped lane — the cap is opt-in at the
// route layer for embedders/tests; production fills the default via
// config resolution.
func TestUploadRouteBatchCapZeroUncapped(t *testing.T) {
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Limits.MaxBatchFiles = 0
	})
	resp, _ := e.postZip(t, "/api/v1/projects/uncapped/uploads?testrun_ref=uc%231", buildZip(t, capResults(9)), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("uncapped route refused a 9-file batch: %d", resp.StatusCode)
	}
}

// TestLandedHashesRoute pins the resume seam's HTTP shape: the probe
// answers the landed subset of a hash set for the named run, refuses a
// foreign/unknown run with 404, and rejects malformed hashes with 400.
func TestLandedHashesRoute(t *testing.T) {
	e := newEnv(t, nil)
	files := capResults(2)
	resp, body := e.postZip(t, "/api/v1/projects/lh/uploads?testrun_ref=lh%231", buildZip(t, files), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("seed batch: %d (%v)", resp.StatusCode, body)
	}
	runID, _ := body["testrunId"].(string)
	if runID == "" {
		t.Fatalf("seed ack missing testrunId: %v", body)
	}
	hashes := []string{sha256Hex(files["cap-0000-result.json"]), sha256Hex(files["cap-0001-result.json"]), strings.Repeat("cd", 32)}

	probe := map[string]any{"hashes": hashes}
	pb, _ := json.Marshal(probe)
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/lh/testruns/"+runID+"/uploads/landed", bytes.NewReader(pb))
	req.Header.Set("Content-Type", "application/json")
	presp, pbody := e.do(t, req)
	if presp.StatusCode != http.StatusOK {
		t.Fatalf("probe status = %d (%v)", presp.StatusCode, pbody)
	}
	landed, _ := pbody["landed"].([]any)
	if len(landed) != 2 {
		t.Fatalf("probe answered %d landed hashes, want 2: %v", len(landed), pbody)
	}
	got := map[string]bool{}
	for _, h := range landed {
		if s, ok := h.(string); ok {
			got[s] = true
		}
	}
	if !got[hashes[0]] || !got[hashes[1]] || got[hashes[2]] {
		t.Fatalf("probe answered wrong subset: %v", got)
	}

	// Unknown run: 404 envelope.
	req2, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/lh/testruns/run_nope/uploads/landed",
		bytes.NewReader(pb))
	req2.Header.Set("Content-Type", "application/json")
	resp2, body2 := e.do(t, req2)
	if resp2.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown run probe = %d, want 404 (%v)", resp2.StatusCode, body2)
	}

	// Malformed hash: 400.
	bad, _ := json.Marshal(map[string]any{"hashes": []string{"not-a-hash"}})
	req3, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/lh/testruns/"+runID+"/uploads/landed", bytes.NewReader(bad))
	req3.Header.Set("Content-Type", "application/json")
	resp3, body3 := e.do(t, req3)
	if resp3.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed hash probe = %d, want 400 (%v)", resp3.StatusCode, body3)
	}
}

// countTestRuns is the landed-nothing guard helper.
func (e *env) countTestRuns(t *testing.T, project string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/"+project+"/testruns?limit=100", nil)
	resp, body := e.do(t, req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("testruns list: %d", resp.StatusCode)
	}
	items, _ := body["items"].([]any)
	return len(items)
}
