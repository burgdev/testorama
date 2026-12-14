package script

// pool.go — THE CPU POOL (design.md: "worker bound triage.
// detector_cpu_slots, default min(4, GOMAXPROCS), queue priority
// consumer > seed > preview, the preview rate limit (one concurrent per
// org; 429 detector_preview_rate_limited + Retry-After), ErrDetectorBudget
// wiring").
//
// A job waits in its lane for a slot. THE SLOT BUDGET (Limits.JobBudget,
// default 250ms) starts when the slot's worker has GREETED and the job is
// about to be written: a queue wait never counts against a script, and
// neither does the spawn of a cold worker. A NEW CHILD PER JOB put two
// execve of the server binary inside the budget — 33-43ms quiet, 85-193ms
// on a loaded host — so a clean 500-result batch spent 200-272ms and
// tripped the breaker when the host was busy.
//
// THE WARM CHILD. Each slot keeps the child that greeted for it, job over
// job (the spike's long-lived-child assumption). A child is replaced
// only after a death, a kill, a broken wire — or its retirement: RLIMIT_CPU
// is a process-lifetime counter, so a child reports its CPU time with every
// tally and the slot retires it at half its allowance (limits.go), before
// the limit can end a healthy job. A child found dead between jobs is
// reaped and replaced: nothing was in flight, so it is the worker's death,
// not a job's breach.
//
// THE TWO CLOCKS (HIGH-2). The parent's slot deadline and the child's own
// budget are two clocks, and either can fire first: the child's starts
// later (the pipe, the records) and is truncated to whole milliseconds.
// When the PARENT's fires first it cancels the child, and the child used to
// answer `cancelled` — for the result in flight and for every result after
// it — so a slot overrun read as the caller's withdraw and the breaker
// never counted it (a 500 × 0.5ms job, five runs: one CANCELLED:407 ok:93).
// Now the cancel frame names the slot deadline, so the child classifies
// the stop itself, AND the parent settles the answers under its own cause:
// a cancel under ErrSlotDeadline is the slot_deadline breach (in flight)
// and not_run (the rest). A caller's withdraw stays a cancel.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// Class is a job's lane: the consumer's batches above the seed job
// above previews.
type Class uint8

const (
	ClassConsumer Class = iota
	ClassSeed
	ClassPreview
)

// classCount is the number of lanes.
const classCount = 3

func (c Class) String() string {
	switch c {
	case ClassConsumer:
		return "consumer"
	case ClassSeed:
		return "seed"
	case ClassPreview:
		return "preview"
	}
	return fmt.Sprintf("class(%d)", uint8(c))
}

func (c Class) valid() bool { return c < classCount }

// Job is one detector over a batch of results.
type Job struct {
	Code   string
	Inputs []string
	Class  Class
	// Org scopes the preview rate limit (previews only): one preview
	// per org at a time.
	Org string
}

// Batch is a job's answer: one result per input, in order.
type Batch struct {
	Results   []Result
	Stats     Stats
	QueueWait time.Duration // submitted → slot entered (never counts against a script)
	Spawn     time.Duration // slot entered → the worker's greeting; 0 on a warm child (never counts against a script)
	Slot      time.Duration // slot entered → done: the spawn and the job's budget window
	CPU       time.Duration // the worker's CPU time spent on this job (0 when no tally arrived)
	Warm      bool          // served by a child that already greeted for an earlier job
}

// JobError: the job itself is not acceptable (its shape, not its code).
type JobError struct{ Msg string }

func (e *JobError) Error() string { return "detector job: " + e.Msg }

// ErrPoolClosed answers a job submitted to a closed pool.
var ErrPoolClosed = errors.New("the detector pool is closed")

// ErrPoolSaturated answers a job submitted to a full queue.
var ErrPoolSaturated = errors.New("the detector pool's queue is full")

// DefaultWorkers is the pool's default worker count.
func DefaultWorkers() int { return min(4, runtime.GOMAXPROCS(0)) }

// MaxQueued bounds the jobs waiting for a slot.
const MaxQueued = 1024

