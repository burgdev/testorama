// Command watch is the live CI lane (spec 02 agent protocol + spec 05
// watcher mechanics): watch a results directory, upload debounced batches
// with X-Testrun-Ref, heartbeat while watching, and explicitly finish the
// testrun on exit.
//
// Watch strategy: fsnotify for immediacy PLUS an always-on polling pass
// (default every 2 s) as the network-mount fallback — on NFS/SMB/Docker
// Desktop mounts inotify silently drops events, so the poll IS the fallback
// and no fragile auto-detection is needed (same reason allure watch polls).
// Files are only batched once their (size, mtime) signature has been stable
// for the settle window (300 ms default), which tolerates half-written
// files; a parse failure on the server quarantines without stopping the
// agent.
//
// Batching: debounce 500 ms quiet, ≤50 files per batch, max 2 s from the
// oldest pending file (spec 02). Failed batches land in a JSONL journal
// (offline queue) and are retried each cycle — uploads are idempotent
// upserts, so re-sending after an outage is safe.
//
// Shared-volume watcher mode (spec 05) runs SERVER-side (live manager) and
// needs no watch client: map a mounted directory to (project, external_ref). The
// config shape (config dir YAML, spec 09) the server expects:
//
//	# config/watchers.yaml — shared-volume watcher mapping
//	watchers:
//	  - dir: /watch/acme-nightly      # mount point inside the server container
//	    project: acme
//	    external_ref_template: "nightly#{BUILD}"   # {BUILD} from an env file in the dir
//	    auto_create_testrun: true       # false → unknown-ref batches quarantine
//	    poll_interval: 2s              # NFS fallback poll (spec 05)
//	    settle: 300ms                  # quiet window before a file is batched
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
)

func agentCmd(args []string) error {
	fs := flag.NewFlagSet("watch", flag.ContinueOnError)
	apiURL := fs.String("api-url", os.Getenv("TESTORAMA_API_URL"), "server base URL (env TESTORAMA_API_URL)")
	project := fs.String("project", os.Getenv("TESTORAMA_PROJECT"), "project id (env TESTORAMA_PROJECT)")
	testRunRef := fs.String("testrun-ref", os.Getenv("TESTORAMA_TESTRUN_REF"),
		"testrun external ref, e.g. ci-tests#42 (env TESTORAMA_TESTRUN_REF)")
	resultsDir := fs.String("results-dir", "allure-results", "directory to watch for result files")
	title := fs.String("title", "", "testrun title (default: the ref)")
	apiKey := fs.String("api-key", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	once := fs.Bool("once", false, "upload one batch of everything present, finish, exit (no watching)")
	format := fs.String("format", "text", "progress output: text | json (machine-readable, one object per line)")
	debounce := fs.Duration("debounce", 500*time.Millisecond, "quiet window before a batch flushes")
	settle := fs.Duration("settle", 300*time.Millisecond, "per-file stability window (half-written tolerance)")
	batchFiles := fs.Int("batch-files", 50, "max files per upload batch")
	batchWait := fs.Duration("batch-wait", 2*time.Second, "max age of the oldest pending file before a flush")
	heartbeat := fs.Duration("heartbeat", 60*time.Second, "heartbeat interval while watching")
	poll := fs.Duration("poll", 2*time.Second, "polling fallback interval (network mounts)")
	timeout := fs.Duration("timeout", 60*time.Second, "per-request HTTP timeout")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: testorama watch --api-url URL --project P --testrun-ref REF [--results-dir DIR] [flags]")
		fmt.Fprintln(fs.Output(), "")
		fmt.Fprintln(fs.Output(), "examples:")
		fmt.Fprintln(fs.Output(), "  testorama watch --api-url http://testorama:8080 --project acme \\")
		fmt.Fprintln(fs.Output(), "    --testrun-ref ci#42 --results-dir allure-results")
		fmt.Fprintln(fs.Output(), "  (CI tip: `testorama testo run -- <cmd>` wraps this lane around your command)")
		fmt.Fprintln(fs.Output(), "")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *apiURL == "" || *project == "" || *testRunRef == "" || *resultsDir == "" {
		return errors.New("watch: --api-url, --project and --testrun-ref are required")
	}
	if *batchFiles < 1 || *debounce <= 0 || *settle <= 0 || *poll <= 0 {
		return errors.New("watch: debounce/settle/poll must be positive and batch-files ≥ 1")
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("watch: unknown --format %q (text|json)", *format)
	}
	root, err := filepath.Abs(*resultsDir)
	if err != nil {
		return err
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		return fmt.Errorf("watch: results dir %s is not a directory", root)
	}
	pg := &progress{format: *format, w: os.Stdout, prefix: "testorama watch"}
	cl := newClient(*apiURL, *apiKey, *timeout)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a := &agent{
		cl: cl, project: *project, ref: *testRunRef, root: root,
		title: *title, once: *once, pg: pg,
		debounce: *debounce, settle: *settle, batchFiles: *batchFiles,
		batchWait: *batchWait, heartbeat: *heartbeat, poll: *poll,
		uploaded: map[string]string{}, last: map[string]fileSig{},
		changed: map[string]time.Time{}, pendingSet: map[string]bool{},
	}
	if err := a.prepare(ctx); err != nil {
		return err
	}
	defer a.closeWatch()
	if a.once {
		return a.onceMode(ctx)
	}
	return a.loop(ctx)
}

// retry (shared with upload/run through this package): exponential
// backoff, base delay doubling, capped at 30 s — spec 02 agent protocol.
// Only retryable failures (network errors, 5xx, 409, 429) consume
// attempts; anything else returns immediately.
// retry retries fn with exponential backoff (base delay doubling, capped at
// 30 s — spec 02 agent protocol). Only retryable failures (network errors,
// 5xx, 409, 429) consume attempts; anything else returns immediately.
func retry(ctx context.Context, attempts int, baseDelay time.Duration, fn func() error) error {
	var err error
	delay := baseDelay
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			delay *= 2
			if delay > 30*time.Second {
				delay = 30 * time.Second
			}
		}
		if err = fn(); err == nil {
			return nil
		}
		var ae *apiError
		if errors.As(err, &ae) && !ae.Retryable() {
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
	}
	return err
}

