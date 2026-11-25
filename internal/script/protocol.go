package script

// protocol.go — the wire between the parent (pool.go) and the re-exec'd
// child (worker.go): length-prefixed frames over stdin/stdout.
//
// A frame is a 4-byte big-endian length and one JSON object. A job's
// result strings do NOT ride inside the JSON (a JSON string inside a
// JSON string escapes every quote — ~6µs per result measured): the job
// frame is a small header followed by N raw records, each a 4-byte
// length and its bytes. The code stays in the header (≤64KB, escaped
// once per job).
//
// stdout carries the protocol and nothing else: the child's goja has
// no stdout sink (console is a capped capture inside the frames) and
// the Go runtime's own fatal output goes to stderr, which the parent
// keeps a bounded copy of for the death classification.

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

const (
	// protoVersion 2: the cancel frame carries its reason and the ready
	// and done frames carry the worker's CPU time and its file limits.
	protoVersion = 2
	// maxFrameJSON bounds one frame's JSON (a result frame carries a
	// ≤512B key and a ≤4KiB console capture; the job header a ≤64KB
	// script).
	maxFrameJSON = 1 << 20
	// maxRecord bounds one raw input record (the input cap is 16KiB).
	maxRecord = 1 << 20
)

// The ops.
const (
	opReady  = "ready"  // child → parent, once, at start
	opJob    = "job"    // parent → child: header + N raw records
	opCancel = "cancel" // parent → child: stop the job (slot deadline or caller)
	opResult = "result" // child → parent, one per result, as it lands
	opDone   = "done"   // child → parent: the job's tally
	opFatal  = "fatal"  // child → parent: the worker cannot continue
)

// Why a cancel frame stops a job (the child classifies by it): the
// parent's slot deadline is a breach, a caller's withdraw is not.
const (
	cancelReasonSlot   = "slot_deadline"
	cancelReasonCaller = "caller"
)