// Options configures a Pool. Every zero field takes its default.
type Options struct {
	Workers        int           // default DefaultWorkers()
	Limits         Limits        // the budgets every job runs under
	WorkerCommand  []string      // default DefaultWorkerCommand()
	WorkerEnv      []string      // default WorkerEnv()
	StartupTimeout time.Duration // default 10s
}

type outcome struct {
	batch *Batch
	err   error
}

type pending struct {
	job      Job
	ctx      context.Context
	reply    chan outcome
	enqueued time.Time
	dropped  bool // the caller went away while it was still queued
	claimed  bool // a worker took it (under the queue's lock)
	aborted  bool // popped after the pool closed
}

// pqueue is the three-lane priority queue.
type pqueue struct {
	mu     sync.Mutex
	cond   *sync.Cond
	lanes  [classCount][]*pending
	n      int
	closed bool
}

func newPqueue() *pqueue {
	q := &pqueue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

var errQueueClosed = errors.New("queue closed")

func (q *pqueue) push(p *pending) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return errQueueClosed
	}
	if q.n >= MaxQueued {
		return ErrPoolSaturated
	}
	q.lanes[p.job.Class] = append(q.lanes[p.job.Class], p)
	q.n++
	q.cond.Signal()
	return nil
}

// pop takes the head of the highest-priority non-empty lane. After
// close it drains what is left (flagged aborted) and then reports done.
func (q *pqueue) pop() (*pending, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for {
		for lane := 0; lane < classCount; lane++ {
			if len(q.lanes[lane]) == 0 {
				continue
			}
			p := q.lanes[lane][0]
			q.lanes[lane] = q.lanes[lane][1:]
			q.n--
			if p.dropped {
				continue // its caller already left
			}
			p.claimed = true
			if q.closed {
				p.aborted = true
			}
			return p, true
		}
		if q.closed {
			return nil, false
		}
		q.cond.Wait()
	}
}

func (q *pqueue) close() {
	q.mu.Lock()
	q.closed = true
	q.cond.Broadcast()
	q.mu.Unlock()
}

func (q *pqueue) queued() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.n
}

// PoolStats is the pool's tally (observability; the breaker is triage's).
type PoolStats struct {
	Jobs       uint64 // entered a slot
	BreachJobs uint64 // at least one result breached the budget
	Deaths     uint64 // a worker died on its own (the memory or CPU limit, a crash — on a job or between jobs)
	Kills      uint64 // a worker the parent SIGKILLed
	Rejected   uint64 // previews refused by the rate limit
	Spawns     uint64 // workers started (a cold slot, or a replacement)
	Reused     uint64 // jobs served by a warm child
	Retired    uint64 // warm children retired at their CPU allowance
	Queued     int
	Running    int
}

// Pool is the CPU pool. Construct with NewPool; Close it.
type Pool struct {
	limits Limits
	spec   workerSpec
	queue  *pqueue

	poolCtx context.Context
	stop    context.CancelCauseFunc
	wg      sync.WaitGroup

	mu      sync.Mutex
	preview map[string]int // org → previews in flight (queued or running)

	warmMu sync.Mutex
	warm   []*child // each slot's idle child (nil: the slot is cold)

	workers  int
	jobs     atomic.Uint64
	ids      atomic.Uint64
	running  atomic.Int32
	breaches atomic.Uint64
	deaths   atomic.Uint64
	kills    atomic.Uint64
	rejected atomic.Uint64
	spawns   atomic.Uint64
	reused   atomic.Uint64
	retired  atomic.Uint64
}

// NewPool starts the workers.
func NewPool(o Options) (*Pool, error) {
	lim := o.Limits.WithDefaults()
	workers := o.Workers
	if workers <= 0 {
		workers = DefaultWorkers()
	}
	argv := o.WorkerCommand
	if len(argv) == 0 {
		var err error
		if argv, err = DefaultWorkerCommand(); err != nil {
			return nil, &SandboxError{Msg: "this process's executable path", Cause: err}
		}
	}
	env := o.WorkerEnv
	if len(env) == 0 {
		env = WorkerEnv()
	}
	poolCtx, stop := context.WithCancelCause(context.Background())
	p := &Pool{
		limits:  lim,
		workers: workers,
		spec:    workerSpec{Argv: argv, Env: env, StartupTimeout: o.StartupTimeout, Grace: lim.KillGrace},
		queue:   newPqueue(),
		poolCtx: poolCtx,
		stop:    stop,
		preview: map[string]int{},
		warm:    make([]*child, workers),
	}
	for i := range p.warm {
		p.wg.Add(1)
		go p.worker(i)
	}
	return p, nil
}

