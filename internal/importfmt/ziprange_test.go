package importfmt

// ziprange_test.go — the zip-over-Ranges transport: exact member reads
// against a range-serving host, the staged fallback on a no-range
// host, and the hostile central-directory hardening (lying offsets,
// under-reported sizes, zip64 layouts).

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// buildZip builds a zip in memory from name→content pairs (entries
// written in sorted name order — deterministic output for byte-level
// patching in the hostile-directory tests).
func buildZip(t *testing.T, files map[string]string, deflate bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		var w io.Writer
		var err error
		if deflate {
			w, err = zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate})
		} else {
			w, err = zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Store})
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte(files[n])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestZipRangeTransportRoundTrip(t *testing.T) {
	files := map[string]string{
		"allure-results/a-result.json":       `{"uuid":"a","status":"passed"}`,
		"allure-results/b-result.json":       `{"uuid":"b","status":"failed"}`,
		"allure-results/0f1e-attachment.png": string(bytes.Repeat([]byte{0x89, 0x50}, 512)), // binary
	}
	for _, deflate := range []bool{false, true} {
		t.Run(fmt.Sprintf("deflate=%v", deflate), func(t *testing.T) {
			raw := buildZip(t, files, deflate)
			srv := serveBytesRange(t, "application/zip", raw)

			loc, err := OpenLocation(context.Background(), srv.URL, Options{})
			if err != nil {
				t.Fatalf("open: %v", err)
			}
			defer loc.Close()
			if loc.Kind != KindArchive {
				t.Fatalf("kind = %s", loc.Kind)
			}
			// The wrapper ("allure-results/") strips like the staged path.
			out, ierr := NewRegistry().ImportURL(context.Background(), srv.URL, "", Options{})
			if ierr != nil {
				t.Fatalf("import: %v", ierr)
			}
			byName := map[string]string{}
			for _, f := range out.Files {
				byName[f.Name] = string(f.Content)
			}
			for name, want := range files {
				base := filepath.Base(name)
				if got := byName[base]; got != want {
					t.Fatalf("member %s corrupted through the range transport (%d vs %d bytes)",
						base, len(got), len(want))
				}
			}
			if out.Report.Results != 2 {
				t.Fatalf("results = %d, want 2", out.Report.Results)
			}
		})
	}
}

// TestZipRangeStagesWhenNoRanges pins the fallback: a no-range server
// still imports through the staged download.
func TestZipRangeStagesWhenNoRanges(t *testing.T) {
	raw := buildZip(t, map[string]string{
		"allure-results/a-result.json": `{"uuid":"a","status":"passed"}`,
	}, false)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(raw) // every Range ignored: full body, 200
	}))
	t.Cleanup(srv.Close)

	out, err := NewRegistry().ImportURL(context.Background(), srv.URL, "", Options{})
	if err != nil {
		t.Fatalf("staged fallback import: %v", err)
	}
	if out.Report.Results != 1 {
		t.Fatalf("results = %d, want 1", out.Report.Results)
	}
}

// TestZipRangeHostileDirectory pins the hardening: offsets/sizes from
// the central directory are validated before any request is built.
func TestZipRangeHostileDirectory(t *testing.T) {
	// Two members so the shared "allure-results/" wrapper strips and
	// the rewritten paths are the bare file names.
	base := map[string]string{
		"allure-results/a-result.json": `{"uuid":"a","status":"passed"}`,
		"allure-results/b-result.json": `{"uuid":"b","status":"failed"}`,
	}
	raw := buildZip(t, base, false)

	t.Run("offset beyond the file", func(t *testing.T) {
		hacked := patchCentralDir(t, raw, func(rec []byte) {
			binary.LittleEndian.PutUint32(rec[42:], 0xFFFFF000) // localOff
		})
		srv := serveBytesRange(t, "application/zip", hacked)
		loc, err := OpenLocation(context.Background(), srv.URL, Options{})
		if err != nil {
			t.Fatalf("open: %v", err) // indexing still works; the LIE trips at Open
		}
		defer loc.Close()
		_, _, oerr := loc.OpenFile(context.Background(), "a-result.json")
		if oerr == nil {
			t.Fatal("hostile localOff accepted")
		}
	})

	t.Run("under-reported uncompressed size", func(t *testing.T) {
		hacked := patchCentralDir(t, raw, func(rec []byte) {
			binary.LittleEndian.PutUint32(rec[24:], 3) // uncompSize: tiny
		})
		srv := serveBytesRange(t, "application/zip", hacked)
		loc, err := OpenLocation(context.Background(), srv.URL, Options{})
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		defer loc.Close()
		rc, _, oerr := loc.OpenFile(context.Background(), "a-result.json")
		if oerr != nil {
			t.Fatalf("open: %v", oerr)
		}
		defer rc.Close()
		_, rerr := io.ReadAll(rc)
		if !errors.Is(rerr, ErrFileTooLarge) {
			t.Fatalf("read = %v, want the declared-size bomb guard", rerr)
		}
	})
}

