package importfmt

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// pathRecorder wraps a handler, recording every request path — the
// assertion primitive for "the fetcher NEVER issues a request outside the
// root".
type pathRecorder struct {
	mu     sync.Mutex
	paths  []string
	origin http.Handler
}

func (p *pathRecorder) record(r *http.Request) {
	p.mu.Lock()
	p.paths = append(p.paths, r.URL.Path)
	p.mu.Unlock()
}

func (p *pathRecorder) all() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, len(p.paths))
	copy(out, p.paths)
	return out
}

// assertAllUnderRoot fails when any recorded request escaped the root path
// prefix (or hit another origin — recorded by the wrapper's own server).
func assertAllUnderRoot(t *testing.T, rec *pathRecorder, root string) {
	t.Helper()
	if !strings.HasPrefix(root, "/") {
		root = "/" + root
	}
	if !strings.HasSuffix(root, "/") {
		root += "/"
	}
	for _, p := range rec.all() {
		if p != strings.TrimSuffix(root, "/") && !strings.HasPrefix(p, root) {
			t.Fatalf("request escaped the location root: %q (root %q; all: %v)", p, root, rec.all())
		}
	}
}

// recordingServer serves handler and returns the recorder.
func recordingServer(t *testing.T, handler http.Handler) (*httptest.Server, *pathRecorder) {
	t.Helper()
	rec := &pathRecorder{origin: handler}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.record(r)
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, rec
}

// --- review fix 1: root escape via hostile manifest / uids ---------------

