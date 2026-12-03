package triage

// breaker.go — the per-(org, producer) detector circuit breaker
// (openspec add-async-detector-substrate, §4): a RUNNING async
// producer that fails N CONSECUTIVE batches is not called while its
// breaker is open; its types classify breaker_disabled (deterministic
// — immediate fallback, never a park). Auto-recovery after a cooldown
// (one probe batch re-enters; a failure re-trips at once) plus a
// MANUAL reset through the audited settings row
// triage.detector.breaker:<org>:<producer> = {"resetAt": ms} —
// resetAt > lastTripAt reads as closed. Every transition writes an
// audit row (detector.breaker.trip / detector.breaker.reset).
//
// THE KILL-SWITCH RELATIONSHIP (the canonical's law): the switch
// (S5's triage.js_detectors) keeps the runtime from EVER
// instantiating — its types read unregistered (immediate fallback, no
// breaker exists to trip); the breaker is for a RUNNING engine that
// fails. Auto-recovery is the difference; one never substitutes for
// the other, and there is exactly one switch.
//
// STORAGE: the consumer's memory (the single async driver), under the
// hook mutex's sibling — the breaker itself is machinery state, not a
// settings row; the AUDIT rows are the persistent record.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrDetectorBudget is the CPU-pool budget breach signal (S5's pool
// measures the 250ms-from-the-slot budget; 4a's enum and counting
// accept it now, the pool wires it later — the stated boundary): a
// producer wrapping or returning it counts as a failure like any
// other — no facts stored, the breaker counts.
var ErrDetectorBudget = errors.New("detector cpu-pool budget breach")

// breakKey is the breaker's scope: one circuit per (org, producer) —
// per-org plugin installations fail independently (S4b's world); the
// shipped hooks are deployment-global but ride the same key.
type breakKey struct {
	org, producer string
}

// breakerState is one circuit's live state.
type breakerState struct {
	consecutive int   // the consecutive-failure streak (a success resets)
	open        bool  // tripped
	lastTripAt  int64 // ms; the cooldown and the manual reset anchor on it
}

// breakerSettingPrefix keys the manual-reset rows:
// triage.detector.breaker:<org>:<producer> -> {"resetAt": ms}.
const breakerSettingPrefix = "triage.detector.breaker:"

type breakerResetRow struct {
	ResetAt int64 `json:"resetAt"`
}

// breakerBlocks answers whether one (org, producer) circuit blocks
// calls NOW: closed → false (a map lookup); open → the manual-reset
// row (resetAt > lastTripAt reads as closed — the audited close lands
// here) and then the cooldown (elapsed → the half-open probe may
// re-enter → false). The classifier consults this for
// breaker_disabled; the hook runner consults it to skip the call.
func (s *Service) breakerBlocks(ctx context.Context, q fpQuerier, org, producer string) bool {
	s.breakerMu.Lock()
	st := s.breakers[breakKey{org, producer}]
	if st == nil || !st.open {
		s.breakerMu.Unlock()
		return false
	}
	tripAt := st.lastTripAt
	s.breakerMu.Unlock()
	if resetAt, ok := s.readBreakerResetAt(ctx, q, org, producer); ok && resetAt > tripAt {
		// the manual reset: close + audit (the settings write itself is
		// the existing admin surface's own audited row; this row records
		// the breaker's observed transition)
		s.breakerClose(ctx, org, producer, "manual")
		return false
	}
	return nowMillis()-tripAt < s.cfg.DetectorBreakerCooldownMs
}

// breakerRecord folds one producer batch outcome into every org the
// batch served: ok resets the streak (and closes an open circuit —
// the half-open probe answered); a failure grows the streak, trips at
// the threshold, and re-trips an open circuit at once (lastTripAt
// refreshes, restarting the cooldown). Both transitions audit.
func (s *Service) breakerRecord(ctx context.Context, orgs []string, producer string, o fpOutcome) {
	for _, org := range orgs {
		key := breakKey{org, producer}
		s.breakerMu.Lock()
		st := s.breakers[key]
		if st == nil {
			st = &breakerState{}
			s.breakers[key] = st
		}
		if o == fpOutcomeOK {
			wasOpen := st.open
			st.open = false
			st.consecutive = 0
			s.breakerMu.Unlock()
			if wasOpen {
				s.breakerAudit(ctx, "detector.breaker.reset", org, producer,
					map[string]any{"path": "auto", "why": "the probe batch answered ok"})
			}
			continue
		}
		st.consecutive++
		trip := false
		if !st.open && st.consecutive >= s.cfg.DetectorBreakerThreshold {
			st.open = true
			trip = true
		}
		if st.open {
			st.lastTripAt = nowMillis() // a failed half-open probe re-trips at once
		}
		s.breakerMu.Unlock()
		if trip {
			s.breakerAudit(ctx, "detector.breaker.trip", org, producer,
				map[string]any{"consecutive": st.consecutive, "outcome": fpOutcomeName(o),
					"threshold": s.cfg.DetectorBreakerThreshold})
		}
	}
}