// warmChild answers a slot's idle child (nil when the slot is cold).
func (p *Pool) warmChild(slot int) *child {
	p.warmMu.Lock()
	defer p.warmMu.Unlock()
	return p.warm[slot]
}

func (p *Pool) setWarm(slot int, c *child) {
	p.warmMu.Lock()
	p.warm[slot] = c
	p.warmMu.Unlock()
}

// Workers answers the pool's worker count.
func (p *Pool) Workers() int { return p.workers }

// Stats answers the tally.
func (p *Pool) Stats() PoolStats {
	return PoolStats{
		Jobs: p.jobs.Load(), BreachJobs: p.breaches.Load(), Deaths: p.deaths.Load(),
		Kills: p.kills.Load(), Rejected: p.rejected.Load(),
		Spawns: p.spawns.Load(), Reused: p.reused.Load(), Retired: p.retired.Load(),
		Queued: p.queue.queued(), Running: int(p.running.Load()),
	}
}

// Run submits a job and waits for its answer.
//
// The error is nil when every result answered within the budget (script
// errors are per result, not the job's); it unwraps to
// ErrDetectorBudget when any result breached the budget (the batch is
// still returned — the healthy results answered; that includes a slot
// overrun, whichever clock — the parent's or the child's — noticed it);
// it is a *Cancelled when the caller's context ended first (no batch if
// nothing ran); it is a *RateLimitedError for a second concurrent
// preview of the same org; and it is a *SandboxError when no worker
// could run at all (it would not start, did not greet in time, or ran
// without its limits) — never a breach: the script is not at fault.
func (p *Pool) Run(ctx context.Context, job Job) (*Batch, error) {
	if !job.Class.valid() {
		return nil, &JobError{Msg: fmt.Sprintf("unknown class %d", uint8(job.Class))}
	}
	if len(job.Inputs) > MaxBatchSize {
		return nil, &JobError{Msg: fmt.Sprintf("%d results in one job; the cap is %d", len(job.Inputs), MaxBatchSize)}
	}
	if job.Class == ClassPreview {
		if !p.reservePreview(job.Org) {
			p.rejected.Add(1)
			return nil, &RateLimitedError{Org: job.Org, RetryAfter: p.limits.JobBudget}
		}
		defer p.releasePreview(job.Org)
	}
	pend := &pending{job: job, ctx: ctx, reply: make(chan outcome, 1), enqueued: time.Now()}
	if err := p.queue.push(pend); err != nil {
		if errors.Is(err, errQueueClosed) {
			return nil, &Cancelled{Cause: ErrPoolClosed}
		}
		return nil, err
	}
	select {
	case o := <-pend.reply:
		return o.batch, o.err
	case <-ctx.Done():
		// still queued: withdraw it; already claimed: its slot run sees
		// this context and answers with it
		p.queue.mu.Lock()
		claimed := pend.claimed
		pend.dropped = true
		p.queue.mu.Unlock()
		if !claimed {
			return nil, &Cancelled{Cause: context.Cause(ctx)}
		}
		o := <-pend.reply
		return o.batch, o.err
	}
}

func (p *Pool) reservePreview(org string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.preview[org] > 0 {
		return false
	}
	p.preview[org] = 1
	return true
}

func (p *Pool) releasePreview(org string) {
	p.mu.Lock()
	delete(p.preview, org)
	p.mu.Unlock()
}

