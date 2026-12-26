// exec.go — the RecipeRunner core: exec a command (a just recipe, a
// generator, the watcher binary) in the foreground of this process with
// streaming output, the exit code, and the wall duration.
//
// Streaming modes (the design's TTY passthrough law):
//
//	--json               capture only (stdout stays machine-readable:
//	                     one Result object at the end)
//	--quiet              capture only; the caller prints the tail
//	stdout is a TTY      direct fd passthrough — the child sees the
//	                     terminal, colors alive, zero capture
//	otherwise (a pipe)   tee: stream through AND capture the tail
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// tailLines is the number of trailing output lines kept for --json /
// --quiet results.
const tailLines = 20

// execOpts tunes one runStream call.
type execOpts struct {
	// Quiet/JSON: capture instead of stream (see runStream).
	Quiet bool
	JSON  bool
	// Dir is the working directory ("" = inherit).
	Dir string
	// Env appends to os.Environ() (e.g. GOOS=windows for cross builds);
	// the last entry of a name is the one os/exec keeps.
	Env []string
	// UnsetEnv removes names from the inherited environment before Env
	// appends (os/exec has no removal form): the compile budget's
	// --uncapped drops GOMAXPROCS with it, the caller's export included.
	UnsetEnv []string
	// StdoutFile, when set, receives the child's raw stdout (the upload
	// JSONL) INSTEAD of any terminal/capture routing for stdout. Stderr
	// still follows the streaming mode. Used by the native examples
	// upload step.
	StdoutFile string
}

// execResult is one finished child.
type execResult struct {
	ExitCode int
	Duration time.Duration
	Tail     []string // last tailLines lines (empty in pure passthrough)
}

// tailBuffer keeps the last N lines written to it. Safe for concurrent
// use (stdout + stderr tee into one).
type tailBuffer struct {
	mu    sync.Mutex
	lines []string
	max   int
}

func newTailBuffer(max int) *tailBuffer { return &tailBuffer{max: max} }

func (t *tailBuffer) Write(p []byte) (int, error) {
	s := string(p)
	// A write may carry many lines (and a partial final line — carried
	// as a pending fragment until the next write; good enough for a
	// tail).
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, ln := range strings.Split(s, "\n") {
		if ln == "" {
			continue
		}
		t.lines = append(t.lines, strings.TrimSuffix(ln, "\r"))
		if len(t.lines) > t.max {
			t.lines = t.lines[len(t.lines)-t.max:]
		}
	}
	return len(p), nil
}

func (t *tailBuffer) snapshot() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]string, len(t.lines))
	copy(out, t.lines)
	return out
}

// isTTY reports whether f is attached to a character device (a
// terminal) — the gate for direct fd passthrough.
func isTTY(f *os.File) bool {
	st, err := f.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}

// runStream execs argv (argv[0] the program) and waits for it. It never
// returns an error for a non-zero child exit — the code rides
// execResult.ExitCode; start failures return ExitCode 127 with the
// error text in Tail (mirroring shell not-found semantics).
func runStream(ctx context.Context, argv []string, opts execOpts) execResult {
	start := time.Now()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...) //nolint:gosec // G204: the registry's own command: argv is the devtool's plan for a justfile recipe (just, pnpm, go and the recipes' own tools), built from the registry's constant tables and the developer's own arguments; G702: the taint source is that command line (os.Args: the devtool's flags and the recipe's arguments), the developer's own input, never a network input; no shell (fix-lint-gosec, R-LG-6)
	if opts.Dir != "" {
		cmd.Dir = opts.Dir
	}
	if len(opts.Env) > 0 || len(opts.UnsetEnv) > 0 {
		env := os.Environ()
		if len(opts.UnsetEnv) > 0 {
			env = withoutEnv(env, opts.UnsetEnv...)
		}
		cmd.Env = append(env, opts.Env...)
	}

	capture := opts.Quiet || opts.JSON
	passthrough := !capture && opts.StdoutFile == "" && isTTY(os.Stdout)

	tail := newTailBuffer(tailLines)
	switch {
	case opts.StdoutFile != "":
		f, err := os.Create(opts.StdoutFile)
		if err != nil {
			return execResult{ExitCode: 127, Duration: 0, Tail: []string{fmt.Sprintf("dev: create %s: %v", opts.StdoutFile, err)}}
		}
		defer f.Close()
		cmd.Stdout = f
		// Stderr joins the tail (and the terminal when streaming).
		cmd.Stderr = io.MultiWriter(append([]io.Writer{tail}, errWriters(capture)...)...)
	case capture:
		cmd.Stdout = tail
		cmd.Stderr = tail
	case passthrough:
		// Direct fd handoff: the child IS on the terminal (colors,
		// cursor control, recipe spinners all alive).
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	default:
		// A pipe (CI, `| head`): stream through AND keep the tail.
		cmd.Stdout = io.MultiWriter(os.Stdout, tail)
		cmd.Stderr = io.MultiWriter(os.Stderr, tail)
	}

	err := cmd.Run()
	res := execResult{Duration: time.Since(start), Tail: tail.snapshot()}
	if err == nil {
		res.ExitCode = 0
		return res
	}
	var ee *exec.ExitError
	if asErr(err, &ee) {
		res.ExitCode = ee.ExitCode()
		return res
	}
	// Start failure (not found, bad dir): shell convention 127.
	res.ExitCode = 127
	res.Tail = append(res.Tail, "dev: "+err.Error())
	return res
}

