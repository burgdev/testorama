// Command testo run is the PRIMARY CI entry (task 2c, mirrors Allure
// TestOps' `allurectl watch -- <cmd>`): create a testrun → run an embedded
// watcher over the results dir (LIVE uploads while the suite runs, default
// on) → exec the opaque command after `--` → wait → flush the tail →
// finish the testrun carrying the command's exit code and wall duration.
//
// The wrapped command is opaque: uv/poetry/npm/pytest/make — anything.
// testorama NEVER sources environments or injects toolchain vars; the
// child inherits this process's stdin and env untouched, and each output
// stream is the wrapper's own stream when that stream is a terminal (the
// command keeps its colour: openspec fix-run-wrapper-terminal-and-status,
// R1) or a pipe through the failure capture's tail tee otherwise.
//
// Exit code contract: testo exits with the wrapped command's exit code
// (128+signal when the command was killed by one). If the upload/finish
// flow itself fails after the command ran, testo exits 1 with the error.
// SIGINT/SIGTERM: forwarded to the child (it decides how to stop), then a
// --grace window (default 10s) before SIGKILL; the flushed finish
// preserves the exit code; a second Ctrl-C aborts the graceful wait
// immediately.
//
// Exit code + duration land on the testrun as environment.properties keys
// `ci.exit_code` / `ci.duration_ms` (standard Allure testrun properties —
// filterable like any testrun property) and as the finish body's executor
// context.
package commands

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/config/cfgfile"
	"github.com/burgdev/testorama/internal/model"
)

