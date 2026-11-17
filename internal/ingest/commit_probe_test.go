package ingest

// commit_probe_test.go — fix-b5-tier3's Go-level probe (B5-01c, the tx
// diet): the 50k shape driven through IngestBatch directly against a
// file-backed SQLite DB, printing PER-CHUNK commit walls so the batch
// transaction's slimming has a measured before/after at the same shape
// (every gain compounds across chunks). Env-gated so CI never pays for
// it: TESTORAMA_TIER3_PROBE=1 enables; optional TESTORAMA_TIER3_N /
// TESTORAMA_TIER3_CHUNK resize the shape for quick curve points.
//
//	TESTORAMA_TIER3_PROBE=1 go test -run TestTier3CommitProbe ./internal/ingest -v -timeout 30m
//
// (+ -cpuprofile cpu.out for the named-seams pass). The shape mirrors
// block5-gen-results.mjs's Run B: 50,000 DISTINCT-case results (unique
// historyId per result), 6 labels, 3 steps, failures carry message+trace,
// 1 attachment every 8 results — the judgment's prime-suspect shape for
// the per-testcase fan.
import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// tier3ResultJSON builds one allure2 single-result file body — the same
// field shape the .mjs generator emits (distinct historyId/name per i).
func tier3ResultJSON(i int) []byte {
	const suites = 40
	suite := fmt.Sprintf("com.acme.suite%d.api", i/(50000/suites))
	name := fmt.Sprintf("test_case_%05d_verifies_the_%s_flow", i,
		[]string{"cart", "auth", "search", "billing", "inventory"}[i%5])
	status := []string{"passed", "passed", "passed", "passed", "failed",
		"failed", "broken", "skipped", "unknown"}[i%9]
	start := int64(1794000000000 + i*137)
	stop := start + 120 + int64(i%900)
	failing := status == "failed" || status == "broken"
	type sd struct {
		Message string `json:"message,omitempty"`
		Trace   string `json:"trace,omitempty"`
	}
	details := sd{}
	if failing {
		details = sd{
			Message: fmt.Sprintf("AssertionError: expected status 200 but got %d at %s\n    at %s.%s:42", 500+i%3, name, suite, name),
			Trace: fmt.Sprintf("org.opentest4j.AssertionFailedError: expected status 200 but got %d\n\tat com.acme.StepDefs.assertOk(StepDefs.java:%d)\n\tat %s.Runner.run(Runner.java:%d)",
				500+i%3, 40+i%50, suite, 10+i%90),
		}
	} else if status == "skipped" {
		details = sd{Message: "Assumption failed: feature flag off"}
	}
	r := map[string]any{
		"uuid":          fmt.Sprintf("a1b2c3d4e5f6%08x", i),
		"historyId":     fmt.Sprintf("hist-tier3-%d", i),
		"name":          name,
		"testCaseId":    fmt.Sprintf("tc-tier3-%d", i),
		"fullName":      suite + "." + name,
		"status":        status,
		"statusDetails": details,
		"stage":         "finished",
		"steps": []map[string]any{
			{"name": "Prepare fixture", "status": "passed", "stage": "finished", "start": start, "stop": start + 40, "attachments": []any{}},
			{"name": "Call endpoint", "status": failingStatus(failing), "stage": "finished", "start": start + 40, "stop": start + 90,
				"statusDetails": map[string]any{}, "attachments": []any{}},
			{"name": "Verify response", "status": "passed", "stage": "finished", "start": start + 90, "stop": stop,
				"statusDetails": map[string]any{}, "attachments": []any{}},
		},
		"attachments": []any{},
		"parameters": []map[string]any{
			{"name": "browser", "value": []string{"chrome", "firefox"}[i%2]},
			{"name": "env", "value": []string{"staging", "prod", "dev"}[i%3]},
		},
		"labels": []map[string]any{
			{"name": "suite", "value": suite},
			{"name": "story", "value": fmt.Sprintf("story-%d", (i/7)%25)},
			{"name": "severity", "value": []string{"critical", "blocker", "minor", "normal", "trivial"}[i%5]},
			{"name": "thread", "value": fmt.Sprintf("pool-1-thread-%d", i%16)},
			{"name": "host", "value": "ci-runner-07"},
			{"name": "framework", "value": "pytest"},
		},
		"links": []any{},
		"start": start, "stop": stop,
	}
	if i%8 == 0 {
		r["attachments"] = []map[string]any{{
			"name": "response-body", "type": "text/plain",
			"source": fmt.Sprintf("a1b2c3d4e5f6%08x-attachment.txt", i),
		}}
	}
	b, _ := json.Marshal(r)
	return b
}

