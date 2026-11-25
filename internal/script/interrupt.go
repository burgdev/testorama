package script

// interrupt.go — THE INTERRUPT: the slot deadline, the per-result wall
// cap and the caller's cancel reach the running VM through goja's
// vm.Interrupt, which the interpreter checks on every instruction and
// which answers as an uncatchable InterruptedError. One watcher
// goroutine per job owns the timers; the batch loop arms it with each
// result's runtime.
//
// The parent's cancel travels the same path in the child: the worker's
// reader goroutine cancels the job context (worker.go), and this
// watcher turns it into the interrupt — the design's
// env.should_interrupt, with a Go channel for the wire.

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/dop251/goja"
)

// interruptReason is the value carried by a goja InterruptedError this
// package raised.
type interruptReason struct {
	kind   Kind
	breach bool
	msg    string
	steps  int64
}

func (r *interruptReason) Error() string { return string(r.kind) + ": " + r.msg }

// cancelCause is the interrupt value for a caller's cancel.
type cancelCause struct{ cause error }

func (c *cancelCause) Error() string { return "cancelled: " + c.cause.Error() }

type watcher struct {
	ctx    context.Context         // the job: the slot deadline and the cancel cause
	cancel context.CancelCauseFunc // the caller's cancel (carries its cause)
	expiry context.CancelFunc      // the slot deadline's own cancel
	wall   time.Duration

	mu  sync.Mutex
	cur *goja.Runtime // the armed runtime (nil between results)

	armCh    chan *goja.Runtime
	disarmCh chan *goja.Runtime
	done     chan struct{}
	once     sync.Once
}

// startWatcher bounds one job. The deadline is the slot budget from
// now, unless the parent context already ends sooner.
func startWatcher(parent context.Context, lim Limits) *watcher {
	deadline := time.Now().Add(lim.JobBudget)
	// Two layers: the caller's cause-bearing cancel underneath, the slot
	// deadline above it — context.Cause names which one ended the job.
	causeCtx, cancel := context.WithCancelCause(parent)
	ctx, expiry := context.WithDeadlineCause(causeCtx, deadline, ErrSlotDeadline)
	w := &watcher{
		ctx:      ctx,
		cancel:   cancel,
		expiry:   expiry,
		wall:     lim.ResultWall,
		armCh:    make(chan *goja.Runtime, 1),
		disarmCh: make(chan *goja.Runtime, 1),
		done:     make(chan struct{}),
	}
	go w.loop()
	return w
}

func (w *watcher) loop() {
	var timer *time.Timer
	var timerC <-chan time.Time
	// the context's end is handled ONCE: a done channel is forever ready,
	// and re-arming it would spin this goroutine (the batch loop reads
	// the context itself before each result)
	ctxDone := w.ctx.Done()
	for {
		select {
		case rt := <-w.armCh:
			w.mu.Lock()
			w.cur = rt
			w.mu.Unlock()
			// a cancel that landed between the arm and this receive is
			// not lost: the job context is re-read here
			if err := w.ctx.Err(); err != nil {
				rt.Interrupt(w.reason())
			}
			if timer == nil {
				timer = time.NewTimer(w.wall)
			} else {
				timer.Stop()
				timer.Reset(w.wall)
			}
			timerC = timer.C
		case rt := <-w.disarmCh:
			w.mu.Lock()
			if w.cur == rt {
				w.cur = nil
			}
			w.mu.Unlock()
			if timer != nil {
				timer.Stop()
			}
			timerC = nil
		case <-timerC:
			timerC = nil
			w.fire(&interruptReason{kind: KindWall, breach: true,
				msg: "the per-result wall cap is spent", steps: -1})
		case <-ctxDone:
			ctxDone = nil
			w.fire(w.reason())
		case <-w.done:
			if timer != nil {
				timer.Stop()
			}
			return
		}
	}
}

// reason maps the job context's end to its interrupt value.
func (w *watcher) reason() any {
	if errors.Is(context.Cause(w.ctx), ErrSlotDeadline) {
		return &interruptReason{kind: KindDeadline, breach: true,
			msg: "the CPU-pool slot budget is spent"}
	}
	return &cancelCause{cause: context.Cause(w.ctx)}
}

func (w *watcher) fire(v any) {
	w.mu.Lock()
	rt := w.cur
	w.mu.Unlock()
	if rt != nil {
		rt.Interrupt(v)
	}
}

// arm makes rt the interrupt target and starts the wall cap.
func (w *watcher) arm(rt *goja.Runtime) {
	w.armCh <- rt
}

// disarm clears the target. The caller re-reads the runtime's outcome
// itself: an interrupt that raced this call hit a discarded runtime.
func (w *watcher) disarm(rt *goja.Runtime) {
	select {
	case w.disarmCh <- rt:
	default: // a newer arm superseded it; its arm resets the target
	}
}

// ended reports whether the job context is done (the slot budget is
// spent or the caller cancelled): no further result may start.
func (w *watcher) ended() bool { return w.ctx.Err() != nil }

// notRun classifies a result that never started.
func (w *watcher) notRun() error {
	if errors.Is(context.Cause(w.ctx), ErrSlotDeadline) {
		return &Breach{Kind: KindNotRun, Msg: "not run: the CPU-pool slot budget is spent"}
	}
	return &Cancelled{Cause: context.Cause(w.ctx)}
}

func (w *watcher) stop() {
	w.once.Do(func() {
		w.cancel(nil)
		w.expiry()
		close(w.done)
	})
}