// worker owns one slot: it takes jobs in lane order and hands each a
// child — the warm one from the last job, or a fresh one.
func (p *Pool) worker(slot int) {
	defer p.wg.Done()
	for {
		pend, ok := p.queue.pop()
		if !ok {
			p.retire(slot)
			return
		}
		if pend.aborted {
			pend.reply <- outcome{err: &Cancelled{Cause: context.Cause(p.poolCtx)}}
			continue
		}
		out, warm := p.slotRun(pend, slot)
		p.setWarm(slot, warm)
		pend.reply <- out
	}
}

// retire ends a slot's idle child cleanly (the pool is closing).
func (p *Pool) retire(slot int) {
	c := p.warmChild(slot)
	p.setWarm(slot, nil)
	if c != nil {
		if x := c.finish(); !x.clean() {
			p.tallyDeath(x)
		}
	}
}

// slotRun is one job in one slot. The slot's CHILD comes first — a warm
// one, or a spawn and its greeting — and only then does THE SLOT CLOCK
// start: the spawn is not script time (like a queue wait).
func (p *Pool) slotRun(pend *pending, slot int) (outcome, *child) {
	warm := p.warmChild(slot)
	start := time.Now()
	// two layers: the cause-bearing cancel underneath (the caller's and
	// the pool's), the slot deadline above it — context.Cause names
	// which one ended the job. Until the greeting only the first exists.
	causeCtx, cancel := context.WithCancelCause(pend.ctx)
	defer cancel(nil)
	// the pool closing ends running jobs too
	stopBridge := context.AfterFunc(p.poolCtx, func() { cancel(context.Cause(p.poolCtx)) })
	defer stopBridge()

	p.jobs.Add(1)
	p.running.Add(1)
	defer p.running.Add(-1)
	job := &pend.job
	answer := func(b *Batch, err error) outcome {
		if b != nil {
			b.QueueWait = start.Sub(pend.enqueued)
			b.Slot = time.Since(start)
			if b.Stats.Breaches > 0 {
				p.breaches.Add(1)
			}
		}
		return outcome{batch: b, err: err}
	}

	// the shapes the parent answers alone: no child is woken for them
	// (and the slot's warm child, if any, stays warm)
	switch {
	case len(job.Inputs) == 0:
		return answer(&Batch{}, nil), warm
	case len(job.Code) > p.limits.MaxCodeBytes:
		return answer(allFailed(&Batch{Results: make([]Result, len(job.Inputs))}, &CompileError{
			Msg: fmt.Sprintf("the detector code is %d bytes; the cap is %d", len(job.Code), p.limits.MaxCodeBytes), Line: 1, Col: 1}), nil), warm
	case !utf8.ValidString(job.Code):
		return answer(allFailed(&Batch{Results: make([]Result, len(job.Inputs))}, &CompileError{
			Msg: "the detector code is not valid UTF-8", Line: 1, Col: 1}), nil), warm
	}

	c, spawn, err := p.acquire(causeCtx, warm)
	if err != nil {
		return answer(nil, err), nil // nothing ran: the sandbox failed, or the caller withdrew during the spawn
	}

	// THE SLOT CLOCK starts here: the greeting is in, the job is about
	// to be written.
	deadline := time.Now().Add(p.limits.JobBudget)
	ctx, expiry := context.WithDeadlineCause(causeCtx, deadline, ErrSlotDeadline)
	defer expiry()
	batch, next, err := p.runJob(ctx, c, job, deadline)
	batch.Spawn = spawn
	return answer(batch, err), next
}

// acquire hands the slot a child that has greeted: the warm one, or a
// fresh one. A warm child that went away between jobs is reaped and
// replaced — its death is the worker's, not a job's (nothing was in
// flight). A fresh spawn is bounded by the startup timeout (a
// *SandboxError: the sandbox could not run at all) and by the caller's
// own context (a *Cancelled: nothing ran).
func (p *Pool) acquire(ctx context.Context, warm *child) (*child, time.Duration, error) {
	if warm != nil {
		if !warm.deadWhileIdle() {
			p.reused.Add(1)
			return warm, 0, nil
		}
		x := warm.finish()
		p.tallyDeath(x)
	}
	t0 := time.Now()
	c, err := startChild(ctx, p.spec)
	if err != nil {
		return nil, time.Since(t0), err
	}
	p.spawns.Add(1)
	return c, time.Since(t0), nil
}

