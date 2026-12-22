// Job registry (spec 09 "Background jobs — unified model"): every recurring
// maintenance job runs through ONE registry inside `testorama serve` (when
// the role set includes worker), behind a DB lease claimed with a
// heartbeat. A second serve against the same DB simply doesn't run jobs —
// accidental double-scheduling is impossible by construction. Ops teams
// that prefer central scheduling run `testorama job run <name>` on their
// own cadence instead (interval: 0 disables the in-process schedule; the
// CLI one-shot stays first-class).
package ops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/obs"
)

// jobBusyAttempts / jobBusyPause bound the in-place busy retry around a
// job pass (fix-b5-quick B5-04): attempt 1 plus 2 restarts, each after an
// exponentially growing pause — busy_timeout absorbs the transient
// window, the retry only fires when a sibling writer (typically ingest)
// held the write lock past it. Package vars so tests can shrink them.
var (
	jobBusyAttempts = 3
	jobBusyPause    = 100 * time.Millisecond
)

// jobReleaseTimeout bounds the lease's release at the end of a run — a
// context DETACHED from the loop's cancellation (fix-job-lease-lifetime):
// the write pool's own busy timeout (db.SQLiteBusyTimeout: no wait the
// pool would itself pay is cut — SQLite gives up at it with an error,
// which is logged) plus the family's five seconds (the one-shot's
// advisory unlock, the session store's detached writes), so a hung pool
// still cannot pin the loop's goroutine. It binds EVERY release — a
// completed run's as much as a removed one's or a shutdown's. A package
// var so a test can shrink it.
var jobReleaseTimeout = db.SQLiteBusyTimeout + 5*time.Second

// Job names (spec 09 registry table).
const (
	JobGC         = "gc"          // GC + retention ladder purge (maintenance window, default daily)
	JobAuditPrune = "audit-prune" // audit_log retention (180 d default, 1 h cadence)
	JobQuota      = "quota"       // blob-ledger reconcile + byte quotas (usage gauges hourly, enforcement oldest-first)
)

// ErrUnknownJob names an unregistered job (CLI exit path).
var ErrUnknownJob = errors.New("unknown job")

// DefaultJobIntervals are the spec-09 cadences (quota: add-storage-quotas
// — hourly, so usage gauges and the soft-limit flag stay fresh between
// the daily gc windows; enforcement itself is ledger-only and cheap).
const (
	DefaultGCInterval         = 24 * time.Hour
	DefaultAuditPruneInterval = time.Hour
	DefaultQuotaInterval      = time.Hour
)

// parseClock parses a 24h "HH:MM" wall-clock time (the job anchor).
func parseClock(s string) (hour, min int, err error) {
	h, m, found := strings.Cut(s, ":")
	if !found {
		return 0, 0, fmt.Errorf("ops: %q must be HH:MM (24h, local)", s)
	}
	hour, err1 := strconv.Atoi(h)
	min, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hour < 0 || hour > 23 || min < 0 || min > 59 {
		return 0, 0, fmt.Errorf("ops: %q must be HH:MM (24h, local)", s)
	}
	return hour, min, nil
}

// nextWindow returns the first run slot strictly after now for a job
// anchored at hour:min local: the next occurrence of that wall-clock
// time, then every interval after the anchored slot. Downtime skips
// missed windows (the loop advances whole intervals — no burst replay).
// Advancing in absolute duration means a DST shift can move sub-daily
// slots by an hour; accepted for a maintenance-window knob. interval
// must be positive (loop only schedules jobs with Interval > 0); a
// non-positive value is defensively floored to avoid a hang.
func nextWindow(now time.Time, hour, min int, interval time.Duration) time.Time {
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	n := now.Local()
	next := time.Date(n.Year(), n.Month(), n.Day(), hour, min, 0, 0, n.Location())
	for !next.After(n) {
		next = next.Add(interval)
	}
	return next
}

