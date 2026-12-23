//go:build linux || darwin

// testo_terminal_backpressure_e2e_test.go — the storage-slow line under
// the run wrapper's footer (openspec add-storage-backpressure, cli "The
// client waits the header and halves"; the terminal read's F2), in the
// wrapper's own e2e cell shape: the REAL `testo run` on a pty wrapping the
// stand-in (its cursor mid-row while it runs), a stub server speaking the
// server's own 429 storage-slow envelope, 120 results pre-seeded so the
// batches shrink where the stub's log can see them. The once-line takes the
// footer row and lands in NO row the command is writing (the pane's raw
// bytes carry it only inside the footer's save/restore writes), then prints
// again after the command's end sentinel, before the summary; the next
// flush waits the Retry-After and sends half the files.
//
// The cell is the evidence pair's engine too (the terminal read's F1): with
// TESTORAMA_BACKPRESSURE_SHOTS naming a directory it writes the pane's raw
// bytes (and every escape shown), the mid-run and end screens, the stub's
// request log and a manifest BEFORE any assertion — the base's binary reds
// the cell (its line lands in a command row) and its picture still lands
// (scripts/run-backpressure-terminal-pair.sh shoots both sides with it).
//
// Knobs (os.LookupEnv, the pipe golden's precedent): TESTORAMA_BACKPRESSURE_BIN
// — the wrapper binary under test (default: this package's build);
// TESTORAMA_BACKPRESSURE_SHOTS — the evidence directory (unset: no shots);
// TESTORAMA_BACKPRESSURE_SIDE and TESTORAMA_BACKPRESSURE_COMMIT — the
// manifest's words for the pair.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/testutil/term"
)

const (
	// slowLine is the once-line's words (the cli spec quotes it whole).
	slowLine = "the storage is slow"
	// onceLine is the line as this run prints it (Retry-After 1).
	onceLine = "testorama run: the storage is slow; waiting 1s and sending smaller batches"
	// seedResults is the pre-seeded results count: the first flush is the
	// live size's start (50), the 429 halves it (25), the stub's log shows it.
	seedResults = 120

	knobBin    = "TESTORAMA_BACKPRESSURE_BIN"
	knobShots  = "TESTORAMA_BACKPRESSURE_SHOTS"
	knobSide   = "TESTORAMA_BACKPRESSURE_SIDE"
	knobCommit = "TESTORAMA_BACKPRESSURE_COMMIT"
)

func knob(name string) string {
	v, _ := os.LookupEnv(name)
	return v
}

// slowPost is one upload POST the stub answered.
type slowPost struct {
	at     time.Time
	files  int
	status int
}

// slowStub is the stand-in Testorama server: the client's four endpoints,
// the FIRST upload POST answered with the server's own 429 storage-slow
// envelope (internal/server storageSlowAnswer's words and header), every
// later one the batch ack; every request logged.
type slowStub struct {
	*httptest.Server
	retryAfter int

	mu     sync.Mutex
	start  time.Time
	posts  []slowPost
	reqLog []string
}

const stubRunID = "run_01HSTUBSTUBSTUBSTUBSTUBSTUBS" // the run_ grammar's 30 chars

func newSlowStub(t *testing.T, retryAfter int) *slowStub {
	t.Helper()
	st := &slowStub{start: time.Now(), retryAfter: retryAfter}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/projects/", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		status := http.StatusNotFound
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/uploads"):
			files := 0
			if zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body))); err == nil {
				files = len(zr.File)
			}
			st.mu.Lock()
			n := len(st.posts) + 1
			answer := http.StatusOK
			if n == 1 {
				answer = http.StatusTooManyRequests
			}
			st.posts = append(st.posts, slowPost{at: time.Now(), files: files, status: answer})
			st.mu.Unlock()
			status = answer
			w.Header().Set("Content-Type", "application/json")
			if answer == http.StatusTooManyRequests {
				// The server's envelope, byte for byte in its words
				// (storageSlowAnswer): one code, the guidance, the header.
				w.Header().Set("Retry-After", fmt.Sprint(st.retryAfter))
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"status": 429, "error": "storage-slow",
					"message":  "the object storage is slow or saturated; the write was refused",
					"guidance": "retry shortly with the same request (uploads are idempotent); the testo CLI waits the Retry-After automatically",
				})
				break
			}
			acks := make([]map[string]any, files)
			for i := range acks {
				acks[i] = map[string]any{"filename": fmt.Sprintf("file-%03d", i+1), "status": "stored", "version": 1, "hash": fmt.Sprintf("h%064d", i+1)}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"batchId": fmt.Sprintf("BAT-%04d", n), "projectId": "e2e-term", "testrunId": stubRunID,
				"lifecycle": "live", "verdict": "unknown",
				"counters": map[string]int{"passed": files, "failed": 0, "broken": 0, "skipped": 0, "unknown": 0, "total": files, "flaky": 0},
				"created":  true, "files": acks,
			})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/testruns"):
			status = http.StatusCreated
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": stubRunID, "projectId": "e2e-term", "externalRef": "stub", "title": "stub",
				"lifecycle": "live", "verdict": "unknown",
				"counters":  map[string]int{"passed": 0, "failed": 0, "broken": 0, "skipped": 0, "unknown": 0, "total": 0, "flaky": 0},
				"createdAt": st.start.UnixMilli(),
			})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/heartbeat"):
			status = http.StatusOK
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/finish"):
			status = http.StatusOK
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": stubRunID, "projectId": "e2e-term", "lifecycle": "finished", "verdict": "passed",
				"counters":  map[string]int{"passed": seedResults, "failed": 0, "broken": 0, "skipped": 0, "unknown": 0, "total": seedResults, "flaky": 0},
				"createdAt": st.start.UnixMilli(),
			})
		}
		st.mu.Lock()
		st.reqLog = append(st.reqLog, fmt.Sprintf("%10s %-4s %s -> %d", time.Since(st.start).Round(time.Millisecond), r.Method, r.URL.Path, status))
		st.mu.Unlock()
	})
	st.Server = httptest.NewServer(mux)
	t.Cleanup(st.Close)
	return st
}

