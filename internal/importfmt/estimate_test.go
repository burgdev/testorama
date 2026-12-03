package importfmt

// estimate_test.go — transport-honest preflight sizing: exact where
// the transport can know (zip central directory over ranges, listings
// with sizes, manifest), approximate where it cannot (static report
// indexes, compressed HEAD totals), refused with projected numbers
// when the projection is over the caps.

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// serveBytesRange serves fixed bytes with full HTTP semantics
// (HEAD, Range requests incl. suffix ranges — what http.ServeContent
// gives and a real artifact host provides).
func serveBytesRange(t *testing.T, contentType string, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// sizedApacheServer emits apache autoindex HTML WITH size cells.
func sizedApacheServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		st, err := os.Stat(p) //nolint:gosec // G703: the test's own fixture server: dir joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (dir the test's own tree) (fix-lint-gosec, R-LG-4)
		if err == nil && !st.IsDir() {
			http.ServeFile(w, r, p) //nolint:gosec // G703: the test's own fixture server: the same joined p, served to the test's own client (fix-lint-gosec, R-LG-4)
			return
		}
		if err != nil || !st.IsDir() {
			http.NotFound(w, r)
			return
		}
		entries, _ := os.ReadDir(p)
		var b strings.Builder
		b.WriteString("<html><body><table>")
		for _, e := range entries {
			href, size := e.Name(), "-"
			info, ierr := e.Info()
			if ierr == nil && !e.IsDir() {
				size = fmt.Sprintf("%d", info.Size())
			} else {
				href += "/"
			}
			fmt.Fprintf(&b,
				"<tr><td><a href=\"%s\">%s</a></td><td>2024-01-15 12:34</td><td>%s</td></tr>",
				href, e.Name(), size)
		}
		b.WriteString("</table></body></html>")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(b.String()))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// dirFileBytes sums the regular-file sizes under dir (skip the marker
// files the generator never writes).
func dirFileBytes(t *testing.T, dir string) (int64, int64) {
	t.Helper()
	var files, sum int64
	err := filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			info, _ := d.Info()
			files++
			sum += info.Size()
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files, sum
}

func TestEstimateZipRangeExact(t *testing.T) {
	src := filepath.Join("testdata", "results")
	files, sum := dirFileBytes(t, src)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writeTestZipTree(t, zw, src)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := serveBytesRange(t, "application/zip", buf.Bytes())
	est, err := EstimateSource(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Transport != KindArchive {
		t.Fatalf("transport = %s", est.Transport)
	}
	if !est.FilesExact || est.Files != files {
		t.Fatalf("files = %d (exact=%v), want exactly %d", est.Files, est.FilesExact, files)
	}
	if !est.BytesExact || est.Bytes != sum {
		t.Fatalf("bytes = %d (exact=%v), want exactly %d", est.Bytes, est.BytesExact, sum)
	}
	if err := est.OverCap(200000, 8<<30); err != nil {
		t.Fatalf("in-cap estimate refused: %v", err)
	}
}

func TestEstimateZipNoRangeHeadOnly(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writeTestZipTree(t, zw, filepath.Join("testdata", "results"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(raw)))
		w.Header().Set("Content-Type", "application/zip")
		if r.Method == http.MethodHead {
			return
		}
		// A no-range server: every GET answers the full body (200).
		_, _ = w.Write(raw)
	}))
	t.Cleanup(srv.Close)

	est, err := EstimateSource(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Files != -1 {
		t.Fatalf("files = %d, want unknown (no ranges)", est.Files)
	}
	if est.Bytes != int64(len(raw)) || est.BytesExact {
		t.Fatalf("bytes = %d (exact=%v), want the compressed HEAD total", est.Bytes, est.BytesExact)
	}
	// A zip bigger than the byte cap still refuses on the compressed
	// total — a lower bound that is over is over.
	over := est.OverCap(200000, int64(len(raw)-1))
	if !errors.Is(over, ErrTooManyBytes) {
		t.Fatalf("over-cap compressed total: %v", over)
	}
}

