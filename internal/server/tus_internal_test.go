// tus white-box tests (package server): the expiration sweep, the env
// knobs, the Location rewrite, the id-shape guard, and the ResponseWriter
// Unwrap chain tusd v2 requires (ResponseController deadline control).
package server

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

func TestTusOptionsFromEnv(t *testing.T) {
	env := map[string]string{
		"TESTORAMA_TUS_MAX_MB":      "1024",
		"TESTORAMA_TUS_TTL":         "2h",
		"TESTORAMA_TUS_STAGING_DIR": "/data/stage",
	}
	get := func(k string) string { return env[k] }
	opts := tusOptionsFromEnv(get)
	if opts.MaxSize != int64(1024)<<20 {
		t.Fatalf("MaxSize = %d", opts.MaxSize)
	}
	if opts.TTL != 2*time.Hour {
		t.Fatalf("TTL = %v", opts.TTL)
	}
	if opts.StagingDir != "/data/stage" {
		t.Fatalf("StagingDir = %q", opts.StagingDir)
	}
	// Defaults + garbage tolerance.
	opts = tusOptionsFromEnv(func(string) string { return "" })
	if opts.TTL != 24*time.Hour || opts.MaxSize != int64(5120)<<20 || opts.Workers != 4 {
		t.Fatalf("defaults = %v %d %d", opts.TTL, opts.MaxSize, opts.Workers)
	}
	opts = tusOptionsFromEnv(func(k string) string {
		if k == "TESTORAMA_TUS_MAX_MB" {
			return "nope"
		}
		return ""
	})
	if opts.MaxSize != int64(5120)<<20 {
		t.Fatalf("garbage MAX_MB must keep default, got %d", opts.MaxSize)
	}
	// 0 = unlimited is honored (tusd semantics).
	opts = tusOptionsFromEnv(func(k string) string {
		if k == "TESTORAMA_TUS_MAX_MB" {
			return "0"
		}
		return ""
	})
	if opts.MaxSize != 0 {
		t.Fatalf("MAX_MB=0 must mean unlimited, got %d", opts.MaxSize)
	}
	// Worker-pool knob: honored within 1..64; garbage / out-of-range keeps
	// the default (a bad env must never disable the pool entirely).
	opts = tusOptionsFromEnv(func(k string) string {
		if k == "TESTORAMA_TUS_WORKERS" {
			return "8"
		}
		return ""
	})
	if opts.Workers != 8 {
		t.Fatalf("WORKERS=8 must be honored, got %d", opts.Workers)
	}
	for _, v := range []string{"nope", "0", "-3", "65", ""} {
		opts = tusOptionsFromEnv(func(k string) string {
			if k == "TESTORAMA_TUS_WORKERS" {
				return v
			}
			return ""
		})
		if opts.Workers != 4 {
			t.Fatalf("WORKERS=%q must keep the default 4, got %d", v, opts.Workers)
		}
	}
}

func TestTusIDGuard(t *testing.T) {
	for _, id := range []string{"fadffe6b1da1a67cedce17aedd73f58e", "a-b_C9"} {
		if !tusIDRe.MatchString(id) {
			t.Fatalf("server-shaped id %q must pass", id)
		}
	}
	for _, id := range []string{"..", "a..b", ".x", "x.", "a/b", "a\\b", "", strings.Repeat("x", 65), "a b", "a%20b"} {
		if tusIDRe.MatchString(id) {
			t.Fatalf("foreign shape %q must be rejected (filestore path-join safety)", id)
		}
	}
}

// TestTusSweepStaged: only uploads whose EVERY sidecar is older than the
// TTL are reaped; fresh partials and foreign files stay.
func TestTusSweepStaged(t *testing.T) {
	dir := t.TempDir()
	p := &tusPlane{stagingDir: dir, ttl: time.Hour}
	old := time.Now().Add(-2 * time.Hour)
	fresh := time.Now().Add(-time.Minute)

	write := func(name string, at time.Time) {
		fp := filepath.Join(dir, name)
		os.WriteFile(fp, []byte("x"), 0o644)
		os.Chtimes(fp, at, at)
	}
	write("old1", old)      // abandoned data file
	write("old1.info", old) // its info
	write("old1.lock", old) // its stale lock
	write("fresh1", fresh)  // live partial
	write("fresh1.info", fresh)
	write("foreign.txt", old) // not an upload id — untouched
	write(".hidden", old)     // dotfile — untouched

	seen, freed, err := p.sweepStaged(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if seen != 2 { // old1 + fresh1 groups only
		t.Fatalf("uploads seen = %d, want 2", seen)
	}
	if freed == 0 {
		t.Fatal("sweep reported no bytes freed")
	}
	for _, gone := range []string{"old1", "old1.info", "old1.lock"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Fatalf("%s must be swept", gone)
		}
	}
	for _, keep := range []string{"fresh1", "fresh1.info", "foreign.txt", ".hidden"} {
		if _, err := os.Stat(filepath.Join(dir, keep)); err != nil {
			t.Fatalf("%s must survive: %v", keep, err)
		}
	}
}

