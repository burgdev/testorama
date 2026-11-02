package triage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
)

// Consumer is the match-on-ingest engine (spec 12 matching order,
// tracker-free part): an event_outbox tailer shaped like live.Manager's
// loop. It reads result.ingested events for failed/broken results,
// computes fingerprints, and attaches the occurrence to an existing
// defect (suppressing re-triage) or creates triage suggestions — with
// ZERO ingest-code coupling: ingest only ever appends outbox rows.
//
// Offset scheme: a persisted cursor (triage_consumer row 1) holds the
// last processed outbox id. First boot seeds "" — the whole retained
// window is processed once, which bootstraps the morning queue from
// recent history; every write is idempotent (occurrences keyed by
// (defect_id, result_id), suggestions keyed by unique open-state
// indexes), so replay is safe. If the cursor points past pruned rows
// (the outbox keeps only the newest N events), the tailer resets to the
// oldest retained event and re-runs — dedup absorbs the overlap. Net
// semantics: at-least-once, effectively-once.
type Consumer struct {
	db  *db.DB
	svc *Service
	cfg Settings
	log *slog.Logger

	mu      sync.Mutex
	cursor  string // outbox high-water mark
	errRun  int
	stopped bool
}

// NewConsumer builds the matcher loop.
func NewConsumer(d *db.DB, svc *Service, cfg Settings) *Consumer {
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = defaultPoll
	}
	if cfg.SweepInterval <= 0 {
		cfg.SweepInterval = defaultSweep
	}
	return &Consumer{db: d, svc: svc, cfg: cfg, log: slog.Default()}
}

// Start seeds the cursor and testRuns the tail + sweep loops. The cursor
// seeds BEFORE the first poll; a pruned cursor self-heals on the first
// tail (see pollOnce).
func (c *Consumer) Start(ctx context.Context) {
	c.initCursor(ctx)
	go c.loop(ctx, c.cfg.PollInterval, c.pollOnce)
	go c.loop(ctx, c.cfg.SweepInterval, c.sweepOnce)
}

// errPermanent marks an outbox event that can never be processed (a
// poison payload). Permanent failures are logged and skipped — the cursor
// advances past them; retrying can never help. Everything else (tx begin,
// DB errors, contention) is transient: the cursor holds short of the event
// and the loop retries with backoff, never advancing past it.
var errPermanent = errors.New("permanent event failure")

const consumerErrStreakStop = 10

func (c *Consumer) loop(ctx context.Context, every time.Duration, fn func(context.Context) error) {
	wait := every
	for {
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		if err := fn(ctx); err != nil {
			c.noteErr(err)
			if c.isStopped() {
				return
			}
			// Transient failure: exponential backoff (2^n × interval, capped
			// at 30×) so a struggling DB is not hammered at poll speed.
			wait = backoff(every, c.errRunCount())
			continue
		}
		c.clearErrs()
		wait = every
	}
}

// backoff grows the retry wait with the consecutive-failure count.
func backoff(base time.Duration, tries int) time.Duration {
	if tries < 1 {
		tries = 1
	}
	d := base * time.Duration(1<<min(tries, 5))
	if d > 30*base {
		d = 30 * base
	}
	return d
}

func (c *Consumer) noteErr(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.errRun++
	if c.errRun == consumerErrStreakStop {
		c.stopped = true
		c.log.Error("triage consumer stopping after repeated failures", "err", err.Error())
	}
}

func (c *Consumer) clearErrs() {
	c.mu.Lock()
	c.errRun = 0
	c.mu.Unlock()
}

func (c *Consumer) isStopped() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopped
}

// errRunCount exposes the consecutive-failure streak (backoff input).
func (c *Consumer) errRunCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.errRun
}

// Cursor exposes the current high-water mark (tests / diagnostics).
func (c *Consumer) Cursor() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cursor
}

func (c *Consumer) initCursor(ctx context.Context) {
	var cur string
	if err := c.db.Read.QueryRowContext(ctx,
		`SELECT last_event_id FROM triage_consumer WHERE id = 1`).Scan(&cur); err != nil {
		c.log.Warn("triage consumer cursor init failed; tailing from the oldest retained event", "err", err.Error())
		cur = ""
	}
	c.mu.Lock()
	c.cursor = cur
	c.mu.Unlock()
}

// outboxEvt is one tailed row.
type outboxEvt struct {
	id, typ, project, testRun, actor, payload string
}

