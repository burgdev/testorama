package script

// worker.go — THE RE-EXEC'D CHILD: the sandbox-worker subcommand's body
// (cmd/testorama-srv runs it; the tests' fixture binary runs the same
// function).
//
// WorkerMain puts the kernel limits in force before anything else
// (limits_unix.go): EVERY limit is applied unconditionally — a worker
// started under an address-space ceiling an operator already set once
// skipped the whole handoff and lost its CPU, NOFILE, FSIZE and CORE
// limits with it — and a worker started without the ceiling lowers it
// and replaces its image at once, so the runtime starts under it. Then
// it serves the wire protocol on stdin/stdout until stdin closes, job
// after job (the pool keeps a warm child per slot). One job runs at a
// time; the reader keeps reading while it runs, so a cancel frame
// reaches the running VM as an interrupt — the design's
// env.should_interrupt, with a Go channel for the wire. The frame
// names the budget that ended the job, so the child itself classifies
// a slot deadline as the breach it is and a caller's withdraw as
// nobody's.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// WorkerMain is the sandbox-worker subcommand. r and w are its stdin
// and stdout (the protocol); stderr carries its own diagnostics.
func WorkerMain(r io.Reader, w, stderr io.Writer) error {
	if !sandboxSupported {
		return &SandboxError{Msg: ErrSandboxUnsupported.Error()}
	}
	if err := applyWorkerLimits(); err != nil {
		return &SandboxError{Msg: "the worker could not put its limits in force", Cause: err}
	}
	if !sandboxLimitsInEffect() {
		if err := enterSandbox(); err != nil {
			return &SandboxError{Msg: "the worker could not start under its limits", Cause: err}
		}
	}
	return serve(r, w, stderr)
}

// jobStartDelay is a fault-injection seam for the pool's oracles: zero
// in every shipped binary. Only the scripttest build tag compiles a
// setter (into the tests' worker fixture alone): it holds a job between
// its records and its budget — the window a parent's slot deadline can
// fire inside, which is microseconds wide in the wild and must be made
// deterministic to pin HIGH-2.
var jobStartDelay time.Duration

// errParentCancel is the cause a cancel frame carries into the job.
var errParentCancel = errors.New("cancelled by the parent")

type runningJob struct {
	id     uint64
	cancel context.CancelCauseFunc
}

// serve is the protocol loop. It returns nil on a clean EOF.
func serve(r io.Reader, w, stderr io.Writer) error {
	watchCPULimit(stderr)
	out := &frameWriter{w: w}
	if err := out.write(readyFrame()); err != nil {
		return err
	}
	fr := newFrameReader(r)
	var (
		mu  sync.Mutex
		job *runningJob
		wg  sync.WaitGroup
	)
	defer func() {
		// stdin closed under a running job: stop it and let it answer
		mu.Lock()
		cur := job
		job = nil
		mu.Unlock()
		if cur != nil {
			cur.cancel(io.EOF)
		}
		wg.Wait()
	}()
	for {
		f, err := fr.frame()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		switch f.Op {
		case opJob:
			if f.N < 0 || f.N > MaxBatchSize {
				return fmt.Errorf("%w: a job of %d results", errProtocol, f.N)
			}
			inputs := make([]string, f.N)
			for i := range inputs {
				b, err := fr.record()
				if err != nil {
					return err
				}
				inputs[i] = string(b)
			}
			var (
				ctx    context.Context
				cancel context.CancelCauseFunc
			)
			mu.Lock()
			busy := job != nil
			if !busy {
				ctx, cancel = context.WithCancelCause(context.Background())
				job = &runningJob{id: f.ID, cancel: cancel}
			}
			mu.Unlock()
			if busy {
				_ = out.write(&frame{Op: opFatal, ID: f.ID, Msg: "a job is already running"})
				return fmt.Errorf("%w: a second job while one runs", errProtocol)
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				// THE ORDER IS THE WARM CHILD'S LAW: the job is cleared
				// BEFORE its tally is written. The parent sends the next job
				// the moment it reads `done`; a child that still held the
				// finished one would refuse it as "a second job while one
				// runs" — a fatal on the wire for a healthy job.
				last := runJobSafely(ctx, f, inputs, out)
				cancel(nil)
				mu.Lock()
				job = nil
				mu.Unlock()
				_ = out.write(last)
			}()
		case opCancel:
			mu.Lock()
			cur := job
			mu.Unlock()
			if cur != nil && cur.id == f.ID {
				cur.cancel(f.cancelCause())
			}
		default:
			return fmt.Errorf("%w: unknown op %q", errProtocol, f.Op)
		}
	}
}

