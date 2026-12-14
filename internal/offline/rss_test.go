// rss_test.go — the 16k RSS measurement (openspec add-offline-report
// task 4): the spec's memory law is "16k results ≤ 512 MB" — the
// synthesizer's snapshot dominates RSS (the scratch DB adds zero RAM),
// so the measurement covers the full offline path: generate → boot →
// serve → the synthesis-heavy reads (results pages, per-result
// documents, the report mount's data files).
//
// GATED on TESTORAMA_OFFLINE_RSS=1: 16k results ingest in ~tens of
// seconds and the measurement needs Linux's VmHWM — it is a
// deliberate, opt-in measurement (the spec's "measured"), not a
// per-commit gate; the always-on suites cover the machinery at small
// scale. Run: TESTORAMA_OFFLINE_RSS=1 just testf TestOfflineRSS
// ./internal/offline
package offline

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"testing"
)

// rssBudgetBytes is the spec's ceiling: 512 MB.
const rssBudgetBytes = 512 << 20

func TestOfflineRSS16k(t *testing.T) {
	if os.Getenv("TESTORAMA_OFFLINE_RSS") != "1" {
		t.Skip("opt-in measurement: set TESTORAMA_OFFLINE_RSS=1 (16k ingest + synthesis, ~1 min)")
	}
	dir := t.TempDir()
	if err := Generate(dir, FixtureOptions{Results: 16_000, Seed: 20260105}); err != nil {
		t.Fatalf("generate 16k: %v", err)
	}
	s, err := Boot(context.Background(), dir, BootOptions{NoSweep: true})
	if err != nil {
		t.Fatalf("boot 16k: %v", err)
	}
	defer s.Close()
	ln, err := s.Listen(t.Context())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	get := func(p string) {
		t.Helper()
		resp, err := http.Get(ln.Base + p)
		if err != nil {
			t.Fatalf("GET %s: %v", p, err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close() // a read-side close of a test response: the body was read to its end; the close only releases the connection (fix-lint-gosec, R-LG-2)
		if resp.StatusCode != 200 {
			t.Fatalf("GET %s: %d", p, resp.StatusCode)
		}
	}
	// the synthesis-heavy reads: three results pages, the grouped tree,
	// the search index, one per-result document, history-trend
	base := "/api/v1/projects/" + ProjectID + "/testruns/" + s.TestRun
	for _, p := range []string{
		base + "/results?limit=500&offset=0",
		base + "/results?limit=500&offset=8000",
		base + "/results?limit=500&offset=15500",
		base + "/results/tree?group_by=suite",
		"/testruns/" + s.TestRun + "/report/awesome/widgets/default/search-index.json",
		"/testruns/" + s.TestRun + "/report/awesome/widgets/default/tree.json",
		"/testruns/" + s.TestRun + "/report/awesome/data/history-trend.json",
	} {
		get(p)
	}
	// one per-result document (the snapshot's per-result derivation)
	get(base + "/results?limit=1")
	var ids struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	resp, err := http.Get(ln.Base + base + "/results?limit=1")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close() // a read-side close of a test response: the body was read to its end; the close only releases the connection (fix-lint-gosec, R-LG-2)
	if err := json.Unmarshal(body, &ids); err != nil || len(ids.Data) == 0 {
		t.Fatalf("no result ids: %s", body)
	}
	get(base + "/results/" + ids.Data[0].ID + "/document")

	peak, ok := peakRSS()
	if !ok {
		t.Skip("peak RSS not readable on this platform (Linux VmHWM)")
	}
	// slog (not just t.Log): the number is the spec's deliverable — it
	// must be visible without -v in every future run of this gate.
	slog.Info("offline 16k RSS measurement", "peak_rss_bytes", peak,
		"peak_rss", human(peak), "budget", human(rssBudgetBytes))
	t.Logf("peak RSS after 16k offline boot + synthesis: %s (budget %s)",
		human(peak), human(rssBudgetBytes))
	if peak > rssBudgetBytes {
		t.Fatalf("peak RSS %d bytes (%s) exceeds the 512 MB budget", peak, human(peak))
	}
}

// peakRSS reads the process's high-water mark (Linux /proc/self/status
// VmHWM — the honest "was it ever over budget" number, not a spot
// sample).
func peakRSS() (int64, bool) {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0, false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if after, ok := strings.CutPrefix(line, "VmHWM:"); ok {
			var kb int64
			if _, err := fmt.Sscanf(strings.TrimSpace(after), "%d kB", &kb); err == nil {
				return kb * 1024, true
			}
		}
	}
	return 0, false
}

func human(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.0f MB", float64(n)/(1<<20))
	default:
		return fmt.Sprintf("%.0f MB", float64(n)/(1<<20))
	}
}
