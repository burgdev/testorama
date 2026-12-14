// Package testcase implements the M1 case layer (openspec change
// add-case-layer): per-case aggregates (flaky rollup, duration percentiles,
// last_seen, current status), regression/recovered/new_failure/flaky
// detection feeding case.status_changed events, and the report-only nightly
// reconcile drift guard.
//
// The directory is internal/case; the package name is testcase because
// `case` is a Go keyword.
//
// Design decisions (documented once, normative for this package):
//
//   - Flaky window (spec 01): a case's testRun is in the trailing window iff
//     it ranks within the project's window_testruns (default 30) most recent
//     testRuns OR was created within window_days (default 90) of the case's
//     last_seen. The window is anchored to last_seen (the case's newest
//     result ingest time), NOT to wall-clock now: aggregates are then pure
//     functions of stored rows, so recomputes are now-independent and
//     rebuild-stable — which is also what makes the reconcile drift guard
//     meaningful (a time-slide between maintenance and reconcile would
//     otherwise read as drift).
//   - flaky% = window testRuns with the per-testRun flaky flag / window
//     testRuns with ≥1 result, exactly per spec 01. The per-testRun flag uses
//     the same rule as the ingest testRun counters (recount): retries
//     disagreed in status OR the latest result carries a parser flaky hint.
//   - The boolean cases ?flaky keeps its pre-aggregate semantics: any
//     testRun, all time, with retry status disagreement (hint excluded) —
//     maintained as the flaky_ever counter so API responses and golden
//     fixtures stay identical.
//   - Duration percentiles (p50/p95, nearest-rank over the multiset of
//     per-testRun latest-result durations): inputs are stored as a
//     run-length-encoded, duration-sorted multiset (durations_json,
//     [[duration,count],...]) rather than histogram buckets. Exact, not
//     approximate — a histogram could not reproduce the previous Go-side
//     nearest-rank values — and RLE keeps the "aggregates are tiny, live
//     forever" invariant of spec 03 affordable for repetitive test
//     durations. No window is applied to durations (windowing would change
//     published API values).
//   - Bounded duration storage: the RLE multiset is capped at
//     DefaultDurationCap distinct entries (TESTORAMA_CASE_DURATION_CAP). A
//     case whose per-testRun durations exceed the cap quantizes to the
//     smallest power-of-ten ms bucket that fits within it: percentile
//     POSITIONS stay exact (quantization is monotone), each reported
//     percentile reads low by less than one bucket, and durations_json
//     stays bounded no matter the duration spread. The cap is a deployment
//     constant — serve, reconcile --repair and rebuilds must agree on it,
//     and a deliberate change is followed by one `reconcile --repair` to
//     re-baseline.
//   - Fail semantics: a Maintain failure inside the ingest batch ABORTS
//     the batch (fail-closed — counters, results, aggregates and events
//     commit atomically or not at all; a silent partial aggregate is worse
//     than a rejected upload, which the agent retries). The FinishTestRun
//     hook is best-effort: finish must never be blocked or un-done by a
//     maintenance hiccup, because the retry set is already final at that
//     point and the nightly reconcile is the drift backstop. The explicit
//     repair (reconcile --repair) is likewise a separate, operator-driven
//     transaction per chunk.
//   - Event ordering and uniqueness: outbox ids are monotonic within a
//     transaction (ingest mints them through ids.EventSequencer), so
//     same-transaction case.status_changed events replay in emission order
//     deterministically. Across transactions the usual ms-prefix order
//     applies. Emission is guarded against double-fires: the flaky kind by
//     the (case, testRun) partial unique index, and
//     regression/recovered/new_failure by claimTransition's atomic claim —
//     under concurrent Postgres writers on different testRuns, only the
//     writer whose compare-and-set wins emits; SQLite's single serialized
//     writer cannot race at all (the guard is exercised there via its
//     predicate alone).
//   - Rebuild determinism (spec 03 golden test, add-storage-ops): the
//     rebuild replay re-runs the same Maintain function on the same inputs
//     (result rows + testRun created_at order), so incremental and rebuilt
//     aggregates converge bit-for-bit. current_status picks the latest
//     result by (created_at, seq, id) — the same order the pre-aggregate
//     query used (created_at DESC, seq DESC) plus a deterministic id
//     tiebreak. TestRun order in the compute is (created_at,
//     external_ref, seq, id): external_ref is the testRun identity
//     (unique per project), so the order is stable across rebuilds and
//     dialects (NULLs coalesced — SQLite and Postgres disagree on where
//     NULLs sort).
//   - Reconcile (spec 03 drift guard) is REPORT-ONLY: it recomputes,
//     diffs, warns, and records the run — it never rewrites aggregates.
//     Silent history rewrites are exactly what the guard exists to catch.
//     The sanctioned repair is `testorama reconcile --repair`: it re-runs
//     maintenance (the same Maintain, updated_reason='repair', NO events)
//     on exactly the drifted cases and verifies with a recorded clean scan.
//
// UPGRADE NOTE (pre-case-layer deployments): migrating an existing database
// creates the case_aggregates table empty — existing cases read as
// status=”/runs=0 through the COALESCE fallbacks (constants, not live
// computation) until backfilled. The one-shot upgrade step is
//
//	testorama reconcile --repair
//
// run once after `testorama migrate`; it maintains every case (real
// values, no events) and exits 1 to signal that repairs were applied — a
// second run reports clean and exits 0.
package testcase