// TestTusLocationWriterRewrite: tusd's absolute Location becomes the
// mount-relative form exactly once, before any byte leaves.
func TestTusLocationWriterRewrite(t *testing.T) {
	rec := httptest.NewRecorder()
	lw := &locationWriter{ResponseWriter: rec, mount: "/api/v1/projects/ci/testruns/l1/attachments/upload"}
	lw.Header().Set("Location", "http://example.com/fadffe6b1da1a67")
	lw.WriteHeader(http.StatusCreated)
	if got := rec.Header().Get("Location"); got != "/api/v1/projects/ci/testruns/l1/attachments/upload/fadffe6b1da1a67" {
		t.Fatalf("Location = %q", got)
	}
	// Idempotent: a second WriteHeader cannot re-cut the header.
	lw.WriteHeader(http.StatusOK)
	if got := rec.Header().Get("Location"); got != "/api/v1/projects/ci/testruns/l1/attachments/upload/fadffe6b1da1a67" {
		t.Fatalf("Location rewritten twice: %q", got)
	}
}

// deadlineWriter is the native writer stand-in: the layer that DOES
// implement the ResponseController hooks (in production: the conn).
type deadlineWriter struct {
	*httptest.ResponseRecorder
	deadlineSet bool
}

func (d *deadlineWriter) SetWriteDeadline(t time.Time) error { d.deadlineSet = true; return nil }

// TestTusUnwrapChainPenetration: the full wrapper stack over a tusd
// handler — shapingWriter (versioning) outside locationWriter (tus mount)
// — must let http.NewResponseController reach the native writer's
// deadline hooks. Without Unwrap on EITHER wrapper, tusd v2 logs
// NetworkControlError and loses per-request body-read deadlines (the
// usage-package.md caveat this slice exists to close).
func TestTusUnwrapChainPenetration(t *testing.T) {
	native := &deadlineWriter{ResponseRecorder: httptest.NewRecorder()}
	var w http.ResponseWriter = native
	w = &locationWriter{ResponseWriter: w, mount: "/m"}
	// shapingWriter only buffers JSON shaper responses; its passthrough
	// path (no shaper) is the shape every tus response takes.
	w = &shapingWriter{ResponseWriter: w, shaper: nil}

	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatalf("SetWriteDeadline through the wrapper stack: %v", err)
	}
	if !native.deadlineSet {
		t.Fatal("deadline never reached the native writer — an Unwrap is missing")
	}
	// And the shapingWriter path buffers nothing without a shaper: writes
	// flow straight through.
	if _, err := w.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if native.Body.String() != "x" {
		t.Fatalf("passthrough write lost: %q", native.Body.String())
	}
}

// TestTusStagingDirReservedNames: the storage helper refuses the reserved
// namespaces and multi-segment names (blobs/, tmp/ are not staging planes).
func TestTusStagingDirReservedNames(t *testing.T) {
	fs, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"tmp", "blobs", "blobs/x", "a/b", "..", "."} {
		if _, err := fs.StagingDir(bad); err == nil {
			t.Fatalf("StagingDir(%q) must be refused", bad)
		}
	}
	dir, err := fs.StagingDir("tus-staging")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dir, fs.Root()) {
		t.Fatalf("staging dir %q must live under the storage root", dir)
	}
	if strings.Contains(dir, "/blobs") || strings.Contains(dir, "/tmp/") {
		t.Fatalf("staging dir %q must not live inside blobs/ or tmp/", dir)
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		t.Fatalf("staging dir must exist: %v", err)
	}
}

// TestTusBlobKeyShape pins the logical blob key to the ingest lane's
// ORG-SCOPED content-addressed shape (the integration parity test pins
// behavior): {org}/blobs/{hash} — add-orgs-tenancy rule 7b.
func TestTusBlobKeyShape(t *testing.T) {
	h := strings.Repeat("ab", 32)
	if got := blobKeyTus(model.DefaultOrgID, h); got != model.DefaultOrgID+"/blobs/"+h {
		t.Fatalf("blobKeyTus = %q", got)
	}
}

// TestTusConsumePoolParallelism pins the throughput fix: the completion
// consumer is a worker POOL, not one goroutine — tusd's notify send is
// inline in the request handler (unbuffered channel), so a single
// consumer would serialize every upload's 204 behind one multi-GB hash.
// With n workers, n events must be in flight simultaneously; with 1,
// strictly one at a time.
func TestTusConsumePoolParallelism(t *testing.T) {
	for _, tc := range []struct {
		workers  int
		inFlight int
	}{{1, 1}, {4, 4}} {
		t.Run(fmt.Sprintf("workers=%d", tc.workers), func(t *testing.T) {
			src := make(chan int)
			arrived := make(chan int, tc.workers) // who reached the processing barrier
			release := make(chan struct{})
			done := make(chan struct{})
			go func() {
				defer close(done)
				poolConsume(src, func(ev int) {
					arrived <- ev
					<-release // hold the event until the test releases it
				}, tc.workers)
			}()
			for i := 1; i <= tc.workers; i++ {
				src <- i
			}
			expectInFlight(t, arrived, tc.inFlight)
			close(release)
			close(src)
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("pool did not drain after release")
			}
		})
	}
}

