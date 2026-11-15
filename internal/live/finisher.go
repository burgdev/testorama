// Finish detection (spec 05, ordered explicit-first): the explicit finish
// endpoint and implicit batch finish live in ingest; this loop owns the
// heartbeat-timeout auto-finish for abandoned live testRuns (reason:
// timeout) plus outbox window pruning. executor.json stays a hint only.
package live

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// HeartbeatPropKey is the testRun property recording the last heartbeat ms.
const HeartbeatPropKey = "_heartbeat_at"

// sweepOnce runs one finisher + prune pass.
func (m *Manager) sweepOnce(ctx context.Context) error {
	if err := m.finishTimedOut(ctx); err != nil {
		return err
	}
	return m.pruneOutbox(ctx)
}

// stalePredSQLite / stalePredPostgres are the staleness predicate —
// the LAST-ACTIVITY MAX (creation, latest upload batch, heartbeat
// property, lease refresh) older than the cutoff — shared VERBATIM by
// the stale SELECT and the finisher's claim UPDATE (add-audit-followups:
// the upload-lease review's finisher note — the claim used to guard on
// lifecycle='live' alone, so a lease/heartbeat refresh landing between
// the stale SELECT and the claim still finished the run: a spurious
// timeout. The same expression in both statements closes the window:
// the claim re-proves staleness at UPDATE time, and a refresh that won
// the race makes RowsAffected 0 — the run stays live). Written WITHOUT
// a table alias (SQLite UPDATE targets cannot be aliased; bare columns
// stay unambiguous — the statement touches exactly one table).
//
// The heartbeat leg reads the WRITE-TIME num_value projection (00045,
// B3R2-01), NEVER CAST(p.value AS INTEGER): a heartbeat is a 13-digit
// unix-ms value (~1.7e12) and Postgres INTEGER is int4 (max ~2.1e9),
// so the old text cast overflowed on the first finisher pass after any
// heartbeat and live testRuns NEVER timed out on Postgres. Junk text
// (a file-sourced _heartbeat_at) projects NULL and MAX ignores NULLs —
// junk neither raises nor delays; staleness falls back to the other
// legs. Every testrun_properties writer carries the projection
// (model.PropNumProjection), pinned by the query CAST lint.
//
// B3R3-01 (the HEARTBEAT SOURCE law): the heartbeat term weighs
// heartbeat-SOURCED rows only (p.source = 'heartbeat' — the marker the
// real writer stamps at Heartbeat() below). The PK is (testrun_id,
// key, source), so a results file can land a far-future NUMERIC
// _heartbeat_at row (grammar-valid, projected) BESIDE the heartbeat
// row — without the source filter that value wins the MAX and pins
// the run live forever (a file property is not liveness).
const stalePredSQLite = `MAX(
	created_at,
	COALESCE((SELECT MAX(COALESCE(b.completed_at, b.created_at))
	          FROM upload_batches b WHERE b.testrun_id = testruns.id), 0),
	COALESCE((SELECT MAX(p.num_value)
	          FROM testrun_properties p
	          WHERE p.testrun_id = testruns.id AND p.key = ? AND p.source = 'heartbeat'), 0),
	COALESCE(lease_refreshed_at, 0)
) < ?`

const stalePredPostgres = `GREATEST(
	created_at,
	COALESCE((SELECT MAX(COALESCE(b.completed_at, b.created_at))
	          FROM upload_batches b WHERE b.testrun_id = testruns.id), 0),
	COALESCE((SELECT MAX(p.num_value)
	          FROM testrun_properties p
	          WHERE p.testrun_id = testruns.id AND p.key = ? AND p.source = 'heartbeat'), 0),
	COALESCE(lease_refreshed_at, 0)
) < ?`