// Job is one registered maintenance unit. Run returns a JSON-serializable
// summary for the audit row, the job.finished outbox event and the CLI
// printout; a non-nil error marks the run failed (outcome "error").
type Job struct {
	Name string
	// Interval schedules the in-process loop; 0 = CLI one-shot only
	// (spec 09: central scheduling via cron/CronJob + `job run`).
	Interval time.Duration
	// Anchor pins an interval-scheduled job to a wall-clock time
	// ("HH:MM", 24h, local): the first run lands on the next occurrence
	// of that time, later runs every Interval after the anchored slot —
	// the spec-09 maintenance-window semantics (gc: daily 02:00).
	// Empty = plain interval schedule from Start.
	Anchor string
	// RunOnStart fires the job shortly after Start (boot pass — e.g.
	// audit-prune ages out a long-down deployment immediately).
	RunOnStart bool
	// QuietWhen reports whether an OK run with this summary is a no-op
	// pass that deserves NO job.run audit row (the audit-noise law,
	// add-audit-followups: the 30 s schedule.tick audited ~2.9k due=0
	// rows/day of clock noise). Failures ALWAYS audit (runErr bypasses
	// the predicate); the job.finished event still fires either way —
	// the outbox is windowed and metrics-fed, the audit log is not.
	// Nil = audit every run.
	QuietWhen func(summary map[string]any) bool
	Run       func(ctx context.Context) (map[string]any, error)
}

// Registry owns the job set and the lease mechanics.
type Registry struct {
	d        *db.DB
	instance string // lease owner id (worker identity)
	leaseTTL time.Duration
	beat     time.Duration
	log      *slog.Logger
	metrics  *obs.Metrics // optional
	now      func() time.Time

	mu   sync.Mutex
	jobs map[string]Job
	// dyn tracks per-job cancels for jobs started through EnsureJob
	// (the hot-reload lane): RemoveJob cancels the loop and unregisters.
	dyn map[string]func()
	// inflight is the registry-local set of the job names whose RunOnce is
	// in flight (fix-job-owner-arm-same-instance), keyed by NAME and
	// guarded by mu: a name enters it in the same critical section that
	// finds it absent, before any claim, and leaves it when RunOnce
	// returns (the deferred drain) — one run of a job at a time per
	// registry, whatever the caller. The lease's row cannot tell two runs
	// of one owner apart (its owner arm hands the SAME registry its own
	// live lease); this set can.
	inflight map[string]struct{}
}

// RegistryOptions tunes lease mechanics (tests inject short TTLs / clocks).
type RegistryOptions struct {
	// InstanceID is the lease owner the registry writes to the jobs row —
	// its identity, a ULID minted once per registry when unset. It names
	// ONE live registry: the claim's owner arm (`OR jobs.owner =
	// excluded.owner`) hands any registry carrying the SAME id its own live
	// lease, and the in-flight set is registry-local (it cannot see across
	// two registries) — two live registries over one database never share it.
	InstanceID string
	LeaseTTL   time.Duration // default 2m
	Now        func() time.Time
	Log        *slog.Logger
	Metrics    *obs.Metrics
}

// NewRegistry builds an empty registry bound to the DB.
func NewRegistry(d *db.DB, opts RegistryOptions) *Registry {
	if opts.LeaseTTL <= 0 {
		opts.LeaseTTL = 2 * time.Minute
	}
	if opts.InstanceID == "" {
		opts.InstanceID = ids.New()
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	return &Registry{
		d:        d,
		instance: opts.InstanceID,
		leaseTTL: opts.LeaseTTL,
		beat:     opts.LeaseTTL / 3,
		log:      opts.Log,
		metrics:  opts.Metrics,
		now:      opts.Now,
		jobs:     map[string]Job{},
		dyn:      map[string]func(){},
		inflight: map[string]struct{}{},
	}
}

// Register adds jobs (duplicate names are a programming error).
func (r *Registry) Register(js ...Job) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, j := range js {
		if err := validateJob(j); err != nil {
			return err
		}
		if _, dup := r.jobs[j.Name]; dup {
			return fmt.Errorf("ops: job %q already registered", j.Name)
		}
		r.jobs[j.Name] = j
	}
	return nil
}