// expectInFlight asserts exactly n workers are blocked inside process —
// n arrive, and no n+1-th does while all are held.
func expectInFlight(t *testing.T, arrived chan int, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		select {
		case <-arrived:
		case <-time.After(2 * time.Second):
			t.Fatalf("expected %d concurrent in-flight jobs, saw only %d", n, i)
		}
	}
	select {
	case <-arrived:
		t.Fatalf("more than %d jobs ran concurrently (pool is wider than configured)", n)
	case <-time.After(100 * time.Millisecond):
	}
}

// TestTusEffectiveMimeMirror pins effectiveMimeTus to the ingest lane's
// effectiveMime behavior (the copy exists because the original is
// unexported): declared wins unless empty/generic, then magic bytes, then
// the utf-8 text fallback; a sniff-proof binary keeps the generic bucket.
func TestTusEffectiveMimeMirror(t *testing.T) {
	png := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("p"), 64)...)
	zip := append([]byte("PK\x03\x04"), bytes.Repeat([]byte("z"), 64)...)
	binary := append([]byte{0x00, 0x01, 0x02, 0x03}, bytes.Repeat([]byte("b"), 64)...)
	for _, tc := range []struct {
		head     []byte
		declared string
		want     string
	}{
		{png, "", "image/png"},                                           // sniff on empty
		{png, "application/octet-stream", "image/png"},                   // sniff on generic bucket
		{png, "Application/OCTET-Stream", "image/png"},                   // bucket match is case/whitespace tolerant
		{png, "video/mp4", "video/mp4"},                                  // declared (specific) wins
		{zip, "binary/octet-stream", "application/zip"},                  // other generic bucket + zip magic
		{[]byte("plain log text"), "", "text/plain; charset=utf-8"},      // no magic, NUL-free → text
		{binary, "application/octet-stream", "application/octet-stream"}, // NULs, no magic → declared stays
		{binary, "", ""}, // …and empty declared stays empty
		{nil, "", ""},    // empty head cannot sniff
		{png[:6], "", "text/plain; charset=utf-8"}, // truncated magic is NOT image/png (len-guarded); NUL-free → text
	} {
		if got := effectiveMimeTus(tc.head, tc.declared); got != tc.want {
			t.Fatalf("effectiveMimeTus(head, %q) = %q, want %q", tc.declared, got, tc.want)
		}
	}
}

// TestTusChecksumNormalization pins the restart-durability fix: the
// wrapper rewrites the declared sha256 into hex ASCII, because the staged
// .info is a JSON round trip and encoding/json replaces invalid UTF-8
// (raw digest bytes) with U+FFFD — a checksum declared before a restart
// could never verify after it. Both wire forms normalize; garbage is
// refused loudly (fail-loud, not fail-open on the integrity check).
func TestTusChecksumNormalization(t *testing.T) {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i*7 + 1)
	}
	rawHex := hex.EncodeToString(raw)

	meta := map[string]string{"sha256": string(raw)} // raw digest bytes
	if err := normalizeChecksumMeta(meta); err != nil {
		t.Fatalf("raw digest form must normalize: %v", err)
	}
	if meta["sha256"] != rawHex {
		t.Fatalf("raw digest normalized to %q, want %q", meta["sha256"], rawHex)
	}

	meta = map[string]string{"sha256": strings.ToUpper(rawHex)} // hex, sloppy case
	if err := normalizeChecksumMeta(meta); err != nil {
		t.Fatalf("hex form must normalize: %v", err)
	}
	if meta["sha256"] != rawHex {
		t.Fatalf("uppercase hex normalized to %q, want %q", meta["sha256"], rawHex)
	}

	// Absent key: untouched, no error.
	meta = map[string]string{"filename": "x.mp4"}
	if err := normalizeChecksumMeta(meta); err != nil {
		t.Fatalf("absent checksum must be a no-op: %v", err)
	}
	if _, ok := meta["sha256"]; ok {
		t.Fatal("absent checksum must not be injected")
	}

	// Garbage values: refused, not silently dropped.
	for _, bad := range []string{"zz", "abcd", strings.Repeat("g", 64), string(raw[:31])} {
		if err := normalizeChecksumMeta(map[string]string{"sha256": bad}); err == nil {
			t.Fatalf("garbage checksum %q must be refused", bad)
		}
	}

	// The durability property itself: normalized hex survives the .info
	// JSON round trip; the raw digest does not (the bug this pins).
	b, err := json.Marshal(map[string]string{"sha256": rawHex})
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]string
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back["sha256"] != rawHex {
		t.Fatal("normalized hex did not survive the JSON round trip")
	}
	b, _ = json.Marshal(map[string]string{"sha256": string(raw)})
	_ = json.Unmarshal(b, &back)
	if back["sha256"] == string(raw) {
		t.Fatal("raw digest unexpectedly survived the JSON round trip — recheck the fix rationale")
	}
}

var _ = context.Background // keep context imported for future sweep tests
