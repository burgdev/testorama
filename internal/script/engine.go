package script

// engine.go — THE GOJA RUNTIME. One compiled detector (parsed,
// instrumented, compiled once) runs on a FRESH goja.Runtime per
// key(result): the strictest purity shape the spike measured, 29x
// inside the floor. The batch is never shown to the script — the host
// loops key(result) — and no state survives a result because nothing
// does: not the globals, not the closures, not the engine's clock.
//
// The oracles, each a test in engine_test.go: the infinite loop and the
// call storm (the step budget), deep recursion (the stack limit), the
// catastrophic regex (regexp2's MatchTimeout), the clock/random
// (purity.go), the oversized output (the key cap), the shuffled batch
// (a fresh runtime per result), and the one-slow-result isolation (the
// per-result caps; the healthy results still answer).

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/dlclark/regexp2/v2"
	"github.com/dop251/goja"
)

// Engine is one compiled detector.
type Engine struct {
	prog   *goja.Program
	limits Limits
	layers layers
	stats  Instrumented
}

// NewEngine compiles detector code. A *CompileError answers code that
// does not parse, is not UTF-8, or is over the code cap.
func NewEngine(code string, l Limits) (*Engine, error) {
	return newEngine(code, l, layerBoth)
}

func newEngine(code string, l Limits, ly layers) (*Engine, error) {
	lim := l.WithDefaults()
	if !utf8.ValidString(code) {
		return nil, &CompileError{Msg: "the detector code is not valid UTF-8", Line: 1, Col: 1}
	}
	if len(code) > lim.MaxCodeBytes {
		return nil, &CompileError{Msg: fmt.Sprintf("the detector code is %d bytes; the cap is %d", len(code), lim.MaxCodeBytes), Line: 1, Col: 1}
	}
	SetMatchTimeout(lim.MatchTimeout)
	prog, stats, err := compileDetector(code)
	if err != nil {
		return nil, err
	}
	return &Engine{prog: prog, limits: lim, layers: ly, stats: stats}, nil
}

// Limits answers the engine's effective budgets.
func (e *Engine) Limits() Limits { return e.limits }

// Instrumentation reports what the AST pass planted.
func (e *Engine) Instrumentation() Instrumented { return e.stats }

var matchTimeoutMu sync.Mutex

// SetMatchTimeout sets regexp2's process-wide default match timeout —
// the catastrophic-regex oracle, read whenever a pattern compiles
// (literals at script compile, new RegExp at run). It is process state:
// set it once before concurrent use (the worker sets it at startup;
// NewEngine sets it to the engine's limit, a no-op when unchanged).
func SetMatchTimeout(d time.Duration) {
	if d < time.Millisecond {
		d = time.Millisecond
	}
	matchTimeoutMu.Lock()
	defer matchTimeoutMu.Unlock()
	if regexp2.DefaultMatchTimeout != d {
		regexp2.DefaultMatchTimeout = d
	}
}

// Result is one result's answer: a key, no key (both empty — the
// script had nothing to say about this result), or an error.
type Result struct {
	Key     string
	Err     error // *Breach, *ScriptError or *Cancelled
	Steps   int64
	Wall    time.Duration
	Console string // the script's console output, capped
}

// NoKey reports a lawful empty answer.
func (r Result) NoKey() bool { return r.Err == nil && r.Key == "" }

// Stats sums a batch's outcomes.
type Stats struct {
	OK           int
	NoKey        int
	ScriptErrors int
	Breaches     int
	Cancelled    int
	Steps        int64
}

func (s *Stats) add(r Result) {
	s.Steps += r.Steps
	switch {
	case r.Err == nil && r.Key != "":
		s.OK++
	case r.Err == nil:
		s.NoKey++
	case IsBreach(r.Err):
		s.Breaches++
	case errors.Is(r.Err, ErrCancelled):
		s.Cancelled++
	default:
		s.ScriptErrors++
	}
}