// TestHostileManifestRefusedAtOpen: every escape-shaped manifest entry
// (parent traversal, absolute path, backslash, off-origin URL, encoded
// traversal) is refused when the manifest transport is built — and the
// server observes NO request outside the root (the old code fetched
// /admin/… for ["../admin/1-result.json"]).
func TestHostileManifestRefusedAtOpen(t *testing.T) {
	for _, tc := range []struct {
		name     string
		manifest string
	}{
		{"parent-traversal", `["../admin/1-result.json"]`},
		{"deep-traversal", `["a/../../admin/1-result.json"]`},
		{"absolute-path", `["/etc/passwd"]`},
		{"backslash", `["..\\windows\\system32\\x-result.json"]`},
		{"mixed-backslash", `["a/..\\../x-result.json"]`},
		{"off-origin-slash", `["//evil.example/x-result.json"]`},
		{"off-origin-url", `["https://evil.example/x-result.json"]`},
		{"dot-dot-name", `["../x-result.json", "ok-result.json"]`},
		{"encoded-traversal", `["%2e%2e/admin/1-result.json"]`},
		{"double-encoded", `["%252e%252e/admin/1-result.json"]`},
		{"encoded-separator", `["a%2f..%2f../x-result.json"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.manifest))
			})
			mux.HandleFunc("/admin/", func(w http.ResponseWriter, _ *http.Request) {
				t.Errorf("server saw a request under /admin — the escape WORKED")
				_, _ = w.Write([]byte(`{"uuid":"pwned"}`))
			})
			srv, rec := recordingServer(t, mux)

			_, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
			if err == nil {
				t.Fatal("hostile manifest must be refused at open")
			}
			if !errors.Is(err, ErrUnsafePath) {
				t.Fatalf("want ErrUnsafePath, got %v", err)
			}
			// Belt for the belt: nothing under /admin was ever requested.
			for _, p := range rec.all() {
				if strings.Contains(p, "admin") {
					t.Fatalf("request escaped: %q (all: %v)", p, rec.all())
				}
			}
		})
	}
}

// TestManifestEscapeNeverFetched: the empirical shape from the review —
// a location whose root is an unlistable shell with a manifest whose one
// escape entry WOULD fetch /admin/1-result.json. The open must fail
// closed and the recorder must show no out-of-root path.
func TestManifestEscapeNeverFetched(t *testing.T) {
	fs := http.FileServer(http.Dir("testdata/results"))
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/": // listing-disabled shell: no anchors
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html><body>listing disabled</body></html>"))
		case r.URL.Path == "/manifest.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`["../admin/1-result.json"]`))
		case strings.HasPrefix(r.URL.Path, "/files/"):
			http.StripPrefix("/files/", fs).ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	srv, rec := recordingServer(t, mux)

	_, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
	if !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("want ErrUnsafePath, got %v", err)
	}
	assertAllUnderRoot(t, rec, "/")
	for _, p := range rec.all() {
		if strings.Contains(p, "admin") {
			t.Fatalf("escape fetched: %q", p)
		}
	}
}

// TestHostileUIDNeverFetched: a static-host index (suites.json tree) whose
// leaf "uid" is "../admin/9" — the uid must be dropped by charset
// validation and never turned into a fetch of /admin/9.json.
func TestHostileUIDNeverFetched(t *testing.T) {
	hostile := `{"uid":"root","name":"suites","children":[
	  {"uid":"b73b4b84a900e098","name":"ok-case","status":"failed"},
	  {"uid":"../admin/9","name":"evil-case","status":"passed"},
	  {"uid":"..\\..\\win","name":"evil-case-2","status":"passed"}
	]}`
	mux := http.NewServeMux()
	mux.HandleFunc("/data/suites.json", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(hostile))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "admin") || strings.Contains(r.URL.Path, "..") {
			t.Errorf("hostile uid reached the server: %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		p := filepath.Join("testdata/report", filepath.Clean("/"+r.URL.Path))
		st, err := os.Stat(p)         //nolint:gosec // G703: the test's own fixture server: p is the committed testdata/report tree joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (fix-lint-gosec, R-LG-4)
		if err != nil || st.IsDir() { // static host: no directory listing
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, p) //nolint:gosec // G703: the test's own fixture server: the same joined p, served to the test's own client (fix-lint-gosec, R-LG-4)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllure2Report, Options{})
	if err != nil {
		t.Fatalf("import must succeed on the valid leaves: %v", err)
	}
	// Only the charset-valid uid produced a result file.
	if out.Report.Results != 1 {
		t.Fatalf("results = %d, want 1 (hostile uids dropped): %v", out.Report.Results, fileNames(out))
	}
	fileByName(t, out, "b73b4b84a900e098-result.json")
}

// TestOpenFileRejectsUnsafePaths: the boundary check itself — every
// unsafe location-relative path errors at List/OpenFile/Walk entry.
func TestOpenFileRejectsUnsafePaths(t *testing.T) {
	srv := fileServer(t, "testdata/results")
	loc, err := OpenLocation(context.Background(), srv.URL+"/", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()

	for _, p := range []string{
		"../executor.json",
		"../../etc/passwd",
		"/etc/passwd",
		"a/../../executor.json",
		"..\\..\\windows\\x",
		"sub\\x.json",
		"./executor.json",
		"a//b.json",
		"data/",
		"%2e%2e/executor.json",
		"%252e%252e/executor.json",
		"executor.json%00",
	} {
		if _, _, err := loc.OpenFile(context.Background(), p); !errors.Is(err, ErrUnsafePath) {
			t.Errorf("OpenFile(%q): want ErrUnsafePath, got %v", p, err)
		}
		if _, err := loc.List(context.Background(), p); !errors.Is(err, ErrUnsafePath) {
			t.Errorf("List(%q): want ErrUnsafePath, got %v", p, err)
		}
	}
	// Valid paths still work (leading/trailing whitespace is not trimmed —
	// charset-validated names only reach here from our own code).
	if _, err := loc.List(context.Background(), ""); err != nil {
		t.Fatalf("List(\"\"): %v", err)
	}
	if _, err := loc.ReadFile(context.Background(), "executor.json", 0); err != nil {
		t.Fatalf("ReadFile(executor.json): %v", err)
	}
}

// TestHTTPBoundaryRejectsOffRootURLs: even a path that passes safeRel
// cannot make the HTTP fetcher leave the origin — the resolved URL is
// re-checked against the location root before the request.
func TestHTTPBoundaryRejectsOffRootURLs(t *testing.T) {
	fs := http.FileServer(http.Dir("testdata/results"))
	mux := http.NewServeMux()
	mux.HandleFunc("/base/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/base/" {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html><body>listing disabled</body></html>"))
			return
		}
		if r.URL.Path == "/base/manifest.json" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`["sub/executor.json","sub/22222222-aaaa-bbbb-cccc-222222222222-result.json"]`))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/base/sub/") {
			http.StripPrefix("/base/sub/", fs).ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
	srv, rec := recordingServer(t, mux)

	loc, err := OpenLocation(context.Background(), srv.URL+"/base/", Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	if loc.KindName() != KindManifest {
		t.Fatalf("kind = %s", loc.KindName())
	}
	// valid: under /base/
	if _, err := loc.ReadFile(context.Background(), "sub/executor.json", 0); err != nil {
		t.Fatalf("valid manifest read: %v", err)
	}
	for _, p := range []string{"../admin/1-result.json", "/abs.json"} {
		if _, err := loc.ReadFile(context.Background(), p, 0); !errors.Is(err, ErrUnsafePath) {
			t.Errorf("ReadFile(%q): want ErrUnsafePath, got %v", p, err)
		}
	}
	assertAllUnderRoot(t, rec, "/base/")
}

// TestHostileArchiveEntriesNeverOpenable: a zip with traversal entry
// names — indexing skips them AND direct Open attempts fail closed.
func TestHostileArchiveEntriesNeverOpenable(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range map[string]string{
		"good-result.json": `{"uuid":"g"}`,
		"../evil.json":     `{"uuid":"e"}`,
		"/abs.json":        `{"uuid":"a"}`,
		"..\\win.json":     `{"uuid":"w"}`,
	} {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(content))
	}
	_ = zw.Close()
	srv := serveBytes(t, "application/zip", buf.Bytes())

	loc, err := OpenLocation(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	for _, p := range []string{"../evil.json", "/abs.json", "..\\win.json", "../../evil.json"} {
		if _, _, oerr := loc.OpenFile(context.Background(), p); !errors.Is(oerr, ErrUnsafePath) {
			t.Errorf("Open(%q): want ErrUnsafePath, got %v", p, oerr)
		}
	}
	var paths []string
	if werr := loc.Walk(context.Background(), "", func(fi FileInfo) error {
		paths = append(paths, fi.Path)
		return nil
	}); werr != nil {
		t.Fatal(werr)
	}
	if len(paths) != 1 || paths[0] != "good-result.json" {
		t.Fatalf("walk = %v, want only the safe entry", paths)
	}
}

// --- review fix 3: gate re-check AFTER the read ---------------------------

// lyingFetch implements the Fetcher interface with a transport that
// UNDER-REPORTS a file's size (claims `known`, streams `real` bytes) — the
// "one transport away from a bypass" shape. (An HTTP server cannot do
// this to a correct client — Content-Length framing caps the body — and
// Go's zip/tar readers enforce declared sizes; the fake fetcher proves
// the BOUNDARY re-checks regardless of transport.)
type lyingFetch struct {
	known int64
	real  int64
}

func (l *lyingFetch) List(context.Context, string) ([]FileInfo, error) { return nil, nil }
func (l *lyingFetch) Open(_ context.Context, p string) (io.ReadCloser, int64, error) {
	if p != "att/x-attachment.txt" {
		return nil, 0, &FetchError{Path: p, NotFound: true}
	}
	return io.NopCloser(bytes.NewReader(bytes.Repeat([]byte("A"), int(l.real)))), l.known, nil
}
func lyingLocation(t *testing.T, known, real int64) *Location {
	t.Helper()
	u, _ := url.Parse("http://lying.test/")
	return &Location{URL: u, Kind: KindListing, opts: Options{}.withDefaults(), f: &lyingFetch{known: known, real: real}}
}

// TestGateRechecksAfterReadLyingTransport: declared 4 bytes, 1000 real,
// gate 16 — the metadata passes the early check but the post-read re-check
// must measure the truth: over the gate, no data, no silent truncation.
func TestGateRechecksAfterReadLyingTransport(t *testing.T) {
	loc := lyingLocation(t, 4, 1000)
	data, size, over, err := loc.ReadFileGated(context.Background(), "att/x-attachment.txt", 16)
	if err != nil {
		t.Fatalf("ReadFileGated: %v", err)
	}
	if !over {
		t.Fatalf("under-reporting transport must read as over the gate (data=%d size=%d)", len(data), size)
	}
	if data != nil {
		t.Fatalf("over-gate read must return no data, got %d bytes", len(data))
	}
	if size <= 16 {
		t.Fatalf("recorded size must be the measured truth, got %d", size)
	}
}

// TestGateHonestTransportStillExact: the same read against an honest
// transport passes untouched (no regression from the re-check).
func TestGateHonestTransportStillExact(t *testing.T) {
	loc := lyingLocation(t, 1000, 1000)
	data, size, over, err := loc.ReadFileGated(context.Background(), "att/x-attachment.txt", 4096)
	if err != nil || over {
		t.Fatalf("honest transport: data=%d over=%v err=%v", len(data), over, err)
	}
	if len(data) != 1000 || size != 1000 {
		t.Fatalf("honest transport: len=%d size=%d", len(data), size)
	}
}

// TestLyingZipFailsClosed: a zip whose central directory declares a tiny
// entry that actually streams 1000 bytes — Go's zip reader rejects the
// inconsistency; the import fails closed, oversized/truncated bytes never
// enter the batch as a "passed" attachment.
func TestLyingZipFailsClosed(t *testing.T) {
	name := "11111111-aaaa-bbbb-cccc-111111111111-attachment.txt"
	body := bytes.Repeat([]byte("A"), 1000)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create(name)
	_, _ = w.Write(body)
	w2, _ := zw.Create("22222222-aaaa-bbbb-cccc-222222222222-result.json")
	_, _ = w2.Write([]byte(`{"uuid":"ok"}`))
	_ = zw.Close()
	r := buf.Bytes()
	cd := bytes.Index(r, []byte("PK\x01\x02"))
	binary.LittleEndian.PutUint32(r[22:26], 4)       // local header: uncomp size
	binary.LittleEndian.PutUint32(r[cd+24:cd+28], 4) // central directory
	srv := serveBytes(t, "application/zip", r)

	reg := NewRegistry()
	out, err := reg.ImportURL(context.Background(), srv.URL, "", Options{MaxAttachmentBytes: 16})
	if err == nil {
		// If some transport ever surfaces the lie as data instead of an
		// error, the gate must still have skipped it.
		for _, f := range out.Files {
			if f.Name == name && len(f.Content) > 16 {
				t.Fatalf("oversized bytes leaked into the batch: %d", len(f.Content))
			}
		}
		t.Fatalf("lying zip must not import cleanly (attachments=%d)", out.Report.Attachments)
	}
}

// withZip64UncompSize rewrites the FIRST central-directory record of a
// built zip so its uncompressed size is the 0xFFFFFFFF saturation
// marker, re-read from a ZIP64 0x0001 extra field carrying size: the
// stdlib reader and zipRangeIndex both take the 64-bit value from there
// (the fields appear in order, present only for the saturated ones), so
// the record declares exactly the size the caller names. The EOCD's
// directory size grows by the extra field's 12 bytes.
func withZip64UncompSize(t *testing.T, raw []byte, size uint64) []byte {
	t.Helper()
	off := bytes.Index(raw, []byte("PK\x01\x02"))
	if off < 0 {
		t.Fatal("no central-directory record")
	}
	rec := raw[off : off+zipCentralHdrLen]
	nameLen := int(binary.LittleEndian.Uint16(rec[28:]))
	extraLen := int(binary.LittleEndian.Uint16(rec[30:]))
	commentLen := int(binary.LittleEndian.Uint16(rec[32:]))
	nameAt := off + zipCentralHdrLen
	extraAt := nameAt + nameLen
	recEnd := extraAt + extraLen + commentLen
	eocd := bytes.LastIndex(raw, []byte("PK\x05\x06"))
	if eocd < 0 || eocd != len(raw)-zipEOCDLen || recEnd > eocd {
		t.Fatalf("no clean tail (record ends at %d, EOCD at %d of %d)", recEnd, eocd, len(raw))
	}
	extra := make([]byte, 12)
	binary.LittleEndian.PutUint16(extra[0:], 0x0001)
	binary.LittleEndian.PutUint16(extra[2:], 8)
	binary.LittleEndian.PutUint64(extra[4:], size)
	head := append([]byte(nil), raw[off:nameAt]...)
	binary.LittleEndian.PutUint32(head[24:], 0xFFFFFFFF)                               // the saturation marker
	binary.LittleEndian.PutUint16(head[30:], binary.LittleEndian.Uint16(head[30:])+12) // the wider extra field
	eocdRec := append([]byte(nil), raw[eocd:]...)
	binary.LittleEndian.PutUint32(eocdRec[12:], binary.LittleEndian.Uint32(eocdRec[12:])+12) // cdSize
	out := make([]byte, 0, len(raw)+len(extra))
	out = append(out, raw[:off]...)
	out = append(out, head...)
	out = append(out, raw[nameAt:extraAt+extraLen]...) // the name and the extra the writer wrote
	out = append(out, extra...)
	out = append(out, raw[extraAt+extraLen:eocd]...) // the comment, the other records
	out = append(out, eocdRec...)
	return out
}

// TestStagedZipCorruptSizeRefused (fix-lint-gosec, M-G2): a staged zip
// whose central directory declares, through a ZIP64 extra field, an
// uncompressed size above MaxInt64 is a corrupt entry: the archive is
// refused whole at indexing, by name. At HEAD the conversion wrapped
// negative into the index (the member then failing late as a misleading
// "not found", its negative size part of the exact estimate).
func TestStagedZipCorruptSizeRefused(t *testing.T) {
	const aBody = `{"uuid":"a","status":"passed"}`
	raw := buildZip(t, map[string]string{
		"allure-results/a-result.json": aBody,
		"allure-results/b-result.json": `{"uuid":"b","status":"failed"}`,
	}, false)
	for _, tc := range []struct {
		name string
		size uint64
	}{
		{"one above MaxInt64", 1 << 63},
		{"every bit set", ^uint64(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hacked := withZip64UncompSize(t, raw, tc.size)
			srv := serveBytes(t, "application/zip", hacked) // no ranges: the staged path
			_, err := OpenLocation(context.Background(), srv.URL, Options{})
			if err == nil {
				t.Fatal("an entry size above MaxInt64 must refuse the archive at indexing")
			}
			if !strings.Contains(err.Error(), "corrupt entry") {
				t.Fatalf("err = %v, want the corrupt-entry refusal", err)
			}
		})
	}
	// The control: the same rewrite carrying the entry's honest size
	// (the ZIP64 form of a small value) indexes and opens as before.
	honest := withZip64UncompSize(t, raw, uint64(len(aBody)))
	srv := serveBytes(t, "application/zip", honest)
	loc, err := OpenLocation(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatalf("an honest ZIP64 size must index: %v", err)
	}
	defer loc.Close()
	rc, size, oerr := loc.OpenFile(context.Background(), "a-result.json")
	if oerr != nil {
		t.Fatalf("open: %v", oerr)
	}
	defer rc.Close()
	data, rerr := io.ReadAll(rc)
	if rerr != nil || string(data) != aBody || size != int64(len(aBody)) {
		t.Fatalf("honest ZIP64 entry: %d bytes (size %d, err %v), want %d", len(data), size, rerr, len(aBody))
	}
}

// --- review fix 4: caps ----------------------------------------------------

// TestWalkDepthCapSelfNestingListing: a listing whose every directory
// contains another directory (infinite self-nesting) terminates with
// ErrWalkTooDeep instead of recursing forever.
func TestWalkDepthCapSelfNestingListing(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/manifest.json" || r.URL.Path == "/widgets/summary.json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><a href="d/">d/</a></body></html>`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	loc, err := OpenLocation(context.Background(), srv.URL+"/", Options{MaxWalkDepth: 8})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer loc.Close()
	err = loc.Walk(context.Background(), "", func(FileInfo) error { return nil })
	if !errors.Is(err, ErrWalkTooDeep) {
		t.Fatalf("want ErrWalkTooDeep, got %v", err)
	}
}

// TestImportFileCountCap: MaxFiles bounds the emitted batch with a typed
// error (client DoS guard).
func TestImportFileCountCap(t *testing.T) {
	srv := fileServer(t, "testdata/results")
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{MaxFiles: 3})
	if !errors.Is(err, ErrTooManyFiles) {
		t.Fatalf("want ErrTooManyFiles, got %v", err)
	}
}

// TestImportTotalBytesCap: MaxTotalBytes bounds the emitted batch bytes
// with a typed error.
func TestImportTotalBytesCap(t *testing.T) {
	srv := fileServer(t, "testdata/results")
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL+"/", "", Options{MaxTotalBytes: 128})
	if !errors.Is(err, ErrTooManyBytes) {
		t.Fatalf("want ErrTooManyBytes, got %v", err)
	}
}