func (st *slowStub) uploadPosts() []slowPost {
	st.mu.Lock()
	defer st.mu.Unlock()
	return append([]slowPost(nil), st.posts...)
}

func (st *slowStub) requestLog() string {
	st.mu.Lock()
	defer st.mu.Unlock()
	return strings.Join(st.reqLog, "\n") + "\n"
}

// seedResult writes i-th pre-seeded result into dir.
func seedResult(t *testing.T, dir string, i int) {
	t.Helper()
	name := fmt.Sprintf("seed-%03d-result.json", i)
	body := fmt.Sprintf(`{"uuid":"9a0f6c3e-3333-4aaa-9001-%012d","historyId":"h%d","testCaseId":"c%d","name":"seed %d","fullName":"S.s%d","status":"passed","stage":"finished","start":1,"stop":2}`, i, i, i, i, i)
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestE2ETestoRunStorageSlowLineUnderTheFooter is the cell: cli, "The
// client waits the header and halves" (the line prints exactly once, in
// text mode through the lane that owns the terminal's row — the terminal
// read's F2); the wrapper's law "Narration during the run" applied to the
// agent's own sentence.
func TestE2ETestoRunStorageSlowLineUnderTheFooter(t *testing.T) {
	stub := newSlowStub(t, 1)
	dir := t.TempDir()
	for i := 0; i < seedResults; i++ {
		seedResult(t, dir, i)
	}
	opts := runOpts{ref: "slow#1", dir: dir, bin: knob(knobBin)}
	// The stand-in pauses mid-row after its fourth line: the first flush
	// (the settle window past the seeded results) meets the 429 there.
	f := startFooterRun(t, stub.URL, opts, standinArgs{lines: 12, delay: "0.03", resultsEvery: 2, pauseAfter: 4})
	shots := newShots(t, stub, opts.bin)

	// Mid-run: the sentence on the footer row (the pane is read
	// asynchronously: the wait is for the fact). A pane that never reaches
	// it is shot BEFORE the failure: the base's and the reviewed tip's
	// pictures are the pair's red sides.
	snap := waitPane(t, f.pty, "the storage-slow line on the footer row", 30*time.Second, func(s term.Snapshot) bool {
		return len(s.Rows) >= termRows && strings.HasPrefix(s.Rows[termRows-1], onceLine)
	}, func(s term.Snapshot) { shots.fail(t, s, stub) })
	if snap.Err != nil {
		shots.fail(t, snap, stub)
		t.Fatalf("the screen model refused a sequence: %v", snap.Err)
	}
	f.pz.waitPaused(t)
	snap = f.pty.Snapshot()
	shots.mid(t, snap, stub)
	if top, bot := snap.Top, snap.Bottom; top != 1 || bot != termRows-1 {
		t.Fatalf("the region mid-run = %d..%d, want 1..%d", top, bot, termRows-1)
	}
	// The line stands on row 24 alone: no scrolling row carries it.
	for i, r := range snap.Rows[:termRows-1] {
		if strings.Contains(r, slowLine) {
			shots.fail(t, snap, stub)
			t.Fatalf("the line landed in the scrolling rows (row %d): %q\n%s", i+1, r, numberedRows(snap.Rows))
		}
	}
	// The raw bytes: since the command's start, the sentence lands only
	// inside the footer's cursor save/restore writes — never at the live
	// cursor, where the command's partial row stands (the terminal read's
	// raw-byte proof: the base's line glues onto that row).
	during := sinceStart(t, snap.Raw)
	if i := firstOutsideWrites([]byte(during), slowLine); i >= 0 {
		shots.fail(t, snap, stub)
		t.Fatalf("the line landed at the live cursor, in a row the command is writing:\n%s", term.ShowEscapes([]byte(during)))
	}
	// The command's partial row is the stand-in's alone: its last file
	// line, the result characters and the percentage, nothing of testo.
	lastFile := ""
	for _, name := range []string{"tests/system/test_filesystem.py", "tests/system/test_system_tasks.py", "tests/HSAvantgardeAppHeadDetection", "tests/HSAvantgardeAppImagePipeline"} {
		if r := rowOf(snap.Rows, name); r > 0 && r < termRows {
			lastFile = snap.Rows[r-1]
		}
	}
	if lastFile == "" || !strings.Contains(lastFile, "%]") || strings.Contains(lastFile, "testorama") {
		shots.fail(t, snap, stub)
		t.Fatalf("the command's file line = %q, want the stand-in's row whole (its percentage, nothing of testo):\n%s", lastFile, numberedRows(snap.Rows))
	}
	// The wire so far: the first flush (the live size's 50) met the 429;
	// nothing was re-sent before the Retry-After.
	if posts := stub.uploadPosts(); len(posts) != 1 || posts[0].status != http.StatusTooManyRequests || posts[0].files != 50 {
		shots.fail(t, snap, stub)
		t.Fatalf("the stub's upload posts so far = %+v, want the first alone (50 files, the 429)", posts)
	}

	// The end: the command goes on, the next flush waits the Retry-After
	// and halves, the run finishes.
	f.pz.release(t)
	final, exitErr := f.finish(t)
	shots.end(t, final, stub)
	if code := exitCodeOf(exitErr); code != 0 {
		t.Fatalf("exit %d, want 0: %s", code, term.ShowEscapes(final.Raw))
	}
	_, after := between(t, final.Raw)
	iLine, iSum := strings.Index(after, slowLine), strings.Index(after, "↷ uploaded ")
	if iLine < 0 || iSum < 0 || iLine > iSum {
		t.Fatalf("the line must print after the end sentinel and before the summary (line %d, summary %d):\n%s", iLine, iSum, term.ShowEscapes(final.Raw))
	}
	if !strings.Contains(after[iLine-len("testorama run: "):], onceLine) {
		t.Fatalf("the settled line does not read %q:\n%s", onceLine, term.ShowEscapes([]byte(after)))
	}
	// Nothing of testo landed in the scrolling rows after the command
	// either, before the held line: the reprint is the first.
	assertNoFooter(t, "the scrolling rows after the command, before the held line", plainBytes(upTo([]byte(after), "testorama run: "+slowLine)))
	assertFooterWrites(t, final.Raw, termRows, true)
	assertEndState(t, final, termRows, 0)
	// The once-law on the whole pane: the sentence twice in all — the
	// footer's display and the settle's reprint — never a third.
	if n := strings.Count(string(final.Raw), slowLine); n != 2 {
		t.Fatalf("the pane carries the sentence %d times, want 2 (the footer row, then the reprint)", n)
	}
	// The wire: the retry waited the header and the batch shrank; every
	// seeded result landed.
	posts := stub.uploadPosts()
	if len(posts) < 2 || posts[1].status != http.StatusOK {
		t.Fatalf("the stub's upload posts = %+v, want the 429 then a landed batch", posts)
	}
	if wait := posts[1].at.Sub(posts[0].at); wait < time.Second {
		t.Errorf("the next flush came %s after the 429, want at least the Retry-After's 1s", wait)
	}
	if posts[1].files > 25 {
		t.Errorf("the batch after the 429 carried %d files, want at most the halved 25", posts[1].files)
	}
	if rSum := rowOf(final.Rows, "↷ uploaded"); rSum == 0 || !strings.Contains(final.Rows[rSum-1], "120") {
		t.Errorf("the summary row = %q, want 120 files uploaded:\n%s", final.Rows[rSum-1], numberedRows(final.Rows))
	}
}

// ─── the shots (the evidence pair's engine) ─────────────────────────────

// shots writes the cell's evidence under TESTORAMA_BACKPRESSURE_SHOTS
// (nil: the knob is unset, nothing is written).
type shots struct {
	dir   string
	stub  *slowStub
	bin   string
	mu    sync.Mutex
	files []shotFile
}

type shotFile struct {
	Name   string `json:"name"`
	Sha256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}

func newShots(t *testing.T, stub *slowStub, bin string) *shots {
	t.Helper()
	dir := knob(knobShots)
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("the shots directory %s: %v", dir, err)
	}
	return &shots{dir: dir, stub: stub, bin: bin}
}

