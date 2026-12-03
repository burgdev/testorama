package triage

// plugin_rules.go — THE RULES MODEL (openspec add-plugin-supplied-rules,
// zone T). A plugin's rules land as custom_patterns rows in the
// lifecycle `proposed`, inert (R-R1); the project admin's opt-in merges
// them fenced — standalone, supplement, the flag off, under every human
// rule (R-R3 to R-R5, R-R9); a human's accept, edit and revoke are
// authorship (R-R10); every transition is audited IN its transaction
// (R-R7); the booking is idempotent and a summary row needs a change
// (R-R8).
//
// THE SURFACE IS THE LAW: every lifecycle write goes through task 2's
// sqlc compare-and-set statements (internal/db/queries/plugin_rules.sql),
// run on the booking's own *sql.Tx through dbqueries over jsTxQ (the
// jsdetector_service.go precedent: the rebind wrapped under the
// generated code). The ONE hand-written read, pluginRuleRowsTx, is
// named in its comment: the flips need the rows and the surface has no
// listing statement.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/plugin"
)

// The lifecycles (R-R1: four new, `authored` pre-existing) and the
// revocation kinds (the migration's two vocabularies).
const (
	LifecycleAuthored   = "authored"
	LifecycleProposed   = "proposed"
	LifecycleAccepted   = "accepted"
	LifecycleAutoMerged = "auto_merged"
	LifecycleRevoked    = "revoked"

	RevokedKindOptInOff   = "optin_off"
	RevokedKindSuperseded = "superseded"
	RevokedKindHuman      = "human"

	// pluginRulesCap bounds a plugin's live-or-waiting rows (proposed,
	// auto_merged, accepted) per project (R-R8): a rule beyond it is
	// counted and never written.
	pluginRulesCap = 100
)

// PluginRuleBooking is one detector.rules booking's counts (R-R7, R-R8):
// what changed, and the skips met when a row was written for them.
type PluginRuleBooking struct {
	Project  string `json:"project"`
	PluginID string `json:"pluginId"`
	// New, Merged, Remerged, Superseded: the changes. Changed is true
	// when any of them is non-zero — the summary row's precondition.
	New        int  `json:"new"`
	Merged     int  `json:"merged"`
	Remerged   int  `json:"remerged"`
	Superseded int  `json:"superseded"`
	Changed    bool `json:"changed"`
	// The skips, counted always: Tombstones (a human-revoked or
	// superseded content re-proposed), HeldPairs, Voided (a pattern-born
	// defect reading invalid), CapRefused.
	Tombstones int `json:"tombstones"`
	HeldPairs  int `json:"heldPairs"`
	Voided     int `json:"voided"`
	CapRefused int `json:"capRefused"`
}

// PluginRuleOptInOut is the switch's answer (R-R6): the flag and the
// counts of what the flip did — merged, superseded and skipped (always
// counted) on the way ON, revoked on the way OFF. The pattern.opt_in
// row names the same.
type PluginRuleOptInOut struct {
	AutoMerge  bool `json:"autoMerge"`
	Merged     int  `json:"merged"`
	Superseded int  `json:"superseded"`
	Skipped    int  `json:"skipped"`
	Revoked    int  `json:"revoked"`
}

// pluginActor is the provenance and the audit actor of a plugin's rows.
func pluginActor(pluginID string) string { return "plugin:" + pluginID }

// pluginIDOfActor answers the id behind a `plugin:<id>` provenance
// ("" for a human's row).
func pluginIDOfActor(proposedBy string) string {
	return strings.TrimPrefix(proposedBy, "plugin:")
}

// contentHashOf is the identity's hash: the SHA-256 of the proposed
// regex pair (the spec's words), hex; the pair's two sides separated
// by a byte no regex line can carry after the wire's validation.
func contentHashOf(messageRe, traceRe string) string {
	sum := sha256.Sum256([]byte(messageRe + "\x00" + traceRe))
	return hex.EncodeToString(sum[:])
}

// pluginRuleBookingTarget is the summary row's target.
func pluginRuleBookingTarget(pluginID, project string) string {
	return "plugin-rules:" + pluginID + "@project:" + project
}

// pluginRuleOptInTarget is the switch row's target.
func pluginRuleOptInTarget(pluginID, project string) string {
	return "plugin-opt-in:" + pluginID + "@project:" + project
}

// --- the in-transaction audit row ------------------------------------------

// auditBoundTx mirrors the audit writer's snapshot bound (internal/auth:
// 4 KiB each, truncated with the same marker) for the rows this file
// writes inside a transaction; the writer's helper is unexported and
// its file is read-only for this change (zone A).
const auditBoundTx = 4 << 10

