// Slice-2 visual groundwork tests (openspec add-metric-history): the
// per-result detail annotation (the metrics-table read that lets the UI
// pane + tier-2 shell augmentation offer series views without touching
// attachment blobs — surviving raw pruning by construction) and the shell
// augmentation script contract (rides the existing nonce'd shim script;
// the vendored viewer stays byte-identical).
package reports_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/reports"
)

// metricsFiles is a minimal allure2 batch whose result carries one metric
// attachment (long CSV carrier) — extraction is enabled per-project via
// the metrics_config row inserted by the test.
func metricsFiles() map[string][]byte {
	result := []byte(`{
		"uuid": "aa11a3e-3333-4bbb-9002-0000000000bb",
		"historyId": "hist-slice2-1",
		"testCaseId": "tc-slice2-1",
		"name": "device boots",
		"fullName": "Slice2.device boots",
		"status": "passed",
		"stage": "finished",
		"start": 1767139200000,
		"stop": 1767139209000,
		"labels": [{ "name": "env", "value": "staging" }],
		"attachments": [
			{ "name": "boot", "source": "att-boot.csv", "type": "text/csv" }
		]
	}`)
	return map[string][]byte{
		"00-slice2-result.json": result,
		"att-boot.csv":          []byte("metric,value,unit,device\nboot_ms,1234,ms,SN-42\n"),
	}
}

