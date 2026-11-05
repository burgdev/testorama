package importfmt

// parallel_perf_test.go — the perf smoke that justifies the change
// (openspec add-import-parallel): ~2k files over an httptest listing
// with 20ms artificial per-file latency. Serial floor = 2000 × 20ms =
// 40s (the shape of the user's 23-minute LAN import); the pooled walk
// at the default 6 workers must land under the build's budget (8s
// norace / 12s race — see the two budget files), a ≥5x speedup, with
// real concurrency observed server-side.

import (
	"net/http/httptest"
	"testing"
	"time"
)

// perfSmokeBudget is the smoke's wall-clock budget, set by the two
// build-tagged init files (race 20s, norace 8s) — the value, not a
// function, so the tagged files declare no duplicate symbol.
var perfSmokeBudget time.Duration

func TestImportPerfSmoke2000Files(t *testing.T) {
	const (
		files = 2000
		perRp = 20 * time.Millisecond
	)
	m := newMemListing(files, func(string) time.Duration { return perRp })
	srv := httptest.NewServer(m.handler(t))
	t.Cleanup(srv.Close)

	start := time.Now()
	order := emissionOrder(t, srv.URL, DefaultImportConcurrency)
	elapsed := time.Since(start)

	if len(order) != files {
		t.Fatalf("emitted %d files, want %d", len(order), files)
	}
	if mx := m.maxInflight(); mx < 3 {
		t.Fatalf("max concurrent file fetches = %d, want >= 3 (pool not parallel)", mx)
	}
	serial := time.Duration(files) * perRp
	if elapsed > perfSmokeBudget {
		t.Fatalf("pooled import of %d files @%v each took %v (budget %v; serial floor %v)",
			files, perRp, elapsed, perfSmokeBudget, serial)
	}
	t.Logf("perf smoke: %d files @%v latency — pooled(%d) %v vs serial floor %v (%.1fx), max in-flight %d",
		files, perRp, DefaultImportConcurrency, elapsed, serial,
		float64(serial)/float64(elapsed), m.maxInflight())
}