type frame struct {
	Op string `json:"op"`
	ID uint64 `json:"id,omitempty"`

	// job
	Code     string      `json:"code,omitempty"`
	N        int         `json:"n,omitempty"`        // records that follow
	BudgetMS int64       `json:"budgetMs,omitempty"` // the slot budget left, ms
	Limits   *wireLimits `json:"limits,omitempty"`

	// cancel: which budget ended the job
	Reason string `json:"reason,omitempty"` // cancelReasonSlot | cancelReasonCaller

	// ready: the child's identity and the limits it runs under (fail
	// closed in validateReady: every limit must be in force)
	Proto        uint8  `json:"proto,omitempty"`
	Pid          int    `json:"pid,omitempty"`
	Engine       string `json:"engine,omitempty"`
	AddressSpace uint64 `json:"addressSpace,omitempty"` // RLIMIT_AS soft; 0 = unlimited
	CPUSoftMS    int64  `json:"cpuSoftMs,omitempty"`
	CPUHardMS    int64  `json:"cpuHardMs,omitempty"`
	NoFile       int64  `json:"noFile,omitempty"` // RLIMIT_NOFILE soft; -1 = unlimited
	FileSize     int64  `json:"fileSize"`         // RLIMIT_FSIZE soft in bytes; -1 = unlimited/unknown, 0 = nothing may be written; NEVER omitempty (the review's LOW-7: the kernelLimits reader starts at -1 so a failed getrlimit refuses, never reads as 0 = in force)

	// ready and done: the worker's own CPU time so far. RLIMIT_CPU is a
	// process-lifetime counter, so a warm child reports it with every
	// tally and the parent retires the child before the limit can end a
	// healthy job.
	CPUms int64 `json:"cpuMs,omitempty"`

	// result
	Seq     int    `json:"seq,omitempty"`
	Key     string `json:"key,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Breach  bool   `json:"breach,omitempty"`
	Msg     string `json:"msg,omitempty"`
	Steps   int64  `json:"steps,omitempty"`
	Nanos   int64  `json:"ns,omitempty"`
	Console string `json:"console,omitempty"`
	Repeat  bool   `json:"repeat,omitempty"`

	// done
	OK        int `json:"ok,omitempty"`
	NoKey     int `json:"noKey,omitempty"`
	Errors    int `json:"errors,omitempty"`
	Breaches  int `json:"breaches,omitempty"`
	Cancelled int `json:"cancelled,omitempty"`
}

// wireLimits is Limits on the wire (durations in ms; zero = default).
type wireLimits struct {
	Steps          int64 `json:"steps,omitempty"`
	MaxCallStack   int   `json:"maxCallStack,omitempty"`
	MatchTimeoutMS int64 `json:"matchTimeoutMs,omitempty"`
	ResultWallMS   int64 `json:"resultWallMs,omitempty"`
	MaxKeyBytes    int   `json:"maxKeyBytes,omitempty"`
	MaxInputBytes  int   `json:"maxInputBytes,omitempty"`
	MaxCodeBytes   int   `json:"maxCodeBytes,omitempty"`
	ConsoleBytes   int   `json:"consoleBytes,omitempty"`
}

func toWire(l Limits) wireLimits {
	return wireLimits{
		Steps:          l.Steps,
		MaxCallStack:   l.MaxCallStack,
		MatchTimeoutMS: ms(l.MatchTimeout),
		ResultWallMS:   ms(l.ResultWall),
		MaxKeyBytes:    l.MaxKeyBytes,
		MaxInputBytes:  l.MaxInputBytes,
		MaxCodeBytes:   l.MaxCodeBytes,
		ConsoleBytes:   l.ConsoleBytes,
	}
}

func (w wireLimits) limits() Limits {
	return Limits{
		Steps:         w.Steps,
		MaxCallStack:  w.MaxCallStack,
		MatchTimeout:  time.Duration(w.MatchTimeoutMS) * time.Millisecond,
		ResultWall:    time.Duration(w.ResultWallMS) * time.Millisecond,
		MaxKeyBytes:   w.MaxKeyBytes,
		MaxInputBytes: w.MaxInputBytes,
		MaxCodeBytes:  w.MaxCodeBytes,
		ConsoleBytes:  w.ConsoleBytes,
	}
}

func ms(d time.Duration) int64 { return d.Milliseconds() }

var errFrameTooLarge = errors.New("script: a protocol frame exceeds its bound")

// writeFrame writes one frame.
func writeFrame(w io.Writer, f *frame) error {
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if len(b) > maxFrameJSON {
		return errFrameTooLarge
	}
	buf := make([]byte, 4+len(b))
	binary.BigEndian.PutUint32(buf, bounded32(len(b)))
	copy(buf[4:], b)
	_, err = w.Write(buf) // one write: frames never interleave
	return err
}

// jobFrame is the ONE place a job header is built (the pool and the
// tests both use it): a header that lost its code reaches the worker as
// an empty program — "the script defines no global function key".
func jobFrame(id uint64, code string, n int, lim Limits, remaining time.Duration) *frame {
	w := toWire(lim)
	return &frame{Op: opJob, ID: id, Code: code, N: n, BudgetMS: remaining.Milliseconds(), Limits: &w}
}

// writeRecord writes one raw record.
func writeRecord(w io.Writer, b []byte) error {
	if len(b) > maxRecord {
		return errFrameTooLarge
	}
	var lenp [4]byte
	binary.BigEndian.PutUint32(lenp[:], bounded32(len(b)))
	if _, err := w.Write(lenp[:]); err != nil {
		return err
	}
	_, err := w.Write(b)
	return err
}

type frameReader struct {
	r *bufio.Reader
}

func newFrameReader(r io.Reader) *frameReader {
	return &frameReader{r: bufio.NewReaderSize(r, 1<<16)}
}

var errProtocol = errors.New("script: the sandbox worker broke the wire contract")

// frame reads one frame; io.EOF at a clean boundary is passed through.
func (fr *frameReader) frame() (*frame, error) {
	var lenp [4]byte
	if _, err := io.ReadFull(fr.r, lenp[:]); err != nil {
		if err == io.ErrUnexpectedEOF {
			return nil, fmt.Errorf("%w: a truncated frame length", errProtocol)
		}
		return nil, err
	}
	n := binary.BigEndian.Uint32(lenp[:])
	if n > maxFrameJSON {
		return nil, fmt.Errorf("%w: a frame of %d bytes exceeds %d", errProtocol, n, maxFrameJSON)
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(fr.r, b); err != nil {
		return nil, fmt.Errorf("%w: a truncated frame body", errProtocol)
	}
	f := new(frame)
	if err := json.Unmarshal(b, f); err != nil {
		return nil, fmt.Errorf("%w: a frame does not decode: %w", errProtocol, err)
	}
	return f, nil
}

// record reads one raw record (a copy).
func (fr *frameReader) record() ([]byte, error) {
	var lenp [4]byte
	if _, err := io.ReadFull(fr.r, lenp[:]); err != nil {
		return nil, fmt.Errorf("%w: a truncated record length", errProtocol)
	}
	n := binary.BigEndian.Uint32(lenp[:])
	if n > maxRecord {
		return nil, fmt.Errorf("%w: a record of %d bytes exceeds %d", errProtocol, n, maxRecord)
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(fr.r, b); err != nil {
		return nil, fmt.Errorf("%w: a truncated record body", errProtocol)
	}
	return b, nil
}

// bounded32 is a byte length its caller has just checked against max.
func bounded32(n int) uint32 {
	if n > maxFrameJSON {
		n = maxFrameJSON
	}
	return uint32(n) // bounded by the check right above
}

// resultOf maps a result frame to a Result.
func (f *frame) resultOf() Result {
	r := Result{Key: f.Key, Steps: f.Steps, Wall: time.Duration(f.Nanos) * time.Nanosecond, Console: f.Console}
	if f.Kind == "" {
		return r
	}
	kind := Kind(f.Kind)
	if f.Breach {
		r.Err = &Breach{Kind: kind, Msg: f.Msg, Steps: f.Steps, Wall: r.Wall}
	} else if kind == KindCancelled {
		// the cause itself does not cross the wire: the parent settles a
		// cancel under its own slot deadline (pool.go) and names the
		// caller's cause for the rest
		r.Err = &Cancelled{Cause: context.Canceled}
	} else {
		r.Err = &ScriptError{Kind: kind, Msg: f.Msg, Repeat: f.Repeat}
	}
	return r
}

// cancelFrame is the ONE place a cancel frame is built: its reason names
// the budget that ended the job, so the child classifies the in-flight
// result as the breach it is (or, for a caller, as nobody's breach).
func cancelFrame(id uint64, ctx context.Context) *frame {
	reason := cancelReasonCaller
	if errors.Is(context.Cause(ctx), ErrSlotDeadline) {
		reason = cancelReasonSlot
	}
	return &frame{Op: opCancel, ID: id, Reason: reason}
}

// cancelCause maps a cancel frame to the job context's cause: the
// parent's slot deadline is the SAME sentinel the child's own clock
// raises, so the engine's watcher classifies it as the slot_deadline
// breach (the result in flight) and not_run (the rest).
func (f *frame) cancelCause() error {
	if f.Reason == cancelReasonSlot {
		return ErrSlotDeadline
	}
	return &Cancelled{Cause: errParentCancel}
}

// resultFrame maps a Result to its frame.
func resultFrame(id uint64, seq int, r Result) *frame {
	f := &frame{Op: opResult, ID: id, Seq: seq, Key: r.Key, Steps: r.Steps,
		Nanos: int64(r.Wall), Console: r.Console}
	// the engine's own types; errors.As names each
	var breach *Breach
	var script *ScriptError
	var cancelled *Cancelled
	switch {
	case r.Err == nil:
	case errors.As(r.Err, &breach):
		f.Kind, f.Breach, f.Msg = string(breach.Kind), true, breach.Msg
	case errors.As(r.Err, &script):
		f.Kind, f.Msg, f.Repeat = string(script.Kind), script.Msg, script.Repeat
	case errors.As(r.Err, &cancelled):
		f.Kind = string(KindCancelled)
	default:
		f.Kind, f.Msg = string(KindScript), r.Err.Error()
	}
	return f
}
