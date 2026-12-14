// smoke_test.go — the REAL-smoke fixture writer (openspec
// add-offline-report task 4 verify): gated on
// TESTORAMA_OFFLINE_FIXTURE_OUT=<dir>, writes a deterministic fixture
// tree for manual smoke runs (tmux TUI, report --export) without any
// raw go-run helpers. Not a test in the assertion sense — it exists so
// the smoke lane can build its input through the same generator the
// perf suites use, via just testf.
package offline

import (
	"fmt"
	"os"
	"testing"
)

func TestWriteSmokeFixture(t *testing.T) {
	out := os.Getenv("TESTORAMA_OFFLINE_FIXTURE_OUT")
	if out == "" {
		t.Skip("smoke helper: set TESTORAMA_OFFLINE_FIXTURE_OUT=<dir> (and optional TESTORAMA_OFFLINE_FIXTURE_RESULTS=n)")
	}
	n := 120
	if v := os.Getenv("TESTORAMA_OFFLINE_FIXTURE_RESULTS"); v != "" {
		if _, err := fmt.Sscan(v, &n); err != nil || n < 1 {
			t.Fatalf("TESTORAMA_OFFLINE_FIXTURE_RESULTS must be a positive number, got %q", v)
		}
	}
	if err := Generate(out, FixtureOptions{Results: n, Seed: 4242}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	t.Logf("smoke fixture written: %s (%d results)", out, n)
}
