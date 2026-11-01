// Lease helpers for the job registry (spec 09 "Background jobs": unified
// model — DB lease claimed with a heartbeat; a second serve against the
// same DB simply doesn't run jobs; accidental double-scheduling is
// impossible by construction). The lease row IS the single-instance lock;
// PG would allow advisory locks as well, but one portable mechanism keeps
// SQLite and Postgres behavior identical.

package db

import (
	"context"
	"fmt"
	"time"
)

// JobRow is the observability view of one registry job.
type JobRow struct {
	Name           string
	Owner          string
	LeaseUntil     int64 // unix ms; 0 = unleased
	HeartbeatAt    int64
	Runs           int64
	LastRunAt      int64
	LastOutcome    string
	LastDurationMs int64
}

// JobStealMargin is the extra wall-clock slack a lease must be past
// expiry before another worker may steal it. Worker clocks are never
// perfectly synced: a thief running slightly AHEAD would see "expired"
// while the owner still considers its lease live and keeps heartbeating,
// aborting a healthy run. The margin absorbs bounded clock drift. It is
// capped at a quarter of the TTL so very short TTLs (tests) don't make a
// lease effectively unstealable.
var JobStealMargin = 30 * time.Second

// ClaimJob atomically claims (or steals) the lease for name.
//
//	The insert seeds the row; on conflict the claim succeeds only when the
//	current lease has been expired for at least the steal margin (drift
//	buffer) or is already ours (re-run / heartbeat-style reclaim).
//	RowsAffected == 0 means another live worker holds the lease — the
//	caller simply skips this tick.
func (d *DB) ClaimJob(ctx context.Context, name, owner string, ttl time.Duration, now time.Time) (bool, error) {
	nowMs := now.UnixMilli()
	leaseUntil := now.Add(ttl).UnixMilli()
	// Steal only past expiry + margin (clock drift guard, see
	// JobStealMargin). A released lease (lease_until = 0) stays
	// immediately claimable.
	margin := JobStealMargin
	if m := ttl / 4; m < margin {
		margin = m
	}
	stealAt := now.Add(-margin).UnixMilli()
	res, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO jobs (name, owner, lease_until, heartbeat_at, runs, last_run_at)
		VALUES (?, ?, ?, ?, 1, ?)
		ON CONFLICT (name) DO UPDATE SET
			owner        = excluded.owner,
			lease_until  = excluded.lease_until,
			heartbeat_at = excluded.heartbeat_at,
			runs         = jobs.runs + 1,
			last_run_at  = excluded.last_run_at
		WHERE jobs.lease_until <= ? OR jobs.owner = excluded.owner`),
		name, owner, leaseUntil, nowMs, nowMs, stealAt)
	if err != nil {
		return false, fmt.Errorf("db: claim job %q: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("db: claim job %q (affected): %w", name, err)
	}
	return n > 0, nil
}

// HeartbeatJob renews a held lease. Reports false when the lease was lost
// (stolen after expiry by another worker, or released) — the caller must
// abort the in-flight run: another worker may already be executing.
func (d *DB) HeartbeatJob(ctx context.Context, name, owner string, ttl time.Duration, now time.Time) (bool, error) {
	res, err := d.Write.ExecContext(ctx, d.Rebind(`
		UPDATE jobs SET lease_until = ?, heartbeat_at = ?
		WHERE name = ? AND owner = ? AND lease_until > 0`),
		now.Add(ttl).UnixMilli(), now.UnixMilli(), name, owner)
	if err != nil {
		return false, fmt.Errorf("db: heartbeat job %q: %w", name, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("db: heartbeat job %q (affected): %w", name, err)
	}
	return n > 0, nil
}

// ReleaseJob frees the lease so the next worker can pick the job up
// immediately (crash-free shutdown; a crashed worker is covered by expiry).
func (d *DB) ReleaseJob(ctx context.Context, name, owner string) error {
	_, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE jobs SET lease_until = 0 WHERE name = ? AND owner = ?`), name, owner)
	if err != nil {
		return fmt.Errorf("db: release job %q: %w", name, err)
	}
	return nil
}

// FinishJob records the run outcome on the lease row (observability
// only). Owner-guarded: a worker whose lease was stolen after expiry must
// not clobber the new owner's outcome row — its late write no-ops (the
// audit/event rows carry the authoritative per-run record).
func (d *DB) FinishJob(ctx context.Context, name, owner, outcome string, duration time.Duration) error {
	res, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE jobs SET last_outcome = ?, last_duration_ms = ? WHERE name = ? AND owner = ?`),
		outcome, duration.Milliseconds(), name, owner)
	if err != nil {
		return fmt.Errorf("db: finish job %q: %w", name, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("db: finish job %q: no row", name)
	}
	return nil
}

// ListJobs returns every registry row (admin status / CLI `job list`).
func (d *DB) ListJobs(ctx context.Context) ([]JobRow, error) {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT name, owner, lease_until, heartbeat_at, runs,
		       COALESCE(last_run_at, 0), last_outcome, last_duration_ms
		FROM jobs ORDER BY name`))
	if err != nil {
		return nil, fmt.Errorf("db: list jobs: %w", err)
	}
	defer rows.Close()
	var out []JobRow
	for rows.Next() {
		var r JobRow
		if err := rows.Scan(&r.Name, &r.Owner, &r.LeaseUntil, &r.HeartbeatAt,
			&r.Runs, &r.LastRunAt, &r.LastOutcome, &r.LastDurationMs); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