func boundAuditJSON(v any) string {
	if v == nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"unserializable"}`
	}
	if len(b) <= auditBoundTx {
		return string(b)
	}
	return string(b[:auditBoundTx]) + `…<truncated>`
}

// pluginRuleQueries is the sqlc surface bound to the booking's own
// transaction (the rebind under the generated code, jsTxQ).
func (s *Service) pluginRuleQueries(tx *sql.Tx) *dbqueries.Queries {
	return dbqueries.New(jsTxQ{tx: tx, rebind: s.db.Rebind})
}

// auditPluginRuleTx writes one audit_log row INSIDE the transaction
// through dbqueries' InsertAudit (R-R7: a merge without its row is
// impossible — the booking's own transaction carries the row): the
// project's org as the tenant stamp, the snapshots bounded like the
// audit writer's.
func (s *Service) auditPluginRuleTx(ctx context.Context, tx *sql.Tx, org, actor, action, target string, before, after any) error {
	return s.pluginRuleQueries(tx).InsertAudit(ctx, dbqueries.InsertAuditParams{
		ID: ids.New(), OrgID: org, Actor: actor, Action: action, Target: target,
		OldValue: boundAuditJSON(before), NewValue: boundAuditJSON(after), SourceIp: "", CreatedAt: nowMillis(),
	})
}

// projectOrgTx answers the project's org (the tenant stamp of the
// rows written on its behalf); an unknown project is the honest 404.
func (s *Service) projectOrgTx(ctx context.Context, tx *sql.Tx, project string) (string, error) {
	var org string
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT org_id FROM projects WHERE id = ?`), project).Scan(&org); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", notFound("project", project)
		}
		return "", fmt.Errorf("project org: %w", err)
	}
	return org, nil
}

// --- the reads ---------------------------------------------------------------

// pluginRuleRow is one plugin row as the flips and the booking read it.
type pluginRuleRow struct {
	ID             string
	MessageRe      string
	TraceRe        string
	TargetDefectID string // '' = standalone
	ProposedBy     string
	RuleKey        string
	ContentHash    string
	CreatedAt      int64
}

