package triage

// retriage.go — the pattern re-triage pass (openspec
// fix-defect-runs-parity, the owner's ask #3: "What if I change the
// pattern later? It should add to the new defect.").
//
// Saving a pattern override used to re-match only the defect's OWN
// occurrences (detach the narrowed-away ones) plus absorb open
// suggestions. Every OTHER failure in the project kept its old answer —
// including failures the broadened pattern now covers full-confidence
// and occurrences other defects hold that the override (ordered first
// by the ownership rule) now claims. The pass closes that gap: it
// replays the project's failed/broken results through the UPDATED
// matcher (resolveAttachTx — the one resolution engine live ingest, the
// consumer and the backfill all share), so the occurrence links
// converge with what the matcher would say if every result arrived
// again today:
//
//   - a result the matcher resolves that nobody holds ATTACHES (the
//     owner's "add to the new defect");
//   - a result another defect holds that the updated matcher now
//     resolves elsewhere MOVES (delete the old occurrence row, attach
//     to the resolver) — with audit;
//   - a result whose owner is unchanged is a no-op (the wrote-gate).
//
// Laws the pass preserves:
//
//   - SNAPSHOT LAW: test_results.defect_id keeps its FIRST match
//     (stamp-once, the frozen-snapshot law) — only the occurrence LINKS
//     re-resolve; run counters are ingest-frozen snapshots the pass
//     never touches;
//   - RECURRENCE: every attach runs in attachTx's HISTORY mode — an
//     occurrence predating a fixed/verified transition materializes as
//     history and never regresses the state machine; one that postdates
//     the fix reopens exactly as live ingest would;
//   - IDEMPOTENT: occurrences are keyed (defect_id, result_id) with
//     ON CONFLICT DO NOTHING and the counter bumps ride the wrote-gate
//     — a second pass scans the same rows and changes nothing;
//   - VISIBILITY: hidden results and results of hidden runs never
//     re-enter triage (the same seam every replay path carries);
//   - SUGGESTIONS recompute at the edges the pattern edit owns: the
//     save's own detach path mints suggestions for narrowed-away
//     occurrences, the absorb resolves covered ones, and THIS pass
//     resolves any open suggestion whose seed/latest result just
//     attached (the failure now has a defect). The pass never re-mints
//     tier-3/4 suggestions for misses — replaying the mint tiers would
//     double-count the aggregator counters (the upsert's guard is
//     last_result_id, not per-result), and misses keep the suggestion
//     state the consumer already owns.
//
// The pass is ASYNC with progress (the pattern editor surfaces
// done/total + a manual re-run verb; the status rides the defect
// detail). One pass per defect at a time; a save while running keeps
// the pass going (each chunk's transaction loads the overrides fresh,
// so the newest pattern answers mid-pass).

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/burgdev/testorama/internal/ids"
)

// ReTriage state values.
const (
	ReTriageIdle    = "idle"
	ReTriageRunning = "running"
	ReTriageDone    = "done"
	ReTriageFailed  = "failed"
)

// ReTriageStatus is the pass's live progress (the pattern editor's
// surface + the defect detail's retriage field).
type ReTriageStatus struct {
	State     string `json:"state"` // idle | running | done | failed
	Total     int64  `json:"total"` // the project's failure results in scope
	Scanned   int64  `json:"scanned"`
	Attached  int64  `json:"attached"` // results that gained their first occurrence
	Moved     int64  `json:"moved"`    // results whose occurrence moved between defects
	StartedAt int64  `json:"startedAt"`
	// FinishedAt is 0 while running
	FinishedAt int64  `json:"finishedAt"`
	Error      string `json:"error,omitempty"`
	// Trigger names what started the current/last pass ("save" | "rerun")
	Trigger string `json:"trigger,omitempty"`
}

// reTriageChunk bounds one transaction's scan (the backfill's own
// discipline: bounded write latency; a failure mid-scan loses only the
// current chunk and a re-run resumes for free).
const reTriageChunk = 500

