package triage

// fingerprint_aliases.go: the fingerprint registry (openspec
// fix-suggestion-lifecycle S5, the owner's model verbatim: "I imagine a
// fingerprint DB, always the same base on our algorithms, then a defect
// can have many fingerprints (initially one, but I can merge, then the
// other defect is deleted, and the other has two ..) This way I could
// also split again later").
//
// A claim row is a HUMAN assertion that a shape (a fingerprint) belongs
// to a defect. It is written by confirm-into, the message-tier merge
// and defect merges; matching reads it as tier 1b (after overrides, so
// an explicit regex still wins, before the defect's own computed
// fingerprint, so the newer human statement beats the older inference).
// One owner per (project, fingerprint): the latest assertion wins, the
// write is audited, and the Signature tab lists a defect's claims with
// a remove verb: the split (the claim dies, the shape's occurrences go
// back through triage, a future failure re-mints the question).
//
// The defect's OWN fingerprint is never touched by a claim: the shipped
// law "a merge never rewrites a fingerprint" keeps its letter; claims
// are additive routing, not identity surgery.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/burgdev/testorama/internal/ids"
)

// Claim sources (the CHECK on defect_fingerprint_aliases.source).
const (
	ClaimConfirmInto    = "confirm-into"    // ConfirmSuggestionInto: the explicit merge variant
	ClaimMergeCandidate = "merge-candidate" // the message-tier one-click merge
	ClaimDefectMerge    = "defect-merge"    // MergeDefects: the source's shape moves to the survivor
	ClaimAttach         = "attach"          // every member gain (add-fingerprint-types X7): the ingest stamp, the consumer, the seeding pass
)

// FingerprintClaim is one registry row (the Signature tab's claim list).
type FingerprintClaim struct {
	Fingerprint string `json:"fingerprint"`
	// FpType names the TYPE the hash speaks (add-fingerprint-types):
	// the claim's key is the (type, hash) pair — the list renders it so
	// the remove verb can name the exact claim.
	FpType    string `json:"fpType"`
	DefectID  string `json:"defectId"`
	Source    string `json:"source"`
	CreatedBy string `json:"createdBy"`
	CreatedAt int64  `json:"createdAt"`
	// SeedResultID is the result the shape was asserted from (the
	// recompute's re-derivation anchor).
	SeedResultID string `json:"seedResultId,omitempty"`
	// SampleMessage is the seed result's first message line: the HUMAN
	//-readable name of the shape (the UX review's P1-8: the 64-char
	// hash is metadata for the title attribute, never the primary
	// text). Empty when retention pruned the seed.
	SampleMessage string `json:"sampleMessage,omitempty"`
	// Own answers whether the fingerprint is the defect's OWN stored
	// fingerprint (tier 2's key, not a claim row): the list renders it
	// beside the claims so the reader sees the whole shape surface.
	Own bool `json:"own"`
}

// aliasDefectByFingerprintTx is tier 1b: one indexed point read on the
// alias PK answering the defect a TYPED fingerprint is claimed by
// (add-fingerprint-types: the key is (project, fp_type, hash) — the
// owner's "both together are unique"). Only active states match (an
// invalid defect claims nothing: the same law every attach tier
// carries). The subquery shape keeps defectCols un-prefixed (no join
// ambiguity, the plan is a PK probe + a row read).
func (s *Service) aliasDefectByFingerprintTx(ctx context.Context, tx *sql.Tx, project, fpType, fingerprint string) (*Defect, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE id = (SELECT defect_id FROM defect_fingerprint_aliases WHERE project_id = ? AND fp_type = ? AND fingerprint = ?)
		   AND state IN `+activeDefectStates),
		project, fpType, fingerprint)
	d, err := scanDefect(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("match defect by fingerprint alias: %w", err)
	}
	return d, nil
}

// claimFingerprintTx writes one TYPED claim inside the caller's
// transaction: the latest human assertion wins (ON CONFLICT DO UPDATE;
// the overwrite is audited by the calling flow). An empty fingerprint
// claims nothing (a scope defect or a patternless source has no shape
// to claim); an empty fpType defaults to the historical top (legacy
// call sites — the typed world always passes a real type).
func (s *Service) claimFingerprintTx(ctx context.Context, tx *sql.Tx, project, fpType, fingerprint, defectID, source, actor, seedResultID string) error {
	if fingerprint == "" {
		return nil
	}
	if fpType == "" {
		fpType = FPTypeTop
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO defect_fingerprint_aliases (project_id, fp_type, fingerprint, defect_id, source, created_by, created_at, seed_result_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (project_id, fp_type, fingerprint)
		 DO UPDATE SET defect_id = excluded.defect_id, source = excluded.source,
		   created_by = excluded.created_by, created_at = excluded.created_at, seed_result_id = excluded.seed_result_id`),
		project, fpType, fingerprint, defectID, source, actor, nowMillis(), nilIfEmpty(seedResultID)); err != nil {
		return fmt.Errorf("claim fingerprint %s[%s] for %s: %w", fingerprint, fpType, defectID, err)
	}
	return nil
}