// pluginRuleRowsTx lists a plugin's rows in one lifecycle, oldest
// first within a key. THE ONE HAND-WRITTEN READ of the model, NAMED in
// the report: task 2's surface has no statement that lists a plugin's
// rows by lifecycle (the ON flip's per-key walk and the OFF flip's
// release and per-row audit both need the rows; its :execrows
// statements answer a count, never the ids). The seam zone D owes is
// `ListPluginRuleRowsByLifecycle :many (project_id, proposed_by,
// lifecycle) ORDER BY rule_key, created_at, id`; this helper is its
// stand-in. Project-predicated, like every tenant read.
func (s *Service) pluginRuleRowsTx(ctx context.Context, tx *sql.Tx, project, proposedBy, lifecycle string) ([]pluginRuleRow, error) {
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT id, message_re, trace_re, COALESCE(target_defect_id,''), proposed_by, rule_key, content_hash, created_at
		 FROM custom_patterns
		 WHERE project_id = ? AND proposed_by = ? AND lifecycle = ?
		 ORDER BY rule_key, created_at, id`), project, proposedBy, lifecycle)
	if err != nil {
		return nil, fmt.Errorf("load plugin rules: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []pluginRuleRow
	for rows.Next() {
		var r pluginRuleRow
		if err := rows.Scan(&r.ID, &r.MessageRe, &r.TraceRe, &r.TargetDefectID, &r.ProposedBy, &r.RuleKey, &r.ContentHash, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// pluginOptInTx answers the switch (no row = OFF) and who set it.
func (s *Service) pluginOptInTx(ctx context.Context, q *dbqueries.Queries, project, pluginID string) (on bool, setBy string, err error) {
	row, err := q.GetPluginRuleOptin(ctx, project, pluginID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "", nil
	}
	if err != nil {
		return false, "", fmt.Errorf("plugin rule opt-in read: %w", err)
	}
	return row.AutoMerge == 1, row.SetBy, nil
}

// pluginRuleDefectIDTx answers the defect a plugin row's suggestions
// name: its pattern-born one (a standalone: the create path's reuse
// probe, any state) or, for a row a human's accept gave a target, the
// target. "" when the pattern-born defect is gone.
func (s *Service) pluginRuleDefectIDTx(ctx context.Context, tx *sql.Tx, project, messageRe, traceRe, target string) (string, error) {
	if target != "" {
		return target, nil
	}
	d, err := s.patternBornDefectAnyStateTx(ctx, tx, project, patternFPType(messageRe, traceRe), patternFingerprintOf(messageRe, traceRe))
	if err != nil {
		return "", err
	}
	if d == nil {
		return "", nil
	}
	return d.ID, nil
}

// releasePluginRuleSuggestionsTx is R-R6's RELEASE (never a dismiss):
// every open suggestion the customs pass minted for the given defects
// stays open and loses its candidate. An empty list releases nothing.
func (s *Service) releasePluginRuleSuggestionsTx(ctx context.Context, q *dbqueries.Queries, project string, defectIDs []string) error {
	if len(defectIDs) == 0 {
		return nil
	}
	ids_ := make([]*string, 0, len(defectIDs))
	for i := range defectIDs {
		ids_ = append(ids_, &defectIDs[i])
	}
	if _, err := q.ReleasePluginRuleSuggestions(ctx, project, ids_); err != nil {
		return fmt.Errorf("release plugin rule suggestions: %w", err)
	}
	return nil
}

// --- the merge and its gates ------------------------------------------------

type mergeOutcome int

const (
	mergeNone     mergeOutcome = iota // the state had moved on: nothing merged
	mergeHeldPair                     // gate a: an active row holds the pair
	mergeVoided                       // gate b: the pattern-born defect reads invalid
	mergeMerged
)

// mergePluginRuleTx is THE MERGE'S GATES and the merge (R-R8, R-R6):
// (a) the pair probe through dupActivePatternTx, the existing probe in
// the same transaction — a pair an active row of the project holds
// (a human's rule, another plugin's, a sibling's) SKIPS, because the
// booking is ONE transaction per project and the pair index would fail
// the whole project at every spawn; (b) the void probe — a pattern-born
// defect reading invalid (a human voided it) SKIPS: the auto-merge
// writer never writes defects.state. Then the mint (mintPatternBornTx,
// reactivate false: the probe passed, so the reuse is live), the
// compare-and-set (the merge, or the re-merge of a row the switch
// revoked), its pattern.auto_merge row IN the transaction (actor the
// plugin, accepted_by the opt-in's admin), and the supersede of the
// key's other contents with their suggestions' release. A CAS that
// answers 0 (the state moved on under the caller) merges nothing and
// writes nothing.
func (s *Service) mergePluginRuleTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, q *dbqueries.Queries, org, project string, row pluginRuleRow, admin string, remerge bool) (mergeOutcome, int, error) {
	if dup, err := s.dupActivePatternTx(ctx, tx, project, row.MessageRe, row.TraceRe, row.ID); err != nil {
		return mergeNone, 0, err
	} else if dup != "" {
		return mergeHeldPair, 0, nil
	}
	var defectID string
	if row.TargetDefectID == "" {
		d, voided, err := s.mintPatternBornTx(ctx, tx, seq, row.ProposedBy, project, row.ID, row.MessageRe, row.TraceRe, "", false)
		if err != nil {
			return mergeNone, 0, err
		}
		if voided {
			return mergeVoided, 0, nil
		}
		defectID = d.ID
	} else {
		defectID = row.TargetDefectID
	}
	now := nowMillis()
	var n int64
	var err error
	if remerge {
		n, err = q.RemergeRevokedPluginRule(ctx, admin, &now, project, row.ID)
	} else {
		n, err = q.MergePluginRule(ctx, admin, &now, project, row.ID)
	}
	if err != nil {
		return mergeNone, 0, fmt.Errorf("merge plugin rule %s: %w", row.ID, err)
	}
	if n != 1 {
		return mergeNone, 0, nil
	}
	superseded, err := s.supersedePluginRuleSiblingsTx(ctx, tx, q, org, project, row.ProposedBy, row.RuleKey, row.ContentHash, ActorSystem)
	if err != nil {
		return mergeNone, 0, err
	}
	if err := s.auditPluginRuleTx(ctx, tx, org, row.ProposedBy, "pattern.auto_merge", "pattern:"+row.ID,
		map[string]any{"lifecycle": LifecycleProposed},
		map[string]any{"lifecycle": LifecycleAutoMerged, "acceptedBy": admin, "ruleKey": row.RuleKey,
			"contentHash": row.ContentHash, "defectId": defectID, "remerge": remerge, "superseded": superseded}); err != nil {
		return mergeNone, 0, err
	}
	return mergeMerged, superseded, nil
}

// supersedePluginRuleSiblingsTx runs R-R8's gate c after EVERY merge,
// re-merge and accept, as after an accept: the key's other proposed or
// auto_merged contents become revoked with superseded through the sqlc
// statement, their open suggestions are released (R-R6's release law:
// the rows stay open, candidate-less) and one pattern.revoke row is
// written IN the transaction per sibling. Answers how many the
// statement moved.
func (s *Service) supersedePluginRuleSiblingsTx(ctx context.Context, tx *sql.Tx, q *dbqueries.Queries, org, project, proposedBy, ruleKey, contentHash, revokedBy string) (int, error) {
	siblings, err := q.ListPluginRuleSiblings(ctx, project, proposedBy, ruleKey, contentHash)
	if err != nil {
		return 0, fmt.Errorf("list plugin rule siblings: %w", err)
	}
	if len(siblings) == 0 {
		return 0, nil
	}
	now := nowMillis()
	n, err := q.SupersedePluginRuleSiblings(ctx, dbqueries.SupersedePluginRuleSiblingsParams{
		RevokedBy: revokedBy, RevokedAt: &now, ProjectID: project, ProposedBy: proposedBy, RuleKey: ruleKey, ContentHash: contentHash})
	if err != nil {
		return 0, fmt.Errorf("supersede plugin rule siblings: %w", err)
	}
	defectIDs := make([]string, 0, len(siblings))
	for _, sib := range siblings {
		id, err := s.pluginRuleDefectIDTx(ctx, tx, project, sib.MessageRe, sib.TraceRe, derefString(sib.TargetDefectID))
		if err != nil {
			return 0, err
		}
		if id != "" {
			defectIDs = append(defectIDs, id)
		}
	}
	if err := s.releasePluginRuleSuggestionsTx(ctx, q, project, defectIDs); err != nil {
		return 0, err
	}
	for _, sib := range siblings {
		if err := s.auditPluginRuleTx(ctx, tx, org, ActorSystem, "pattern.revoke", "pattern:"+sib.ID,
			map[string]any{"lifecycle": sib.Lifecycle},
			map[string]any{"lifecycle": LifecycleRevoked, "revokedKind": RevokedKindSuperseded, "supersededBy": contentHash}); err != nil {
			return 0, err
		}
	}
	return int(n), nil
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// --- the booking ------------------------------------------------------------

// validatePluginRule is the booking's own pair and key law, applied per
// rule inside the loop: the wire validated the answer as a whole
// (zone P), and a caller that reaches this method directly gets the
// same refusal — a bad rule fails its project's booking whole (nothing
// lands), never a poison row. The identity's key is bounded and the
// pair compiles; the content hash is derived, never read.
func validatePluginRule(r plugin.RuleProposal) error {
	key := strings.TrimSpace(r.Key)
	if key == "" || len(key) > 128 {
		return badReq("a plugin rule needs a key of 1 to 128 characters")
	}
	return validatePatternPair(r.MessageRe, r.TraceRe)
}

// ProposePluginRules books one detector.rules answer into ONE project
// (R-R8): one transaction, the identity probe per rule, the insert
// `proposed` (then the merge when the switch is on, behind its two
// gates), the re-merge of a row the switch revoked, the tombstone
// skip, the supersede after every merge, the audit rows IN the
// transaction, and the summary row ONLY when the booking changed a row
// (R-R7: a booking that only re-skips writes nothing — the skip
// conditions persist from spawn to spawn). Idempotent: the same answer
// booked again is P point reads that write nothing. An empty answer
// books nothing.
func (s *Service) ProposePluginRules(ctx context.Context, project, org, pluginID string, rules []plugin.RuleProposal) (PluginRuleBooking, error) {
	b := PluginRuleBooking{Project: project, PluginID: pluginID}
	if len(rules) == 0 {
		return b, nil
	}
	if !plugin.ValidPluginID(pluginID) {
		return b, badReq("malformed plugin id %q", pluginID)
	}
	proposedBy := pluginActor(pluginID)
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return b, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	q := s.pluginRuleQueries(tx)
	on, admin, err := s.pluginOptInTx(ctx, q, project, pluginID)
	if err != nil {
		return b, err
	}
	live, err := q.CountPluginRuleLiveRows(ctx, project, proposedBy)
	if err != nil {
		return b, fmt.Errorf("count plugin rule live rows: %w", err)
	}
	seen := map[string]bool{}
	for i := range rules {
		r := rules[i]
		if err := validatePluginRule(r); err != nil {
			return b, err
		}
		key := strings.TrimSpace(r.Key)
		hash := contentHashOf(r.MessageRe, r.TraceRe)
		if seen[key+"\x00"+hash] {
			continue // the wire refuses duplicates; a direct caller's twin is a no-op
		}
		seen[key+"\x00"+hash] = true
		existing, err := q.GetPluginRuleByIdentity(ctx, project, proposedBy, key, hash)
		var row pluginRuleRow
		fresh := false
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if live >= pluginRulesCap {
				b.CapRefused++
				continue
			}
			now := nowMillis()
			id := model.NewID(model.PrefixPattern)
			if err := q.InsertPluginRuleProposal(ctx, dbqueries.InsertPluginRuleProposalParams{
				ID: id, OrgID: org, ProjectID: project, MessageRe: r.MessageRe, TraceRe: r.TraceRe,
				CreatedBy: proposedBy, CreatedAt: now, UpdatedAt: now, ProposedBy: proposedBy, RuleKey: key, ContentHash: hash}); err != nil {
				return b, fmt.Errorf("insert plugin rule proposal: %w", err)
			}
			live++
			b.New++
			b.Changed = true
			row = pluginRuleRow{ID: id, MessageRe: r.MessageRe, TraceRe: r.TraceRe, ProposedBy: proposedBy, RuleKey: key, ContentHash: hash, CreatedAt: now}
			fresh = true
		case err != nil:
			return b, fmt.Errorf("plugin rule identity probe: %w", err)
		default:
			row = pluginRuleRow{ID: existing.ID, MessageRe: existing.MessageRe, TraceRe: existing.TraceRe,
				TargetDefectID: derefString(existing.TargetDefectID), ProposedBy: existing.ProposedBy, RuleKey: existing.RuleKey, ContentHash: existing.ContentHash, CreatedAt: existing.CreatedAt}
		}
		if !on {
			continue
		}
		switch {
		case fresh || existing.Lifecycle == LifecycleProposed:
			outcome, superseded, err := s.mergePluginRuleTx(ctx, tx, seq, q, org, project, row, admin, false)
			if err != nil {
				return b, err
			}
			b.countMerge(outcome, superseded, &b.Merged, &b.Superseded, &b.HeldPairs, &b.Voided)
		case existing.Lifecycle == LifecycleRevoked && existing.RevokedKind == RevokedKindOptInOff:
			// the cap counts the row the re-merge would make live
			if live >= pluginRulesCap {
				b.CapRefused++
				continue
			}
			outcome, superseded, err := s.mergePluginRuleTx(ctx, tx, seq, q, org, project, row, admin, true)
			if err != nil {
				return b, err
			}
			if outcome == mergeMerged {
				live++
			}
			b.countMerge(outcome, superseded, &b.Remerged, &b.Superseded, &b.HeldPairs, &b.Voided)
		case existing.Lifecycle == LifecycleRevoked:
			b.Tombstones++ // superseded, or revoked by a human: never merged again
		}
	}
	if b.Changed {
		if err := s.auditPluginRuleTx(ctx, tx, org, proposedBy, "pattern.propose", pluginRuleBookingTarget(pluginID, project),
			nil, map[string]any{
				"project": project, "new": b.New, "merged": b.Merged, "remerged": b.Remerged, "superseded": b.Superseded,
				"tombstones": b.Tombstones, "heldPairs": b.HeldPairs, "voided": b.Voided, "capRefused": b.CapRefused,
				"autoMerge": on}); err != nil {
			return b, err
		}
	}
	if err := tx.Commit(); err != nil {
		return b, err
	}
	return b, nil
}

// countMerge folds one merge attempt's outcome into the booking's (or
// the flip's) counters: a merge or re-merge is a change and carries its
// superseded count; a skip is counted always.
func (b *PluginRuleBooking) countMerge(outcome mergeOutcome, siblings int, merged, superseded, held, voided *int) {
	switch outcome {
	case mergeMerged:
		*merged++
		*superseded += siblings
		b.Changed = true
	case mergeHeldPair:
		*held++
	case mergeVoided:
		*voided++
	}
}

// --- the switch -------------------------------------------------------------

// SetPluginRuleOptIn flips the project admin's switch (R-R6) in ONE
// transaction. ON: the opt-in row (who, when) and, per key, the NEWEST
// waiting proposal merged behind the two gates (a held pair or a voided
// pattern-born defect stays proposed and is counted — never a failure),
// the key's other contents superseded after the merge as after an
// accept. OFF: the row and every auto_merged row of the plugin revoked
// `optin_off` (accepted rows are a human's: untouched; proposed rows
// stay inert), each with its pattern.revoke row, and every open
// suggestion the revoked rows put in the queue RELEASED in the same
// transaction (R-R6's release law: the rows stay open, candidate-less;
// a row a human dismissed is never touched). The pattern.opt_in row
// follows the commit (the human path's law) and names the same counts;
// the answer carries them.
func (s *Service) SetPluginRuleOptIn(ctx context.Context, actor, project, pluginID string, on bool) (PluginRuleOptInOut, error) {
	out := PluginRuleOptInOut{AutoMerge: on}
	if !plugin.ValidPluginID(pluginID) {
		return out, badReq("malformed plugin id %q", pluginID)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	q := s.pluginRuleQueries(tx)
	org, err := s.projectOrgTx(ctx, tx, project)
	if err != nil {
		return out, err
	}
	proposedBy := pluginActor(pluginID)
	now := nowMillis()
	if _, err := q.SetPluginRuleOptin(ctx, dbqueries.SetPluginRuleOptinParams{
		ProjectID: project, OrgID: org, PluginID: pluginID, AutoMerge: int64(boolToInt(on)), SetBy: actor, SetAt: now}); err != nil {
		return out, fmt.Errorf("set plugin rule opt-in: %w", err)
	}
	if on {
		rows, err := s.pluginRuleRowsTx(ctx, tx, project, proposedBy, LifecycleProposed)
		if err != nil {
			return out, err
		}
		// per key the NEWEST content (the read is ordered by key, then
		// age, then id: the last of each key)
		newest := map[string]pluginRuleRow{}
		for _, r := range rows {
			newest[r.RuleKey] = r
		}
		keys := make([]string, 0, len(newest))
		for k := range newest {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			outcome, superseded, err := s.mergePluginRuleTx(ctx, tx, seq, q, org, project, newest[k], actor, false)
			if err != nil {
				return out, err
			}
			switch outcome {
			case mergeMerged:
				out.Merged++
				out.Superseded += superseded
			case mergeHeldPair, mergeVoided:
				out.Skipped++
			}
		}
	} else {
		rows, err := s.pluginRuleRowsTx(ctx, tx, project, proposedBy, LifecycleAutoMerged)
		if err != nil {
			return out, err
		}
		if len(rows) > 0 {
			n, err := q.RevokeMergedPluginRulesByPlugin(ctx, ActorSystem, &now, project, proposedBy)
			if err != nil {
				return out, fmt.Errorf("revoke merged plugin rules: %w", err)
			}
			defectIDs := make([]string, 0, len(rows))
			for _, r := range rows {
				id, err := s.pluginRuleDefectIDTx(ctx, tx, project, r.MessageRe, r.TraceRe, r.TargetDefectID)
				if err != nil {
					return out, err
				}
				if id != "" {
					defectIDs = append(defectIDs, id)
				}
				if err := s.auditPluginRuleTx(ctx, tx, org, ActorSystem, "pattern.revoke", "pattern:"+r.ID,
					map[string]any{"lifecycle": LifecycleAutoMerged},
					map[string]any{"lifecycle": LifecycleRevoked, "revokedKind": RevokedKindOptInOff, "by": actor}); err != nil {
					return out, err
				}
			}
			if err := s.releasePluginRuleSuggestionsTx(ctx, q, project, defectIDs); err != nil {
				return out, err
			}
			out.Revoked = int(n)
		}
	}
	if err := tx.Commit(); err != nil {
		return out, err
	}
	s.auditf(ctx, actor, "pattern.opt_in", pluginRuleOptInTarget(pluginID, project),
		map[string]any{"autoMerge": !on},
		map[string]any{"autoMerge": on, "merged": out.Merged, "superseded": out.Superseded, "skipped": out.Skipped, "revoked": out.Revoked})
	return out, nil
}

// --- the human's verbs (R-R10: accept is authorship) ------------------------

func patternNotAProposal(id, lifecycle string) *ingest.APIError {
	return &ingest.APIError{Status: 409, Code: "pattern-not-a-proposal",
		Message: fmt.Sprintf("custom pattern %s is %s, not a proposal: accept it; the accept body carries the edits (PATCH adopts an auto-merged rule only)", id, lifecycle)}
}

// AcceptPluginRule accepts a proposal (R-R10): the create path's whole
// law on the final shape — the pair law, the 2x2 (a ref needs a visible
// target; a standalone rejects an explicit flag and a supplement mode),
// the pair dedup 409, the EXACT breadth preview with its 409, the
// pattern-born defect minted or reactivated in the same transaction for
// a standalone (the human create's law: a voided one comes back by a
// human's hand), the narrowing pass for a ref'd replace — then the
// compare-and-set (proposed or auto_merged → accepted; the human
// becomes created_by AND accepted_by), the body's columns after it
// (A8: the lifecycle leaves the fence before a target or a mode write),
// the supersede of the key's other contents with their suggestions'
// release, and pattern.accept after commit. 404 on a foreign id; 409
// pattern-not-a-proposal on an authored or revoked row; an accepted row
// is a human's already — the verb on it is the edit (PATCH's path).
func (s *Service) AcceptPluginRule(ctx context.Context, actor, project, id string, in CustomPatternInput) (*CustomPattern, error) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	old, err := s.customPatternTx(ctx, tx, project, id)
	if err != nil {
		return nil, err
	}
	switch old.Lifecycle {
	case LifecycleAuthored, LifecycleRevoked:
		return nil, patternNotAProposal(id, old.Lifecycle)
	case LifecycleAccepted:
		// a human's row already: the verb is its edit (today's path).
		// The write pool is the single serialized writer, so this
		// transaction is released before the edit opens its own.
		if err := tx.Rollback(); err != nil {
			return nil, err
		}
		return s.UpdateCustomPattern(ctx, actor, project, id, in)
	}
	return s.acceptPluginRuleTx(ctx, tx, actor, project, id, in, old)
}

// acceptPluginRuleTx is the accept's body on the caller's open
// transaction (the verb's accept and the edit's adoption share it).
func (s *Service) acceptPluginRuleTx(ctx context.Context, tx *sql.Tx, actor, project, id string, in CustomPatternInput, old *customPatternRow) (*CustomPattern, error) {
	seq := ids.NewEventSequencer()
	q := s.pluginRuleQueries(tx)
	org, err := s.projectOrgTx(ctx, tx, project)
	if err != nil {
		return nil, err
	}
	// THE FINAL SHAPE: the proposal's own pair, standalone, the flag on;
	// every body field optional (nil keeps the proposal's).
	messageRe, traceRe := old.MessageRe, old.TraceRe
	regexChanged := false
	if in.MessageRe != nil && *in.MessageRe != messageRe {
		messageRe = *in.MessageRe
		regexChanged = true
	}
	if in.TraceRe != nil && *in.TraceRe != traceRe {
		traceRe = *in.TraceRe
		regexChanged = true
	}
	if regexChanged {
		if err := validatePatternPair(messageRe, traceRe); err != nil {
			return nil, err
		}
		if dup, derr := s.dupActivePatternTx(ctx, tx, project, messageRe, traceRe, id); derr != nil {
			return nil, derr
		} else if dup != "" {
			return nil, conflict("an active custom pattern with this regex pair already exists (%s)", dup)
		}
	}
	mode := ModeReplace
	if in.Mode != nil && *in.Mode != "" {
		mode = *in.Mode
	}
	if mode != ModeReplace && mode != ModeSupplement {
		return nil, badReq("mode must be replace or supplement, got %q", mode)
	}
	autoMerge := true
	if in.AutoMerge != nil {
		autoMerge = *in.AutoMerge
	}
	target := ""
	if in.TargetDefectID != nil {
		target = strings.TrimSpace(*in.TargetDefectID)
	}
	priority := 0
	if in.Priority != nil {
		priority = *in.Priority
	}
	// THE 2x2 on the final shape (the create path's, verbatim).
	if target == "" {
		if in.AutoMerge != nil && autoMerge {
			return nil, badReq("auto_merge needs a signature reference (the target defect the matches merge into); a standalone pattern always attaches to its own pattern-born defect")
		}
		if mode == ModeSupplement {
			return nil, badReq("mode %q needs a signature reference: replace|supplement only apply WITH a ref (a standalone pattern's computed signature does not exist to replace)", mode)
		}
		autoMerge = true // the row's routing truth: a human's standalone attaches directly
	} else {
		if _, _, _, _, _, err := s.GetDefect(ctx, project, target); err != nil {
			return nil, err // the honest 404 (scope + standing boundary)
		}
	}
	if old.TargetDefectID != "" && target == "" {
		return nil, badReq("retargeting a referenced custom to standalone is not supported: no pattern-born defect exists for the hash (delete the pattern and create a fresh standalone instead)")
	}
	// THE EXACT BREADTH PREVIEW with its 409 (the create path's law).
	pv, err := s.previewPatternPair(ctx, project, messageRe, traceRe)
	if err != nil {
		return nil, err
	}
	if pv.NeedsConfirm && !in.ConfirmBreadth {
		return nil, &BreadthError{preview: pv}
	}
	now := nowMillis()
	// (1) THE LIFECYCLE LEAVES THE FENCE FIRST (A8): the compare-and-set
	// writes the human as created_by AND accepted_by, active 1.
	if n, err := q.AcceptPluginRule(ctx, actor, actor, &now, project, id); err != nil {
		return nil, fmt.Errorf("accept plugin rule: %w", err)
	} else if n != 1 {
		return nil, patternNotAProposal(id, "no longer a proposal")
	}
	// (2) The standalone's pattern-born defect: a regex edit rehashes
	// the existing one (the registry rewrite; occurrences keep their
	// links), then the create path's mint reuses it — reactivating a
	// voided one by a human's hand — or mints it for a proposal that
	// never had one.
	if regexChanged && old.TargetDefectID == "" && target == "" {
		if err := s.rehashPatternBornTx(ctx, tx, seq, actor, project, old.MessageRe, old.TraceRe, messageRe, traceRe); err != nil {
			return nil, err
		}
	}
	var applied customEditApplied
	if target == "" {
		if _, voided, err := s.mintPatternBornTx(ctx, tx, seq, actor, project, id, messageRe, traceRe, "", true); err != nil {
			return nil, err
		} else if voided {
			return nil, conflict("the pattern-born defect is voided") // unreachable with reactivate true; the gate is the merge's
		}
	} else {
		tgt, terr := s.defectTxVis(ctx, tx, project, target)
		if terr != nil {
			return nil, terr
		}
		if mode == ModeReplace {
			// THE GATE BEFORE THE NARROWING (the delegated save's ordering law).
			if _, err := s.setOverrideGateTx(ctx, tx, seq, actor, project, target, true, id); err != nil {
				return nil, err
			}
			applied, err = s.applyCustomNarrowingTx(ctx, tx, seq, tgt, messageRe, traceRe, autoMerge, actor)
			if err != nil {
				return nil, err
			}
		}
	}
	// (3) The body's columns, AFTER the compare-and-set (A8).
	var targetID any
	if target != "" {
		targetID = target
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE custom_patterns SET message_re = ?, trace_re = ?, target_defect_id = ?,
		     priority = ?, mode = ?, auto_merge = ?, updated_at = ?
		 WHERE id = ? AND project_id = ?`),
		messageRe, traceRe, targetID, priority, mode, boolToInt(autoMerge), now, id, project); err != nil {
		return nil, fmt.Errorf("accept custom pattern: %w", err)
	}
	// (4) The key's other contents superseded, their suggestions released.
	superseded, err := s.supersedePluginRuleSiblingsTx(ctx, tx, q, org, project, old.ProposedBy, old.RuleKey, old.ContentHash, actor)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "pattern.accept", "pattern:"+id, old.CustomPattern, map[string]any{
		"messageRe": messageRe, "traceRe": traceRe, "targetDefectId": target,
		"mode": mode, "autoMerge": autoMerge, "priority": priority,
		"superseded": superseded, "detached": applied.detached, "released": applied.released, "absorbed": applied.absorbed,
		"breadthConfirmed": in.ConfirmBreadth,
	})
	return s.GetCustomPattern(ctx, project, id)
}

