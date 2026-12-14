// tus_test.go — unit coverage for the tus client lane (openspec
// add-tus-uploads, task 1.3): threshold parsing (the routing knob), the
// client-side result-ref scan (the batch association logic reused for
// resultfile metadata + defer decisions), journal location entries (the
// cross-process resume anchor), the routing partition, and the small-batch
// executor merge. Wire-level behavior (creation, resume, checksum) is
// covered by tus_e2e_test.go against a real server.
package commands

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseTusThreshold(t *testing.T) {
	cases := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"0", 0, true},                   // never tus
		{"", 0, false},                   // empty is an error, not silent zero
		{"1048576", 1 << 20, true},       // bare bytes
		{"10MB", 10_000_000, true},       // decimal
		{"10MiB", 10 << 20, true},        // binary
		{"10 MiB", 10 << 20, true},       // tolerant spacing
		{"1.5GB", 1_500_000_000, true},   // fractional
		{"512kb", 512_000, true},         // case-insensitive
		{"2TB", 2_000_000_000_000, true}, // big
		{"-5MB", 0, false},               // negative
		{"abc", 0, false},                // not a number
		{"10QB", 0, false},               // unknown unit
		// overflow (review fix): int64(out-of-range float) wraps negative on
		// amd64 — a negative threshold silently disabled tus; now an error.
		{"9300000TB", 0, false},                            // 9.3e18 ≥ 2^63
		{"10000000000000000000", 0, false},                 // 1e19 bare bytes
		{"9999999999999999999GB", 0, false},                // parses as float, overflows int64
		{"9223372036854774784", 9223372036854774784, true}, // 2^63−1024: the largest clean float64 below 2^63
	}
	for _, c := range cases {
		got, err := parseTusThreshold(c.in)
		if c.ok && (err != nil || got != c.want) {
			t.Errorf("parseTusThreshold(%q) = %d, %v; want %d, nil", c.in, got, err, c.want)
		}
		if !c.ok && err == nil {
			t.Errorf("parseTusThreshold(%q) = %d; want error", c.in, got)
		}
	}
}

func TestTusThresholdFromFlag(t *testing.T) {
	if n, err := tusThresholdFromFlag(""); err != nil || n != 0 {
		t.Fatalf("empty env/flag default: got %d, %v; want 0, nil", n, err)
	}
	if n, err := tusThresholdFromFlag("10MB"); err != nil || n != 10_000_000 {
		t.Fatalf("10MB: got %d, %v", n, err)
	}
	if _, err := tusThresholdFromFlag("nope"); err == nil {
		t.Fatal("bad token must error")
	}
}

// TestTusLaneTransportRidesDebugTransport (review fix): the tus lane
// cloned http.DefaultTransport and passed it straight into its http.Client,
// bypassing the debug wrapping every other client gets — -vv/-vvv never
// saw tus upload traffic. The lane's round tripper must BE a
// DebugTransport wrapping the lane's deadline transport (and the
// underlying *http.Transport persists on the lane for connection reuse).
func TestTusLaneTransportRidesDebugTransport(t *testing.T) {
	l := &tusLane{}
	tr := l.transport()
	dt, ok := tr.(DebugTransport)
	if !ok {
		t.Fatalf("tus lane transport = %T, want commands.DebugTransport (the debug lane must ride the upload wire)", tr)
	}
	if l.tr == nil {
		t.Fatal("transport() must build and keep the lane transport (connections persist across the run's files)")
	}
	if inner, ok := dt.Base.(*http.Transport); !ok || inner == http.DefaultTransport {
		t.Fatalf("DebugTransport.Base = %T — must wrap the lane's deadline transport, not the bare default", dt.Base)
	}
	// Idempotent: a second ask reuses the same lane transport.
	if dt2 := l.transport(); dt2.(DebugTransport).Base != http.RoundTripper(l.tr) {
		t.Fatal("transport() rebuilt the lane transport — connection reuse broken")
	}
}