// runJob streams one job to a child that has greeted, ends a child
// that does not answer in time, and answers the batch plus the child's
// fate: itself, warm for the next job, or nil (dead, killed, broken, or
// retired).
func (p *Pool) runJob(ctx context.Context, c *child, job *Job, deadline time.Time) (*Batch, *child, error) {
	batch := &Batch{Results: make([]Result, len(job.Inputs)), Warm: c.used}
	c.jobs++
	id := p.ids.Add(1)
	answered := 0
	note := func(r Result) {
		if answered < len(batch.Results) {
			batch.Results[answered] = r
			answered++
		}
	}
	remaining := time.Until(deadline)
	if remaining < time.Millisecond {
		remaining = time.Millisecond
	}
	if err := c.sendJob(id, job, p.limits, remaining); err != nil {
		// the worker went away while the job was being written — reap
		// it (a worker that died on its own must not be counted as a
		// kill: the grace, then SIGKILL only if it is still alive)
		x := c.finish()
		p.tallyDeath(x)
		kind, msg := x.breach()
		return closeBatch(ctx, batch, &answered, false, kind, msg), nil, outcomeError(ctx, batch)
	}

	done := false
	var doneCPU int64
	var grace *time.Timer
	var graceC <-chan time.Time
	var protoErr error
	// the context's end is handled once (a done channel is forever
	// ready): one cancel frame, then the grace
	ctxDone := ctx.Done()
loop:
	for {
		select {
		case rec, ok := <-c.frames:
			if !ok {
				break loop // the worker exited
			}
			if rec.err != nil {
				if !errors.Is(rec.err, io.EOF) {
					protoErr = rec.err
					c.kill()
				}
				break loop
			}
			switch rec.f.Op {
			case opResult:
				if rec.f.Seq >= 0 && rec.f.Seq < len(batch.Results) && rec.f.Seq == answered {
					note(rec.f.resultOf())
				}
			case opDone:
				done = true
				doneCPU = rec.f.CPUms
				break loop
			case opFatal:
				protoErr = fmt.Errorf("%w: %s", errProtocol, rec.f.Msg)
				break loop
			default:
				protoErr = fmt.Errorf("%w: unexpected %q frame", errProtocol, rec.f.Op)
				c.kill()
				break loop
			}
		case <-ctxDone:
			// the slot deadline or the caller's withdraw: ask first —
			// the child's own interrupt answers in microseconds for
			// anything the VM can reach. The frame names which one it
			// is, so the child answers a breach or a cancel accordingly.
			ctxDone = nil
			c.cancel(id, ctx)
			if grace == nil {
				grace = time.NewTimer(p.limits.KillGrace)
				graceC = grace.C
			}
		case <-graceC:
			c.kill() // a native call the interrupt cannot reach
			break loop
		}
	}
	if grace != nil {
		grace.Stop()
	}
	if done && protoErr == nil && answered != len(batch.Results) {
		// it tallied a job it did not answer: the wire's contract is broken
		protoErr = fmt.Errorf("%w: the worker tallied %d results but answered %d", errProtocol, len(batch.Results), answered)
		c.kill()
	}

	// THE SETTLEMENT (HIGH-2). Under the parent's own slot deadline a
	// `cancelled` answer is the budget being spent, whatever clock the
	// child blamed: the breaker must count it.
	if errors.Is(context.Cause(ctx), ErrSlotDeadline) {
		settleDeadlineCancels(batch, answered)
	}

	// the child's fate: warm again only if it tallied the whole job on a
	// whole wire and nobody killed it.
	switch {
	case protoErr != nil:
		x := c.finish()
		p.tallyDeath(x)
		kind, msg := x.breach()
		batch = closeBatch(ctx, batch, &answered, done, kind, msg)
		return batch, nil, errors.Join(outcomeError(ctx, batch), &SandboxError{Msg: protoErr.Error(), Detail: x.head()})
	case !done:
		// the results that never got an answer: the first was in flight
		// when the worker ended, the rest never started
		x := c.finish() // a finished worker exits on its own; a killed one is reaped
		if !x.clean() {
			p.tallyDeath(x)
		}
		kind, msg := KindCrash, "the worker exited before it answered"
		if !x.clean() {
			kind, msg = x.breach()
		}
		batch = closeBatch(ctx, batch, &answered, false, kind, msg)
		return batch, nil, outcomeError(ctx, batch)
	}
	batch = closeBatch(ctx, batch, &answered, true, "", "")
	err := outcomeError(ctx, batch)
	c.used = true
	batch.CPU = time.Duration(doneCPU-c.cpuBase) * time.Millisecond
	c.cpuBase = doneCPU
	if c.retiring(doneCPU) {
		x := c.finish()
		if !x.clean() {
			p.tallyDeath(x)
		}
		p.retired.Add(1)
		return batch, nil, err
	}
	return batch, c, err
}

