package triage

// custom_backfill.go — the OPTIONAL long-running backfill (openspec
// add-custom-patterns §6, the owner's ask verbatim: "Usually no
// backfill on pattern change (maybe optional as long running
// background job)"). A new pattern attaches only NEW incoming results
// by default; this job replays the project's historical failures
// through the UPDATED matcher (resolveMatchTx — the one resolution
// engine) so the pattern's world converges with what matching would
// say if every result arrived again today.
//
// The precedent is internal/triage/backfill.go / runReTriage (NOT the
// design-system slices): a keyset chunked walk, one transaction per
// chunk (bounded write latency; a failure mid-scan loses only the
// current chunk and a re-run resumes for free), every attach in
// attachTx's HISTORY mode (an occurrence predating a fix never
// regresses the state machine). The job runs BELOW consumer priority
// — the serialized write pool's chunking is the throttle, the same
// discipline the re-triage lane carries — and is cancelable
// (POST .../backfill/cancel stops after the current chunk).
//
// Idempotent by construction: occurrence rows are keyed
// (defect_id, result_id) with guarded upserts, the first-match stamp
// writes only on the empty column, and misses mint NOTHING (the queue
// is live ingest's business — a backfill never opens suggestions).

import (
	"context"
	"fmt"

	"github.com/burgdev/testorama/internal/ids"
)

// PatternBackfill state values.
const (
	BackfillIdle     = "idle"
	BackfillRunning  = "running"
	BackfillDone     = "done"
	BackfillFailed   = "failed"
	BackfillCanceled = "canceled"
)

// PatternBackfillStatus is the job's live progress (the pattern
// editor's surface; polled off the pattern row).
type PatternBackfillStatus struct {
	State       string `json:"state"` // idle | running | done | failed | canceled
	Total       int64  `json:"total"` // the project's failure results in scope
	Scanned     int64  `json:"scanned"`
	Attached    int64  `json:"attached"`    // match links written (first links + flips)
	CustomLinks int64  `json:"customLinks"` // supplement evidence links written
	StartedAt   int64  `json:"startedAt"`
	FinishedAt  int64  `json:"finishedAt"`
	Error       string `json:"error,omitempty"`
	// Trigger names what started the current/last pass ("manual").
	Trigger string `json:"trigger,omitempty"`
}

// patternBackfillChunk bounds one transaction's scan.
const patternBackfillChunk = 500

// patternBackfillRun is one job's in-memory state.
type patternBackfillRun struct {
	status  PatternBackfillStatus
	cancel  context.CancelFunc
	pattern string
	project string
}

// patternBackfillMu (the Service's backfillMu field) + backfills hold
// the live jobs (one per pattern; a second start on a running job
// returns its status — the resume story is the scan's own
// idempotence, not a queue).

// StartPatternBackfill kicks the job for one pattern. The gate is the
// pattern row's own (the honest 404 on a foreign/missing pattern).
func (s *Service) StartPatternBackfill(ctx context.Context, actor, project, patternID string) (*PatternBackfillStatus, error) {
	if _, err := s.GetCustomPattern(ctx, project, patternID); err != nil {
		return nil, err
	}
	s.backfillMu.Lock()
	if s.backfills == nil {
		s.backfills = map[string]*patternBackfillRun{}
	}
	if run := s.backfills[patternID]; run != nil && run.status.State == BackfillRunning {
		st := run.status
		s.backfillMu.Unlock()
		return &st, nil
	}
	total, err := s.retriageTotal(ctx, project)
	if err != nil {
		s.backfillMu.Unlock()
		return nil, err
	}
	run := &patternBackfillRun{pattern: patternID, project: project, status: PatternBackfillStatus{
		State: BackfillRunning, Total: total, StartedAt: nowMillis(), Trigger: "manual",
	}}
	runCtx, cancel := context.WithCancel(context.Background())
	run.cancel = cancel
	s.backfills[patternID] = run
	s.backfillMu.Unlock()
	go s.runPatternBackfill(runCtx, run) //nolint:contextcheck // the manual backfill outlives the request and is ended by its own handle (CancelPatternBackfill, through run.cancel), unreached by shutdown: the service has no root context at HEAD, so the shutdown gap is named, not closed (fix-lint-context, R-LC-2)
	st := run.status
	return &st, nil
}

