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
package commands

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/config/cfgfile"
)

func Watch(args []string) error {
	fs := pflag.NewFlagSet("watch", pflag.ContinueOnError)
	apiURL := fs.StringP("api-url", "a", os.Getenv("TESTORAMA_API_URL"), "server base URL (env TESTORAMA_API_URL, [cli] api_url)")
	project := fs.StringP("project", "p", os.Getenv("TESTORAMA_PROJECT"),
		"project id (env TESTORAMA_PROJECT, [cli] project, else discovered: git repo name, cwd basename)")
	testRunRef := fs.StringP("testrun-ref", "R", os.Getenv("TESTORAMA_TESTRUN_REF"),
		"test run external ref, e.g. ci-tests#42 (env TESTORAMA_TESTRUN_REF; {KEY} refs expand from [cli] env_file)")
	resultsDir := fs.StringP("results-dir", "d", "allure-results", "directory to watch for result files")
	title := fs.StringP("title", "t", "", "test run title (default: the ref; {KEY} refs expand from [cli] env_file)")
	apiKey := fs.StringP("api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	once := fs.BoolP("once", "1", false, "upload one batch of everything present, finish, exit (no watching)")
	format := fs.String("format", "text", "progress output: text | json (machine-readable, one object per line)")
	debounce := fs.Duration("debounce", 500*time.Millisecond, "quiet window before a batch flushes")
	settle := fs.Duration("settle", 300*time.Millisecond, "per-file stability window (half-written tolerance)")
	batchFiles := fs.Int("batch-files", 50, "max files per upload batch — the CEILING of the adaptive live size (starts at 50, doubles while the server answers within two seconds up to this value, halves on a 429 storage-slow; at the default the size stays 50)")
	batchWait := fs.Duration("batch-wait", 2*time.Second, "max age of the oldest pending file before a flush")
	heartbeat := fs.Duration("heartbeat", 60*time.Second, "heartbeat interval while watching")
	poll := fs.Duration("poll", 2*time.Second, "polling fallback interval (network mounts)")
	timeout := fs.Duration("timeout", 60*time.Second, "per-request HTTP timeout")
	tusThreshold := fs.String("tus-threshold", FirstNonEmpty(os.Getenv("TESTORAMA_TUS_THRESHOLD"), tusDefaultThreshold),
		"files above this size upload via resumable tus instead of the batch POST (e.g. 10MB; 0 = never, env TESTORAMA_TUS_THRESHOLD)")
	space := fs.String("space", os.Getenv("TESTORAMA_SPACE"),
		"space (slug, id, or \"general\") a NEW project mints into on first push (env TESTORAMA_SPACE; existing projects keep their space)")
	// The TTY progress bar (openspec add-upload-progress): one
	// redrawing line on a terminal; pipes/redirects/CI keep today's
	// line output byte-identical (the examples jsonl redirect pins it).
	progressMode := fs.String("progress", FirstNonEmpty(os.Getenv("TESTORAMA_PROGRESS"), cli.ProgressAuto),
		"upload progress bar: auto (a terminal, not CI — pipes and CI keep line output), on (force), off (env TESTORAMA_PROGRESS)")
	RegisterVerbosityFlags(fs)
	fs.Usage = SubUsage(fs, "testorama watch --api-url URL --project P --testrun-ref REF [--results-dir DIR] [flags]",
		"testorama watch --api-url http://testorama:8080 --project acme --testrun-ref ci#42 --results-dir allure-results",
		"(CI tip: `testo run -- <cmd>` wraps this lane around your command)")
	if WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return UsageError{err}
	}
	if *testRunRef == "" || *resultsDir == "" {
		return errors.New("watch: --testrun-ref and --results-dir are required (--api-url/--project resolve from env or [cli] settings)")
	}
	if *batchFiles < 1 || *debounce <= 0 || *settle <= 0 || *poll <= 0 {
		return errors.New("watch: debounce/settle/poll must be positive and batch-files ≥ 1")
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("watch: unknown --format %q (text|json)", *format)
	}
	pmode, perr := cli.ParseProgressMode(*progressMode)
	if perr != nil {
		return fmt.Errorf("watch: --progress: %w", perr)
	}
	tusLimit, err := tusThresholdFromFlag(*tusThreshold)
	if err != nil {
		return fmt.Errorf("watch: %w", err)
	}

	// Client settings + project/URL autodiscovery (add-run-autodiscovery):
	// flag (defaults carry env) > [cli] > git repo name > cwd basename.
	cs, err := cfgfile.LoadClientSettings()
	if err != nil {
		return fmt.Errorf("watch: %w", err)
	}
	for _, w := range cs.Warnings {
		fmt.Fprintf(os.Stderr, "testorama: %s\n", w)
	}
	resolvedURL, err := resolveClientAPIURL(*apiURL, cs)
	if err != nil {
		return fmt.Errorf("watch: %w", err)
	}
	proj, projSource, err := resolveProjectID(*project, cs, true)
	if err != nil {
		return fmt.Errorf("watch: %w", err)
	}
	// [cli] env file: {KEY} refs in ref/title expand; the entries ride
	// the testrun as environment.properties (volume-watcher parity).
	envProps, _ := loadClientEnvProps(cs, func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, progName+" watch: "+format+"\n", a...)
	})
	expand := func(s string) string {
		if s == "" || envProps == nil {
			return s
		}
		out, missing := expandEnvTemplate(s, envProps)
		for _, k := range missing {
			fmt.Fprintf(os.Stderr, progName+" watch: env file %s has no value for {%s} — keeping the literal placeholder in %q\n", cs.EnvFile, k, s)
		}
		return out
	}
	resolvedRef, resolvedTitle := expand(*testRunRef), expand(*title)

	root, err := filepath.Abs(*resultsDir)
	if err != nil {
		return err
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		return fmt.Errorf("watch: results dir %s is not a directory", root)
	}
	pg := &progress{format: *format, w: os.Stdout, tw: os.Stderr, level: ResolveVerbosity(), prefix: progName + " watch"}
	// The upload bar lane (add-upload-progress): installed when the
	// gate resolves open (TTY + not CI + text + the default info level
	// — verbose keeps today's per-batch lines, quiet hides everything,
	// json is the machine lane). Renders on the narration writer; the
	// report link rides the finish event (barFinish).
	pg.reportBase = resolvedURL
	if bar := newUploadBar(pmode, *format); bar != nil {
		pg.bar = bar
		defer pg.barEnd() // the error-path broom; Finish already resolved the happy path
	}
	pg.event("project", "project", proj, "source", projSource)
	// API key precedence (add-cli-login): flag > env > [cli] > the
	// stored login — and a stored token only rides to its own server.
	key, keyNote := StoredAPIKey(resolvedURL, *apiKey)
	if keyNote != "" {
		fmt.Fprintf(os.Stderr, progName+" watch: %s\n", keyNote)
	}
	cl := newClient(resolvedURL, key, *timeout)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a := &agent{
		cl: cl, project: proj, ref: resolvedRef, root: root,
		title: FirstNonEmpty(resolvedTitle, resolvedRef), once: *once, pg: pg,
		debounce: *debounce, settle: *settle, batchFiles: *batchFiles, liveSize: initialLiveSize(*batchFiles),
		batchWait: *batchWait, heartbeat: *heartbeat, poll: *poll,
		tusThreshold: tusLimit, space: strings.TrimSpace(*space),
		uploaded: map[string]string{}, last: map[string]fileSig{},
		changed: map[string]time.Time{}, pendingSet: map[string]bool{},
	}
	if err := a.prepare(ctx); err != nil {
		return err
	}
	defer a.closeWatch()
	a.startWatching()
	// Env-file properties ride as environment.properties in the watched
	// dir (the Allure-standard carrier — same lane the runner uses).
	if len(envProps) > 0 {
		if merr := mergeEnvProperties(root, envProps); merr != nil {
			pg.event("warn", "message", "env file properties: "+merr.Error())
		}
	}
	if a.once {
		return a.onceMode(ctx)
	}
	return a.loop(ctx)
}

