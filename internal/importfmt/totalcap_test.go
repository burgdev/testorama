package importfmt

// totalcap_test.go — pins the total-cap semantics change (openspec
// add-remote-import): the total-byte cap is SOFT for attachments
// (results always land; once the remaining budget cannot fit an
// attachment, it and later attachments skip and are recorded — never
// fatal) and stays HARD for non-attachment streams (results/perf/
// context bytes crossing the cap is a hostile-or-misconfigured source
// refusal). The preflight mirrors the split: a projection over the
// cap whose RESULT bytes are in-cap proceeds with a warning
// (OverCapNote); a result-byte overage refuses (unchanged shape).

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// --- budget unit tests -------------------------------------------------------

// TestBudgetSoftAttachmentLane: the two-lane accounting — attachments
// admit only while they fit the remaining budget (the first miss closes
// the lane for every later attachment, smaller ones included); core
// adds always land and only core bytes trip the hard error.
func TestBudgetSoftAttachmentLane(t *testing.T) {
	b := newBudget(Options{MaxFiles: 100, MaxTotalBytes: 1000})
	// Core 400 lands (bytes 400, core 400).
	if err := b.add("r1.json", 400); err != nil {
		t.Fatalf("core add 400: %v", err)
	}
	// Attachment 500 fits (bytes 900, remaining 100).
	ok, rem, err := b.addAttachment("a1.bin", 500)
	if err != nil || !ok || rem != 100 {
		t.Fatalf("attachment 500: ok=%v rem=%d err=%v", ok, rem, err)
	}
	// Attachment 200 does not fit the remaining 100 → skip, lane closes,
	// remaining reported (the skip record's Limit).
	if ok, rem, err = b.addAttachment("a2.bin", 200); err != nil || ok || rem != 100 {
		t.Fatalf("attachment 200 over remaining 100: ok=%v rem=%d err=%v", ok, rem, err)
	}
	// A SMALLER later attachment still skips (once closed, always
	// closed — predictable over opportunistic).
	if ok, _, err = b.addAttachment("a3.bin", 50); err != nil || ok {
		t.Fatalf("post-close small attachment must skip: ok=%v err=%v", ok, err)
	}
	// Core keeps landing with attachments resident: bytes 1400 > cap is
	// fine — results always land; only the CORE crossing refuses.
	if err := b.add("r2.json", 500); err != nil {
		t.Fatalf("core add with attachments resident: %v", err)
	}
	if b.bytes != 1400 {
		t.Fatalf("bytes = %d, want 1400 (total tracks everything emitted)", b.bytes)
	}
	// The core crossing (400 + 500 + 200 = 1100 > 1000) refuses with
	// the typed error, naming the non-attachment figure.
	err = b.add("r3.json", 200)
	if !errors.Is(err, ErrTooManyBytes) {
		t.Fatalf("core crossing: want ErrTooManyBytes, got %v", err)
	}
	if !strings.Contains(err.Error(), "non-attachment") {
		t.Fatalf("core crossing must name the non-attachment figure: %v", err)
	}
}

// TestBudgetAttachmentBytesNeverFatal: an attachment-only source over
// the cap skips (recorded upstream), never errors.
func TestBudgetAttachmentBytesNeverFatal(t *testing.T) {
	b := newBudget(Options{MaxFiles: 100, MaxTotalBytes: 100})
	for i := 0; i < 5; i++ {
		ok, _, err := b.addAttachment(fmt.Sprintf("a%d.bin", i), 500)
		if err != nil {
			t.Fatalf("attachment %d errored: %v", i, err)
		}
		if i > 0 && ok {
			t.Fatalf("attachment %d admitted past the cap", i)
		}
	}
}

// --- format e2e: soft lane + hard core ---------------------------------------