// validateJob applies the per-job registration rules.
func validateJob(j Job) error {
	if j.Name == "" || j.Run == nil {
		return fmt.Errorf("ops: job %+v needs a name and a Run", j.Name)
	}
	if j.Anchor != "" {
		if _, _, err := parseClock(j.Anchor); err != nil {
			return fmt.Errorf("ops: job %q: %w", j.Name, err)
		}
	}
	return nil
}

// Jobs snapshots the registered job set (CLI `job list`, tests).
func (r *Registry) Jobs() []Job {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Job, 0, len(r.jobs))
	for _, j := range r.jobs {
		out = append(out, j)
	}
	return out
}

// Start testRuns one goroutine per job with an in-process interval; jobs
// with Interval 0 (CLI-only) are skipped. Every tick goes through the DB
// lease, so any number of workers may run Start concurrently — exactly one
// executes each job. RunOnStart boot passes are staggered: the
// alphabetically i-th RunOnStart job waits (5 + 10·i) seconds, so
// co-registered boot passes (audit-prune, quota) spread over the boot
// window instead of stampeding the DB lease together.
func (r *Registry) Start(ctx context.Context) {
	r.mu.Lock()
	jobs := make([]Job, 0, len(r.jobs))
	for _, j := range r.jobs {
		if j.Interval > 0 {
			if _, dynamic := r.dyn[j.Name]; !dynamic {
				jobs = append(jobs, j) // EnsureJob already runs its own loop
			}
		}
	}
	r.mu.Unlock()
	for _, j := range jobs {
		go r.loop(ctx, j, bootSlots(jobs)[j.Name])
	}
}

// EnsureJob registers j and starts its loop immediately — the hot-reload
// lane for jobs discovered after Start (volume mappings, spec 05).
// Idempotent: a job already registered (statically or ensured) is left
// untouched — its running loop keeps owning it. Interval must be positive
// (dynamically discovered jobs are always scheduled; CLI-only jobs go
// through Register before Start). The loop runs on a child context so
// RemoveJob can stop this job alone.
func (r *Registry) EnsureJob(ctx context.Context, j Job) error {
	if err := validateJob(j); err != nil {
		return err
	}
	if j.Interval <= 0 {
		return fmt.Errorf("ops: EnsureJob %q needs a positive interval (dynamically discovered jobs are scheduled)", j.Name)
	}
	r.mu.Lock()
	if _, dup := r.jobs[j.Name]; dup {
		r.mu.Unlock()
		return nil
	}
	jctx, cancel := context.WithCancel(ctx)
	r.jobs[j.Name] = j
	r.dyn[j.Name] = cancel
	r.mu.Unlock()
	go r.loop(jctx, j, 0)
	return nil
}

// RemoveJob stops a dynamically ensured job: its loop context is
// cancelled — aborting an in-flight run (the run's context is the loop's
// child) — and the job leaves the registry, so later RunOnce calls report
// it unknown. The aborted run's RunOnce then ATTEMPTS the lease's release
// under a context of its own (detached from the cancellation, bounded by
// jobReleaseTimeout): another worker may claim the job at its next tick
// when it lands; a worker that crashed mid-run, or a release that did not
// land, is covered by the lease's expiry. A run inside a step BLIND to its
// context lingers, and its name stays in the in-flight set until that
// RunOnce returns: a job re-ensured under the same name in the meantime
// (internal/live/volume.go) answers skipped at its boot pass and starts at
// its loop's next tick once the old run has left — never beside it.
// Unknown names and statically registered jobs (pre-Start Register) are a
// no-op — statics have no per-job cancel.
func (r *Registry) RemoveJob(name string) {
	r.mu.Lock()
	cancel, ok := r.dyn[name]
	if ok {
		delete(r.dyn, name)
		delete(r.jobs, name)
	}
	r.mu.Unlock()
	if ok {
		cancel()
	}
}

