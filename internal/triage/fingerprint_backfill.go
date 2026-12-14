package triage

// fingerprint_backfill.go — the typed seeding pass (openspec
// add-fingerprint-types; the FOLD/RE-KEY passes RETIRED with it).
//
// The retired world: fingerprints were computed at ingest under ONE
// formula, so a knob flip (case_scoped / signature_anchor) changed the
// hash of NEW results only and stored rows silently over-split until
// the admin recompute re-derived every stored fingerprint, re-keyed
// suggestions (folding collisions) and re-keyed registry claims. Its
// tombstone machinery (triage_suggestions' absorbed state +
// absorbed_into redirect) already landed through fix-suggestion-
// lifecycle and stays — rows never delete.
//
// The typed world: every failing result stores EVERY type's hash at
// ingest (result_fingerprints) and every member gain claims the shape
// in every stored type — a match_type flip changes MATCHING only,
// never storage, and owes no backfill. What this pass still heals, for
// rows born before the typed world (or with the ingest stamp briefly
// unwired):
//
//	pass A — seed the builtin facts of failing results that lack them;
//	pass B — write the every-type claims for existing defect members.
//
// Idempotent by construction (facts: INSERT ON CONFLICT DO NOTHING +
// the scan's NOT EXISTS; claims: DO NOTHING — a bulk pass never
// arbitrates a shape between defects by scan order; over-split beats
// over-merge, the human merge paths are the only claim takeovers).
// Dispatched from `testorama admin fingerprint-recompute`.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// FingerprintBackfillReport is one typed-seeding run's outcome.
type FingerprintBackfillReport struct {
	ResultsScanned int64  `json:"resultsScanned"` // failing results walked (pass A)
	FactsSeeded    int64  `json:"factsSeeded"`    // results whose builtin facts landed
	MessageClaims  int64  `json:"messageClaims"`  // existing defects whose message claim landed (pass B2, the detector migration's day-one agreement)
	MembersScanned int64  `json:"membersScanned"` // defect occurrences walked (pass B)
	ClaimsSeeded   int64  `json:"claimsSeeded"`   // occurrences whose every-type claims landed
	ClaimsSkipped  int64  `json:"claimsSkipped"`  // occurrences with no stored facts (pruned seed): nothing to claim
	Chunks         int64  `json:"chunks"`
	Project        string `json:"project,omitempty"`
	// EffectiveMatchType: the first walked project's selector (the
	// report's posture line; per-project rows state the rest).
	EffectiveMatchType string `json:"effectiveMatchType"`
	StartedAt          int64  `json:"-"`
	FinishedAt         int64  `json:"-"`
}

// Chunk bounds (one transaction's row count; the defect-backfill law).
const (
	FingerprintChunkDefault = 500
	FingerprintChunkMax     = 2000
)