// reTriageRun is one defect's in-memory pass state.
type reTriageRun struct {
	status ReTriageStatus
	// dirty: a save landed while the pass ran — chunks already scanned
	// answered with the OLD pattern, so the pass rescans once more.
	dirty bool
}

// retriageKey scopes the one-pass-at-a-time guard.
func retriageKey(project, defectID string) string { return project + "\x00" + defectID }

// StartReTriage kicks the async pass for one defect (no-op return of
// the current status when one is already running — the running pass
// reads the newest pattern inside every chunk transaction). The gate is
// GetDefect's (project scope + standing boundary): an invisible defect
// is the same honest 404 everywhere.
func (s *Service) StartReTriage(ctx context.Context, actor, project, defectID, trigger string) (*ReTriageStatus, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	s.retriMu.Lock()
	if s.retri == nil {
		s.retri = map[string]*reTriageRun{}
	}
	key := retriageKey(project, defectID)
	if run := s.retri[key]; run != nil && run.status.State == ReTriageRunning {
		run.dirty = true
		st := run.status
		s.retriMu.Unlock()
		return &st, nil
	}
	total, err := s.retriageTotal(ctx, project)
	if err != nil {
		s.retriMu.Unlock()
		return nil, err
	}
	run := &reTriageRun{status: ReTriageStatus{
		State: ReTriageRunning, Total: total, StartedAt: nowMillis(), Trigger: trigger,
	}}
	s.retri[key] = run
	s.retriMu.Unlock()
	// detached context: the pass outlives the request that started it
	go s.runReTriage(context.Background(), actor, project, defectID, run)
	st := run.status
	return &st, nil
}

// ReTriageStatusOf answers the defect's current/last pass (idle zero
// status when none ever ran). Same gate as StartReTriage.
func (s *Service) ReTriageStatusOf(ctx context.Context, project, defectID string) (*ReTriageStatus, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	s.retriMu.Lock()
	defer s.retriMu.Unlock()
	run := s.retri[retriageKey(project, defectID)]
	if run == nil {
		return &ReTriageStatus{State: ReTriageIdle}, nil
	}
	st := run.status
	return &st, nil
}

