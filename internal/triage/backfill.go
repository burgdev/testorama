package triage

// backfill.go — the bounded re-match scan (add-defect-view-refactoring
// DATA BUG B2): materializes defect history for results that predate
// their defect's creation. Before the ingest stamp (B1), a defect
// confirmed from the queue carried exactly ONE occurrence — its seed
// result — while every earlier identical failure stayed unlinked
// forever (demo evidence: 1494 broken results, 1 occurrence). The
// backfill replays the ATTACH tiers of the matching order
// (resolveAttachTx — the same engine live ingest and the consumer use)
// over historical failed/broken results in keyset chunks, one
// transaction per chunk.
//
// Idempotency (re-runs are free): occurrences are keyed
// (defect_id, result_id) with ON CONFLICT DO NOTHING, the result stamp
// is guarded on the empty column, and the defect counter bumps only
// when an occurrence row is actually written — a second pass scans the
// same rows and attaches nothing.
//
// Laws carried from the live paths: hidden results and results of
// hidden runs are skipped (the visibility law); muted cases DO record
// occurrences (mutes gate verdict/queue surfaces, never history);
// invalid/dismissed defects never match. The recurrence law is
// TIME-AWARE here (review round 2 — the earlier claim in this comment,
// that ANY match on a fixed defect reopens because "the backfill is
// the record catching up", was wrong): every attach runs in attachTx's
// HISTORY mode, where an occurrence that predates the defect's
// fixed/verified transition is just history — it materializes, and the
// state never regresses from backfill; only a failure that POSTDATES
// the fix reopens, exactly what live ingest would have done had the
// stamp been wired when that result arrived. Occurrences keep their
// RESULT's created_at (never the backfill's clock) — first/last-seen
// and timelines stay truthful for pre-defect history.

import (
	"context"
	"fmt"

	"github.com/burgdev/testorama/internal/ids"
)

// BackfillReport is one backfill run's outcome.
type BackfillReport struct {
	Scanned               int64    `json:"scanned"`  // failed/broken results examined
	Attached              int64    `json:"attached"` // defect_occurrences rows written
	Chunks                int64    `json:"chunks"`   // transactions committed
	Defects               int      `json:"defects"`  // distinct defects that gained occurrences
	DefectIDs             []string `json:"defectIds"`
	StartedAt, FinishedAt int64
}

// BackfillChunkDefault / BackfillChunkMax bound one transaction's scan.
const (
	BackfillChunkDefault = 500
	BackfillChunkMax     = 2000
)

// BackfillOccurrences re-matches historical failed/broken results
// against existing defects and materializes occurrences + result
// stamps. project == "" scans every project. chunk bounds one
// transaction (<= 0 or > BackfillChunkMax falls back to the default).
// Cancelling the context stops after the current chunk — re-runs
// resume for free (the scan is idempotent).
func (s *Service) BackfillOccurrences(ctx context.Context, project string, chunk int) (*BackfillReport, error) {
	if chunk <= 0 || chunk > BackfillChunkMax {
		chunk = BackfillChunkDefault
	}
	rep := &BackfillReport{StartedAt: nowMillis()}
	gained := map[string]bool{}

	// Keyset pagination over the physical PK (created_at, rid): stable
	// under concurrent writes, no OFFSET scan-asymptotics. The hidden
	// filters mirror the override re-match (overrides.go): hidden
	// results and results of hidden runs never re-enter triage.
	projWhere, projArgs := "", []any{}
	if project != "" {
		projWhere = " AND r.project_id = ?"
		projArgs = append(projArgs, project)
	}
	var lastCreatedAt int64
	var lastRid int64
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT r.id, r.rid, r.testrun_id, r.case_id, r.project_id, r.status, r.message, r.trace,
			        COALESCE(r.stable_key,''), r.created_at
			 FROM test_results r
			 WHERE r.status IN ('failed','broken') AND r.hidden = 0
			   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)
			   AND (r.created_at > ? OR (r.created_at = ? AND r.rid > ?))`+projWhere+`
			 ORDER BY r.created_at, r.rid
			 LIMIT ?`),
			append([]any{lastCreatedAt, lastCreatedAt, lastRid}, append(projArgs, chunk)...)...)
		if err != nil {
			return nil, fmt.Errorf("backfill scan: %w", err)
		}
		type scanned struct {
			in  matchInput
			rid int64
		}
		var batch []scanned
		for rows.Next() {
			var sc scanned
			if err := rows.Scan(&sc.in.resultID, &sc.rid, &sc.in.testRunID, &sc.in.caseID, &sc.in.project,
				&sc.in.status, &sc.in.message, &sc.in.trace, &sc.in.stableKey, &sc.in.resultCreatedAt); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				return nil, fmt.Errorf("backfill scan row: %w", err)
			}
			batch = append(batch, sc)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("backfill scan rows: %w", err)
		}
		_ = rows.Close()
		if len(batch) == 0 {
			break
		}

		// One transaction per chunk: bounded write latency, and a
		// failure mid-scan loses only the current chunk (re-run resumes).
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		seq := ids.NewEventSequencer()
		// The knob planes resolve once per project per chunk (fix round
		// M-g) — the batch may span projects; each row threads its own
		// project's cached answer into the resolution engine.
		cfgCache := map[string]FingerprintConfig{}
		cfgOf := func(p string) FingerprintConfig {
			if c, ok := cfgCache[p]; ok {
				return c
			}
			c := s.fpCfgFor(ctx, tx, p)
			cfgCache[p] = c
			return c
		}
		for _, sc := range batch {
			rep.Scanned++
			d, rerr := s.resolveAttachTx(ctx, tx, sc.in, cfgOf(sc.in.project), nil)
			if rerr != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("backfill resolve %s: %w", sc.in.resultID, rerr)
			}
			if d == nil {
				continue
			}
			// THE MATCH-LINK GATE (review fixes 1-2): the generic backfill
			// never MOVES a primary (a foreign match row is the over-split
			// law's business — the custom backfill owns the reroute), but it
			// must also never HARD-FAIL on one: attachMatchTx keeps the
			// existing primary without tripping uq_occurrences_match
			// mid-scan. NOTE (the re-review's spot 3, ruled): THIS path
			// writes no custom-kind evidence and no match_count bump —
			// plan carries no patternID because resolveAttachTx drops
			// ro.attachPattern; the CUSTOM backfill (custom_backfill.go)
			// owns the tier-0 evidence + bump. Recorded in the proposal's
			// rulings.
			plan := attachPlan{move: false}
			wrote, _, aerr := s.attachMatchTx(ctx, tx, seq, d, sc.in.resultID, sc.in.caseID, sc.in.project, sc.in.testRunID, sc.in.resultCreatedAt, true, ActorSystem, plan)
			if aerr != nil {
				_ = tx.Rollback()
				return nil, fmt.Errorf("backfill attach %s: %w", sc.in.resultID, aerr)
			}
			if wrote {
				rep.Attached++
				gained[d.ID] = true
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("backfill chunk commit: %w", err)
		}
		rep.Chunks++
		last := batch[len(batch)-1]
		lastCreatedAt, lastRid = last.in.resultCreatedAt, last.rid
		if len(batch) < chunk {
			break
		}
	}
	rep.FinishedAt = nowMillis()
	for id := range gained {
		rep.DefectIDs = append(rep.DefectIDs, id)
	}
	rep.Defects = len(rep.DefectIDs)
	return rep, nil
}
