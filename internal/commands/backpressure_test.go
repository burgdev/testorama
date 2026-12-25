package commands

// backpressure_test.go — the CLI's storage-backpressure pins (openspec
// add-storage-backpressure, design section 9): pin 8 (the agent's postBatch
// against a server answering 429 storage-slow twice then 200: the bodies are
// not re-sent, the files return to the pending head, each next flush waits
// at least the Retry-After, the sizes read 50, 25, 12, the line prints
// exactly once, the batch lands; a 503 re-sends the same body after
// max(backoff x (1 + U), Retry-After)) and pin 9 (the adaptive growth under
// a PASSED ceiling of 500: 50, 50, 100, 100, 200, 200, 400, 400, 500, 500,
// 500 against 100ms answers; one slow answer resets the consecutive count
// without shrinking). The default's return to 50 (openspec
// fix-micro-2026-12-24-batch-files-default, the owner's ruling of Dec 24):
// pin 10 (the help of testo run and testo watch names --batch-files's
// default 50) and pin 11 (the adaptive ceiling is the flag's value: at the
// default every batch reads 50; passed, the sizes grow up to it).

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/testutil/cienv"
)

// bpAnswer is one scripted answer of the fake server.
type bpAnswer struct {
	status     int
	retryAfter int           // seconds; 0 = no header
	delay      time.Duration // held before answering
}

// bpServer answers the agent's batch POSTs from a script and records every
// post (its time and its file count).
type bpServer struct {
	mu       sync.Mutex
	srv      *httptest.Server
	mux      *http.ServeMux // a pin adds its own routes (the drain pins' tus mount)
	script   []bpAnswer
	posts    []bpPost
	finishes int
}

func (s *bpServer) finishCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finishes
}

type bpPost struct {
	at    time.Time
	files int
	body  string // the body's identity: the zipped file names, in order
}

func newBpServer(t *testing.T, script ...bpAnswer) *bpServer {
	t.Helper()
	s := &bpServer{script: script}
	mux := http.NewServeMux()
	s.mux = mux
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{tr}/uploads", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		files, names := zipCount(t, raw)
		s.mu.Lock()
		s.posts = append(s.posts, bpPost{at: time.Now(), files: files, body: names})
		ans := bpAnswer{status: http.StatusOK}
		if len(s.script) > 0 {
			ans, s.script = s.script[0], s.script[1:]
		}
		s.mu.Unlock()
		if ans.delay > 0 {
			time.Sleep(ans.delay)
		}
		if ans.status >= 400 {
			if ans.retryAfter > 0 {
				w.Header().Set("Retry-After", fmt.Sprint(ans.retryAfter))
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(ans.status)
			code := "storage-slow"
			if ans.status != http.StatusTooManyRequests {
				code = "storage-busy"
			}
			_, _ = fmt.Fprintf(w, `{"status":%d,"error":%q,"message":"scripted"}`, ans.status, code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"batchId":"b1","projectId":"acme","testrunId":"tr-1","lifecycle":"live","verdict":"unknown","counters":{"passed":0,"total":0},"files":[]}`)
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{tr}/finish", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		s.mu.Lock()
		s.finishes++
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"id":"tr-1","lifecycle":"finished","verdict":"unknown","counters":{"passed":0,"total":0}}`)
	})
	// The create call prepare makes (pin 11 drives the whole watch lane;
	// the direct-agent pins never reach it).
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprint(w, `{"id":"tr-1","projectId":"acme","externalRef":"ci#bp","lifecycle":"live","verdict":"unknown","counters":{"passed":0,"total":0}}`)
	})
	s.srv = httptest.NewServer(mux)
	t.Cleanup(s.srv.Close)
	return s
}

func zipCount(t *testing.T, raw []byte) (int, string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Logf("not a zip body of %d bytes: %v", len(raw), err)
		return 0, ""
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	return len(zr.File), strings.Join(names, ",")
}

func (s *bpServer) postLog() []bpPost {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]bpPost(nil), s.posts...)
}

// newBpAgent is a bare live agent over n result files, all queued, on the
// server: the shape of testo run's agent with --batch-files at ceiling (50,
// the default, or a value an operator passes), the adaptive size on, its
// json events captured.
func newBpAgent(t *testing.T, srv *bpServer, n, ceiling int) (*agent, *bytes.Buffer) {
	t.Helper()
	events, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	root := t.TempDir()
	a := &agent{
		cl: newClient(srv.srv.URL, "", 30*time.Second), project: "acme",
		ref: "ci#bp", root: root, title: "ci#bp", embedded: true, // testo run's agent: its line says "run"
		debounce: 50 * time.Millisecond, settle: time.Millisecond,
		batchFiles: ceiling, liveSize: initialLiveSize(ceiling), batchWait: time.Second, heartbeat: time.Hour, poll: time.Hour,
		uploaded: map[string]string{}, last: map[string]fileSig{}, changed: map[string]time.Time{},
		pendingSet: map[string]bool{}, journal: &journal{},
	}
	// The json lane on stdout, the TEXT lane (what production wires to
	// stderr: the once line's) on a buffer the pins read.
	a.pg = &progress{format: "json", w: events, tw: stderr, testRunID: "tr-1"}
	for i := 0; i < n; i++ {
		rel := fmt.Sprintf("r%05d.json", i)
		if err := os.WriteFile(filepath.Join(root, rel), []byte(fmt.Sprintf(`{"name":"result %d"}`, i)), 0o600); err != nil {
			t.Fatal(err)
		}
		a.pending = append(a.pending, rel)
		a.pendingSet[rel] = true
	}
	return a, events
}

