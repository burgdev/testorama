// fixture_test.go — the deterministic 16k fixture generator (openspec
// add-offline-report task 5): same seed → byte-identical tree, the
// shapes ingest + synthesis need (steps, nested steps, attachments,
// retries, labels), and the offline boot consumes it end to end.
package offline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestFixtureDeterministic(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	if err := Generate(a, FixtureOptions{Results: 40, Seed: 42}); err != nil {
		t.Fatalf("generate a: %v", err)
	}
	if err := Generate(b, FixtureOptions{Results: 40, Seed: 42}); err != nil {
		t.Fatalf("generate b: %v", err)
	}
	ha, hb := treeHash(t, a), treeHash(t, b)
	if ha != hb {
		t.Fatal("same seed produced different trees")
	}
	// a different seed must differ (a seed is the fixture's identity)
	c := t.TempDir()
	if err := Generate(c, FixtureOptions{Results: 40, Seed: 43}); err != nil {
		t.Fatal(err)
	}
	if treeHash(t, c) == ha {
		t.Fatal("different seed produced the identical tree")
	}
}

func TestFixtureShape(t *testing.T) {
	dir := t.TempDir()
	const n = 200
	if err := Generate(dir, FixtureOptions{Results: n, Seed: 7}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	results, atts := 0, 0
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		switch {
		case strings.HasSuffix(e.Name(), "-result.json"):
			results++
		case strings.Contains(e.Name(), "-attachment."):
			atts++
		}
	}
	if results != n {
		t.Fatalf("result files = %d, want %d", results, n)
	}
	if atts < n {
		t.Fatalf("attachment files = %d, want >= %d (one log per result)", atts, n)
	}
	for _, ctx := range []string{"executor.json", "environment.properties"} {
		if _, err := os.Stat(filepath.Join(dir, ctx)); err != nil {
			t.Errorf("missing %s: %v", ctx, err)
		}
	}
	// one result file carries the full shape: steps (nested on every
	// third), attachments, labels, deterministic status details
	raw, err := os.ReadFile(filepath.Join(dir, entries[0].Name())) //nolint:gosec // G304: the test's own generated tree (a t.TempDir() the fixture generator filled) joined with an entry name ReadDir listed from it (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"steps"`, `"attachments"`, `"labels"`, `"suite"`, `"parameters"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("result file lacks %s", want)
		}
	}
}

// TestFixtureBootsOffline: the generator's output is INGESTABLE — the
// offline boot classifies, streams and finishes a run over it (the
// generator exists to feed exactly this path).
func TestFixtureBootsOffline(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(dir, FixtureOptions{Results: 60, Seed: 99}); err != nil {
		t.Fatal(err)
	}
	s, err := Boot(context.Background(), dir, BootOptions{NoSweep: true})
	if err != nil {
		t.Fatalf("boot: %v", err)
	}
	defer s.Close()
	if s.Counts.Total == 0 || s.TestRun == "" {
		t.Fatalf("empty boot: %+v", s.Counts)
	}
	if s.Report.Results != 60 {
		t.Fatalf("report results = %d, want 60", s.Report.Results)
	}
}

// treeHash fingerprints a directory tree (name+bytes) for determinism.
func treeHash(t *testing.T, root string) string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, rel := range paths {
		h.Write([]byte(rel))
		b, err := os.ReadFile(filepath.Join(root, rel)) //nolint:gosec // G304: the test's own generated tree and rel a relative path of the test's own WalkDir over it (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatal(err)
		}
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))
}