// finishTimedOut finishes live testRuns whose last activity (creation,
// latest upload batch, heartbeat, or upload-lease refresh) is older than
// HeartbeatTimeout. Activity proxy: every upload writes an upload_batches
// row; heartbeat POSTs write the _heartbeat_at testRun property; the
// upload lease's refresh timestamp (openspec add-upload-lease) rides the
// same MAX — a warm lease delays the timeout finish exactly one grace
// window past its last refresh, and a lease that stops being refreshed
// lapses into this same honest timeout (never a forever-live zombie).
func (m *Manager) finishTimedOut(ctx context.Context) error {
	cutoff := time.Now().UnixMilli() - m.opt.HeartbeatTimeout.Milliseconds()
	// The scalar-max keyword differs by dialect (MAX on SQLite, GREATEST
	// on Postgres); both bodies are literals — every value is a bound
	// parameter (no interpolation).
	pred := stalePredSQLite
	if m.db.Dialect == "postgres" {
		pred = stalePredPostgres
	}
	rows, err := m.db.Read.QueryContext(ctx, m.db.Rebind(`
		SELECT id, project_id FROM testruns
		WHERE lifecycle = 'live' AND `+pred), HeartbeatPropKey, cutoff)
	if err != nil {
		return err
	}
	var stale []struct{ id, project string }
	for rows.Next() {
		var id, project string
		if err := rows.Scan(&id, &project); err != nil {
			_ = rows.Close()
			return err
		}
		stale = append(stale, struct{ id, project string }{id, project})
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, s := range stale {
		if err := m.finishTestRun(ctx, s.project, s.id, cutoff); err != nil {
			return err
		}
	}
	return nil
}

// finishTestRun applies the guarded timeout finish + testrun.finished
// event. The lifecycle claim runs FIRST — guarded on lifecycle='live'
// AND the SAME staleness predicate that selected the run (add-audit-
// followups: the claim-race fix; the cutoff is the finisher pass's own,
// so a lease/heartbeat refresh that lands between the stale SELECT and
// this claim makes RowsAffected 0 and the run stays live — never a
// spurious timeout) — then the verdict snapshot (defect state at
// the transition) is taken in the same transaction
// (add-run-verdict-known-fails).
func (m *Manager) finishTestRun(ctx context.Context, projectID, testRunID string, cutoff int64) error {
	pred := stalePredSQLite
	if m.db.Dialect == "postgres" {
		pred = stalePredPostgres
	}
	tx, err := m.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, m.db.Rebind(
		`UPDATE testruns SET lifecycle = 'finished', finish_reason = 'timeout', finished_at = ?
		 WHERE id = ? AND lifecycle = 'live' AND `+pred),
		time.Now().UnixMilli(), testRunID, HeartbeatPropKey, cutoff)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return tx.Commit() // finished concurrently or no longer stale — nothing to do
	}
	// Finish snapshot: verdict + fail counters from the defect state of
	// this exact moment (best-effort on the timeout path — a failure
	// aborts the finish claim too, so the sweep retries).
	counts, verr := ingest.RefreshVerdict(ctx, tx, m.db.Rebind, projectID, testRunID)
	if verr != nil {
		return verr
	}
	// Outbox ids are monotonic WITHIN this transaction (ids.EventSequencer),
	// exactly like the explicit and implicit finish paths: gate.outcome and
	// testrun.finished are minted in the same millisecond, and plain
	// time-ordered ids would order them 50/50 on their random suffixes —
	// consumers replaying by id (SSE resume, webhooks) must see the
	// emission order, gate.outcome first.
	evSeq := ids.NewEventSequencer()
	// Quality gates (add-quality-gates): same transaction as the
	// snapshot, same seam as the explicit and implicit finish paths.
	var finishedAt int64
	if err := tx.QueryRowContext(ctx, m.db.Rebind(
		`SELECT finished_at FROM testruns WHERE id = ?`), testRunID).Scan(&finishedAt); err != nil {
		return err
	}
	gate, gerr := ingest.EvaluateGatesAtFinish(ctx, tx, m.db.Rebind, projectID, testRunID,
		counts, finishedAt, func(e events.Event) error {
			e.ID = evSeq.Next()
			payload, err := json.Marshal(e.Payload)
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, m.db.Rebind(`
				INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)`),
				e.ID, e.Type, e.ProjectID, e.TestRunID, e.Actor, payload, e.CreatedAt)
			return err
		})
	if gerr != nil {
		return gerr
	}
	e := events.New(events.TestRunFinished, projectID, testRunID,
		ingest.FinishEventPayload(events.ReasonTimeout, counts, gate))
	e.ID = evSeq.Next()
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, m.db.Rebind(`
		INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`),
		e.ID, e.Type, e.ProjectID, e.TestRunID, e.Actor, payload, e.CreatedAt); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	// TestRun-duration histogram (spec 11): the timeout finish path feeds
	// the same series as explicit + implicit-batch finishes. Best-effort.
	if m.opt.Metrics != nil {
		var created, finished int64
		if qerr := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
			`SELECT created_at, finished_at FROM testruns WHERE id = ?`), testRunID).
			Scan(&created, &finished); qerr == nil && finished > 0 {
			d := float64(finished-created) / 1000
			if d < 0 {
				d = 0
			}
			m.opt.Metrics.TestRunFinished(projectID, d)
		}
	}
	m.log.Info("auto-finished stale live testRun (heartbeat timeout)",
		"testrun", testRunID, "timeout", m.opt.HeartbeatTimeout.String())
	return nil
}

