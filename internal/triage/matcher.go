package triage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
)

// The shared match-on-ingest pipeline (openspec add-triage-signature-ux,
// extending spec 12's matching order). The consumer runs it for every
// failed/broken result; SavePatternOverride re-runs it for occurrences a
// narrowed pattern detaches. Order (the ownership rule):
//
//  1. Pattern overrides FIRST — a stored human regex pair REPLACES the
//     computed fingerprint; on any overlap the override wins (the human
//     edit is authoritative). Match is full-confidence attach.
//  2. Computed fingerprint (message + trace normalized-identical):
//     full-confidence attach, suppress re-triage — the historical path.
//     Overridden defects are excluded here: their abandoned fingerprint
//     is UNCLAIMED, so its failures fall through to suggestions instead
//     of resurrecting the defect.
//  3. Message-only tier (same normalized message lines, different
//     surviving trace): a SUGGESTION marked confidence "medium", linked
//     to the candidate defect (defect_id set — one-click merge on
//     confirm). NEVER an auto-attach. Empty-trace results land here too:
//     their signature is the message alone, so a same-message defect
//     with frames differs only in trace — exactly this tier.
//  4. Plain miss → open fingerprint suggestion (aggregated per
//     fingerprint while open), then scope suggestions (link-only).

// matchSource values (migration 00026).
const (
	MatchComputed = "computed"
	MatchOverride = "override"
)

// Confidence tier marker for message-only suggestions (the only tier
// that carries a marker: plain misses and scope suggestions stay "").
const ConfidenceMedium = "medium"

// matchInput carries one failed/broken result through the pipeline.
type matchInput struct {
	project, testRunID, resultID, caseID string
	status, message, trace, stableKey    string
	resultCreatedAt                      int64
}

// matchResultTx runs the matching order for one failure inside the
// caller's transaction: override attach → fingerprint attach →
// (message-tier | plain) suggestion upsert → scope suggestions.
func (s *Service) matchResultTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, in matchInput) error {
	fp := Fingerprint(s.cfg.Fingerprint, in.stableKey, in.status, in.message, in.trace)
	sig := SignatureParts(s.cfg.Fingerprint, in.status, in.message, in.trace)

	// 1. Overrides first (the ownership rule): full-confidence attach on
	// the human pattern alone. Hot-path discipline: the halfway forms are
	// rendered ONCE per result and every candidate's regexes are already
	// compiled at load — the ingest transaction never recompiles or
	// re-normalizes per defect (O(overrides) MatchStrings, nothing more).
	ovs, err := s.overriddenDefectsTx(ctx, tx, in.project)
	if err != nil {
		return err
	}
	if len(ovs) > 0 {
		msgHalf, traceHalf := preNormalize(in.message), preNormalize(in.trace)
		for _, od := range ovs {
			if !od.matcher.matches(msgHalf, traceHalf) {
				continue
			}
			_, err := s.attachTx(ctx, tx, seq, od.defect, in.resultID, in.caseID, in.project, in.testRunID, ActorSystem)
			return err
		}
	}

	// 2. Full tier: computed fingerprint attach.
	if d, err := s.activeDefectByFingerprintTx(ctx, tx, in.project, fp); err != nil {
		return err
	} else if d != nil {
		_, err := s.attachTx(ctx, tx, seq, d, in.resultID, in.caseID, in.project, in.testRunID, ActorSystem)
		return err
	}

	// 3. Message-only tier: same normalized message, different surviving
	// trace — suggest the merge, never attach.
	candidate := ""
	if d, err := s.activeDefectByMessageKeyTx(ctx, tx, in.project, MessageKey(s.cfg.Fingerprint, in.status, in.message), fp); err != nil {
		return err
	} else if d != nil {
		candidate = d.ID
	}
	confidence := ""
	if candidate != "" {
		confidence = ConfidenceMedium
	}
	sigJSON, err := json.Marshal(sig)
	if err != nil {
		return fmt.Errorf("marshal signature: %w", err)
	}
	var defectID any // nil for plain misses; FK allows NULL, never ''
	if candidate != "" {
		defectID = candidate
	}
	// The conditional DO UPDATE makes the occurrence count idempotent
	// under double-consume (a replayed event carries the same result id)
	// and upgrades an existing plain suggestion to the message tier when
	// a candidate defect appears after it opened.
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, case_id, result_id,
			 category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
			 confidence, signature, first_seen_at, last_seen_at, updated_at)
		 VALUES (?, ?, 'fingerprint', ?, ?, ?, ?, 'product', 'open', ?, ?, ?, 1, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (project_id, fingerprint) WHERE kind = 'fingerprint' AND state = 'open'
		 DO UPDATE SET occurrences = occurrences + 1, last_seen_at = excluded.last_seen_at,
			updated_at = excluded.updated_at, last_result_id = excluded.result_id,
			defect_id = CASE WHEN excluded.defect_id IS NOT NULL THEN excluded.defect_id ELSE triage_suggestions.defect_id END,
			confidence = CASE WHEN excluded.confidence <> '' THEN excluded.confidence ELSE triage_suggestions.confidence END
		 WHERE triage_suggestions.last_result_id <> excluded.result_id`),
		ids.New(), in.project, fp, defectID, in.caseID, in.resultID,
		in.status, boundText(in.message, 2000), boundText(in.trace, s.cfg.SuggestionTraceBound),
		in.resultID, confidence, string(sigJSON), in.resultCreatedAt, nowMillis(), nowMillis()); err != nil {
		return err
	}

	// 4. Scopes: open defects with scopes covering this failure suggest a
	// link ONLY (never silent auto-attach; spec 12).
	scoped, err := s.scopedDefectsTx(ctx, tx, in.project)
	if err != nil {
		return err
	}
	for _, sd := range scoped {
		match, err := s.scopeMatchesResult(ctx, tx, sd.scopes, in.project, in.testRunID, in.resultID)
		if err != nil || !match {
			continue
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, case_id, result_id,
				 category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
				 first_seen_at, last_seen_at, updated_at)
			 VALUES (?, ?, 'scope', '', ?, ?, ?, 'product', 'open', ?, ?, ?, 1, ?, ?, ?, ?)
			 ON CONFLICT (project_id, defect_id, case_id) WHERE kind = 'scope' AND state = 'open'
			 DO UPDATE SET occurrences = occurrences + 1, last_seen_at = excluded.last_seen_at,
				updated_at = excluded.updated_at, last_result_id = excluded.result_id
			 WHERE triage_suggestions.last_result_id <> excluded.result_id`),
			ids.New(), in.project, sd.defect.ID, in.caseID, in.resultID,
			in.status, boundText(in.message, 2000), boundText(in.trace, s.cfg.SuggestionTraceBound),
			in.resultID, in.resultCreatedAt, nowMillis(), nowMillis()); err != nil {
			return err
		}
	}
	return nil
}