// bootSlots assigns each RunOnStart job its boot-pass delay: the
// alphabetically i-th RunOnStart job waits (5 + 10·i) seconds — audit-prune
// keeps the base 5 s, later registrations (quota) land on their own slot,
// and co-registered boot passes never stampede the DB lease together.
func bootSlots(jobs []Job) map[string]time.Duration {
	var names []string
	for _, j := range jobs {
		if j.RunOnStart {
			names = append(names, j.Name)
		}
	}
	sort.Strings(names)
	slots := make(map[string]time.Duration, len(names))
	for i, n := range names {
		slots[n] = time.Duration(5+10*i) * time.Second
	}
	return slots
}

func (r *Registry) loop(ctx context.Context, j Job, bootDelay time.Duration) {
	if j.RunOnStart {
		// Staggered boot pass (slot from Start): a fleet of workers
		// restarted together must not stampede the maintenance lock at t=0.
		select {
		case <-ctx.Done():
			return
		case <-time.After(bootDelay):
		}
		if r.runOnceLogged(ctx, j) {
			return
		}
	}
	// Anchored jobs (spec 09 maintenance window) wait for the next
	// wall-clock slot instead of ticking from Start; plain jobs keep the
	// interval ticker semantics.
	ah, am := -1, 0
	if j.Anchor != "" {
		if h, m, err := parseClock(j.Anchor); err == nil { // validated at Register
			r.log.Info("job anchored to wall-clock window", "job", j.Name, "at", j.Anchor,
				"interval", j.Interval.String())
			ah, am = h, m
		}
	}
	for {
		wait := j.Interval
		if ah >= 0 {
			wait = time.Until(nextWindow(time.Now(), ah, am, j.Interval))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
			// A tick racing the cancel (select picks randomly among ready
			// cases) must not fire a RunOnce into an already-dead context —
			// RemoveJob / shutdown owns the exit.
			if ctx.Err() != nil {
				return
			}
			if r.runOnceLogged(ctx, j) {
				return
			}
		}
	}
}

// runOnceLogged runs one job pass and reports whether the job's loop
// must STOP: a closed pool is terminal ("sql: database is closed" never
// recovers in-process — in production the process is going away; in
// tests a harness closed the DB under a running registry). One loud
// line, the loop exits — the same closed-DB doctrine the tracker plane
// and live manager apply, so a registry outliving its DB logs once per
// job instead of once per tick forever (review fix round).
func (r *Registry) runOnceLogged(ctx context.Context, j Job) (stop bool) {
	if _, err := r.RunOnce(ctx, j.Name); err != nil {
		if closedDBErr(err) {
			r.log.Error("job loop stopping: database is closed", "job", j.Name, "err", err.Error())
			return true
		}
		r.log.Error("job failed", "job", j.Name, "err", err.Error())
	}
	return false
}

// closedDBErr reports whether err is database/sql's closed-pool
// sentinel (unexported, matched by message — pool-level, every driver).
// Twin of the tracker plane's closedDB (internal/tracker/plane.go).
func closedDBErr(err error) bool {
	return err != nil && strings.Contains(err.Error(), "database is closed")
}

