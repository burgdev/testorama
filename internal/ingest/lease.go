// Upload lease (openspec add-upload-lease): the uploader handshake's
// server-side state. One column on the run row — lease_refreshed_at —
// is the whole truth; this file owns its writes outside the batch
// transaction (the batch lane stamps it inside commitBatch) and the
// grace law both sides share.
//
// The lease answers the owner's problem: a long batched upload is
// silent between batches by design, and that silence read as "probably
// finished" (implicit finishes landing per batch, the finisher timing
// out batch-quiet periods, the UI's ended? guess). While the lease is
// warm the run is positively uploading — no implicit finish, no
// timeout finish, the live grammar's word in every surface. When it
// goes cold (uploader died), the existing heartbeat/timeout law takes
// over: the run finishes honestly with reason timeout, never a
// forever-live zombie.
package ingest

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/model"
)

// leaseGrace resolves the configured lease grace (zero value → the
// default). The server wires Options.LeaseGrace from the same
// config.HeartbeatTimeout the live manager's finisher uses; the
// lockstep is the law (one inactivity window decides both "the lease
// is cold" and "the run timed out", so a lapsing lease and the honest
// timeout finish converge on the same moment).
func (s *Service) leaseGrace() time.Duration {
	if s.opt.LeaseGrace > 0 {
		return s.opt.LeaseGrace
	}
	return DefaultLeaseGrace
}

// AlignLeaseGrace pins the lease grace to the finisher's heartbeat
// timeout when the service was built defaulted (constructor-time only —
// the server calls it before serving). An explicitly set grace (tests
// pinning their own window) always wins: alignment, never override.
func (s *Service) AlignLeaseGrace(d time.Duration) {
	if d > 0 && s.opt.LeaseGrace <= 0 {
		s.opt.LeaseGrace = d
	}
}

// LeaseWarm reports whether a lease refresh timestamp is still warm at
// the given now (unix ms). The batch lane and the read wire (query's
// runs rows) share this law.
func LeaseWarm(leaseAt int64, now int64, grace time.Duration) bool {
	return leaseAt > 0 && now-leaseAt < grace.Milliseconds()
}

// LeaseGraceMs exposes the effective lease grace in milliseconds — the
// upload-lease endpoint's response field, so clients pick their refresh
// cadence (grace/3) from the server's own law instead of a guess.
func (s *Service) LeaseGraceMs() int64 { return s.leaseGrace().Milliseconds() }

// TouchLeaseIfOpen refreshes an OPEN lease (no open lease → no-op): the
// activity-plane half of the handshake. Batches stamp it in their own
// transaction (commitBatch); this is the out-of-band activity path —
// tus creation, PATCH chunks and completions where the tus mount feeds
// the same run. Best-effort by design: a failed stamp costs one grace
// window of staleness, never a failed transfer.
func (s *Service) TouchLeaseIfOpen(ctx context.Context, testRunID string) {
	_, _ = s.db.Write.ExecContext(ctx, s.db.Rebind(`
		UPDATE testruns SET lease_refreshed_at = ?
		 WHERE id = ? AND lifecycle = 'live' AND lease_refreshed_at IS NOT NULL`),
		nowMillis(), testRunID)
}

// RefreshUploadLease begins or refreshes a live testRun's upload lease:
// idempotent open (the CLI's begin is the same call as its heartbeat
// refresh — one endpoint, no client state machine). Returns the stamped
// refresh time and whether the lease was OPENED by this call (NULL →
// set: the caller emits testrun.upload_started so live UIs flip the run
// the moment its session begins; refreshes stay silent or every batch
// would flood the outbox).
//
// Refusals mirror the heartbeat endpoint: 404 unknown or foreign run
// (project-scoped), 409 testRun-not-live — a finished run cannot be
// leased back to life (a --resume session pointed at a run the finisher
// already lapsed degrades to a leaseless straggler upload; its explicit
// finish is idempotent).
func (s *Service) RefreshUploadLease(ctx context.Context, org, projectID, testRunID string) (refreshedAt int64, opened bool, aerr *APIError) {
	if model.IDKind(testRunID) != model.PrefixRun {
		return 0, false, apiErr(400, "bad-testrun-id",
			"testRun id "+strconv.Quote(testRunID)+" is not a run_ id",
			"testRun ids use the run_ grammar (30 chars); check the id from the create/upload response")
	}
	// Org + id scoping from the middleware's stamp; the project column
	// rides the same read so a run of ANOTHER project under the same org
	// answers the same 404 as an unknown one (no cross-project oracle).
	var lifecycle string
	var leaseAt sql.NullInt64
	var project sql.NullString
	w, args := `id = ?`, []any{testRunID}
	if org != "" {
		w += ` AND org_id = ?`
		args = append(args, org)
	}
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT lifecycle, lease_refreshed_at, project_id FROM testruns WHERE `+w), args...).
		Scan(&lifecycle, &leaseAt, &project)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, apiErr(404, "testrun-not-found",
			"no such test run: "+testRunID, "")
	}
	if err != nil {
		return 0, false, s.internalErr(err)
	}
	if project.String != projectID {
		return 0, false, apiErr(404, "testrun-not-found",
			"no such test run: "+testRunID, "")
	}
	if lifecycle != string(model.LifecycleLive) {
		return 0, false, apiErr(409, "testRun-not-live",
			"testRun is "+lifecycle+"; upload leases apply to live testRuns only",
			"start a new testRun for a new upload session; a finished testRun no longer tracks uploads")
	}
	now := nowMillis()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`), now, testRunID); err != nil {
		return 0, false, s.internalErr(err)
	}
	if !leaseAt.Valid {
		// OPEN: announce it on the stream (best-effort, like every
		// standalone emit — a lost frame costs a delayed badge, never a
		// failed lease).
		s.emitStandalone(ctx, events.New(events.TestRunUploadStarted, projectID, testRunID,
			map[string]any{"uploading": true}))
	}
	return now, !leaseAt.Valid, nil
}
