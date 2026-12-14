// verbosity.go — the global verbosity grammar (change add-cli-verbosity):
//
//	-q / --quiet            warnings + errors only
//	-v / --verbose (x1..3)  per-batch detail (-v), debug (-vv), trace (-vvv)
//	--log-level NAME        the explicit form: error|warn|info|verbose|debug|trace
//
// Precedence: --log-level > -v count > -q > env > default(info), with
// env = TESTORAMA_LOG_LEVEL (name) then TESTORAMA_VERBOSE (count).
//
// ONE accumulator per process feeds from TWO surfaces so every spelling
// lands in the same chain: the mains strip the flags from the global
// segment (before the subcommand — SplitVerbosityFlags) and every
// command's flag set registers them too (RegisterVerbosityFlags), so
// `testorama -v run …` and `testorama run -v …` are the same word. The
// flag Values write straight into the accumulator on Set, which also
// re-levels the shared slog handler — `testorama serve -v` flips the
// server's log level after parse with no extra wiring.
package commands

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
)

// verbSpec is the raw user input from every spelling (flags + env are
// resolved on demand; "set" tracks only what the USER provided — the
// precedence chain keys on presence, not value).
type verbSpec struct {
	mu             sync.Mutex
	levelName      string // --log-level (validated at Set)
	levelSet       bool
	vCount         int // cumulative -v count
	vCountSet      bool
	quietSet       bool
	envLevelWarned bool // the junk-env degrade notice fired (once per reset)
}

// verb is the process-wide accumulator.
var verb verbSpec

// slogLevel is the shared handler level every SetupLogging handler reads
// (a LevelVar so command-level flags can re-level slog post-parse; the
// zero value is Info).
var slogLevel = new(slog.LevelVar)

// debugw is where the -vv/-vvv lanes write (stderr; tests swap it).
var debugw io.Writer = os.Stderr

// SetDebugOutput redirects the debug/trace lane (tests).
func SetDebugOutput(w io.Writer) { debugw = w }

// RegisterVerbosityFlags binds -q/--quiet, -v/--verbose (repeatable
// count) and --log-level on fs. Call it on EVERY command's flag set:
// flags after the subcommand must parse (pflag rejects unknown
// shorthands) and they feed the same accumulator the mains' global
// segment writes to. The run command's legacy --verbose spelling is
// this flag — one grammar, no per-command escape hatch.
func RegisterVerbosityFlags(fs *pflag.FlagSet) {
	// Long forms always register; a shorthand registers only when free —
	// a command that already owns the letter keeps it (degrade, never
	// panic; the long form still carries the grammar).
	reg := func(name, short, usage string, val pflag.Value) {
		if short != "" && fs.ShorthandLookup(short) == nil {
			fs.VarP(val, name, short, usage)
		} else {
			fs.Var(val, name, usage)
		}
	}
	reg("quiet", "q",
		"quiet: warnings and errors only (the run command's finish + exit contract lines stay)", &quietValue{})
	reg("verbose", "v",
		"detail ladder, repeatable: -v per-batch upload lines, -vv request/retry debug, -vvv wire trace", &verboseValue{})
	reg("log-level", "",
		"explicit level: error|warn|info|verbose|debug|trace (wins over -q and -v; env TESTORAMA_LOG_LEVEL)", &logLevelValue{})
	// NoOptDefVal is what lets pflag accept clusters (-vv, -qv) and the
	// bare long forms: without it, the second letter becomes a VALUE
	// (pflag's own CountVarP uses the same "+1" trick).
	if f := fs.Lookup("verbose"); f != nil {
		f.NoOptDefVal = "+1"
	}
	if f := fs.Lookup("quiet"); f != nil {
		f.NoOptDefVal = "true"
	}
}

// --- the flag Values -------------------------------------------------------

type quietValue struct{}

func (quietValue) String() string { return "false" }
func (quietValue) Type() string   { return "bool" }
func (quietValue) IsBoolFlag() bool {
	return true // lets pflag accept --quiet and --quiet=true alike
}

func (quietValue) Set(s string) error {
	on, err := strconv.ParseBool(s)
	if err != nil {
		return fmt.Errorf("--quiet: %q is not a boolean", s)
	}
	if !on {
		return nil // --quiet=false never entered the chain
	}
	verb.mu.Lock()
	verb.quietSet = true
	verb.mu.Unlock()
	relevelSlog()
	return nil
}

// verboseValue counts occurrences: -v, -vv, -vvv (pflag calls Set once
// per shorthand letter) and --verbose=N (one Set carrying N).
type verboseValue struct{}

