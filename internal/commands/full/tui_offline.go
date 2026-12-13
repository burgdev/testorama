// tui_offline.go — `testorama tui PATH` (openspec add-offline-report
// task 4): the fastest local loop — run tests, open the results dir,
// browse. The local directory ingests into a scratch workspace
// (os.MkdirTemp: SQLite + blobs), an ephemeral loopback server serves
// the same API the deployed server would, and the SAME TUI renders it.
// On exit — quit, crash, SIGINT, SIGTERM — the scratch dir is removed;
// a crash that somehow survives is swept on the next boot.
package full

import (
	"fmt"
	"os"
	"time"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/offline"
	"github.com/burgdev/testorama/internal/tui"
)

// tuiRun carries the connection-shaped flags the offline TUI keeps
// (theme/limit/timeout apply to the rendering, not the transport).
type tuiRun struct {
	timeout       time.Duration
	theme         string
	limit         int
	formatID      string
	maxAttachment string
}

// tuiOffline boots the scratch workspace + ephemeral server and runs
// the TUI against it. Cleanup is triple-guarded: the offlineGuard
// (armed BEFORE Boot — a signal during the 16k ingest cancels Boot,
// which self-closes its scratch; review fix B1), the deferred runCleanup
// (normal return), and the boot sweep on the next run (SIGKILL).
func tuiOffline(src string, run tuiRun) error {
	attBytes, err := parseHumanBytes(run.maxAttachment)
	if err != nil {
		return fmt.Errorf("tui: --max-attachment: %w", err)
	}

	// REVIEW FIX B1: the guard is armed BEFORE Boot — Ctrl-C during the
	// ingest (tens of seconds at 16k) cancels Boot's context, Boot
	// self-closes the scratch, and the guard runs cleanup + exit.
	guard := newOfflineGuard()

	step, endProgress := ingestProgress()
	scratch, err := offline.Boot(guard.ctx, src, offline.BootOptions{
		FormatID:           run.formatID,
		Progress:           step,
		MaxAttachmentBytes: attBytes,
	})
	endProgress()
	if err != nil {
		guard.stop() // disarm (normal error path — no signal fired)
		return err
	}

	// REVIEW FIX B3: the guard's sync.Once replaces the unsynchronized
	// cleaned/cleanup/stopSignals pattern — a signal landing during
	// normal exit is serialized (no data race, no double-close).
	guard.onCleanup(func() { _ = scratch.Close() })
	defer guard.runCleanup() // normal exit path
	defer guard.stop()       // disarm the signal handler (runs first, LIFO)

	ln, err := scratch.Listen(guard.ctx)
	if err != nil {
		return err
	}
	guard.onCleanup(func() { _ = ln.Close() }) // LIFO: closes before scratch

	ui := cli.New(os.Stderr)
	if ui.Styled() {
		fmt.Fprintf(os.Stderr, "testorama: %s %s %s\n",
			ui.Bold("offline — ingested"), ui.Accent(fmt.Sprintf("%d results", scratch.Counts.Total)),
			ui.Dim("(scratch data is removed on exit)"))
	} else {
		fmt.Fprintf(os.Stderr, "testorama: offline — ingested %d results (scratch data is removed on exit)\n",
			scratch.Counts.Total)
	}

	return tui.Run(tui.Config{
		Base:    ln.Base,
		Project: offline.ProjectID,
		Timeout: run.timeout,
		Theme:   run.theme,
		Limit:   run.limit,
	})
}