func (s *bpServer) flushBatches(t *testing.T, a *agent, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if _, err := a.flushBatch(t.Context()); err != nil && !isStorageSlow(err) {
			t.Fatalf("flush %d: %v", i+1, err)
		}
	}
}

func isStorageSlow(err error) bool { return errors.Is(err, errStorageSlow) }

// TestPin8TheClientWaitsTheHeaderAndHalves: 429 storage-slow with
// Retry-After: 2 twice, then 200. The bodies are not re-sent (one POST per
// flush), the files return to the pending head, the sizes read 50, 25, 12,
// the next flush is not due before two seconds, the line prints exactly
// once, the json lane carries two throttled events, and the batch lands.
// Mutants: the header ignored reds the waits, the line per 429 reds the
// count, no halving reds the sizes.
func TestPin8TheClientWaitsTheHeaderAndHalves(t *testing.T) {
	srv := newBpServer(t,
		bpAnswer{status: http.StatusTooManyRequests, retryAfter: 2},
		bpAnswer{status: http.StatusTooManyRequests, retryAfter: 2},
		bpAnswer{status: http.StatusOK},
		bpAnswer{status: http.StatusTooManyRequests, retryAfter: 2})
	a, events := newBpAgent(t, srv, 120, 50) // the default ceiling

	start := time.Now()
	srv.flushBatches(t, a, 1)
	if got := a.liveSize; got != 25 {
		t.Fatalf("after the first 429 the size reads %d, want 25", got)
	}
	if len(a.pending) != 120 {
		t.Fatalf("%d files pending after the first 429, want all 120 back at the head", len(a.pending))
	}
	if a.pending[0] != "r00000.json" || a.pending[49] != "r00049.json" {
		t.Errorf("the files did not return to the HEAD of the queue: %v …", a.pending[:3])
	}
	if wait := a.throttledUntil.Sub(start); wait < 2*time.Second || wait > 2500*time.Millisecond {
		t.Errorf("the throttle waits %s, want the Retry-After's 2s", wait)
	}
	if a.flushDue(start.Add(1900 * time.Millisecond)) {
		t.Errorf("a flush is due 1.9s after the 429: the Retry-After of 2s is not honoured")
	}
	if !a.flushDue(start.Add(2100 * time.Millisecond)) {
		t.Errorf("no flush is due 2.1s after the 429")
	}
	if posts := srv.postLog(); len(posts) != 1 || posts[0].files != 50 {
		t.Fatalf("after the first flush the server saw %d posts (%v files), want one of 50 (the body is not re-sent)", len(posts), posts)
	}

	srv.flushBatches(t, a, 1)
	if got := a.liveSize; got != 12 {
		t.Fatalf("after the second 429 the size reads %d, want 12", got)
	}
	srv.flushBatches(t, a, 1)
	if got := a.liveSize; got != 12 {
		t.Errorf("after the landing the size reads %d, want still 12 (a landed batch never moves it)", got)
	}
	if posts := srv.postLog(); len(posts) != 3 {
		t.Fatalf("three flushes made %d posts, want 3 (one per flush: no body re-sent by the shared Retry)", len(posts))
	}
	if n := len(a.pending); n != 120-12 {
		t.Errorf("%d files pending after the landing, want %d", n, 120-12)
	}
	// The next 429 reaches the floor: 10.
	srv.flushBatches(t, a, 1)
	if got := a.liveSize; got != 10 {
		t.Errorf("after the next 429 the size reads %d, want the floor 10", got)
	}
	wantSizes := []int{50, 25, 12, 12}
	posts := srv.postLog()
	if len(posts) != 4 {
		t.Fatalf("four flushes made %d posts, want 4", len(posts))
	}
	for i, p := range posts {
		if p.files != wantSizes[i] {
			t.Errorf("post %d carried %d files, want %d", i+1, p.files, wantSizes[i])
		}
	}
	// The json lane: two throttled events with retryAfter and the new size.
	var evs []map[string]any
	dec := json.NewDecoder(events)
	for dec.More() {
		var e map[string]any
		if err := dec.Decode(&e); err != nil {
			t.Fatalf("decode event: %v", err)
		}
		evs = append(evs, e)
	}
	var throttled []map[string]any
	for _, e := range evs {
		if e["event"] == "throttled" {
			throttled = append(throttled, e)
		}
	}
	if len(throttled) != 3 {
		t.Fatalf("%d throttled events, want 3", len(throttled))
	}
	if throttled[0]["retryAfter"] != float64(2) || throttled[0]["batchFiles"] != float64(25) || throttled[1]["batchFiles"] != float64(12) || throttled[2]["batchFiles"] != float64(10) {
		t.Errorf("the throttled events read %+v", throttled)
	}
	// The once line.
	line := "testorama run: the storage is slow; waiting 2s and sending smaller batches"
	// The text lane is the agent's own (production wires it to stderr; the
	// line goes through it — progress.note — never around it).
	text := a.pg.textw().(*bytes.Buffer).String()
	if strings.Count(text, line) != 1 || strings.Count(text, "the storage is slow") != 1 {
		t.Errorf("the slow-storage line printed %d times, want exactly once (the text lane: %q)", strings.Count(text, "the storage is slow"), text)
	}
}

