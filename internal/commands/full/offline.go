// offline.go — shared helpers for the offline report commands (openspec
// add-offline-report tasks 4/4b): the ingest progress line, the signal
// cleanup law (the scratch dir dies on EVERY exit path), and the
// cross-platform browser opener.
package full

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/offline"
)

// ingestProgress renders the offline ingest's single progress line
// (files + bytes); sparse on a non-TTY so logs stay greppable. It stops
// (and clears the line) when the returned end func runs.
// pi-lens-ignore: unused
func ingestProgress() (step func(files int, bytes int64, current string), end func()) {
	ui := cli.New(os.Stderr)
	tty := false
	if st, err := os.Stderr.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
		tty = true
	}
	var last int
	start := time.Now()
	step = func(files int, bytes int64, current string) {
		if !tty {
			// sparse: every 2000th file keeps CI logs readable
			if files-last < 2000 {
				return
			}
			last = files
			fmt.Fprintf(os.Stderr, "testorama: reading… %d files (%s)\n",
				files, humanBytes(bytes))
			return
		}
		fmt.Fprintf(os.Stderr, "\r\033[2K%s %s",
			ui.Accent(fmt.Sprintf("%d files", files)),
			ui.Dim(humanBytes(bytes)+" · "+elapsedSince(start)))
	}
	end = func() {
		if tty {
			fmt.Fprint(os.Stderr, "\r\033[2K")
		}
	}
	return step, end
}

// pi-lens-ignore: unused
func elapsedSince(t time.Time) string {
	d := time.Since(t).Truncate(time.Second)
	if d < time.Minute {
		return d.String()
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// pi-lens-ignore: unused
func humanBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// offlineGuard owns the crash/close law for ONE offline invocation
// (review B1/B2): the signal channel is live from BEFORE the scratch
// workspace exists — a Ctrl-C during the 16k ingest (tens of seconds)
// cancels the boot context (Boot then self-closes its scratch) and the
// guard runs whatever cleanups are attached, so no window exists in
// which a signal can kill the process with the scratch dir intact.
//
// RAW signal channel, NOT signal.NotifyContext: NotifyContext's stop
// function CANCELS its context, and a cancelled ctx.Done plus a closed
// disarm channel are both ready — the select could pick the signal
// branch on a NORMAL exit and os.Exit mid-Close (found by the tmux
// smoke). Here the context is cancelled ONLY by a real signal; stop()
// merely disarms.
type offlineGuard struct {
	ctx    context.Context // cancelled by a signal, never by stop()
	cancel context.CancelFunc
	sig    chan os.Signal
	stopCh chan struct{}

	mu       sync.Mutex
	cleanups []func() // LIFO on run (listener before db, like defers)
	once     sync.Once

	signalled chan struct{} // closed on signal arrival
	exited    chan struct{} // closed when the exit hook ran
	exit      func()        // os.Exit(0) in production; stubbed in tests
}

// newOfflineGuard arms the signal handlers. Call BEFORE offline.Boot.
func newOfflineGuard() *offlineGuard {
	return newOfflineGuardWith(make(chan os.Signal, 1))
}

// newOfflineGuardWith is the test seam: an injectable signal channel.
func newOfflineGuardWith(sig chan os.Signal) *offlineGuard {
	g := &offlineGuard{
		sig:       sig,
		stopCh:    make(chan struct{}),
		signalled: make(chan struct{}),
		exited:    make(chan struct{}),
		exit:      func() { os.Exit(0) },
	}
	g.ctx, g.cancel = context.WithCancel(context.Background())
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		select {
		case s := <-sig:
			slog.Warn("signal — removing offline scratch data",
				"signal", s.String())
			close(g.signalled) // wake a serve-mode waiter first
			g.cancel()         // unblock Boot (it self-closes on error)
			g.runCleanup()
			g.exit()
			close(g.exited)
		case <-g.stopCh:
		}
	}()
	return g
}

// onCleanup registers one cleanup step; steps run LIFO (last
// registered first), mirroring defer order: the listener closes before
// the scratch workspace. Registration is safe before or after a
// signal — a signal already handled makes this a no-op.
func (g *offlineGuard) onCleanup(f func()) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cleanups = append(g.cleanups, f)
}

// runCleanup executes the registered cleanups exactly once, in LIFO
// order. Concurrent callers (signal goroutine + a normal-exit defer)
// are serialized by the once; the loser returns immediately — the
// winner's Close completes before any exit proceeds.
func (g *offlineGuard) runCleanup() {
	g.once.Do(func() {
		g.mu.Lock()
		steps := g.cleanups
		g.cleanups = nil
		g.mu.Unlock()
		for i := len(steps) - 1; i >= 0; i-- {
			steps[i]()
		}
	})
}

// stop disarms the handler on the NORMAL exit path (the caller's
// defers own cleanup then). It does NOT cancel the context — only a
// real signal ever does (the NotifyContext trap, review B2).
func (g *offlineGuard) stop() {
	signal.Stop(g.sig)
	close(g.stopCh)
}

// openBrowser opens url in the system browser (the --open flag): the
// platform opener detached from our process group so closing the
// terminal never kills the report tab.
//
// The opener runs on context.WithoutCancel(ctx): the browser outlives
// the command that opened it, and a cancel of that command (Ctrl-C on
// the report server) must not kill it (fix-lint-context, R-LC-4).
// pi-lens-ignore: unused
func openBrowser(ctx context.Context, url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(context.WithoutCancel(ctx), "rundll32", "url.dll,FileProtocolHandler", url) //nolint:gosec // G204: the argv carries this process's own URL, the offline report's loopback listener (scratch.Listen binds 127.0.0.1 and renders Base) joined with the run id; the opener is the platform constant, or xdg-open found by LookPath (fix-lint-gosec, R-LG-6)
	case "darwin":
		cmd = exec.CommandContext(context.WithoutCancel(ctx), "open", url) //nolint:gosec // G204: the argv carries this process's own URL, the offline report's loopback listener (scratch.Listen binds 127.0.0.1 and renders Base) joined with the run id; the opener is the platform constant, or xdg-open found by LookPath (fix-lint-gosec, R-LG-6)
	default:
		path, err := exec.LookPath("xdg-open")
		if err != nil {
			return fmt.Errorf("no browser opener found (install xdg-open or open %s manually)", url)
		}
		cmd = exec.CommandContext(context.WithoutCancel(ctx), path, url) //nolint:gosec // G204: the argv carries this process's own URL, the offline report's loopback listener (scratch.Listen binds 127.0.0.1 and renders Base) joined with the run id; the opener is the platform constant, or xdg-open found by LookPath (fix-lint-gosec, R-LG-6)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Reap the child off the command's path, never blocking it, as
	// openReportURL does: without a Wait it stays a zombie for the
	// report server's lifetime. (No context watcher is armed here:
	// a WithoutCancel context has no Done channel.)
	go func() { _ = cmd.Wait() }()
	return nil
}

// reportRunURL is the SPA deep link for one ingested offline run.
// pi-lens-ignore: unused
func reportRunURL(base, testRun string) string {
	return base + "/projects/" + offline.ProjectID + "/testruns/" + testRun
}