// pollOnce tails new result.ingested events, processes the failed/broken
// ones, persists the cursor per batch, and self-heals a pruned cursor.
func (c *Consumer) pollOnce(ctx context.Context) error {
	c.mu.Lock()
	cursor := c.cursor
	c.mu.Unlock()

	if cursor != "" {
		// Prune self-heal: if our cursor fell off the retention window,
		// restart from the oldest retained event (idempotent replay).
		var one int
		err := c.db.Read.QueryRowContext(ctx,
			`SELECT 1 FROM event_outbox WHERE id = ?`, cursor).Scan(&one)
		if err == sql.ErrNoRows {
			c.log.Info("triage consumer cursor pruned; re-tailing from the oldest retained event",
				"cursor", cursor)
			cursor = ""
			c.mu.Lock()
			c.cursor = ""
			c.mu.Unlock()
		} else if err != nil {
			return err
		}
	}

	rows, err := c.db.Read.QueryContext(ctx, c.db.Rebind(
		`SELECT id, event_type, project_id, testrun_id, actor, payload
		 FROM event_outbox WHERE id > ? AND event_type = 'result.ingested'
		 ORDER BY id LIMIT 500`), cursor)
	if err != nil {
		return err
	}
	var batch []outboxEvt
	for rows.Next() {
		var e outboxEvt
		if err := rows.Scan(&e.id, &e.typ, &e.project, &e.testRun, &e.actor, &e.payload); err != nil {
			rows.Close()
			return err
		}
		batch = append(batch, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	// lastOK: the last event processed (successfully or skipped-as-poison).
	// Transient failures hold the cursor here; permanent ones advance it.
	lastOK := cursor
	for _, e := range batch {
		if err := c.processResult(ctx, e); err != nil {
			if errors.Is(err, errPermanent) {
				// Poison event (bad payload): it can never process — log
				// loudly, skip, advance past. The data-plane rows it
				// described remain queryable.
				c.log.Error("triage: skipping poison result event (payload can never process)",
					"eventId", e.id, "err", err.Error())
				lastOK = e.id
				continue
			}
			// Transient: persist what did process (best effort — the same
			// outage may block this write), hold the cursor short of the
			// event, and let the loop retry with backoff. Never advance
			// past an event that may not have been applied.
			if lerr := c.persistCursor(ctx, lastOK); lerr != nil {
				return fmt.Errorf("hold cursor after transient failure (%v): %w", err, lerr)
			}
			return fmt.Errorf("triage: process result event %s: %w", e.id, err)
		}
		lastOK = e.id
	}
	if lastOK != cursor {
		if err := c.persistCursor(ctx, lastOK); err != nil {
			return err
		}
	}
	return nil
}

// persistCursor advances the stored high-water mark (monotonic).
func (c *Consumer) persistCursor(ctx context.Context, last string) error {
	if _, err := c.db.Write.ExecContext(ctx,
		`UPDATE triage_consumer SET last_event_id = ?, updated_at = ? WHERE id = 1`,
		last, nowMillis()); err != nil {
		return err
	}
	c.mu.Lock()
	if last > c.cursor {
		c.cursor = last
	}
	c.mu.Unlock()
	return nil
}

// resultPayload is the result.ingested payload shape (spec 01/02).
type resultPayload struct {
	ResultID   string `json:"resultId"`
	CaseID     string `json:"caseId"`
	Status     string `json:"status"`
	Name       string `json:"name"`
	Normalizer string `json:"normalizer"`
}

// processResult runs the matching order for one failed/broken result:
// fingerprint → attach-or-suggest; then scope suggestions.
func (c *Consumer) processResult(ctx context.Context, e outboxEvt) error {
	var p resultPayload
	if err := json.Unmarshal([]byte(e.payload), &p); err != nil {
		// Poison payload: permanent — no retry can fix the stored bytes.
		return fmt.Errorf("%w: unmarshal result.ingested payload: %v", errPermanent, err)
	}
	if p.Status != "failed" && p.Status != "broken" {
		return nil
	}
	// The event carries ids only — the signature fields come from the
	// data plane (read-only; this package never writes core tables).
	var message, trace, stableKey, fullName string
	var createdAt int64
	err := c.db.Read.QueryRowContext(ctx, c.db.Rebind(
		`SELECT r.message, r.trace, COALESCE(r.stable_key,''), COALESCE(c.full_name,''), r.created_at
		 FROM test_results r JOIN test_cases c ON c.id = r.case_id
		 WHERE r.id = ?`), p.ResultID).Scan(&message, &trace, &stableKey, &fullName, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // result pruned/replaced — nothing to match (permanent skip)
	}
	if err != nil {
		return err
	}

	fp := Fingerprint(c.cfg.Fingerprint, stableKey, p.Status, message, trace)

	// 1. Fingerprint hit → attach (suppress re-triage).
	tx, err := c.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	d, err := c.svc.activeDefectByFingerprintTx(ctx, tx, e.project, fp)
	if err != nil {
		return err
	}
	if d != nil {
		seq := ids.NewEventSequencer()
		if err := c.svc.attachTx(ctx, tx, seq, d, p.ResultID, p.CaseID, e.project, e.testRun, ActorSystem); err != nil {
			return err
		}
		return tx.Commit()
	}

	// 2. Miss → fingerprint suggestion (aggregated while open). The
	// conditional DO UPDATE makes the occurrence count idempotent under
	// double-consume: a replayed event carries the same result id, so the
	// suppressed UPDATE leaves occurrences/last_seen untouched.
	if _, err := tx.ExecContext(ctx, c.db.Rebind(
		`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, case_id, result_id,
			 category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
			 first_seen_at, last_seen_at, updated_at)
		 VALUES (?, ?, 'fingerprint', ?, NULL, ?, ?, 'product', 'open', ?, ?, ?, 1, ?, ?, ?, ?)
		 ON CONFLICT (project_id, fingerprint) WHERE kind = 'fingerprint' AND state = 'open'
		 DO UPDATE SET occurrences = occurrences + 1, last_seen_at = excluded.last_seen_at,
			updated_at = excluded.updated_at, last_result_id = excluded.result_id
		 WHERE triage_suggestions.last_result_id <> excluded.result_id`),
		ids.New(), e.project, fp, p.CaseID, p.ResultID, p.Status,
		boundText(message, 2000), boundText(trace, c.cfg.SuggestionTraceBound),
		p.ResultID, nowMillis(), createdAt, nowMillis()); err != nil {
		return err
	}

	// 3. Scopes: open defects with scopes that cover this failure →
	// suggest a link ONLY (never silent auto-attach; spec 12 step 2).
	scoped, err := c.scopedDefects(ctx, e.project)
	if err != nil {
		return err
	}
	for _, sd := range scoped {
		match, err := c.scopeMatchesResult(ctx, sd.scopes, e.project, e.testRun, p.ResultID)
		if err != nil || !match {
			continue
		}
		if _, err := tx.ExecContext(ctx, c.db.Rebind(
			`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, case_id, result_id,
				 category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
				 first_seen_at, last_seen_at, updated_at)
			 VALUES (?, ?, 'scope', '', ?, ?, ?, 'product', 'open', ?, ?, ?, 1, ?, ?, ?, ?)
			 ON CONFLICT (project_id, defect_id, case_id) WHERE kind = 'scope' AND state = 'open'
			 DO UPDATE SET occurrences = occurrences + 1, last_seen_at = excluded.last_seen_at,
				updated_at = excluded.updated_at, last_result_id = excluded.result_id
			 WHERE triage_suggestions.last_result_id <> excluded.result_id`),
			ids.New(), e.project, sd.defect.ID, p.CaseID, p.ResultID, p.Status,
			boundText(message, 2000), boundText(trace, c.cfg.SuggestionTraceBound),
			p.ResultID, nowMillis(), createdAt, nowMillis()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type scopedDefect struct {
	defect *Defect
	scopes []*DefectScope
}

// scopedDefects loads new/known defects that carry at least one scope.
func (c *Consumer) scopedDefects(ctx context.Context, project string) ([]scopedDefect, error) {
	rows, err := c.db.Read.QueryContext(ctx, c.db.Rebind(
		`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND state IN ('new','known') AND fingerprint = ''
		 AND EXISTS (SELECT 1 FROM defect_scopes ds WHERE ds.defect_id = defects.id)`), project)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []scopedDefect
	for rows.Next() {
		d, err := scanDefect(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, scopedDefect{defect: d})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		scopes, err := c.svc.listScopes(ctx, out[i].defect.ID)
		if err != nil {
			return nil, err
		}
		out[i].scopes = scopes
	}
	return out, nil
}

// scopeMatchesResult evaluates one defect's scopes against a failed
// result (label on the result, RSQL over the testRun props, project).
func (c *Consumer) scopeMatchesResult(ctx context.Context, scopes []*DefectScope, project, testRunID, resultID string) (bool, error) {
	propsLoaded := false
	var props map[string]string
	for _, sc := range scopes {
		switch sc.ScopeType {
		case ScopeProject:
			if sc.ScopeValue == project {
				return true, nil
			}
		case ScopeLabel:
			if labelMatchesResult(ctx, c.db.Read, c.db.Rebind, sc.ScopeValue, resultID) {
				return true, nil
			}
		case ScopeRSQL:
			if !propsLoaded {
				props = loadTestRunProps(ctx, c.db.Read, c.db.Rebind, testRunID)
				propsLoaded = true
			}
			ok, err := MatchProps(sc.ScopeValue, props)
			if err != nil {
				continue // invalid scope: skip, do not fail the batch
			}
			if ok {
				return true, nil
			}
		}
	}
	return false, nil
}

// sweepOnce lifts expired mutes (writing lift history) and runs the
// verify sweep.
func (c *Consumer) sweepOnce(ctx context.Context) error {
	if _, err := c.svc.ExpireMutes(ctx); err != nil {
		return err
	}
	if _, err := c.svc.SweepVerified(ctx); err != nil {
		return err
	}
	return nil
}