func (verboseValue) String() string { return "0" }
func (verboseValue) Type() string   { return "count" }
func (verboseValue) IsBoolFlag() bool {
	return true // a bare --verbose parses like -v (count 1)
}

func (verboseValue) Set(s string) error {
	n := 1
	if s != "" && s != "true" {
		parsed, err := strconv.Atoi(s)
		if err != nil || parsed < 0 {
			return fmt.Errorf("--verbose: %q is not a repeat count", s)
		}
		n = parsed
	}
	if n == 0 {
		return nil // --verbose=0: a no-op, not a chain entry
	}
	verb.mu.Lock()
	verb.vCount += n
	verb.vCountSet = true
	verb.mu.Unlock()
	relevelSlog()
	return nil
}

type logLevelValue struct{}

func (logLevelValue) String() string { return "" }
func (logLevelValue) Type() string   { return "string" }

func (logLevelValue) Set(s string) error {
	l, ok := cli.ParseLevel(s)
	if !ok {
		return fmt.Errorf("--log-level: unknown level %q (error|warn|info|verbose|debug|trace)", s)
	}
	verb.mu.Lock()
	verb.levelName, verb.levelSet = l.String(), true
	verb.mu.Unlock()
	relevelSlog()
	return nil
}

// --- resolution -------------------------------------------------------------

// ResolveVerbosity resolves the effective level through the full
// precedence chain: --log-level > -v count > -q > TESTORAMA_LOG_LEVEL >
// TESTORAMA_VERBOSE > default info. An unknown env level degrades to
// info with a one-line warning printed ONCE (review fix — ResolveVerbosity
// runs per Debugf/Tracef/NewUI/retry tick, so an unconditional print
// repeated the notice dozens of times under retries); fail-safe: logs
// must keep flowing.
func ResolveVerbosity() cli.Level {
	verb.mu.Lock()
	defer verb.mu.Unlock()
	if verb.levelSet {
		if l, ok := cli.ParseLevel(verb.levelName); ok {
			return l
		}
	}
	if verb.vCountSet {
		return cli.CountLevel(verb.vCount)
	}
	if verb.quietSet {
		return cli.LevelWarn
	}
	if s := strings.TrimSpace(os.Getenv("TESTORAMA_LOG_LEVEL")); s != "" {
		if l, ok := cli.ParseLevel(s); ok {
			return l
		}
		if !verb.envLevelWarned { // once per reset; verb.mu is held
			verb.envLevelWarned = true
			_, _ = fmt.Fprintf(debugw, "testorama: unknown TESTORAMA_LOG_LEVEL %q (error|warn|info|verbose|debug|trace) — using info\n", s)
		}
	}
	if n := envVerboseCount(); n > 0 {
		return cli.CountLevel(n)
	}
	return cli.LevelInfo
}

// envVerboseCount reads TESTORAMA_VERBOSE as a count: an integer is the
// ladder rung, the truthy spellings (1/true/yes) count as one -v.
func envVerboseCount() int {
	s := strings.ToLower(strings.TrimSpace(os.Getenv("TESTORAMA_VERBOSE")))
	if s == "" {
		return 0
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	switch s {
	case "1", "true", "yes":
		return 1
	}
	return 0
}

// relevelSlog re-levels the shared slog handler after any flag Set —
// cheap, idempotent, and it makes `serve -v` work with zero extra
// wiring in the command itself.
func relevelSlog() { applySlogLevel(ResolveVerbosity()) }

// applySlogLevel maps the CLI ladder onto slog's four rungs: verbose
// shares slog's info (the verbose-class detail lives in the UI/event
// lane, not slog), trace shares debug.
func applySlogLevel(l cli.Level) {
	switch l {
	case cli.LevelError:
		slogLevel.Set(slog.LevelError)
	case cli.LevelWarn:
		slogLevel.Set(slog.LevelWarn)
	case cli.LevelVerbose, cli.LevelInfo:
		slogLevel.Set(slog.LevelInfo)
	default:
		slogLevel.Set(slog.LevelDebug)
	}
}

// ResetVerbosity clears the accumulator and re-reads the env (tests run
// many invocations in one process).
func ResetVerbosity() {
	func() {
		verb.mu.Lock()
		defer verb.mu.Unlock()
		verb.levelName, verb.levelSet = "", false
		verb.vCount, verb.vCountSet = 0, false
		verb.quietSet = false
		verb.envLevelWarned = false // the degrade notice may fire again
	}()
	applySlogLevel(ResolveVerbosity())
}

// --- the global segment (before the subcommand) ------------------------------

// SplitVerbosityFlags extracts the global verbosity flags from the
// leading segment BEFORE the subcommand and feeds them into the shared
// accumulator: `testorama -q test runs list` needs no per-command
// knowledge. Mirrors SplitConfigFlag's laws: everything from a `--`
// terminator on is verbatim subcommand argv (a wrapped command's own
// -v/--verbose is never ours to strip), unknown flags pass through
// untouched (the dispatch below reports them), and --log-level without
// a value is a usage error.
func SplitVerbosityFlags(args []string) (rest []string, err error) {
	rest = make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		if val, ok := splitLongVerbosity(a); ok {
			if val == "\x00split" { // "--log-level" / "--verbose" / "--quiet" with a separate value
				if i+1 >= len(args) {
					return nil, fmt.Errorf("%s needs a value", a)
				}
				i++
				if err := feedVerbosity(a, args[i]); err != nil { //nolint:gosec // G602: args[i] is in range by the check above: i+1 >= len(args) returned, then i++, so i < len(args) (fix-lint-gosec, R-LG-8)
					return nil, err
				}
			} else if err := feedVerbosity(a, val); err != nil {
				return nil, err
			}
			continue
		}
		if _, ok, uerr := splitShortVerbosity(a); uerr != nil {
			return nil, uerr
		} else if ok {
			continue
		}
		rest = append(rest, a)
	}
	return rest, nil
}