// RevokePluginRule is the human's "never this content" (R-R10): any
// plugin-origin live-or-waiting row (proposed, auto_merged, accepted)
// becomes revoked with the kind human, the actor stamped; a live row
// runs the release pass first (a standalone's occurrences keep their
// links by the standalone-clear ruling) and its open suggestions are
// released in the same transaction (they stay open, candidate-less).
// 400 pattern-not-plugin-authored on an authored row; a second revoke
// is a no-op. A revoked content is a tombstone: the plugin's next
// spawn re-proposes it and the booking changes nothing.
func (s *Service) RevokePluginRule(ctx context.Context, actor, project, id, note string) error {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	q := s.pluginRuleQueries(tx)
	old, err := s.customPatternTx(ctx, tx, project, id)
	if err != nil {
		return err
	}
	if old.Lifecycle == LifecycleAuthored {
		return badReq("custom pattern %s is human-authored (pattern-not-plugin-authored): delete it instead", id)
	}
	if old.Lifecycle == LifecycleRevoked {
		return nil // a second revoke is a no-op
	}
	if old.Active {
		if _, err := s.releaseCustomTx(ctx, tx, seq, actor, old); err != nil {
			return err
		}
	}
	now := nowMillis()
	if n, err := q.RevokePluginRule(ctx, actor, &now, RevokedKindHuman, project, id); err != nil {
		return fmt.Errorf("revoke plugin rule: %w", err)
	} else if n != 1 {
		return nil // moved on under us (a raced revoke): nothing to do
	}
	defectID, err := s.pluginRuleDefectIDTx(ctx, tx, project, old.MessageRe, old.TraceRe, old.TargetDefectID)
	if err != nil {
		return err
	}
	if err := s.releasePluginRuleSuggestionsTx(ctx, q, project, []string{defectID}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "pattern.revoke", "pattern:"+id, old.CustomPattern, map[string]any{
		"lifecycle": LifecycleRevoked, "revokedKind": RevokedKindHuman, "note": note})
	return nil
}