import (
	"log/slog"

	"github.com/burgdev/testorama/internal/db"
)

// Default trailing-window sizes (per-project overrides live in
// case_window_config; 0 in an override row disables that dimension).
const (
	DefaultWindowTestRuns = 30
	DefaultWindowDays     = 90
)

// Status-change kinds, in spec 01 canonical order:
// regression|new_failure|recovered|flaky.
const (
	KindRegression = "regression"
	KindNewFailure = "new_failure"
	KindRecovered  = "recovered"
	KindFlaky      = "flaky"
)

// Maintenance reasons recorded in case_aggregates.updated_reason.
const (
	ReasonIngest = "ingest"
	ReasonFinish = "finish"
	// ReasonRepair marks reconcile --repair backfills: values are
	// recomputed but NO events fire (a repair fixes wrong data; it must not
	// replay historical transitions into the outbox).
	ReasonRepair = "repair"
)

// DefaultEpsilon is the default drift tolerance for reconcile comparisons.
const DefaultEpsilon = 1e-9

// DefaultDurationCap bounds the distinct-duration entries kept in
// durations_json (the RLE multiset). Overhead is a pure function of the
// stored row, not of a case's history length. Override with
// TESTORAMA_CASE_DURATION_CAP; see DurationCapFromEnv for the tradeoff.
const DefaultDurationCap = 10_000

// Window is a project's trailing flaky window.
type Window struct {
	TestRuns int // rank window; 0 = disabled
	Days     int // time window; 0 = disabled
}

// Maintainer owns case-aggregate maintenance and reconciliation. All writes
// happen in the caller's transaction (ingest commit / finish hook); reconcile
// writes only its own run log.
type Maintainer struct {
	db  *db.DB
	log *slog.Logger
	// durCap bounds the distinct-duration entries kept in durations_json
	// (see DefaultDurationCap / DurationCapFromEnv).
	durCap int
}

// NewMaintainer builds a Maintainer. A nil log falls back to slog.Default().
// The distinct-duration cap comes from the environment; an invalid value is
// logged and falls back to the default (the serve/reconcile commands
// validate the knob strictly at boot, so a library-level fallback can only
// surface for embedders that skip that step).
func NewMaintainer(d *db.DB, log *slog.Logger) *Maintainer {
	if log == nil {
		log = slog.Default()
	}
	cap, err := DurationCapFromEnv()
	if err != nil && log != nil {
		log.Warn("invalid TESTORAMA_CASE_DURATION_CAP, using default", "err", err.Error(), "default", DefaultDurationCap)
	}
	return NewMaintainerWithCap(d, log, cap)
}

// NewMaintainerWithCap builds a Maintainer with an explicit distinct-duration
// cap (tests pin it; cap <= 0 means the default). All Maintainers of one
// deployment must agree on the cap — reconcile and rebuild compare
// durations_json byte-for-byte.
func NewMaintainerWithCap(d *db.DB, log *slog.Logger, cap int) *Maintainer {
	if log == nil {
		log = slog.Default()
	}
	if cap <= 0 {
		cap = DefaultDurationCap
	}
	return &Maintainer{db: d, log: log, durCap: cap}
}
