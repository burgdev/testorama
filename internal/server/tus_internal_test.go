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
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	tusd "github.com/tus/tusd/v2/pkg/handler"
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
		if err := os.WriteFile(fp, []byte("x"), 0o644); err != nil {
			t.Fatalf("write %s: %v", fp, err)
		}
		if err := os.Chtimes(fp, at, at); err != nil {
			t.Fatalf("chtimes %s: %v", fp, err)
		}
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
				poolConsume(context.Background(), src, func(ctx context.Context, ev int) {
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

// TestTusConsumePoolCancellationDrain pins the lifecycle half of the
// pool (fix-tus-pool-race): canceling the pool's context stops the
// dispatcher AND waits for the in-flight job — poolConsume returns only
// after every worker is done, so a caller that closes the plane's
// dependencies (the DB) after seeing consume return cannot race a
// promotion still in flight.
func TestTusConsumePoolCancellationDrain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	src := make(chan int)
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		poolConsume(ctx, src, func(ctx context.Context, ev int) {
			close(started)
			<-release // hold the worker inside process
		}, 4)
	}()
	src <- 1 // one event: a worker picks it up and parks inside process
	<-started
	cancel() // shutdown while one job is mid-flight
	select {
	case <-done:
		t.Fatal("pool returned while a job was still in flight")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("pool did not drain after cancellation + release")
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

// TestTusRecoverableUploadScan pins the BOOT-TIME RECOVERY scan (MUST 1,
// fix-tus-pool-race review): only a fully-received leftover (data file
// filled to its declared size, binding + checksum metadata intact in the
// .info) is fed back through finish. The .info's Offset field is NOT the
// criterion — tusd's filestore never re-persists it after chunks (it
// stays 0 on disk and GetUpload re-derives it from the data file), so the
// BYTES ON DISK are the only durable offset. Partials (the client resumes
// them via the protocol), deferred/partial-upload shapes, corrupt infos
// and data-less infos are not recovered — the TTL sweep owns those.
func TestTusRecoverableUploadScan(t *testing.T) {
	dir := t.TempDir()
	writeInfo := func(id string, fi tusd.FileInfo) {
		t.Helper()
		raw, err := json.Marshal(fi)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, id+".info"), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeData := func(id string, n int) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, id), make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	meta := tusd.MetaData{
		tusMetaProject:  "ci",
		tusMetaTestRun:  "run-1",
		"filename":      "recovered.bin",
		tusMetaChecksum: strings.Repeat("ab", 32), // normalized hex survives the .info round trip
	}

	// The recoverable shape, EXACTLY as the filestore leaves it on disk:
	// .info with a STALE Offset (WriteChunk never re-persists it — the
	// real leftover dump shows "Offset":0) and a data file filled to Size.
	writeInfo("complete1", tusd.FileInfo{ID: "complete1", Size: 16, Offset: 0, MetaData: meta})
	writeData("complete1", 16)
	info, why := recoverableUpload(dir, "complete1")
	if info == nil {
		t.Fatalf("completed leftover not recoverable: %q", why)
	}
	if info.Offset != 16 {
		t.Fatalf("recovered info offset = %d, want the derived full size", info.Offset)
	}
	if info.ID != "complete1" || info.Size != 16 || info.MetaData[tusMetaProject] != "ci" ||
		info.MetaData[tusMetaTestRun] != "run-1" || info.MetaData["filename"] != "recovered.bin" ||
		info.MetaData[tusMetaChecksum] != strings.Repeat("ab", 32) {
		t.Fatalf("recovered info lost its binding/metadata: %+v", info)
	}

	// Zero-byte completed upload: data file size == Size == 0 is complete.
	writeInfo("empty1", tusd.FileInfo{ID: "empty1", Size: 0, Offset: 0, MetaData: meta})
	writeData("empty1", 0)
	if info, _ := recoverableUpload(dir, "empty1"); info == nil {
		t.Fatal("zero-size completed leftover must be recoverable")
	}

	// Partials: data short of the declared size — the client resumes
	// these via the protocol, never us; a .info Offset claiming completion
	// must NOT change that verdict (the data file is the truth).
	writeInfo("partial1", tusd.FileInfo{ID: "partial1", Size: 32, Offset: 8, MetaData: meta})
	writeData("partial1", 8)
	if info, why := recoverableUpload(dir, "partial1"); info != nil {
		t.Fatalf("partial1 recovered (%q) — must be left to the client", why)
	}
	writeInfo("partial2", tusd.FileInfo{ID: "partial2", Size: 32, Offset: 32, MetaData: meta})
	writeData("partial2", 8)
	if info, _ := recoverableUpload(dir, "partial2"); info != nil {
		t.Fatal("partial2 (lying .info Offset, short data) must not be recovered — bytes on disk are the truth")
	}

	// Deferred / partial-upload shapes: not ours to promote.
	writeInfo("deferred1", tusd.FileInfo{ID: "deferred1", Size: 0, SizeIsDeferred: true, Offset: 4, MetaData: meta})
	writeData("deferred1", 4)
	if info, _ := recoverableUpload(dir, "deferred1"); info != nil {
		t.Fatal("size-deferred upload must not be recovered")
	}
	writeInfo("concat1", tusd.FileInfo{ID: "concat1", Size: 4, Offset: 4, IsPartial: true, MetaData: meta})
	writeData("concat1", 4)
	if info, _ := recoverableUpload(dir, "concat1"); info != nil {
		t.Fatal("partial-upload (concat) shape must not be recovered")
	}

	// Complete .info whose data file is gone: skipped loudly (nothing to
	// promote) — the sweep owns the remains.
	writeInfo("dataless1", tusd.FileInfo{ID: "dataless1", Size: 8, Offset: 8, MetaData: meta})
	if info, why := recoverableUpload(dir, "dataless1"); info != nil || why == "" {
		t.Fatalf("data-less leftover = (%v, %q), want skip with a reason", info, why)
	}

	// Corrupt .info: skipped loudly, no panic.
	if err := os.WriteFile(filepath.Join(dir, "corrupt1.info"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if info, why := recoverableUpload(dir, "corrupt1"); info != nil || !strings.Contains(why, "corrupt") {
		t.Fatalf("corrupt leftover = (%v, %q), want skip with a reason", info, why)
	}

	// Missing .info entirely: silent skip (sweep owns it).
	if info, why := recoverableUpload(dir, "ghost1"); info != nil || why != "" {
		t.Fatalf("vanished leftover = (%v, %q), want silent skip", info, why)
	}
}

// TestTusCloseWaitsForPoolDone pins MUST 2 (fix-tus-pool-race review):
// Server.Close WAITS for the tus completion pool's done channel — no
// worker may still be promoting after Close returns — and the wait is
// BOUNDED, so a wedged pool cannot hang shutdown forever (log-and-
// proceed; the wedged upload's bytes stay staged for boot recovery).
func TestTusCloseWaitsForPoolDone(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Draining pool: done closes 150ms in — Close must not return before
	// the pool is actually finished.
	done := make(chan struct{})
	s := &Server{log: log, tus: &tusPlane{done: done}}
	time.AfterFunc(150*time.Millisecond, func() { close(done) })
	start := time.Now()
	s.Close()
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("Close returned after %v — it did not wait for the pool drain", elapsed)
	}
	// Idempotent: a second Close returns immediately (no re-wait).
	s.Close()

	// Wedged pool: done never closes — Close proceeds at the bound.
	old := tusCloseWait
	tusCloseWait = 60 * time.Millisecond
	t.Cleanup(func() { tusCloseWait = old })
	s2 := &Server{log: log, tus: &tusPlane{done: make(chan struct{})}}
	start = time.Now()
	s2.Close()
	elapsed := time.Since(start)
	if elapsed < 50*time.Millisecond {
		t.Fatalf("wedged Close returned after %v — it did not honor the bound", elapsed)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("wedged Close hung for %v — the bound is not bounded", elapsed)
	}

	// No plane at all: nothing to wait on, instant.
	s3 := &Server{log: log}
	start = time.Now()
	s3.Close()
	if time.Since(start) > time.Second {
		t.Fatal("Close without a tus plane must not wait")
	}
}
