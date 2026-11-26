package notify

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/model"
)

// Store is the notify persistence layer: subscription CRUD, the tail
// cursor, and the digest buffer. Raw portable SQL over *db.DB (no ORM),
// Rebind for dialect portability.
type Store struct {
	db  *db.DB
	now func() int64 // injectable clock (unix ms); nil = time.Now
}

// NewStore builds a Store over the DB handle.
func NewStore(d *db.DB) *Store { return &Store{db: d} }

func (s *Store) nowMillis() int64 {
	if s.now != nil {
		return s.now()
	}
	return time.Now().UnixMilli()
}

// --- subscriptions ----------------------------------------------------------

const subCols = `id, audience, project_id, event_type, channel, recipient, predicate, digest, quiet_start, quiet_end, muted, created_by, created_at, updated_at`

// Create inserts a subscription, assigning id + timestamps. Returns the
// stored row.
func (s *Store) Create(ctx context.Context, sub Subscription) (Subscription, error) {
	sub.ID = ids.New()
	sub.CreatedAt = s.nowMillis()
	sub.UpdatedAt = sub.CreatedAt
	_, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO notify_subscription (`+subCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`),
		sub.ID, sub.Audience, sub.ProjectID, sub.EventType, sub.Channel, sub.Recipient,
		sub.Predicate, sub.Digest, sub.QuietStart, sub.QuietEnd, boolInt(sub.Muted),
		sub.CreatedBy, sub.CreatedAt, sub.UpdatedAt)
	if err != nil {
		return Subscription{}, err
	}
	return sub, nil
}

// Update replaces the mutable fields of a subscription by id. Returns
// sql.ErrNoRows if absent.
func (s *Store) Update(ctx context.Context, sub Subscription) error {
	sub.UpdatedAt = s.nowMillis()
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE notify_subscription SET audience=?, project_id=?, event_type=?, channel=?,
		 recipient=?, predicate=?, digest=?, quiet_start=?, quiet_end=?, muted=?, updated_at=?
		 WHERE id=?`),
		sub.Audience, sub.ProjectID, sub.EventType, sub.Channel, sub.Recipient, sub.Predicate,
		sub.Digest, sub.QuietStart, sub.QuietEnd, boolInt(sub.Muted), sub.UpdatedAt, sub.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete removes a subscription by id. Returns sql.ErrNoRows if absent.
func (s *Store) Delete(ctx context.Context, id string) error {
	res, err := s.db.Write.ExecContext(ctx,
		s.db.Rebind(`DELETE FROM notify_subscription WHERE id=?`), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Get fetches one subscription by id (sql.ErrNoRows if absent).
func (s *Store) Get(ctx context.Context, id string) (Subscription, error) {
	row := s.db.Read.QueryRowContext(ctx,
		s.db.Rebind(`SELECT `+subCols+` FROM notify_subscription WHERE id=?`), id)
	return scanSub(row.Scan)
}

// List returns subscriptions, optionally filtered by audience ("" = all),
// id-ordered.
func (s *Store) List(ctx context.Context, audience string) ([]Subscription, error) {
	q := `SELECT ` + subCols + ` FROM notify_subscription`
	var args []any
	if audience != "" {
		q += ` WHERE audience=?`
		args = append(args, audience)
	}
	q += ` ORDER BY id`
	return s.querySubs(ctx, q, args...)
}

// Matching returns subscriptions whose event_type matches eventType (or
// the wildcard) and whose project scope admits projectID. Candidate set
// for routing; the predicate + quiet-hours + mute are applied by the
// router.
func (s *Store) Matching(ctx context.Context, eventType, projectID string) ([]Subscription, error) {
	return s.querySubs(ctx, s.db.Rebind(
		`SELECT `+subCols+` FROM notify_subscription
		 WHERE (event_type=? OR event_type=?)
		   AND (project_id='' OR project_id=?)
		 ORDER BY id`), eventType, WildcardEvent, projectID)
}

func (s *Store) querySubs(ctx context.Context, q string, args ...any) ([]Subscription, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Subscription
	for rows.Next() {
		sub, err := scanSub(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func scanSub(scan func(...any) error) (Subscription, error) {
	var sub Subscription
	var muted int
	if err := scan(&sub.ID, &sub.Audience, &sub.ProjectID, &sub.EventType, &sub.Channel,
		&sub.Recipient, &sub.Predicate, &sub.Digest, &sub.QuietStart, &sub.QuietEnd, &muted,
		&sub.CreatedBy, &sub.CreatedAt, &sub.UpdatedAt); err != nil {
		return Subscription{}, err
	}
	sub.Muted = muted != 0
	return sub, nil
}

// --- cursor -----------------------------------------------------------------

// Cursor returns the last routed event id.
func (s *Store) Cursor(ctx context.Context) (string, error) {
	var last string
	err := s.db.Read.QueryRowContext(ctx,
		`SELECT last_event_id FROM notify_consumer WHERE id = 1`).Scan(&last)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return last, err
}

// SetCursor persists the tail cursor.
func (s *Store) SetCursor(ctx context.Context, last string) error {
	_, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE notify_consumer SET last_event_id=?, updated_at=? WHERE id = 1`),
		last, s.nowMillis())
	return err
}