// errWriters returns the stderr sinks for the StdoutFile mode: the
// terminal when streaming, nothing extra when capturing.
func errWriters(capture bool) []io.Writer {
	if capture {
		return nil
	}
	return []io.Writer{os.Stderr}
}

// asErr is errors.As (the exec.ExitError probe).
func asErr(err error, target any) bool {
	return errors.As(err, target)
}

// jsonUnmarshal is json.Unmarshal (named to keep exec.go's import
// surface small).
func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

// fmtCommand renders argv as one shell-safe line (--dry-run output).
func fmtCommand(argv []string) string {
	parts := make([]string, len(argv))
	for i, a := range argv {
		if strings.ContainsAny(a, " \t\"'\\$`") || a == "" {
			parts[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		} else {
			parts[i] = a
		}
	}
	return strings.Join(parts, " ")
}

// printTail writes a tail block to w (the --quiet human output).
func printTail(w io.Writer, label string, tail []string) {
	if len(tail) == 0 {
		return
	}
	fmt.Fprintf(w, "dev: %s — last %d line(s):\n", label, len(tail))
	for _, ln := range tail {
		fmt.Fprintln(w, "  "+ln)
	}
}

// runRecipePlan is a fully-resolved delegate: the just argv plus env /
// dir overrides. Kept as data so the planners are pure and testable.
type runRecipePlan struct {
	JustArgs []string // e.g. ["check", "fast"] or ["_fast", "./a ./b"]
	Env      []string
	Dir      string
}

// argv renders the plan as the exec argv.
func (p runRecipePlan) argv() []string { return append([]string{"just"}, p.JustArgs...) }

// label is the human-readable command line: the environment the plan
// sets (NAME=value entries, the compile budget's first), then the argv
// (openspec add-compile-slot, R-C2: `'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just
// testf . ./internal/db`).
func (p runRecipePlan) label(env []string) string {
	return fmtCommand(append(append([]string{}, env...), p.argv()...))
}

// run executes the plan under the common flags and maps the outcome to
// the devtool's error taxonomy. This is THE delegate path: just stays
// the engine, under the compile budget (cap.go): the cap rides the
// child's environment and the label shows it.
func (p runRecipePlan) run(ctx context.Context, opts commonOpts, command string) error {
	eo := opts.compileCap().apply(execOpts{Quiet: opts.Quiet, JSON: opts.JSON, Env: p.Env, Dir: p.Dir})
	label := p.label(eo.Env)
	if opts.DryRun {
		fmt.Println("dev: dry run — would execute:")
		fmt.Println("  " + label)
		if opts.JSON {
			return emitJSON(Result{OK: true, Command: label, Tail: []string{"dry-run: " + label}})
		}
		return nil
	}
	if !opts.Quiet && !opts.JSON {
		fmt.Println("dev: → " + label)
	}
	res := runStream(ctx, p.argv(), eo)
	if opts.JSON {
		return emitJSON(Result{
			OK: res.ExitCode == 0, Command: label, ExitCode: res.ExitCode,
			DurationMS: durationMS(res.Duration), Tail: res.Tail, Links: nil,
		})
	}
	if opts.Quiet && res.ExitCode != 0 {
		printTail(os.Stdout, label+" failed (exit "+itoa(res.ExitCode)+")", res.Tail)
	}
	if res.ExitCode == 127 {
		return fmt.Errorf("could not start: %s", strings.Join(res.Tail, "; "))
	}
	if res.ExitCode != 0 {
		return &exitError{code: res.ExitCode}
	}
	return nil
}

// itoa avoids strconv imports sprinkled through presentation code.
func itoa(n int) string { return fmt.Sprintf("%d", n) }

// scanJSONLField extracts the first non-empty value of key from a JSONL
// file (the watcher's --format json events: one object per line).
func scanJSONLField(path, key string) string {
	f, err := os.Open(path) //nolint:gosec // G304: the devtool's own file: the per-run JSONL (.demo/dev-examples-<shape>-r<n>.jsonl) the upload's captured stdout was written to, its name built from the shape table's constant name and the run index (fix-lint-gosec, R-LG-4)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var obj map[string]any
		if jsonUnmarshal(line, &obj) != nil {
			continue
		}
		if v, ok := obj[key].(string); ok && v != "" {
			return v
		}
	}
	return ""
}