// RunOnce claims the lease, runs the job under a heartbeat, records the
// audit row + job.finished event + metrics, and releases the lease. It
// returns (summary, nil) when the claim was skipped — not an error — and
// the run outcome otherwise. The skip has two causes: another worker's
// live lease (the claim refused) and, before any claim at all, a run of
// this job already in flight in THIS registry (the in-flight set,
// fix-job-owner-arm-same-instance).
func (r *Registry) RunOnce(ctx context.Context, name string) (map[string]any, error) {
	r.mu.Lock()
	j, ok := r.jobs[name]
	r.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("%w: %q (known: %v)", ErrUnknownJob, name, r.jobNames())
	}
	// The registry-local in-flight set (fix-job-owner-arm-same-instance):
	// ONE run of a job at a time on one registry, whatever the caller —
	// the loop's tick, the remote import's enqueue goroutine beside its
	// EnsureJob loop, the scheduled fire's goroutine, an embedder's manual
	// call. The lease's predicate cannot say it: its owner arm
	// (`OR jobs.owner = excluded.owner`, (*db.DB).ClaimJob) hands a
	// registry its OWN live lease, and the owner is the registry's
	// instance id — the same value for every run it starts — so two
	// RunOnce calls of one name ran beside each other (the probe: two
	// imports of one remote tearing one state, twice the rows, two runs
	// in flight). The check comes BEFORE the claim and IS the entry —
	// one critical section under the registry's lock (lock, check, mark,
	// unlock): a name found absent is marked before the lock opens, so
	// of two racing calls exactly one enters and the other answers the
	// skipped summary here; a skip writes NOTHING (no claim: the row's
	// runs unadvanced, the lease not re-stamped, no audit row, no event).
	// A check after the claim would leave the arm's write on the row and
	// hand the run's stamp to a refusal; a check in one critical section
	// and the mark in another would let both racing calls pass.
	if !r.enterInflight(name) {
		return map[string]any{"job": name, "outcome": "skipped"}, nil
	}
	// The name leaves the set when RunOnce RETURNS — on every path: the
	// completion, the lost-lease abort, a failed claim, a panic's unwind
	// — so the set never leaks and the next tick after the run's exit
	// claims and runs as before. The span is the WHOLE RunOnce, the
	// release's wait and the record's writes included: a tick that fires
	// while a removed run is still closing its RunOnce skips (the
	// disposed-run re-ensure: SKIP, not wait — the job starts at the
	// loop's next tick once the old run has left).
	defer r.leaveInflight(name)
	leaseUntil, claimed, err := r.d.ClaimJob(ctx, name, r.instance, r.leaseTTL, r.now)
	if err != nil {
		return nil, err
	}
	if !claimed {
		return map[string]any{"job": name, "outcome": "skipped"}, nil
	}

	// The stamp this run last wrote: the claim's, then each renewal's —
	// stored by the heartbeat goroutine, read after wg.Wait() (stable
	// then) — the value the release compares (ReleaseJob is run-scoped).
	var lease atomic.Int64
	lease.Store(leaseUntil)
	// Heartbeat keeps the lease alive for long runs; a lost lease (stolen
	// after expiry — a partitioned worker) cancels the run.
	runCtx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		t := time.NewTicker(r.beat)
		defer t.Stop()
		for {
			select {
			case <-runCtx.Done():
				return
			case <-t.C:
				until, ok, err := r.d.HeartbeatJob(ctx, name, r.instance, r.leaseTTL, r.now)
				if ok {
					lease.Store(until)
				}
				if err != nil || !ok {
					if !ok {
						// The error rides along (fix-job-lease-lifetime): a lost
						// lease (the row names another, or its stamp is gone — the
						// write succeeded and matched no row: err nil) and a failed
						// renewal write (a cancelled context, a lock past the busy
						// timeout) read apart in the log.
						r.log.Warn("job lease lost — aborting run", "job", name, "err", err)
					}
					cancel()
					return
				}
			}
		}
	}()

	start := r.now()
	// B5-04 (fix-b5-quick): lock contention against ingest is NORMAL for
	// jobs on the write pool (the 8-parallel burst showed state-snapshot
	// and analytics failing BUSY — block-5-evidence §2.3). Retry the
	// whole pass in place, still under this lease + heartbeat; jobs are
	// tick-shaped and idempotent, so a restart converges. Package vars so
	// tests can shrink the pauses.
	summary, runErr := db.RetryOnBusy(runCtx, jobBusyAttempts, jobBusyPause, func() (map[string]any, error) {
		return j.Run(runCtx)
	})
	cancel()
	wg.Wait()
	duration := r.now().Sub(start)

	outcome := "ok"
	if runErr != nil {
		outcome = "error"
		if db.IsSQLiteBusy(runErr) {
			// Residual contention after the retry budget: a warn-class
			// state the next tick retries naturally — recorded with its own
			// outcome label so operators size contention without paging on
			// it as an error.
			outcome = "busy"
			r.log.Warn("job deferred: storage busy (next tick retries)",
				"job", name, "err", runErr.Error())
		}
	}
	if summary == nil {
		summary = map[string]any{}
	}
	summary["job"] = name
	summary["outcome"] = outcome
	summary["duration_ms"] = duration.Milliseconds()

	// Observability, each best-effort: a failed audit/event write must
	// never fail (or mask) the job's own outcome.
	_ = r.d.FinishJob(ctx, name, r.instance, outcome, duration)
	// The release outlives the loop's cancellation (fix-job-lease-lifetime):
	// under a context DETACHED from ctx — its values kept, its cancellation
	// dropped (the family's shape: the one-shot's advisory unlock) — and
	// bounded by jobReleaseTimeout; synchronous, here, so it is ordered
	// before the record and is a fact the moment RunOnce returns. A
	// removal's or a shutdown's cancellation no longer leaves the lease to
	// expire (up to TTL + margin before the next worker's claim). The
	// bound binds every release, never conditioned on the cancellation (a
	// check-then-act race that would reopen the cancelled case); a release
	// that cannot land within it is logged ONCE and the expiry covers that
	// handover. The record below keeps ctx: its contract is best-effort.
	rctx, rcancel := context.WithTimeout(context.WithoutCancel(ctx), jobReleaseTimeout)
	defer rcancel()
	if err := r.d.ReleaseJob(rctx, name, r.instance, lease.Load()); err != nil {
		r.log.Warn("job lease release failed: the expiry covers the handover", "job", name, "err", err.Error())
	}
	r.recordRun(ctx, j, outcome, duration, summary, runErr)
	r.metrics.JobFinishedEvent(name, outcome, duration.Seconds())
	if runErr != nil {
		return summary, runErr
	}
	return summary, nil
}

