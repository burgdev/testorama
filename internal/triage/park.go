package triage

// park.go — the async park window + the missing-facts sweep (openspec
// add-async-detector-substrate, §1-2): the shared substrate under both
// async families (plugin hooks today, scripts from S5).
//
// THE PARK: a result whose async primary is TRANSIENTLY unavailable or
// has not yet produced a fact parks — no attach, the suggestion tiers
// mint under the declared fallback's identity (the queue keeps showing
// the shape while parked) — until the sweep re-drives the match when
// the cause clears, resolves the fallback at the budget/age bound, or
// records the negative-fact outcome (a healthy producer declining to
// claim: never retried forever, never attached under the fallback —
// the availability fallback is for unavailable producers, not for
// refusing ones). DETERMINISTIC causes NEVER park: the declared
// builtin fallback resolves immediately (the cause cannot heal).
//
// THE CLASSIFIER (the ONE place that resolves an async selection's
// availability) answers (cause, deterministic); the detection points
// are cheap in-memory probes — the registry, the breaker, the enabled
// list, the health record — plus the gen-aware fact read downstream.
// UNKNOWN reads deterministic: an unclassifiable unavailability must
// not earn an hour of park.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/plugin"
)

// The park causes (the classification table). The four deterministic
// causes resolve the declared fallback IMMEDIATELY; the three
// transient causes park; "" is the unknown arm's marker.
const (
	// ParkCauseKillSwitch: triage.js_detectors is off and the js: name
	// has a LIVE detectors row on the result's chain (add-js-detector-
	// runtime; a name with no row reads unregistered instead).
	ParkCauseKillSwitch   = "kill_switch_off"
	ParkCauseBreaker      = "breaker_disabled" // the producer's breaker is open (breaker.go)
	ParkCauseUnregistered = "unregistered"     // the registry: no producer owns the name
	ParkCauseGatedOff     = "gated_off"        // the enabled-list miss (the space move's canonical instance)
	ParkCauseProducerDown = "producer_down"    // the owning producer's last batch errored (transient)
	ParkCauseTimeout      = "timeout"          // the health record's timeout kind (transient)
	ParkCauseNoFactYet    = "no_fact_yet"      // the producer is healthy but the result's stored fact is absent (transient)
	// ParkCausePluginDisabled (add-detector-plugin-protocol, design
	// 5.4): the owning plugin's state is disabled — the operator
	// disabled it, plugins.yaml says enabled: false, or its host
	// breaker opened (no auto re-enable: a park hour cannot heal it).
	// DETERMINISTIC: the declared fallback attaches immediately. RULING
	// R10: no boot key — the plugin host is the operator's switch, and
	// this cause is its classification.
	ParkCausePluginDisabled = "plugin_disabled"
)

// The park outcomes (the sweep's terminal answers; ” = still parked).
const (
	ParkOutcomeAttached = "attached" // the fact arrived and the ladder attached (or the miss tier's queue row stands shaped)
	ParkOutcomeFallback = "fallback" // resolved under the declared fallback (expiry under an availability cause, or a deterministic cause)
	ParkOutcomeNegative = "negative" // the negative-fact outcome: the primary is available and declining — never retried, never fallback-attached
	ParkOutcomeExpired  = "expired"  // the 24h zombie reap / a pruned-or-hidden result
)

// The sweep bounds (the canonical's 5min/24h/≤3, reconciled).
const (
	// parkMinRetryDeltaMs floors the per-park retry interval Δ.
	parkMinRetryDeltaMs = 5 * 60 * 1000
	// parkReapHorizonMs is the zombie reap: a still-unresolved park
	// older than 24h force-resolves expired (the fallback should have
	// landed at async_park_max; stuck rows are evidence, not state).
	parkReapHorizonMs = 24 * 60 * 60 * 1000
	// parkMaxAttempts is the re-enqueue budget: at most 3 completed
	// re-enqueues that did not resolve (defaults: 3×15m = 45m < 1h ⇒
	// attempts bind; a longer window stretches Δ, a shorter one lets
	// the age bound bind first).
	parkMaxAttempts = 3
	// parkSweepChunk bounds the discovery scan (a chunk per tick; the
	// ix_result_fp_parks_sweep index carries the scan).
	parkSweepChunk = 500
)

// asyncClass is the classifier's answer for one async selection.
type asyncClass struct {
	cause         string
	deterministic bool
}