// TestReportImportCapsToo: the report format honors the same caps.
func TestReportImportCapsToo(t *testing.T) {
	srv := fileServer(t, "testdata/report")
	r := NewRegistry()
	_, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllure2Report, Options{MaxFiles: 4})
	if !errors.Is(err, ErrTooManyFiles) {
		t.Fatalf("want ErrTooManyFiles, got %v", err)
	}
	_, err = r.ImportURL(context.Background(), srv.URL+"/", IDAllure2Report, Options{MaxTotalBytes: 2048})
	if !errors.Is(err, ErrTooManyBytes) {
		t.Fatalf("want ErrTooManyBytes, got %v", err)
	}
}

// --- review fix 7: unavailable ≠ missing widgets --------------------------

// TestWidgetUnavailableWarnsNotSilent: a 500 on widgets/executors.json
// must surface as a warning, not read as "no executor upstream"; a 404 is
// a legitimate absence and stays silent.
func TestWidgetUnavailableWarnsNotSilent(t *testing.T) {
	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("testdata/report"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/widgets/executors.json") {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		fs.ServeHTTP(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	r := NewRegistry()
	out, err := r.ImportURL(context.Background(), srv.URL+"/", IDAllure2Report, Options{})
	if err != nil {
		t.Fatalf("widget 500 must not fail the import: %v", err)
	}
	if len(out.Report.Warnings) == 0 ||
		!strings.Contains(strings.Join(out.Report.Warnings, "; "), "executors.json") {
		t.Fatalf("unavailable widget must warn, got %+v", out.Report.Warnings)
	}
	for _, f := range out.Files {
		if f.Name == "executor.json" {
			t.Fatal("a 500ing widget must not masquerade as absent data")
		}
	}

	// The 404 contrast: same widget missing → silent absence.
	mux2 := http.NewServeMux()
	fs2 := http.FileServer(http.Dir("testdata/report"))
	mux2.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/widgets/executors.json") {
			http.NotFound(w, r)
			return
		}
		fs2.ServeHTTP(w, r)
	})
	srv2 := httptest.NewServer(mux2)
	t.Cleanup(srv2.Close)
	out2, err := r.ImportURL(context.Background(), srv2.URL+"/", IDAllure2Report, Options{})
	if err != nil {
		t.Fatalf("missing widget must not fail the import: %v", err)
	}
	for _, w := range out2.Report.Warnings {
		if strings.Contains(w, "executors.json") {
			t.Fatalf("missing widget is a legitimate absence, must not warn: %q", w)
		}
	}
}

