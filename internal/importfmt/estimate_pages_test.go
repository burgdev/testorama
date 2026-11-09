package importfmt

// estimate_pages_test.go — the estimate honesty fixes (openspec
// add-import-parallel): a listing walk that cannot list a subtree
// keeps counting the rest and NEVER claims exactness on a partial
// count (the single-page undercount bug), and a static report's
// projection accounts for attachments by sampling (the ~757-vs-16.9k
// progress-denominator lie).

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// unlistableSubdirServer serves a listing tree where "blocked/" returns
// a page that is not a parseable listing: root and "good/" list fine.
func unlistableSubdirServer(t *testing.T) *httptest.Server {
	t.Helper()
	page := func(entries ...string) string {
		var b strings.Builder
		b.WriteString("<html><body><table>")
		for _, e := range entries {
			fmt.Fprintf(&b, "<tr><td><a href=\"%s\">%s</a></td></tr>", e, e)
		}
		b.WriteString("</table></body></html>")
		return b.String()
	}
	mux := map[string]string{
		"/": page("good/", "blocked/", "root-result.json"),
		"/good/": page(
			"good-one-result.json", "good-two-result.json",
			"good-three-result.json", "good-four-result.json"),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := mux[r.URL.Path]; ok {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(body))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/blocked/") || r.URL.Path == "/blocked" {
			// A directory page that is not a listing: parseListing must
			// reject it, and the estimate must skip the subtree — never
			// abort the count at the first bad page.
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html><body><h1>custom UI</h1></body></html>"))
			return
		}
		// Files (root-result.json, good/*.json) serve minimal bodies.
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"uuid":"x","name":"x","status":"passed"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestEstimateListingSkipsUnlistableSubdirs: one unlistable subtree
// must not freeze the projection at a partial count that claims to be
// exact — the walk counts every listable page, marks the result ~ and
// names the gap.
func TestEstimateListingSkipsUnlistableSubdirs(t *testing.T) {
	srv := unlistableSubdirServer(t)
	est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Transport != KindListing {
		t.Fatalf("transport = %s", est.Transport)
	}
	// root-result.json + the four good/ files; blocked/'s contents are
	// unknown (skipped, honest) — NOT zero and NOT silently missing.
	if est.Files != 5 {
		t.Fatalf("files = %d, want 5 (root + good/, blocked/ skipped)", est.Files)
	}
	if est.FilesExact {
		t.Fatal("a partial listing walk must be marked approximate (~)")
	}
	if est.Bytes != -1 {
		t.Fatalf("bytes = %d, want unknown (skipped subtree never seen)", est.Bytes)
	}
	if est.BytesExact {
		t.Fatal("bytes must not claim exactness while a subtree was skipped")
	}
	joined := strings.Join(est.Notes, "\n")
	if !strings.Contains(joined, "1 subdirectories") {
		t.Fatalf("notes must name the unlistable subtree count: %q", joined)
	}
}

// staticA2ReportDir builds an allure2 static-report fixture: n cases,
// each referencing refsPerCase distinct attachment sources from a
// test-stage step (the shape emitResult/collectRefs walk).
func staticA2ReportDir(t *testing.T, n, refsPerCase int) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel string, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", `<html><body>shell</body></html>`)
	write("widgets/summary.json", `{"total":0}`)
	var uids strings.Builder
	uids.WriteString("[")
	for i := 0; i < n; i++ {
		uid := fmt.Sprintf("case-%02d", i)
		if i > 0 {
			uids.WriteString(",")
		}
		fmt.Fprintf(&uids, `{"uid":%q}`, uid)
		var atts strings.Builder
		for j := 0; j < refsPerCase; j++ {
			if j > 0 {
				atts.WriteString(",")
			}
			fmt.Fprintf(&atts, `{"source":"att-%02d-%02d.png","name":"a","type":"image/png"}`, i, j)
		}
		write(fmt.Sprintf("data/test-cases/%s.json", uid), fmt.Sprintf(
			`{"uid":%q,"name":"case %d","status":"passed","time":{"start":1,"stop":2},`+
				`"testStage":{"steps":[{"name":"s","status":"passed","attachments":[%s]}]}}`,
			uid, i, atts.String()))
	}
	uids.WriteString("]")
	write("data/suites.json", uids.String())
	return dir
}