// TestImportTotalCapSoftAttachmentsResultsLand: a source whose
// attachments overflow MaxTotalBytes imports CLEAN — results all land,
// non-fitting attachments (and every later one, smaller included) are
// skipped and recorded, and the closure warning surfaces.
func TestImportTotalCapSoftAttachmentsResultsLand(t *testing.T) {
	dir := t.TempDir()
	att := func(name string, n int) {
		if err := os.WriteFile(filepath.Join(dir, name), bytes.Repeat([]byte("x"), n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Sorted walk order interleaves by name; aaa-* results sort before
	// uid-* attachments, so the results all land FIRST (core bytes),
	// then the attachments decide against what remains.
	for i := 0; i < 3; i++ {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("aaa-%d-result.json", i)),
			[]byte(fmt.Sprintf(`{"uuid":"aaa-%d","name":"c","status":"passed","pad":"%-38s"}`, i, "p")), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	att("uid-0000-attachment.bin", 300)
	att("uid-0001-attachment.bin", 300)
	att("uid-0002-attachment.bin", 300)
	att("uid-0003-attachment.bin", 300)
	// Core = 3 × ~100B. Cap 950: the first two 300B attachments land
	// (600 of the ~650 remaining after results), the third does not fit
	// (remaining ~250) → it AND the fourth skip; all three results land.
	srv := fileServer(t, dir)
	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllureResults, Options{MaxTotalBytes: 950})
	if err != nil {
		t.Fatalf("soft cap must not fail the import: %v", err)
	}
	if out.Report.Results != 3 {
		t.Fatalf("results = %d, want all 3", out.Report.Results)
	}
	if out.Report.Attachments != 2 {
		t.Fatalf("attachments = %d, want 2 admitted", out.Report.Attachments)
	}
	skips := out.Report.SkippedAttachments
	if len(skips) != 2 {
		t.Fatalf("skipped = %d, want 2 (the non-fitting one and the later one): %v", len(skips), skips)
	}
	if skips[0].Size != 300 {
		t.Fatalf("first skip size = %d, want 300", skips[0].Size)
	}
	// The remaining budget at the lane close: cap − results (measured
	// from the actual fixture bytes) − the two admitted attachments.
	var coreBytes int64
	for i := 0; i < 3; i++ {
		st, serr := os.Stat(filepath.Join(dir, fmt.Sprintf("aaa-%d-result.json", i)))
		if serr != nil {
			t.Fatal(serr)
		}
		coreBytes += st.Size()
	}
	wantRemaining := int64(950) - coreBytes - 600
	if skips[0].Limit != wantRemaining {
		t.Fatalf("first skip limit = %d, want the remaining budget %d (cap 950 − core %d − admitted 600)", skips[0].Limit, wantRemaining, coreBytes)
	}
	if skips[1].Size != 300 {
		t.Fatalf("second skip (lane closed, later file): %+v", skips[1])
	}
	if !strings.Contains(strings.Join(out.Report.Warnings, "\n"), "total-byte cap") {
		t.Fatalf("lane closure must warn: %v", out.Report.Warnings)
	}
	// Emitted attachment bytes stayed inside the cap's attachment room.
	var attBytes int64
	for _, f := range out.Files {
		if strings.Contains(f.Name, "-attachment.") {
			attBytes += int64(len(f.Content))
		}
	}
	if attBytes != 600 {
		t.Fatalf("emitted attachment bytes = %d, want 600 (within the cap)", attBytes)
	}
}

// TestImportTotalCapHardForResults: results bytes alone crossing the
// cap is still the typed refusal (hostile-or-misconfigured source).
func TestImportTotalCapHardForResults(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 6) // 6 × ~120B core
	srv := fileServer(t, dir)
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllureResults, Options{MaxTotalBytes: 300})
	if !errors.Is(err, ErrTooManyBytes) {
		t.Fatalf("results over cap: want ErrTooManyBytes, got %v", err)
	}
	if !strings.Contains(err.Error(), "non-attachment") {
		t.Fatalf("refusal must name the non-attachment figure: %v", err)
	}
}

// --- preflight: the attachment split -----------------------------------------