// Key runs one result.
func (e *Engine) Key(ctx context.Context, input string) Result {
	var out Result
	e.KeyBatch(ctx, []string{input}, func(_ int, r Result) { out = r })
	return out
}

// KeyBatch loops key(result) over the inputs — the batch is never
// shown to the script — and reports each answer to emit as it lands
// (nil: collect into Stats only). The job's deadline is the caller's
// context, or Limits.JobBudget from entry.
//
// A breach is ONE result's: the loop continues with the next input
// while the slot budget lasts, so 499 healthy results answer while the
// spinner fails once. Past the slot deadline the rest answer not_run.
// A top-level script failure (code that throws, or defines no key
// function) is deterministic: it is re-reported for the remaining
// results without re-running the script.
func (e *Engine) KeyBatch(ctx context.Context, inputs []string, emit func(index int, r Result)) Stats {
	var total Stats
	if len(inputs) == 0 {
		return total
	}
	w := startWatcher(ctx, e.limits)
	defer w.stop()

	var initErr error
	for i, in := range inputs {
		var r Result
		switch {
		case w.ended():
			r = Result{Err: w.notRun()}
		case len(in) > e.limits.MaxInputBytes:
			r = Result{Err: &ScriptError{Kind: KindInputTooLarge,
				Msg: fmt.Sprintf("the result is %d bytes; the input cap is %d", len(in), e.limits.MaxInputBytes)}}
		case initErr != nil:
			var se *ScriptError
			if errors.As(initErr, &se) {
				repeat := *se
				repeat.Repeat = true
				r = Result{Err: &repeat}
			} else {
				r = Result{Err: &ScriptError{Kind: KindScript, Msg: initErr.Error(), Repeat: true}}
			}
		default:
			var top error
			r, top = e.keyOne(w, in)
			if top != nil {
				initErr = top
			}
		}
		total.add(r)
		if emit != nil {
			emit(i, r)
		}
	}
	return total
}

// keyOne runs one result on a fresh runtime. The second value is
// non-nil only for a deterministic TOP-LEVEL failure (before key() is
// invoked) — the batch re-reports it without re-running the script.
func (e *Engine) keyOne(w *watcher, input string) (Result, error) {
	st := newRunState(e.limits)
	rt := goja.New()
	e.setupRuntime(rt, st)

	var (
		v        goja.Value
		err      error
		topLevel = true
	)
	start := time.Now()
	w.arm(rt)
	func() {
		defer func() {
			if x := recover(); x != nil {
				// a goja panic that is neither an exception nor an
				// interrupt: the runtime is discarded with the result
				err = &enginePanic{x: x}
			}
		}()
		if _, err = rt.RunProgram(e.prog); err != nil {
			return
		}
		fn, ok := goja.AssertFunction(rt.Get("key"))
		if !ok {
			err = errNoKeyFn
			return
		}
		topLevel = false
		v, err = fn(goja.Undefined(), rt.ToValue(input))
	}()
	wall := time.Since(start)
	w.disarm(rt)

	r, initErr := st.classify(err, v)
	r.Wall = wall
	if initErr != nil && !topLevel {
		initErr = nil // thrown by key() itself: per-result, not top-level
	}
	return r, initErr
}

// errNoKeyFn: the script ran but defines no global key(result).
var errNoKeyFn = errors.New("the script defines no global function key(result)")

type enginePanic struct{ x any }

func (p *enginePanic) Error() string { return fmt.Sprintf("the engine panicked: %v", p.x) }

