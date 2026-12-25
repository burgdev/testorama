package commands

// drain_throttle_test.go — the drain and the storage throttle (openspec
// fix-batch-queued-small-1224, the cli delta): a drain (testo run's flush,
// the watcher's shutdown flush, testo watch --once) posts no batch while a
// 429 storage-slow wait stands, a journal batch's 429 is the same throttle,
// a throttled round loses no big file, and a wait past the drain's budget
// is reported, never posted.

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// drains are the two drain loops: the run's flush (and the watcher's
// shutdown) and --once's.
var drains = []struct {
	name     string
	embedded bool
	drain    func(*agent, context.Context) error
}{
	{"the run's flush", true, (*agent).drainAll},
	{"--once", false, (*agent).flushAll},
}

// drainAgent is newBpAgent under one of the two drains, its journal on a
// file of its own.
func drainAgent(t *testing.T, srv *bpServer, n int, embedded bool) *agent {
	t.Helper()
	a, _ := newBpAgent(t, srv, n, 50)
	a.embedded = embedded
	a.journal = &journal{path: filepath.Join(t.TempDir(), "journal.jsonl"), nextID: 1}
	a.journalSet = map[string]bool{}
	a.scan()
	time.Sleep(5 * time.Millisecond) // past the settle window
	a.scan()
	return a
}

// journalAll moves every queued file into one journal entry: an earlier
// batch that failed and waits for its replay.
func journalAll(a *agent) {
	files := append([]string(nil), a.pending...)
	a.journal.add(files)
	for _, f := range files {
		a.journalSet[f] = true
		delete(a.pendingSet, f)
	}
	a.pending = nil
}

func allSent(t *testing.T, a *agent, n int) {
	t.Helper()
	if len(a.uploaded) != n || len(a.pending) != 0 || len(a.journal.entries) != 0 {
		t.Errorf("after the drain %d of %d files are sent, %d pending, %d journal entries", len(a.uploaded), n, len(a.pending), len(a.journal.entries))
	}
}

func textOf(a *agent) string { return a.pg.textw().(*bytes.Buffer).String() }

func TestDrainPostsNothingWhileThrottled(t *testing.T) {
	slow := bpAnswer{status: http.StatusTooManyRequests, retryAfter: 2}
	for _, d := range drains {
		t.Run(d.name+", the first batch answered 429", func(t *testing.T) {
			t.Parallel()
			srv := newBpServer(t, slow)
			a := drainAgent(t, srv, 60, d.embedded)
			if err := d.drain(a, t.Context()); err != nil {
				t.Fatalf("the drain: %v", err)
			}
			posts := srv.postLog()
			if len(posts) < 2 {
				t.Fatalf("%d posts, want the refused one and the later ones", len(posts))
			}
			if gap := posts[1].at.Sub(posts[0].at); gap < 2*time.Second {
				t.Errorf("a post arrived %s after a 429 with Retry-After: 2", gap)
			}
			allSent(t, a, 60)
		})
		for _, queue := range []string{"pending", "journaled"} {
			t.Run(d.name+", a wait already stands, files "+queue, func(t *testing.T) {
				t.Parallel()
				srv := newBpServer(t)
				a := drainAgent(t, srv, 3, d.embedded)
				if queue == "journaled" {
					journalAll(a)
				}
				end := time.Now().Add(1500 * time.Millisecond)
				a.throttledUntil = end
				if err := d.drain(a, t.Context()); err != nil {
					t.Fatalf("the drain: %v", err)
				}
				for _, p := range srv.postLog() {
					if p.at.Before(end) {
						t.Errorf("a post arrived %s before the wait ended", end.Sub(p.at))
					}
				}
				allSent(t, a, 3)
			})
		}
	}
}

func TestDrainTakesAJournal429AsTheThrottle(t *testing.T) {
	slow := bpAnswer{status: http.StatusTooManyRequests, retryAfter: 2}
	for _, d := range drains {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			srv := newBpServer(t, repeatAnswer(slow, 4)...)
			a := drainAgent(t, srv, 3, d.embedded)
			journalAll(a)
			if err := d.drain(a, t.Context()); err != nil {
				t.Fatalf("the drain: %v", err)
			}
			posts := srv.postLog()
			if len(posts) != 5 {
				t.Errorf("%d posts, want four refused and one landed", len(posts))
			}
			for i := 1; i < len(posts); i++ {
				if gap := posts[i].at.Sub(posts[i-1].at); gap < 2*time.Second {
					t.Errorf("post %d came %s after a 429 with Retry-After: 2", i+1, gap)
				}
			}
			allSent(t, a, 3)
		})
	}
}