// TestPin8The503ReSendsTheSameBodyAfterTheHeader: a 503 storage-busy with
// Retry-After: 1 is retried by the shared Retry — the same body again —
// after max(backoff x (1 + U), Retry-After): at least the header's second,
// inside the jittered backoff's reach.
func TestPin8The503ReSendsTheSameBodyAfterTheHeader(t *testing.T) {
	srv := newBpServer(t,
		bpAnswer{status: http.StatusServiceUnavailable, retryAfter: 1},
		bpAnswer{status: http.StatusOK})
	a, _ := newBpAgent(t, srv, 50, 50) // the default ceiling
	srv.flushBatches(t, a, 1)
	posts := srv.postLog()
	if len(posts) != 2 {
		t.Fatalf("the server saw %d posts, want the 503 and its retry", len(posts))
	}
	if posts[0].body != posts[1].body || posts[0].files != 50 {
		t.Errorf("the retry did not re-send the same body of 50 files")
	}
	if gap := posts[1].at.Sub(posts[0].at); gap < time.Second || gap > 1500*time.Millisecond {
		t.Errorf("the retry came %s after the 503, want at least Retry-After's 1s and under 1.5s", gap)
	}
	if a.liveSize != 50 || !a.throttledUntil.IsZero() {
		t.Errorf("a 503 touched the adaptive size (%d) or the throttle (%v): only a 429 storage-slow does", a.liveSize, a.throttledUntil)
	}
}

// TestPin9TheAdaptiveGrowth: a server answering in 100ms; under a PASSED
// ceiling of 500 the sizes read 50, 50, 100, 100, 200, 200, 400, 400, 500,
// 500, 500 (3000 files, eleven flushes). Mutant: growth without the
// two-fast rule (the second batch reads 100).
func TestPin9TheAdaptiveGrowth(t *testing.T) {
	srv := newBpServer(t)
	srv.script = repeatAnswer(bpAnswer{status: http.StatusOK, delay: 100 * time.Millisecond}, 20)
	a, _ := newBpAgent(t, srv, 3000, 500) // a passed ceiling
	srv.flushBatches(t, a, 11)
	want := []int{50, 50, 100, 100, 200, 200, 400, 400, 500, 500, 500}
	posts := srv.postLog()
	if len(posts) != len(want) {
		t.Fatalf("%d posts, want %d", len(posts), len(want))
	}
	for i, p := range posts {
		if p.files != want[i] {
			t.Errorf("batch %d read %d files, want %d", i+1, p.files, want[i])
		}
	}
	if len(a.pending) != 0 {
		t.Errorf("%d files pending, want none", len(a.pending))
	}
}

// TestPin9ASlowAnswerResetsTheCountWithoutShrinking: one slow (3s) answer
// at size 100 resets the consecutive-fast count — the two following batches
// both read 100 before the doubling — and never shrinks the size.
func TestPin9ASlowAnswerResetsTheCountWithoutShrinking(t *testing.T) {
	srv := newBpServer(t)
	fast := bpAnswer{status: http.StatusOK, delay: 100 * time.Millisecond}
	slow := bpAnswer{status: http.StatusOK, delay: 3 * time.Second}
	srv.script = []bpAnswer{fast, fast, fast, slow, fast, fast, fast, fast}
	a, _ := newBpAgent(t, srv, 1050, 500) // a passed ceiling
	srv.flushBatches(t, a, 8)
	want := []int{50, 50, 100, 100, 100, 100, 200, 200}
	posts := srv.postLog()
	for i, p := range posts {
		if i < len(want) && p.files != want[i] {
			t.Errorf("batch %d read %d files, want %d", i+1, p.files, want[i])
		}
	}
}