type fileSig struct {
	size int64
	mod  int64 // unix ms
}

type agent struct {
	cl         *client
	project    string
	ref        string
	root       string
	title      string
	once       bool
	embedded   bool // testo run mode: ctx-cancel does NOT finish — the runner owns the finish
	pg         *progress
	debounce   time.Duration
	settle     time.Duration
	batchFiles int
	batchWait  time.Duration
	heartbeat  time.Duration
	poll       time.Duration

	// watcher state (single goroutine: the run loop)
	last       map[string]fileSig   // last observed signature per path
	changed    map[string]time.Time // when the signature last changed
	uploaded   map[string]string    // path → uploaded signature
	pending    []string
	pendingSet map[string]bool
	lastChange time.Time // latest change anywhere in the tree

	journal    *journal
	journalSet map[string]bool // paths owned by pending journal entries

	fw   *fsnotify.Watcher // closed by closeWatch
	poke chan struct{}     // fsnotify nudge channel (loop's select reads it)
}

// closeWatch stops the fsnotify watcher when one was started.
func (a *agent) closeWatch() {
	if a.fw != nil {
		_ = a.fw.Close()
	}
}

// prepare is the shared pre-loop phase (watch and testo run both enter
// here): idempotent testrun create, offline journal, fsnotify. Everything
// after it — batching, heartbeat, shutdown — is loop/shutdown territory.
func (a *agent) prepare(ctx context.Context) error {
	// Idempotent testrun create: answers 200 with the existing testrun when
	// the (project, external_ref) pair is already known, 201 for a fresh
	// one — the status is the reuse signal the notice below keys on.
	var lv testRunView
	body, _ := json.Marshal(map[string]string{"external_ref": a.ref, "title": a.title})
	status := 0
	if err := retry(ctx, 5, time.Second, func() error {
		var data []byte
		var err error
		status, data, err = a.cl.callRawStatus(ctx, "POST",
			"/api/v1/projects/"+url.PathEscape(a.project)+"/testruns",
			"application/json", bytes.NewReader(body), nil)
		if err == nil {
			err = json.Unmarshal(data, &lv)
		}
		return err
	}); err != nil {
		return fmt.Errorf("watch: create testrun: %w", err)
	}
	a.pg.testRunID = lv.ID
	a.pg.event("testrun", "testrunId", lv.ID, "externalRef", a.ref, "lifecycle", lv.Lifecycle)
	if status == http.StatusOK { // 201 Created = a fresh testrun
		// CI retry with the same ref: results append to the prior testrun
		// and file-sourced properties (ci.exit_code, ci.duration_ms)
		// update when this attempt's environment.properties lands.
		a.pg.event("reuse", "message", "testrun for ref "+a.ref+" already exists; appending to it — file-sourced properties (ci.exit_code…) update at this run's finish",
			"testrunId", lv.ID, "lifecycle", lv.Lifecycle)
	}

	jr, err := openJournal(a.ref)
	if err != nil {
		return err
	}
	a.journal = jr
	a.journalSet = map[string]bool{}
	for _, e := range jr.entries {
		for _, f := range e.Files {
			a.journalSet[f] = true
		}
	}

	// fsnotify for immediacy; the poll ticker below is the fallback.
	a.poke = make(chan struct{}, 1)
	nudge := func() {
		select {
		case a.poke <- struct{}{}:
		default:
		}
	}
	if w, err := fsnotify.NewWatcher(); err != nil {
		a.pg.event("warn", "message", "fsnotify unavailable; polling only: "+err.Error())
	} else {
		a.fw = w
		addDir := func(dir string) { _ = a.fw.Add(dir) }
		addDir(a.root)
		go func() {
			for {
				select {
				case ev, ok := <-a.fw.Events:
					if !ok {
						return
					}
					if ev.Has(fsnotify.Create) {
						if st, err := os.Lstat(ev.Name); err == nil && st.IsDir() {
							addDir(ev.Name) // recursive watch on new subdirs
						}
					}
					nudge()
				case _, ok := <-a.fw.Errors:
					if !ok {
						return
					}
					nudge() // fall back to the next poll pass
				}
			}
		}()
	}
	return nil
}