// classify maps the engine's outcome to a Result. The second value is
// non-nil for a deterministic script failure (never for a breach: a
// breach is re-measured per result).
func (st *runState) classify(err error, v goja.Value) (Result, error) {
	r := Result{Steps: st.steps}
	if c := st.console.String(); c != "" {
		r.Console = c
	}
	if err == nil {
		switch x := v.(type) {
		case goja.String:
			key := x.String()
			if len(key) > st.limits.MaxKeyBytes {
				r.Err = &ScriptError{Kind: KindKeyTooLong,
					Msg: fmt.Sprintf("key() returned %d bytes; the cap is %d", len(key), st.limits.MaxKeyBytes)}
			} else {
				r.Key = key
			}
		default:
			if !goja.IsUndefined(v) && !goja.IsNull(v) {
				r.Err = &ScriptError{Kind: KindReturnType,
					Msg: "key() must return a string (or nothing); it returned " + typeName(v)}
			}
		}
		return r, r.Err
	}
	// goja answers with its own concrete types; errors.As names each
	var interrupted *goja.InterruptedError
	var overflow *goja.StackOverflowError
	var thrown *goja.Exception
	var panicked *enginePanic
	switch {
	case errors.As(err, &interrupted):
		switch reason := interrupted.Value().(type) {
		case *interruptReason:
			if reason.breach {
				r.Err = &Breach{Kind: reason.kind, Msg: reason.msg, Steps: st.steps}
			} else {
				r.Err = &ScriptError{Kind: reason.kind, Msg: reason.msg + position(interrupted.Error())}
				return r, r.Err
			}
		case *cancelCause:
			r.Err = &Cancelled{Cause: reason.cause}
		default:
			r.Err = &Cancelled{Cause: context.Canceled}
		}
	case errors.As(err, &overflow):
		r.Err = &Breach{Kind: KindStack,
			Msg:   fmt.Sprintf("the call-stack limit (%d frames) is spent: a recursion that does not converge", st.limits.MaxCallStack),
			Steps: st.steps}
	case errors.As(err, &thrown):
		if isRegexTimeout(thrown.Value()) {
			r.Err = &Breach{Kind: KindRegexTimeout,
				Msg:   fmt.Sprintf("a regular expression exceeded its %s match timeout (catastrophic backtracking)", st.limits.MatchTimeout),
				Steps: st.steps}
		} else {
			r.Err = &ScriptError{Kind: KindScript, Msg: truncate(exceptionText(thrown), maxMessageBytes)}
			return r, r.Err
		}
	case errors.As(err, &panicked):
		r.Err = &ScriptError{Kind: KindEngine, Msg: truncate(panicked.Error(), maxMessageBytes)}
		return r, r.Err
	default:
		kind := KindScript
		if errors.Is(err, errNoKeyFn) {
			kind = KindNoKeyFn
		}
		r.Err = &ScriptError{Kind: kind, Msg: truncate(err.Error(), maxMessageBytes)}
		return r, r.Err
	}
	return r, nil
}

const maxMessageBytes = 1024

// regexTimeoutPrefix is how regexp2's runner words a match timeout (it
// has no sentinel error; goja surfaces it as a RangeError carrying the
// runner's text).
const regexTimeoutPrefix = "match timeout after "

func isRegexTimeout(v any) bool {
	obj, ok := v.(*goja.Object)
	if !ok || obj.ClassName() != "Error" {
		return false
	}
	m, _ := obj.Get("message").(goja.String)
	return m != nil && strings.HasPrefix(m.String(), regexTimeoutPrefix)
}

// exceptionText is a JS exception's text as goja renders it, on one
// line: "TypeError: x is not a function at key (detector:12:7)".
func exceptionText(x *goja.Exception) string { return x.Error() }

// position returns where an interrupt landed ("at key
// (detector:12:7)"), the author's pointer to the offending line.
func position(s string) string {
	if i := strings.Index(s, " at "); i >= 0 {
		return " (" + s[i+1:] + ")"
	}
	return ""
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// typeName names a JS value's type for an error message.
func typeName(v goja.Value) string {
	if o, ok := v.(*goja.Object); ok {
		switch o.ClassName() {
		case "Function":
			return "a function"
		case "Array":
			return "an array"
		default:
			return "an object"
		}
	}
	if _, ok := v.(*goja.Symbol); ok {
		return "a symbol"
	}
	switch reflect.ValueOf(v.Export()).Kind() {
	case reflect.Bool:
		return "a boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return "a number"
	}
	return "a " + v.ExportType().String()
}