// breakerClose closes one circuit (the manual reset path) and audits the
// transition under the caller's context: the row is written on the path
// that closed the circuit (a match observing the operator's reset, or the
// enable's own), never detached from it.
func (s *Service) breakerClose(ctx context.Context, org, producer, path string) {
	s.breakerMu.Lock()
	if st := s.breakers[breakKey{org, producer}]; st != nil {
		st.open = false
		st.consecutive = 0
	}
	s.breakerMu.Unlock()
	s.breakerAudit(ctx, "detector.breaker.reset", org, producer,
		map[string]any{"path": path})
}

// breakerAudit writes one transition's audit row (the persistent
// record — the audit hook the server wires; nil in tests that do not
// assert audit rows).
func (s *Service) breakerAudit(ctx context.Context, action, org, producer string, detail map[string]any) {
	s.auditf(ctx, ActorSystem, action, "detector:"+producer+"@org:"+org, nil, detail)
}

// readBreakerResetAt loads the manual-reset row (ok=false when absent
// or corrupt — a bad row must never wedge a circuit open past its
// cooldown).
func (s *Service) readBreakerResetAt(ctx context.Context, q fpQuerier, org, producer string) (int64, bool) {
	var raw string
	err := q.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM settings WHERE name = ?`),
		breakerSettingPrefix+org+":"+producer).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false
	}
	if err != nil {
		return 0, false
	}
	var row breakerResetRow
	if json.Unmarshal([]byte(raw), &row) != nil || row.ResetAt <= 0 {
		return 0, false
	}
	return row.ResetAt, true
}

// WriteBreakerManualReset is the admin write surface for the manual
// reset row (an audited settings write through the existing admin
// surface — exposed here for operators and tests; resetAt > the
// circuit's lastTripAt reads as closed on the next probe).
func (s *Service) WriteBreakerManualReset(ctx context.Context, actor, org, producer string) error {
	raw, err := json.Marshal(breakerResetRow{ResetAt: nowMillis()})
	if err != nil {
		return err
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET value = excluded.value,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		breakerSettingPrefix+org+":"+producer, string(raw), nowMillis(), actor); err != nil {
		return fmt.Errorf("breaker manual reset row: %w", err)
	}
	return nil
}

// batchOrgsOf resolves the distinct orgs a hook batch served (the
// breaker's per-org recording scope) — one indexed point read per
// distinct project.
func (s *Service) batchOrgsOf(ctx context.Context, batch []FingerprintRequest) []string {
	seen := map[string]bool{}
	var orgs []string
	for _, r := range batch {
		if r.ProjectID == "" || seen["p:"+r.ProjectID] {
			continue
		}
		seen["p:"+r.ProjectID] = true
		scope, err := projectScopeTx(ctx, s.db.Read, s.db.Rebind, r.ProjectID)
		if err != nil {
			continue // a read failure must not fail the batch; the org rides the default below
		}
		org := scope.org
		if org == "" {
			org = defaultOrgID
		}
		if !seen["o:"+org] {
			seen["o:"+org] = true
			orgs = append(orgs, org)
		}
	}
	if len(orgs) == 0 {
		orgs = []string{defaultOrgID}
	}
	return orgs
}

// defaultOrgID is the shipped single-tenant org (the parks and facts
// tables' DEFAULT org — breaker keys ride the same default when a
// project carries none).
const defaultOrgID = "org_00000000000000000000000001"

// fpOutcomeName renders an outcome for logs and audit rows.
func fpOutcomeName(o fpOutcome) string {
	switch o {
	case fpOutcomeOK:
		return "ok"
	case fpOutcomeTimeout:
		return "timeout"
	case fpOutcomeBudget:
		return "budget"
	default:
		return "error"
	}
}