// BackfillFingerprints seeds the typed world's rows for pre-typed data
// (openspec add-fingerprint-types): the registered sync detectors'
// facts for failing results that lack them (a partial set completes —
// the detector migration's heal), every-type claims for existing
// defect members. project == "" scans every project. A database born
// under the current registry answers zero/zero on a fresh run (the
// pass is a no-op).
func (s *Service) BackfillFingerprints(ctx context.Context, project string, chunk int) (*FingerprintBackfillReport, error) {
	if chunk <= 0 || chunk > FingerprintChunkMax {
		chunk = FingerprintChunkDefault
	}
	rep := &FingerprintBackfillReport{Project: project, StartedAt: nowMillis()}
	// the selector cache (one settings read per project, the fpolicy
	// hot-path discipline — never per row)
	selectorCache := map[string]string{}

	// --- pass A: seed the ACTIVE sync facts of failing results --------
	//
	// add-detector-interface + the owner's active-set ruling: the
	// completeness probe counts the project's ACTIVE sync types (the
	// dynamic count — the landed five-type expectation became the
	// active set's answer: the default [top, bottom] + the coherence
	// extension + the message backbone; async-family rows never mask a
	// gap). The walk is PER PROJECT (the active set resolves per
	// project; one policy resolution per project — the selector-cache
	// discipline) — a pre-detector-migration result gets its message
	// fact healed here too, and a pre-active-set result (all four
	// windows stored) reads COMPLETE under the smaller default set.
	var projects []string
	if project != "" {
		projects = []string{project}
	} else {
		prows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT DISTINCT project_id FROM test_results WHERE status IN ('failed','broken') AND hidden = 0`))
		if err != nil {
			return nil, fmt.Errorf("fingerprint seeding projects scan: %w", err)
		}
		defer prows.Close()
		for prows.Next() {
			var p string
			if err := prows.Scan(&p); err != nil {
				return nil, fmt.Errorf("fingerprint seeding projects scan row: %w", err)
			}
			projects = append(projects, p)
		}
		if err := prows.Err(); err != nil {
			return nil, fmt.Errorf("fingerprint seeding projects scan rows: %w", err)
		}
	}
	type factRow struct {
		id, project, status, message, trace, stableKey string
		createdAt                                      int64
	}
	for _, proj := range projects {
		cfg := s.fpCfgFor(ctx, s.db.Read, proj)
		if _, seen := selectorCache[proj]; !seen {
			selectorCache[proj] = cfg.MatchType
		}
		active := s.activeSyncTypes(cfg)
		activePH := strings.Repeat("?,", len(active))
		activePH = strings.TrimSuffix(activePH, ",")
		activeArgs := make([]any, 0, len(active)+4+1)
		for _, t := range active {
			activeArgs = append(activeArgs, t)
		}
		activeArgs = append(activeArgs, len(active)) // the < ? bound
		var lastAt int64
		var lastRid string
		for {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
				`SELECT r.id, r.project_id, r.status, r.message, r.trace, COALESCE(r.stable_key,''), r.created_at
				 FROM test_results r
				 WHERE r.status IN ('failed','broken') AND r.hidden = 0 AND r.project_id = ?
			   AND (SELECT COUNT(*) FROM result_fingerprints f WHERE f.result_id = r.id AND f.fp_type IN (`+activePH+`)) < ?
			   AND (r.created_at > ? OR (r.created_at = ? AND r.id > ?))
				 ORDER BY r.created_at, r.id
				 LIMIT ?`),
				append(append([]any{proj}, activeArgs...), lastAt, lastAt, lastRid, chunk)...)
			if err != nil {
				return nil, fmt.Errorf("fingerprint seeding scan: %w", err)
			}
			var batch []factRow
			for rows.Next() {
				var fr factRow
				if err := rows.Scan(&fr.id, &fr.project, &fr.status, &fr.message, &fr.trace, &fr.stableKey, &fr.createdAt); err != nil {
					_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
					return nil, fmt.Errorf("fingerprint seeding scan row: %w", err)
				}
				batch = append(batch, fr)
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("fingerprint seeding scan rows: %w", err)
			}
			_ = rows.Close()
			if len(batch) == 0 {
				break
			}
			tx, err := s.db.Write.BeginTx(ctx, nil)
			if err != nil {
				return nil, err
			}
			for _, fr := range batch {
				rep.ResultsScanned++
				if err := s.SeedResultFingerprintsTx(ctx, tx, FactSeedInput{
					ProjectID: fr.project, ResultID: fr.id, Status: fr.status,
					Message: fr.message, Trace: fr.trace, StableKey: fr.stableKey,
					ActiveSync: active,
				}); err != nil {
					_ = tx.Rollback()
					return nil, err
				}
				rep.FactsSeeded++
			}
			if err := tx.Commit(); err != nil {
				return nil, fmt.Errorf("fingerprint seeding chunk commit: %w", err)
			}
			rep.Chunks++
			last := batch[len(batch)-1]
			lastAt, lastRid = last.createdAt, last.id
			if len(batch) < chunk {
				break
			}
		}
	}

	// --- pass B2: the message claims of existing defects (day-one
	// agreement — the fix round's must-fix 3) ---------------------------
	//
	// The message tier's registry point read answers the CLAIM HOLDER;\t// the legacy column probe answered the oldest COMPUTED defect by
	// state rank then age. This pass writes the (message, key) claim of
	// every existing computed defect's stored column WALKING THE LEGACY
	// ORDER — state rank (known > new > fixed > verified), then age —
	// insert-if-absent: the legacy probe's own pick claims first, so
	// from the pass's first run the registry and the old query agree
	// and the matcher's column fallback is dead code (its retirement is
	// the message_key column drop slice). A claim held by an INACTIVE
	// defect migrates to the walk's next defect of that message (design
	// call (b): a dead holder must not blank the tier). Claims held by
	// ACTIVE defects are never taken (the conservative tie). Runs
	// BEFORE pass B: the per-member claim writes are DO-NOTHING for
	// suggest types and must not claim in member-scan order ahead of
	// this pass's legacy-order answer.
	if len(s.detectors.SuggestTypes()) > 0 {
		msgWhere, msgArgs := "", []any{}
		if project != "" {
			msgWhere = " AND d.project_id = ?"
			msgArgs = append(msgArgs, project)
		}
		var lastRank, lastCreated int64
		var lastDefect string
		for {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
				`SELECT d.project_id, d.id, d.message_key,
					CASE d.state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END AS rank,
					d.created_at
				 FROM defects d
				 WHERE d.match_source IN ('computed', 'fallback') AND d.state IN `+activeDefectStates+` AND d.message_key <> ''
				   AND (CASE d.state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END > ?
				     OR (CASE d.state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END = ?
				         AND (d.created_at > ? OR (d.created_at = ? AND d.id > ?))))`+msgWhere+`
				 ORDER BY rank, d.created_at, d.id
				 LIMIT ?`),
				append([]any{lastRank, lastRank, lastCreated, lastCreated, lastDefect}, append(msgArgs, chunk)...)...)
			if err != nil {
				return nil, fmt.Errorf("message claims scan: %w", err)
			}
			type msgRow struct {
				project, defectID, mk string
				rank, createdAt       int64
			}
			var batch []msgRow
			for rows.Next() {
				var mr msgRow
				if err := rows.Scan(&mr.project, &mr.defectID, &mr.mk, &mr.rank, &mr.createdAt); err != nil {
					_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
					return nil, fmt.Errorf("message claims scan row: %w", err)
				}
				batch = append(batch, mr)
			}
			if err := rows.Err(); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("message claims scan rows: %w", err)
			}
			_ = rows.Close()
			if len(batch) == 0 {
				break
			}
			tx, err := s.db.Write.BeginTx(ctx, nil)
			if err != nil {
				return nil, err
			}
			for _, mr := range batch {
				res, xerr := tx.ExecContext(ctx, s.db.Rebind(
					`INSERT INTO defect_fingerprint_aliases (project_id, fp_type, fingerprint, defect_id, source, created_by, created_at, seed_result_id)
					 VALUES (?, ?, ?, ?, ?, ?, ?, NULL)
					 ON CONFLICT (project_id, fp_type, fingerprint)
					 DO UPDATE SET defect_id = excluded.defect_id, source = excluded.source,
					   created_by = excluded.created_by, created_at = excluded.created_at, seed_result_id = excluded.seed_result_id
					 WHERE defect_fingerprint_aliases.defect_id <> excluded.defect_id
					   AND defect_fingerprint_aliases.defect_id NOT IN (SELECT id FROM defects WHERE state IN `+activeDefectStates+`)`),
					mr.project, FPTypeMessage, mr.mk, mr.defectID, ClaimAttach, ActorSystem, nowMillis())
				if xerr != nil {
					_ = tx.Rollback()
					return nil, fmt.Errorf("message claim %s for %s: %w", mr.mk, mr.defectID, xerr)
				}
				if n, _ := res.RowsAffected(); n > 0 {
					rep.MessageClaims++
				}
			}
			if err := tx.Commit(); err != nil {
				return nil, fmt.Errorf("message claims chunk commit: %w", err)
			}
			rep.Chunks++
			last := batch[len(batch)-1]
			lastRank, lastCreated, lastDefect = last.rank, last.createdAt, last.defectID
			if len(batch) < chunk {
				break
			}
		}
	}

	// --- pass B: the every-type claims for existing defect members ------
	//
	// Only ACTIVE defects (an invalid defect claims nothing — the same
	// law the read tiers carry); only occurrences whose result HAS facts
	// (a pruned-seed legacy result has no typed hashes to claim) and
	// whose claims this defect does not already own (the idempotence
	// filter: a free re-run scans nothing).
	membWhere, membArgs := "", []any{}
	if project != "" {
		membWhere = " AND o.project_id = ?"
		membArgs = append(membArgs, project)
	}
	var lastOcc int64
	var lastOccRid string
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT o.result_id, o.project_id, o.defect_id, o.created_at
			 FROM defect_occurrences o
			 JOIN defects d ON d.id = o.defect_id AND d.state IN `+activeDefectStates+`
			 JOIN test_results r ON r.id = o.result_id
			 WHERE o.link_kind = 'match'
			   AND EXISTS (SELECT 1 FROM result_fingerprints f WHERE f.result_id = o.result_id)
			   AND NOT EXISTS (SELECT 1 FROM defect_fingerprint_aliases a
				WHERE a.seed_result_id = o.result_id AND a.defect_id = o.defect_id)
			   AND (o.created_at > ? OR (o.created_at = ? AND o.result_id > ?))`+membWhere+`
			 ORDER BY o.created_at, o.result_id
			 LIMIT ?`),
			append([]any{lastOcc, lastOcc, lastOccRid}, append(membArgs, chunk)...)...)
		if err != nil {
			return nil, fmt.Errorf("fingerprint claims scan: %w", err)
		}
		type membRow struct {
			resultID, project, defectID string
			occAt                       int64
		}
		var batch []membRow
		for rows.Next() {
			var mr membRow
			if err := rows.Scan(&mr.resultID, &mr.project, &mr.defectID, &mr.occAt); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				return nil, fmt.Errorf("fingerprint claims scan row: %w", err)
			}
			batch = append(batch, mr)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("fingerprint claims scan rows: %w", err)
		}
		_ = rows.Close()
		if len(batch) == 0 {
			break
		}
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		for _, mr := range batch {
			rep.MembersScanned++
			if err := s.claimResultTypesTx(ctx, tx, mr.project, mr.resultID, mr.defectID, ClaimAttach, ActorSystem, false); err != nil {
				_ = tx.Rollback()
				return nil, err
			}
			rep.ClaimsSeeded++
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("fingerprint claims chunk commit: %w", err)
		}
		rep.Chunks++
		last := batch[len(batch)-1]
		lastOcc, lastOccRid = last.occAt, last.resultID
		if len(batch) < chunk {
			break
		}
	}

	rep.FinishedAt = nowMillis()
	// The formula stamp (the retired pass's boot-quiet row): a completed
	// seeding run still stamps it — stored identity is provably aligned
	// with the typed world. Best-effort by design: a failed stamp logs
	// and keeps the (already committed) report.
	if _, serr := s.stampFingerprintFormulaRow(ctx, ActorSystem); serr != nil {
		s.log.Warn("fingerprint formula: could not stamp the seeding completion row", "err", serr.Error())
	}
	if rep.EffectiveMatchType == "" {
		for _, sel := range selectorCache {
			rep.EffectiveMatchType = sel
			break
		}
	}
	if rep.EffectiveMatchType == "" {
		rep.EffectiveMatchType = s.cfg.Fingerprint.MatchType
	}
	return rep, nil
}