// patchCentralDir rewrites the FIRST central-directory record of a
// one-entry zip via fn (the record header is patched in place).
func patchCentralDir(t *testing.T, raw []byte, fn func(rec []byte)) []byte {
	t.Helper()
	off := bytes.Index(raw, []byte("PK\x01\x02"))
	if off < 0 {
		t.Fatal("no central-directory record")
	}
	patched := append([]byte(nil), raw...)
	fn(patched[off : off+zipCentralHdrLen])
	return patched
}

// TestZipRangeOpenIsRangeBounded pins that Open never pulls the whole
// archive: a ranged server that would stream everything only ever
// serves the requested spans (the request's Range header is honored).
func TestZipRangeOpenIsRangeBounded(t *testing.T) {
	big := bytes.Repeat([]byte("x"), 512*1024)
	raw := buildZip(t, map[string]string{
		"allure-results/big.bin":       string(big),
		"allure-results/z-result.json": `{"uuid":"z","status":"passed"}`,
	}, true)
	var fullBodyServes int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "" {
			atomic.AddInt32(&fullBodyServes, 1)
		}
		w.Header().Set("Content-Type", "application/zip")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(raw))
	}))
	t.Cleanup(srv.Close)

	loc, err := OpenLocation(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	rc, _, oerr := loc.OpenFile(context.Background(), "big.bin")
	if oerr != nil {
		t.Fatal(oerr)
	}
	data, rerr := io.ReadAll(rc)
	_ = rc.Close()
	if rerr != nil || len(data) != len(big) {
		t.Fatalf("read %d bytes (err %v), want %d", len(data), rerr, len(big))
	}
	if n := atomic.LoadInt32(&fullBodyServes); n != 1 {
		t.Fatalf("unranged full-body serves = %d, want exactly 1 (the classification probe); member reads must range", n)
	}
}

// --- hostile ZIP64 + central-directory caps (review findings 1 & 3) -------------
//
// The ZIP64 record fields are 64-bit: a hostile archive can declare
// cdOff/cdSize (or the locator's record offset) near maxINT64, where the
// ADDITIVE span checks used to wrap negative and pass validation straight
// into a slice panic — reachable PRE-DOWNLOAD through EstimateSource on
// any range-serving host. These tests pin the subtraction-form refusals.

