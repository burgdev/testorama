package schedule

// store.go — the schedules table CRUD (migration 00022) over the shared
// db.DB handle: raw portable SQL + Rebind, like every store in the tree
// (the raw-portable-SQL rule; no ORM).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
)

// ErrNotFound names a missing schedule row (API 404 lane).
var ErrNotFound = errors.New("schedule: not found")

// ErrNameExists names a duplicate (project, name) (API 409 lane).
var ErrNameExists = errors.New("schedule: name already exists in project")

const schedCols = `id, project_id, name, cron, every_ms, anchor, action, enabled,
	last_run_at, next_run_at, last_outcome, consecutive_failures, pending_job, pending_since,
	created_by, created_at, updated_at`

// Store owns the schedules table.
type Store struct{ d *db.DB }

// NewStore builds the store over the shared DB handle.
func NewStore(d *db.DB) *Store { return &Store{d: d} }

// jsonMarshalAction / jsonUnmarshalAction carry the action column (the
// column is TEXT JSON — portability rule; errors mean a corrupt row,
// surfaced loudly rather than silently dropped).
func jsonMarshalAction(a Action) (string, error) {
	raw, err := json.Marshal(a)
	return string(raw), err
}

func jsonUnmarshalAction(raw string, a *Action) error {
	if raw == "" {
		return nil
	}
	return json.Unmarshal([]byte(raw), a)
}

// isUniqueViolation matches both dialects (SQLite's message vs Postgres'
// SQLSTATE 23505) — the (project_id, name) uniqueness lane.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint") || // SQLite
		strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "23505") // Postgres SQLSTATE unique_violation
}

func scanSchedule(scan func(...any) error) (*Schedule, error) {
	var s Schedule
	var action string
	var enabled int
	if err := scan(&s.ID, &s.ProjectID, &s.Name, &s.Cron, &s.Every, &s.Anchor, &action, &enabled,
		&s.LastRunAt, &s.NextRunAt, &s.LastOutcome, &s.ConsecutiveFailures, &s.PendingJob, &s.PendingSince,
		&s.CreatedBy, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return nil, err
	}
	s.Every = time.Duration(s.Every) * time.Millisecond
	s.Enabled = enabled != 0
	if err := jsonUnmarshalAction(action, &s.Action); err != nil {
		return nil, err
	}
	return &s, nil
}

// Create inserts a new schedule (id minted here when empty).
func (st *Store) Create(ctx context.Context, s *Schedule) error {
	if s.ID == "" {
		s.ID = ids.New()
	}
	now := time.Now().UnixMilli()
	if s.CreatedAt == 0 {
		s.CreatedAt = now
	}
	s.UpdatedAt = now
	raw, err := jsonMarshalAction(s.Action)
	if err != nil {
		return fmt.Errorf("schedule: action encode: %w", err)
	}
	enabled := 0
	if s.Enabled {
		enabled = 1
	}
	_, err = st.d.Write.ExecContext(ctx, st.d.Rebind(
		`INSERT INTO schedules (id, project_id, name, cron, every_ms, anchor, action, enabled,
			last_run_at, next_run_at, last_outcome, consecutive_failures, pending_job, pending_since,
			created_by, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`),
		s.ID, s.ProjectID, s.Name, s.Cron, s.Every.Milliseconds(), s.Anchor, raw, enabled,
		s.LastRunAt, s.NextRunAt, s.LastOutcome, s.ConsecutiveFailures, s.PendingJob, s.PendingSince,
		s.CreatedBy, s.CreatedAt, s.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrNameExists
		}
		return fmt.Errorf("schedule: create: %w", err)
	}
	return nil
}

