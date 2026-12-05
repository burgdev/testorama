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
	// attachFps (fix-suggestion-lifecycle S1): non-nil narrows the pass
	// to ATTACH-ONLY for exactly these shapes: the TYPED fingerprint
	// (fpShape — type + hash, add-fingerprint-types) -> the defect the
	// confirmed suggestion became. A confirm's members pass attaches
	// the N-1 historical results of the confirmed shape that nobody owns
	// (the P3 fix) and NEVER moves a foreign occurrence: over-split beats
	// over-merge, the full convergence pass stays the pattern save's own,
	// and a confirm kicking while a save lands can no longer steal its
	// move (the attribution race the overlap tests pin).
	attachFps map[fpShape]string
}

// retriageKick is one queued pass start (the lane's FIFO item).
type retriageKick struct {
	actor, project, defectID, trigger string
	run                               *reTriageRun
	fps                               map[fpShape]string
	// absorbed (the code review's must-fix 5): attach-only kicks merged
	// into this pending pass - their runs share its outcome when it
	// finishes (no surface hangs on a pass that never runs alone).
	absorbed []*reTriageRun
}

// retriageLane serializes one PROJECT's passes (fix-suggestion-lifecycle
// S1: the confirm kick made concurrent passes common, and two passes
// interleaving chunk transactions over the same failures steal each
// other's moves — the moved-count attribution and the chunk keyset both
// assume one pass at a time per project). FIFO: a kick queued behind a
// running pass starts when that pass finishes.
type retriageLane struct {
	running bool
	queue   []retriageKick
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
	// The per-defect dedup merges only into a FULL pass (the running
	// pass rescans and answers). An ATTACH-ONLY members pass running for
	// this defect does NOT subsume a full ask: a new full run starts and
	// the lane serializes it (the old pass finishes on its own object;
	// its status writes go nowhere the editor reads).
	if run := s.retri[key]; run != nil && run.status.State == ReTriageRunning && run.attachFps == nil {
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
	// THE ANSWER IS TAKEN UNDER THE LOCK (fix-server-battery-bound R1):
	// once the lane is kicked its goroutine writes run.status under
	// retriMu (retriageProgress, the done write), so a copy after the
	// unlock is a data race. The snapshot is the registration's status.
	st := run.status
	s.retriMu.Unlock()
	s.kickReTriageLane(actor, project, defectID, trigger, run, nil) //nolint:contextcheck // the retriage lane outlives the request and ends with its own pass, unreached by shutdown: the service has no root context at HEAD, so the shutdown gap is named, not closed (fix-lint-context, R-LC-2)
	return &st, nil
}

// StartFingerprintReTriage is the confirm path's members pass
// (fix-suggestion-lifecycle S1, the P3 fix): an ATTACH-ONLY replay for
// exactly the confirmed shapes (fingerprint -> defect). It attaches the
// historical results of the shape that nobody owns, resolves the queue
// entries whose members found their defect, and moves nothing: a
// foreign owner is the over-split law's business (a human merge), and a
// confirm must never race a concurrent pattern save's convergence pass
// for its moves. Same lane, same status surface; the bulk confirm
// collapses every row into ONE call here (the risk-4 rule).
func (s *Service) StartFingerprintReTriage(ctx context.Context, actor, project, defectID, trigger string, fps map[fpShape]string) (*ReTriageStatus, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	if len(fps) == 0 {
		// nothing to attach (a scope/verify confirm never calls here, but
		// the guard keeps the contract total)
		return &ReTriageStatus{State: ReTriageIdle}, nil
	}
	s.retriMu.Lock()
	if s.retri == nil {
		s.retri = map[string]*reTriageRun{}
	}
	key := retriageKey(project, defectID)
	if run := s.retri[key]; run != nil && run.status.State == ReTriageRunning {
		// the same defect's pass is already live. A FULL pass subsumes
		// the attach-only ask (its rescan resolves the shapes through
		// the matcher); an attach-only pass WIDENS with the new shapes
		// and rescans. Either way the dirty flag forces the rescan.
		if run.attachFps != nil {
			// COPY-ON-WRITE (the race law): the running pass's goroutine
			// reads this map without the lock, so it is never mutated in
			// place: a widened snapshot replaces the field, every chunk
			// picks up whichever immutable snapshot it sees.
			merged := make(map[fpShape]string, len(run.attachFps)+len(fps))
			for sh, did := range run.attachFps {
				merged[sh] = did
			}
			for sh, did := range fps {
				merged[sh] = did
			}
			run.attachFps = merged
		}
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
	}, attachFps: fps}
	s.retri[key] = run
	// THE ANSWER IS TAKEN UNDER THE LOCK (fix-server-battery-bound R1):
	// once the lane is kicked its goroutine writes run.status under
	// retriMu (retriageProgress, the done write), so a copy after the
	// unlock is a data race. The snapshot is the registration's status.
	st := run.status
	s.retriMu.Unlock()
	s.kickReTriageLane(actor, project, defectID, trigger, run, fps) //nolint:contextcheck // the retriage lane outlives the request and ends with its own pass, unreached by shutdown: the service has no root context at HEAD, so the shutdown gap is named, not closed (fix-lint-context, R-LC-2)
	return &st, nil
}