// pruneOutbox keeps the newest Window rows (spec 05 retention).
func (m *Manager) pruneOutbox(ctx context.Context) error {
	var count int64
	if err := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
		`SELECT COUNT(*) FROM event_outbox`)).Scan(&count); err != nil {
		return err
	}
	if count <= int64(m.opt.Window)+int64(m.opt.Window)/4 {
		return nil
	}
	_, err := m.db.Write.ExecContext(ctx, m.db.Rebind(
		`DELETE FROM event_outbox WHERE id NOT IN
		 (SELECT id FROM event_outbox ORDER BY id DESC LIMIT ?)`), m.opt.Window)
	return err
}

// Heartbeat records a testRun heartbeat (activity signal for the finisher).
// Non-live testRuns reject with 409 (spec 05 closed-testRun posture) and the
// property is NOT written — heartbeats apply to live testRuns only.
func (m *Manager) Heartbeat(ctx context.Context, projectID, testRunID string) (int64, error) {
	var lifecycle string
	err := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
		`SELECT lifecycle FROM testruns WHERE id = ? AND project_id = ?`), testRunID, projectID).Scan(&lifecycle)
	if err != nil {
		return 0, err
	}
	if lifecycle != "live" {
		return 0, &ingest.APIError{Status: 409, Code: "testRun-not-live",
			Message:  "testRun is " + lifecycle + "; heartbeats apply to live testRuns only",
			Guidance: "start a new testRun for a new run; a finished testRun no longer tracks liveness"}
	}
	now := time.Now().UnixMilli()
	if _, err := m.db.Write.ExecContext(ctx, m.db.Rebind(`
		INSERT INTO testrun_properties (testrun_id, key, value, source, num_value)
		VALUES (?, ?, ?, 'heartbeat', ?)
		ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value, num_value = excluded.num_value`),
		testRunID, HeartbeatPropKey, strconv.FormatInt(now, 10), model.PropNumProjection(strconv.FormatInt(now, 10))); err != nil {
		return 0, err
	}
	// An OPEN upload lease refreshes with the heartbeat (openspec
	// add-upload-lease): a heartbeating uploader keeps its lease warm
	// through long quiet phases (multi-minute tus transfers, fetch
	// phases) — the conditional WHERE keeps heartbeats on lease-less runs
	// (watch agents, plain clients) from ever OPENING one.
	if _, err := m.db.Write.ExecContext(ctx, m.db.Rebind(`
		UPDATE testruns SET lease_refreshed_at = ?
		 WHERE id = ? AND lease_refreshed_at IS NOT NULL`), now, testRunID); err != nil {
		return 0, err
	}
	return now, nil
}