func Run(args []string) error {
	fs := pflag.NewFlagSet("testo run", pflag.ContinueOnError)
	apiURL := fs.StringP("api-url", "a", os.Getenv("TESTORAMA_API_URL"), "server base URL (env TESTORAMA_API_URL, [cli] api_url)")
	project := fs.StringP("project", "p", os.Getenv("TESTORAMA_PROJECT"),
		"project id (env TESTORAMA_PROJECT, [cli] project, else discovered: git repo name, cwd basename)")
	testRunRef := fs.StringP("testrun-ref", "R", os.Getenv("TESTORAMA_TESTRUN_REF"),
		"test run external ref (env TESTORAMA_TESTRUN_REF; default run-<timestamp>; {KEY} refs expand from [cli] env_file)")
	resultsDir := fs.StringP("results-dir", "d", "",
		"directory the watcher uploads while the command runs (default: autodiscovery — the directory receiving fresh *-result.json / *-container.json / *-attachment.* files below the [cli] discovery_root, default cwd; -d . pins the cwd itself)")
	title := fs.StringP("title", "t", "", "test run title (default: the ref; {KEY} refs expand from [cli] env_file)")
	apiKey := fs.StringP("api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	live := fs.Bool("live", true, "upload batches while the command runs (default on; off = one tail batch at the end)")
	format := fs.String("format", "text", "progress output: text | json (machine-readable, one object per line)")
	debounce := fs.Duration("debounce", 500*time.Millisecond, "quiet window before a batch flushes")
	settle := fs.Duration("settle", 300*time.Millisecond, "per-file stability window (half-written tolerance)")
	batchFiles := fs.Int("batch-files", 50, "max files per upload batch — the CEILING of the adaptive live size (starts at 50, doubles while the server answers within two seconds up to this value, halves on a 429 storage-slow; at the default the size stays 50)")
	batchWait := fs.Duration("batch-wait", 2*time.Second, "max age of the oldest pending file before a flush")
	heartbeat := fs.Duration("heartbeat", 60*time.Second, "heartbeat interval while the command runs")
	poll := fs.Duration("poll", 2*time.Second, "polling fallback interval (network mounts)")
	timeout := fs.Duration("timeout", 60*time.Second, "per-request HTTP timeout")
	grace := fs.Duration("grace", 10*time.Second,
		"window after a forwarded signal before the command is SIGKILLed (the tail flush + finish have their own 2min budget)")
	tusThreshold := fs.String("tus-threshold", FirstNonEmpty(os.Getenv("TESTORAMA_TUS_THRESHOLD"), tusDefaultThreshold),
		"files above this size upload via resumable tus instead of the batch POST (e.g. 10MB; 0 = never, env TESTORAMA_TUS_THRESHOLD)")
	space := fs.String("space", os.Getenv("TESTORAMA_SPACE"),
		"space (slug, id, or \"general\") a NEW project mints into on first push (env TESTORAMA_SPACE; existing projects keep their space)")
	// The upload status while the command runs (openspec
	// fix-run-wrapper-terminal-and-status, design D2): the grammar watch
	// and upload carry, with run's own law — the footer on an interactive
	// terminal, nothing elsewhere; on forces past the CI check alone.
	progressMode := fs.String("progress", FirstNonEmpty(os.Getenv("TESTORAMA_PROGRESS"), cli.ProgressAuto),
		"upload status while the command runs: auto (a fixed footer row on an interactive terminal, not CI — pipes, files and CI print nothing while it runs), on (the footer even under CI), off (nothing while it runs; the start lines, the summary and the exit contract stay; env TESTORAMA_PROGRESS)")
	// The global grammar owns verbosity (add-cli-verbosity): -q/-v[vv]/
	// --log-level, inherited from the root and also accepted here; the
	// run command's legacy --verbose IS the global -v (one grammar, no
	// per-command escape hatch). TESTORAMA_VERBOSE rides the env layer.
	RegisterVerbosityFlags(fs)
	// The `--` terminator is the child-argv contract: everything after it
	// is opaque. ReorderPositionals preserves the token (pflag stops flag
	// parsing at it); additionally disabling interspersed parsing once a
	// terminator is seen is the belt+suspenders guarantee — no flag after
	// the first positional can ever be parsed as ours.
	for _, a := range args {
		if a == "--" {
			fs.SetInterspersed(false)
			break
		}
	}
	args = ReorderPositionals(fs, args) // `testo run -- cmd` stays intact; flags may precede --
	fs.Usage = SubUsage(fs, "testorama run [--testrun-ref REF] [--results-dir DIR] [--title T] [flags] -- <command...>",
		"testorama run --testrun-ref ci#42 -- uv run pytest",
		"testorama run -a http://testorama:8080 -- npm test    # project + results dir discovered",
		"testorama run --results-dir allure-results -- npm test",
		"testorama run --testrun-ref nightly#7 --format json -- bash run-suite.sh")
	if WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return UsageError{err}
	}
	cmdArgs := fs.Args()
	if len(cmdArgs) == 0 {
		return UsageErr("testo run: no command after -- (e.g. testorama run -- pytest)")
	}
	if *format != "text" && *format != "json" {
		return UsageErr("testo run: unknown --format %q (text|json)", *format)
	}
	if *batchFiles < 1 || *debounce <= 0 || *settle <= 0 || *poll <= 0 {
		return UsageErr("testo run: debounce/settle/poll must be positive and batch-files ≥ 1")
	}
	if *grace <= 0 {
		return UsageErr("testo run: --grace must be positive (e.g. 10s)")
	}
	tusLimit, terr := tusThresholdFromFlag(*tusThreshold)
	if terr != nil {
		return UsageErr("testo run: %v", terr)
	}
	pmode, perr := cli.ParseProgressMode(*progressMode)
	if perr != nil {
		return UsageErr("testo run: --progress: %v", perr)
	}

	// --- client settings, project + URL autodiscovery (add-run-autodiscovery)
	//
	// [cli] in the discovered testorama.toml (either spelling) is the
	// team-shared baseline; flags (whose defaults already carry the env
	// fallbacks) always win. The child never waits on any of this.
	level := ResolveVerbosity()
	pg := &progress{format: *format, w: os.Stdout, tw: os.Stderr, level: level, prefix: progName + " run"}
	warnf := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, progName+" run: "+format+"\n", a...)
	}
	cs, err := cfgfile.LoadClientSettings()
	if err != nil {
		return fmt.Errorf("testo run: %w", err)
	}
	for _, w := range cs.Warnings {
		fmt.Fprintf(os.Stderr, "testorama: %s\n", w)
	}
	resolvedURL, err := resolveClientAPIURL(*apiURL, cs)
	if err != nil {
		return UsageErr("testo run: %v", err)
	}
	proj, projSource, err := resolveProjectID(*project, cs, true)
	if err != nil {
		return fmt.Errorf("testo run: %w", err)
	}
	// The [cli] env file (volume-watcher parity): KEY=VALUE lines ride the
	// testrun as properties and expand {KEY} refs in the ref/title
	// templates. A missing file warns and degrades (literal placeholders).
	envProps, _ := loadClientEnvProps(cs, warnf)
	if len(cs.Warnings) == 0 && cs.EnvFile != "" && envProps != nil {
		pg.event("envfile", "file", cs.EnvFile, "keys", len(envProps))
	}
	expand := func(s string) string {
		if s == "" || envProps == nil {
			return s
		}
		out, missing := expandEnvTemplate(s, envProps)
		for _, k := range missing {
			warnf("env file %s has no value for {%s} — keeping the literal placeholder in %q", cs.EnvFile, k, s)
		}
		return out
	}
	ref := expand(*testRunRef)
	if ref == "" {
		ref = "run-" + time.Now().UTC().Format("20060102-150405")
	}
	resolvedTitle := expand(*title)

	// Results dir: pinned (-d, including -d .) or autodiscovery.
	autodiscover := *resultsDir == ""
	var root string
	var discRoot string
	if !autodiscover {
		root, err = filepath.Abs(*resultsDir)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(root, 0o755); err != nil { //nolint:gosec // G301: the user's own results directory (-d), created for the wrapped test command to write and for the user's tools to read (a CI artifact collector may be another principal): 0755 is the user's mkdir default, not the service's own directory (fix-lint-gosec, R-LG-3)
			return fmt.Errorf("testo run: results dir: %w", err)
		}
	} else {
		discRoot, err = resolveDiscoveryRoot(cs)
		if err != nil {
			return err
		}
	}

	ui := cli.NewNarrated(os.Stdout, os.Stderr, level)
	if *format == "text" {
		ui.Header(progName+" run", strings.Join(cmdArgs, " "))
		if autodiscover {
			ui.Meta("discovering results dir under %s → %s (project %s, ref %s)", discRoot, resolvedURL, proj, ref)
		} else {
			ui.Meta("watching %s → %s (project %s, ref %s)", root, resolvedURL, proj, ref)
		}
	}
	pg.event("project", "project", proj, "source", projSource)
	// API key precedence (add-cli-login): flag > env > [cli] > the
	// stored login — and a stored token only rides to its own server.
	key, keyNote := StoredAPIKey(resolvedURL, *apiKey)
	if keyNote != "" {
		warnf("%s", keyNote)
	}
	cl := newClient(resolvedURL, key, *timeout)

	// The runner owns signals: forward to the child, then flush + finish
	// preserving the exit code (the embedded agent never finishes itself).
	sigCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	a := &agent{
		cl: cl, project: proj, ref: ref, root: root,
		title: FirstNonEmpty(resolvedTitle, ref), pg: pg, embedded: true,
		debounce: *debounce, settle: *settle, batchFiles: *batchFiles, liveSize: initialLiveSize(*batchFiles),
		batchWait: *batchWait, heartbeat: *heartbeat, poll: *poll,
		tusThreshold: tusLimit, space: strings.TrimSpace(*space),
		uploaded: map[string]string{}, last: map[string]fileSig{},
		changed: map[string]time.Time{}, pendingSet: map[string]bool{},
	}
	// Text mode's default narration is the status lane (runstatus.go):
	// a fixed footer row on an interactive terminal, nothing while the
	// command runs elsewhere; -v and up keep today's per-batch lines,
	// quiet drops the status with the start lines, and json never sets
	// it (the machine lane is byte-stable). end() is the error-path
	// broom: on every return path it lifts the footer and prints the
	// held lines before any error line; on the happy path the finish
	// event already settled the lane and end() no-ops (os.Exit at the
	// tail skips defers).
	if *format == "text" && level == cli.LevelInfo {
		pg.status = newUploadStatus(os.Stderr, progName+" run", func() (seen, uploaded int) {
			return len(a.last), len(a.uploaded)
		})
		pg.status.resolve(pmode)
		defer pg.status.end()
	}
	prepCtx, prepCancel := context.WithTimeout(sigCtx, 60*time.Second)
	err = a.prepare(prepCtx)
	prepCancel()
	if err != nil {
		// A signal during testrun creation used to surface as a bare
		// "context canceled" — say what actually happened (exit 1: no
		// command ever ran, so there is no child code to propagate).
		if sigCtx.Err() != nil {
			pg.event("signal", "message", "interrupted during testrun creation; nothing was uploaded")
			return errors.New("testo run: interrupted during testrun creation")
		}
		return fmt.Errorf("testo run: %w", err)
	}
	defer a.closeWatch()

	watchCtx, stopWatch := context.WithCancel(context.Background())
	watchErr := make(chan error, 1)
	watching := false
	if !autodiscover {
		// Pinned dir: the watcher knows its root up front. Env-file
		// properties land now so the very first batch carries them.
		if len(envProps) > 0 {
			if merr := mergeEnvProperties(root, envProps); merr != nil {
				pg.event("warn", "message", "env file properties: "+merr.Error())
			}
		}
		a.startWatching()
		if *live {
			go func() { watchErr <- a.loop(watchCtx) }()
			watching = true
		}
	}

	// --- run the opaque command -------------------------------------------
	started := time.Now()
	var disc *resultsDiscovery
	var latchCh <-chan string // nil (never ready) in pinned mode
	if autodiscover {
		disc = startResultsDiscovery(discRoot, started, pg)
		latchCh = disc.latchCh
	}
	// latch wires the discovered dir into the agent: the dir becomes the
	// watched root (the scanner covers files that landed pre-latch),
	// env-file properties land, and the live loop starts when there is a
	// run left to watch (a post-exit latch goes straight to the tail
	// flush instead).
	latch := func(dir string, live bool) {
		a.root = dir
		if len(envProps) > 0 {
			if merr := mergeEnvProperties(dir, envProps); merr != nil {
				pg.event("warn", "message", "env file properties: "+merr.Error())
			}
		}
		a.startWatching()
		if live {
			go func() { watchErr <- a.loop(watchCtx) }()
			watching = true
		}
	}
	child := exec.Command(cmdArgs[0], cmdArgs[1:]...) //nolint:gosec,noctx // opaque by design: the user's own command line; the runner ends the child through its own signal path (R-LC-4)
	// Each output stream by its own parent (fix-run-wrapper-terminal-and-
	// status, R1): the parent's stream itself when it is a terminal (the
	// command sees the terminal and keeps its colour; no tail is kept);
	// else the failure capture's tail tee (add-run-artifacts) over a
	// pipe, byte for byte as before, keeping the last runCaptureTail
	// bytes per stream for the failed run's globals.
	var outTail, errTail *tailWriter
	child.Stdin = os.Stdin
	child.Stdout, outTail = wireStream(os.Stdout)
	child.Stderr, errTail = wireStream(os.Stderr)
	child.Env = os.Environ() // never sourced, never rewritten
	if pg.status != nil {
		// The footer (where the mode says so) arms BEFORE the child's
		// first byte, so the command's output opens inside the region.
		pg.status.arm()
	}
	if err := child.Start(); err != nil {
		stopWatch()
		return fmt.Errorf("testo run: start %q: %w", cmdArgs[0], err)
	}
	if pg.status != nil {
		pg.status.started()
	}
	waitCh := make(chan error, 1)
	go func() { waitCh <- child.Wait() }()

	var waitErr error
	killed := false
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