// cliTTY is the text-mode progress-line gate: only a terminal gets the
// in-place \\r updates (piped/CI output stays line-clean).
func cliTTY(f *os.File) bool {
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}

// retry (shared with upload/run through this package): exponential
// backoff, base delay doubling, capped at 30 s — spec 02 agent protocol.
// Only retryable failures (network errors, 5xx, 409, 429) consume
// attempts; anything else returns immediately.
// retry retries fn with exponential backoff (base delay doubling, capped at
// 30 s — spec 02 agent protocol). Only retryable failures (network errors,
// 5xx, 409, 429) consume attempts; anything else returns immediately. The
// wait between attempts is the backoff spread with jitter and raised to the
// answer's Retry-After (add-storage-backpressure, design section 5):
// retryWait.
func Retry(ctx context.Context, attempts int, baseDelay time.Duration, fn func() error) error {
	var err error
	delay := baseDelay
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			wait := retryWait(delay, retryAfterOf(err))
			// -vv (add-cli-verbosity): retry decisions are debug-class — a
			// silent backoff is invisible in CI exactly when it matters.
			Debugf("retry attempt %d/%d in %s: %v", attempt+1, attempts, wait, err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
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
		if errors.Is(err, errStorageSlow) {
			// A 429 storage-slow is the caller's to handle (the live agent's
			// throttle path: the files return to the pending head under a
			// smaller size) — the body is never re-sent by this loop.
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
	}
	return err
}

// retryCap is the shared Retry's longest wait (the import lane's
// retryAfterCap, 30 s).
const retryCap = 30 * time.Second

// retryWait is the shared Retry's wait before the next attempt: the backoff
// spread with jitter, `backoff x (1 + U[0, 0.5])` — a fleet of agents that
// failed together does not retry together — raised to the answer's
// Retry-After when that is larger, and capped at retryCap.
func retryWait(backoff, retryAfter time.Duration) time.Duration {
	wait := backoff + time.Duration(rand.Float64()*float64(backoff)/2) //nolint:gosec // G404: the retry's jitter spreads a fleet's retries in time; it is no secret and needs no entropy
	if retryAfter > wait {
		wait = retryAfter
	}
	if wait > retryCap {
		wait = retryCap
	}
	return wait
}

// retryAfterOf reads an answer's Retry-After (0 when it carries none).
func retryAfterOf(err error) time.Duration {
	var ae *apiError
	if errors.As(err, &ae) && ae.RetryAfterSeconds > 0 {
		return time.Duration(ae.RetryAfterSeconds) * time.Second
	}
	return 0
}

// The adaptive live size's laws (design section 5).
const (
	liveSizeStart = 50
	liveSizeFloor = 10
	fastAnswer    = 2 * time.Second // a batch answered 2xx within this is fast
	throttleFloor = time.Second     // a 429's wait is at least this
)

// errStorageSlow marks a batch the server refused with 429 storage-slow: the
// body was NOT re-sent — the files returned to the pending head and the
// agent waits the Retry-After (never a journal entry: the retry converges).
var errStorageSlow = errors.New("the server's storage is slow; the batch returns to the pending head")

// storageSlowAnswer is err as the server's 429 storage-slow, else nil.
func storageSlowAnswer(err error) *apiError {
	var ae *apiError
	if errors.As(err, &ae) && ae.Status == http.StatusTooManyRequests && ae.Code == "storage-slow" {
		return ae
	}
	return nil
}

// initialLiveSize is the size a run starts at under its ceiling.
func initialLiveSize(ceiling int) int {
	if ceiling < liveSizeStart {
		return ceiling
	}
	return liveSizeStart
}

// fileSig is a file's observed signature.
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
	batchFiles int // the CEILING (--batch-files): the adaptive size's maximum
	batchWait  time.Duration
	heartbeat  time.Duration
	poll       time.Duration

	// THE ADAPTIVE LIVE SIZE (openspec add-storage-backpressure, design
	// section 5): liveSize is the batch size in use — it starts at
	// liveSizeStart (50) under the ceiling, doubles after two consecutive
	// batches answered 2xx within fastAnswer each, and halves on a 429
	// storage-slow to the floor liveSizeFloor. fast counts the consecutive
	// fast answers (a slow 2xx resets it, never the size). throttledUntil is
	// when the next flush may run after a 429 (now + max(Retry-After, 1s));
	// slowSaid keeps the once-per-run stderr line once.
	liveSize       int
	fast           int
	throttledUntil time.Time
	slowSaid       bool

	// THE DRAIN AND THE THROTTLE (openspec fix-batch-queued-small-1224):
	// drainBudget bounds a drain (0 = drainBudgetDefault); gaveUpSlow marks
	// a drain that ended on a wait past that budget, its files unsent.
	drainBudget time.Duration
	gaveUpSlow  bool

	// tus routing (openspec add-tus-uploads): files above tusThreshold
	// upload resumably one-by-one; 0 = never. tusLane is bound in prepare
	// once the testRun id is known.
	tusThreshold int64
	tus          *tusLane

	// space is the push-time space segment (openspec
	// add-push-space-default): the create in prepare is a watch lane's
	// FIRST call and can MINT the project — the explicit choice rides it.
	space string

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
	// one — the status is the reuse signal the notice below keys on. The
	// wrapper's executor context rides the create body: executor props pin
	// AT RUN CREATION, before any test results import, so the run is never
	// blank mid-flight and EVERY finish path (explicit, implicit batch,
	// heartbeat timeout) inherits them.
	var lv testRunView
	body, _ := json.Marshal(pushSpaceBody(map[string]any{
		"external_ref": a.ref, "title": a.title, "executor": a.creationExecutor(),
	}, a.space))
	status := 0
	if err := Retry(ctx, 5, time.Second, func() error {
		var data []byte
		var err error
		status, data, err = a.cl.CallRawStatus(ctx, "POST",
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
	// tus lane binds once both the testRun id and the journal exist (the
	// lane journals upload locations for cross-process resume).
	if a.tusThreshold > 0 {
		a.tus = &tusLane{
			base: a.cl.Base(), apiKey: a.cl.APIKey(), project: a.project,
			testRunID: lv.ID, pg: a.pg, journal: a.journal,
			// The run lane's status line owns the TTY when it is active
			// (runstatus.go): two \r renderers would overwrite each other.
			// The byte-level tus \r line is verbose-class detail (-v+).
			tty: a.pg.format != "json" && a.pg.verbose() && cliTTY(os.Stdout),
		}
	}
	return nil
}

// startWatching arms fsnotify over the agent's root (immediacy; the
// loop's poll ticker is the fallback). Extracted from prepare so the
// discovery runner (testo run without -d) can call it the moment a
// results dir latches — prepare ran earlier, against an unknown root.
func (a *agent) startWatching() {
	if a.fw != nil {
		return // already armed (idempotent)
	}
	if a.poke == nil {
		a.poke = make(chan struct{}, 1)
	}
	nudge := func() {
		select {
		case a.poke <- struct{}{}:
		default:
		}
	}
	w, werr := fsnotify.NewWatcher()
	if werr != nil {
		a.pg.event("warn", "message", "fsnotify unavailable; polling only: "+werr.Error())
		return
	}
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

// onceMode is the --once lane: scan, settle, flush everything, finish.
// The bar's totals pin after the settled scan (add-upload-progress):
// the whole dir uploads this invocation, so the watcher's file table
// IS the denominator set.
func (a *agent) onceMode(ctx context.Context) error {
	a.scan()
	time.Sleep(a.settle + a.debounce)
	a.scan()
	a.pg.barTotals(a.last)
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

	for {
		select {
		case <-ctx.Done():
			if a.embedded {
				return nil // the runner (testo run) owns flush + finish
			}
			return a.signalShutdown() //nolint:contextcheck // the shutdown path's fresh context is deliberate: the signal context is already canceled (watch.go shutdown)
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
				return a.signalShutdown() //nolint:contextcheck // the shutdown path's fresh context is deliberate: the signal context is already canceled (watch.go shutdown)
			}
			// Quiet window reached, batch cap hit, or oldest pending aged
			// past batchWait → flush one batch. The journal drains on EVERY
			// tick regardless of pending files: a restarted agent with a
			// non-empty journal and no new results must still replay it —
			// gating the drain on a flush would starve the journal until
			// new work arrives.
			if a.flushDue(time.Now()) {
				_, _ = a.flushBatch(ctx)
			}
			a.drainJournal(ctx, false)
		case <-hbTick.C:
			if ctx.Err() != nil {
				if a.embedded {
					return nil
				}
				return a.signalShutdown() //nolint:contextcheck // the shutdown path's fresh context is deliberate: the signal context is already canceled (watch.go shutdown)
			}
			a.heartbeatOnce(ctx)
		}
	}
}

// heartbeatOnce posts one liveness beat (the loop's ticker and the
// long-transfer side heartbeater share it).
func (a *agent) heartbeatOnce(ctx context.Context) {
	if err := a.cl.CallBytes(ctx, "POST", a.testRunPath("/heartbeat"), "", nil, nil, nil); err != nil {
		a.pg.event("warn", "message", "heartbeat failed: "+err.Error())
		return
	}
	a.pg.event("heartbeat", "at", time.Now().UnixMilli())
}

// beatDuring runs fn while a side goroutine keeps heartbeating at the
// agent's cadence — the long-transfer liveness guard (review fix, the
// flagship starvation case): the watch loop is single-goroutine, so a
// multi-minute tus upload inside flushTUS/drainJournal would otherwise
// starve the heartbeat tick and the server's staleness finisher would
// auto-finish the testrun mid-flight (attachments then land on a
// finished run, or 409 once closed).
func (a *agent) beatDuring(ctx context.Context, fn func()) {
	whileHeartbeat(ctx, a.heartbeat, a.heartbeatOnce, fn)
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

// drainBudgetDefault bounds a drain's waiting on the storage throttle: the
// whole of drainAll, and the throttle waits of flushAll added up.
const drainBudgetDefault = 90 * time.Second

func (a *agent) budget() time.Duration {
	if a.drainBudget > 0 {
		return a.drainBudget
	}
	return drainBudgetDefault
}

// unsent counts the files a drain still has to send: the pending queue and
// the journal's entries.
func (a *agent) unsent() int {
	n := len(a.pending)
	for _, e := range a.journal.entries {
		n += len(e.Files)
	}
	return n
}

// throttleStands reports a 429 storage-slow wait that has not ended yet.
func (a *agent) throttleStands() bool { return time.Now().Before(a.throttledUntil) }

// giveUpSlow is a drain's end on a wait it cannot afford: nothing more is
// posted, and one line says how many files stay unsent.
func (a *agent) giveUpSlow() {
	a.gaveUpSlow = true
	a.pg.note(fmt.Sprintf("testorama %s: the storage is still slow; %d files were not sent", a.mode(), a.unsent()))
}

// drainAll flushes everything pending (live queue + offline journal) with
// bounded retries and NO finish — testo run reuses it between the child
// exiting and its own explicit finish (the exit code rides along). It posts
// nothing while a 429 storage-slow wait stands; a wait that outlasts what is
// left of the budget ends the drain (giveUpSlow).
func (a *agent) drainAll(ctx context.Context) error {
	deadline := time.Now().Add(a.budget())
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	for len(a.pending) > 0 || len(a.journal.entries) > 0 {
		if wait := time.Until(a.throttledUntil); wait > 0 {
			if wait > time.Until(deadline) {
				a.scan() // the count takes what arrived meanwhile
				a.giveUpSlow()
				break
			}
			if !a.waitThrottle(ctx) {
				break
			}
		}
		if !time.Now().Before(deadline) {
			break
		}
		before := len(a.pending) + len(a.journal.entries)
		a.scan()
		_, err := a.flushBatch(ctx)
		if err != nil && ctx.Err() != nil {
			break
		}
		if errors.Is(err, errStorageSlow) {
			continue // a throttle is no failure: the wait above, then retry
		}
		a.drainJournal(ctx, true)
		if a.throttleStands() {
			continue
		}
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

// flushBatch uploads one flush round (≤ batchFiles small files as a
// batch; files above the tus threshold leave the batch lane and upload
// resumably one-by-one AFTER the batch — results land before the big
// attachments that reference them, the ordering the tus completion
// consumer needs). Small-file failures move to the offline journal;
// big-file failures journal their upload location for offset resume.
// Returns the batch ack when a batch landed.
func (a *agent) flushBatch(ctx context.Context) (*batchResult, error) {
	if len(a.pending) == 0 {
		return nil, nil
	}
	take := a.pending
	if len(take) > a.batchSize() {
		take = take[:a.batchSize()]
	}
	// tus routing: partition by size (a.tus == nil ⇔ threshold 0 = never).
	var small, big []string
	inFlight := map[string]bool{}
	for _, rel := range take {
		if a.tus != nil && a.last[rel].size > a.tusThreshold {
			big = append(big, rel)
		} else {
			small = append(small, rel)
			inFlight[rel] = true
		}
	}
	for _, rel := range take {
		delete(a.pendingSet, rel)
	}
	a.pending = a.pending[len(take):]

	var res *batchResult
	if len(small) > 0 {
		r, err := a.postBatch(ctx, small)
		if err != nil {
			if errors.Is(err, errStorageSlow) {
				// The round's big files were not sent either: back to the
				// queue, behind the batch's own (their results land first).
				a.pending = append(a.pending, big...)
				for _, rel := range big {
					a.pendingSet[rel] = true
				}
			}
			return nil, err
		}
		res = r
	}
	// Big result JSONs first: a pathological >threshold *.json tus-completes
	// before the videos referencing it can defer on it. One ref index per
	// flush round (review fix: the per-file scan re-walked the whole tree
	// per big file per tick — O(files×jsons)).
	sort.SliceStable(big, func(i, j int) bool {
		return strings.HasSuffix(big[i], ".json") && !strings.HasSuffix(big[j], ".json")
	})
	var refIdx map[string][]string
	if len(big) > 0 {
		refIdx = scanAllResultRefs(a.root)
	}
	for _, rel := range big {
		a.flushTUS(ctx, rel, inFlight, refIdx[path.Base(rel)])
	}
	return res, nil
}

// flushDue is the loop's flush condition: a pending file, the quiet window
// reached or the oldest pending aged past batchWait or the live size queued,
// and no 429 storage-slow wait standing (design section 5: the next flush
// waits the Retry-After).
func (a *agent) flushDue(now time.Time) bool {
	if len(a.pending) == 0 || now.Before(a.throttledUntil) {
		return false
	}
	quiet := now.Sub(a.lastChange) >= a.debounce
	oldestAged := now.Sub(a.changed[a.pending[0]]) >= a.batchWait
	return quiet || oldestAged || len(a.pending) >= a.batchSize()
}

// batchSize is the live size in use (the ceiling when the adaptive size is
// off: a bare agent built without one).
func (a *agent) batchSize() int {
	if a.liveSize <= 0 {
		return a.batchFiles
	}
	return a.liveSize
}

// growIfFast is the two-fast rule (design section 5): two consecutive
// batches answered 2xx within fastAnswer each double the live size up to
// the ceiling; a slow 2xx resets the count and never shrinks the size.
func (a *agent) growIfFast(took time.Duration) {
	if took > fastAnswer {
		a.fast = 0
		return
	}
	a.fast++
	if a.fast >= 2 {
		a.fast = 0
		if size := a.batchSize() * 2; size < a.batchSize() || size > a.batchFiles {
			a.liveSize = a.batchFiles
		} else {
			a.liveSize = size
		}
	}
}

// mode names the lane in the storage lines: testo run's agent or a watch.
func (a *agent) mode() string {
	if a.embedded {
		return "run"
	}
	return "watch"
}

// throttle is the 429 storage-slow path (design section 5): the files
// return to the head of the pending queue, the live size halves to the
// floor, the next flush waits max(Retry-After, 1s), the stderr line prints
// once per run and the json lane gains its `throttled` event.
func (a *agent) throttle(zipped []string, ae *apiError) {
	a.pending = append(append([]string(nil), zipped...), a.pending...)
	for _, rel := range zipped {
		a.pendingSet[rel] = true
	}
	a.fast = 0
	if size := a.batchSize() / 2; size > liveSizeFloor {
		a.liveSize = size
	} else {
		a.liveSize = liveSizeFloor
	}
	wait := time.Duration(ae.RetryAfterSeconds) * time.Second
	if wait < throttleFloor {
		wait = throttleFloor
	}
	a.throttledUntil = time.Now().Add(wait)
	if !a.slowSaid {
		a.slowSaid = true
		// Through the lane that owns the terminal's row (progress.note):
		// under the engaged footer the line takes the footer row and prints
		// again at the settle, never a row the wrapped command is writing
		// (openspec fix-run-wrapper-terminal-and-status; the terminal read's
		// F2) — a bare write at the live cursor glued onto the command's
		// partial row.
		a.pg.note(fmt.Sprintf("testorama %s: the storage is slow; waiting %ds and sending smaller batches", a.mode(), int(wait/time.Second)))
	}
	a.pg.event("throttled", "retryAfter", int(wait/time.Second), "batchFiles", a.batchSize())
}

// waitThrottle waits out the current throttle (bounded by ctx): the drains
// honour the Retry-After the loop's gate honours. False: ctx ended first.
func (a *agent) waitThrottle(ctx context.Context) bool {
	if wait := time.Until(a.throttledUntil); wait > 0 {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(wait):
		}
	}
	return true
}

// postBatch zips files and POSTs them as one batch (the small-file lane).
// On failure the files move to the offline journal and are retried by
// drainJournal. Returns the batch ack when the upload landed.
func (a *agent) postBatch(ctx context.Context, files []string) (*batchResult, error) {
	data, zipped, err := zipFiles(a.root, files)
	if err != nil {
		return nil, err
	}
	if len(zipped) == 0 {
		return nil, nil // everything vanished; nothing to send
	}
	start := time.Now()
	var throttled *apiError
	var res batchResult
	rerr := Retry(ctx, 6, 500*time.Millisecond, func() error {
		throttled = nil // the LAST attempt's verdict alone decides below
		err := a.cl.CallBytes(ctx, "POST", a.testRunPath("/uploads"),
			"application/zip", data, &res, nil)
		if ae := storageSlowAnswer(err); ae != nil {
			// The server's storage is slow (add-storage-backpressure, design
			// section 5): the body is NOT re-sent here — errStorageSlow stops
			// the shared Retry and the throttle path below returns the files
			// to the pending head under a smaller size.
			throttled = ae
			return errStorageSlow
		}
		return err
	})
	if throttled != nil {
		a.throttle(zipped, throttled)
		return nil, errStorageSlow
	}
	if rerr != nil {
		a.pg.event("queue", "files", len(zipped), "reason", rerr.Error())
		a.journal.add(zipped)
		for _, rel := range zipped {
			a.journalSet[rel] = true
		}
		return nil, rerr
	}
	a.growIfFast(time.Since(start))
	for _, rel := range zipped {
		a.uploaded[rel] = sigKey(a.last[rel])
	}
	// The bar lane (add-upload-progress): one landed batch folds its
	// file count and uncompressed bytes into the cumulative counters.
	a.pg.barLanded(len(zipped), a.sigBytes(zipped))
	a.pg.event("batch", "files", len(zipped), "batchId", res.BatchID,
		"counters", res.Counts, "lifecycle", res.Lifecycle, "verdict", res.Verdict,
		"via", "batch")
	return &res, nil
}

// flushTUS routes one big file through the tus lane. refs is the
// pre-resolved result-ref list for this file (one scanAllResultRefs
// index per flush round — see flushBatch). A file whose referencing
// result JSON has not landed yet (not uploaded, not in this flush's
// batch) is DEFERRED back to the pending head: the tus completion
// consumer links uploads only to already-ingested results — a video
// completing before its result would be dropped (the batch lane tolerates
// both orders; the tus lane does not).
func (a *agent) flushTUS(ctx context.Context, rel string, inFlight map[string]bool, refs []string) {
	if a.tus == nil {
		return // threshold 0 (or an agent built without the lane): never tus
	}
	for _, r := range refs {
		if _, ok := a.uploaded[r]; ok || inFlight[r] {
			continue // on the server, or landing in this flush's batch
		}
		// Defer: the referencing result is still pending or journaled; the
		// next flush retries once it lands.
		a.pending = append([]string{rel}, a.pending...)
		a.pendingSet[rel] = true
		return
	}
	resultFile := ""
	if len(refs) == 1 {
		resultFile = refs[0] // explicit linkage; multiple refs: the server's scan links all
	}
	// Heartbeat while the transfer runs: this call blocks the
	// single-goroutine loop for potentially minutes (see beatDuring).
	a.beatDuring(ctx, func() {
		if err := a.tus.uploadFile(ctx, a.root, rel, resultFile); err != nil {
			a.pg.event("queue", "file", rel, "via", "tus", "reason", err.Error())
			if _, _, ok := a.journal.tusEntry(rel); !ok {
				a.journal.add([]string{rel}) // no location yet: a later drain creates fresh
			}
			a.journalSet[rel] = true
			return
		}
		a.uploaded[rel] = sigKey(a.last[rel])
	})
}

// flushAll drains the pending queue in batches. The journal drains inside
// the loop: a big file deferred until its result batch lands needs that
// batch's journal entry replayed before the tus upload can proceed. A
// round with no net progress (deferred or blocked) stops the loop instead
// of hot-spinning — the watch loop / journal retries re-enter naturally. A
// throttled round is not such a round: the loop waits the 429 out and goes
// on, its waits added up against the budget (the uploads' time is not).
func (a *agent) flushAll(ctx context.Context) error {
	var waited time.Duration
	for {
		if wait := time.Until(a.throttledUntil); wait > 0 && a.unsent() > 0 {
			if wait > a.budget()-waited {
				a.giveUpSlow()
				return errors.New("watch: --once: the test run was not finished")
			}
			if !a.waitThrottle(ctx) {
				return ctx.Err()
			}
			waited += wait
		}
		if len(a.pending) > 0 {
			before := len(a.pending) + len(a.journal.entries)
			_, err := a.flushBatch(ctx)
			if errors.Is(err, errStorageSlow) {
				continue
			}
			if err != nil && ctx.Err() == nil {
				return err
			}
			a.drainJournal(ctx, true)
			if len(a.pending) > 0 && len(a.pending)+len(a.journal.entries) < before {
				continue
			}
			// else: deferred (tus ordering) or blocked; retried on the next cycle
		}
		a.drainJournal(ctx, true)
		if !a.throttleStands() || a.unsent() == 0 {
			return nil
		}
	}
}

// drainJournal retries offline-queued batches (files that exist on disk are
// zipped fresh; vanished files are skipped). It iterates a COPY of the
// entries: journal.remove rewrites the slice in place (the entries[:0]
// filter), and ranging over the mutated backing array skips entries.
//
// Located entries (tus uploads that died mid-transfer) resume from the
// recorded location — Sync + continue at the server offset, never a
// re-upload from zero. Plain entries carrying big files re-route to the
// tus lane (they failed there); threshold 0 drains everything as batches.
//
// inDrain: inside a drain the journal obeys the throttle like the pending
// queue — nothing is posted while a wait stands, and a 429 storage-slow
// answered to a journal batch sets one. The watch loop's own replay does not.
func (a *agent) drainJournal(ctx context.Context, inDrain bool) {
	entries := append([]journalEntry(nil), a.journal.entries...)
	// One ref index per drain pass, built lazily (only passes with big
	// files pay the walk — see flushBatch).
	var refIdx map[string][]string
	refIndex := func() map[string][]string {
		if refIdx == nil {
			refIdx = scanAllResultRefs(a.root)
		}
		return refIdx
	}
	for _, e := range entries {
		if inDrain && a.throttleStands() {
			return
		}
		entry := e
		if entry.Location != "" {
			if len(entry.Files) != 1 || a.tus == nil {
				// Malformed located entry, or the agent restarted with the
				// lane off: fall through to the batch drain below.
				entry.Location = ""
			} else {
				rel := entry.Files[0]
				uperr := error(nil)
				a.beatDuring(ctx, func() { // liveness during a resumed transfer
					uperr = a.tus.uploadFile(ctx, a.root, rel, "")
				})
				if uperr != nil {
					continue // keep; the next cycle resumes from the offset
				}
				a.journal.remove(entry.ID)
				delete(a.journalSet, rel)
				a.uploaded[rel] = sigKey(a.last[rel])
				continue
			}
		}
		var small, big []string
		if a.tus != nil {
			for _, f := range entry.Files {
				if a.last[f].size > a.tusThreshold {
					big = append(big, f)
				} else {
					small = append(small, f)
				}
			}
		} else {
			small = entry.Files
		}
		if len(big) > 0 {
			// Big files leave this entry: small files batch first (results
			// land), then the big ones re-enter as their own (located or
			// plain) tus entries via flushTUS.
			if len(small) > 0 {
				if _, err := a.postJournalBatch(ctx, small, inDrain); err != nil {
					return // server down: keep the entry; next cycle retries
				}
			}
			a.journal.remove(entry.ID)
			for _, f := range entry.Files {
				delete(a.journalSet, f)
			}
			for _, rel := range big {
				a.flushTUS(ctx, rel, nil, refIndex()[path.Base(rel)])
			}
			continue
		}
		res, perr := a.postJournalBatch(ctx, entry.Files, inDrain)
		if perr != nil {
			return // keep the entry; next cycle retries
		}
		a.journal.remove(entry.ID)
		for _, f := range entry.Files {
			delete(a.journalSet, f)
		}
		if res == nil {
			continue // everything vanished; entry dropped, nothing to mark
		}
	}
}

// sigBytes sums the watcher's sizes for the given files (the bar's
// cumulative byte currency — the same sizes barTotals pins).
func (a *agent) sigBytes(rels []string) int64 {
	var total int64
	for _, rel := range rels {
		total += a.last[rel].size
	}
	return total
}

// postJournalBatch POSTs one zipped journal batch with bounded retries;
// the caller owns entry bookkeeping. inDrain: a 429 storage-slow is not
// re-sent here; it sets the throttle and the entry stays journaled.
func (a *agent) postJournalBatch(ctx context.Context, files []string, inDrain bool) (*batchResult, error) {
	data, zipped, err := zipFiles(a.root, files)
	if err != nil || len(zipped) == 0 {
		return nil, nil // vanished: nothing to send
	}
	var res batchResult
	var throttled *apiError
	rerr := Retry(ctx, 3, time.Second, func() error {
		throttled = nil // the LAST attempt's verdict alone decides below
		err := a.cl.CallBytes(ctx, "POST", a.testRunPath("/uploads"),
			"application/zip", data, &res, nil)
		if ae := storageSlowAnswer(err); inDrain && ae != nil {
			throttled = ae
			return errStorageSlow
		}
		return err
	})
	if throttled != nil {
		a.throttle(nil, throttled) // no file returns to the queue: the entry keeps them
	}
	if rerr != nil {
		return nil, rerr
	}
	for _, f := range zipped {
		a.uploaded[f] = sigKey(a.last[f])
	}
	a.pg.barLanded(len(zipped), a.sigBytes(zipped))
	a.pg.event("batch", "files", len(zipped), "batchId", res.BatchID,
		"counters", res.Counts, "lifecycle", res.Lifecycle, "verdict", res.Verdict,
		"source", "journal", "via", "batch")
	return &res, nil
}

// finishWith sends the explicit finish. exec is the executor context
// stored as testrun properties (spec 02); statusHint is the informational
// agent hint (never finish_reason). The watch lanes pass executorFromEnv()
// and no hint.
// The same context was already pinned at run creation (prepare): storing
// it again here is idempotent — same source, first value wins — so the
// explicit finish neither duplicates nor rewrites the arrival-time props.
func (a *agent) finishWith(ctx context.Context, exec map[string]any, statusHint string) error {
	body, _ := json.Marshal(map[string]any{"executor": exec, "status": statusHint})
	var lv testRunView
	err := Retry(ctx, 5, time.Second, func() error {
		return a.cl.CallBytes(ctx, "POST", a.testRunPath("/finish"),
			"application/json", body, &lv, nil)
	})
	if err != nil {
		a.pg.event("error", "message", "finish failed: "+err.Error())
		return err
	}
	a.pg.event("finish", "testrunId", lv.ID, "lifecycle", lv.Lifecycle,
		"verdict", lv.Verdict, "counters", lv.Counts)
	if n := len(a.journal.entries); n > 0 {
		return queuedOfflineError{n: n, path: a.journal.path}
	}
	return nil
}

// queuedOfflineError is finishWith's answer when the finish landed and
// batches are still journaled.
type queuedOfflineError struct {
	n    int
	path string
}

func (e queuedOfflineError) Error() string {
	return fmt.Sprintf("watch: %d batch(es) remain queued offline (see %s)", e.n, e.path)
}

// creationExecutor is the executor context the wrapper pins at run
// creation (and, for the batch-created lanes, on every batch request):
// executorFromEnv knows the real CI context, so it wins on its keys over
// file-derived props (environment.properties fills the rest). Embedded
// runners (testo run) label themselves testorama-run, mirroring the
// executor their finish body sends.
func (a *agent) creationExecutor() map[string]any {
	exec := executorFromEnv()
	if a.embedded {
		exec["name"] = "testorama-run"
		exec["type"] = "testorama-run"
	}
	return exec
}

// executorFromEnv builds the executor context stored as testrun properties
// (build.*, report.url) from the CI environment.
func executorFromEnv() map[string]any {
	ex := map[string]any{"type": "testorama-agent", "name": "testorama-agent"}
	order := func(s string) int64 { n, _ := strconv.ParseInt(s, 10, 64); return n }
	switch {
	case os.Getenv("GITHUB_ACTIONS") == "true":
		ex["buildName"] = FirstNonEmpty(os.Getenv("GITHUB_JOB"), os.Getenv("GITHUB_WORKFLOW"))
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

func FirstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// executorHeaderJSON renders the wrapper executor context (executorFromEnv)
// for the X-Testrun-Executor upload header: the batch-created lanes
// (project-level uploads) pin the CI context on EVERY batch — any batch
// can be the first that lands, and the first one creates the run. Empty
// string only on a marshal failure (never in practice; the map is plain
// strings/int64s).
func executorHeaderJSON() string {
	b, err := json.Marshal(executorFromEnv())
	if err != nil {
		return ""
	}
	return string(b)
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
		f, err := os.Open(path) //nolint:gosec // G304: the user's own results dir (root) joined with rel, a walked name under it (fix-lint-gosec, R-LG-4)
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
//
// Verbosity (add-cli-verbosity): the JSON lane (w, stdout) is the machine
// contract — byte-stable, never level-gated. The TEXT lane renders on tw
// (stderr in production; nil = w, the pre-existing single-writer behavior
// tests rely on) and filters through the level ladder: per-batch/tus/
// heartbeat detail needs -v, byte-level tus internals -vv, while warn/
// error lines and the finish + exit CONTRACT lines always print.
type progress struct {
	format    string
	prefix    string
	w         io.Writer
	tw        io.Writer // text lane; nil = w
	level     cli.Level
	testRunID string
	// status, when set (testo run at the default info level), reroutes
	// the batch narration through the one-line status renderer — see
	// runstatus.go.
	status *uploadStatus
	// bar, when set (watch at the default info level on a terminal,
	// openspec add-upload-progress), reroutes the upload narration
	// through the TTY progress bar — see internal/cli/progressbar.go.
	// Mutually exclusive with status by construction (run owns status,
	// watch owns the bar).
	bar        *cli.ProgressBar
	reportBase string // api base for the bar's finish-time report link
}

// textw is the text-lane writer (w when no narration split was wired).
func (p *progress) textw() io.Writer {
	if p.tw != nil {
		return p.tw
	}
	return p.w
}

// verbose reports whether per-batch detail renders at this level (a
// zero-value level reads as info — same default law as cli.NewNarrated).
func (p *progress) verbose() bool { return p.lvl() >= cli.LevelVerbose }

// lvl is the effective level: an unset (zero) level is info, so a
// hand-built progress (tests, embedded callers) keeps today's output.
func (p *progress) lvl() cli.Level {
	if p.level == cli.Level(0) { // levelUnset
		return cli.LevelInfo
	}
	return p.level
}

// eventClass maps one event name onto the ladder: (class, contract).
// Contract events (finish, exit) print at EVERY level — they are the run
// command's exit contract, not narration. Unknown names default to info:
// a new event starts visible and opts into a class deliberately.
func eventClass(name string) (cli.Level, bool) {
	switch name {
	case "finish", "exit":
		return cli.LevelError, true
	case "warn":
		return cli.LevelWarn, false
	case "error":
		return cli.LevelError, false
	case "batch", "tus.done", "heartbeat":
		return cli.LevelVerbose, false
	case "throttled":
		// The storage-slow 429's fact rides the json lane (add-storage-
		// backpressure, cli); in text mode the agent's own sentence is the
		// narration (progress.note, once per run) — an info-class event line
		// would take the footer row over that sentence in the same instant.
		return cli.LevelVerbose, false
	case "queue": // a batch FAILED and was journaled — a warning, not chatter
		return cli.LevelWarn, false
	case "tus":
		return cli.LevelDebug, false
	}
	return cli.LevelInfo, false // project, testrun, reuse, signal, discovery, notice, envfile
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
	// The status lane consumes first (frame updates / deliberate
	// silence); the class gate then filters the lines that would print.
	if p.status != nil && p.status.route(name, kv...) {
		return
	}
	// The bar lane consumes the batch-family events the same way
	// (runstatus.go's twin): finish resolves the line into the summary
	// + report link; every line that still prints lifts the bar first
	// so nothing glues onto its frame.
	if p.bar != nil && name == "finish" {
		p.barFinish(kv...)
	}
	if class, contract := eventClass(name); !contract && class > p.lvl() {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s", p.prefix, name)
	for i := 0; i+1 < len(kv); i += 2 {
		if k, ok := kv[i].(string); ok {
			fmt.Fprintf(&b, " %s=%v", k, kv[i+1])
		}
	}
	if p.status != nil {
		// The line prints THROUGH the status lane (runstatus.go emit):
		// the frame lift and the line land in one critical section, so a
		// concurrent frame repaint (tus.done from another goroutine) can
		// never glue onto the lifted line.
		p.status.emit(b.String())
		return
	}
	if p.bar != nil {
		// The line prints THROUGH the bar lane: any active frame is
		// lifted and the line lands atomically (progressbar.go Note).
		p.bar.Note("%s", b.String())
		return
	}
	fmt.Fprintln(p.textw(), b.String())
}

// note prints one line of the agent's OWN narration — a sentence, not an
// event with key/value pairs — through whatever owns the terminal's row:
// the status lane (runstatus.go's emit: on a terminal with the footer
// armed the line takes the footer row until the next frame and prints
// again as an ordinary line at the settle; under silence it is held; off a
// terminal it prints at once), the bar's Note (watch's and upload's own
// row, lifted for the line), else the text lane. Nothing of testo lands
// in a row the wrapped command is writing (openspec
// fix-run-wrapper-terminal-and-status). At every level, like a warning.
func (p *progress) note(line string) {
	if p.status != nil {
		p.status.emit(line)
		return
	}
	if p.bar != nil {
		p.bar.Note("%s", line)
		return
	}
	fmt.Fprintln(p.textw(), line)
}

// --- the bar lane's feeds (add-upload-progress; all nil-safe) --------

// barLanded folds one acknowledged batch into the bar's cumulative
// counters (files plus their uncompressed bytes — the same currency
// the totals pin).
func (p *progress) barLanded(files int, bytes int64) {
	if p.bar != nil {
		p.bar.Landed(files, bytes)
	}
}

// barTotals pins the bar's denominators from the watcher's file table
// (the --once lane: everything present uploads this invocation).
func (p *progress) barTotals(last map[string]fileSig) {
	if p.bar == nil {
		return
	}
	var bytes int64
	for _, sig := range last {
		bytes += sig.size
	}
	p.bar.Totals(len(last), bytes)
}

// barFinish resolves the bar at the finish event: the one-line summary
// plus the report link (the same path shape the examples print), then
// the finish event line itself prints through Note beneath it.
func (p *progress) barFinish(kv ...any) {
	if p.bar == nil {
		return
	}
	id := ""
	for i := 0; i+1 < len(kv); i += 2 {
		if k, ok := kv[i].(string); ok && k == "testrunId" {
			if v, ok := kv[i+1].(string); ok {
				id = v
			}
		}
	}
	p.bar.Finish(reportLink(p.reportBase, id))
}

// barEnd is the bar lane's error-path broom (the happy path already
// resolved at the finish event).
func (p *progress) barEnd() {
	if p.bar != nil {
		p.bar.End()
	}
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
	// Location is the tus upload URL for one-file entries (openspec
	// add-tus-uploads): a restart resumes from the server offset instead
	// of re-uploading from zero. Empty = a plain batch entry.
	Location string `json:"location,omitempty"`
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
	data, err := os.ReadFile(path) //nolint:gosec // G304: the agent's own journal under os.TempDir, its name the fixed testorama-agent- prefix plus url.QueryEscape of the ref and a fixed suffix (every separator percent-encoded: one path segment); G703: the same path, the ref through that escape (fix-lint-gosec, R-LG-4)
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

// addLocated records a created tus upload (one file per entry) so a
// killed process resumes instead of re-creating. Persisted immediately —
// the entry must survive a SIGKILL between creation and first byte.
func (j *journal) addLocated(file, location string) {
	j.entries = append(j.entries, journalEntry{ID: j.nextID, Files: []string{file}, Location: location})
	j.nextID++
	j.persist()
}

// tusEntry finds the located entry owning file (0, "", false when none).
func (j *journal) tusEntry(file string) (int64, string, bool) {
	for _, e := range j.entries {
		if e.Location != "" && len(e.Files) == 1 && e.Files[0] == file {
			return e.ID, e.Location, true
		}
	}
	return 0, "", false
}

// removeTUS drops EVERY located entry owning file (completion cleanup;
// review fix — it dropped only the first match). Sweep-recreate cycles
// can leave a stale twin behind the live entry (tusEntry resolves
// first-match, and a swept location only proves dead on its next Sync):
// the completed file obsoletes ALL of its located entries; dropping just
// one would leave the stale twin to mis-resolve (and re-sweep) on the
// next open of the same file.
func (j *journal) removeTUS(file string) {
	out := j.entries[:0]
	dropped := false
	for _, e := range j.entries {
		if e.Location != "" && len(e.Files) == 1 && e.Files[0] == file {
			dropped = true
			continue
		}
		out = append(out, e)
	}
	j.entries = out
	if dropped {
		j.persist()
	}
}

// dropLocated removes the located entry carrying exactly this location
// (a swept/expired upload): dead weight that would otherwise shadow
// fresher twins on tusEntry's first-match resolution. No-op when no
// entry matches (a location created fresh this attempt never journaled).
func (j *journal) dropLocated(location string) {
	if location == "" {
		return
	}
	out := j.entries[:0]
	dropped := false
	for _, e := range j.entries {
		if e.Location != "" && e.Location == location {
			dropped = true
			continue
		}
		out = append(out, e)
	}
	j.entries = out
	if dropped {
		j.persist()
	}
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