// TestDrainHoldsTheJournalAfterADeferredRound: the queued big file waits for
// its result, which is journaled, so the round sends nothing of the pending
// queue and the journal's 429 is the only answer: no replay follows it
// inside the wait.
func TestDrainHoldsTheJournalAfterADeferredRound(t *testing.T) {
	for _, d := range drains {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			srv := newBpServer(t, bpAnswer{status: http.StatusTooManyRequests, retryAfter: 1})
			mount := &tusMount{}
			mount.serve(srv.mux)
			a := drainAgent(t, srv, 0, d.embedded)
			for name, body := range map[string]string{
				"r-result.json": `{"attachments":[{"source":"video.bin"}]}`,
				"video.bin":     strings.Repeat("v", 4096),
			} {
				if err := os.WriteFile(filepath.Join(a.root, name), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			a.scan()
			time.Sleep(5 * time.Millisecond)
			a.scan()
			a.journal.add([]string{"r-result.json"})
			a.journalSet["r-result.json"] = true
			a.pending = []string{"video.bin"}
			a.pendingSet = map[string]bool{"video.bin": true}
			a.tusThreshold = 1024
			a.tus = &tusLane{base: srv.srv.URL, project: "acme", testRunID: "tr-1", pg: a.pg, journal: a.journal}
			if err := d.drain(a, t.Context()); err != nil {
				t.Fatalf("the drain: %v", err)
			}
			posts := srv.postLog()
			if len(posts) != 2 {
				t.Fatalf("%d posts, want the refused one and the landed one", len(posts))
			}
			if gap := posts[1].at.Sub(posts[0].at); gap < time.Second {
				t.Errorf("a post arrived %s after a 429 with Retry-After: 1", gap)
			}
			if mount.completed() != 1 {
				t.Errorf("the big file was uploaded %d times, want once", mount.completed())
			}
			allSent(t, a, 2)
		})
	}
}

// tusMount answers the tus lane's calls on the bpServer and records the
// files it completed.
type tusMount struct {
	mu     sync.Mutex
	offset int64
	done   int
}

func (m *tusMount) serve(mux *http.ServeMux) {
	const base = "/api/v1/projects/acme/testruns/tr-1/attachments/upload"
	mux.HandleFunc(base, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Tus-Resumable", "1.0.0")
		switch r.Method {
		case http.MethodOptions:
			w.Header().Set("Tus-Version", "1.0.0")
			w.Header().Set("Tus-Extension", "creation")
			w.WriteHeader(http.StatusNoContent)
		case http.MethodPost:
			w.Header().Set("Location", base+"/one")
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc(base+"/one", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Tus-Resumable", "1.0.0")
		m.mu.Lock()
		defer m.mu.Unlock()
		if r.Method == http.MethodPatch {
			n, _ := io.Copy(io.Discard, r.Body)
			m.offset += n
			m.done++
			w.Header().Set("Upload-Offset", strconv.FormatInt(m.offset, 10))
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Upload-Offset", strconv.FormatInt(m.offset, 10))
		w.WriteHeader(http.StatusOK)
	})
}

func (m *tusMount) completed() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.done
}

func TestDrainThrottledRoundKeepsTheBigFile(t *testing.T) {
	for _, d := range drains {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			srv := newBpServer(t, bpAnswer{status: http.StatusTooManyRequests, retryAfter: 1})
			mount := &tusMount{}
			mount.serve(srv.mux)
			a := drainAgent(t, srv, 3, d.embedded)
			if err := os.WriteFile(filepath.Join(a.root, "video.bin"), make([]byte, 4096), 0o600); err != nil {
				t.Fatal(err)
			}
			a.scan()
			time.Sleep(5 * time.Millisecond)
			a.scan()
			a.tusThreshold = 1024
			a.tus = &tusLane{base: srv.srv.URL, project: "acme", testRunID: "tr-1", pg: a.pg, journal: a.journal}
			if err := d.drain(a, t.Context()); err != nil {
				t.Fatalf("the drain: %v", err)
			}
			if mount.completed() != 1 {
				t.Errorf("the big file the throttled round took was uploaded %d times, want once", mount.completed())
			}
			allSent(t, a, 4)
		})
	}
}