// classified answers whether the selection needed classifying at all
// (an async selection on an async-capable path).
func (c asyncClass) classified() bool { return c.cause != "" || c.deterministic }

// classifyAsyncSelection classifies ONE async selection's availability
// — the (cause, deterministic) answer the attach path branches on.
// org scopes the breaker probe (per (org, producer), breaker.go); q
// reads the breaker's manual-reset row, and only when the in-memory
// state is open (the fast path is a map lookup). Cheap point probes,
// no producer calls.
func (s *Service) classifyAsyncSelection(ctx context.Context, q fpQuerier, org string, cfg FingerprintConfig, in matchInput, sel string) asyncClass {
	if !s.detectors.AsyncSelection(sel) {
		return asyncClass{} // a sync selection: no classification exists
	}
	if !in.asyncTypes {
		// the consumer-only law (async primaries never match on the
		// non-async paths): the unknown arm — deterministic, immediate
		// fallback, never a park.
		return asyncClass{deterministic: true}
	}
	if in.forceFallback {
		// the sweep's expiry resolution drives the declared fallback
		// outright (the park's budget/age answer) — the deterministic
		// shape by construction.
		return asyncClass{deterministic: true}
	}
	// THE RESULT'S CHAIN (add-js-detector-runtime): the js family resolves
	// per project — js:g. the org, js:s. the project's CURRENT space,
	// js:p. the project itself. The caller's org stands in for the scope
	// unless the name is a js: one (the point read is paid only then).
	rebind := s.db.Rebind
	scope := projectScope{org: org}
	if name, isJS := parseJSType(sel); isJS {
		if sc, err := projectScopeTx(ctx, q, rebind, in.project); err == nil {
			scope = sc
		}
		// (1) THE KILL SWITCH (triage.js_detectors) — THE ARM ASKS THE
		// RESOLVER: a LIVE detectors row on the result's chain with the gate
		// off is kill_switch_off (an operator flipped a switch); NO live
		// row falls through to the arms below — an enabled name then reads
		// unregistered (the slug never existed). Two audit stories, kept
		// apart. The probe is a table read, so it works with the switch off.
		if !s.jsRuntimeEnabled() {
			if _, st, err := s.resolveJSTx(ctx, q, rebind, scope, in.project, name); err == nil && st != jsStatusUnregistered {
				return asyncClass{cause: ParkCauseKillSwitch, deterministic: true}
			}
		}
	}
	// (2) THE ENABLED-LIST MISS (gated_off): the project's current
	// effective policy does not gate the type on — the SPACE MOVE is
	// this cause's canonical instance (the moved project's new space no
	// longer carries the js:s.* entry; spaceFingerprintPolicyTx reads
	// the NEW space, and the move itself is audited by the spaces
	// machinery).
	enabled := false
	for _, t := range cfg.PluginTypes {
		if t == sel {
			enabled = true
			break
		}
	}
	if !enabled {
		return asyncClass{cause: ParkCauseGatedOff, deterministic: true}
	}
	// (3) THE REGISTRY: no producer owns the name (malformed names never
	// reach here — they never validate as selections). A js: name is
	// owned by its detectors ROW or by nothing: the row id is the
	// producer every later arm keys on. A plugin: name is owned by the
	// BRIDGE hook of the plugin that declares it, whatever that plugin's
	// state (design section 3): a down or starting plugin is OWNED and
	// never reads unregistered.
	detID, owned := s.asyncProducerFor(ctx, q, rebind, scope, in.project, sel)
	if !owned {
		return asyncClass{cause: ParkCauseUnregistered, deterministic: true}
	}
	// (3a) THE STOP MARK (design 2.1, THE SENT CONTRACT, the ruling at
	// 680772ba): a result whose WRITTEN call a deliberate stop abandoned
	// (ErrStopped: an operator's disable, a reload, the server's stop)
	// parks transiently whatever the plugin reads now. An operator's
	// disable lands `disabled` BEFORE the kill that abandons the call, so
	// the state alone would resolve the fallback at once for a result
	// that was about to get the plugin's answer. The sweep decides from
	// here: re-asked after the next successful spawn; a plugin still
	// disabled at that tick reads arm (3b). The mark is consumed on this
	// first read: the park row is the durable record (the suggestion
	// tiers' later read answers the fallback identity either way). The
	// park is bounded, so the worst case for an abandoned result is a
	// delay under the park policy, never a loss; a server restart inside
	// the window loses the in-memory mark and the result classifies under
	// arm (3b) (the fallback at once): an accepted degradation (the
	// master's ruling on this arm).
	if s.pluginStoppedTake(in.resultID, detID) {
		return asyncClass{cause: ParkCauseProducerDown, deterministic: false}
	}
	// (3b) THE PLUGIN STATE — plugin_disabled (add-detector-plugin-
	// protocol, design 5.4's arm order): read through the bridge's
	// liveness probe, never a producer call. The owning plugin disabled
	// (operator, config, a permanent error, the host breaker) is
	// DETERMINISTIC; so is a type another loaded plugin owns or whose
	// config key collides (conflict — the owner's class, the table's
	// row; nothing this plugin can heal by running).
	if reg, described, isPlugin := s.pluginLivenessOf(detID); isPlugin {
		if tr, _, ok := s.pluginTypeStateOf(sel); ok && tr.State == plugin.DetectorStateConflict {
			return asyncClass{cause: ParkCausePluginDisabled, deterministic: true}
		}
		if reg.State == plugin.StateDisabled {
			return asyncClass{cause: ParkCausePluginDisabled, deterministic: true}
		}
		// (3c) THE TRANSIENT ARM: loaded, starting, restarting, stopped,
		// or running without a valid describe — producer_down, a park
		// (design 2.1's table), BEFORE the breaker arm so a plugin that
		// is merely down never reads through its record.
		if reg.State != plugin.StateRunning || !described {
			return asyncClass{cause: ParkCauseProducerDown, deterministic: false}
		}
	}
	// (4) THE BREAKER: the producer's circuit is open (and its cooldown
	// has not elapsed) — deterministic, immediate fallback. The arm only
	// OBSERVES an operator's manual reset (q may be a write transaction);
	// its caller owns breakerApplyResets, after that transaction ends.
	if s.breakerObserve(ctx, q, org, detID) {
		return asyncClass{cause: ParkCauseBreaker, deterministic: true}
	}
	// (5) THE HEALTH RECORD: the owning producer's last batch outcome
	// (fingerprint_hook.go's map, extended to record the failure KIND).
	// A plugin producer's record is PER ORG (design 5.5 — the producer
	// id carries the "/" a js row's det_ id never does): org A's failing
	// group never flips the health org B's results classify under.
	health := s.hookHealthOf(detID)
	if strings.Contains(detID, "/") {
		health = s.pluginHookHealthOf(org, detID)
	}
	switch health {
	case fpOutcomeError:
		return asyncClass{cause: ParkCauseProducerDown, deterministic: false}
	case fpOutcomeTimeout, fpOutcomeBudget:
		return asyncClass{cause: ParkCauseTimeout, deterministic: false}
	}
	// (6) The producer is healthy: no_fact_yet — the gen-aware fact
	// read downstream decides (fact present ⇒ attach; absent ⇒ park).
	return asyncClass{cause: ParkCauseNoFactYet, deterministic: false}
}

