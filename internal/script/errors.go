package script

// errors.go — the failure vocabulary. One result ends in exactly one
// of three ways: a key (Key set, Err nil), no key (both empty — a
// lawful "nothing to say about this result"), or an error:
//
//   - *Breach — the BUDGET family (the deterministic step budget, the
//     wall caps, the regex timeout, the stack limit, the kernel limits,
//     the parent's kill). Every Breach unwraps to ErrDetectorBudget:
//     the signal the consumer's breaker counts.
//   - *ScriptError — a deterministic contract violation by the script
//     (a thrown exception, a banned API, a non-string answer, a key
//     over the cap, code that does not compile). Not the breaker's
//     business: the result simply contributes no fact.
//   - *Cancelled — the caller withdrew (its context ended). Nobody's
//     breach.

import (
	"errors"
	"fmt"
	"time"
)

// ErrDetectorBudget is the CPU-pool budget breach signal — the leaf
// sentinel the pool's breaches unwrap to. triage's breaker arm tests
// `errors.Is(err, ErrDetectorBudget)`; triage re-exports this value
// (the os.ErrNotExist = fs.ErrNotExist idiom) so the arm matches
// without an adapter. This package imports no internal package.
var ErrDetectorBudget = errors.New("detector cpu-pool budget breach")

// ErrCancelled: the caller's context ended before the job finished.
var ErrCancelled = errors.New("detector run cancelled")

// ErrSandbox: the worker process could not run at all (it would not
// start, its limits were not in effect, or it broke the wire
// contract). Nothing executed; the pool fails closed.
var ErrSandbox = errors.New("detector sandbox unusable")

// ErrSlotDeadline is the cause carried by a job context whose slot
// budget is spent.
var ErrSlotDeadline = errors.New("detector slot budget spent")

// Kind names a result's failure class (the wire and the API share the
// strings).
type Kind string

// The budget family.
const (
	KindStep         Kind = "step_budget"
	KindWall         Kind = "result_wall"
	KindDeadline     Kind = "slot_deadline"
	KindRegexTimeout Kind = "regex_timeout"
	KindStack        Kind = "stack_overflow"
	KindCPU          Kind = "cpu_limit"
	KindMemory       Kind = "memory_limit"
	KindKilled       Kind = "killed"
	KindCrash        Kind = "worker_crashed"
	KindNotRun       Kind = "not_run"
)

// KindCancelled is the wire kind of a result the caller withdrew
// (errors.Is answers ErrCancelled; it is nobody's breach).
const KindCancelled Kind = "cancelled"

// The script family.
const (
	KindCompile       Kind = "compile_error"
	KindDeterminism   Kind = "determinism_violation"
	KindCodegen       Kind = "dynamic_code_refused"
	KindNoKeyFn       Kind = "no_key_function"
	KindReturnType    Kind = "return_type"
	KindKeyTooLong    Kind = "key_too_long"
	KindInputTooLarge Kind = "input_too_large"
	KindScript        Kind = "script_error"
	KindEngine        Kind = "engine_panic"
)

// Breach is one budget-family failure.
type Breach struct {
	Kind  Kind
	Msg   string
	Steps int64
	Wall  time.Duration
}

func (b *Breach) Error() string {
	if b.Msg == "" {
		return fmt.Sprintf("detector budget breach (%s)", b.Kind)
	}
	return fmt.Sprintf("detector budget breach (%s): %s", b.Kind, b.Msg)
}

// Unwrap makes errors.Is(err, ErrDetectorBudget) answer true.
func (b *Breach) Unwrap() error { return ErrDetectorBudget }

// ScriptError is one deterministic contract violation by the script.
// Repeat marks the same failure already reported for an earlier result
// of the job (a top-level failure is re-reported without re-running).
type ScriptError struct {
	Kind   Kind
	Msg    string
	Repeat bool
}

func (e *ScriptError) Error() string {
	return fmt.Sprintf("detector script error (%s): %s", e.Kind, e.Msg)
}

// Cancelled: the caller's context ended. Cause is the context's cause.
type Cancelled struct {
	Cause error
}

func (c *Cancelled) Error() string {
	if c.Cause == nil {
		return ErrCancelled.Error()
	}
	return fmt.Sprintf("%s: %v", ErrCancelled, c.Cause)
}

func (c *Cancelled) Unwrap() error { return ErrCancelled }

// CompileError: the detector does not compile (never runs).
type CompileError struct {
	Msg       string
	Line, Col int
}

func (e *CompileError) Error() string {
	return fmt.Sprintf("detector does not compile: %s (line %d, column %d)", e.Msg, e.Line, e.Col)
}

// CodePreviewRateLimited is the 429's error code (the HTTP contract's
// spelling; routes_detectors.go maps the type).
const CodePreviewRateLimited = "detector_preview_rate_limited"

// RateLimitedError answers a second concurrent preview for an org.
type RateLimitedError struct {
	Org        string
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("%s: a preview for this organization is already running (retry in %s)", CodePreviewRateLimited, e.RetryAfter)
}

// RetryAfterSeconds is the HTTP Retry-After header's value (whole
// seconds, rounded up — the header has no sub-second grammar).
func (e *RateLimitedError) RetryAfterSeconds() int {
	s := int64(e.RetryAfter / time.Second)
	if e.RetryAfter%time.Second != 0 {
		s++
	}
	if s < 1 {
		s = 1
	}
	return int(s)
}

// Is reports whether a result's error is of the budget family.
func IsBreach(err error) bool { return errors.Is(err, ErrDetectorBudget) }

// SandboxError wraps an infrastructure failure of the worker path.
// Detail carries the worker's own last words (its stderr) when it had
// any.
type SandboxError struct {
	Msg    string
	Cause  error
	Detail string
}

func (e *SandboxError) Error() string {
	msg := "detector sandbox: " + e.Msg
	if e.Detail != "" {
		msg += " — worker said: " + e.Detail
	}
	return msg
}
func (e *SandboxError) Unwrap() error { return e.Cause }

// ErrSandboxUnsupported: this platform has no kernel limits, so the
// sandbox fails closed rather than run a script without them.
var ErrSandboxUnsupported = errors.New("the detector sandbox needs kernel limits (rlimits); this platform has none")