func (sh *shots) write(name string, data []byte) {
	if sh == nil {
		return
	}
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if err := os.WriteFile(filepath.Join(sh.dir, name), data, 0o600); err != nil {
		return
	}
	sum := sha256.Sum256(data)
	sh.files = append(sh.files, shotFile{Name: name, Sha256: fmt.Sprintf("%x", sum), Bytes: len(data)})
}

func (sh *shots) screen(name string, snap term.Snapshot) {
	sh.write(name+".raw", snap.Raw)
	sh.write(name+".escapes.txt", []byte(term.ShowEscapes(snap.Raw)))
	sh.write(name+".screen.txt", []byte(numberedRows(snap.Rows)))
}

// mid writes the mid-run shots (taken INSIDE the condition, before the
// cell asserts).
func (sh *shots) mid(t *testing.T, snap term.Snapshot, stub *slowStub) {
	t.Helper()
	sh.screen("mid", snap)
	sh.write("stub-requests-mid.log", []byte(stub.requestLog()))
}

// end writes the end shots and the manifest.
func (sh *shots) end(t *testing.T, final term.Snapshot, stub *slowStub) {
	t.Helper()
	if sh == nil {
		return
	}
	sh.screen("end", final)
	sh.write("stub-requests.log", []byte(stub.requestLog()))
	// The wire as the stub saw it: every upload POST's time since the
	// stub's start, its files and its answer.
	var wire []map[string]any
	for _, p := range stub.uploadPosts() {
		wire = append(wire, map[string]any{"afterMs": p.at.Sub(stub.start).Milliseconds(), "files": p.files, "status": p.status})
	}
	posts, _ := json.MarshalIndent(wire, "", "  ")
	sh.write("upload-posts.json", posts)
	sh.manifest(t, final)
}

