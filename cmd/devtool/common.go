// Command devtool is THE one dev entry (openspec change: add-devtool):
// `just dev <anything>` / `just devtool <anything>` land here. Phase 1
// delegates to the justfile recipes (just stays the engine) with proper
// pflag parameters and structured output; the examples command (series/
// runs loops, per-run links) is NATIVE Go from day one. Phase 2 adds an
// MCP frontend over the same core.
//
// The vocabulary law applies: testrun/testcase everywhere, never
// "launch".
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/pflag"
)

// commonOpts are the flags every devtool command accepts (the design's
// common flag set, POSIX long + short via pflag — the EXISTING dep, not
// stdlib flag: the owner's ruling 2026-11-22).
type commonOpts struct {
	Quiet    bool // -q, --quiet: tails only
	JSON     bool // --json: structured result
	DryRun   bool // -n, --dry-run: print the underlying command, run nothing
	Uncapped bool // --uncapped: no compile budget (cap.go): drop GOMAXPROCS and every -p from GOFLAGS
}

// addCommonFlags wires the common flags into a command's flag set.
func addCommonFlags(fs *pflag.FlagSet, opts *commonOpts) {
	fs.BoolVarP(&opts.Quiet, "quiet", "q", false, "tails only (suppress streaming output)")
	fs.BoolVar(&opts.JSON, "json", false, "structured result: {ok, duration, tail, links}")
	fs.BoolVarP(&opts.DryRun, "dry-run", "n", false, "print the underlying command, run nothing")
	fs.BoolVar(&opts.Uncapped, "uncapped", false, "no compile cap: drop GOMAXPROCS and every -p from GOFLAGS (the quiet window)")
}

// newFlagSet builds a command's flag set named after it.
func newFlagSet(cmd string) *pflag.FlagSet {
	fs := pflag.NewFlagSet(cmd, pflag.ContinueOnError)
	// Unknown flags are the user's typo, not a crash: pflag prints the
	// error; we surface it as a usage error (exit 2).
	fs.SortFlags = false
	return fs
}

// Result is the pinned --json shape for every command (exec/delegate
// tests pin it). Links are clickable report/testrun URLs (empty for
// plain delegates); Runs carries the native examples loop's per-run
// records.
type Result struct {
	OK         bool        `json:"ok"`
	Command    string      `json:"command"`
	ExitCode   int         `json:"exit_code"`
	DurationMS int64       `json:"duration_ms"`
	Tail       []string    `json:"tail"`
	Links      []string    `json:"links"`
	Runs       []RunRecord `json:"runs,omitempty"`
	Ref        string      `json:"ref,omitempty"`
	TestRunID  string      `json:"testrun_id,omitempty"`
	Title      string      `json:"title,omitempty"`
}

// RunRecord is one completed (or failed) run of the native examples
// loop. A failed run N keeps runs 1..N-1 records: they are already
// persisted (per-run resumability).
type RunRecord struct {
	Run       int    `json:"run"`
	Ref       string `json:"ref"`
	TestRunID string `json:"testrun_id,omitempty"`
	ReportURL string `json:"report_url,omitempty"`
	Files     int    `json:"files,omitempty"`
	Seed      int64  `json:"seed"`
	OK        bool   `json:"ok"`
	Error     string `json:"error,omitempty"`
}

// runState is one line of .demo/dev-examples.jsonl — the append-only
// record of every completed native examples run (the `dev report`
// offline source).
type runState struct {
	TS        string `json:"ts"`
	Shape     string `json:"shape"`
	Project   string `json:"project"`
	Series    string `json:"series,omitempty"`
	Run       int    `json:"run"`
	Ref       string `json:"ref"`
	TestRunID string `json:"testrun_id"`
	ReportURL string `json:"report_url"`
	Files     int    `json:"files,omitempty"`
	Seed      int64  `json:"seed"`
}

// emitJSON prints the structured result (machine-readable stdout: one
// object, newline-terminated). It is the ONLY thing on stdout when
// --json is set.
func emitJSON(res Result) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}

// durationMS rounds a wall duration to whole milliseconds.
func durationMS(d time.Duration) int64 { return d.Milliseconds() }

// --- error taxonomy (drives exit codes in main) --------------------------
//
// usageError → exit 2 (the operator typed something wrong; the command
// help was already printed). exitError carries a child's exit code
// verbatim (a failing `just check fast` exits with check's code).

type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func usageErrf(format string, a ...any) error {
	return &usageError{msg: fmt.Sprintf(format, a...)}
}

type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string {
	if e.err == nil {
		return fmt.Sprintf("exit code %d", e.code)
	}
	return e.err.Error()
}

func (e *exitError) Unwrap() error { return e.err }

// asExitCode maps a command error to the process exit code.
func asExitCode(err error) int {
	{
		var e *usageError
		var e1 *exitError
		switch {
		case err == nil:
			return 0
		case errors.As(err, &e):
			return 2
		case errors.As(err, &e1):
			if e1.code != 0 {
				return e1.code
			}
			return 1
		default:
			return 1
		}
	}
}

// ctxSignal builds the root context: SIGINT/SIGTERM cancel it, which
// kills the running child (the just recipe) through CommandContext.
func ctxSignal() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