// zip64Tail rewrites a built zip's tail into a ZIP64 layout: a ZIP64 EOCD
// record + locator inserted before the classic EOCD, whose entry-count /
// cd-size / cd-offset fields become the 0xFFFF/0xFFFFFFFF saturation
// markers. The ZIP64 record's fields and the locator's record offset are
// the knobs (entries, cdSize, cdOff, zoff).
func zip64Tail(t *testing.T, raw []byte, entries, cdSize, cdOff, zoff uint64) []byte {
	t.Helper()
	eocd := bytes.LastIndex(raw, []byte("PK\x05\x06"))
	if eocd < 0 || eocd != len(raw)-zipEOCDLen {
		t.Fatalf("no clean EOCD at the tail (found at %d of %d)", eocd, len(raw))
	}
	rec := make([]byte, zipEOCD64Len)
	binary.LittleEndian.PutUint32(rec, zipSigEOCD64)
	binary.LittleEndian.PutUint64(rec[8:], zipEOCD64Len-12) // size of record
	binary.LittleEndian.PutUint64(rec[32:], entries)
	binary.LittleEndian.PutUint64(rec[40:], cdSize)
	binary.LittleEndian.PutUint64(rec[48:], cdOff)
	loc := make([]byte, zipLocator64Len)
	binary.LittleEndian.PutUint32(loc, zipSigLocator64)
	binary.LittleEndian.PutUint64(loc[8:], zoff)
	eocdRec := append([]byte(nil), raw[eocd:]...)
	binary.LittleEndian.PutUint16(eocdRec[10:], 0xFFFF)     // entries marker
	binary.LittleEndian.PutUint32(eocdRec[12:], 0xFFFFFFFF) // cdSize marker
	binary.LittleEndian.PutUint32(eocdRec[16:], 0xFFFFFFFF) // cdOff marker
	out := make([]byte, 0, eocd+zipEOCD64Len+zipLocator64Len+zipEOCDLen)
	out = append(out, raw[:eocd]...)
	out = append(out, rec...)
	out = append(out, loc...)
	return append(out, eocdRec...)
}

// bareLoc builds a Location shell over a range server (zipRangeIndex's
// only needs: opts + client + URL).
func bareLoc(t *testing.T, srvURL string) *Location {
	t.Helper()
	u, err := url.Parse(srvURL)
	if err != nil {
		t.Fatal(err)
	}
	return &Location{URL: u, opts: Options{}.withDefaults(), client: http.DefaultClient}
}

// TestZipRangeHostileZIP64Overflow pins finding 1: ZIP64-derived offsets
// and sizes near maxINT64 are refused by the subtraction-form checks —
// never a panic, at the index layer AND pre-download via EstimateSource.
func TestZipRangeHostileZIP64Overflow(t *testing.T) {
	base := buildZip(t, map[string]string{
		"allure-results/a-result.json": `{"uuid":"a","status":"passed"}`,
		"allure-results/b-result.json": `{"uuid":"b","status":"failed"}`,
	}, false)
	const nearMax = math.MaxInt64 - 10
	// The honest locator offset for the record-validation cases: the
	// crafted ZIP64 EOCD sits exactly where the original EOCD was.
	recAt := uint64(len(base) - zipEOCDLen) //nolint:gosec // G115: len(base) of a zip the helper built above is at least the EOCD's zipEOCDLen bytes, so the difference is non-negative and far below MaxUint64 (fix-lint-gosec, R-LG-1)

	cases := []struct {
		name                         string
		entries, cdSize, cdOff, zoff uint64
		wantErr                      string
	}{
		{
			name: "locator record offset overflows additive check",
			// zoff+zipEOCD64Len wraps negative: used to slice-panic in zip64FromTail.
			zoff:    uint64(math.MaxInt64 - 4),
			wantErr: "empty central directory",
		},
		{
			name: "cdOff+cdSize both near maxINT64",
			// cdOff+cdSize wraps negative: used to pass the span check and
			// panic slicing the tail / building the directory range.
			entries: 2, cdSize: uint64(nearMax), cdOff: uint64(nearMax), zoff: recAt,
			wantErr: "outside the archive",
		},
		{
			name:    "cdSize near maxINT64 from offset zero",
			entries: 2, cdSize: uint64(math.MaxInt64), cdOff: 0, zoff: recAt,
			wantErr: "outside the archive",
		},
		{
			name:    "cdOff near maxINT64 with tiny size",
			entries: 2, cdSize: 20, cdOff: uint64(nearMax), zoff: recAt,
			wantErr: "outside the archive",
		},
		// The uint64 range above MaxInt64 (fix-lint-gosec, M-G2's existing-
		// check oracle): each conversion wraps negative and the sign check
		// beside it refuses; these rows pin that refusal by its error.
		{
			name:    "locator record offset at 2^63 (wraps negative)",
			zoff:    1 << 63,
			wantErr: "empty central directory",
		},
		{
			name:    "locator record offset with every bit set",
			zoff:    ^uint64(0),
			wantErr: "empty central directory",
		},
		{
			name:    "entries at 2^63 (wraps negative)",
			entries: 1 << 63, cdSize: 20, cdOff: 0, zoff: recAt,
			wantErr: "empty central directory",
		},
		{
			name:    "cdSize at 2^63 (wraps negative)",
			entries: 2, cdSize: 1 << 63, cdOff: 0, zoff: recAt,
			wantErr: "empty central directory",
		},
		{
			name:    "cdOff at 2^63 (wraps negative)",
			entries: 2, cdSize: 20, cdOff: 1 << 63, zoff: recAt,
			wantErr: "outside the archive",
		},
		{
			name:    "cdOff with every bit set (wraps to -1)",
			entries: 2, cdSize: 20, cdOff: ^uint64(0), zoff: recAt,
			wantErr: "outside the archive",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hacked := zip64Tail(t, base, tc.entries, tc.cdSize, tc.cdOff, tc.zoff)
			srv := serveBytesRange(t, "application/zip", hacked)
			loc := bareLoc(t, srv.URL)

			// Direct: the index refuses (a panic here fails the test).
			_, _, err := zipRangeIndex(context.Background(), loc, srv.URL)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("zipRangeIndex err = %v, want %q", err, tc.wantErr)
			}

			// Pre-download reachability: EstimateSource on the same hostile
			// URL survives (no panic) and reports the refusal in its notes.
			est, eerr := EstimateSource(context.Background(), srv.URL, Options{})
			if eerr != nil {
				t.Fatalf("estimate: %v", eerr)
			}
			if est == nil || est.Files != -1 {
				t.Fatalf("hostile zip must not project a count: %+v", est)
			}
		})
	}
}