// Update persists a full-row update (the API's PUT semantics).
func (st *Store) Update(ctx context.Context, s *Schedule) error {
	s.UpdatedAt = time.Now().UnixMilli()
	raw, err := jsonMarshalAction(s.Action)
	if err != nil {
		return fmt.Errorf("schedule: action encode: %w", err)
	}
	enabled := 0
	if s.Enabled {
		enabled = 1
	}
	res, err := st.d.Write.ExecContext(ctx, st.d.Rebind(
		`UPDATE schedules SET name=?, cron=?, every_ms=?, anchor=?, action=?, enabled=?,
			next_run_at=?, consecutive_failures=?, updated_at=? WHERE id=? AND project_id=?`),
		s.Name, s.Cron, s.Every.Milliseconds(), s.Anchor, raw, enabled,
		s.NextRunAt, s.ConsecutiveFailures, s.UpdatedAt, s.ID, s.ProjectID)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrNameExists
		}
		return fmt.Errorf("schedule: update: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Get loads one schedule within its project.
func (st *Store) Get(ctx context.Context, projectID, id string) (*Schedule, error) {
	row := st.d.Read.QueryRowContext(ctx, st.d.Rebind(
		`SELECT `+schedCols+` FROM schedules WHERE id=? AND project_id=?`), id, projectID)
	s, err := scanSchedule(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return s, err
}

// List loads a project's schedules ordered by name.
func (st *Store) List(ctx context.Context, projectID string) ([]*Schedule, error) {
	rows, err := st.d.Read.QueryContext(ctx, st.d.Rebind(
		`SELECT `+schedCols+` FROM schedules WHERE project_id=? ORDER BY name`), projectID)
	if err != nil {
		return nil, fmt.Errorf("schedule: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []*Schedule
	for rows.Next() {
		s, err := scanSchedule(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Count reports the total schedule rows (the boot check that decides
// whether the tick lane needs to start).
func (st *Store) Count(ctx context.Context) (int, error) {
	var n int
	if err := st.d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM schedules`).Scan(&n); err != nil {
		return 0, fmt.Errorf("schedule: count: %w", err)
	}
	return n, nil
}

// Delete removes one schedule within its project.
func (st *Store) Delete(ctx context.Context, projectID, id string) error {
	res, err := st.d.Write.ExecContext(ctx, st.d.Rebind(
		`DELETE FROM schedules WHERE id=? AND project_id=?`), id, projectID)
	if err != nil {
		return fmt.Errorf("schedule: delete: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetEnabled flips the enabled flag; enabling recomputes the next slot
// from now (a long-disabled schedule owes no catch-up for its disabled
// span) and resets the failure counter (the operator acted — a stale
// alert streak must not fire the moment it re-arms).
func (st *Store) SetEnabled(ctx context.Context, projectID, id string, enabled bool, nextRunAt int64) error {
	e := 0
	if enabled {
		e = 1
	}
	res, err := st.d.Write.ExecContext(ctx, st.d.Rebind(
		`UPDATE schedules SET enabled=?, next_run_at=?, consecutive_failures=0, updated_at=? WHERE id=? AND project_id=?`),
		e, nextRunAt, time.Now().UnixMilli(), id, projectID)
	if err != nil {
		return fmt.Errorf("schedule: set-enabled: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Due loads every schedule that needs tick attention: one with an
// unsettled pending fire (even a DISABLED one — the fired import still
// deserves its settle), or an enabled schedule with a due/stale next
// slot. Ordering by next_run_at makes the pass deterministic.
func (st *Store) Due(ctx context.Context, nowMs int64) ([]*Schedule, error) {
	rows, err := st.d.Read.QueryContext(ctx, st.d.Rebind(
		`SELECT `+schedCols+` FROM schedules
		 WHERE pending_job != '' OR (enabled=1 AND next_run_at <= ?) ORDER BY next_run_at`),
		nowMs)
	if err != nil {
		return nil, fmt.Errorf("schedule: due: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []*Schedule
	for rows.Next() {
		s, err := scanSchedule(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// RecordFire persists one fire's outcome fields: enqueue success parks
// the pending job for settle; an enqueue failure counts immediately and
// advances the slot.
func (st *Store) RecordFire(ctx context.Context, id string, lastRunAt, nextRunAt int64, pendingJob string, pendingSince int64, failures int, lastOutcome string) error {
	_, err := st.d.Write.ExecContext(ctx, st.d.Rebind(
		`UPDATE schedules SET last_run_at=?, next_run_at=?, pending_job=?, pending_since=?,
			consecutive_failures=?, last_outcome=?, updated_at=? WHERE id=?`),
		lastRunAt, nextRunAt, pendingJob, pendingSince, failures, lastOutcome, time.Now().UnixMilli(), id)
	return err
}

// RecordSettle closes a pending fire: outcome ok resets the failure
// streak, outcome error bumps it. pending_job clears either way.
func (st *Store) RecordSettle(ctx context.Context, id string, outcome string, failures int) error {
	_, err := st.d.Write.ExecContext(ctx, st.d.Rebind(
		`UPDATE schedules SET pending_job='', pending_since=0, last_outcome=?, consecutive_failures=?, updated_at=? WHERE id=?`),
		outcome, failures, time.Now().UnixMilli(), id)
	return err
}

// ImportOutcome reads the durable terminal state of one fired import
// job from the jobs registry table (cross-process: the row is DB state,
// not memory). exists=false means not claimed yet (or already pruned).
func (st *Store) ImportOutcome(ctx context.Context, jobName string) (outcome string, leaseUntil int64, exists bool, err error) {
	err = st.d.Read.QueryRowContext(ctx, st.d.Rebind(
		`SELECT last_outcome, lease_until FROM jobs WHERE name=?`), jobName).Scan(&outcome, &leaseUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, false, nil
	}
	if err != nil {
		return "", 0, false, fmt.Errorf("schedule: import outcome: %w", err)
	}
	return outcome, leaseUntil, true, nil
}
