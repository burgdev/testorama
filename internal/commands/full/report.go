// report.go — `testorama report`: the OFFLINE web report (openspec
// add-offline-report task 4b/4c). `testorama report PATH` ingests a
// local allure-results directory (or an unpacked A2/A3 report tree)
// in-process and serves the embedded SPA + the full API behind an
// ephemeral 127.0.0.1 listener with a kernel-picked port — allure-serve
// parity, with OUR viewer; the composed report stays server-driven by
// design (RSQL filters, per-result lazy detail, live SSE).
//
// `--export DIR` writes the static awesome export instead: the
// synthesized A2 data files + the vendored shell dist, hostable on any
// static server or CI artifact (file:// is NOT supported — same
// limitation as `allure generate`, which needs a static host).
//
// The scratch law: the SQLite file + blobs live in one os.MkdirTemp dir
// that is removed on every exit path (interrupt included) and swept on
// the next boot if a crash left it behind.
package full

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/offline"
	"github.com/burgdev/testorama/internal/units"
	"github.com/burgdev/testorama/web"
)

// Report is the runner for `testorama report`.
func Report(args []string) error {
	fs := pflag.NewFlagSet("report", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	export := fs.String("export", "",
		"write a static awesome report into DIR and exit (allure-generate parity; the A2 data model only; serve the folder over HTTP — file:// is not supported)")
	open := fs.Bool("open", false, "open the report in the default browser once it is served")
	importFormat := fs.String("import-format", os.Getenv("TESTORAMA_IMPORT_FORMAT"),
		"force the import format (allure-results | junit | allure2-report | allure3-report), bypassing sniffing (env TESTORAMA_IMPORT_FORMAT)")
	maxAttachment := fs.String("max-attachment", os.Getenv("TESTORAMA_IMPORT_MAX_ATTACHMENT"),
		"attachment size cap in human units (b/kb/mb/gb; a bare number = MB). Oversized attachments skip + record, never fatal (env TESTORAMA_IMPORT_MAX_ATTACHMENT)")
	fs.Usage = commands.SubUsage(fs, "testorama report PATH [flags]",
		"testorama report ./allure-results --open",
		"testorama report ./allure-results --export site/",
		"testorama report unpacked-report/ --import-format allure2-report")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("report: exactly one PATH (a results or report directory) is required")
	}
	src := fs.Arg(0)
	attBytes, err := parseHumanBytes(*maxAttachment)
	if err != nil {
		return commands.UsageErr("report: --max-attachment: %v", err)
	}
	// The serve mode IS the web viewer: a headless build (no embedded
	// dist) answers the honest error pointing at the full install — the
	// export mode stays available everywhere (the vendored awesome shell
	// is always embedded).
	if *export == "" && !web.Built() {
		return fmt.Errorf("report: this binary carries no web UI (headless build) — " +
			"serve mode needs the full testorama install, or use --export DIR for the static awesome report")
	}

	// REVIEW FIX B1: the guard is armed BEFORE Boot — Ctrl-C during
	// the ingest cancels Boot's ctx (Boot self-closes).
	guard := newOfflineGuard()

	step, endProgress := ingestProgress()
	scratch, err := offline.Boot(guard.ctx, src, offline.BootOptions{
		FormatID:           *importFormat,
		Progress:           step,
		MaxAttachmentBytes: attBytes,
	})
	endProgress()
	if err != nil {
		guard.stop()
		return err
	}
	guard.onCleanup(func() { _ = scratch.Close() })
	defer guard.runCleanup()
	defer guard.stop()

	ui := cli.New(os.Stderr)

	// Static export lane: synthesize + write + exit (no listener).
	if *export != "" {
		if err := scratch.Export(context.Background(), *export); err != nil {
			return err
		}
		if ui.Styled() {
			fmt.Fprintf(os.Stderr, "testorama: %s %s %s\n",
				ui.Bold("static report exported to"), ui.Accent(*export),
				ui.Dim(fmt.Sprintf("(%d results · serve over HTTP — file:// is not supported)", scratch.Counts.Total)))
		} else {
			fmt.Fprintf(os.Stderr, "testorama: static report exported to %s (%d results · serve over HTTP — file:// is not supported)\n",
				*export, scratch.Counts.Total)
		}
		return nil
	}

	// Serve lane: ephemeral loopback listener, the honest URL, block.
	ln, err := scratch.Listen(guard.ctx)
	if err != nil {
		return err
	}
	guard.onCleanup(func() { _ = ln.Close() }) // LIFO: closes before scratch
	url := reportRunURL(ln.Base, scratch.TestRun)
	if ui.Styled() {
		fmt.Fprintf(os.Stderr, "testorama: %s %s %s\n",
			ui.Bold("offline report served on"), ui.Accent(url),
			ui.Dim(fmt.Sprintf("(%d results · Ctrl-C stops and removes the scratch data)", scratch.Counts.Total)))
	} else {
		fmt.Fprintf(os.Stderr, "testorama: offline report served on %s (%d results · Ctrl-C stops and removes the scratch data)\n",
			url, scratch.Counts.Total)
	}
	if *open {
		if oerr := openBrowser(guard.ctx, url); oerr != nil {
			fmt.Fprintf(os.Stderr, "testorama: report: %v\n", oerr)
		}
	}

	// REVIEW FIX B2: block on the guard's RAW channel (never
	// NotifyContext — its stop() cancels the ctx, the second-Ctrl-C
	// hole the review found). The guard's goroutine runs cleanup +
	// exit on signal; stop() as the LAST defer runs FIRST on normal
	// return, disarming before any cleanup.
	<-guard.signalled
	fmt.Fprintln(os.Stderr, "testorama: stopping — removing scratch data")
	return nil
}

// parseHumanBytes parses the attachment-cap flag (delegates to units,
// the same grammar the upload lane uses; 0/"" = no gate).
func parseHumanBytes(v string) (int64, error) {
	if v == "" {
		return 0, nil
	}
	return units.ParseBytes(v)
}