// onceMode is the --once lane: scan, settle, flush everything, finish.
func (a *agent) onceMode(ctx context.Context) error {
	a.scan()
	time.Sleep(a.settle + a.debounce)
	a.scan()
	if err := a.flushAll(ctx); err != nil {
		return err
	}
	return a.finishWith(ctx, executorFromEnv(), "")
}

// loop is the watch loop: fsnotify pokes + polling scans feed debounced
// batches; heartbeats keep the testrun live; on ctx cancel the agent
// flushes and finishes on a FRESH context (embedded runners instead hand
// the finish to their caller).
func (a *agent) loop(ctx context.Context) error {
	// Fast evaluation tick: min(debounce, 200ms) keeps flush latency tight.
	eval := 200 * time.Millisecond
	if a.debounce/2 < eval {
		eval = a.debounce / 2
	}
	evalTick := time.NewTicker(eval)
	defer evalTick.Stop()
	pollTick := time.NewTicker(a.poll)
	defer pollTick.Stop()
	hbTick := time.NewTicker(a.heartbeat)
	defer hbTick.Stop()

	var lastBeat int64
	for {
		select {
		case <-ctx.Done():
			if a.embedded {
				return nil // the runner (testo run) owns flush + finish
			}
			return a.signalShutdown()
		case <-a.poke:
			a.scan()
		case <-pollTick.C:
			a.scan()
		case <-evalTick.C:
			// SIGTERM race (select order between simultaneously ready cases
			// is random): a tick that fires together with the signal must not
			// flush or drain with the ALREADY-canceled context — the upload
			// would "fail" with context canceled and detour through the
			// journal. Hand off to shutdown, which retries on a fresh context.
			if ctx.Err() != nil {
				if a.embedded {
					return nil
				}
				return a.signalShutdown()
			}
			// Quiet window reached, batch cap hit, or oldest pending aged
			// past batchWait → flush one batch. The journal drains on EVERY
			// tick regardless of pending files: a restarted agent with a
			// non-empty journal and no new results must still replay it —
			// gating the drain on a flush would starve the journal until
			// new work arrives.
			quiet := time.Since(a.lastChange) >= a.debounce
			oldestAged := len(a.pending) > 0 && time.Since(a.changed[a.pending[0]]) >= a.batchWait
			if len(a.pending) > 0 && (quiet || oldestAged || len(a.pending) >= a.batchFiles) {
				_, _ = a.flushBatch(ctx)
			}
			a.drainJournal(ctx)
		case <-hbTick.C:
			if ctx.Err() != nil {
				if a.embedded {
					return nil
				}
				return a.signalShutdown()
			}
			if err := a.cl.callBytes(ctx, "POST", a.testRunPath("/heartbeat"), "", nil, nil, nil); err != nil {
				a.pg.event("warn", "message", "heartbeat failed: "+err.Error())
			} else {
				lastBeat = time.Now().UnixMilli()
				a.pg.event("heartbeat", "at", lastBeat)
			}
		}
	}
}

