// Usage freshness (openspec fix-usage-freshness): the throttled
// usage-recompute listener on testrun.finished.
//
// OWNER LAW (throttle, never reset-debounce): "Should not reset, just
// dont run multiple. But with reset it would never update if i have
// many test runs coming." A reset-on-every-finish debounce would starve
// the storage view forever under sustained CI traffic; the throttle
// fires at most once per window and never starves:
//
//  1. the FIRST finish observed in a quiet period arms a recompute at
//     window-start + window;
//  2. later finishes while armed do NOTHING — the armed recompute
//     already covers them (no reset, no delay);
//  3. a finish landing around a fire (observed by the next poll, after
//     the fire consumed the armed state) arms exactly ONE follow-up,
//     grid-anchored to last-fire + window — sustained traffic fires at
//     every window boundary;
//  4. never more than one recompute per window, never concurrent: the
//     state machine advances only inside Tick, and the job runs behind
//     the registry's DB lease (one executor per database at a time).
//
// The trigger is the event_outbox tail — the same source the SSE tailer
// reads (internal/live). Every finish path (ingest's explicit and
// implicit-batch finishes, the live finisher's timeout) writes a
// testrun.finished row, so tailing the outbox observes them all with
// zero coupling to any producer. The cursor seeds at the current outbox
// MAX(id) on the first pass (the live tailer's initCursor doctrine):
// history that predates the listener is the hourly analytics job's
// territory, never replayed here.
//
// The window knob is TESTORAMA_USAGE_REFRESH_DEBOUNCE (Go duration,
// default 60s; "0" disables the listener — the hourly analytics job
// stays the idle-period floor). The env NAME keeps the proposal's
// "debounce" wording; the SEMANTICS are the owner's throttle above.
//
// Registration is the state-snapshot pattern (internal/snapshot/job.go):
// a registry job at a poll cadence whose Run is one Tick — the DB lease
// is the single-writer guard across worker processes (each process's
// in-memory window state only ever advances under the lease, the same
// accepted semantics as the snapshot debouncer's pending map). Quiet
// passes (no recompute this tick) write no audit row (QuietWhen, the
// audit-noise law); one audit row + job.finished event lands per actual
// recompute, so audit volume equals recompute volume (≤ 1/window). The
// recompute itself is the existing RecomputeUsageRollup — the same verb
// the analytics job and the manual refresh verb run (178ms measured at
// the owner shape), idempotent by construction.
package ops

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
)

// JobUsageRefresh is the registry job name (audit rows, job.finished
// events, `testorama job run usage-refresh` for operators).
const JobUsageRefresh = "usage-refresh"

// DefaultUsageRefreshWindow is the throttle window: a finish settles
// into a usage recompute at most one window later (the owner's "1
// minute or so").
const DefaultUsageRefreshWindow = 60 * time.Second

// UsageRefreshPollInterval is the tick cadence (the state-snapshot
// job's cadence): a finish is observed within one interval, so the
// recompute lands at most window + one interval after the first finish.
const UsageRefreshPollInterval = 15 * time.Second

// UsageRefreshWindowFromEnv resolves TESTORAMA_USAGE_REFRESH_DEBOUNCE
// (Go duration, default 60s; "0" disables the listener — the hourly
// analytics job remains the usage floor). Malformed values fail loudly
// (boot-time validation, like the other TESTORAMA_* knobs).
func UsageRefreshWindowFromEnv(getenv func(string) string) (time.Duration, error) {
	v := os.Getenv("TESTORAMA_USAGE_REFRESH_DEBOUNCE")
	if getenv != nil {
		v = getenv("TESTORAMA_USAGE_REFRESH_DEBOUNCE")
	}
	if v == "" {
		return DefaultUsageRefreshWindow, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("ops: TESTORAMA_USAGE_REFRESH_DEBOUNCE must be a non-negative duration, got %q", v)
	}
	return d, nil
}

// UsageRefresher is the throttled recompute listener. The state machine
// (cursor / armed / fireAt / lastFire) advances only inside Tick;
// Tick is synchronous (the recompute runs inline), so one refresher
// never overlaps recomputes with itself, and the registry lease keeps
// one executor per database across worker processes.
type UsageRefresher struct {
	d      *db.DB
	window time.Duration
	now    func() time.Time
	log    *slog.Logger
	// recompute is the verb (default: RecomputeUsageRollup, returning
	// the fresh rollup's as-of stamp); tests inject a counter.
	recompute func(ctx context.Context, now time.Time) (asOf int64, err error)

	mu       sync.Mutex
	seeded   bool
	cursor   string    // last-seen testrun.finished outbox id
	armed    bool      // a recompute is scheduled at fireAt
	fireAt   time.Time // fixed once armed — never reset by later finishes
	lastFire time.Time // the previous fire's slot (the follow-up grid anchor)
}

// UsageRefreshOptions tunes the listener (tests inject clock + verb).
type UsageRefreshOptions struct {
	Now       func() time.Time
	Log       *slog.Logger
	Recompute func(ctx context.Context, now time.Time) (asOf int64, err error)
}