waitLoop:
	for {
		select {
		case waitErr = <-waitCh:
			break waitLoop
		case dir := <-latchCh:
			// Discovery latched mid-run: wire the dir in and go live. A
			// repeat delivery is impossible (the walker latches once).
			latch(dir, *live)
		case sig := <-sigCh:
			// First signal: forward, start the grace clock. Second: kill.
			pg.event("signal", "message", "forwarding "+sig.String()+" to the command; flushing on exit")
			if killed {
				_ = child.Process.Kill()
				continue
			}
			killed = true
			_ = child.Process.Signal(sig)
			go func() {
				<-time.After(*grace)
				_ = child.Process.Kill()
			}()
		}
	}
	if pg.status != nil {
		pg.status.exited()
	}
	if disc != nil {
		// Post-exit latching window: adapters that flush the whole results
		// dir when the process exits (or scripts that copy results after
		// the suite) still latch — bounded by the remaining walk budget
		// and discoveryPostExit, whichever is smaller.
		if a.root == "" {
			window := discoveryPostExit
			if remain := discoveryBudget - time.Since(started); remain < window {
				window = remain
			}
			if window > 0 {
				select {
				case dir := <-latchCh:
					latch(dir, false) // the child is gone: straight to the tail flush
				case <-time.After(window):
				}
			}
		}
		disc.stop()
		if a.root == "" {
			// Nothing latched, no -d: fail naming the stale candidates — an
			// actionable error, never a silent empty run.
			stopWatch()
			return disc.failureMessage()
		}
	}
	stopWatch()
	if watching {
		// the embedded loop returns WITHOUT finishing (embedded mode);
		// waiting here also prevents any race between the loop's last
		// flush cycle and drainAll on the runner goroutine.
		if werr := <-watchErr; werr != nil {
			pg.event("warn", "message", "watch loop stopped with: "+werr.Error())
		}
	}

	exitCode, signaled, sigNum := exitCodeOf(child, waitErr)
	duration := time.Since(started).Truncate(time.Millisecond)

	// Record exit_code + duration ON the testrun: environment.properties is
	// the standard Allure mechanism and makes both keys filterable testrun
	// properties (ci.exit_code==0); unknown finish-executor keys are not
	// persisted server-side, so the file is the carrier. The [cli] env-file
	// properties re-merge here too: an adapter that REWRITES
	// environment.properties at exit (the dogfood adapter does) must not
	// be able to drop them.
	finalProps := map[string]string{}
	for k, v := range envProps {
		finalProps[k] = v
	}
	finalProps["ci.exit_code"] = strconv.Itoa(exitCode)
	finalProps["ci.duration_ms"] = strconv.FormatInt(duration.Milliseconds(), 10)
	if err := mergeEnvProperties(a.root, finalProps); err != nil {
		pg.event("warn", "message", "recording exit code properties failed: "+err.Error())
	}

	// Flush + finish on a fresh context: everything pending (including the
	// just-written properties file) uploads before the finish lands.
	finCtx, finCancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer finCancel()
	// The command's last writes (and our environment.properties) can be
	// younger than the settle window — age them past it so drainAll sees
	// them as pending instead of exiting on an empty queue.
	a.scan()
	time.Sleep(a.settle + 100*time.Millisecond)
	a.scan()
	if err := a.drainAll(finCtx); err != nil {
		return err
	}
	if !*live && !a.gaveUpSlow {
		// --live=false: nothing watched during the run — one settled batch
		// of the whole dir now (scan/settle/scan, then drainAll again).
		a.scan()
		time.Sleep(a.settle + a.debounce)
		a.scan()
		if err := a.drainAll(finCtx); err != nil {
			return err
		}
	}
	exec := executorFromEnv()
	exec["name"] = "testorama-run"
	exec["type"] = "testorama-run"
	hint := "passed"
	if exitCode != 0 {
		hint = "failed"
	}
	// Auto-capture on failure (add-run-artifacts): the exit code becomes a
	// global error and the captured output tails become the run's
	// stdout/stderr globals — the crash context a suite loses when it dies
	// before writing any result. Best-effort: the finish must land even
	// when the artifact lane is down (warn + continue).
	if exitCode != 0 {
		captureRunFailure(finCtx, cl, proj, a.pg, exitCode, signaled, sigNum, outTail, errTail)
	}
	if err := a.finishWith(finCtx, exec, hint); err != nil {
		// A drain that gave up on a slow storage already said what stays
		// unsent; a batch of it left in the journal is a warning, not this
		// command's exit: the wrapped command's code stands.
		var queued queuedOfflineError
		if !a.gaveUpSlow || !errors.As(err, &queued) {
			return fmt.Errorf("testo run: finish: %w", err)
		}
		pg.event("warn", "message", queued.Error())
	}
	pg.event("exit", "exitCode", exitCode, "signaled", signaled, "signal", sigNum,
		"durationMs", duration.Milliseconds())
	if *format == "text" {
		// The exit contract line: prints at EVERY level (quiet keeps it —
		// it is the contract), on stderr so the child's stdout stays clean.
		ui.Contract("exit code %s after %s", ui.Bold(strconv.Itoa(exitCode)), duration)
	}
	if exitCode != 0 {
		// The command's own code propagates: CI gates on the suite, not on
		// us. os.Exit skips defers — everything above has completed.
		os.Exit(exitCode)
	}
	return nil
}