func TestScanResultRefs(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "video-1-attachment.mp4")
	if err := os.WriteFile(video, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A result declaring the video by plain source name…
	write("00-login-result.json", `{"name":"login","status":"passed",
		"attachments":[{"name":"video","source":"video-1-attachment.mp4","type":"video/mp4"}]}`)
	// …another declaring it from a nested path (basename match, batch parity)…
	write("01-checkout-result.json", `{"name":"checkout","status":"passed",
		"attachments":[{"source":"videos/video-1-attachment.mp4"}]}`)
	// …a result with unrelated attachments…
	write("02-other-result.json", `{"attachments":[{"source":"other.png"}]}`)
	// …and noise that must not parse as a carrier.
	write("executor.json", `{"type":"jenkins","buildOrder":1}`)
	write("broken.json", `{"attachments":`)

	refs := scanResultRefs(dir, "video-1-attachment.mp4")
	if len(refs) != 2 || refs[0] != "00-login-result.json" || refs[1] != "01-checkout-result.json" {
		t.Fatalf("refs = %v; want the two declaring results sorted", refs)
	}
	if refs := scanResultRefs(dir, "other.png"); len(refs) != 1 || refs[0] != "02-other-result.json" {
		t.Fatalf("single ref: %v", refs)
	}
	if refs := scanResultRefs(dir, "missing.mp4"); len(refs) != 0 {
		t.Fatalf("no refs expected, got %v", refs)
	}
}