// retriageTotal counts the pass's scope once at start (the project's
// visible failure results).
func (s *Service) retriageTotal(ctx context.Context, project string) (int64, error) {
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results r
		 WHERE r.project_id = ? AND r.status IN ('failed','broken') AND r.hidden = 0
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)`),
		project).Scan(&total); err != nil {
		return 0, fmt.Errorf("re-triage total: %w", err)
	}
	return total, nil
}

// retriageProgress publishes the counters under the lock (the goroutine
// is the only writer; reads race freely against a copy).
func (s *Service) retriageProgress(run *reTriageRun, scanned, attached, moved int64) {
	s.retriMu.Lock()
	run.status.Scanned, run.status.Attached, run.status.Moved = scanned, attached, moved
	s.retriMu.Unlock()
}

// retriageScanned is one walked failure result.
type retriageScanned struct {
	in  matchInput
	rid int64
}

// runReTriage is the pass itself: a keyset chunked walk over the
// project's failure results (physical (created_at, rid) order, the
// backfill's own scan), one transaction per chunk, every result
// resolved through the UPDATED matcher.
func (s *Service) runReTriage(ctx context.Context, actor, project, defectID string, run *reTriageRun) {
	var scanned, attached, moved int64
	var lastCreatedAt int64
	var lastRid int64
	fail := func(err error) {
		s.retriMu.Lock()
		run.status.State = ReTriageFailed
		run.status.Error = err.Error()
		run.status.FinishedAt = nowMillis()
		s.retriMu.Unlock()
	}
	for round := 0; ; round++ {
		for {
			if err := ctx.Err(); err != nil {
				fail(err)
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
				lastCreatedAt, lastCreatedAt, lastRid, project, reTriageChunk)
			if err != nil {
				fail(fmt.Errorf("re-triage scan: %w", err))
				return
			}
			type scannedRow = retriageScanned
			var batch []scannedRow
			for rows.Next() {
				var sc scannedRow
				if err := rows.Scan(&sc.in.resultID, &sc.rid, &sc.in.testRunID, &sc.in.caseID,
					&sc.in.status, &sc.in.message, &sc.in.trace, &sc.in.stableKey, &sc.in.resultCreatedAt); err != nil {
					rows.Close()
					fail(fmt.Errorf("re-triage scan row: %w", err))
					return
				}
				sc.in.project = project
				batch = append(batch, sc)
			}
			if err := rows.Err(); err != nil {
				rows.Close()
				fail(fmt.Errorf("re-triage scan rows: %w", err))
				return
			}
			rows.Close()
			if len(batch) == 0 {
				break
			}

			a, m, err := s.retriageChunkTx(ctx, actor, project, batch)
			if err != nil {
				fail(err)
				return
			}
			scanned += int64(len(batch))
			attached += a
			moved += m
			s.retriageProgress(run, scanned, attached, moved)
			last := batch[len(batch)-1]
			lastCreatedAt, lastRid = last.in.resultCreatedAt, last.rid
			if len(batch) < reTriageChunk {
				break
			}
		}
		// A save that landed mid-pass: rescan from the top so every chunk
		// answers with the newest pattern.
		s.retriMu.Lock()
		again := run.dirty
		run.dirty = false
		s.retriMu.Unlock()
		if !again {
			break
		}
		if total, terr := s.retriageTotal(ctx, project); terr == nil {
			s.retriMu.Lock()
			run.status.Total = total
			s.retriMu.Unlock()
		}
		scanned, lastCreatedAt, lastRid = 0, 0, 0
	}

	// The summary rows: the triage log the Activity tab reads + the
	// audit entry (per-move detail is too chatty for big passes; the
	// counts + the trigger are the record).
	if moved > 0 || attached > 0 {
		note := fmt.Sprintf("re-triage pass finished: %d occurrence(s) moved, %d attached (pattern change replayed over the project's failures)", moved, attached)
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err == nil {
			if err = triageRow(tx, s.db.Rebind, project, defectID, "", actorOrSystem(actor), note); err == nil {
				err = tx.Commit()
			}
			if err != nil {
				_ = tx.Rollback()
			}
		}
		s.auditf(ctx, actorOrSystem(actor), "defect.pattern_retriage", "defect:"+defectID, nil, map[string]any{
			"scanned": scanned, "attached": attached, "moved": moved,
		})
	}
	s.retriMu.Lock()
	run.status.State = ReTriageDone
	run.status.Scanned, run.status.Attached, run.status.Moved = scanned, attached, moved
	run.status.FinishedAt = nowMillis()
	s.retriMu.Unlock()
}

// retriageChunkTx replays one chunk inside one transaction. Returns the
// chunk's attached/moved counts. Idempotent by construction: the
// occurrence insert is ON CONFLICT DO NOTHING and the counter bumps
// ride the wrote-gate, so a re-scan of an already-converged world
// writes nothing.
func (s *Service) retriageChunkTx(ctx context.Context, actor, project string, batch []retriageScanned) (int64, int64, error) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	cfg := s.fpCfgFor(ctx, tx, project)
	actor = actorOrSystem(actor)
	var attached, moved int64
	touched := map[string]bool{}
	for _, sc := range batch {
		d, rerr := s.resolveAttachTx(ctx, tx, sc.in, cfg)
		if rerr != nil {
			return 0, 0, fmt.Errorf("re-triage resolve %s: %w", sc.in.resultID, rerr)
		}
		if d == nil {
			continue // the matcher has no full-confidence claim: not this pass's business
		}
		// The result's current occurrence owners (a result can hold
		// legacy multi-owner rows; the move clears every foreign one).
		owners, qerr := s.occurrenceOwnersTx(ctx, tx, sc.in.resultID)
		if qerr != nil {
			return 0, 0, qerr
		}
		holdsIt := false
		for _, o := range owners {
			if o == d.ID {
				holdsIt = true
			}
		}
		if holdsIt && len(owners) == 1 {
			// already converged: the wrote-gate no-op (a stamp-only
			// drift heals here — attachTx writes the missing row)
			wrote, aerr := s.attachTx(ctx, tx, seq, d, sc.in.resultID, sc.in.caseID, project,
				sc.in.testRunID, sc.in.resultCreatedAt, true, actor)
			if aerr != nil {
				return 0, 0, fmt.Errorf("re-triage attach %s: %w", sc.in.resultID, aerr)
			}
			if wrote {
				attached++
				touched[d.ID] = true
			}
			continue
		}
		// MOVE (or first attach): clear every foreign occurrence row,
		// then attach to the resolver. The frozen-snapshot law keeps the
		// first-match stamp on test_results; the occurrence LINK is the
		// surface truth and it re-resolves.
		didMove := false
		for _, o := range owners {
			if o == d.ID {
				continue
			}
			res, derr := tx.ExecContext(ctx, s.db.Rebind(
				`DELETE FROM defect_occurrences WHERE result_id = ? AND defect_id = ?`), sc.in.resultID, o)
			if derr != nil {
				return 0, 0, fmt.Errorf("re-triage move %s off %s: %w", sc.in.resultID, o, derr)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				didMove = true
				touched[o] = true
			}
		}
		wrote, aerr := s.attachTx(ctx, tx, seq, d, sc.in.resultID, sc.in.caseID, project,
			sc.in.testRunID, sc.in.resultCreatedAt, true, actor)
		if aerr != nil {
			return 0, 0, fmt.Errorf("re-triage attach %s: %w", sc.in.resultID, aerr)
		}
		if wrote {
			touched[d.ID] = true
		}
		if didMove {
			moved++
		} else if wrote {
			attached++
		}
		// The failure now has a defect: resolve any open suggestion
		// carrying it (seed or latest member) — the queue entry's
		// question is answered by the pattern.
		if didMove || wrote {
			if _, uerr := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE triage_suggestions SET state = 'confirmed', defect_id = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
				 WHERE project_id = ? AND kind = 'fingerprint' AND state = 'open'
				   AND (result_id = ? OR last_result_id = ?)`),
				d.ID, nowMillis(), actor, nowMillis(), project, sc.in.resultID, sc.in.resultID); uerr != nil {
				return 0, 0, fmt.Errorf("re-triage resolve suggestion %s: %w", sc.in.resultID, uerr)
			}
		}
	}
	// Recount every touched defect's counters (moves shift both sides;
	// the portable recount is the one authority — attachTx's inline
	// bump is just the fast path).
	now := nowMillis()
	for id := range touched {
		if _, uerr := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?),
			   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ?),
			   updated_at = ? WHERE id = ?`), id, id, now, id); uerr != nil {
			return 0, 0, fmt.Errorf("re-triage recount %s: %w", id, uerr)
		}
		if eerr := emit(tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
			"defectId": id, "change": "re-triage",
		}); eerr != nil {
			return 0, 0, eerr
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("re-triage chunk commit: %w", err)
	}
	return attached, moved, nil
}

// occurrenceOwnersTx answers the defects currently holding an
// occurrence row for one result (the move's "from" side).
func (s *Service) occurrenceOwnersTx(ctx context.Context, tx *sql.Tx, resultID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT DISTINCT defect_id FROM defect_occurrences WHERE result_id = ?`), resultID)
	if err != nil {
		return nil, fmt.Errorf("re-triage owners: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// actorOrSystem keeps the log rows' actor honest (the pass may be
// kicked with the system actor from tests).
func actorOrSystem(actor string) string {
	if actor == "" {
		return ActorSystem
	}
	return actor
}
