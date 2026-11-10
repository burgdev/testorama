// Milestone derivation engine (openspec add-analytics-foundations,
// section 1) — the SQL half shared by every caller:
//
//   - ingest calls DeriveTestRunMilestone inside the batch/create/finish
//     transactions after property writes (derivation is idempotent on
//     every property write — properties arrive late: env file,
//     executor, finish body);
//   - query's Re-derive job (dry-run preview + bounded audited apply)
//     walks the same engine over source-derived runs;
//   - the engine NEVER touches manual assignments (manual always wins)
//     and never fails a batch over an optional column.
//
// The pure half (rule walk, precedence, name extraction, templates,
// guard-rail vocabulary) lives in model/milestones.go. Cold plane: plain
// prefixed ids, no content-hash dual key.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/model"
)

// milestoneIDPrefix is the URL-grammar prefix for milestone ids
// (mst_<32 hex>); defined here because internal/ids is shared wiring
// owned elsewhere.
const milestoneIDPrefix = "mst_"

// MilestoneQueryer is the read surface the engine needs (satisfied by
// *sql.Tx inside ingest transactions and *sql.DB elsewhere).
type MilestoneQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// MilestoneExecer is the read+write surface (the derivation write runs
// INSIDE the caller's transaction — ingest's batch tx, the Re-derive
// job's chunk tx).
type MilestoneExecer interface {
	MilestoneQueryer
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// EffectiveMilestoneRules walks the project's effective source rules
// (the requirement_sources pattern): the project's own enabled rows plus
// enabled global rows the project has NOT hidden, global plane first,
// each plane by (position, name, id). An EMPTY effective list is the
// code-level default world — exactly one rule, property key `milestone`,
// whole value (OPINION.md Part 2); an explicit list replaces it.
func (d *DB) EffectiveMilestoneRules(ctx context.Context, q MilestoneQueryer, projectID string) ([]model.MilestoneSourceRule, error) {
	rows, err := q.QueryContext(ctx, d.Rebind(`
		SELECT s.name, s.property_key, s.key_pattern, s.name_template, s.kind, s.enabled, s.position
		FROM milestone_sources s
		WHERE s.enabled = 1 AND (
			s.project_id = ?
			OR (s.project_id = '' AND NOT EXISTS (
				SELECT 1 FROM milestone_source_hides h
				WHERE h.project_id = ? AND h.source_id = s.id)))
		ORDER BY s.project_id = '' DESC, s.position, s.name, s.id`),
		projectID, projectID)
	if err != nil {
		return nil, fmt.Errorf("milestone rules walk: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []model.MilestoneSourceRule{}
	for rows.Next() {
		var r model.MilestoneSourceRule
		var enabled int
		var pattern, tpl, kind string
		if err := rows.Scan(&r.Name, &r.PropertyKey, &pattern, &tpl, &kind, &enabled, &r.Position); err != nil {
			return nil, fmt.Errorf("milestone rules scan: %w", err)
		}
		r.KeyPattern, r.NameTemplate, r.Kind = pattern, tpl, kind
		r.Enabled = enabled == 1
		if err := model.ValidateMilestoneSourceRule(r); err != nil {
			// A stored rule that stopped shaping (hand-edited row) is
			// skipped loudly-logged, never fatal — mirroring the
			// requirement-sources degrade posture.
			continue
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("milestone rules walk: %w", err)
	}
	if len(out) == 0 {
		return []model.MilestoneSourceRule{model.DefaultMilestoneSourceRule()}, nil
	}
	return out, nil
}

// MilestoneDeriveAction classifies one derivation run's outcome.
type MilestoneDeriveAction string

const (
	// MilestoneDeriveUnchanged: the assignment already matches — no write
	// (the idempotency contract: safe on EVERY property write).
	MilestoneDeriveUnchanged MilestoneDeriveAction = "unchanged"
	// MilestoneDeriveAssigned: rule-derived assignment written/updated.
	MilestoneDeriveAssigned MilestoneDeriveAction = "assigned"
	// MilestoneDeriveCleared: a previously source-derived assignment
	// removed (no rule matches anymore; manual rows never reach here).
	MilestoneDeriveCleared MilestoneDeriveAction = "cleared"
	// MilestoneDeriveNoMatch: no rule matches and nothing was assigned
	// before — unassigned stays unassigned (first-class, not an error).
	MilestoneDeriveNoMatch MilestoneDeriveAction = "no_match"
	// MilestoneDeriveSkipped: derivation did not run (manual assignment
	// wins, the auto-create setting is off, or the run is gone).
	MilestoneDeriveSkipped MilestoneDeriveAction = "skipped"
	// MilestoneDeriveCapped: the name resolved but auto-materialization
	// hit the per-project cap — the run stays unassigned and Warning
	// carries the guard-rail text (surfaced in ingest responses + the
	// run detail; never a batch failure).
	MilestoneDeriveCapped MilestoneDeriveAction = "capped"
)

// MilestoneDeriveOutcome reports what one derivation pass did.
type MilestoneDeriveOutcome struct {
	Action      MilestoneDeriveAction
	MilestoneID string // the assigned/resolved id ('' when unassigned)
	Name        string // the derived name (diagnostics)
	RuleName    string // the matching rule
	Warning     string // cap text for Action=capped
	// OldMilestoneID is the assignment the pass REPLACED (the id read
	// before the write; '' when the run was unassigned). Section 2's
	// rollup wiring reads it to know which milestone LOST membership —
	// assigned/cleared outcomes affect both sides of the move.
	OldMilestoneID string
}

// milestoneAutoCreate reads the project's auto-create setting
// (project_settings key model.MilestoneAutoCreateSetting; absent row =
// the default 'auto').
func (d *DB) milestoneAutoCreate(ctx context.Context, q MilestoneQueryer, projectID string) (string, error) {
	var v string
	err := q.QueryRowContext(ctx, d.Rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = ?`),
		projectID, model.MilestoneAutoCreateSetting).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return model.DefaultMilestoneAutoCreate, nil
	}
	if err != nil {
		return "", fmt.Errorf("milestone auto-create setting: %w", err)
	}
	v = strings.Trim(strings.TrimSpace(v), `"`)
	if !model.ValidMilestoneAutoCreate(v) {
		return model.DefaultMilestoneAutoCreate, nil // a corrupted row degrades to the default
	}
	return v, nil
}

// resolveMilestoneByName resolves a derived name to a milestone id:
// exact name first, then aliases (a merge keeps old names resolving).
// trackerOnly additionally demands origin='tracker' (links only to names
// pulled from the tracker — never a manual/ingest entity).
func (d *DB) resolveMilestoneByName(ctx context.Context, q MilestoneQueryer, projectID, name string, trackerOnly bool) (string, bool, error) {
	originGate := ""
	if trackerOnly {
		originGate = " AND m.origin = 'tracker'"
	}
	var id string
	err := q.QueryRowContext(ctx, d.Rebind(`
		SELECT m.id FROM milestones m
		WHERE m.project_id = ? AND m.name = ?`+originGate), projectID, name).Scan(&id)
	if err == nil {
		return id, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", false, fmt.Errorf("milestone name resolve: %w", err)
	}
	err = q.QueryRowContext(ctx, d.Rebind(`
		SELECT m.id FROM milestone_aliases a JOIN milestones m ON m.id = a.milestone_id
		WHERE a.project_id = ? AND a.name = ?`+originGate), projectID, name).Scan(&id)
	if err == nil {
		return id, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", false, fmt.Errorf("milestone alias resolve: %w", err)
	}
	return "", false, nil
}

// autoMaterializeMilestone creates the entity on first sight
// (origin='ingest', status='open') under the per-project cap: open
// ingest-origin milestones must stay under model.MilestoneAutoCreateCap
// (default 100). Returns (id, nil) on create, ("", nil) when the cap
// holds the run unassigned, and an error only on real DB failures.
// The cap check is best-effort under concurrency (a simultaneous batch
// may overshoot it by a hair — the guard rail is cardinality control,
// not an invariant); a same-name race that loses the INSERT rides the
// winner via ON CONFLICT DO NOTHING + re-select (see below).
func (d *DB) autoMaterializeMilestone(ctx context.Context, ex MilestoneExecer,
	org, projectID, name, kind string, now int64, capOverride int) (string, bool, error) {
	capLimit := capOverride
	if capOverride <= 0 {
		capLimit = model.MilestoneAutoCreateCap
	}
	var openCount int
	if err := ex.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM milestones WHERE project_id = ? AND origin = 'ingest' AND status = 'open'`),
		projectID).Scan(&openCount); err != nil {
		return "", false, fmt.Errorf("milestone cap count: %w", err)
	}
	if openCount >= capLimit {
		return "", false, nil
	}
	if kind == "" {
		kind = model.MilestoneKindMilestone
	}
	id := model.NewID(milestoneIDPrefix) // grammar: 26-char ULID body, 30 total (ids.NewWithPrefix overflows VARCHAR(30) on Postgres)
	// ON CONFLICT DO NOTHING + re-select (portable across both
	// dialects), NOT catch-violation-then-query: on Postgres a unique
	// violation ABORTS the whole transaction (SQLSTATE 25P02 — every
	// later statement fails until rollback), so the same-tx re-resolve
	// the SQLite catch enabled would fail the ENTIRE BATCH over a
	// benign same-name race. DO IGNORE keeps the tx alive; the re-select
	// then rides the winner. (SQLite honors target-less ON CONFLICT DO
	// NOTHING since 3.24; Postgres since forever.)
	res, err := ex.ExecContext(ctx, d.Rebind(`
		INSERT INTO milestones (id, org_id, project_id, name, kind, status, origin, created_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, 'open', 'ingest', ?, ?, 'system')
		ON CONFLICT DO NOTHING`),
		id, org, projectID, name, kind, now, now)
	if err != nil {
		return "", false, fmt.Errorf("milestone auto-materialize: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// A concurrent batch materialized the same name first:
		// re-resolve and ride the winner — never fail the batch.
		got, ok, rerr := d.resolveMilestoneByName(ctx, ex, projectID, name, false)
		if rerr != nil {
			return "", false, fmt.Errorf("milestone auto-materialize re-resolve: %w", rerr)
		}
		if !ok {
			// The insert was ignored but the name does not resolve — a
			// non-name unique constraint collided; surface it (never mis-
			// report the cap over a real anomaly).
			return "", false, fmt.Errorf("milestone auto-materialize: name %q conflicted on a non-name constraint", name)
		}
		return got, true, nil
	}
	return id, true, nil
}

// DeriveTestRunMilestone is THE derivation (idempotent; manual always
// wins). Runs inside the caller's transaction (ex) after a property
// write, after a Re-derive rule change, or standalone. org is the
// testrun's org (used for auto-materialized rows' stamp); projectID and
// runID locate the run.
//
// Semantics (OPINION.md Part 2):
//   - setting off            → skipped, nothing written;
//   - milestone_source manual → skipped — ingest never overwrites a
//     manual assignment; clearing it re-derives (the caller re-writes
//     the pair, then calls this);
//   - no rule matches         → a source-derived assignment is CLEARED,
//     an unassigned run stays unassigned (no_match);
//   - a matched name resolves by name, then alias, then (auto only)
//     auto-materializes under the cap; tracker_only resolves only
//     tracker-origin entities and never creates;
//   - unchanged assignments write nothing.
//
// STALE-KEEP DECISION (review item): when the engine CANNOT decide —
// tracker_only with a name that is not a tracker entity, or the
// auto-create cap holding the run — an existing source-derived
// assignment is KEPT as-is (possibly stale), never silently cleared.
// Clearing happens only on a POSITIVE no-match (the rules yield
// nothing). Least surprise: a guard rail or a tracker policy must not
// rewrite assignments the rules did derive earlier.
//
// MANUAL-WINS UNDER CONCURRENCY: both engine writes carry
// `AND (milestone_source IS NULL OR milestone_source = 'source')` — a
// manual assignment that lands between the engine's read and its write
// makes the UPDATE match 0 rows and the outcome is skipped (the manual
// row wins even mid-derivation).
func (d *DB) DeriveTestRunMilestone(ctx context.Context, ex MilestoneExecer,
	org, projectID, runID string, now int64) (MilestoneDeriveOutcome, error) {
	return d.deriveTestRunMilestone(ctx, ex, org, projectID, runID, now, 0)
}

// DeriveTestRunMilestoneCapped is DeriveTestRunMilestone with an
// explicit auto-create cap (tests dial the 100-cap down); capOverride
// <= 0 keeps the default.
func (d *DB) DeriveTestRunMilestoneCapped(ctx context.Context, ex MilestoneExecer,
	org, projectID, runID string, now int64, capOverride int) (MilestoneDeriveOutcome, error) {
	return d.deriveTestRunMilestone(ctx, ex, org, projectID, runID, now, capOverride)
}

func (d *DB) deriveTestRunMilestone(ctx context.Context, ex MilestoneExecer,
	org, projectID, runID string, now int64, capOverride int) (MilestoneDeriveOutcome, error) {
	setting, err := d.milestoneAutoCreate(ctx, ex, projectID)
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	if setting == model.MilestoneAutoCreateOff {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveSkipped}, nil
	}

	var curID sql.NullString
	var curSource sql.NullString
	err = ex.QueryRowContext(ctx, d.Rebind(
		`SELECT milestone_id, milestone_source FROM testruns WHERE id = ?`), runID).Scan(&curID, &curSource)
	if errors.Is(err, sql.ErrNoRows) {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveSkipped}, nil
	}
	if err != nil {
		return MilestoneDeriveOutcome{}, fmt.Errorf("milestone assignment read: %w", err)
	}
	if curSource.Valid && curSource.String == model.TestRunMilestoneSourceManual {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveSkipped}, nil // manual always wins
	}

	// The run's properties, reduced by the engine's precedence law.
	props := []model.Property{}
	prows, err := ex.QueryContext(ctx, d.Rebind(
		`SELECT key, value, source FROM testrun_properties WHERE testrun_id = ?`), runID)
	if err != nil {
		return MilestoneDeriveOutcome{}, fmt.Errorf("milestone props read: %w", err)
	}
	for prows.Next() {
		var p model.Property
		if err := prows.Scan(&p.Key, &p.Value, &p.Source); err != nil {
			_ = prows.Close()
			return MilestoneDeriveOutcome{}, fmt.Errorf("milestone props scan: %w", err)
		}
		props = append(props, p)
	}
	_ = prows.Close()
	if err := prows.Err(); err != nil {
		return MilestoneDeriveOutcome{}, fmt.Errorf("milestone props read: %w", err)
	}

	rules, err := d.EffectiveMilestoneRules(ctx, ex, projectID)
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	der, matched := model.ResolveMilestoneName(rules, props)
	oldID := ""
	if curID.Valid {
		oldID = curID.String
	}
	if !matched {
		if curID.Valid && curSource.String == model.TestRunMilestoneSourceDerived {
			wrote, err := engineClearMilestone(ctx, d, ex, runID)
			if err != nil {
				return MilestoneDeriveOutcome{}, err
			}
			if !wrote {
				// A manual assignment landed mid-derivation: it wins.
				return MilestoneDeriveOutcome{Action: MilestoneDeriveSkipped}, nil
			}
			return MilestoneDeriveOutcome{Action: MilestoneDeriveCleared, OldMilestoneID: oldID}, nil
		}
		return MilestoneDeriveOutcome{Action: MilestoneDeriveNoMatch}, nil
	}

	trackerOnly := setting == model.MilestoneAutoCreateTrackerOnly
	mstID, found, err := d.resolveMilestoneByName(ctx, ex, projectID, der.Name, trackerOnly)
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	if !found && setting == model.MilestoneAutoCreateAuto {
		mstID, found, err = d.autoMaterializeMilestone(ctx, ex, org, projectID, der.Name, der.Kind, now, capOverride)
		if err != nil {
			return MilestoneDeriveOutcome{}, err
		}
		if !found {
			return MilestoneDeriveOutcome{
				Action:   MilestoneDeriveCapped,
				Name:     der.Name,
				RuleName: der.RuleName,
				Warning:  fmt.Sprintf("milestone auto-create cap reached (%d open auto-created milestones) — run stays unassigned", capOverrideOr(capOverride)),
			}, nil
		}
	}
	if !found {
		// tracker_only and the name is not a tracker entity: unassigned.
		return MilestoneDeriveOutcome{Action: MilestoneDeriveNoMatch, Name: der.Name, RuleName: der.RuleName}, nil
	}

	if curID.Valid && curID.String == mstID && curSource.String == model.TestRunMilestoneSourceDerived {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveUnchanged, MilestoneID: mstID, Name: der.Name, RuleName: der.RuleName}, nil
	}
	wrote, err := engineAssignMilestone(ctx, d, ex, runID, mstID)
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	if !wrote {
		// A manual assignment landed mid-derivation: it wins.
		return MilestoneDeriveOutcome{Action: MilestoneDeriveSkipped}, nil
	}
	return MilestoneDeriveOutcome{Action: MilestoneDeriveAssigned, MilestoneID: mstID, Name: der.Name, RuleName: der.RuleName, OldMilestoneID: oldID}, nil
}

// engineAssignMilestone and engineClearMilestone are the engine's only
// testrun writes. Both are MANUAL-GUARDED: the WHERE admits only rows
// currently unassigned or source-derived, so a manual assignment that
// commits between the engine's read and its write yields 0 affected
// rows (wrote=false) instead of overwriting the operator's truth.
func engineAssignMilestone(ctx context.Context, d *DB, ex MilestoneExecer, runID, mstID string) (bool, error) {
	res, err := ex.ExecContext(ctx, d.Rebind(`
		UPDATE testruns SET milestone_id = ?, milestone_source = 'source'
		WHERE id = ? AND (milestone_source IS NULL OR milestone_source = 'source')`), mstID, runID)
	if err != nil {
		return false, fmt.Errorf("milestone assign: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func engineClearMilestone(ctx context.Context, d *DB, ex MilestoneExecer, runID string) (bool, error) {
	res, err := ex.ExecContext(ctx, d.Rebind(`
		UPDATE testruns SET milestone_id = NULL, milestone_source = NULL
		WHERE id = ? AND (milestone_source IS NULL OR milestone_source = 'source')`), runID)
	if err != nil {
		return false, fmt.Errorf("milestone clear: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func capOverrideOr(capOverride int) int {
	if capOverride <= 0 {
		return model.MilestoneAutoCreateCap
	}
	return capOverride
}

// ReDeriveWalked is one walked run of a re-derive chunk: the id plus
// the (created_at, id) keyset coordinates of the row, so callers loop
// chunks to completion by passing the last walked row back in.
type ReDeriveWalked struct {
	ID        string
	CreatedAt int64
}

// ReDeriveChunk walks up to `limit` SOURCE-derived runs of the project
// oldest-first, KEYSET-BOUNDED: only rows strictly after
// (afterAt, afterID) in (created_at, id) order. The cursor is what
// makes repeated chunk walks progress — rows that re-derive to another
// source assignment stay in the walk set and would otherwise re-appear
// in every chunk forever (the oldest-N window never advanced). Manual
// rows are never touched by construction — the WHERE pins
// milestone_source='source'. dryRun=true computes outcomes against
// reads only and writes nothing (the preview runs the same walk).
func (d *DB) ReDeriveChunk(ctx context.Context, ex MilestoneExecer, org, projectID string,
	afterAt int64, afterID string, limit int, dryRun bool, now int64) ([]ReDeriveWalked, []MilestoneDeriveOutcome, error) {
	if limit <= 0 {
		limit = 500
	}
	where := `project_id = ? AND milestone_source = 'source'`
	args := []any{projectID}
	if afterID != "" || afterAt > 0 {
		where += ` AND (created_at > ? OR (created_at = ? AND id > ?))`
		args = append(args, afterAt, afterAt, afterID)
	}
	rows, err := ex.QueryContext(ctx, d.Rebind(`
		SELECT id, created_at FROM testruns
		WHERE `+where+`
		ORDER BY created_at, id LIMIT ?`), append(args, limit)...)
	if err != nil {
		return nil, nil, fmt.Errorf("re-derive chunk select: %w", err)
	}
	var walked []ReDeriveWalked
	for rows.Next() {
		var w ReDeriveWalked
		if err := rows.Scan(&w.ID, &w.CreatedAt); err != nil {
			_ = rows.Close()
			return nil, nil, fmt.Errorf("re-derive chunk scan: %w", err)
		}
		walked = append(walked, w)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("re-derive chunk select: %w", err)
	}
	outcomes := make([]MilestoneDeriveOutcome, 0, len(walked))
	for _, w := range walked {
		out, err := d.deriveDryOrWet(ctx, ex, org, projectID, w.ID, now, dryRun)
		if err != nil {
			return walked, outcomes, err
		}
		outcomes = append(outcomes, out)
	}
	return walked, outcomes, nil
}

// ReDeriveMore answers whether any walkable (source-derived) row exists
// after the keyset cursor — the completion probe behind the truncated
// flag: a chunk walk that stopped at its bound reports whether more
// rows remain without re-walking them.
func (d *DB) ReDeriveMore(ctx context.Context, q MilestoneQueryer, projectID string, afterAt int64, afterID string) (bool, error) {
	where := `project_id = ? AND milestone_source = 'source'`
	args := []any{projectID}
	if afterID != "" || afterAt > 0 {
		where += ` AND (created_at > ? OR (created_at = ? AND id > ?))`
		args = append(args, afterAt, afterAt, afterID)
	}
	var one int
	err := q.QueryRowContext(ctx, d.Rebind(`
		SELECT 1 FROM testruns WHERE `+where+` LIMIT 1`), args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("re-derive more probe: %w", err)
	}
	return true, nil
}

// deriveDryOrWet computes one derivation, skipping the writes when dry
// (the preview answers "what WOULD change": assigned/cleared both mean
// would-change; unchanged/no_match mean no change).
func (d *DB) deriveDryOrWet(ctx context.Context, ex MilestoneExecer,
	org, projectID, runID string, now int64, dry bool) (MilestoneDeriveOutcome, error) {
	if !dry {
		return d.DeriveTestRunMilestone(ctx, ex, org, projectID, runID, now)
	}
	// Dry run: same walk, no writes. The wet path's UPDATEs are the only
	// difference, so the preview replays the reads and reports the
	// would-be action.
	setting, err := d.milestoneAutoCreate(ctx, ex, projectID)
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	if setting == model.MilestoneAutoCreateOff {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveSkipped}, nil
	}
	var curID sql.NullString
	var curSource sql.NullString
	err = ex.QueryRowContext(ctx, d.Rebind(
		`SELECT milestone_id, milestone_source FROM testruns WHERE id = ?`), runID).Scan(&curID, &curSource)
	if errors.Is(err, sql.ErrNoRows) {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveSkipped}, nil
	}
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	if curSource.Valid && curSource.String == model.TestRunMilestoneSourceManual {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveSkipped}, nil
	}
	props := []model.Property{}
	prows, err := ex.QueryContext(ctx, d.Rebind(
		`SELECT key, value, source FROM testrun_properties WHERE testrun_id = ?`), runID)
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	for prows.Next() {
		var p model.Property
		if err := prows.Scan(&p.Key, &p.Value, &p.Source); err != nil {
			_ = prows.Close()
			return MilestoneDeriveOutcome{}, err
		}
		props = append(props, p)
	}
	_ = prows.Close()
	if err := prows.Err(); err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	rules, err := d.EffectiveMilestoneRules(ctx, ex, projectID)
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	der, matched := model.ResolveMilestoneName(rules, props)
	if !matched {
		if curID.Valid && curSource.String == model.TestRunMilestoneSourceDerived {
			return MilestoneDeriveOutcome{Action: MilestoneDeriveCleared}, nil
		}
		return MilestoneDeriveOutcome{Action: MilestoneDeriveNoMatch}, nil
	}
	trackerOnly := setting == model.MilestoneAutoCreateTrackerOnly
	mstID, found, err := d.resolveMilestoneByName(ctx, ex, projectID, der.Name, trackerOnly)
	if err != nil {
		return MilestoneDeriveOutcome{}, err
	}
	if !found && setting == model.MilestoneAutoCreateAuto {
		// Would auto-materialize — under the cap (the count check is a
		// read, safe in dry mode).
		var openCount int
		if err := ex.QueryRowContext(ctx, d.Rebind(
			`SELECT COUNT(*) FROM milestones WHERE project_id = ? AND origin = 'ingest' AND status = 'open'`),
			projectID).Scan(&openCount); err != nil {
			return MilestoneDeriveOutcome{}, err
		}
		if openCount >= model.MilestoneAutoCreateCap {
			return MilestoneDeriveOutcome{Action: MilestoneDeriveCapped, Name: der.Name, RuleName: der.RuleName}, nil
		}
		return MilestoneDeriveOutcome{Action: MilestoneDeriveAssigned, Name: der.Name, RuleName: der.RuleName}, nil
	}
	if !found {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveNoMatch, Name: der.Name, RuleName: der.RuleName}, nil
	}
	if curID.Valid && curID.String == mstID && curSource.String == model.TestRunMilestoneSourceDerived {
		return MilestoneDeriveOutcome{Action: MilestoneDeriveUnchanged, MilestoneID: mstID}, nil
	}
	return MilestoneDeriveOutcome{Action: MilestoneDeriveAssigned, MilestoneID: mstID, Name: der.Name, RuleName: der.RuleName}, nil
}