// TestEstimateStaticReportProjectsAttachments: the static-report
// estimate must sample the index's cases and project attachments —
// the index counts CASES, the import fetches cases × attachments (the
// ~757-vs-16.9k undercount) — staying ~-marked with the sampling
// evidence in the notes.
func TestEstimateStaticReportProjectsAttachments(t *testing.T) {
	const cases, perCase = 6, 3
	srv := staticServer(t, staticA2ReportDir(t, cases, perCase))
	est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Transport != "static-report" {
		t.Fatalf("transport = %s", est.Transport)
	}
	// Sample = first estimateSampleCases index entries × 3 refs each
	// → 6 cases + 6×3 = 24 projected files.
	want := int64(cases + cases*perCase)
	if est.Files != want {
		t.Fatalf("files = %d, want %d (sampled projection %d cases × (1 + %d attachments))",
			est.Files, want, cases, perCase)
	}
	if est.FilesExact {
		t.Fatal("a sampled projection must be marked approximate (~)")
	}
	joined := strings.Join(est.Notes, "\n")
	if !strings.Contains(joined, "sampled 4 cases") {
		t.Fatalf("notes must carry the sampling evidence: %q", joined)
	}
}

// TestEstimateStaticReportA3ProjectsAttachments: the allure3 twin —
// test-results.json ids × sampled live (non-missed) attachment links.
func TestEstimateStaticReportA3ProjectsAttachments(t *testing.T) {
	const cases, perCase = 5, 2
	dir := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", `<html><body>shell</body></html>`)
	var idx strings.Builder
	idx.WriteString(`{"byId":{`)
	for i := 0; i < cases; i++ {
		id := fmt.Sprintf("r-%02d", i)
		if i > 0 {
			idx.WriteString(",")
		}
		fmt.Fprintf(&idx, `%q:{}`, id)
		var links strings.Builder
		for j := 0; j < perCase; j++ {
			if j > 0 {
				links.WriteString(",")
			}
			fmt.Fprintf(&links, `{"type":"attachment","link":{"id":"h-%02d-%02d","ext":".png","name":"a"}}`, i, j)
		}
		write(fmt.Sprintf("data/test-results/%s.json", id), fmt.Sprintf(
			`{"id":%q,"name":"case %d","status":"passed","steps":[%s]}`, id, i, links.String()))
	}
	idx.WriteString("}}")
	write("test-results.json", idx.String())

	srv := staticServer(t, dir)
	est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Transport != "static-report" {
		t.Fatalf("transport = %s", est.Transport)
	}
	want := int64(cases + cases*perCase)
	if est.Files != want {
		t.Fatalf("files = %d, want %d (sampled projection %d × (1 + %d live links))",
			est.Files, want, cases, perCase)
	}
	if est.FilesExact {
		t.Fatal("a sampled projection must be marked approximate (~)")
	}
}

// TestEstimateStaticReportNoSamplesResultsOnly: when sampling yields
// nothing (case files unreadable or OVER the sample read cap), the
// projection carries RESULTS and never a results count masquerading as
// a file total — Files goes UNKNOWN (the owner's ~757-files line vs
// 3,398 actual files was exactly this conflation), Results keeps the
// honest index count, approximate.
func TestEstimateStaticReportNoSamplesResultsOnly(t *testing.T) {
	t.Run("unreadable", func(t *testing.T) {
		dir := staticA2ReportDir(t, 3, 3)
		// Break the case files: the index names them, the host 500s them.
		if err := os.RemoveAll(filepath.Join(dir, "data", "test-cases")); err != nil {
			t.Fatal(err)
		}
		srv := staticServer(t, dir)
		est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if est.Files != -1 {
			t.Fatalf("files = %d, want unknown (no measurable density — a case count as files would lie)", est.Files)
		}
		if est.Results != 3 || est.ResultsExact {
			t.Fatalf("results = %d (exact=%v), want ~3", est.Results, est.ResultsExact)
		}
	})
	t.Run("over-cap sample excluded", func(t *testing.T) {
		dir := staticA2ReportDir(t, 3, 3)
		// One case file over the sample read cap (SniffBytes × 16 = 1
		// MiB with defaults): ReadFile's typed cap error must exclude the
		// sample — never parse a truncated body, never guess a density.
		p := filepath.Join(dir, "data", "test-cases", "case-00.json")
		big := append([]byte(`{"uid":"case-00","name":"big","status":"passed","pad":"`),
			bytes.Repeat([]byte("x"), 2<<20)...)
		big = append(big, []byte(`"}`)...)
		if err := os.WriteFile(p, big, 0o644); err != nil {
			t.Fatal(err)
		}
		srv := staticServer(t, dir)
		est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
		if err != nil {
			t.Fatal(err)
		}
		// case-00 excluded by the cap; cases 01/02 sample at 3 refs each
		// → density 3.0 extrapolated over ALL 3 cases: 3 + 3×3 = 12
		// (the exclusion shows in the note's "sampled 2 cases").
		if est.Files != 3+3*3 {
			t.Fatalf("files = %d, want 12 (density 3.0 from 2 honest samples over 3 cases)", est.Files)
		}
		joined := strings.Join(est.Notes, "\n")
		if !strings.Contains(joined, "sampled 2 cases") {
			t.Fatalf("notes must show the over-cap sample was excluded: %q", joined)
		}
	})
}