// RootCauseMember is one defect sharing a root-cause signature.
type RootCauseMember struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	State       string `json:"state"`
	Occurrences int64  `json:"occurrences"`
	CaseCount   int64  `json:"caseCount"`
}

// RootCauseSuggestion is one open fingerprint suggestion riding the
// same raise chain (v2 review ledgered minor: the Attach-here verb
// needs rows, not just counts) — the defect group's sibling queue
// entries, each confirmable INTO this defect via ConfirmSuggestionInto.
type RootCauseSuggestion struct {
	ID          string `json:"id"`
	Title       string `json:"title"` // the sample message's first line
	Occurrences int64  `json:"occurrences"`
	Confidence  string `json:"confidence,omitempty"`
	FirstSeenAt int64  `json:"firstSeenAt"`
	LastSeenAt  int64  `json:"lastSeenAt"`
}

// RootCauseGroup answers the signature card's root-cause question
// (addendum 2: "when I view the bottom root cause (which gives me a
// list of test in it), it should allow fast merge"): which OTHER
// mergeable defects share this defect's bottom-anchored root-cause
// signature, and how many open suggestions ride the same chain. The
// members are the mergeable states only (new/known/fixed — the same
// eligibility the registry's Merge verb carries); closed twins are not
// merge targets and stay out of the list. The defect's own key falls
// back to its stored signature when the column predates the recompute
// pass (upgrade UX: the group answers before the admin runs it).
func (s *Service) RootCauseGroup(ctx context.Context, project, defectID string) (*RootCauseGroupView, error) {
	// GetDefect is the ownership + visibility gate (the honest 404 for
	// foreign/invisible defects) — the group never leaks existence.
	d, _, _, _, _, err := s.GetDefect(ctx, project, defectID)
	if err != nil {
		return nil, err
	}
	var colKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(root_cause_key,'') FROM defects WHERE project_id = ? AND id = ?`),
		project, defectID).Scan(&colKey); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("root-cause group key: %w", err)
	}
	key := colKey
	if key == "" && d.Signature != nil {
		key = RootCauseKeyOf(*d.Signature)
	}
	if key == "" {
		return &RootCauseGroupView{Key: "", Defects: []RootCauseMember{}, DefectTotal: 0,
			Suggestions: []RootCauseSuggestion{}}, nil
	}

	members, total, err := s.rootCauseMembers(ctx, project, key, defectID)
	if err != nil {
		return nil, err
	}

	// The sibling queue rows (capped at 10): open fingerprint
	// suggestions sharing the raise chain, each an Attach-here row.
	suggs := []RootCauseSuggestion{}
	srows, serr := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, sample_message, occurrences, COALESCE(confidence,''), first_seen_at, last_seen_at
		 FROM triage_suggestions
		 WHERE project_id = ? AND root_cause_key = ? AND kind = 'fingerprint' AND state = 'open'
		 ORDER BY occurrences DESC, first_seen_at LIMIT 10`), project, key)
	if serr != nil {
		return nil, fmt.Errorf("root-cause group suggestions: %w", serr)
	}
	defer func() { _ = srows.Close() }()
	for srows.Next() {
		var r RootCauseSuggestion
		var msg string
		if err := srows.Scan(&r.ID, &msg, &r.Occurrences, &r.Confidence, &r.FirstSeenAt, &r.LastSeenAt); err != nil {
			return nil, fmt.Errorf("root-cause group suggestion row: %w", err)
		}
		r.Title = boundText(firstLine(msg), 180)
		suggs = append(suggs, r)
	}
	if err := srows.Err(); err != nil {
		return nil, err
	}

	var suggCount int64
	var suggOcc int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*), COALESCE(SUM(occurrences),0) FROM triage_suggestions
		 WHERE project_id = ? AND root_cause_key = ? AND kind = 'fingerprint' AND state = 'open'`),
		project, key).Scan(&suggCount, &suggOcc); err != nil {
		return nil, fmt.Errorf("root-cause group suggestions: %w", err)
	}
	return &RootCauseGroupView{Key: key, Defects: members, DefectTotal: total,
		Suggestions: suggs, OpenSuggestions: suggCount, OpenSuggestionOccurrences: suggOcc}, nil
}

// RootCauseGroupView is the group payload riding the defect detail.
type RootCauseGroupView struct {
	Key                       string                `json:"key"`
	Defects                   []RootCauseMember     `json:"defects"`
	DefectTotal               int64                 `json:"defectTotal"`
	Suggestions               []RootCauseSuggestion `json:"suggestions"`
	OpenSuggestions           int64                 `json:"openSuggestions"`
	OpenSuggestionOccurrences int64                 `json:"openSuggestionOccurrences"`
}