// splitLongVerbosity handles one --long token: returns ("", ok) for a
// bare known flag, ("=value", ok) for an =-form, and the marker
// "\x00split" when a separate-value form must consume the next arg.
func splitLongVerbosity(a string) (string, bool) {
	if !strings.HasPrefix(a, "--") {
		return "", false
	}
	name, val := a[2:], ""
	hasVal := false
	if eq := strings.IndexByte(name, '='); eq >= 0 {
		name, val, hasVal = name[:eq], name[eq+1:], true
	}
	switch name {
	case "quiet", "verbose":
		if hasVal {
			return val, true
		}
		return "", true
	case "log-level":
		if hasVal {
			return val, true
		}
		return "\x00split", true
	}
	return "", false
}

// splitShortVerbosity handles shorthand tokens: exact -q/-v/-vv/-vvv
// and clusters of q/v letters (-qv). Returns whether the token was
// consumed; an unknown short token passes through to the dispatcher.
func splitShortVerbosity(a string) (int, bool, error) {
	if len(a) < 2 || a[0] != '-' || a[1] == '-' {
		return 0, false, nil
	}
	body := a[1:]
	if eq := strings.IndexByte(body, '='); eq >= 0 {
		// -v=2 style: only a lone v (or q=true) is ours
		name, val := body[:eq], body[eq+1:]
		switch name {
		case "v":
			return 0, true, verboseValue{}.Set(val)
		case "q":
			return 0, true, quietValue{}.Set(val)
		}
		return 0, false, nil
	}
	for _, c := range body {
		if c != 'q' && c != 'v' {
			return 0, false, nil // not ours: -j, -a, … or the subcommand's own flag
		}
	}
	var qerr, verr error
	for _, c := range body {
		switch c {
		case 'q':
			qerr = quietValue{}.Set("true")
		case 'v':
			verr = verboseValue{}.Set("1")
		}
	}
	if qerr != nil {
		return 0, true, qerr
	}
	return 0, true, verr
}

// feedVerbosity routes one extracted token's value into the accumulator
// through the same Values the command flag sets use.
func feedVerbosity(token, val string) error {
	switch {
	case strings.HasPrefix(token, "--log-level"):
		return logLevelValue{}.Set(val)
	case strings.HasPrefix(token, "--verbose"), strings.HasPrefix(token, "-v"):
		return verboseValue{}.Set(val)
	default: // --quiet / -q (bare form carries its implicit true)
		return quietValue{}.Set("true")
	}
}

// --- the -vv / -vvv lanes -----------------------------------------------------

// NewUI builds the production UI for one command invocation: results
// on w (stdout), narration on stderr, filtered at the resolved level.
// Commands in this package and in full construct their UI through this
// factory so the stream split and the ladder are wired identically
// everywhere.
func NewUI(w io.Writer) *cli.UI {
	return cli.NewNarrated(w, os.Stderr, ResolveVerbosity())
}