// kickReTriageLane hands one ready pass to the project's lane: FIFO
// behind any running pass (concurrent passes over one project's
// failures steal each other's moves; the queue keeps every pass's
// answer deterministic and the serialized write pool un-contended).
func (s *Service) kickReTriageLane(actor, project, defectID, trigger string, run *reTriageRun, fps map[fpShape]string) {
	s.retriMu.Lock()
	if s.retriLanes == nil {
		s.retriLanes = map[string]*retriageLane{}
	}
	lane := s.retriLanes[project]
	if lane == nil {
		lane = &retriageLane{}
		s.retriLanes[project] = lane
	}
	kick := retriageKick{actor: actor, project: project, defectID: defectID, trigger: trigger, run: run, fps: fps}
	if !lane.running {
		lane.running = true
		s.retriMu.Unlock()
		// detached context: the pass outlives the request that started it
		go s.runReTriageLane(context.Background(), kick)
		return
	}
	// THE KICK MERGE (must-fix 5): attach-only kicks combine into the
	// ONE pending members pass instead of queueing N whole-project
	// scans (twenty single confirms must not make the pattern save's
	// pass wait behind twenty sweeps). The fingerprint maps union
	// directly; the absorbed runs share the merged pass's outcome.
	if fps != nil {
		for i := range lane.queue {
			if lane.queue[i].fps != nil {
				merged := make(map[fpShape]string, len(lane.queue[i].fps)+len(fps))
				for k, v := range lane.queue[i].fps {
					merged[k] = v
				}
				for k, v := range fps {
					merged[k] = v
				}
				lane.queue[i].fps = merged
				lane.queue[i].absorbed = append(lane.queue[i].absorbed, run)
				s.retriMu.Unlock()
				return
			}
		}
	}
	lane.queue = append(lane.queue, kick)
	s.retriMu.Unlock()
}

// runReTriageLane runs one kick's pass, then drains the lane's queue
// until empty (the single goroutine per project keeps the passes
// strictly ordered).
func (s *Service) runReTriageLane(ctx context.Context, kick retriageKick) {
	for {
		s.runReTriage(ctx, kick.actor, kick.project, kick.defectID, kick.run)
		// the merged kicks' runs share the outcome (must-fix 5): none of
		// their surfaces may hang on a pass that ran inside another.
		if len(kick.absorbed) > 0 {
			s.retriMu.Lock()
			st := kick.run.status
			for _, r := range kick.absorbed {
				r.status.State = st.State
				r.status.Total, r.status.Scanned = st.Total, st.Scanned
				r.status.Attached, r.status.Moved = st.Attached, st.Moved
				r.status.FinishedAt, r.status.Error = st.FinishedAt, st.Error
			}
			s.retriMu.Unlock()
		}
		s.retriMu.Lock()
		lane := s.retriLanes[kick.project]
		if lane == nil || len(lane.queue) == 0 {
			if lane != nil {
				lane.running = false
			}
			s.retriMu.Unlock()
			return
		}
		kick = lane.queue[0]
		lane.queue = lane.queue[1:]
		s.retriMu.Unlock()
	}
}