// PatternBackfillStatusOf answers the pattern's current/last job.
func (s *Service) PatternBackfillStatusOf(ctx context.Context, project, patternID string) (*PatternBackfillStatus, error) {
	if _, err := s.GetCustomPattern(ctx, project, patternID); err != nil {
		return nil, err
	}
	s.backfillMu.Lock()
	defer s.backfillMu.Unlock()
	run := s.backfills[patternID]
	if run == nil {
		return &PatternBackfillStatus{State: BackfillIdle}, nil
	}
	st := run.status
	return &st, nil
}

// CancelPatternBackfill stops the job after the current chunk.
func (s *Service) CancelPatternBackfill(ctx context.Context, project, patternID string) (*PatternBackfillStatus, error) {
	if _, err := s.GetCustomPattern(ctx, project, patternID); err != nil {
		return nil, err
	}
	s.backfillMu.Lock()
	run := s.backfills[patternID]
	if run == nil || run.status.State != BackfillRunning {
		s.backfillMu.Unlock()
		return &PatternBackfillStatus{State: BackfillIdle}, nil
	}
	if run.cancel != nil {
		run.cancel()
	}
	st := run.status
	s.backfillMu.Unlock()
	return &st, nil
}

// runPatternBackfill is the job itself: the keyset chunked walk over
// the project's visible failures, one transaction per chunk, every
// result resolved through the updated matcher. Misses mint nothing;
// attaches run in history mode; supplement custom links ride the
// resolution (idempotent evidence rows).
func (s *Service) runPatternBackfill(ctx context.Context, run *patternBackfillRun) {
	var scanned, attached, customLinks int64
	var lastCreatedAt int64
	var lastRid int64
	fail := func(state, msg string) {
		s.backfillMu.Lock()
		run.status.State = state
		run.status.Error = msg
		run.status.FinishedAt = nowMillis()
		run.status.Scanned, run.status.Attached, run.status.CustomLinks = scanned, attached, customLinks
		s.backfillMu.Unlock()
	}
	for {
		if err := ctx.Err(); err != nil {
			fail(BackfillCanceled, "")
			return
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT r.id, r.rid, r.testrun_id, r.case_id, r.status, r.message, r.trace,
			        COALESCE(r.stable_key,''), r.created_at
			 FROM test_results r
			 WHERE r.status IN ('failed','broken') AND r.hidden = 0
			   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)
			   AND (r.created_at > ? OR (r.created_at = ? AND r.rid > ?))
			   AND r.project_id = ?
			 ORDER BY r.created_at, r.rid
			 LIMIT ?`),
			lastCreatedAt, lastCreatedAt, lastRid, run.project, patternBackfillChunk)
		if err != nil {
			fail(BackfillFailed, fmt.Sprintf("backfill scan: %v", err))
			return
		}
		var batch []matchInputScoped
		for rows.Next() {
			var sc matchInputScoped
			if err := rows.Scan(&sc.in.resultID, &sc.rid, &sc.in.testRunID, &sc.in.caseID,
				&sc.in.status, &sc.in.message, &sc.in.trace, &sc.in.stableKey, &sc.in.resultCreatedAt); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				fail(BackfillFailed, fmt.Sprintf("backfill scan row: %v", err))
				return
			}
			sc.in.project = run.project
			batch = append(batch, sc)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			fail(BackfillFailed, fmt.Sprintf("backfill scan rows: %v", err))
			return
		}
		_ = rows.Close()
		if len(batch) == 0 {
			break
		}
		a, c, err := s.patternBackfillChunkTx(ctx, run, batch)
		if err != nil {
			fail(BackfillFailed, err.Error())
			return
		}
		scanned += int64(len(batch))
		attached += a
		customLinks += c
		s.backfillMu.Lock()
		run.status.Scanned, run.status.Attached, run.status.CustomLinks = scanned, attached, customLinks
		s.backfillMu.Unlock()
		last := batch[len(batch)-1]
		lastCreatedAt, lastRid = last.in.resultCreatedAt, last.rid
		if len(batch) < patternBackfillChunk {
			break
		}
	}
	s.backfillMu.Lock()
	run.status.State = BackfillDone
	run.status.Scanned, run.status.Attached, run.status.CustomLinks = scanned, attached, customLinks
	run.status.FinishedAt = nowMillis()
	s.backfillMu.Unlock()
}

// patternBackfillChunkTx replays one chunk inside one transaction:
// resolve through the CURRENT matcher; a tier-0 attach this job's own
// pattern routed MOVES the primary (review fix 8 — the spec's
// scenario: "matched results whose primary is another defect — a
// replace custom reroutes them only via the optional backfill"): the
// re-triage delete-then-attach, with both sides recounted at chunk
// end. Ladder answers keep the no-steal posture (a foreign primary
// is a human's merge question — over-split beats over-merge); the
// supplement custom link rides the resolution. Misses mint nothing
// (live ingest owns the queue).
func (s *Service) patternBackfillChunkTx(ctx context.Context, run *patternBackfillRun, batch []matchInputScoped) (int64, int64, error) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	cfg := s.fpCfgFor(ctx, tx, run.project)
	var attached, customLinks int64
	touched := map[string]bool{}
	for _, sc := range batch {
		ro, rerr := s.resolveMatchTx(ctx, tx, sc.in, cfg, nil)
		if rerr != nil {
			return 0, 0, fmt.Errorf("backfill resolve %s: %w", sc.in.resultID, rerr)
		}
		if ro.linkPattern != nil && ro.linkPattern.id == run.pattern {
			customLinks++ // this job's own evidence link WROTE (the wrote-gate set it)
		}
		if ro.attach == nil {
			continue
		}
		// MOVE only on this pattern's own routing (fix 8): the ladder's
		// answer never steals — but the pattern the job replays reroutes
		// its owned matches, exactly what the preview's Owned column
		// promises. The bump rides the write (attachMatchTx), never a
		// pre-attach guess.
		plan := attachPlan{}
		if ro.attachPattern != nil {
			if ro.attachPattern.id == run.pattern {
				plan.move = true
				plan.patternID = ro.attachPattern.id
			} else {
				// another pattern's routing resolved here: attach without
				// stealing (its own backfill owns its moves).
				plan.patternID = ro.attachPattern.id
			}
		}
		wrote, loser, aerr := s.attachMatchTx(ctx, tx, seq, ro.attach, sc.in.resultID, sc.in.caseID, sc.in.project,
			sc.in.testRunID, sc.in.resultCreatedAt, true, ActorSystem, plan)
		if aerr != nil {
			return 0, 0, fmt.Errorf("backfill attach %s: %w", sc.in.resultID, aerr)
		}
		if loser != "" {
			touched[loser] = true
		}
		if wrote {
			attached++
			touched[ro.attach.ID] = true
		}
	}
	// The move shifts BOTH sides — recount every touched defect's
	// counters (the portable recount is the one authority; the inline
	// bump is just the fast path).
	now := nowMillis()
	for id := range touched {
		if _, uerr := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
			   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
			   updated_at = ? WHERE id = ?`), id, id, now, id); uerr != nil {
			return 0, 0, fmt.Errorf("backfill recount %s: %w", id, uerr)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("backfill chunk commit: %w", err)
	}
	return attached, customLinks, nil
}

// matchInputScoped names the batch row type (the retriage pass's own
// shape, kept local so the two walks stay independently readable).
type matchInputScoped struct {
	in  matchInput
	rid int64
}
