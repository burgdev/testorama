// Finish detection (spec 05, ordered explicit-first): the explicit finish
// endpoint and implicit batch finish live in ingest; this loop owns the
// heartbeat-timeout auto-finish for abandoned live launches (reason:
// timeout) plus outbox window pruning. executor.json stays a hint only.
package live

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ingest"
)

// HeartbeatPropKey is the launch property recording the last heartbeat ms.
const HeartbeatPropKey = "_heartbeat_at"

// sweepOnce runs one finisher + prune pass.
func (m *Manager) sweepOnce(ctx context.Context) error {
	if err := m.finishTimedOut(ctx); err != nil {
		return err
	}
	return m.pruneOutbox(ctx)
}

// finishTimedOut finishes live launches whose last activity (creation,
// latest upload batch, or heartbeat) is older than HeartbeatTimeout.
// Activity proxy: every upload writes an upload_batches row; heartbeat
// POSTs write the _heartbeat_at launch property.
func (m *Manager) finishTimedOut(ctx context.Context) error {
	cutoff := time.Now().UnixMilli() - m.opt.HeartbeatTimeout.Milliseconds()
	// The scalar-max keyword differs by dialect (MAX on SQLite, GREATEST
	// on Postgres); both bodies are literals — every value is a bound
	// parameter (no interpolation).
	const sqliteBody = `
		SELECT l.id, l.project_id FROM launches l
		WHERE l.lifecycle = 'live' AND MAX(
			l.created_at,
			COALESCE((SELECT MAX(COALESCE(b.completed_at, b.created_at))
			          FROM upload_batches b WHERE b.launch_id = l.id), 0),
			COALESCE((SELECT MAX(CAST(p.value AS INTEGER))
			          FROM launch_properties p
			          WHERE p.launch_id = l.id AND p.key = ?), 0)
		) < ?`
	const postgresBody = `
		SELECT l.id, l.project_id FROM launches l
		WHERE l.lifecycle = 'live' AND GREATEST(
			l.created_at,
			COALESCE((SELECT MAX(COALESCE(b.completed_at, b.created_at))
			          FROM upload_batches b WHERE b.launch_id = l.id), 0),
			COALESCE((SELECT MAX(CAST(p.value AS INTEGER))
			          FROM launch_properties p
			          WHERE p.launch_id = l.id AND p.key = ?), 0)
		) < ?`
	body := sqliteBody
	if m.db.Dialect == "postgres" {
		body = postgresBody
	}
	rows, err := m.db.Read.QueryContext(ctx, m.db.Rebind(body), HeartbeatPropKey, cutoff)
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
		if err := m.finishLaunch(ctx, s.project, s.id); err != nil {
			return err
		}
	}
	return nil
}

// finishLaunch applies the guarded timeout finish + launch.finished event.
func (m *Manager) finishLaunch(ctx context.Context, projectID, launchID string) error {
	tx, err := m.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, m.db.Rebind(
		`UPDATE launches SET lifecycle = 'finished', finish_reason = 'timeout', finished_at = ?
		 WHERE id = ? AND lifecycle = 'live'`), time.Now().UnixMilli(), launchID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return tx.Commit() // finished concurrently; nothing to do
	}
	e := events.New(events.LaunchFinished, projectID, launchID,
		map[string]any{"reason": events.ReasonTimeout})
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, m.db.Rebind(`
		INSERT INTO event_outbox (id, event_type, project_id, launch_id, actor, payload, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`),
		e.ID, e.Type, e.ProjectID, e.LaunchID, e.Actor, payload, e.CreatedAt); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	// Launch-duration histogram (spec 11): the timeout finish path feeds
	// the same series as explicit + implicit-batch finishes. Best-effort.
	if m.opt.Metrics != nil {
		var created, finished int64
		if qerr := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
			`SELECT created_at, finished_at FROM launches WHERE id = ?`), launchID).
			Scan(&created, &finished); qerr == nil && finished > 0 {
			d := float64(finished-created) / 1000
			if d < 0 {
				d = 0
			}
			m.opt.Metrics.LaunchFinished(projectID, d)
		}
	}
	m.log.Info("auto-finished stale live launch (heartbeat timeout)",
		"launch", launchID, "timeout", m.opt.HeartbeatTimeout.String())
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

// Heartbeat records a launch heartbeat (activity signal for the finisher).
// Non-live launches reject with 409 (spec 05 closed-launch posture) and the
// property is NOT written — heartbeats apply to live launches only.
func (m *Manager) Heartbeat(ctx context.Context, projectID, launchID string) (int64, error) {
	var lifecycle string
	err := m.db.Read.QueryRowContext(ctx, m.db.Rebind(
		`SELECT lifecycle FROM launches WHERE id = ? AND project_id = ?`), launchID, projectID).Scan(&lifecycle)
	if err != nil {
		return 0, err
	}
	if lifecycle != "live" {
		return 0, &ingest.APIError{Status: 409, Code: "launch-not-live",
			Message:  "launch is " + lifecycle + "; heartbeats apply to live launches only",
			Guidance: "start a new launch for a new run; a finished launch no longer tracks liveness"}
	}
	now := time.Now().UnixMilli()
	if _, err := m.db.Write.ExecContext(ctx, m.db.Rebind(`
		INSERT INTO launch_properties (launch_id, key, value, source)
		VALUES (?, ?, ?, 'heartbeat')
		ON CONFLICT (launch_id, key, source) DO UPDATE SET value = excluded.value`),
		launchID, HeartbeatPropKey, strconv.FormatInt(now, 10)); err != nil {
		return 0, err
	}
	return now, nil
}