// signalShutdown announces the shutdown signal and hands control to the
// flush-and-finish path, which retries on a FRESH context — the signal
// context is already canceled, so any upload attempted on it would fail
// with "context canceled" instead of landing.
func (a *agent) signalShutdown() error {
	a.pg.event("signal", "message", "shutting down; flushing and finishing")
	return a.shutdown()
}

// shutdown flushes everything pending (bounded retries) and finishes with
// the plain agent executor context.
func (a *agent) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := a.drainAll(ctx); err != nil {
		return err
	}
	return a.finishWith(ctx, executorFromEnv(), "")
}

// drainAll flushes everything pending (live queue + offline journal) with
// bounded retries and NO finish — testo run reuses it between the child
// exiting and its own explicit finish (the exit code rides along).
func (a *agent) drainAll(ctx context.Context) error {
	deadline := time.Now().Add(90 * time.Second)
	for (len(a.pending) > 0 || len(a.journal.entries) > 0) && time.Now().Before(deadline) {
		before := len(a.pending) + len(a.journal.entries)
		a.scan()
		if _, err := a.flushBatch(ctx); err != nil && ctx.Err() != nil {
			break
		}
		a.drainJournal(ctx)
		if len(a.pending)+len(a.journal.entries) >= before {
			// No progress (server still down, permanent failures): pause
			// instead of hot-spinning until the shutdown deadline. The
			// context timeout still applies.
			select {
			case <-ctx.Done():
			case <-time.After(500 * time.Millisecond):
			}
		}
	}
	return nil
}

func (a *agent) testRunPath(suffix string) string {
	return "/api/v1/projects/" + url.PathEscape(a.project) +
		"/testruns/" + url.PathEscape(a.pg.testRunID) + suffix
}

// scan walks the results dir and refreshes pending state: a file becomes
// pending when its signature has been stable for the settle window, is not
// owned by a journal entry, and differs from the last uploaded signature.
func (a *agent) scan() {
	now := time.Now()
	seen := map[string]bool{}
	_ = filepath.WalkDir(a.root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil // unreadable entries: the next poll retries
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(a.root, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, ".") || strings.Contains(rel, "/.") {
			return nil // dotdirs (and our own scratch), never results
		}
		seen[rel] = true
		info, err := d.Info()
		if err != nil {
			return nil
		}
		sig := fileSig{size: info.Size(), mod: info.ModTime().UnixMilli()}
		if prev, ok := a.last[rel]; !ok || prev != sig {
			a.changed[rel] = now
			a.lastChange = now
		}
		a.last[rel] = sig
		if now.Sub(a.changed[rel]) >= a.settle && a.uploaded[rel] != sigKey(sig) &&
			!a.pendingSet[rel] && !a.journalSet[rel] {
			a.pendingSet[rel] = true
			a.pending = append(a.pending, rel)
		}
		return nil
	})
	for rel := range a.last {
		if !seen[rel] { // deleted: drop all state
			delete(a.last, rel)
			delete(a.changed, rel)
			delete(a.uploaded, rel)
		}
	}
}

func sigKey(s fileSig) string {
	return strconv.FormatInt(s.size, 10) + ":" + strconv.FormatInt(s.mod, 10)
}

// flushBatch uploads one batch (≤ batchFiles). On success the files are
// marked uploaded; on failure they move to the offline journal and are
// retried by drainJournal. Returns the batch ack when the upload landed.
func (a *agent) flushBatch(ctx context.Context) (*batchResult, error) {
	if len(a.pending) == 0 {
		return nil, nil
	}
	take := a.pending
	if len(take) > a.batchFiles {
		take = take[:a.batchFiles]
	}
	data, zipped, err := zipFiles(a.root, take)
	for _, rel := range take {
		delete(a.pendingSet, rel)
	}
	a.pending = a.pending[len(take):]
	if err != nil {
		return nil, err
	}
	if len(zipped) == 0 {
		return nil, nil // everything vanished; nothing to send
	}
	var res batchResult
	rerr := retry(ctx, 6, 500*time.Millisecond, func() error {
		return a.cl.callBytes(ctx, "POST", a.testRunPath("/uploads"),
			"application/zip", data, &res, nil)
	})
	if rerr != nil {
		a.pg.event("queue", "files", len(zipped), "reason", rerr.Error())
		a.journal.add(zipped)
		for _, rel := range zipped {
			a.journalSet[rel] = true
		}
		return nil, rerr
	}
	for _, rel := range zipped {
		a.uploaded[rel] = sigKey(a.last[rel])
	}
	a.pg.event("batch", "files", len(zipped), "batchId", res.BatchID,
		"counters", res.Counts, "lifecycle", res.Lifecycle, "verdict", res.Verdict)
	return &res, nil
}