// --- outbox tail ------------------------------------------------------------

// Tail reads up to limit subscribable events with id greater than after,
// id-ordered.
func (s *Store) Tail(ctx context.Context, after string, limit int) ([]Event, error) {
	// IN-list over the closed subscribable set.
	ph := make([]string, len(SubscribableEvents))
	args := []any{after}
	for i, t := range SubscribableEvents {
		ph[i] = "?"
		args = append(args, t)
	}
	args = append(args, limit)
	q := `SELECT id, event_type, org_id, project_id, testrun_id, actor, payload, created_at
	      FROM event_outbox WHERE id > ? AND event_type IN (` + joinComma(ph) + `)
	      ORDER BY id LIMIT ?`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Event
	for rows.Next() {
		var e Event
		var payload string
		if err := rows.Scan(&e.ID, &e.Type, &e.OrgID, &e.ProjectID, &e.TestRunID, &e.Actor, &payload, &e.OccurredAt); err != nil {
			return nil, err
		}
		if payload != "" {
			_ = json.Unmarshal([]byte(payload), &e.Payload)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// --- digest buffer ----------------------------------------------------------

// BufferDigest stores one deferred event for a subscription's digest
// bucket (per-run or daily). IDEMPOTENT: (subscription_id, event_id,
// digest) is unique and a conflicting insert no-ops — a held-cursor
// replay re-buffers nothing (the tail is at-least-once, the buffer is
// exactly-once; inflated batch counts and duplicated content would
// otherwise be the replay's output). The event's org stamp rides the row
// so an ORG-SCOPED event (project "") stays answerable to the
// visibility gate at flush time. An UNSTAMPED event (org "") lands
// under the default org — the column's own DEFAULT semantics, spelled
// out because the placeholder path inserts the value explicitly (a bare
// NULL would trip NOT NULL, never reach the default).
func (s *Store) BufferDigest(ctx context.Context, subID, bucket string, e Event) error {
	payload, _ := json.Marshal(e.Payload)
	org := e.OrgID
	if org == "" {
		org = model.DefaultOrgID
	}
	_, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO notify_digest (id, org_id, subscription_id, digest, event_id, event_type, project_id, testrun_id, payload, created_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)
		 ON CONFLICT (subscription_id, event_id, digest) DO NOTHING`),
		ids.New(), org, subID, bucket, e.ID, e.Type, e.ProjectID, e.TestRunID, string(payload), s.nowMillis())
	return err
}

// DigestBatch is the folded set of buffered events for one subscription
// (one bucket, one testrun for per-run batches).
type DigestBatch struct {
	SubscriptionID string
	Bucket         string // per-run | daily | held
	TestRunID      string // run context ("" when the bucket is daily)
	Count          int
	Latest         Event // the most recent buffered event (digest representative)
	RowIDs         []string
}

// PerRunDueBatches returns per-run digest batches that are due:
// grouped by subscription + run, a batch is due when its testrun is
// finished OR the row carries no resolvable run (testrun_id = ” — the
// defect set, which is project-scoped, not run-scoped — or a run since
// deleted). Run-less rows buffered FOREVER was the alternative; a
// defect event has no run to wait for, so its bucket flushes on the
// next pass ("immediately-ish"), folding whatever landed within the
// pass interval into one delivery. The flush rule is state-based (run
// finished), not trigger-shaped: the pass that sees the run's
// testrun.finished also flushes it — the event commits atomically with
// the lifecycle update — and a quiet-hours or transport delay simply
// retries on later passes.
func (s *Store) PerRunDueBatches(ctx context.Context) ([]DigestBatch, error) {
	return s.batches(ctx, DigestPerRun, groupByRun, s.db.Rebind(
		`SELECT d.id, d.subscription_id, d.testrun_id, d.event_id, d.event_type, d.org_id, d.project_id, d.payload
		 FROM notify_digest d
		 LEFT JOIN testruns t ON t.id = d.testrun_id
		 WHERE d.digest=? AND (t.lifecycle='finished' OR t.id IS NULL)
		 ORDER BY d.subscription_id, d.event_id`))
}

// HeldBatches returns immediate deliveries parked by quiet hours,
// grouped by subscription (flushed when the window ends).
func (s *Store) HeldBatches(ctx context.Context) ([]DigestBatch, error) {
	return s.batches(ctx, bucketHeld, groupByRun, s.db.Rebind(
		`SELECT id, subscription_id, testrun_id, event_id, event_type, org_id, project_id, payload
		 FROM notify_digest WHERE digest=? ORDER BY subscription_id, event_id`))
}

// DailyBatches returns every daily digest batch grouped by subscription
// (ONE batch per subscription — the daily mail folds across runs),
// regardless of age (assertions and inspection; the flush lane is
// DailyDueBatches).
func (s *Store) DailyBatches(ctx context.Context) ([]DigestBatch, error) {
	return s.batches(ctx, DigestDaily, groupBySubscription, s.db.Rebind(
		`SELECT id, subscription_id, testrun_id, event_id, event_type, org_id, project_id, payload
		 FROM notify_digest WHERE digest=? ORDER BY subscription_id, event_id`))
}

// DailyDueBatches returns the daily batches due at the given local day
// start (unix ms): a subscription's rows flush as ONE notification once
// the bucket holds a row older than the current day — today's events
// keep folding for tomorrow's mail, so five finished runs in one day are
// exactly one daily mail, and no row flushes on the day it landed. Rows
// predating the boundary flush together even across several past days
// (a downtime catch-up is one mail, not one per missed day).
func (s *Store) DailyDueBatches(ctx context.Context, dayStart int64) ([]DigestBatch, error) {
	return s.batches(ctx, DigestDaily, groupBySubscription, s.db.Rebind(
		`SELECT id, subscription_id, testrun_id, event_id, event_type, org_id, project_id, payload
		 FROM notify_digest WHERE digest=? AND created_at < ?
		 ORDER BY subscription_id, event_id`), dayStart)
}

// groupPolicy picks the batches() grouping: the per-run and held buckets
// key on subscription + testrun (a run's events fold together); the
// daily bucket keys on the subscription alone (one mail per day,
// across runs).
type groupPolicy int

const (
	groupByRun groupPolicy = iota
	groupBySubscription
)

func (s *Store) batches(ctx context.Context, bucket string, group groupPolicy, q string, args ...any) ([]DigestBatch, error) {
	rows, err := s.db.Read.QueryContext(ctx, q, append([]any{bucket}, args...)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	byID := map[string]*DigestBatch{}
	var order []string
	for rows.Next() {
		var rowID, subID, payload string
		var e Event
		if err := rows.Scan(&rowID, &subID, &e.TestRunID, &e.ID, &e.Type, &e.OrgID, &e.ProjectID, &payload); err != nil {
			return nil, err
		}
		if payload != "" {
			_ = json.Unmarshal([]byte(payload), &e.Payload)
		}
		key := subID
		if group == groupByRun {
			key += "\x00" + e.TestRunID // group by subscription + run
		} else {
			e.TestRunID = "" // the daily mail spans runs: no run context
		}
		b, ok := byID[key]
		if !ok {
			b = &DigestBatch{SubscriptionID: subID, Bucket: bucket, TestRunID: e.TestRunID}
			byID[key] = b
			order = append(order, key)
		}
		b.Count++
		// Rows are event-id-ordered — outbox ids are time-ordered (the
		// ids package's contract), so the LAST row carries the batch's most
		// recent event. (Row ids are random: ordering by them made the
		// digest representative a coin flip.)
		b.Latest = e
		b.RowIDs = append(b.RowIDs, rowID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]DigestBatch, 0, len(order))
	for _, k := range order {
		out = append(out, *byID[k])
	}
	return out, nil
}

// DeleteDigestRows removes buffered digest rows by id (after a flush).
func (s *Store) DeleteDigestRows(ctx context.Context, rowIDs []string) error {
	for _, id := range rowIDs {
		if _, err := s.db.Write.ExecContext(ctx,
			s.db.Rebind(`DELETE FROM notify_digest WHERE id=?`), id); err != nil {
			return err
		}
	}
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func joinComma(xs []string) string {
	out := ""
	for i, x := range xs {
		if i > 0 {
			out += ","
		}
		out += x
	}
	return out
}