// buildZipDir builds a zip in memory with n result entries (~200B
// each, padded to a stable size) and one attachment of attBytes of
// INCOMPRESSIBLE bytes (a seeded pseudo-random stream — a constant
// run would deflate to nothing and the HEAD-total tests could not
// rely on the compressed size exceeding their caps).
func buildZipDir(t *testing.T, results int, attBytes int64) []byte {
	t.Helper()
	rnd := rand.New(rand.NewSource(42)) //nolint:gosec // G404: a generator seeded with 42 for an incompressible fixture attachment: the fixture's reproducibility is the point, its unpredictability nothing (fix-lint-gosec, R-LG-8)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create("uid-9999-attachment.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.CopyN(fw, rnd, attBytes); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < results; i++ {
		body := map[string]any{"uuid": fmt.Sprintf("uid-%04d", i), "name": "c", "status": "passed"}
		raw := []byte(fmt.Sprintf("%-200v", fmt.Sprint(body)))
		fw, err := zw.Create(fmt.Sprintf("uid-%04d-result.json", i))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(raw); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestEstimateZipAttachmentSplitSoftProceed: over the cap in TOTAL but
// in-cap in RESULT bytes → OverCap proceeds and OverCapNote narrates.
func TestEstimateZipAttachmentSplitSoftProceed(t *testing.T) {
	body := buildZipDir(t, 2, 6000) // core ~400B, attachment 6000B
	srv := serveBytesRange(t, "application/zip", body)
	est, err := EstimateSource(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.AttachmentBytes < 0 || est.Results != 2 || !est.ResultsExact {
		t.Fatalf("split missing: files=%d results=%d att=%d", est.Files, est.Results, est.AttachmentBytes)
	}
	if err := est.OverCap(10000, 3000); err != nil {
		t.Fatalf("total 6400 > cap 3000 but core ~400 in-cap — soft proceed, got %v", err)
	}
	note := est.OverCapNote(3000)
	if note == "" || !strings.Contains(note, "attachments") {
		t.Fatalf("soft note must narrate the attachment overage: %q", note)
	}
	// Core over the cap refuses, with the result-byte figures carried.
	if err := est.OverCap(10000, 300); err == nil || !errors.Is(err, ErrTooManyBytes) || !strings.Contains(err.Error(), "result bytes") {
		t.Fatalf("core over cap must refuse with result-byte figures: %v", err)
	}
}

// TestEstimateZipUnknownSplitRefuses: a zip the ranges cannot index
// keeps the split UNKNOWN — the total projection decides (unchanged,
// conservative: an unprovable overage never weakens the caps).
func TestEstimateZipUnknownSplitRefuses(t *testing.T) {
	body := buildZipDir(t, 2, 6000) // incompressible: HEAD total ≈ 6KB+
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No Range support, no ServeContent: HEAD carries only the
		// explicitly declared length (Go would chunk a >4KiB write
		// otherwise, and the projection would lose the byte figure too).
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		if r.Method == http.MethodHead {
			return
		}
		if _, err := w.Write(body); err != nil {
			t.Errorf("write the zip body: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	est, err := EstimateSource(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.AttachmentBytes != -1 {
		t.Fatalf("split must stay unknown without the central directory: %d", est.AttachmentBytes)
	}
	if est.Bytes <= 3000 {
		t.Fatalf("test shape: HEAD total %d must exceed the 3000 cap", est.Bytes)
	}
	if err := est.OverCap(10000, 3000); err == nil || !errors.Is(err, ErrTooManyBytes) {
		t.Fatalf("unknown split over cap must refuse unchanged: %v", err)
	}
	if note := est.OverCapNote(3000); note != "" {
		t.Fatalf("no soft note without a proven split: %q", note)
	}
}

// TestEstimateListingSplit: an apache-style sized listing measures the
// split and the result dimension exactly; the soft path applies.
func TestEstimateListingSplit(t *testing.T) {
	dir := t.TempDir()
	genResultsDir(t, dir, 2)
	if err := os.WriteFile(filepath.Join(dir, "uid-9999-attachment.bin"), bytes.Repeat([]byte("y"), 6000), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := sizedApacheServer(t, dir)
	est, err := EstimateSource(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Results != 2 || !est.ResultsExact {
		t.Fatalf("results = %d (exact=%v), want 2 exact", est.Results, est.ResultsExact)
	}
	if est.AttachmentBytes != 6000 {
		t.Fatalf("attachment bytes = %d, want 6000", est.AttachmentBytes)
	}
	if err := est.OverCap(10000, 3000); err != nil {
		t.Fatalf("soft proceed over sized listing: %v", err)
	}
	if est.OverCapNote(3000) == "" {
		t.Fatal("soft note missing over sized listing")
	}
}

// TestEstimateManifestResultsCount: names carry the result dimension
// even where sizes (and the split) cannot be known.
func TestEstimateManifestResultsCount(t *testing.T) {
	srv := serveBytes(t, "application/json", []byte(`["a-result.json","b-result.json","notes.txt"]`))
	est, err := EstimateSource(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if est.Results != 2 || !est.ResultsExact {
		t.Fatalf("results = %d (exact=%v), want 2 exact", est.Results, est.ResultsExact)
	}
	if est.AttachmentBytes != -1 {
		t.Fatalf("byte split must stay unknown without sizes: %d", est.AttachmentBytes)
	}
}

// TestOverCapFilesCapUnchanged: the file-count cap stays hard for the
// whole import (only the byte cap gained the attachment lane).
func TestOverCapFilesCapUnchanged(t *testing.T) {
	e := &Estimate{Files: 10, FilesExact: true, Bytes: -1, Results: -1, AttachmentBytes: -1}
	if err := e.OverCap(5, 1000); !errors.Is(err, ErrTooManyFiles) {
		t.Fatalf("file cap must refuse unchanged: %v", err)
	}
}