// NewUsageRefresher builds the listener. window must be positive — the
// registration layer skips the job entirely when the knob disables it
// (window 0), so a non-positive window here is a programming error and
// Tick degrades to a quiet no-op rather than firing hot.
func NewUsageRefresher(d *db.DB, window time.Duration, opts UsageRefreshOptions) *UsageRefresher {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	rc := opts.Recompute
	if rc == nil {
		rc = func(ctx context.Context, now time.Time) (int64, error) {
			ru, err := RecomputeUsageRollup(ctx, d, now)
			if err != nil || ru == nil {
				return 0, err
			}
			return ru.AsOf, nil
		}
	}
	return &UsageRefresher{d: d, window: window, now: opts.Now, log: opts.Log, recompute: rc}
}

// Tick is one poll pass — the registry job's Run (and the `job run
// usage-refresh` verb). It seeds the outbox cursor on the first pass,
// polls for testrun.finished rows past the cursor, arms/keeps the
// throttle state, and fires the recompute inline when the armed slot is
// due. The returned map is the job summary (audit row + job.finished
// payload): quiet passes report recomputed=false (no audit row).
func (u *UsageRefresher) Tick(ctx context.Context) (map[string]any, error) {
	summary := map[string]any{"finishes": int64(0), "recomputed": false}
	if u.window <= 0 {
		return summary, nil // disabled refresher (registration normally omits it)
	}
	now := u.now()

	u.mu.Lock()
	seeded, cursor := u.seeded, u.cursor
	u.mu.Unlock()
	if !seeded {
		max, err := u.seedCursor(ctx)
		if err != nil {
			return summary, fmt.Errorf("usage refresh: cursor seed: %w", err)
		}
		u.mu.Lock()
		u.seeded, u.cursor = true, max
		u.mu.Unlock()
		return summary, nil // pre-listener history is the hourly job's, never replayed
	}

	n, maxID, err := u.pollFinishes(ctx, cursor)
	if err != nil {
		return summary, fmt.Errorf("usage refresh: outbox poll: %w", err)
	}
	if n > 0 {
		u.observeFinishes(now)
		u.mu.Lock()
		u.cursor = maxID
		u.mu.Unlock()
		summary["finishes"] = n
	}

	if !u.due(now) {
		return summary, nil
	}
	asOf, err := u.recompute(ctx, now)
	u.mu.Lock()
	if err != nil {
		// Failed fire: the finishes that armed it still need a recompute.
		// Retry on the next grid slot (one attempt per window — bounded,
		// honest cadence; the hourly job stays the floor either way).
		u.fireAt = u.fireAt.Add(u.window)
		u.mu.Unlock()
		summary["recomputed"] = true // attempted: audit the failure
		return summary, fmt.Errorf("usage refresh: recompute failed: %w", err)
	}
	u.lastFire, u.armed = u.fireAt, false
	u.mu.Unlock()
	summary["recomputed"] = true
	summary["as_of"] = asOf
	return summary, nil
}

// observeFinishes applies laws 1–3: the first finish in a quiet period
// arms a fire, later finishes while armed are no-ops, and a fire that
// follows a recent fire lands exactly on that fire's NEXT BOUNDARY —
// lastFire+window — whenever it is still ahead (sustained traffic fires
// at every window boundary, one window apart, never drifting). When the
// grid has passed (a genuine quiet period), a fresh window opens from
// now. Both branches keep the two invariants: consecutive fires are
// ALWAYS ≥ window apart (at most one recompute per window), and every
// finish is covered by a fire at most one window after its observation.
func (u *UsageRefresher) observeFinishes(now time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.armed {
		return // law 2: the armed fire already covers these finishes
	}
	fireAt := now.Add(u.window)
	if !u.lastFire.IsZero() {
		if grid := u.lastFire.Add(u.window); !grid.Before(now) {
			fireAt = grid // law 3: the follow-up fires at the next window boundary
		}
	}
	u.armed, u.fireAt = true, fireAt
}

// due reports whether the armed slot has arrived. fireAt is fixed once
// armed — this is the anti-starvation core (no finish ever moves it).
func (u *UsageRefresher) due(now time.Time) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.armed && !now.Before(u.fireAt)
}

// seedCursor reads the outbox high-water mark over ALL event types (the
// live tailer's initCursor: skip everything that predates the listener).
func (u *UsageRefresher) seedCursor(ctx context.Context) (string, error) {
	var max string
	err := u.d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(id), '') FROM event_outbox`).Scan(&max)
	return max, err
}

// pollFinishes counts testrun.finished rows past the cursor (and their
// max id, the new cursor). The ix_outbox_type index (event_type, id)
// serves the range; the delta is one poll interval of outbox traffic.
func (u *UsageRefresher) pollFinishes(ctx context.Context, cursor string) (int64, string, error) {
	var n int64
	var max string
	err := u.d.Read.QueryRowContext(ctx, u.d.Rebind(
		`SELECT COUNT(*), COALESCE(MAX(id), '') FROM event_outbox
		 WHERE event_type = ? AND id > ?`), events.TestRunFinished, cursor).Scan(&n, &max)
	return n, max, err
}