// TestMissingIndexedCaseFileWarns: a static index naming a file the host
// does not have degrades with a warning (and the remaining cases import).
func TestMissingIndexedCaseFileWarns(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/data/suites.json", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"uid":"root","name":"suites","children":[
		  {"uid":"b73b4b84a900e098","name":"real","status":"failed"},
		  {"uid":"deadbeefdeadbeef","name":"ghost","status":"passed"}
		]}`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join("testdata/report", filepath.Clean("/"+r.URL.Path))
		st, err := os.Stat(p)         //nolint:gosec // G703: the test's own fixture server: p is the committed testdata/report tree joined with filepath.Clean("/"+r.URL.Path), rooted at the slash so every .. collapses before the join (fix-lint-gosec, R-LG-4)
		if err != nil || st.IsDir() { // static host: no directory listing
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, p) //nolint:gosec // G703: the test's own fixture server: the same joined p, served to the test's own client (fix-lint-gosec, R-LG-4)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	reg := NewRegistry()
	out, err := reg.ImportURL(context.Background(), srv.URL+"/", IDAllure2Report, Options{})
	if err != nil {
		t.Fatalf("ghost case must degrade, not abort: %v", err)
	}
	if out.Report.Results != 1 {
		t.Fatalf("results = %d, want 1 (ghost skipped)", out.Report.Results)
	}
	if len(out.Report.Warnings) == 0 || !strings.Contains(out.Report.Warnings[0], "deadbeefdeadbeef") {
		t.Fatalf("ghost case must warn: %+v", out.Report.Warnings)
	}
}

// --- fetch boundary counting proof (review fix 1 acceptance) --------------

// TestReportImportNeverFetchesOutsideRoot: full genuine-report import over
// a recording server — every request stays under the root.
func TestReportImportNeverFetchesOutsideRoot(t *testing.T) {
	srv, rec := recordingServer(t, http.StripPrefix("/deep/root/",
		http.FileServer(http.Dir("testdata/report"))))
	r := NewRegistry()
	if _, err := r.ImportURL(context.Background(), srv.URL+"/deep/root/", IDAllure2Report, Options{}); err != nil {
		t.Fatalf("import: %v", err)
	}
	assertAllUnderRoot(t, rec, "/deep/root/")
}

// TestSafeRelSchemeRelativeCompleteCheck pins fix-guards-complete-legible M1b:
// safeRel refuses // and /\ explicitly as scheme-relative paths (wrapping
// ErrUnsafePath) right after the empty check and before strings.Contains(p, "\\"),
// while keeping single-leading-slash and backslash inputs refused and
// legitimate single-letter leading segments ("", a/b.json, widgets/summary.json)
// accepted unchanged.
func TestSafeRelSchemeRelativeCompleteCheck(t *testing.T) {
	for _, p := range []string{"//evil.example/x", `/\evil.example/x`, "//", `/\`} {
		got, err := safeRel(p)
		if got != "" || !errors.Is(err, ErrUnsafePath) || !strings.Contains(err.Error(), "scheme-relative") {
			t.Errorf("safeRel(%q) = (%q, %v), want (\"\", ErrUnsafePath scheme-relative)", p, got, err)
		}
	}
	if _, err := safeRel("/etc/passwd"); !errors.Is(err, ErrUnsafePath) || !strings.Contains(err.Error(), "absolute path") {
		t.Errorf("safeRel(/etc/passwd) = %v, want ErrUnsafePath absolute path", err)
	}
	if _, err := safeRel(`a\b`); !errors.Is(err, ErrUnsafePath) || !strings.Contains(err.Error(), "backslash separator") {
		t.Errorf("safeRel(a\\b) = %v, want ErrUnsafePath backslash separator", err)
	}
	for _, p := range []string{"", "a", "a/b.json", "widgets/summary.json", "data/test-cases/abc.json"} {
		got, err := safeRel(p)
		if err != nil || got != p {
			t.Errorf("safeRel(%q) = (%q, %v), want (%q, nil)", p, got, err, p)
		}
	}
}