// claimResultTypesTx is the X7 core (the review's must-fix: without it
// a flip over-splits): whenever a defect GAINS a member — the ingest
// stamp, the consumer, every confirm variant, every merge — one claim
// is written for EVERY stored type's hash of that member result, each
// seeded with the member itself. A project whose matching type flips
// then finds the claims already written: the shape keeps attaching to
// the same defect under the new type, no backfill owed. Same-owner
// re-claims never churn (the DO UPDATE fires only on takeover); the
// sync facts always exist at this point (seeded in the result's own
// transaction), async facts when the producer answered.
//
// THE ROLE LAW (add-detector-interface): a PRIMARY-role claim is an
// ownership assertion — steal=true takes it over (the human merge
// paths, the attach paths; the defect that owns the shape says so). A
// SUGGEST-role claim (the message identity) is a ROUTING hint, never
// stolen from a live holder — but it IS self-healing: a claim held by
// an INACTIVE defect migrates to the next defect of the message (the
// fix-round design call (b): a dead holder must not blank the message
// tier — that would strand the legacy fallback forever, and the
// suggest role never attaches, so the takeover carries zero
// over-merge risk).
//
// THE OVERRIDE RULING (the fix-round design call (a), conservative per
// the over-split law — the pre-detector tier answered COMPUTED defects
// only): a defect whose match_source is 'override' holds NO suggest-
// role claims. Its members' PRIMARY shapes claim as usual; the message
// hint is not the pattern's to give.
//
// steal=false (the admin seeding pass): existing claims WIN — a bulk
// pass must never arbitrate a shape between two defects by scan order
// (over-split beats over-merge; the human merge paths are the only
// claim takeovers).
func (s *Service) claimResultTypesTx(ctx context.Context, tx *sql.Tx, project, resultID, defectID, source, actor string, steal bool) error {
	facts, err := resultFactsTx(ctx, tx, s.db.Rebind, resultID)
	if err != nil {
		return err
	}
	suggest := map[string]bool{}
	for _, t := range s.detectors.SuggestTypes() {
		suggest[t] = true
	}
	// the override ruling's gate: one indexed read, only when a suggest
	// type could claim at all
	overridden := false
	if len(suggest) > 0 {
		if err := tx.QueryRowContext(ctx, s.db.Rebind(
			`SELECT EXISTS(SELECT 1 FROM defects WHERE id = ? AND match_source = 'override')`), defectID).Scan(&overridden); err != nil {
			return fmt.Errorf("claim gate: load defect %s: %w", defectID, err)
		}
	}
	for _, f := range facts {
		if f.Hash == "" {
			continue
		}
		if suggest[f.Type] {
			if overridden {
				continue // the override ruling: no message claims on override defects
			}
			// self-healing (design call (b)): insert-if-absent, and a
			// takeover ONLY when the existing holder is inactive — a live
			// holder is never stolen from (the stable-candidate law), a
			// dead one must not blank the tier
			if _, err := tx.ExecContext(ctx, s.db.Rebind(
				`INSERT INTO defect_fingerprint_aliases (project_id, fp_type, fingerprint, defect_id, source, created_by, created_at, seed_result_id)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
				 ON CONFLICT (project_id, fp_type, fingerprint)
				 DO UPDATE SET defect_id = excluded.defect_id, source = excluded.source,
				   created_by = excluded.created_by, created_at = excluded.created_at, seed_result_id = excluded.seed_result_id
				 WHERE defect_fingerprint_aliases.defect_id <> excluded.defect_id
				   AND defect_fingerprint_aliases.defect_id IN `+defectsInactiveStates),
				project, f.Type, f.Hash, defectID, source, actor, nowMillis(), nilIfEmpty(resultID)); err != nil {
				return fmt.Errorf("claim fingerprint %s[%s] for %s: %w", f.Hash, f.Type, defectID, err)
			}
			continue
		}
		if !steal {
			if _, err := tx.ExecContext(ctx, s.db.Rebind(
				`INSERT INTO defect_fingerprint_aliases (project_id, fp_type, fingerprint, defect_id, source, created_by, created_at, seed_result_id)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
				 ON CONFLICT (project_id, fp_type, fingerprint) DO NOTHING`),
				project, f.Type, f.Hash, defectID, source, actor, nowMillis(), nilIfEmpty(resultID)); err != nil {
				return fmt.Errorf("claim fingerprint %s[%s] for %s: %w", f.Hash, f.Type, defectID, err)
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO defect_fingerprint_aliases (project_id, fp_type, fingerprint, defect_id, source, created_by, created_at, seed_result_id)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
				 ON CONFLICT (project_id, fp_type, fingerprint)
				 DO UPDATE SET defect_id = excluded.defect_id, source = excluded.source,
				   created_by = excluded.created_by, created_at = excluded.created_at, seed_result_id = excluded.seed_result_id
				 WHERE defect_fingerprint_aliases.defect_id <> excluded.defect_id`),
			project, f.Type, f.Hash, defectID, source, actor, nowMillis(), nilIfEmpty(resultID)); err != nil {
			return fmt.Errorf("claim fingerprint %s[%s] for %s: %w", f.Hash, f.Type, defectID, err)
		}
	}
	return nil
}

// releaseSuggestClaimsTx drops one defect's suggest-role claims (the
// override ruling's release half, the fix-round design call (a)): used
// when a defect's matching becomes a PATTERN (the routing hint is not
// the pattern's to give) and when a merge's survivor is an override
// defect (the moved hint releases instead of riding). Answers rows
// released.
func (s *Service) releaseSuggestClaimsTx(ctx context.Context, tx *sql.Tx, project, defectID string) (int64, error) {
	var released int64
	for _, t := range s.detectors.SuggestTypes() {
		res, err := tx.ExecContext(ctx, s.db.Rebind(
			`DELETE FROM defect_fingerprint_aliases WHERE project_id = ? AND defect_id = ? AND fp_type = ?`),
			project, defectID, t)
		if err != nil {
			return released, fmt.Errorf("release suggest claims %s [%s]: %w", defectID, t, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			released += n
		}
	}
	return released, nil
}

// moveAliasClaimsTx moves every claim the source defect owns to the
// target (MergeDefects step 3): the human said "these are one defect",
// so the claims ride the survivor. The PK keeps one owner per
// fingerprint, and a claim the target already owns on the same
// fingerprint cannot exist (the PK forbids two rows), so the move is a
// plain UPDATE with no conflict path. THE OVERRIDE RULING (design
// call (a)): an OVERRIDE survivor never takes a suggest-role claim —
// the source's message claims release instead of riding (the
// pre-detector tier answered computed defects only, and a merge into
// an override defect is exactly the pattern-redefines-matching case).
func (s *Service) moveAliasClaimsTx(ctx context.Context, tx *sql.Tx, project, fromDefect, toDefect string) error {
	if len(s.detectors.SuggestTypes()) > 0 {
		var toOverride bool
		if err := tx.QueryRowContext(ctx, s.db.Rebind(
			`SELECT EXISTS(SELECT 1 FROM defects WHERE id = ? AND match_source = 'override')`), toDefect).Scan(&toOverride); err != nil {
			return fmt.Errorf("move alias claims %s -> %s: load target: %w", fromDefect, toDefect, err)
		}
		if toOverride {
			if _, err := s.releaseSuggestClaimsTx(ctx, tx, project, fromDefect); err != nil {
				return err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE defect_fingerprint_aliases SET defect_id = ? WHERE project_id = ? AND defect_id = ?`),
		toDefect, project, fromDefect); err != nil {
		return fmt.Errorf("move alias claims %s -> %s: %w", fromDefect, toDefect, err)
	}
	return nil
}

// ListFingerprintClaims answers the defect's shape surface for the
// Signature tab: its OWN stored fingerprint (tier 2's key, first) plus
// every registry claim (tier 1b), newest first. SUGGEST-role claims
// (the message identity) are deliberately ABSENT (the fix round's
// must-fix 1): they are the message tier's routing hints, not shape
// assertions a human manages — and the remove verb on one would
// detach every member carrying the message (usually the whole defect)
// only to watch the re-match re-attach and re-claim it: invisible
// churn. The read gate is GetDefect's (project scope + standing
// boundary: the honest 404).
func (s *Service) ListFingerprintClaims(ctx context.Context, project, defectID string) ([]FingerprintClaim, error) {
	d, _, _, _, _, err := s.GetDefect(ctx, project, defectID)
	if err != nil {
		return nil, err
	}
	suggest := map[string]bool{}
	for _, t := range s.detectors.SuggestTypes() {
		suggest[t] = true
	}
	out := []FingerprintClaim{}
	if d.Fingerprint != "" {
		out = append(out, FingerprintClaim{
			Fingerprint: d.Fingerprint, FpType: fpTypeOrTop(d.FpType), DefectID: d.ID, Source: "own",
			CreatedAt: d.CreatedAt, Own: true,
		})
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT a.fingerprint, a.fp_type, a.defect_id, a.source, COALESCE(a.created_by,''), a.created_at, COALESCE(a.seed_result_id,''),
		        COALESCE(r.message,'')
		 FROM defect_fingerprint_aliases a
		 LEFT JOIN test_results r ON r.id = a.seed_result_id
		 WHERE a.project_id = ? AND a.defect_id = ?
		 ORDER BY a.created_at DESC, a.fingerprint`), project, defectID)
	if err != nil {
		return nil, fmt.Errorf("list fingerprint claims: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var c FingerprintClaim
		if err := rows.Scan(&c.Fingerprint, &c.FpType, &c.DefectID, &c.Source, &c.CreatedBy, &c.CreatedAt, &c.SeedResultID, &c.SampleMessage); err != nil {
			return nil, fmt.Errorf("scan fingerprint claim: %w", err)
		}
		if suggest[c.FpType] {
			continue // a routing hint, never a listed shape (the fix round's must-fix 1)
		}
		if c.SampleMessage != "" {
			c.SampleMessage = firstLine(c.SampleMessage)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// RemoveClaimResult reports what one claim removal did.
type RemoveClaimResult struct {
	Defect      *Defect `json:"defect"`
	Fingerprint string  `json:"fingerprint"`
	// Detached counts the defect's occurrences whose recomputed
	// fingerprint matched the released claim: they went back through
	// triage (attach elsewhere, or re-mint the suggestion with
	// split-from lineage). An override that still covers the shape
	// re-claims them at tier 1: the ownership rule, not a failure.
	Detached int64 `json:"detached"`
}

// removeClaimChunk bounds one detach transaction (the merge and the
// retriage pass's own discipline: bounded write latency, resumable).
const removeClaimChunk = 500

// RemoveFingerprintClaim is the SPLIT (the Signature tab's remove
// verb): the claim dies, the shape's occurrences on THIS defect go back
// through the matching order, and a future failure of the shape re-mints
// the triage question. Two honest refusals: the defect's own stored
// fingerprint is not a claim (tier 2's key; edit the signature, not the
// registry), and a fingerprint this defect does not claim is a 404.
func (s *Service) RemoveFingerprintClaim(ctx context.Context, actor, project, defectID, fpType, fingerprint, note string) (*RemoveClaimResult, error) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	d, err := s.defectTxVis(ctx, tx, project, defectID)
	if err != nil {
		return nil, err
	}
	if fingerprint == "" {
		return nil, badReq("the fingerprint must not be empty")
	}
	if fpType == "" {
		fpType = FPTypeTop // the legacy verb shape (a pre-types caller names no type)
	}
	// THE SUGGEST-ROLE REFUSAL (the fix round's must-fix 1): the message
	// claim is the tier's routing hint — the split verb would detach
	// every member carrying the message (usually the whole defect),
	// the re-match would re-attach them all and the next member gain
	// re-claims: invisible churn presented as a split. A 409 names the
	// shape honestly instead.
	for _, t := range s.detectors.SuggestTypes() {
		if fpType == t {
			return nil, conflict("fingerprint %s[%s] is a suggest-only detector claim (the %s tier's routing hint), not a shape assertion: the remove verb does not split it", fingerprint, fpType, fpType)
		}
	}
	if fingerprint == d.Fingerprint && fpType == fpTypeOrTop(d.FpType) {
		return nil, conflict("fingerprint %s[%s] is defect %s's OWN stored fingerprint (tier 2's key), not a claim: edit the signature instead", fingerprint, fpType, d.ID)
	}
	var owner string
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT defect_id FROM defect_fingerprint_aliases WHERE project_id = ? AND fp_type = ? AND fingerprint = ?`),
		project, fpType, fingerprint).Scan(&owner); err == sql.ErrNoRows {
		return nil, notFound("fingerprint claim", fingerprint)
	} else if err != nil {
		return nil, fmt.Errorf("load fingerprint claim: %w", err)
	}
	if owner != d.ID {
		return nil, notFound("fingerprint claim", fingerprint)
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM defect_fingerprint_aliases WHERE project_id = ? AND fp_type = ? AND fingerprint = ?`), project, fpType, fingerprint); err != nil {
		return nil, fmt.Errorf("remove fingerprint claim: %w", err)
	}
	if note == "" {
		note = "fingerprint claim removed (split): the shape's occurrences re-enter triage"
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, d.ID, "", actor, note); err != nil {
		return nil, err
	}
	seq := ids.NewEventSequencer()
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
		"defectId": d.ID, "change": "fingerprint-claim-removed", "fingerprint": fingerprint, "fpType": fpType,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "defect.fingerprint_claim.remove", "defect:"+d.ID,
		map[string]any{"fingerprint": fingerprint, "fpType": fpType}, nil)

	// The split pass: chunked keyset walk over the defect's occurrences
	// ((created_at, result_id), the retriage pass's own discipline); every
	// result whose TYPED shape is the released (type, hash) detaches and
	// re-enters the matching order (with split-from lineage on any
	// re-mint). One transaction per chunk; a failure mid-pass loses only
	// the current chunk and the verb is safely repeatable.
	cfg := s.fpCfgFor(ctx, s.db.Read, project)
	var detached int64
	var lastOcc int64
	var lastRid string
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows, rerr := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT o.result_id, o.created_at, o.case_id, o.testrun_id, r.status, r.message, r.trace,
			        COALESCE(r.stable_key,''), r.created_at
			 FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id
			 WHERE o.defect_id = ? AND r.hidden = 0
			   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
			   AND (o.created_at > ? OR (o.created_at = ? AND o.result_id > ?))
			 ORDER BY o.created_at, o.result_id
			 LIMIT ?`),
			d.ID, lastOcc, lastOcc, lastRid, removeClaimChunk)
		if rerr != nil {
			return nil, fmt.Errorf("split scan: %w", rerr)
		}
		type splitRow struct {
			in    matchInput
			occAt int64
		}
		var batch []splitRow
		for rows.Next() {
			var sr splitRow
			if serr := rows.Scan(&sr.in.resultID, &sr.occAt, &sr.in.caseID, &sr.in.testRunID,
				&sr.in.status, &sr.in.message, &sr.in.trace, &sr.in.stableKey, &sr.in.resultCreatedAt); serr != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				return nil, serr
			}
			sr.in.project = project
			sr.in.splitFromDefect = d.ID
			batch = append(batch, sr)
		}
		if rerr := rows.Err(); rerr != nil {
			_ = rows.Close()
			return nil, rerr
		}
		_ = rows.Close()
		if len(batch) == 0 {
			break
		}
		dtx, derr := s.db.Write.BeginTx(ctx, nil)
		if derr != nil {
			return nil, derr
		}
		dseq := ids.NewEventSequencer()
		touched := false
		for _, sr := range batch {
			// the TYPED shape match: the occurrence's stored facts (plugin
			// types included) — falling back to the computed builtins for
			// legacy rows — decide whether THIS occurrence is the released
			// shape.
			shapes := s.shapesOfResultTx(ctx, dtx, s.db.Rebind, cfg, sr.in)
			hits := false
			for _, sh := range shapes {
				if sh.fpType == fpType && sh.hash == fingerprint {
					hits = true
					break
				}
			}
			if !hits {
				continue // a different shape's occurrence: not this claim's business
			}
			if _, xerr := dtx.ExecContext(ctx, s.db.Rebind(
				`DELETE FROM defect_occurrences WHERE defect_id = ? AND result_id = ? AND link_kind = 'match'`), d.ID, sr.in.resultID); xerr != nil {
				_ = dtx.Rollback()
				return nil, fmt.Errorf("split detach: %w", xerr)
			}
			if merr := s.matchResultTx(ctx, dtx, dseq, sr.in, cfg, nil); merr != nil {
				_ = dtx.Rollback()
				return nil, fmt.Errorf("split re-match %s: %w", sr.in.resultID, merr)
			}
			detached++
			touched = true
		}
		if touched {
			if _, uerr := dtx.ExecContext(ctx, s.db.Rebind(
				`UPDATE defects SET occurrences = (SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
				   last_occurrence_at = (SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'),
				   updated_at = ? WHERE id = ?`), d.ID, d.ID, nowMillis(), d.ID); uerr != nil {
				_ = dtx.Rollback()
				return nil, fmt.Errorf("split recount: %w", uerr)
			}
		}
		if cerr := dtx.Commit(); cerr != nil {
			return nil, cerr
		}
		last := batch[len(batch)-1]
		lastOcc, lastRid = last.occAt, last.in.resultID
		if len(batch) < removeClaimChunk {
			break
		}
	}
	out, err := s.defectById(ctx, project, d.ID)
	if err != nil {
		return nil, err
	}
	return &RemoveClaimResult{Defect: out, Fingerprint: fingerprint, Detached: detached}, nil
}