// runReTriage is the pass itself (unchanged core; the lane goroutine is
// the only caller).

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
					_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the re-triage chunk loop: a defer would stack one close per chunk until the function returns
					fail(fmt.Errorf("re-triage scan row: %w", err))
					return
				}
				sc.in.project = project
				batch = append(batch, sc)
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				fail(fmt.Errorf("re-triage scan rows: %w", err))
				return
			}
			_ = rows.Close()
			if len(batch) == 0 {
				break
			}

			// the attach-only set is an IMMUTABLE snapshot per chunk (a
			// concurrent widen replaces the field; never mutates the map
			// this goroutine may be iterating)
			s.retriMu.Lock()
			fpsSnap := run.attachFps
			s.retriMu.Unlock()
			a, m, err := s.retriageChunkTx(ctx, actor, project, batch, fpsSnap)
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
			if err = triageRow(ctx, tx, s.db.Rebind, project, defectID, "", actorOrSystem(actor), note); err == nil {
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
//
// attachFps non-nil (fix-suggestion-lifecycle, the confirm members
// pass): ATTACH-ONLY for exactly those shapes. A result whose
// fingerprint is in the set and that NO defect owns attaches to the
// set's defect; everything else - foreign owners, other shapes - is
// left alone (over-split beats over-merge; the full convergence pass
// stays the pattern save's own, so a confirm can never race it).
func (s *Service) retriageChunkTx(ctx context.Context, actor, project string, batch []retriageScanned, attachFps map[fpShape]string) (int64, int64, error) {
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
		if attachFps != nil {
			// the members pass: only the confirmed shapes, only unowned
			// results, never a move - and only when the CURRENT matcher
			// still agrees (resolveAttachTx resolves to the set's
			// target): a pattern save or claim removal that landed
			// between the confirm and this pass already answered the
			// shape's question, and the pass must not resurrect what the
			// human narrowed away.
			// the typed shape probe: the result's stored facts (plugin
			// types included; the computed builtins for legacy rows) name
			// the shapes this result belongs to, and the pass attaches
			// only the confirmed ones.
			shapes := s.shapesOfResultTx(ctx, tx, s.db.Rebind, cfg, sc.in)
			defectID := ""
			mine := false
			for _, sh := range shapes {
				if d, ok := attachFps[sh]; ok {
					defectID, mine = d, true
					break
				}
			}
			if !mine {
				continue
			}
			holder, qerr := s.matchOwnerTx(ctx, tx, sc.in.resultID)
			if qerr != nil {
				return 0, 0, qerr
			}
			if holder != "" {
				continue // owned (a primary exists): a human's merge question, never a steal
			}
			d, rerr := s.resolveAttachTx(ctx, tx, sc.in, cfg, nil)
			if rerr != nil {
				return 0, 0, fmt.Errorf("re-triage members resolve %s: %w", sc.in.resultID, rerr)
			}
			if d == nil || d.ID != defectID {
				continue // the matcher no longer routes this shape to the target
			}
			wrote, _, aerr := s.attachMatchTx(ctx, tx, seq, d, sc.in.resultID, sc.in.caseID, project,
				sc.in.testRunID, sc.in.resultCreatedAt, true, actor, attachPlan{})
			if aerr != nil {
				return 0, 0, fmt.Errorf("re-triage members attach %s: %w", sc.in.resultID, aerr)
			}
			if wrote {
				attached++
				touched[d.ID] = true
				// the queue entry's question is answered for this result
				if _, uerr := tx.ExecContext(ctx, s.db.Rebind(
					`UPDATE triage_suggestions SET state = 'confirmed', resolution = ?, defect_id = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
					 WHERE project_id = ? AND kind = 'fingerprint' AND state = 'open'
					   AND (result_id = ? OR last_result_id = ?)`),
					ResRetriage, d.ID, nowMillis(), actor, nowMillis(), project, sc.in.resultID, sc.in.resultID); uerr != nil {
					return 0, 0, fmt.Errorf("re-triage resolve suggestion %s: %w", sc.in.resultID, uerr)
				}
			}
			continue
		}
		d, rerr := s.resolveAttachTx(ctx, tx, sc.in, cfg, nil)
		if rerr != nil {
			return 0, 0, fmt.Errorf("re-triage resolve %s: %w", sc.in.resultID, rerr)
		}
		if d == nil {
			continue // the matcher has no full-confidence claim: not this pass's business
		}
		// THE MATCH-LINK GATE, move flavor (review fix 1's ONE place):
		// the re-triage pass OWNS the primary — a foreign MATCH row is
		// deleted then the resolver's row lands (manual and custom links
		// — a human's secondary evidence, a supplement custom's routing —
		// SURVIVE the move: add-custom-patterns fix 4). The frozen-
		// snapshot law keeps the first-match stamp on test_results; the
		// occurrence LINK is the surface truth and it re-resolves.
		wrote, loser, aerr := s.attachMatchTx(ctx, tx, seq, d, sc.in.resultID, sc.in.caseID, project,
			sc.in.testRunID, sc.in.resultCreatedAt, true, actor, attachPlan{move: true})
		if aerr != nil {
			return 0, 0, fmt.Errorf("re-triage attach %s: %w", sc.in.resultID, aerr)
		}
		if loser != "" {
			touched[loser] = true
			moved++
		}
		if wrote {
			touched[d.ID] = true
			if loser == "" {
				attached++
			}
		}
		// The failure now has a defect: resolve any open suggestion
		// carrying it (seed or latest member) — the queue entry's
		// question is answered by the pattern. The resolution column
		// names the how (fix-suggestion-lifecycle S2).
		if loser != "" || wrote {
			if _, uerr := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE triage_suggestions SET state = 'confirmed', resolution = ?, defect_id = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
				 WHERE project_id = ? AND kind = 'fingerprint' AND state = 'open'
				   AND (result_id = ? OR last_result_id = ?)`),
				ResRetriage, d.ID, nowMillis(), actor, nowMillis(), project, sc.in.resultID, sc.in.resultID); uerr != nil {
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
			`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
			   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
			   updated_at = ? WHERE id = ?`), id, id, now, id); uerr != nil {
			return 0, 0, fmt.Errorf("re-triage recount %s: %w", id, uerr)
		}
		if eerr := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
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

// matchOwnerTx answers the defect currently holding the result's
// MATCH link ("" when none) — the move's "from" side. The partial
// unique (uq_occurrences_match) keeps at most one; manual and custom
// links are evidence rows this probe deliberately never sees
// (add-custom-patterns fix 4: re-triage moves only the match link).
func (s *Service) matchOwnerTx(ctx context.Context, tx *sql.Tx, resultID string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT defect_id FROM defect_occurrences WHERE result_id = ? AND link_kind = 'match'`), resultID).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("re-triage match owner: %w", err)
	}
	return id, nil
}

// actorOrSystem keeps the log rows' actor honest (the pass may be
// kicked with the system actor from tests).
func actorOrSystem(actor string) string {
	if actor == "" {
		return ActorSystem
	}
	return actor
}