// VerbLevel is the resolved ladder for the CLI lanes (UI + events +
// debug/trace emitters).
func VerbLevel() cli.Level { return ResolveVerbosity() }

// Debugf writes one debug-class line (-vv) to the debug writer; a no-op
// below debug. Retry decisions and batch internals live here.
func Debugf(format string, a ...any) {
	if ResolveVerbosity() < cli.LevelDebug {
		return
	}
	_, _ = fmt.Fprintf(debugw, "testorama: debug: "+format+"\n", a...)
}

// Tracef writes one trace-class line (-vvv) to the debug writer; a
// no-op below trace.
func Tracef(format string, a ...any) {
	if ResolveVerbosity() < cli.LevelTrace {
		return
	}
	_, _ = fmt.Fprintf(debugw, "testorama: trace: "+format+"\n", a...)
}

// traceLimit is the wire-payload truncation budget (spec: trace payloads
// truncate at 4 KB).
const traceLimit = 4 << 10

// TracePayload renders one truncated payload: the first 4 KB with the
// elision marker and total size when longer.
func TracePayload(label string, data []byte) string {
	if len(data) <= traceLimit {
		return fmt.Sprintf("%s[%d]: %q", label, len(data), data)
	}
	return fmt.Sprintf("%s[%d, first %d]: %q…", label, len(data), traceLimit, data[:traceLimit])
}

// DebugTransport wraps base (or http.DefaultTransport) with the -vv/-vvv
// request loggers: method+path at debug, status+duration at debug,
// payload truncs at trace. newClient installs it unconditionally and
// the tus lane wraps its transport in it too — below trace the
// per-request cost is one level check: no body read, no seek issued.
type DebugTransport struct {
	Base http.RoundTripper
}

func (t DebugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	start := time.Now()
	// The 4 KB body peek is gated on trace as a WHOLE (review fix):
	// Tracef no-ops below trace, but the read+seek side effects ran on
	// every request anyway, and rewinding with Seek(0, SeekStart) was
	// only correct because current bodies start at 0 — a body positioned
	// mid-file (os.File, SectionReader) would be silently corrupted.
	switch {
	case req.Body == nil:
		Tracef("> %s %s (no body)", req.Method, req.URL.Path)
	case ResolveVerbosity() < cli.LevelTrace:
		// below trace: no body read, no seek issued
	default:
		// Request payloads only when the body can rewind after a peek
		// (the in-memory call paths); streaming bodies (zip uploads) log
		// their presence.
		if sr, ok := req.Body.(io.Seeker); ok {
			data, _ := io.ReadAll(io.LimitReader(req.Body, traceLimit))
			// Rewind by the bytes the peek actually consumed — restores
			// any starting offset, not just bodies that began at 0.
			_, _ = sr.Seek(-int64(len(data)), io.SeekCurrent)
			Tracef("%s", TracePayload("> "+req.Method+" "+req.URL.Path, data))
		} else {
			Tracef("> %s %s (streaming body)", req.Method, req.URL.Path)
		}
	}
	Debugf("> %s %s", req.Method, req.URL.Path)
	resp, err := base.RoundTrip(req)
	if err != nil {
		Debugf("< %s %s: %v (%s)", req.Method, req.URL.Path, err, time.Since(start).Round(time.Millisecond))
		return resp, err
	}
	Debugf("< %s %s %d (%s)", req.Method, req.URL.Path, resp.StatusCode, time.Since(start).Round(time.Millisecond))
	if ResolveVerbosity() >= cli.LevelTrace && resp.Body != nil {
		resp.Body = &traceBody{ReadCloser: resp.Body, label: "< " + req.Method + " " + req.URL.Path}
	}
	return resp, nil
}

// traceBody tees the first 4 KB of a response body into a trace line at
// EOF/Close — payloads never buffer beyond the truncation budget.
type traceBody struct {
	io.ReadCloser
	label  string
	buf    []byte
	logged bool
}

func (t *traceBody) Read(p []byte) (int, error) {
	n, err := t.ReadCloser.Read(p)
	if !t.logged && len(t.buf) < traceLimit && n > 0 {
		t.buf = append(t.buf, p[:n]...)
	}
	if err == io.EOF && !t.logged {
		t.logged = true
		Tracef("%s", TracePayload(t.label, t.buf))
	}
	return n, err
}

func (t *traceBody) Close() error {
	if !t.logged {
		t.logged = true
		Tracef("%s", TracePayload(t.label, t.buf))
	}
	return t.ReadCloser.Close()
}