// fail writes the shots of a red cell before the assertion's Fatalf lands
// (the base's picture: the line in a command row).
func (sh *shots) fail(t *testing.T, snap term.Snapshot, stub *slowStub) {
	t.Helper()
	if sh == nil {
		return
	}
	sh.screen("mid", snap)
	sh.write("stub-requests-mid.log", []byte(stub.requestLog()))
	sh.manifest(t, snap)
}

func (sh *shots) manifest(t *testing.T, snap term.Snapshot) {
	t.Helper()
	sh.mu.Lock()
	defer sh.mu.Unlock()
	binPath := sh.bin
	if binPath == "" {
		binPath = testoramaBin(t)
	}
	man := map[string]any{
		"side":    knob(knobSide),
		"commit":  knob(knobCommit),
		"binary":  fileSha(binPath),
		"standin": fileSha(standinPath(t)),
		"rows":    termRows, "cols": termCols,
		"sentenceOccurrences": strings.Count(string(snap.Raw), slowLine),
		"files":               sh.files,
	}
	data, _ := json.MarshalIndent(man, "", "  ")
	_ = os.WriteFile(filepath.Join(sh.dir, "manifest.json"), append(data, '\n'), 0o600)
}

func fileSha(path string) map[string]any {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the evidence's own artifacts (the binary under test, the stand-in), hashed for the manifest
	if err != nil {
		return map[string]any{"path": path, "error": err.Error()}
	}
	sum := sha256.Sum256(data)
	return map[string]any{"path": path, "sha256": fmt.Sprintf("%x", sum), "bytes": len(data)}
}

// waitPane is the harness's WaitFor with a hook before its failure: the
// pane that never reached the fact is handed to onTimeout (the shots),
// then the test fails with the pane's bytes, escapes shown.
func waitPane(t *testing.T, p *term.Pty, what string, timeout time.Duration, cond func(term.Snapshot) bool, onTimeout func(term.Snapshot)) term.Snapshot {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var snap term.Snapshot
	for {
		snap = p.Snapshot()
		if cond(snap) {
			return snap
		}
		if !time.Now().Before(deadline) {
			onTimeout(snap)
			t.Fatalf("the pane never reached %s within %s; the model's error: %v; the pane's bytes so far (escapes shown):\n%s",
				what, timeout, snap.Err, term.ShowEscapes(snap.Raw))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// numberedRows renders the screen's rows with their numbers.
func numberedRows(rows []string) string {
	var b strings.Builder
	for i, r := range rows {
		fmt.Fprintf(&b, "%2d| %s\n", i+1, r)
	}
	return b.String()
}