// flushAll drains the pending queue in batches.
func (a *agent) flushAll(ctx context.Context) error {
	for len(a.pending) > 0 {
		if _, err := a.flushBatch(ctx); err != nil && ctx.Err() == nil {
			return err
		}
	}
	a.drainJournal(ctx)
	return nil
}

// drainJournal retries offline-queued batches (files that exist on disk are
// zipped fresh; vanished files are skipped). It iterates a COPY of the
// entries: journal.remove rewrites the slice in place (the entries[:0]
// filter), and ranging over the mutated backing array skips entries.
func (a *agent) drainJournal(ctx context.Context) {
	entries := append([]journalEntry(nil), a.journal.entries...)
	for _, e := range entries {
		entry := e
		data, zipped, err := zipFiles(a.root, entry.Files)
		if err != nil || len(zipped) == 0 {
			a.journal.remove(entry.ID)
			for _, f := range entry.Files {
				delete(a.journalSet, f)
			}
			continue
		}
		var res batchResult
		if err := retry(ctx, 3, time.Second, func() error {
			return a.cl.callBytes(ctx, "POST", a.testRunPath("/uploads"),
				"application/zip", data, &res, nil)
		}); err != nil {
			return // keep the entry; next cycle retries
		}
		a.journal.remove(entry.ID)
		for _, f := range entry.Files {
			delete(a.journalSet, f)
			a.uploaded[f] = sigKey(a.last[f])
		}
		a.pg.event("batch", "files", len(zipped), "batchId", res.BatchID,
			"counters", res.Counts, "lifecycle", res.Lifecycle, "verdict", res.Verdict,
			"source", "journal")
	}
}

// finishWith sends the explicit finish. exec is the executor context
// stored as testrun properties (spec 02); statusHint is the informational
// agent hint (never finish_reason). finish() keeps the watch-lane shape.
func (a *agent) finishWith(ctx context.Context, exec map[string]any, statusHint string) error {
	body, _ := json.Marshal(map[string]any{"executor": exec, "status": statusHint})
	var lv testRunView
	err := retry(ctx, 5, time.Second, func() error {
		return a.cl.callBytes(ctx, "POST", a.testRunPath("/finish"),
			"application/json", body, &lv, nil)
	})
	if err != nil {
		a.pg.event("error", "message", "finish failed: "+err.Error())
		return err
	}
	a.pg.event("finish", "testrunId", lv.ID, "lifecycle", lv.Lifecycle,
		"verdict", lv.Verdict, "counters", lv.Counts)
	if n := len(a.journal.entries); n > 0 {
		return fmt.Errorf("watch: %d batch(es) remain queued offline (see %s)", n, a.journal.path)
	}
	return nil
}

func (a *agent) finish(ctx context.Context) error {
	return a.finishWith(ctx, executorFromEnv(), "")
}