// readyFrame is the greeting: identity, protocol, and — fail closed in
// the parent — every limit in force, plus the CPU time spent starting.
func readyFrame() *frame {
	k := currentLimits()
	return &frame{Op: opReady, Proto: protoVersion, Pid: os.Getpid(), Engine: EngineVersion,
		AddressSpace: k.AddressSpace, CPUSoftMS: k.CPUSoftMS, CPUHardMS: k.CPUHardMS,
		NoFile: k.NoFile, FileSize: k.FileSize, CPUms: cpuTime().Milliseconds()}
}

// runJobSafely runs one job and answers its last frame: the tally, or a
// fatal when the job panicked (the worker cannot continue).
func runJobSafely(ctx context.Context, f *frame, inputs []string, out *frameWriter) (last *frame) {
	last = &frame{Op: opDone, ID: f.ID}
	defer func() {
		if x := recover(); x != nil {
			last = &frame{Op: opFatal, ID: f.ID, Msg: fmt.Sprintf("the worker panicked: %v", x)}
		}
	}()
	if done := runJobInWorker(ctx, f, inputs, out); done != nil {
		last = done
	}
	return last
}

// runJobInWorker compiles the detector and streams every result's
// answer as it lands, and answers the tally for the caller to write
// once the job is no longer the running one.
func runJobInWorker(ctx context.Context, f *frame, inputs []string, out *frameWriter) *frame {
	lim := Limits{}.WithDefaults()
	if f.Limits != nil {
		lim = f.Limits.limits().WithDefaults()
	}
	SetMatchTimeout(lim.MatchTimeout)
	// THE SLOT CLOCK starts here. The job frame and its records are in
	// (the pipe and the record time are the parent's, never the
	// script's); the budget is the parent's — the time left when the job
	// left it — so the engine's own deadline is the same one, or a
	// widened slot budget would be cut short at the engine's default.
	if d := jobStartDelay; d > 0 {
		time.Sleep(d)
	}
	budget := time.Duration(f.BudgetMS) * time.Millisecond
	if budget <= 0 {
		budget = lim.JobBudget
	}
	lim.JobBudget = budget
	jobCtx, cancel := context.WithTimeoutCause(ctx, budget, ErrSlotDeadline)
	defer cancel()

	engine, err := NewEngine(f.Code, lim)
	if err != nil {
		for i := range inputs {
			_ = out.write(&frame{Op: opResult, ID: f.ID, Seq: i, Kind: string(KindCompile), Msg: err.Error(), Repeat: i > 0})
		}
		return &frame{Op: opDone, ID: f.ID, Errors: len(inputs), CPUms: cpuTime().Milliseconds()}
	}
	var stats Stats
	engine.KeyBatch(jobCtx, inputs, func(i int, r Result) {
		stats.add(r)
		_ = out.write(resultFrame(f.ID, i, r))
	})
	// Every tally carries the worker's CPU time so far: RLIMIT_CPU is a
	// process-lifetime counter, and a warm child's parent retires it on
	// this number (pool.go) before the limit can end a healthy job.
	return &frame{Op: opDone, ID: f.ID, OK: stats.OK, NoKey: stats.NoKey, Errors: stats.ScriptErrors,
		Breaches: stats.Breaches, Cancelled: stats.Cancelled, CPUms: cpuTime().Milliseconds()}
}

// frameWriter serializes frame writes (the reader and a job goroutine
// both write).
type frameWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (fw *frameWriter) write(f *frame) error {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	return writeFrame(fw.w, f)
}