func TestEstimateTarGZStreamCount(t *testing.T) {
	src := filepath.Join("testdata", "results")
	files, sum := dirFileBytes(t, src)
	raw := makeTgz(t, src, "")
	srv := serveBytesRange(t, "application/gzip", raw)

	est, err := EstimateSource(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !est.FilesExact || est.Files != files {
		t.Fatalf("files = %d (exact=%v), want exactly %d (streamed count)", est.Files, est.FilesExact, files)
	}
	if !est.BytesExact || est.Bytes != sum {
		t.Fatalf("bytes = %d (exact=%v), want exactly %d", est.Bytes, est.BytesExact, sum)
	}
}

func TestEstimateTarGZOverFileCapAborts(t *testing.T) {
	raw := makeTgz(t, filepath.Join("testdata", "results"), "")
	srv := serveBytesRange(t, "application/gzip", raw)
	est, err := EstimateSource(context.Background(), srv.URL, Options{MaxFiles: 1})
	if err != nil {
		t.Fatal(err)
	}
	if est.FilesExact {
		t.Fatal("an aborted stream-count must be marked approximate")
	}
	over := est.OverCap(1, 8<<30)
	if !errors.Is(over, ErrTooManyFiles) {
		t.Fatalf("over-cap count: %v", over)
	}
	if !strings.Contains(over.Error(), "2") {
		t.Fatalf("refusal must carry the projected numbers: %v", over)
	}
}

func TestEstimateListingSizes(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 4)
	files, sum := dirFileBytes(t, dir)

	t.Run("sized listing", func(t *testing.T) {
		srv := sizedApacheServer(t, dir)
		est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !est.FilesExact || est.Files != files {
			t.Fatalf("files = %d (exact=%v), want %d", est.Files, est.FilesExact, files)
		}
		if !est.BytesExact || est.Bytes != sum {
			t.Fatalf("bytes = %d (exact=%v), want %d", est.Bytes, est.BytesExact, sum)
		}
	})

	t.Run("bare listing", func(t *testing.T) {
		srv := apacheServer(t, dir) // no size cells
		est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if !est.FilesExact || est.Files != files {
			t.Fatalf("files = %d (exact=%v), want %d", est.Files, est.FilesExact, files)
		}
		if est.Bytes != -1 {
			t.Fatalf("bytes = %d, want unknown", est.Bytes)
		}
	})
}

func TestEstimateStaticReportApproximate(t *testing.T) {
	srv := staticServer(t, filepath.Join("testdata", "report-static"))
	est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Transport != "static-report" {
		t.Fatalf("transport = %s", est.Transport)
	}
	if est.FilesExact {
		t.Fatal("static-report counts must be marked approximate")
	}
	if est.Files <= 0 {
		t.Fatalf("approximate count missing: %+v", est)
	}
	if est.Bytes != -1 {
		t.Fatalf("bytes = %d, want unknown", est.Bytes)
	}
}