// isJSTypeName answers whether a well-formed async name speaks the js:
// family (the kill switch's scope).
func isJSTypeName(t string) bool {
	return len(t) > 3 && t[:3] == "js:"
}

// fallbackTypeFor answers the declared builtin fallback's concrete type
// (cfg.Fallback, else the legacy derivation) — the deterministic
// resolution every unavailability falls to; builtin matching never
// breaks while an async producer is unavailable.
func fallbackTypeFor(cfg FingerprintConfig, status string) string {
	if cfg.Fallback != "" {
		return cfg.Fallback
	}
	return ResolveMatchType(cfg, "", status, false)
}

// parkRetryDeltaMs answers the per-park retry interval Δ =
// max(async_park_max/4, 5min) (default 1h ⇒ 15min). A 0 park window
// never ticks — parks are off (the insert path already refused).
func (s *Service) parkRetryDeltaMs() int64 {
	d := s.cfg.AsyncParkMaxMs / 4
	if d < parkMinRetryDeltaMs {
		d = parkMinRetryDeltaMs
	}
	return d
}

// parkResultTx inserts the park row inside the ATTACHING transaction
// (matchResultTx's transient-no-fact branch): insert-only on the
// (result_id, fp_type) PK — a re-polled event while still parked writes
// nothing, parked_at measures the window from FIRST sighting. The
// suggestion tiers mint under the fallback identity in the same tx
// (the ladder returned no attach). The row stamps the type's FULL
// identity — the PRODUCER's id and generation: a plugin hook's, or a JS
// detectors ROW's id with its composite tag (never the adapter's).
func (s *Service) parkResultTx(ctx context.Context, tx *sql.Tx, in matchInput, sel, cause string) error {
	// a plugin type's row stamps the bridge's identity (the describe's
	// generation); every other async type the archived resolver's
	id, _ := s.asyncIdentityTx(ctx, tx, s.db.Rebind, in.project, sel)
	now := nowMillis()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO result_fp_parks (result_id, org_id, project_id, fp_type, detector_id, fp_gen,
		 cause, attempts, parked_at, next_attempt_at, outcome)
		 VALUES (?, (SELECT COALESCE(org_id,'org_00000000000000000000000001') FROM test_results WHERE id = ?), ?, ?, ?, ?, ?, 0, ?, ?, '')
		 ON CONFLICT (result_id, fp_type) DO NOTHING`),
		in.resultID, in.resultID, in.project, sel, id.producer, id.gen, cause, now, now+s.parkRetryDeltaMs()); err != nil {
		return fmt.Errorf("park result %s [%s]: %w", in.resultID, sel, err)
	}
	return nil
}

// fpParkRow is one park row (the sweep's unit).
type fpParkRow struct {
	resultID, orgID, projectID string
	fpType, detectorID, fpGen  string
	cause                      string
	attempts                   int
	parkedAt, nextAttemptAt    int64
}

// parkSweepState is the sweep's lazy queue (one consumer drives it; the
// mutex guards against concurrent sweeps — the single-runner guard's
// in-process half; the resolved_at CAS is the cross-process belt).
type parkSweepState struct {
	mu      sync.Mutex
	pending []fpParkRow
}

// parkSweepTick is the sweep loop's park step (the seedSweepTick
// precedent — below consumer priority by construction): discovery
// scans the due chunk, then ONE unit resolves per tick (the poll path
// is never blocked). Errors are the caller's to log; a failing unit
// stays due (its own next_attempt_at re-discovers it).
func (s *Service) parkSweepTick(ctx context.Context) error {
	// THE 0-WINDOW DRAINS (the review's fix 1): async_park_max_ms=0
	// means "no NEW parks" — it must NEVER strand already-open parks
	// (rows with resolved_at NULL forever, results never reaching the
	// fallback). With 0, every discovered park's budget reads spent
	// (budgetSpent: attempts >= max || now-parkedAt >= 0), so the
	// tick resolves them to the fallback and the reap keeps running.
	// THE BATCH (the review's fix 2): one unit per 15s tick bounded
	// throughput at ~240/hour — a producer outage parking >5760
	// results couldn't be reaped inside 24h. Each tick now drains the
	// whole discovered chunk under its existing time discipline.
	const sweepBatchMax = 64
	s.parkState.mu.Lock()
	if len(s.parkState.pending) == 0 {
		s.parkState.mu.Unlock()
		chunk, err := s.parkDiscover(ctx)
		if err != nil {
			return err
		}
		if len(chunk) == 0 {
			return nil
		}
		s.parkState.mu.Lock()
		s.parkState.pending = chunk
	}
	batch := s.parkState.pending
	if len(batch) > sweepBatchMax {
		batch = batch[:sweepBatchMax]
	}
	s.parkState.pending = s.parkState.pending[len(batch):]
	s.parkState.mu.Unlock()
	// THE PLUGIN RE-ASK, batched per (org, producer, generation, config)
	// over this sweep's units BEFORE any unit resolves (plugindetector.go,
	// its own transactions): a recovered producer's answers store now, so
	// a parked result attaches under the plugin's type in this same sweep
	// instead of waiting for the next one.
	s.pluginReaskBatch(ctx, batch)
	for _, unit := range batch {
		if err := s.resolveParkUnit(ctx, unit); err != nil {
			return err // the chunk re-discovers next tick (resume-safe)
		}
	}
	return nil
}

// parkDiscover scans the due chunk: unresolved parks whose
// next_attempt_at has arrived, oldest first, LIMIT 500 — the index
// (resolved_at, next_attempt_at) carries the scan. A restart resumes
// from the rows' own next_attempt_at (no cursor to lose).
func (s *Service) parkDiscover(ctx context.Context) ([]fpParkRow, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT result_id, org_id, project_id, fp_type, detector_id, fp_gen, cause, attempts, parked_at, next_attempt_at
		 FROM result_fp_parks
		 WHERE resolved_at IS NULL AND next_attempt_at <= ?
		 ORDER BY next_attempt_at
		 LIMIT ?`), nowMillis(), parkSweepChunk)
	if err != nil {
		return nil, fmt.Errorf("park discovery: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []fpParkRow
	for rows.Next() {
		var p fpParkRow
		if err := rows.Scan(&p.resultID, &p.orgID, &p.projectID, &p.fpType, &p.detectorID, &p.fpGen,
			&p.cause, &p.attempts, &p.parkedAt, &p.nextAttemptAt); err != nil {
			return nil, fmt.Errorf("park discovery row: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// resolveParkUnit resolves ONE park inside a single transaction:
// re-classify (the causes-cleared probe IS the re-classification —
// registry, breaker, enabled list, health record, gen-aware fact
// read), re-drive matchResultTx (the ONE resolution engine; the
// result's texts re-read from the data plane), and the park's UPDATE
// (attempts/outcome/resolved_at) in the SAME tx. THE RACE ANSWER:
// resolved_at is a compare-and-set — a concurrent resolution either
// finds the row resolved and no-ops, or loses the row lock and no-ops
// (the CAS loss returns nil here: this tx's writes roll back with the
// deferred abort, the winner's resolution stands — a lost race is
// convergence, never an error); the attach itself is idempotent by
// the occurrences unique constraint + the match-link gate.
func (s *Service) resolveParkUnit(ctx context.Context, p fpParkRow) error {
	err := s.resolveParkUnitTx(ctx, p)
	if err != nil && parkCASLost(err) {
		return nil // the winner's resolution stands; our tx rolled back whole
	}
	return err
}

func (s *Service) resolveParkUnitTx(ctx context.Context, p fpParkRow) error {
	now := nowMillis()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Registered BEFORE the rollback defer, so it runs AFTER it, on every
	// return path: the connection is back in the pool when the apply's
	// row is written (classifyAsyncSelection only observes a manual reset).
	defer s.breakerApplyResets(ctx)
	defer func() { _ = tx.Rollback() }()

	// THE 24H ZOMBIE REAP (first — the horizon dominates every other
	// rule: the fallback should have landed at async_park_max; a row
	// older than the horizon is evidence, not state). The CASCADE may
	// already have taken a pruned result's row — the reap tolerates
	// both (the CAS simply matches nothing).
	if now-p.parkedAt >= parkReapHorizonMs {
		if err := s.resolveParkTx(ctx, tx, p, ParkOutcomeExpired); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		s.log.Warn("async park: the 24h reap force-resolved a stuck park (evidence, not state — the fallback should have landed at the window bound)",
			"result", p.resultID, "type", p.fpType, "parked_for_ms", now-p.parkedAt)
		return nil
	}

	// The result's texts from the data plane (hidden reads as pruned —
	// the same law every consumer read carries).
	var in matchInput
	var createdAt int64
	err = tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT r.status, r.message, r.trace, COALESCE(r.stable_key,''), COALESCE(r.case_id,''), r.testrun_id, r.created_at
		 FROM test_results r WHERE r.id = ? AND r.hidden = 0`), p.resultID).
		Scan(&in.status, &in.message, &in.trace, &in.stableKey, &in.caseID, &in.testRunID, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		if rerr := s.resolveParkTx(ctx, tx, p, ParkOutcomeExpired); rerr != nil {
			return rerr
		}
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	in.project, in.resultID, in.resultCreatedAt = p.projectID, p.resultID, createdAt
	in.asyncTypes = true

	cfg := s.fpCfgFor(ctx, tx, p.projectID)
	scope, scerr := projectScopeTx(ctx, tx, s.db.Rebind, p.projectID)
	if scerr != nil {
		return scerr
	}
	cl := s.classifyAsyncSelection(ctx, tx, scope.org, cfg, in, p.fpType)

	// The gen-aware fact read decides the transient branch (the
	// re-classification IS the probe: no_fact_yet cleared?).
	fact := ""
	if !cl.deterministic {
		fact = s.asyncStoredFactTx(ctx, tx, p.projectID, p.resultID, p.fpType)
	}

	budgetSpent := p.attempts >= parkMaxAttempts || now-p.parkedAt >= s.cfg.AsyncParkMaxMs
	switch {
	case fact != "":
		// The fact arrived: re-drive the ladder — attach if a defect
		// claims the shape; a genuine miss mints the queue's row (a
		// miss is an answer) and resolves attached-shaped: negative.
		if err := s.matchResultTx(ctx, tx, ids.NewEventSequencer(), in, cfg, nil); err != nil {
			return err
		}
		outcome := ParkOutcomeNegative
		if s.resultStampedTx(ctx, tx, p.resultID) {
			outcome = ParkOutcomeAttached
		}
		if rerr := s.resolveParkTx(ctx, tx, p, outcome); rerr != nil {
			return rerr
		}
	case cl.deterministic || (cl.cause != ParkCauseNoFactYet && budgetSpent):
		// A deterministic cause resolves the declared fallback
		// immediately; an availability cause with the budget/age spent
		// resolves the FALLBACK attach — matchResultTx driven under
		// forceFallback (the deterministic shape by construction; the
		// mint's defect is born match_source='fallback'; attaching to an
		// existing defect never rewrites its source).
		in.forceFallback = true
		if cl.deterministic {
			s.hookFallbackWarn(p.fpType, "the async primary is deterministically unavailable ("+parkCauseText(cl.cause)+"): resolving the declared fallback")
		}
		if err := s.matchResultTx(ctx, tx, ids.NewEventSequencer(), in, cfg, nil); err != nil {
			return err
		}
		// outcome=fallback names the RESOLUTION MODE (the spec's law): the
		// expiry fallback records 'fallback' whether or not a defect
		// claimed the shape — the attach is the fallback attach.
		if rerr := s.resolveParkTx(ctx, tx, p, ParkOutcomeFallback); rerr != nil {
			return rerr
		}
	case cl.cause == ParkCauseNoFactYet && budgetSpent:
		// THE NEGATIVE-FACT OUTCOME: the primary is AVAILABLE and
		// declining to claim this result — recorded so no-fact is
		// never retried forever; attaching under the fallback would
		// over-attach a shape the primary deliberately does not own.
		if rerr := s.resolveParkTx(ctx, tx, p, ParkOutcomeNegative); rerr != nil {
			return rerr
		}
	default:
		// Still transient, budget remains: the re-enqueue (attempts+1,
		// next_attempt_at=now+Δ) — only in the tx of a completed
		// re-enqueue that did not resolve.
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE result_fp_parks SET attempts = attempts + 1, next_attempt_at = ?
			 WHERE result_id = ? AND fp_type = ? AND resolved_at IS NULL`),
			now+s.parkRetryDeltaMs(), p.resultID, p.fpType); err != nil {
			return fmt.Errorf("park re-enqueue %s [%s]: %w", p.resultID, p.fpType, err)
		}
	}
	return tx.Commit()
}

// resolveParkTx writes the terminal resolution — the resolved_at CAS
// (the race answer: a concurrent resolution wins exactly once).
// errParkCASLost marks the lost race for the caller's clean no-op.
func (s *Service) resolveParkTx(ctx context.Context, tx *sql.Tx, p fpParkRow, outcome string) error {
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE result_fp_parks SET resolved_at = ?, outcome = ?
		 WHERE result_id = ? AND fp_type = ? AND resolved_at IS NULL`),
		nowMillis(), outcome, p.resultID, p.fpType)
	if err != nil {
		return fmt.Errorf("park resolve %s [%s]: %w", p.resultID, p.fpType, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// lost the CAS (or the CASCADE took the row): a concurrent
		// resolution won — this tx's writes roll back with the caller's
		// deferred abort (the attach it may carry is idempotent by law).
		return errParkCASLost
	}
	return nil
}

// parkCASSwallows answers whether one error is the lost CAS (the
// callers' clean no-op).
func parkCASLost(err error) bool { return errors.Is(err, errParkCASLost) }

// errParkCASLost marks the lost-race abort (the caller rolls the
// transaction back; the winner's resolution stands).
var errParkCASLost = errors.New("park resolution lost the resolved_at CAS")

// resultStampedTx answers whether the result now holds its defect
// stamp (the attach's observable — the sweep's outcome switch).
func (s *Service) resultStampedTx(ctx context.Context, tx *sql.Tx, resultID string) bool {
	var stamped int
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(defect_id,'') <> '' FROM test_results WHERE id = ?`), resultID).Scan(&stamped); err != nil {
		return false
	}
	return stamped == 1
}

// parkCauseText renders a cause for the rate-limited fallback log.
func parkCauseText(cause string) string {
	if cause == "" {
		return "unknown"
	}
	return cause
}