// TestPin10TheDefaultIsFiftyInTheHelp: --batch-files defaults to 50 on
// both commands that carry it as the adaptive ceiling (testo run and testo
// watch). The default is read through each command's OWN FlagSet: `--help`
// renders it (SubUsage prints fs.FlagUsages() to the FlagSet's output) and
// the lane's captureOutput hands the rendering to the cell — never through
// a copy of the registration. Mutants: a default set back to 500 on one
// command reds that command's line alone; the help's words dropping the
// truth the default needs (the doubling only up to this value; the size
// stays 50 at the default) red the words.
func TestPin10TheDefaultIsFiftyInTheHelp(t *testing.T) {
	cienv.Scrub(t)
	for _, cmd := range []struct {
		name string
		fn   func([]string) error
	}{
		{"run", Run},
		{"watch", Watch},
	} {
		t.Run(cmd.name, func(t *testing.T) {
			_, help := captureOutput(t, func() error { return cmd.fn([]string{"--help"}) })
			line := flagLine(t, help, "--batch-files")
			if !strings.Contains(line, "(default 50)") {
				t.Errorf("%s --help renders --batch-files's default as %q, want \"(default 50)\"", cmd.name, line)
			}
			if strings.Contains(line, "500") {
				t.Errorf("%s --help still names 500 on --batch-files: %q", cmd.name, line)
			}
			for _, words := range []string{"CEILING of the adaptive live size", "up to this value", "at the default the size stays 50"} {
				if !strings.Contains(line, words) {
					t.Errorf("%s --help's --batch-files line lacks %q: %q", cmd.name, words, line)
				}
			}
		})
	}
}

// flagLine returns the one help line that documents the flag (`--name …`),
// or fails the cell when the help carries no such line.
func flagLine(t *testing.T, help, name string) string {
	t.Helper()
	for _, line := range strings.Split(help, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), name+" ") {
			return strings.TrimSpace(line)
		}
	}
	t.Fatalf("the help carries no %q line:\n%s", name, help)
	return ""
}

// TestPin11TheCeilingIsTheFlagValue: the adaptive ceiling is the flag's
// value, read through testo watch's own wiring — the FlagSet, the agent's
// batchFiles and liveSize — on the whole --once lane against the recording
// server. At the default every batch reads 50 (1000 files: twenty posts);
// with --batch-files 400 the sizes read 50, 50, 100, 100, 200, 200, 400,
// 400, 400, 400, 400 (2700 files: eleven posts). Mutants: a default of 500
// reds the default leg (the sizes grow); a ceiling that ignores the flag
// reds the legs (a constant 500: the default leg grows and the passed leg
// reads 500; a constant 50: the passed leg never grows); growth without
// its cap reds both (the default leg reads 100, the passed leg 800).
func TestPin11TheCeilingIsTheFlagValue(t *testing.T) {
	for _, leg := range []struct {
		name  string
		flags []string
		files int
		want  []int
	}{
		{"the default holds the size at 50", nil, 1000, repeatInt(50, 20)},
		{"a passed value is the ceiling", []string{"--batch-files", "400"}, 2700,
			[]int{50, 50, 100, 100, 200, 200, 400, 400, 400, 400, 400}},
	} {
		t.Run(leg.name, func(t *testing.T) {
			pinVerb(t)
			srv := newBpServer(t) // no script: every batch answered 200 at once, a fast answer
			root := bpResults(t, leg.files)
			args := append([]string{
				"--api-url", srv.srv.URL, "--project", "acme",
				"--testrun-ref", "pin11-" + t.Name(), "--results-dir", root,
				"--once", "--format", "json", "--settle", "10ms", "--debounce", "10ms",
			}, leg.flags...)
			_, _ = captureOutput(t, func() error { return Watch(args) })
			posts := srv.postLog()
			got := make([]int, len(posts))
			for i, p := range posts {
				got[i] = p.files
			}
			if !slices.Equal(got, leg.want) {
				t.Fatalf("under %v the batches read %v, want %v (%d files)", leg.flags, got, leg.want, leg.files)
			}
		})
	}
}

// bpResults writes n tiny result files into a fresh directory and
// returns it (the backpressure pins' own; upload_chunk_test.go has its
// writeResults of another shape).
func bpResults(t *testing.T, n int) string {
	t.Helper()
	root := t.TempDir()
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("r%05d-result.json", i)
		if err := os.WriteFile(filepath.Join(root, name), []byte(fmt.Sprintf(`{"name":"result %d"}`, i)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func repeatInt(v, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func repeatAnswer(a bpAnswer, n int) []bpAnswer {
	out := make([]bpAnswer, n)
	for i := range out {
		out[i] = a
	}
	return out
}