// TestEstimateStaticReportRootSummary pins the root summary.json branch
// (owner bug 1b's estimate twin): a static report whose widget layout and
// index cannot be recognized still estimates as a static report, the
// count projected ~ from the root summary's stats.total.
func TestEstimateStaticReportRootSummary(t *testing.T) {
	dir := t.TempDir()
	if err := copyTree("testdata/allure3-report", dir); err != nil {
		t.Fatal(err)
	}
	// No widgets/summary.json in an allure3 tree to begin with; make the
	// result index junk so only the root summary answers.
	if err := os.WriteFile(filepath.Join(dir, "test-results.json"),
		[]byte(`{"unrelated":[1,2,3]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := staticServer(t, dir)
	est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Transport != "static-report" {
		t.Fatalf("transport = %s, want static-report", est.Transport)
	}
	// Fixture summary: stats.total = 2 → ~2 RESULTS (approximate); the
	// FILE total stays unknown on this branch — no index to sample
	// attachment density from, so a files figure would be results
	// masquerading as files.
	if est.ResultsExact || est.Results != 2 {
		t.Fatalf("results = %d (exact=%v), want ~2", est.Results, est.ResultsExact)
	}
	if est.Files != -1 {
		t.Fatalf("files = %d, want unknown (results-as-files is the lie this branch must not tell)", est.Files)
	}
	if est.Bytes != -1 {
		t.Fatalf("bytes = %d, want unknown", est.Bytes)
	}
}

func TestEstimateManifestExact(t *testing.T) {
	srv := serveBytes(t, "application/json", []byte(`["a-result.json","b-result.json"]`))
	est, err := EstimateSource(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Transport != KindManifest || !est.FilesExact || est.Files != 2 {
		t.Fatalf("manifest estimate: %+v", est)
	}
}

func TestEstimatePreflightRefusalCarriesNumbers(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 6)
	srv := apacheServer(t, dir)
	est, err := EstimateSource(context.Background(), srv.URL+"/", Options{MaxFiles: 4})
	if err != nil {
		t.Fatal(err)
	}
	// The walk aborts at the cap with the crossing count.
	over := est.OverCap(4, 8<<30)
	if !errors.Is(over, ErrTooManyFiles) {
		t.Fatalf("over = %v", over)
	}
	if !strings.Contains(over.Error(), "5") || !strings.Contains(over.Error(), "4") {
		t.Fatalf("refusal lacks the projected numbers: %v", over)
	}
}

// writeTestZipTree writes every regular file under dir into zw at its
// relative path (no wrapper).
func writeTestZipTree(t *testing.T, zw *zip.Writer, dir string) {
	t.Helper()
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, rerr := filepath.Rel(dir, p)
		if rerr != nil {
			return rerr
		}
		w, cerr := zw.Create(filepath.ToSlash(rel))
		if cerr != nil {
			return cerr
		}
		f, oerr := os.Open(p) //nolint:gosec // G122: the walk is the test's own tree, which no network client writes (dir); G304: p is the walk's own path under that root (fix-lint-gosec, R-LG-5, R-LG-4)
		if oerr != nil {
			return oerr
		}
		defer f.Close()
		_, cerr = f.Write(nil)
		_ = cerr
		data, _ := os.ReadFile(p) //nolint:gosec // G122: the walk is the test's own tree, which no network client writes (dir); G304: p is the walk's own path under that root (fix-lint-gosec, R-LG-5, R-LG-4)
		_, cerr = w.Write(data)
		return cerr
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestEstimateZip64Index pins the ZIP64 path: EOCD markers saturated
// to 0xFFFF/0xFFFFFFFF with the real values in the ZIP64 records.
func TestEstimateZip64Index(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writeTestZipTree(t, zw, filepath.Join("testdata", "results"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	raw := forceZip64Layout(t, buf.Bytes())
	files, _ := dirFileBytes(t, filepath.Join("testdata", "results"))
	srv := serveBytesRange(t, "application/zip", raw)

	est, err := EstimateSource(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !est.FilesExact || est.Files != files {
		t.Fatalf("zip64 files = %d (exact=%v), want %d", est.Files, est.FilesExact, files)
	}
}

// forceZip64Layout rewrites a small zip's tail into the ZIP64 shape:
// classic EOCD with saturated marker fields, a ZIP64 EOCD record and
// locator before it (offsets recomputed for the appended records).
func forceZip64Layout(t *testing.T, raw []byte) []byte {
	t.Helper()
	eocd := bytes.LastIndex(raw, []byte("PK\x05\x06"))
	if eocd < 0 {
		t.Fatal("no EOCD in the fixture zip")
	}
	cdOff := int64(binary.LittleEndian.Uint32(raw[eocd+16:]))
	cdSize := int64(binary.LittleEndian.Uint32(raw[eocd+12:]))
	entries := int64(binary.LittleEndian.Uint16(raw[eocd+10:]))

	z64 := make([]byte, 56)
	binary.LittleEndian.PutUint32(z64[0:], zipSigEOCD64)
	binary.LittleEndian.PutUint64(z64[4:], 44)               // size of record minus lead
	binary.LittleEndian.PutUint64(z64[24:], uint64(entries)) //nolint:gosec // G115: entries, read from the fixture EOCD's uint16 count field: non-negative by construction, at most 65535 (fix-lint-gosec, R-LG-1)
	binary.LittleEndian.PutUint64(z64[32:], uint64(entries)) //nolint:gosec // G115: entries, the same uint16 count read above: non-negative by construction (fix-lint-gosec, R-LG-1)
	binary.LittleEndian.PutUint64(z64[40:], uint64(cdSize))  //nolint:gosec // G115: cdSize, read from the fixture EOCD's uint32 size field: non-negative by construction (fix-lint-gosec, R-LG-1)
	binary.LittleEndian.PutUint64(z64[48:], uint64(cdOff))   //nolint:gosec // G115: cdOff, read from the fixture EOCD's uint32 offset field: non-negative by construction (fix-lint-gosec, R-LG-1)
	loc := make([]byte, 20)
	binary.LittleEndian.PutUint32(loc[0:], zipSigLocator64)
	binary.LittleEndian.PutUint64(loc[8:], uint64(eocd)) //nolint:gosec // G115: eocd, the index bytes.LastIndex answered (the test fatal above when negative): non-negative; z64 sits where the EOCD was (fix-lint-gosec, R-LG-1)

	out := append([]byte(nil), raw[:eocd]...)
	out = append(out, z64...)
	out = append(out, loc...)
	eocd2 := make([]byte, 22)
	copy(eocd2, raw[eocd:eocd+22])
	binary.LittleEndian.PutUint16(eocd2[10:], 0xFFFF)
	binary.LittleEndian.PutUint32(eocd2[12:], 0xFFFFFFFF)
	binary.LittleEndian.PutUint32(eocd2[16:], 0xFFFFFFFF)
	out = append(out, eocd2...)
	return out
}