// overrideCandidate pairs one override-matched defect with its override
// regexes precompiled at load time — the ingest hot path evaluates
// compiled patterns only, never compiling inside the match loop.
type overrideCandidate struct {
	defect  *Defect
	matcher overrideMatcher
}

// overrideMatcher holds a defect's stored override regexes precompiled.
// Semantics preserved from the per-call compile: an empty side is a
// wildcard; both empty never matches (SavePatternOverride rejects that
// pair); a stored pattern that no longer compiles matches nothing — the
// human edit is authoritative but never a poison pill for the pipeline.
// Matches run against halfway forms (preNormalize) the caller renders
// once per failure, not once per defect.
type overrideMatcher struct {
	msgRe, traceRe   *regexp.Regexp // nil = wildcard side, or a pattern that no longer compiles
	hasMsg, hasTrace bool
}

func newOverrideMatcher(d *Defect) overrideMatcher {
	return compileOverridePair(d.OverrideMessage, d.OverrideTrace)
}

// compileOverridePair compiles an arbitrary regex pair under override
// semantics — the one engine SavePatternOverride, the ingest matcher
// and the read-only preview all evaluate with (empty side = wildcard,
// both empty never matches, an uncompilable stored pattern matches
// nothing — the human edit is authoritative but never a poison pill).
func compileOverridePair(messageRe, traceRe string) overrideMatcher {
	m := overrideMatcher{hasMsg: messageRe != "", hasTrace: traceRe != ""}
	if m.hasMsg {
		m.msgRe, _ = regexp.Compile(messageRe)
	}
	if m.hasTrace {
		m.traceRe, _ = regexp.Compile(traceRe)
	}
	return m
}

// matches evaluates the compiled pair against the failure's halfway
// forms (already preNormalize'd by the caller).
func (m overrideMatcher) matches(message, trace string) bool {
	if !m.hasMsg && !m.hasTrace {
		return false
	}
	if m.hasMsg && (m.msgRe == nil || !m.msgRe.MatchString(message)) {
		return false
	}
	if m.hasTrace && (m.traceRe == nil || !m.traceRe.MatchString(trace)) {
		return false
	}
	return true
}

// overriddenDefectsTx loads a project's active override-matched defects
// with their override regexes compiled once at load.
func (s *Service) overriddenDefectsTx(ctx context.Context, tx *sql.Tx, project string) ([]overrideCandidate, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	rows, err := tx.QueryContext(ctx,
		`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND match_source = 'override' AND state IN `+activeDefectStates+`
		 ORDER BY CASE state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END, created_at`,
		project)
	if err != nil {
		return nil, fmt.Errorf("load overridden defects: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []overrideCandidate
	for rows.Next() {
		d, err := scanDefect(rows)
		if err != nil {
			return nil, fmt.Errorf("scan overridden defect: %w", err)
		}
		out = append(out, overrideCandidate{defect: d, matcher: newOverrideMatcher(d)})
	}
	return out, rows.Err()
}

// activeDefectByMessageKeyTx finds the message-tier candidate: the
// oldest active computed defect whose normalized message identity
// matches and whose fingerprint differs (an equal fingerprint was the
// full tier, handled before — and an overridden defect never appears
// here: its abandoned shape must stay unclaimed).
func (s *Service) activeDefectByMessageKeyTx(ctx context.Context, tx *sql.Tx, project, messageKey, fp string) (*Defect, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx,
		`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND message_key = ? AND fingerprint <> ? AND match_source = 'computed'
		   AND message_key <> '' AND state IN `+activeDefectStates+`
		 ORDER BY CASE state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END, created_at
		 LIMIT 1`, project, messageKey, fp)
	d, err := scanDefect(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("match defect by message: %w", err)
	}
	return d, nil
}

// signatureOf decodes a stored signature JSON column ("" → nil).
func signatureOf(raw string) *SignatureInfo {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var sig SignatureInfo
	if err := json.Unmarshal([]byte(raw), &sig); err != nil {
		return nil // defensive: our own writes; never fail a read on it
	}
	return &sig
}