// executorFromEnv builds the executor context stored as testrun properties
// (build.*, report.url) from the CI environment.
func executorFromEnv() map[string]any {
	ex := map[string]any{"type": "testorama-agent", "name": "testorama-agent"}
	order := func(s string) int64 { n, _ := strconv.ParseInt(s, 10, 64); return n }
	switch {
	case os.Getenv("GITHUB_ACTIONS") == "true":
		ex["buildName"] = firstNonEmpty(os.Getenv("GITHUB_JOB"), os.Getenv("GITHUB_WORKFLOW"))
		ex["buildOrder"] = order(os.Getenv("GITHUB_RUN_NUMBER"))
		if u := os.Getenv("GITHUB_SERVER_URL"); u != "" && os.Getenv("GITHUB_REPOSITORY") != "" {
			ex["buildUrl"] = u + "/" + os.Getenv("GITHUB_REPOSITORY") +
				"/actions/runs/" + os.Getenv("GITHUB_RUN_ID")
		}
	case os.Getenv("GITLAB_CI") == "true":
		ex["buildName"] = os.Getenv("CI_JOB_NAME")
		ex["buildOrder"] = order(os.Getenv("CI_JOB_ID"))
		ex["buildUrl"] = os.Getenv("CI_JOB_URL")
	case os.Getenv("BUILD_URL") != "": // Jenkins
		ex["buildName"] = os.Getenv("JOB_NAME")
		ex["buildOrder"] = order(os.Getenv("BUILD_NUMBER"))
		ex["buildUrl"] = os.Getenv("BUILD_URL")
	}
	return ex
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// zipFiles builds an in-memory zip of the given files (relative names as
// entry paths) from their CURRENT disk contents. Vanished files are
// skipped; zipped lists what actually went in.
func zipFiles(root string, rels []string) (data []byte, zipped []string, err error) {
	sorted := append([]string(nil), rels...)
	sort.Strings(sorted)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, rel := range sorted {
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue // deleted since queued; upsert semantics make skips safe
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			_ = f.Close()
			continue
		}
		hdr.Name = rel
		hdr.Method = zip.Deflate
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = f.Close()
			continue
		}
		_, copyErr := io.Copy(w, f)
		_ = f.Close()
		if copyErr != nil {
			continue
		}
		zipped = append(zipped, rel)
	}
	if err := zw.Close(); err != nil {
		return nil, zipped, err
	}
	if len(zipped) == 0 {
		return nil, nil, nil
	}
	return buf.Bytes(), zipped, nil
}

// progress prints agent events as text lines or JSON lines (--format json).
// prefix names the lane ("testorama watch" / "testorama run").
type progress struct {
	format    string
	prefix    string
	w         io.Writer
	testRunID string
}

func (p *progress) event(name string, kv ...any) {
	if p.format == "json" {
		obj := map[string]any{"event": name, "ts": time.Now().UnixMilli()}
		for i := 0; i+1 < len(kv); i += 2 {
			if k, ok := kv[i].(string); ok {
				obj[k] = kv[i+1]
			}
		}
		enc := json.NewEncoder(p.w)
		_ = enc.Encode(obj)
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s", p.prefix, name)
	for i := 0; i+1 < len(kv); i += 2 {
		if k, ok := kv[i].(string); ok {
			fmt.Fprintf(&b, " %s=%v", k, kv[i+1])
		}
	}
	fmt.Fprintln(p.w, b.String())
}

// --- offline queue (JSONL journal) ---------------------------------------------
//
// One line per failed batch: {"id":N,"files":["rel/path",…]} in a temp file
// keyed by the testrun ref. Files stay in the results dir (the source of
// truth); the journal only records which paths still need an upload —
// uploads are idempotent upserts, so re-sending is safe.

type journal struct {
	path    string
	entries []journalEntry
	nextID  int64
}

type journalEntry struct {
	ID    int64    `json:"id"`
	Files []string `json:"files"`
}

func openJournal(ref string) (*journal, error) {
	key := ref
	if len(key) > 64 {
		key = key[:64]
	}
	enc := url.QueryEscape(key)
	if len(enc) > 96 {
		enc = enc[:96]
	}
	path := filepath.Join(os.TempDir(), "testorama-agent-"+enc+".jsonl")
	j := &journal{path: path, nextID: 1}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return j, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var e journalEntry
		if json.Unmarshal([]byte(line), &e) == nil && len(e.Files) > 0 {
			j.entries = append(j.entries, e)
			if e.ID >= j.nextID {
				j.nextID = e.ID + 1
			}
		}
	}
	return j, nil
}

func (j *journal) add(files []string) {
	j.entries = append(j.entries, journalEntry{ID: j.nextID, Files: files})
	j.nextID++
	j.persist()
}

func (j *journal) remove(id int64) {
	out := j.entries[:0]
	for _, e := range j.entries {
		if e.ID != id {
			out = append(out, e)
		}
	}
	j.entries = out
	j.persist()
}

// persist rewrites the journal atomically (tmp + rename).
func (j *journal) persist() {
	var b strings.Builder
	for _, e := range j.entries {
		line, err := json.Marshal(e)
		if err != nil {
			continue
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	tmp := j.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, j.path)
}