func TestDrainReportsAThrottlePastItsBudget(t *testing.T) {
	for _, d := range drains {
		mode := "watch"
		if d.embedded {
			mode = "run"
		}
		line := "testorama " + mode + ": the storage is still slow; 3 files were not sent\n"
		for _, queue := range []string{"pending", "journaled"} {
			t.Run(d.name+", files "+queue, func(t *testing.T) {
				t.Parallel()
				srv := newBpServer(t)
				a := drainAgent(t, srv, 3, d.embedded)
				a.drainBudget = time.Second
				if queue == "journaled" {
					journalAll(a)
				}
				a.throttledUntil = time.Now().Add(3 * time.Second)
				ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancel()
				start := time.Now()
				err := d.drain(a, ctx)
				took := time.Since(start)
				if got := len(srv.postLog()); got != 0 {
					t.Errorf("%d posts, want none: the standing wait outlasts the budget", got)
				}
				if took > 700*time.Millisecond {
					t.Errorf("the drain returned after %s: it waited on the throttle", took)
				}
				if n := strings.Count(textOf(a), "still slow"); n != 1 || !strings.Contains(textOf(a), line) {
					t.Errorf("the line printed %d times; the text lane reads %q, want %q", n, textOf(a), line)
				}
				if d.embedded && err != nil {
					t.Errorf("the run's flush answered %v, want nil: testo run finishes as ever", err)
				}
				if !d.embedded && err == nil {
					t.Errorf("--once answered nil, want an error: it must not finish the test run")
				}
			})
		}
		t.Run(d.name+", the waits add up", func(t *testing.T) {
			t.Parallel()
			slow := bpAnswer{status: http.StatusTooManyRequests, retryAfter: 1}
			srv := newBpServer(t, repeatAnswer(slow, 20)...)
			a := drainAgent(t, srv, 3, d.embedded)
			a.drainBudget = 2500 * time.Millisecond
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			_ = d.drain(a, ctx)
			if got := len(srv.postLog()); got != 3 {
				t.Errorf("%d posts, want 3: two waits of a second fit a budget of 2.5s, the third does not", got)
			}
			if !strings.Contains(textOf(a), line) {
				t.Errorf("the text lane reads %q, want %q", textOf(a), line)
			}
		})
	}
}

// TestOnceAndRunPastTheBudget drives the two commands themselves against a
// server whose Retry-After (95s) outlasts the 90s budget: --once exits with
// an error and posts no finish; testo run posts its finish and keeps the
// wrapped command's exit code (0), with a batch left in the journal too.
func TestOnceAndRunPastTheBudget(t *testing.T) {
	slow := bpAnswer{status: http.StatusTooManyRequests, retryAfter: 95}
	t.Run("--once", func(t *testing.T) {
		pinVerb(t)
		srv := newBpServer(t, repeatAnswer(slow, 20)...)
		args := []string{
			"--api-url", srv.srv.URL, "--project", "acme", "--testrun-ref", "drain-once-" + strconv.Itoa(os.Getpid()),
			"--results-dir", bpResults(t, 3), "--once", "--settle", "10ms", "--debounce", "10ms",
		}
		start := time.Now()
		var err error
		_, stderr := captureOutput(t, func() error { err = Watch(args); return nil })
		if err == nil {
			t.Errorf("--once answered nil with files unsent")
		}
		if n := srv.finishCount(); n != 0 {
			t.Errorf("--once posted %d finishes, want none", n)
		}
		if n := len(srv.postLog()); n != 1 {
			t.Errorf("%d posts, want the one refused", n)
		}
		if took := time.Since(start); took > 20*time.Second {
			t.Errorf("--once took %s: it waited the throttle out", took)
		}
		if want := "testorama watch: the storage is still slow; 3 files were not sent\n"; strings.Count(stderr, want) != 1 {
			t.Errorf("stderr reads %q, want %q once", stderr, want)
		}
	})
	for _, journaled := range []bool{false, true} {
		t.Run("testo run, a journaled batch "+strconv.FormatBool(journaled), func(t *testing.T) {
			pinVerb(t)
			t.Setenv("TMPDIR", t.TempDir()) // the journal lives in os.TempDir()
			srv := newBpServer(t, repeatAnswer(slow, 20)...)
			root := bpResults(t, 3)
			ref := "drain-run"
			if journaled {
				j, err := openJournal(ref)
				if err != nil {
					t.Fatal(err)
				}
				j.add([]string{"r00000.json"})
			}
			args := []string{
				"--api-url", srv.srv.URL, "--project", "acme", "--testrun-ref", ref,
				"--results-dir", root, "--live=false", "--settle", "10ms", "--debounce", "10ms", "--", "true",
			}
			var err error
			_, stderr := captureOutput(t, func() error { err = Run(args); return nil })
			if err != nil {
				t.Errorf("testo run answered %v, want the command's exit code (0)", err)
			}
			if n := srv.finishCount(); n != 1 {
				t.Errorf("testo run posted %d finishes, want one", n)
			}
			if n := len(srv.postLog()); n != 1 {
				t.Errorf("%d posts, want the one refused", n)
			}
			if n := strings.Count(stderr, "the storage is still slow"); n != 1 {
				t.Errorf("stderr reads %q, want the not-sent line once, got %d", stderr, n)
			}
		})
	}
}
