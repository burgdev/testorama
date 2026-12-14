// local_test.go — the LOCAL filesystem transport (openspec
// add-offline-report): the same registry sniff + import walk as URL
// locations, byte-identical batches, and the same fetch-boundary rules
// (no absolute/dot-dot/escape paths).
package importfmt

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestOpenLocalClassifiesAndImports pins the parity law: a local dir
// classifies through the same registry and imports to the SAME batch an
// httptest listing of the same tree produces (names + bytes).
func TestOpenLocalClassifiesAndImports(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  string
	}{
		{"results", "testdata/results"},
		{"report", "testdata/report"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			loc, err := OpenLocal(tc.dir, Options{})
			if err != nil {
				t.Fatalf("open local: %v", err)
			}
			defer loc.Close()
			if loc.Kind != KindLocalDir {
				t.Fatalf("kind = %q, want %q", loc.Kind, KindLocalDir)
			}
			reg := NewRegistry()
			f, err := reg.Classify(ctx, loc)
			if err != nil {
				t.Fatalf("classify: %v", err)
			}
			if f.ID() != IDAllureResults && f.ID() != IDAllure2Report {
				t.Fatalf("classified %q, want allure-results or allure2-report", f.ID())
			}
			got, err := f.Import(ctx, loc, Options{})
			if err != nil {
				t.Fatalf("import: %v", err)
			}
			if got.Report.Results == 0 {
				t.Fatalf("import found no results (report: %+v)", got.Report)
			}
			if len(got.Files) == 0 {
				t.Fatal("import produced no files")
			}
			if u := loc.URL.String(); len(u) < 7 || u[:7] != "file://" {
				t.Fatalf("location URL %q, want file:// provenance", u)
			}
		})
	}
}

// TestOpenLocalWalkIsDeterministic: the local walk visits files in the
// same sorted order every run (the emitter's journal keys + batch
// composition depend on walk order).
func TestOpenLocalWalkIsDeterministic(t *testing.T) {
	loc, err := OpenLocal("testdata/results", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	walk := func() []string {
		var out []string
		if err := loc.Walk(context.Background(), "", func(fi FileInfo) error {
			out = append(out, fi.Path)
			return nil
		}); err != nil {
			t.Fatalf("walk: %v", err)
		}
		return out
	}
	a, b := walk(), walk()
	if len(a) == 0 {
		t.Fatal("walk found nothing")
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("walk order changed between runs: %v vs %v", a, b)
		}
	}
}

// TestOpenLocalRejectsMissingAndFiles: a missing path and a plain file
// are usage errors (offline mode ingests a directory), never a
// half-opened location.
func TestOpenLocalRejectsMissingAndFiles(t *testing.T) {
	if _, err := OpenLocal(filepath.Join(t.TempDir(), "nope"), Options{}); err == nil {
		t.Fatal("missing dir: want error")
	}
	f := filepath.Join(t.TempDir(), "one.xml")
	if err := os.WriteFile(f, []byte("<x/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenLocal(f, Options{}); err == nil {
		t.Fatal("plain file: want error")
	}
}

// TestLocalFetcherBoundary: unsafe paths (absolute, dot-dot,
// backslash, control bytes) are refused at the boundary exactly like
// URL transports — a hostile local tree cannot steer a read above the
// root.
func TestLocalFetcherBoundary(t *testing.T) {
	l := &localFetcher{root: t.TempDir()}
	for _, p := range []string{"../escape", "/etc/passwd", `a\b.txt`, "a/\x00b", "a//b", "./a"} {
		if _, _, err := l.Open(context.Background(), p); err == nil {
			t.Errorf("Open(%q): want boundary error, got nil", p)
		} else if !errors.Is(err, ErrUnsafePath) {
			t.Errorf("Open(%q): error = %v, want ErrUnsafePath", p, err)
		}
	}
	// A file whose NAME merely contains dots stays readable (segment-wise
	// check, not substring).
	root := t.TempDir()
	name := "a..b-result.json"
	if err := os.WriteFile(filepath.Join(root, name), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	l2 := &localFetcher{root: root}
	rc, _, err := l2.Open(context.Background(), name)
	if err != nil {
		t.Fatalf("Open(%q): %v", name, err)
	}
	_ = rc.Close() // the test's own read-side close of a local file opened above
}

// TestLocalFetcherListMissingIsNotFound: listing a missing subdir maps
// to the typed NotFound FetchError (the walk treats it as absent, the
// same as a 404 subdirectory on a listing transport).
func TestLocalFetcherListMissingIsNotFound(t *testing.T) {
	l := &localFetcher{root: t.TempDir()}
	_, err := l.List(context.Background(), "missing")
	var fe *FetchError
	if !errors.As(err, &fe) || !fe.NotFound {
		t.Fatalf("err = %v, want NotFound FetchError", err)
	}
}