// settleDeadlineCancels turns the `cancelled` answers a child gave under
// the parent's slot deadline into the breaches they are: the first (the
// result in flight when the parent cancelled) is the slot_deadline
// breach, every later one never started. Results that answered anything
// else are not touched, and so is anything past `answered`.
func settleDeadlineCancels(b *Batch, answered int) {
	inFlight := true
	for i := 0; i < answered && i < len(b.Results); i++ {
		if !errors.Is(b.Results[i].Err, ErrCancelled) {
			continue
		}
		if inFlight {
			b.Results[i].Err = &Breach{Kind: KindDeadline, Msg: "the CPU-pool slot budget is spent", Wall: b.Results[i].Wall}
			inFlight = false
		} else {
			b.Results[i].Err = &Breach{Kind: KindNotRun, Msg: "not run: the CPU-pool slot budget is spent", Wall: b.Results[i].Wall}
		}
	}
}

func (p *Pool) tallyDeath(x exitInfo) {
	if x.killed {
		p.kills.Add(1)
	} else {
		p.deaths.Add(1)
	}
}

// closeBatch classifies the results that never got an answer. The
// first of them was in flight when the worker ended; the rest never
// started. A caller's withdraw is nobody's breach; the slot deadline
// is. `done` names whether the worker tallied the job, `kind`/`msg` how
// it ended (empty while it still answered).
func closeBatch(ctx context.Context, b *Batch, answered *int, done bool, kind Kind, msg string) *Batch {
	for i := *answered; i < len(b.Results); i++ {
		switch {
		case ctx.Err() != nil && !errors.Is(context.Cause(ctx), ErrSlotDeadline):
			b.Results[i].Err = &Cancelled{Cause: context.Cause(ctx)}
		case i == *answered && !done && kind != "":
			b.Results[i].Err = &Breach{Kind: kind, Msg: msg}
		default:
			b.Results[i].Err = &Breach{Kind: KindNotRun, Msg: "not run: the CPU-pool slot budget is spent before it started"}
		}
	}
	b.Stats = Stats{}
	for _, r := range b.Results {
		b.Stats.add(r)
	}
	return b
}

// outcomeError is the job-level error a finished batch carries.
func outcomeError(ctx context.Context, b *Batch) error {
	var errs []error
	if b.Stats.Breaches > 0 {
		first := ""
		for _, r := range b.Results {
			if IsBreach(r.Err) {
				first = r.Err.Error()
				break
			}
		}
		errs = append(errs, fmt.Errorf("%w: %d of %d results (%s)", ErrDetectorBudget, b.Stats.Breaches, len(b.Results), first))
	}
	if b.Stats.Cancelled > 0 {
		errs = append(errs, &Cancelled{Cause: context.Cause(ctx)})
	}
	return errors.Join(errs...)
}

func allFailed(b *Batch, err error) *Batch {
	for i := range b.Results {
		b.Results[i] = Result{Err: &ScriptError{Kind: KindCompile, Msg: err.Error(), Repeat: i > 0}}
	}
	b.Stats.ScriptErrors = len(b.Results)
	return b
}

// Close refuses new jobs, ends the running ones, waits for them, and
// lets every slot's warm child exit.
func (p *Pool) Close() error {
	p.queue.close()
	p.stop(ErrPoolClosed)
	p.wg.Wait()
	return nil
}