// enterInflight is the in-flight set's atomic step: under the registry's
// lock, a name already present reports false (RunOnce answers skipped);
// an absent one is marked and reports true. The check and the entry are
// the SAME critical section — there is no window between finding the
// name absent and marking it.
func (r *Registry) enterInflight(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, running := r.inflight[name]; running {
		return false
	}
	r.inflight[name] = struct{}{}
	return true
}

// leaveInflight removes the name from the in-flight set — RunOnce's
// deferred drain, the last thing before it returns to its caller.
func (r *Registry) leaveInflight(name string) {
	r.mu.Lock()
	delete(r.inflight, name)
	r.mu.Unlock()
}

func (r *Registry) jobNames() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.jobs))
	for n := range r.jobs {
		out = append(out, n)
	}
	return out
}

// recordRun writes the spec-09 per-run pair: one audit_log row and one
// job.finished event_outbox row (operators alert on job.gc.finished
// {deleted=…}). Both best-effort by design. The audit row is SKIPPED
// for a quiet no-op pass (j.QuietWhen on an OK run — the audit-noise
// law, add-audit-followups; the event still lands, see Job.QuietWhen).
func (r *Registry) recordRun(ctx context.Context, j Job, outcome string, dur time.Duration, summary map[string]any, runErr error) {
	name := j.Name
	payload, err := json.Marshal(summary)
	if err != nil {
		payload = []byte(`{"job":"` + name + `","outcome":"unserializable"}`)
	}
	e := events.New(events.JobFinished, "", "", summary)
	if _, err := r.d.Write.ExecContext(ctx, r.d.Rebind(`
		INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, ?, ?, ?, ?)`),
		e.ID, e.ProjectID, e.Type, e.ProjectID, e.TestRunID, e.Actor, payload, e.CreatedAt); err != nil {
		r.log.Error("job: event write failed", "job", name, "err", err.Error())
	}
	if runErr == nil && j.QuietWhen != nil && j.QuietWhen(summary) {
		return // quiet no-op pass: no audit row (the law above)
	}
	newVal := string(payload)
	if runErr != nil {
		newVal = fmt.Sprintf(`{"error":%q}`, runErr.Error())
	}
	if _, err := r.d.Write.ExecContext(ctx, r.d.Rebind(`
		INSERT INTO audit_log (id, actor, action, target, old_value, new_value, source_ip, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`),
		ids.New(), "system", "job.run", name, "", newVal, "", r.now().UnixMilli()); err != nil {
		r.log.Error("job: audit write failed", "job", name, "err", err.Error())
	}
}