// exitCodeOf extracts the child's exit code; killed children map to
// 128+signal (shell convention).
func exitCodeOf(cmd *exec.Cmd, waitErr error) (code int, signaled bool, sigNum int) {
	if waitErr != nil {
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				return 128 + int(ws.Signal()), true, int(ws.Signal())
			}
			return ee.ExitCode(), false, 0
		}
		return 1, false, 0
	}
	return 0, false, 0
}

// mergeEnvProperties merges key=value lines into <dir>/environment.properties
// (created when absent), replacing existing values for known keys. The file
// is the Allure-standard carrier for testrun properties, so the values ride
// through the watcher's normal batching — no side channel needed.
func mergeEnvProperties(dir string, kv map[string]string) error {
	path := filepath.Join(dir, "environment.properties")
	var lines []string
	if data, err := os.ReadFile(path); err == nil { //nolint:gosec // G304: the user's own results dir (dir) under a constant file name, the Allure environment.properties (fix-lint-gosec, R-LG-4)
		for _, l := range strings.Split(string(data), "\n") {
			l = strings.TrimSpace(l)
			if l == "" {
				continue
			}
			key := l
			if i := strings.Index(l, "="); i > 0 {
				key = l[:i]
			}
			if _, ours := kv[key]; !ours {
				lines = append(lines, l)
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// deterministic order
	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		lines = append(lines, k+"="+kv[k])
	}
	tmp := path + ".testo.tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil { //nolint:gosec // G306: the user's results tree's own Allure environment.properties, read by the user's tools and whoever collects the results (the same reader as the results dir itself; the tmp file is renamed over it); G703: the user's own results dir under that constant name (fix-lint-gosec, R-LG-3, R-LG-4)
		return err
	}
	return os.Rename(tmp, path)
}

// passthrough helper for tests: build the testruns path with proper
// escaping (kept next to run because the query family reuses it).
func ProjectTestRunsPath(project string, query url.Values) string {
	path := "/api/v1/projects/" + url.PathEscape(project) + "/testruns"
	if enc := query.Encode(); enc != "" {
		path += "?" + enc
	}
	return path
}

// --- failure capture (add-run-artifacts) ---------------------------------
//
// `testo run` auto-captures the wrapped command's exit code + output
// tail on failure: the exit code becomes a global error row and the
// stdout/stderr tails become the run's stdout/stderr globals (allure3's
// process-error plane — the crash context a suite loses when it dies
// before writing any result).

// runCaptureTail is the per-stream capture ring (the diagnostic END of a
// log is the useful end; the server caps inline bodies at 1 MiB anyway).
const runCaptureTail = 128 << 10

// tailWriter tees writes to the underlying sink while retaining the
// last cap bytes (a plain byte ring — the child's stdio stays
// byte-identical through the passthrough).
type tailWriter struct {
	w   io.Writer
	buf []byte // cap-sized ring: the retained tail
	n   int    // bytes written total (for emptiness checks)
}

func newTailWriter(w io.Writer, cap int) *tailWriter {
	return &tailWriter{w: w, buf: make([]byte, 0, cap)}
}

func (t *tailWriter) Write(p []byte) (int, error) {
	t.n += len(p)
	keep := t.buf
	keep = append(keep, p...)
	if len(keep) > cap(t.buf) {
		keep = keep[len(keep)-cap(t.buf):]
	}
	// copy (append may alias): store the tail
	t.buf = append(t.buf[:0], keep...)
	return t.w.Write(p)
}

// tail returns the retained bytes (nil when nothing was written, and
// for a nil ring: a stream wired to the terminal itself keeps none).
func (t *tailWriter) tail() []byte {
	if t == nil || t.n == 0 {
		return nil
	}
	out := make([]byte, len(t.buf))
	copy(out, t.buf)
	return out
}

// wireStream hands the wrapped command one output stream
// (fix-run-wrapper-terminal-and-status, design D1): the parent's own
// stream when it is a terminal — cliTTY AND a terminal ioctl answered;
// /dev/null is a character device but answers neither, so a redirect to
// it keeps the tee and its tail, as a file does — else a tail ring over
// a pipe (os/exec gives any non-*os.File writer a pipe), teed to the
// parent's stream byte for byte. A directly wired stream keeps no tail
// (the ring is nil): captureRunFailure posts no global for it.
func wireStream(parent *os.File) (io.Writer, *tailWriter) {
	if _, _, ok := cli.TerminalSize(parent); ok && cliTTY(parent) {
		return parent, nil
	}
	tw := newTailWriter(parent, runCaptureTail)
	return tw, tw
}

// captureRunFailure registers the failed command's globals on the run:
// the exit-code error (signal context included) plus the output tail of
// every stream that flows through the wrapper (a nil ring — a stream
// that is the terminal itself — contributes none). Best-effort — the
// finish must land even when this lane is down.
func captureRunFailure(ctx context.Context, cl *client, project string, pg *progress,
	exitCode int, signaled bool, sigNum int, outTail, errTail *tailWriter) {
	msg := fmt.Sprintf("command exited with code %d", exitCode)
	if signaled {
		msg = fmt.Sprintf("command killed by signal %d (exit code %d)", sigNum, exitCode)
	}
	inputs := []model.RunArtifactInput{{Kind: model.RunArtifactError, Message: msg}}
	if b := outTail.tail(); len(b) > 0 {
		inputs = append(inputs, model.RunArtifactInput{Kind: model.RunArtifactStdout, Content: string(b)})
	}
	if b := errTail.tail(); len(b) > 0 {
		inputs = append(inputs, model.RunArtifactInput{Kind: model.RunArtifactStderr, Content: string(b)})
	}
	if err := postRunGlobals(ctx, cl, project, pg.testRunID, inputs); err != nil {
		pg.event("warn", "message", "failure capture (run globals) failed: "+err.Error())
		return
	}
	pg.event("globals", "message", "captured exit code + output tail as run-level globals",
		"artifacts", len(inputs), "testrunId", pg.testRunID)
}