func failingStatus(failing bool) string {
	if failing {
		return "failed"
	}
	return "passed"
}

func envInt(name string, def int) int {
	if v := os.Getenv(name); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}

// TestTier3CommitProbe: N distinct-case results (default 50,000) in
// chunks of 2,000 files (the shipped CLI default), all against ONE
// testrun — the chunked Run B shape. Prints each chunk's IngestBatch
// wall plus p50/p95/max and the total, so a slimming's per-chunk delta
// is directly readable. Gated: skip unless TESTORAMA_TIER3_PROBE=1.
func TestTier3CommitProbe(t *testing.T) {
	if os.Getenv("TESTORAMA_TIER3_PROBE") == "" {
		t.Skip("probe: set TESTORAMA_TIER3_PROBE=1 (fix-b5-tier3 evidence)")
	}
	n := envInt("TESTORAMA_TIER3_N", 50000)
	chunk := envInt("TESTORAMA_TIER3_CHUNK", 2000)

	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "probe.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() { _ = d.Close() }()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	s := NewService(d, st, Options{AutoCreateProjects: true})

	// Pre-build all file inputs once (generation cost stays out of the
	// per-chunk walls): result files + one attachment file per 8 results.
	files := make([]FileInput, 0, n+n/8)
	atts := 0
	for i := 0; i < n; i++ {
		files = append(files, FileInput{
			Name:    fmt.Sprintf("a1b2c3d4e5f6%08x-result.json", i),
			Content: tier3ResultJSON(i),
		})
		if i%8 == 0 {
			body := fmt.Sprintf("HTTP/1.1 200 OK\nx-request-id: req-%d\n\n{\"ok\":true,\"i\":%d,\"blob\":\"%s\"}\n",
				i, i, strings.Repeat("x", 400))
			files = append(files, FileInput{
				Name:    fmt.Sprintf("a1b2c3d4e5f6%08x-attachment.txt", i),
				Content: []byte(body),
			})
			atts++
		}
	}
	t.Logf("shape: %d results + %d attachments = %d files, chunk=%d", n, atts, len(files), chunk)

	var runID string
	var walls []float64
	totalStart := time.Now()
	for start := 0; start < len(files); start += chunk {
		end := start + chunk
		if end > len(files) {
			end = len(files)
		}
		part := files[start:end]
		req := BatchRequest{Project: "tier3-probe", ExternalRef: "tier3#1",
			Live: true, Files: part, AutoCreateProject: true}
		if runID != "" {
			req.TestRunID, req.ExternalRef = runID, ""
		}
		t0 := time.Now()
		res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, req)
		w := time.Since(t0).Seconds()
		if aerr != nil {
			t.Fatalf("chunk %d..%d: %d %s (%s)", start, end, aerr.Status, aerr.Message, aerr.Code)
		}
		if runID == "" {
			runID = res.TestRunID
		}
		walls = append(walls, w)
		t.Logf("chunk %02d (files %6d-%6d): %7.2fs  total=%d", len(walls), start, end, w, res.Counts.Total)
	}
	total := time.Since(totalStart).Seconds()

	sorted := append([]float64(nil), walls...)
	sort.Float64s(sorted)
	pct := func(p float64) float64 { return sorted[min(len(sorted)-1, int(p/100*float64(len(sorted))))] }
	sum := 0.0
	for _, w := range walls {
		sum += w
	}
	t.Logf("TOTAL wall %.1fs | chunks=%d sum=%.1fs p50=%.2fs p95=%.2fs max=%.2fs avg=%.2fs",
		total, len(walls), sum, pct(50), pct(95), sorted[len(sorted)-1], sum/float64(len(walls)))
}