// TestZipRangeCorruptZip64RecordRefused (fix-lint-gosec, M-G2): a
// central-directory record whose ZIP64 extra field declares a size
// above MaxInt64 is a corrupt record: the index refuses it by name.
// RED at HEAD, where the conversion wrapped negative into the exact
// index (the estimate summed it as exact; the member failed only at
// Open, as "outside the archive").
func TestZipRangeCorruptZip64RecordRefused(t *testing.T) {
	const aBody = `{"uuid":"a","status":"passed"}`
	base := buildZip(t, map[string]string{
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
			hacked := withZip64UncompSize(t, base, tc.size)
			srv := serveBytesRange(t, "application/zip", hacked)
			loc := bareLoc(t, srv.URL)

			_, _, err := zipRangeIndex(context.Background(), loc, srv.URL)
			if err == nil || !strings.Contains(err.Error(), "corrupt record") {
				t.Fatalf("zipRangeIndex err = %v, want the corrupt-record refusal", err)
			}
			est, eerr := EstimateSource(context.Background(), srv.URL, Options{})
			if eerr != nil {
				t.Fatalf("estimate: %v", eerr)
			}
			if est == nil || est.Files != -1 {
				t.Fatalf("a corrupt record must not project a count: %+v", est)
			}
		})
	}
	// The control: the same rewrite carrying the entry's honest size
	// (the ZIP64 form of a small value) indexes and opens as before.
	honest := withZip64UncompSize(t, base, uint64(len(aBody)))
	srv := serveBytesRange(t, "application/zip", honest)
	loc, err := OpenLocation(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatalf("an honest ZIP64 size must index: %v", err)
	}
	defer loc.Close()
	rc, size, oerr := loc.OpenFile(context.Background(), "a-result.json")
	if oerr != nil {
		t.Fatalf("open: %v", oerr)
	}
	data, rerr := io.ReadAll(rc)
	_ = rc.Close() // the test's own read-side close: the member was read to its end above
	if rerr != nil || string(data) != aBody || size != int64(len(aBody)) {
		t.Fatalf("honest ZIP64 member: %d bytes (size %d, err %v), want %d", len(data), size, rerr, len(aBody))
	}
}