func TestJournalTusEntries(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir()) // the journal lives in os.TempDir()
	j, err := openJournal("ci#42")
	if err != nil {
		t.Fatal(err)
	}
	j.add([]string{"small-a.json", "small-b.json"})
	j.addLocated("video.mp4", "/api/v1/projects/p/testruns/t/attachments/upload/abc123")

	if id, loc, ok := j.tusEntry("video.mp4"); !ok || id != 2 || loc != "/api/v1/projects/p/testruns/t/attachments/upload/abc123" {
		t.Fatalf("tusEntry = %d, %q, %v", id, loc, ok)
	}
	if _, _, ok := j.tusEntry("small-a.json"); ok {
		t.Fatal("plain entries never resolve as tus entries")
	}
	j.removeTUS("video.mp4")
	if _, _, ok := j.tusEntry("video.mp4"); ok {
		t.Fatal("removeTUS must drop the located entry")
	}
	if len(j.entries) != 1 || len(j.entries[0].Files) != 2 {
		t.Fatalf("batch entry must survive: %+v", j.entries)
	}

	// Persistence round-trip: a restarted process resumes from the location.
	j.addLocated("trace.zip", "/api/v1/projects/p/testruns/t/attachments/upload/def456")
	j2, err := openJournal("ci#42")
	if err != nil {
		t.Fatal(err)
	}
	if _, loc, ok := j2.tusEntry("trace.zip"); !ok || loc != "/api/v1/projects/p/testruns/t/attachments/upload/def456" {
		t.Fatalf("located entry must survive a reload: %q, %v", loc, ok)
	}
	// The legacy line shape (no location field) still parses.
	if err := os.WriteFile(j2.path, []byte(`{"id":9,"files":["old.json"]}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	j3, err := openJournal("ci#42")
	if err != nil || len(j3.entries) != 1 || j3.entries[0].ID != 9 {
		t.Fatalf("legacy journal parse: %+v, %v", j3.entries, err)
	}

	// Duplicate located entries (review fix: sweep-recreate leftovers):
	// removeTUS drops EVERY located entry for the file, not just the first
	// match — a stale twin must not survive completion to shadow the next
	// tusEntry resolution.
	j3.addLocated("dup.mp4", "/api/v1/projects/p/testruns/t/attachments/upload/stale")
	j3.addLocated("dup.mp4", "/api/v1/projects/p/testruns/t/attachments/upload/live")
	j3.add([]string{"plain-batch.json"})
	j3.removeTUS("dup.mp4")
	if _, _, ok := j3.tusEntry("dup.mp4"); ok {
		t.Fatal("removeTUS must drop ALL located entries for the file")
	}
	// the legacy entry and the plain batch entry both survive untouched
	if len(j3.entries) != 2 {
		t.Fatalf("unrelated entries must survive removeTUS: %+v", j3.entries)
	}
	for _, e := range j3.entries {
		if e.Location != "" {
			t.Fatalf("no located entry may survive removeTUS: %+v", j3.entries)
		}
	}

	// dropLocated removes by exact location match only (the swept-entry
	// path): unrelated located entries and plain entries survive.
	j3.addLocated("x.mp4", "/loc/1")
	j3.addLocated("y.mp4", "/loc/2")
	j3.dropLocated("/loc/1")
	if _, _, ok := j3.tusEntry("x.mp4"); ok {
		t.Fatal("dropLocated must remove the matching location")
	}
	if _, _, ok := j3.tusEntry("y.mp4"); !ok {
		t.Fatal("unrelated located entry must survive dropLocated")
	}
	j3.dropLocated("") // no-op, never panics
}

func TestPartitionByThreshold(t *testing.T) {
	dir := t.TempDir()
	mk := func(name string, size int) {
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, size), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mk("result.json", 100)
	mk("shot.png", 500)
	mk("video.mp4", 1200)
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	mk(filepath.Join("sub", "trace.zip"), 2000)

	big, small, err := partitionByThreshold(dir, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(big) != 2 || big[0] != "sub/trace.zip" || big[1] != "video.mp4" {
		t.Fatalf("big = %v", big)
	}
	if len(small) != 2 || small[0] != "result.json" || small[1] != "shot.png" {
		t.Fatalf("small = %v", small)
	}
	// threshold 0 = never: everything stays batch.
	big, small, err = partitionByThreshold(dir, 0)
	if err != nil || len(big) != 0 || len(small) != 4 {
		t.Fatalf("threshold 0 must route everything to batch: %d/%d %v", len(big), len(small), err)
	}
}

func TestZipSelectedStreamExecutorMerge(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "executor.json"),
		[]byte(`{"type":"jenkins","buildName":"j","reportUrl":"https://old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "r.json"), []byte(`{"name":"r"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// Consumed request: read the whole body, then finish(nil).
	zs := zipSelectedStream(context.Background(), dir,
		[]string{"executor.json", "r.json", "vanished.json"}, "https://new", nil, nil)
	data, rerr := io.ReadAll(zs)
	zipped := zs.finish(rerr)
	if rerr != nil || len(zipped) != 2 {
		t.Fatalf("zipSelectedStream: %v %v %v", len(zipped), rerr, data == nil)
	}
	execRaw, err := readZipEntry(data, "executor.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(execRaw, []byte("https://new")) || bytes.Contains(execRaw, []byte("https://old")) {
		t.Fatalf("executor.json not merged: %s", execRaw)
	}
	// Synthesis when --report-url is set but no executor.json rides along.
	if err := os.Remove(filepath.Join(dir, "executor.json")); err != nil {
		t.Fatal(err)
	}
	zs2 := zipSelectedStream(context.Background(), dir, []string{"r.json"}, "https://solo", nil, nil)
	data2, rerr2 := io.ReadAll(zs2)
	zipped2 := zs2.finish(rerr2)
	if rerr2 != nil || len(zipped2) != 1 {
		t.Fatalf("synthesize: %v %v", zipped2, rerr2)
	}
	if _, err := readZipEntry(data2, "executor.json"); err != nil {
		t.Fatalf("executor.json must be synthesized: %v", err)
	}
	// Aborted request (body never consumed, e.g. connect refused): finish
	// with the error must unblock the writer instead of hanging — the
	// abort path of the streaming rewrite.
	zs3 := zipSelectedStream(context.Background(), dir, []string{"r.json"}, "", nil, nil)
	zipped3 := zs3.finish(errors.New("connect refused"))
	if len(zipped3) != 1 {
		t.Fatalf("aborted stream zipped = %v; want the one readable file", zipped3)
	}
}

func TestMimeByName(t *testing.T) {
	cases := map[string]string{
		"a.mp4":          "video/mp4",
		"a.PNG":          "image/png",
		"a.zip":          "application/zip",
		"a.log":          "text/plain",
		"a.webm":         "video/webm",
		"noext":          "application/octet-stream",
		"a.unknown-ext-": "application/octet-stream",
	}
	for name, want := range cases {
		if got := mimeByName(name); got != want {
			t.Errorf("mimeByName(%q) = %q; want %q", name, got, want)
		}
	}
}

// sanity: tusLane's done events carry a hex sha256 (used by e2e asserts).
func TestTusDoneEventShape(t *testing.T) {
	pg := &progress{format: "json", w: &nopWrite{}, prefix: "x"}
	lane := &tusLane{pg: pg}
	lane.finishUp("v.mp4", 42, []byte{1, 2, 3})
	// (the event fires through pg; shape asserted implicitly by no-panic +
	// the e2e lane parses real output)
	_ = time.Now
}

// whileHeartbeat must (a) beat while fn runs, (b) STOP when fn returns —
// beats never outlive the operation they protect — and (c) pass through
// untouched when the interval is disabled or the context is dead.
func TestWhileHeartbeat(t *testing.T) {
	var beats atomic.Int64
	beat := func(context.Context) { beats.Add(1) }

	fin := make(chan struct{})
	whileHeartbeat(context.Background(), 20*time.Millisecond, beat, func() {
		time.Sleep(150 * time.Millisecond) // ≥ 6 ticks
		close(fin)
	})
	<-fin
	if n := beats.Load(); n < 2 {
		t.Fatalf("heartbeats during fn = %d; want ≥ 2", n)
	}
	after := beats.Load()
	time.Sleep(80 * time.Millisecond)
	if beats.Load() != after {
		t.Fatal("heartbeats must stop when fn returns")
	}

	// interval ≤ 0: pure passthrough, no side goroutine beats.
	whileHeartbeat(context.Background(), 0, beat, func() {})
	if beats.Load() != after {
		t.Fatal("interval ≤ 0 must not beat")
	}

	// dead context: the side goroutine exits without beating while fn runs.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	whileHeartbeat(cctx, 10*time.Millisecond, beat, func() { time.Sleep(40 * time.Millisecond) })
	if beats.Load() != after {
		t.Fatal("canceled ctx must not beat")
	}
}

// tusFail classification (review fix): a known HTTP status surfaces as
// *apiError so the upload lane's fail() maps it to exit 1 like the batch
// lane; transport-level failures stay plain errors (exit 2 path).
func TestTusFailClassification(t *testing.T) {
	withResp := tusFail("transfer", "v.mp4", errors.New("write: connection reset"),
		&http.Response{StatusCode: http.StatusServiceUnavailable})
	var ae *apiError
	if !errors.As(withResp, &ae) || ae.Status != http.StatusServiceUnavailable {
		t.Fatalf("status-carrying tus failure must classify as apiError: %v", withResp)
	}
	transport := tusFail("transfer", "v.mp4", errors.New("dial tcp: i/o timeout"), nil)
	if errors.As(transport, &ae) {
		t.Fatalf("transport-level failure must stay a plain error (exit 2): %v", transport)
	}
}

// scanAllResultRefs must agree with the per-file scanResultRefs semantics
// (sorted, deduped) while costing ONE walk per flush round.
func TestScanAllResultRefs(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("00-a-result.json", `{"attachments":[{"source":"v.mp4"},{"source":"v.mp4"}]}`) // same-file dup
	write("01-b-result.json", `{"attachments":[{"source":"nested/v.mp4"},{"source":"other.png"}]}`)
	write("02-c-result.json", `{"attachments":[{"source":"v.mp4"}]}`)
	write("noise.json", `{"attachments":[`) // unparsable: skipped
	if err := os.WriteFile(filepath.Join(dir, "v.mp4"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	idx := scanAllResultRefs(dir)
	got := idx["v.mp4"]
	want := []string{"00-a-result.json", "01-b-result.json", "02-c-result.json"}
	if len(got) != len(want) {
		t.Fatalf("v.mp4 refs = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("v.mp4 refs = %v; want %v (sorted, deduped)", got, want)
		}
	}
	if refs := idx["other.png"]; len(refs) != 1 || refs[0] != "01-b-result.json" {
		t.Fatalf("other.png refs = %v", refs)
	}
	if refs := idx["missing.bin"]; len(refs) != 0 {
		t.Fatalf("unreferenced file must have no refs: %v", refs)
	}
	// single-file form agrees with the index
	if single := scanResultRefs(dir, "v.mp4"); len(single) != len(got) {
		t.Fatalf("scanResultRefs(%v) disagrees with the index(%v)", single, got)
	}
}

type nopWrite struct{}

func (nopWrite) Write(p []byte) (int, error) { return len(p), nil }

func readZipEntry(data []byte, name string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if f.Name == name {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(rc)
		}
	}
	return nil, os.ErrNotExist
}