// seedMetricsProject enables auto extraction (metrics_config row) before
// ingesting the batch — the extraction hook reads the toggle at ingest.
func seedMetricsProject(t *testing.T, e *rEnv, project string) string {
	t.Helper()
	if _, err := e.db.Write.ExecContext(e.ctx,
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1000)`, project, project); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	if _, err := e.db.Write.ExecContext(e.ctx,
		`INSERT INTO metrics_config (project_id, mode, dims_json, updated_at) VALUES (?, 'auto', '[{"key":"device","class":"identity"}]', 1)`,
		project); err != nil {
		t.Fatalf("seed metrics config: %v", err)
	}
	res, aerr := e.svc.IngestBatch(e.ctx, ingest.BatchRequest{
		Project: project, ExternalRef: "run-slice2", Files: fileInputs(metricsFiles())})
	if aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	return res.TestRunID
}

func fileInputs(m map[string][]byte) []ingest.FileInput {
	out := make([]ingest.FileInput, 0, len(m))
	for name, content := range m {
		out = append(out, ingest.FileInput{Name: name, Content: content})
	}
	return out
}

// torBlock is the annotation shape inside data/test-results/{id}.json.
type torBlock struct {
	Project string `json:"project"`
	CaseID  string `json:"caseId"`
	Metrics []struct {
		Name string `json:"name"`
		Unit string `json:"unit"`
		Type string `json:"type"`
	} `json:"metrics"`
}

func resultDetail(t *testing.T, snap *reports.Snapshot, id string) (map[string]any, torBlock) {
	t.Helper()
	raw, err := snap.Data("data/test-results/" + id + ".json")
	if err != nil {
		t.Fatalf("result detail %s: %v", id, err)
	}
	var detail map[string]any
	if err := json.Unmarshal(raw, &detail); err != nil {
		t.Fatalf("result detail %s: %v", id, err)
	}
	var tor torBlock
	if b, ok := detail["testorama"]; ok {
		bs, _ := json.Marshal(b)
		_ = json.Unmarshal(bs, &tor)
	}
	return detail, tor
}

// TestResultDetailMetricAnnotation: every per-result detail carries a
// testorama block — the metric-producing result lists its extracted
// metrics (name/unit/type from the metrics table), metric-free results
// carry an empty (non-null) list, and the derived per-result snapshot
// (the pane's mount) preserves the block.
func TestResultDetailMetricAnnotation(t *testing.T) {
	e := newReportEnv(t)
	testRun := seedMetricsProject(t, e, "p-slice2")
	snap := e.build(testRun)

	var with *torBlock
	for _, r := range snap.Latest {
		detail, tor := resultDetail(t, snap, r.ID)
		if detail["id"] != r.ID {
			t.Fatalf("detail id mismatch: %v vs %s", detail["id"], r.ID)
		}
		if tor.Project != "p-slice2" {
			t.Errorf("annotation project = %q, want p-slice2", tor.Project)
		}
		if tor.CaseID != r.CaseID {
			t.Errorf("annotation caseId = %q, want %s", tor.CaseID, r.CaseID)
		}
		if m, ok := detail["testorama"].(map[string]any); !ok {
			t.Fatalf("testorama block must be a JSON object, got %T", detail["testorama"])
		} else if _, ok := m["metrics"].([]any); !ok {
			t.Fatalf("testorama.metrics must be a JSON array, got %T", m["metrics"])
		}
		if len(tor.Metrics) == 1 {
			w := tor.Metrics[0]
			if w.Name != "boot_ms" || w.Unit != "ms" || w.Type != "number" {
				t.Errorf("metric ref = %+v, want boot_ms/ms/number", w)
			}
			with = &tor
		}
	}
	if with == nil {
		t.Fatal("no result carried metric refs — extraction or annotation missing")
	}
	// Fixture ingests exactly one result; a second seed run proves the
	// empty path only if more results exist — assert directly instead:
	// the annotation array exists on EVERY detail (null would break
	// client contracts even when empty).
	for _, r := range snap.Latest {
		_, tor := resultDetail(t, snap, r.ID)
		if tor.Metrics == nil {
			t.Errorf("result %s: metrics list must marshal as [], not null", r.ID)
		}
	}

	// The per-result snapshot (the single-test pane's mount) keeps the
	// annotation for the chosen attempt.
	latest := snap.Latest[0]
	rs, err := reports.NewSynthesizer(e.db, e.st).ResultSnapshotFor(e.ctx, "", testRun, latest.ID)
	if err != nil {
		t.Fatalf("result snapshot: %v", err)
	}
	_, tor := resultDetail(t, rs, latest.ID)
	if len(tor.Metrics) != 1 || tor.Metrics[0].Name != "boot_ms" {
		t.Fatalf("per-result snapshot lost the annotation: %+v", tor.Metrics)
	}
}

// TestShellMetricsAugmentation pins the tier-2 contract: the augmentation
// script rides the existing nonce'd shim script (the shell stays exactly
// 4 inline scripts + the vendored bundle), carries the fetch-hook +
// iframe injection, and the vendored viewer tree stays byte-identical —
// no vendored file may contain the augmentation marker.
func TestShellMetricsAugmentation(t *testing.T) {
	page := string(reports.ShellHTML(reports.ShellOptions{
		ReportName: "aug", ReportUUID: "run-1", Nonce: "n0nce0123",
	}))

	// Augmentation present, riding the shim script (same <script> block).
	for _, want := range []string{
		"window.allure = window.allure || {};",
		"__testoramaMetrics",
		"test-results",
		"data-tor-metrics-panel",
		"/metrics",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("augmentation script missing %q", want)
		}
	}

	// Bounds & staleness (metric-s2 review F5): the known-result registry
	// is size-capped with FIFO eviction, and the data-tor-metrics marker
	// is re-checked against the CURRENT rid (an in-place viewer patch for a
	// different result tears the stale panel down instead of bailing).
	for _, want := range []string{
		"KNOWN_CAP",                                 // registry bound
		"order.shift()",                             // FIFO eviction under the cap
		"marked === rid",                            // marker re-checked vs current rid
		"removeAttribute('data-tor-metrics')",       // stale marker cleared
		"querySelector('[data-tor-metrics-panel]')", // stale panel removed
		"ASSUMPTION: document.querySelector('h1')",  // h1 first-match documented
	} {
		if !strings.Contains(page, want) {
			t.Errorf("augmentation script missing F5 marker %q", want)
		}
	}
	shimAt := strings.Index(page, "window.allure = window.allure || {};")
	augAt := strings.Index(page, "__testoramaMetrics")
	endAt := strings.Index(page, "</script>\n  <script src=")
	if shimAt < 0 || augAt < 0 || endAt < 0 || !(shimAt < augAt && augAt < endAt) {
		t.Error("augmentation must live inside the shim script block (before the bundle)")
	}

	// Script-tag contract (the it_reports shell assertion, from the
	// reports side): exactly 4 inline (nonce'd) + 1 vendored src.
	if got := strings.Count(page, "<script"); got != 5 {
		t.Errorf("script tags = %d, want 5 (4 inline + the vendored bundle)", got)
	}
	if got := strings.Count(page, `nonce="n0nce0123"`); got != 4 {
		t.Errorf("inline scripts carrying the nonce = %d, want 4", got)
	}

	// No nonce attribute case (callers without a CSP header): the
	// augmentation still rides, zero nonce attrs.
	bare := string(reports.ShellHTML(reports.ShellOptions{ReportName: "aug", ReportUUID: "run-1"}))
	if !strings.Contains(bare, "__testoramaMetrics") {
		t.Error("augmentation missing without a nonce")
	}
	if strings.Contains(bare, " nonce=") {
		t.Error("empty Nonce must emit no nonce attributes")
	}

	// Vendored bytes unchanged: the augmentation marker must appear in
	// the SHELL only, never inside the vendored tree (a fork of the
	// viewer is exactly what this feature must not do).
	names, err := reports.AssetNames()
	if err != nil || len(names) == 0 {
		t.Fatalf("vendored assets: %v (%d)", err, len(names))
	}
	for _, n := range names {
		raw, _, ok := reports.VendoredFile(n)
		if !ok {
			t.Fatalf("vendored file %s missing", n)
		}
		if strings.Contains(string(raw), "__testoramaMetrics") {
			t.Errorf("vendored file %s carries the augmentation marker — the viewer was forked", n)
		}
	}
}