// TestZipRangeCentralDirReadCap pins finding 3: a declared central
// directory over the read cap is a typed refusal issued BEFORE the
// directory bytes are fetched (the 512MiB-cdSize-in-a-1GiB-file memory
// bomb never materializes — not one byte of the directory transfers).
func TestZipRangeCentralDirReadCap(t *testing.T) {
	base := buildZip(t, map[string]string{
		"allure-results/a-result.json": `{"uuid":"a","status":"passed"}`,
	}, false)
	// A 100 MiB sparse archive: real zip at the head, zeros, then a
	// crafted EOCD claiming a 70 MiB central directory at offset 0 (the
	// span checks pass — 70 MiB < 100 MiB — only the cap refuses).
	total := int64(100 << 20)
	eocd := make([]byte, zipEOCDLen)
	binary.LittleEndian.PutUint32(eocd, zipSigEOCD)
	binary.LittleEndian.PutUint16(eocd[10:], 1)      // entries
	binary.LittleEndian.PutUint32(eocd[12:], 70<<20) // cdSize
	binary.LittleEndian.PutUint32(eocd[16:], 0)      // cdOff

	var rangeGets int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&rangeGets, 1)
		w.Header().Set("Content-Type", "application/zip")
		http.ServeContent(w, r, "", time.Time{}, io.NewSectionReader(
			&prefixSuffixReader{prefix: base, size: total, tail: eocd, tailAt: total - int64(len(eocd))}, 0, total))
	}))
	t.Cleanup(srv.Close)

	loc := bareLoc(t, srv.URL)
	_, _, err := zipRangeIndex(context.Background(), loc, srv.URL)
	if !errors.Is(err, ErrCentralDirTooLarge) {
		t.Fatalf("err = %v, want ErrCentralDirTooLarge", err)
	}
	// Exactly ONE ranged request (the tail probe): the capped directory
	// body was never fetched.
	if n := atomic.LoadInt32(&rangeGets); n != 1 {
		t.Fatalf("range requests = %d, want 1 (the tail probe only)", n)
	}
}

// prefixSuffixReader is a sparse ReaderAt: prefix bytes at the head,
// tail bytes at the end, zeros between (a 100 MiB virtual archive
// without 100 MiB of memory).
type prefixSuffixReader struct {
	prefix []byte
	tail   []byte
	tailAt int64
	size   int64
}

func (r *prefixSuffixReader) ReadAt(p []byte, off int64) (int, error) {
	if off >= r.size {
		return 0, io.EOF
	}
	n := int64(len(p))
	if off+n > r.size {
		n = r.size - off
	}
	src := func(i int64) byte {
		switch {
		case i < int64(len(r.prefix)):
			return r.prefix[i]
		case i >= r.tailAt:
			return r.tail[i-r.tailAt]
		default:
			return 0
		}
	}
	for i := int64(0); i < n; i++ {
		p[i] = src(off + i)
	}
	return int(n), nil
}

// TestZipRangeManyMembersRoundTrip pins finding 4's rewrite: member
// lookup goes through the index-time path map and span ends through the
// sorted offset list — every member of a 400-entry archive still opens
// byte-exact (the linear scans this replaces were O(n) per open and
// O(n²) per archive at the 200k cap).
func TestZipRangeManyMembersRoundTrip(t *testing.T) {
	const n = 400
	files := map[string]string{}
	for i := 0; i < n; i++ {
		files[fmt.Sprintf("allure-results/f%04d-result.json", i)] =
			fmt.Sprintf(`{"uuid":"u%04d","status":"passed","n":%d}`, i, i)
	}
	raw := buildZip(t, files, true)
	srv := serveBytesRange(t, "application/zip", raw)

	loc, err := OpenLocation(context.Background(), srv.URL, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	zf, ok := loc.f.(*zipRangeFetcher)
	if !ok {
		t.Fatalf("transport = %T, want the range fetcher", loc.f)
	}
	if len(zf.byPath) != n || len(zf.offsets) != n {
		t.Fatalf("index maps wrong: %d paths, %d offsets, want %d", len(zf.byPath), len(zf.offsets), n)
	}
	for name, want := range files {
		rc, _, oerr := loc.OpenFile(context.Background(), path.Base(name))
		if oerr != nil {
			t.Fatalf("open %s: %v", name, oerr)
		}
		got, rerr := io.ReadAll(rc)
		_ = rc.Close()
		if rerr != nil {
			t.Fatalf("read %s: %v", name, rerr)
		}
		if string(got) != want {
			t.Fatalf("member %s corrupted (%d vs %d bytes)", name, len(got), len(want))
		}
	}
}
