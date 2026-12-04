package triage

// plugin_rules_test.go — the oracles of openspec
// add-plugin-supplied-rules design 3 (the guards' table), zone T.
//
// TWO KINDS OF ORACLE, side by side. THE PASS-LEVEL ORACLES plant
// custom_patterns rows of a plugin's lifecycle BY HAND (the states the
// writers produce, reproduced directly, pattern-born defect included)
// and drive the consumer's own poll: the PASS is tested against rows
// in states, never against the writers — the fence, the gated cell,
// the load predicate and the running filter are the pass's, and a
// hand-planted `auto_merged` row at priority 100 is the fence's own
// case. THE WRITER-LEVEL ORACLES go through ProposePluginRules,
// SetPluginRuleOptIn, AcceptPluginRule and RevokePluginRule and read
// what they wrote.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/plugin"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// stubPluginHost is a PluginHost whose running answer is the test's
// (the interface's third implementer; the real double answers through
// the host's state machine, fakePluginHost through a snapshot — this
// one through a map).
type stubPluginHost struct{ running map[string]bool }

func (h *stubPluginHost) DetectorSnapshot() *plugin.DetectorSnapshot {
	return &plugin.DetectorSnapshot{}
}
func (h *stubPluginHost) DetectorProviders() []plugin.DetectorProvider { return nil }
func (h *stubPluginHost) SpawnEpoch(string) int64                      { return 1 }
func (h *stubPluginHost) IsPluginRunning(id string) bool               { return h.running[id] }

// seedPluginRule plants one custom_patterns row of a plugin's
// lifecycle by hand and, for a standalone, its pattern-born defect
// (the create path's mint, custom_patterns.go's INSERT mirrored: state
// new, category product, fingerprint the pattern hash, fp_type per
// the carrying column, match_source computed, message_key empty). It
// answers the pattern-born defect's id ("" for a ref'd row).
func (e *matchEnv) seedPluginRule(t *testing.T, id, pluginID, key, msgRe, traceRe, lifecycle string, active bool, priority int, target string) string {
	t.Helper()
	ctx := context.Background()
	now := nowMillis()
	proposedBy := ""
	if pluginID != "" {
		proposedBy = "plugin:" + pluginID
	}
	var targetID any
	if target != "" {
		targetID = target
	}
	act := 0
	if active {
		act = 1
	}
	if _, err := e.d.Write.ExecContext(ctx, `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, target_defect_id,
		priority, mode, auto_merge, created_by, created_at, updated_at, active, proposed_by, rule_key, content_hash, lifecycle)
		VALUES (?, 'p1', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, msgRe, traceRe, targetID, priority, ModeSupplement, 0, proposedBy, now, now, act, proposedBy, key, "h-"+key, lifecycle); err != nil {
		t.Fatalf("seed plugin rule %s: %v", id, err)
	}
	if target != "" {
		return ""
	}
	d := "dfc_" + id
	sigJSON, _ := json.Marshal(patternSignatureOf(msgRe, traceRe))
	if _, err := e.d.Write.ExecContext(ctx, `INSERT INTO defects (id, project_id, title, state, category, fingerprint, fp_type,
		signature, message_key, match_source, created_by, created_at, updated_at, occurrences)
		VALUES (?, 'p1', ?, ?, ?, ?, ?, ?, '', 'computed', ?, ?, ?, 0)`,
		d, firstPatternTitle(msgRe, traceRe), StateNew, CatProduct, patternFingerprintOf(msgRe, traceRe), patternFPType(msgRe, traceRe),
		string(sigJSON), proposedBy, now, now); err != nil {
		t.Fatalf("seed pattern-born defect for %s: %v", id, err)
	}
	return d
}

// GUARD 0: a proposal is inactive — it matches nothing, attaches
// nothing, suggests nothing. The row is planted with active = 1 ON
// PURPOSE: the writers' active = 0 is the second belt (the db surface
// test pins it); the lifecycle arm of the load predicate is the belt
// under test here, and it alone must keep the row out. Its pattern-born
// defect is planted beside it so a load would have something to route
// to: then the ladder's answer is the proof.
func TestPluginRuleProposedMatchesNothing(t *testing.T) {
	e := newMatchEnv(t)
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)
	pb := e.seedPluginRule(t, "cpt_proposed", "acme", "k1", `(?i)deadline\s+exceeded`, "", "proposed", true, 0, "")
	_ = pb
	e.seedResultFull(t, "r1", "c1", "failed", "Deadline exceeded after 30s", "at A (a.ts:1)")
	e.poll(t)
	// the ladder answered: nothing attached to the proposal's pattern-born defect
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, pb); got != 0 {
		t.Fatalf("a proposed rule must attach nothing: the pattern-born defect carries %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, pb); got != 0 {
		t.Fatalf("no link of any kind may land on a proposal's pattern-born defect: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE defect_id = ?`, pb); got != 0 {
		t.Fatalf("no suggestion may name a proposal's pattern-born defect: %d", got)
	}
	// the computed ladder's own answer for the shape: its own open fingerprint suggestion (candidate-less or computed), never the proposal's
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE kind = 'fingerprint' AND state = 'open' AND sample_message = ?`, "Deadline exceeded after 30s"); got != 1 {
		t.Fatalf("the ladder must answer the shape with its own open suggestion: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open' AND sample_message = ? AND (defect_id IS NULL OR defect_id <> ?)`, "Deadline exceeded after 30s", pb); got != 1 {
		t.Fatalf("that suggestion names anything but the proposal's pattern-born defect: %d", got)
	}
}

// GUARD 1: the priority fence. A human rule at -100 and an auto-merged
// rule at 100 match one failure: the human one answers, and the
// plugin's suggestion is not minted.
func TestPluginRuleFenceHumanFirst(t *testing.T) {
	e := newMatchEnv(t)
	// the plugin RUNNING: its row loads (no host = every plugin row silent, R-R6) and must lose by the ORDER BY alone
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)
	ctx := context.Background()
	human, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`boom\s+shared`),
		Priority:  intPtr(-100),
	})
	if err != nil {
		t.Fatal(err)
	}
	var humanPB string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT id FROM defects WHERE project_id = 'p1' AND fingerprint = ? AND fp_type = 'message'`,
		patternFingerprintOf(`boom\s+shared`, "")).Scan(&humanPB); err != nil {
		t.Fatalf("the human rule's pattern-born defect: %v", err)
	}
	pluginPB := e.seedPluginRule(t, "cpt_plugin100", "acme", "k1", `boom\s+shared\s+shape`, "", "auto_merged", true, 100, "")
	e.seedResultFull(t, "r1", "c1", "failed", "boom shared shape", "at Own.Code.first (code.ts:1)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, humanPB); got != 1 {
		t.Fatalf("the human rule answers whatever the priorities say: the human defect carries %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, pluginPB); got != 0 {
		t.Fatalf("the plugin rule attaches nothing under the fence: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE defect_id = ?`, pluginPB); got != 0 {
		t.Fatalf("the plugin's suggestion is not minted when a human rule answers: %d", got)
	}
	_ = human
}

// GUARD 3: the confirm gate stays. A failure matching an auto-merged
// rule AND carrying a computed fingerprint: the computed match lands,
// ONE open suggestion names the pattern-born defect, no custom link,
// no match on the pattern-born defect.
func TestPluginRuleAutoMergedSuggestsNeverAttaches(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	msg, trace := "boom shared shape", "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)
	// the shape's computed defect: a first failure, its suggestion confirmed
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("harness: the shape's first failure must open a suggestion")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msg)
	pluginPB := e.seedPluginRule(t, "cpt_merged", "acme", "k1", `boom\s+shared`, "", "auto_merged", true, 0, "")
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'match'`, d1.ID); got != 1 {
		t.Fatalf("the computed match link must land on the computed defect: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ?`, pluginPB); got != 0 {
		t.Fatalf("no link of any kind may land on the pattern-born defect: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open' AND defect_id = ?`, pluginPB); got != 1 {
		t.Fatalf("exactly one open suggestion names the pattern-born defect: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open' AND defect_id = ? AND proposed_by = 'custom' AND confidence = 'medium'`, pluginPB); got != 1 {
		t.Fatalf("the suggestion is the custom tier's, medium confidence: %d", got)
	}
}

// GUARD 4's running half: a stub host answering false for the plugin:
// its auto_merged row does not load (no suggestion, no attach), and the
// row is unchanged.
func TestPluginRuleSilentWhenPluginNotRunning(t *testing.T) {
	e := newMatchEnv(t)
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": false}})
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)
	pluginPB := e.seedPluginRule(t, "cpt_silent", "acme", "k1", `boom\s+silent`, "", "auto_merged", true, 0, "")
	e.seedResultFull(t, "r1", "c1", "failed", "boom silent shape", "at Quiet (q.ts:1)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, pluginPB); got != 0 {
		t.Fatalf("a not-running plugin's rule attaches nothing: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE defect_id = ?`, pluginPB); got != 0 {
		t.Fatalf("a not-running plugin's rule suggests nothing: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = 'cpt_silent' AND lifecycle = 'auto_merged' AND active = 1`); got != 1 {
		t.Fatalf("the row is unchanged (silence is a read, never a write): %d", got)
	}
	// the ladder's own answer: the shape's open suggestion, candidate-less
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE kind = 'fingerprint' AND state = 'open' AND sample_message = ? AND defect_id IS NULL`, "boom silent shape"); got != 1 {
		t.Fatalf("the ladder answers the shape alone: %d", got)
	}
}

// --- the writer-level helpers ----------------------------------------------

// prop is one proposal of a test answer.
func prop(key, messageRe, traceRe string) plugin.RuleProposal {
	return plugin.RuleProposal{Key: key, MessageRe: messageRe, TraceRe: traceRe}
}

// ensureP1 seeds the test project the way seedResultFull does when no
// result seeded it yet (the writer-level oracles write before any
// failure).
func (e *matchEnv) ensureP1(t *testing.T) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, nowMillis()); err != nil {
		t.Fatal(err)
	}
}

// p1Org answers the test project's org (the booking's tenant stamp).
func (e *matchEnv) p1Org(t *testing.T) string {
	t.Helper()
	e.ensureP1(t)
	var org string
	if err := e.d.Read.QueryRowContext(context.Background(), `SELECT org_id FROM projects WHERE id = 'p1'`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	return org
}

// book books one answer for the plugin into p1.
func (e *matchEnv) book(t *testing.T, pluginID string, rules ...plugin.RuleProposal) PluginRuleBooking {
	t.Helper()
	b, err := e.svc.ProposePluginRules(context.Background(), "p1", e.p1Org(t), pluginID, rules)
	if err != nil {
		t.Fatalf("book %s: %v", pluginID, err)
	}
	return b
}

// optIn flips the switch.
func (e *matchEnv) optIn(t *testing.T, pluginID string, on bool) PluginRuleOptInOut {
	t.Helper()
	e.ensureP1(t)
	out, err := e.svc.SetPluginRuleOptIn(context.Background(), "admin", "p1", pluginID, on)
	if err != nil {
		t.Fatalf("opt-in %s=%v: %v", pluginID, on, err)
	}
	return out
}

// ruleRow is one custom_patterns row as the oracles read it.
type ruleRow struct {
	lifecycle, createdBy, acceptedBy, proposedBy, revokedBy, revokedKind, target, mode string
	active, autoMerge, priority                                                        int
	acceptedAt                                                                         *int64
}

func (e *matchEnv) rule(t *testing.T, id string) ruleRow {
	t.Helper()
	var r ruleRow
	var target string
	if err := e.d.Read.QueryRowContext(context.Background(), `SELECT lifecycle, active, created_by, accepted_by, proposed_by, revoked_by, revoked_kind,
		COALESCE(target_defect_id,''), mode, auto_merge, priority, accepted_at FROM custom_patterns WHERE id = ?`, id).Scan(
		&r.lifecycle, &r.active, &r.createdBy, &r.acceptedBy, &r.proposedBy, &r.revokedBy, &r.revokedKind, &target, &r.mode, &r.autoMerge, &r.priority, &r.acceptedAt); err != nil {
		t.Fatalf("rule %s: %v", id, err)
	}
	r.target = target
	return r
}

// ruleID answers the row id of a plugin's key (its one live-or-waiting
// content, or the only row).
func (e *matchEnv) ruleID(t *testing.T, pluginID, key string) string {
	t.Helper()
	var id string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT id FROM custom_patterns WHERE project_id = 'p1' AND proposed_by = ? AND rule_key = ? ORDER BY created_at DESC, id DESC LIMIT 1`,
		"plugin:"+pluginID, key).Scan(&id); err != nil {
		t.Fatalf("rule %s/%s: %v", pluginID, key, err)
	}
	return id
}

// patternBorn answers the pattern-born defect's id for a pair ("" = none).
func (e *matchEnv) patternBorn(t *testing.T, messageRe, traceRe string) string {
	t.Helper()
	var id string
	err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT id FROM defects WHERE project_id = 'p1' AND fingerprint = ? AND fp_type = ?`,
		patternFingerprintOf(messageRe, traceRe), patternFPType(messageRe, traceRe)).Scan(&id)
	if err != nil {
		return ""
	}
	return id
}

// auditRow is one audit_log row.
type auditRow struct {
	actor, target, newValue string
}

// audits reads the audit_log rows of one action, oldest first.
func (e *matchEnv) audits(t *testing.T, action string) []auditRow {
	t.Helper()
	rows, err := e.d.Read.QueryContext(context.Background(),
		`SELECT actor, target, new_value FROM audit_log WHERE action = ? ORDER BY created_at, id`, action)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []auditRow
	for rows.Next() {
		var a auditRow
		if err := rows.Scan(&a.actor, &a.target, &a.newValue); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// auditField answers a field of the i-th row's after-snapshot.
func auditField(t *testing.T, a auditRow, field string) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(a.newValue), &m); err != nil {
		t.Fatalf("audit new_value %q: %v", a.newValue, err)
	}
	return fmt.Sprint(m[field])
}

// auditRec captures the after-commit rows (the human path's hook).
type auditRec struct{ rows []auditRow }

func (r *auditRec) of(action string) []auditRow {
	var out []auditRow
	for _, a := range r.rows {
		if strings.Contains(a.target, action) || action == "" {
			out = append(out, a)
		}
	}
	return out
}

// capturedAudit wires the hook and answers the recorder.
func (e *matchEnv) capturedAudit(t *testing.T) *auditRec {
	t.Helper()
	rec := &auditRec{}
	e.svc.Audit = func(_ context.Context, actor, action, target string, _, after any) {
		rec.rows = append(rec.rows, auditRow{actor: actor, target: action + " " + target, newValue: boundAuditJSON(after)})
	}
	return rec
}

// sug is one suggestion row of a shape.
type sug struct {
	state, defectID, proposedBy, confidence, resolution string
	occurrences                                         int64
}

// suggestion reads the shape's suggestion row (by sample message).
func (e *matchEnv) suggestion(t *testing.T, sampleMessage string) sug {
	t.Helper()
	var s sug
	var defectID string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT state, COALESCE(defect_id,''), COALESCE(proposed_by,''), COALESCE(confidence,''), COALESCE(resolution,''), occurrences
		 FROM triage_suggestions WHERE project_id = 'p1' AND kind = 'fingerprint' AND sample_message = ? ORDER BY first_seen_at DESC, id DESC LIMIT 1`,
		sampleMessage).Scan(&s.state, &defectID, &s.proposedBy, &s.confidence, &s.resolution, &s.occurrences); err != nil {
		t.Fatalf("suggestion %q: %v", sampleMessage, err)
	}
	s.defectID = defectID
	return s
}

// openNaming answers how many OPEN suggestions name the defect.
func (e *matchEnv) openNaming(t *testing.T, defectID string) int64 {
	t.Helper()
	return e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open' AND defect_id = ?`, defectID)
}

// apiCode answers the API error's status and code ("" when err is nil).
func apiCode(err error) string {
	var apiErr *ingest.APIError
	if errors.As(err, &apiErr) {
		return fmt.Sprintf("%d %s", apiErr.Status, apiErr.Code)
	}
	return ""
}

// GUARD 2 (the writer): a merged rule is standalone by construction —
// the merged row has a NULL target, supplement, the flag 0, the plugin
// as created_by, and its pattern-born defect exists; a PROPOSAL mints
// no defect and writes no link (off by default: nothing merges).
func TestPluginRuleAutoMergeIsStandalone(t *testing.T) {
	e := newMatchEnv(t)
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	rules := []plugin.RuleProposal{
		prop("k1", `(?i)deadline\s+exceeded`, ""),
		prop("k2", ``, `at Paid\.Pay\(.*timeout`),
		prop("k3", `(?i)disk\s+full`, `at Disk\.write`),
	}
	b := e.book(t, "acme", rules...)
	if b.New != 3 || b.Merged != 0 || !b.Changed {
		t.Fatalf("off by default (three inserts are the change): %+v", b)
	}
	for i, r := range rules {
		id := e.ruleID(t, "acme", r.Key)
		row := e.rule(t, id)
		if row.lifecycle != "proposed" {
			t.Fatalf("rule %s must land proposed: %+v", r.Key, row)
		}
		if row.active != 0 || row.createdBy != "plugin:acme" || row.proposedBy != "plugin:acme" {
			t.Fatalf("a proposal is inactive with the plugin as its provenance: %+v", row)
		}
		if pb := e.patternBorn(t, r.MessageRe, r.TraceRe); pb != "" {
			t.Fatalf("a proposal mints no defect (%s minted %s)", r.Key, pb)
		}
		_ = i
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action = 'pattern.propose'`); got != 1 {
		t.Fatalf("the landing booking writes one summary row: %d", got)
	}
	// ON: every waiting proposal merges, fenced
	out := e.optIn(t, "acme", true)
	if out.Merged != 3 || out.Skipped != 0 || out.Superseded != 0 {
		t.Fatalf("the flip: %+v", out)
	}
	for _, r := range rules {
		id := e.ruleID(t, "acme", r.Key)
		row := e.rule(t, id)
		if row.lifecycle != "auto_merged" || row.active != 1 || row.target != "" || row.mode != ModeSupplement || row.autoMerge != 0 || row.priority != 0 {
			t.Fatalf("the merged row is the fenced cell: %+v", row)
		}
		if row.createdBy != "plugin:acme" || row.proposedBy != "plugin:acme" || row.acceptedBy != "admin" {
			t.Fatalf("the merged row keeps the plugin as author, the admin as accepter: %+v", row)
		}
		pb := e.patternBorn(t, r.MessageRe, r.TraceRe)
		if pb == "" {
			t.Fatalf("the merged rule's pattern-born defect must exist (%s)", r.Key)
		}
		if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed' AND state = 'new' AND created_by = 'plugin:acme'`, pb); got != 1 {
			t.Fatalf("the pattern-born defect: computed, new, the plugin's: %d", got)
		}
	}
	// the API view carries the nine fields
	items, err := e.svc.ListCustomPatterns(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("list: %d", len(items))
	}
	for _, it := range items {
		if it.Lifecycle != "auto_merged" || it.ProposedBy != "plugin:acme" || it.RuleKey == "" || it.ContentHash != contentHashOf(it.MessageRe, it.TraceRe) || it.AcceptedBy != "admin" || it.AcceptedAt == nil || it.RevokedKind != "" {
			t.Fatalf("the nine fields: %+v", it)
		}
	}
}

// GUARD 0b: accepting records the human as the author; the row's
// pattern-born defect exists in the same transaction; pattern.accept
// follows the commit.
func TestPluginRuleAcceptRecordsTheAuthor(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	rec := e.capturedAudit(t)
	e.book(t, "acme", prop("k1", `(?i)deadline\s+exceeded`, ""))
	id := e.ruleID(t, "acme", "k1")
	p, err := e.svc.AcceptPluginRule(ctx, "developer", "p1", id, CustomPatternInput{})
	if err != nil {
		t.Fatal(err)
	}
	row := e.rule(t, id)
	if row.lifecycle != "accepted" || row.createdBy != "developer" || row.acceptedBy != "developer" || row.proposedBy != "plugin:acme" || row.active != 1 {
		t.Fatalf("accept is authorship: %+v", row)
	}
	if p.Lifecycle != "accepted" || p.CreatedBy != "developer" || p.ProposedBy != "plugin:acme" {
		t.Fatalf("the answer: %+v", p)
	}
	// a human's standalone attaches directly: the flag is the create path's law
	if row.target != "" || row.autoMerge != 1 || row.mode != ModeReplace {
		t.Fatalf("the accepted standalone is a HUMAN standalone (flag on): %+v", row)
	}
	if pb := e.patternBorn(t, `(?i)deadline\s+exceeded`, ""); pb == "" {
		t.Fatal("the accepted standalone's pattern-born defect must exist")
	}
	rows := rec.of("pattern.accept")
	if len(rows) != 1 || rows[0].actor != "developer" || !strings.HasSuffix(rows[0].target, "pattern:"+id) {
		t.Fatalf("pattern.accept after commit, the human: %+v", rows)
	}
	// an accepted row is a human's: the accept verb on it is the edit (today's path); an authored row refuses
	if _, err := e.svc.AcceptPluginRule(ctx, "developer", "p1", id, CustomPatternInput{Priority: intPtr(5)}); err != nil {
		t.Fatalf("the accept verb on an accepted row is its edit: %v", err)
	}
	if row := e.rule(t, id); row.priority != 5 || row.lifecycle != "accepted" || row.createdBy != "developer" {
		t.Fatalf("the edit lands, the author stays: %+v", row)
	}
	h, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`human\s+rule`)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.AcceptPluginRule(ctx, "developer", "p1", h.ID, CustomPatternInput{})
	if code := apiCode(err); code != "409 pattern-not-a-proposal" {
		t.Fatalf("an authored row: %q", code)
	}
	if _, err = e.svc.AcceptPluginRule(ctx, "developer", "p1", "dfc_nope", CustomPatternInput{}); apiCode(err) != "404 custom pattern-not-found" {
		t.Fatalf("an unknown id: %q", apiCode(err))
	}
}

// THE PIN: a human's standalone still attaches directly (the flag
// forced on at the create; the switch's first arm keeps it).
func TestPluginRuleHumanStandaloneStillAttaches(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.book(t, "acme", prop("k1", `boom\s+human`, ""))
	e.optIn(t, "acme", true)
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+human\s+shape`)})
	if err != nil {
		t.Fatal(err)
	}
	if !p.AutoMerge || !p.Standalone {
		t.Fatalf("the create forces a standalone's flag on: %+v", p)
	}
	e.seedResultFull(t, "r1", "c1", "failed", "boom human shape", "at H (h.ts:1)")
	e.poll(t)
	var humanPB string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT id FROM defects WHERE project_id = 'p1' AND fingerprint = ?`, patternFingerprintOf(`boom\s+human\s+shape`, "")).Scan(&humanPB); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, humanPB); got != 1 {
		t.Fatalf("the human standalone attaches directly: %d", got)
	}
	pluginPB := e.patternBorn(t, `boom\s+human`, "")
	if got := e.openNaming(t, pluginPB); got != 0 {
		t.Fatalf("the plugin rule loses to the human rule that answers first: %d", got)
	}
}

// GUARD 4 (OFF): three merged rules, OFF: all three revoked optin_off,
// three pattern.revoke rows (system), their open suggestions RELEASED
// (still open, candidate-less, none naming the three), none loads; an
// accepted row and a second plugin's rows untouched.
func TestPluginRuleOptInOffRevokesEveryMergedRule(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true, "beta": true}})
	shapes := [][2]string{{"alpha boom", "at A (a.ts:1)"}, {"beta boom", "at B (b.ts:1)"}, {"gamma boom", "at C (c.ts:1)"}}
	rules := []plugin.RuleProposal{prop("k1", `alpha\s+boom`, ""), prop("k2", `beta\s+boom`, ""), prop("k3", `gamma\s+boom`, ""), prop("k4", `delta\s+boom`, "")}
	e.book(t, "acme", rules...)
	e.optIn(t, "acme", true)
	// a human accepted k4; a second plugin's rule is merged beside
	accepted := e.ruleID(t, "acme", "k4")
	if _, err := e.svc.AcceptPluginRule(ctx, "developer", "p1", accepted, CustomPatternInput{}); err != nil {
		t.Fatal(err)
	}
	// FIX ROUND 1 (the code review of record, item 5): guard 4's
	// per-plugin isolation at the booking — plugin B books while only
	// plugin A's switch is ON: B's rows stay proposed (red under a switch
	// read that ignores plugin_id).
	e.book(t, "beta", prop("b1", `omega\s+boom`, ""))
	if row := e.rule(t, e.ruleID(t, "beta", "b1")); row.lifecycle != "proposed" || row.active != 0 {
		t.Fatalf("a booking under ANOTHER plugin's switch merges nothing: %+v", row)
	}
	e.optIn(t, "beta", true)
	// three shapes fail: three open suggestions name the three pattern-born defects
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	for i, sh := range shapes {
		e.seedResultFull(t, fmt.Sprintf("r%d", i+1), fmt.Sprintf("c%d", i+1), "failed", sh[0], sh[1])
	}
	e.poll(t)
	pbs := make([]string, 0, 3)
	for _, r := range rules[:3] {
		pb := e.patternBorn(t, r.MessageRe, r.TraceRe)
		if got := e.openNaming(t, pb); got != 1 {
			t.Fatalf("before OFF: one open suggestion names %s: %d", pb, got)
		}
		pbs = append(pbs, pb)
	}
	rec := e.capturedAudit(t)
	out := e.optIn(t, "acme", false)
	if out.Revoked != 3 {
		t.Fatalf("the OFF: %+v", out)
	}
	for _, r := range rules[:3] {
		row := e.rule(t, e.ruleID(t, "acme", r.Key))
		if row.lifecycle != "revoked" || row.revokedKind != "optin_off" || row.active != 0 || row.revokedBy != "system" {
			t.Fatalf("OFF revokes every merged rule: %+v", row)
		}
	}
	if row := e.rule(t, accepted); row.lifecycle != "accepted" || row.active != 1 {
		t.Fatalf("an accepted row is a human's: untouched: %+v", row)
	}
	if row := e.rule(t, e.ruleID(t, "beta", "b1")); row.lifecycle != "auto_merged" || row.active != 1 {
		t.Fatalf("a second plugin's rows untouched: %+v", row)
	}
	revokes := e.audits(t, "pattern.revoke")
	if len(revokes) != 3 {
		t.Fatalf("three pattern.revoke rows: %d", len(revokes))
	}
	for _, a := range revokes {
		if a.actor != "system" || auditField(t, a, "revokedKind") != "optin_off" {
			t.Fatalf("the switch's revocations: %+v", a)
		}
	}
	for _, pb := range pbs {
		if got := e.openNaming(t, pb); got != 0 {
			t.Fatalf("after OFF no open suggestion names %s: %d", pb, got)
		}
	}
	for _, sh := range shapes {
		s := e.suggestion(t, sh[0])
		if s.state != "open" || s.defectID != "" || s.proposedBy != "" || s.confidence != "" {
			t.Fatalf("released %v: still open, candidate-less: %+v", sh, s)
		}
	}
	if rows := rec.of("pattern.opt_in"); len(rows) != 1 || auditField(t, rows[0], "revoked") != "3" || rows[0].actor != "admin" {
		t.Fatalf("pattern.opt_in names three revoked: %+v", rows)
	}
	// none loads again: a later failure of a shape answers without the rule
	e.seedResultFull(t, "r9", "c9", "failed", shapes[0][0], shapes[0][1])
	e.poll(t)
	for _, pb := range pbs {
		if got := e.openNaming(t, pb); got != 0 {
			t.Fatalf("none of the three loads again: %d", got)
		}
	}
	if s := e.suggestion(t, shapes[0][0]); s.occurrences != 2 || s.state != "open" {
		t.Fatalf("the released row is bumped and stays open: %+v", s)
	}
}

// GUARD 4 (ON): two waiting of two keys, ON: both merged, two
// pattern.auto_merge rows naming the admin as accepted_by.
func TestPluginRuleOptInOnMergesTheWaiting(t *testing.T) {
	e := newMatchEnv(t)
	e.book(t, "acme", prop("k1", `alpha\s+boom`, ""), prop("k2", `beta\s+boom`, ""))
	out := e.optIn(t, "acme", true)
	if out.Merged != 2 || out.Skipped != 0 || out.Superseded != 0 {
		t.Fatalf("the ON: %+v", out)
	}
	rows := e.audits(t, "pattern.auto_merge")
	if len(rows) != 2 {
		t.Fatalf("two pattern.auto_merge rows: %d", len(rows))
	}
	for _, a := range rows {
		if a.actor != "plugin:acme" || auditField(t, a, "acceptedBy") != "admin" || !strings.HasPrefix(a.target, "pattern:") {
			t.Fatalf("the merge's row: %+v", a)
		}
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE proposed_by = 'plugin:acme' AND lifecycle = 'auto_merged'`); got != 2 {
		t.Fatalf("both merged: %d", got)
	}
	if row := e.rule(t, e.ruleID(t, "acme", "k1")); row.acceptedBy != "admin" || row.acceptedAt == nil {
		t.Fatalf("accepted_by the admin, stamped: %+v", row)
	}
}

// GUARD 4 (ON, one live content per key): two waiting contents of ONE
// key, ON: the newest merges, the other is revoked superseded; the
// counts say one merged and one superseded.
func TestPluginRuleOptInOnMergesTheNewestContentPerKey(t *testing.T) {
	e := newMatchEnv(t)
	e.book(t, "acme", prop("k", `alpha\s+one`, ""))
	time.Sleep(2 * time.Millisecond)
	e.book(t, "acme", prop("k", `alpha\s+two`, ""))
	newest := e.ruleID(t, "acme", "k")
	var older string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT id FROM custom_patterns WHERE proposed_by = 'plugin:acme' AND rule_key = 'k' AND id <> ?`, newest).Scan(&older); err != nil {
		t.Fatal(err)
	}
	out := e.optIn(t, "acme", true)
	if out.Merged != 1 || out.Superseded != 1 || out.Skipped != 0 {
		t.Fatalf("one merged, one superseded: %+v", out)
	}
	if row := e.rule(t, newest); row.lifecycle != "auto_merged" {
		t.Fatalf("the newest merges: %+v", row)
	}
	if row := e.rule(t, older); row.lifecycle != "revoked" || row.revokedKind != "superseded" || row.active != 0 {
		t.Fatalf("the other is superseded: %+v", row)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE project_id = 'p1' AND fingerprint = ?`, patternFingerprintOf(`alpha\s+one`, "")); got != 0 {
		t.Fatalf("the superseded content mints nothing: %d", got)
	}
	if rows := e.audits(t, "pattern.revoke"); len(rows) != 1 || auditField(t, rows[0], "revokedKind") != "superseded" || rows[0].actor != "system" {
		t.Fatalf("one supersede row, the system's (the switch's supersede): %+v", rows)
	}
}

// R-R8 gate a: a proposal whose pair an active human rule holds — the
// booking commits for the whole project, the row stays proposed,
// counted in the ON answer and in the summary row of a booking that
// changed a row; a later spawn of the same answer writes nothing. The
// reverse: a human create of a pair an active plugin row holds is 409.
func TestPluginRuleMergeSkipsAHeldPair(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.ensureP1(t)
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`held\s+pair`)}); err != nil {
		t.Fatal(err)
	}
	e.optIn(t, "acme", true)
	b := e.book(t, "acme", prop("held", `held\s+pair`, ""), prop("free", `free\s+pair`, ""))
	if b.New != 2 || b.Merged != 1 || b.HeldPairs != 1 || !b.Changed {
		t.Fatalf("the booking commits whole, the held pair skipped and counted: %+v", b)
	}
	if row := e.rule(t, e.ruleID(t, "acme", "held")); row.lifecycle != "proposed" || row.active != 0 {
		t.Fatalf("the held pair stays proposed: %+v", row)
	}
	if row := e.rule(t, e.ruleID(t, "acme", "free")); row.lifecycle != "auto_merged" {
		t.Fatalf("the other rule merged: %+v", row)
	}
	summaries := e.audits(t, "pattern.propose")
	if len(summaries) != 1 || auditField(t, summaries[0], "heldPairs") != "1" || auditField(t, summaries[0], "merged") != "1" {
		t.Fatalf("the summary counts the skip it met: %+v", summaries)
	}
	// the reverse: a human create of the pair an active plugin row holds
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`free\s+pair`)}); apiCode(err) != "409 conflict" {
		t.Fatalf("the reverse is the create path's own 409: %q", apiCode(err))
	}
	// a later spawn of the same answer: nothing lands, nothing merges, no summary row
	b2 := e.book(t, "acme", prop("held", `held\s+pair`, ""), prop("free", `free\s+pair`, ""))
	if b2.Changed || b2.New != 0 || b2.Merged != 0 || b2.Remerged != 0 || b2.HeldPairs != 1 {
		t.Fatalf("the later spawn: %+v", b2)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action = 'pattern.propose'`); got != 1 {
		t.Fatalf("no second summary row: %d", got)
	}
	// the ON answer always counts it (OFF first: the flip's skip count is the ON's; the OFF revokes the merged one and the ON re-merges nothing — a revoked row comes back at the next BOOKING, R-R6)
	e.optIn(t, "acme", false)
	if out := e.optIn(t, "acme", true); out.Merged != 0 || out.Skipped != 1 || out.Revoked != 0 {
		t.Fatalf("the flip's answer always counts the skip: %+v", out)
	}
}

// R-R8 gate b: the pattern hash's defect is invalid (a human voided it):
// the row stays proposed, counted in the ON answer and in the summary
// row when one is written, the defect still invalid; a later accept
// reactivates it.
func TestPluginRuleAutoMergeNeverReactivatesAVoidedDefect(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.ensureP1(t)
	// a human rule with the pair once existed and was deleted; its pattern-born defect, voided, lives on
	h, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`voided\s+hash`)})
	if err != nil {
		t.Fatal(err)
	}
	pb := e.patternBorn(t, `voided\s+hash`, "")
	if err := e.svc.DeleteCustomPattern(ctx, "human", "p1", h.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE defects SET state = 'invalid' WHERE id = ?`, pb); err != nil {
		t.Fatal(err)
	}
	// the booking with the switch ON: the row lands (a change), the merge skips
	e.optIn(t, "acme", true)
	b := e.book(t, "acme", prop("k", `voided\s+hash`, ""))
	if b.New != 1 || b.Merged != 0 || b.Voided != 1 || !b.Changed {
		t.Fatalf("the booking: %+v", b)
	}
	id := e.ruleID(t, "acme", "k")
	if row := e.rule(t, id); row.lifecycle != "proposed" || row.active != 0 {
		t.Fatalf("the row stays proposed: %+v", row)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'invalid'`, pb); got != 1 {
		t.Fatal("the defect must still read invalid: the auto-merge never writes defects.state")
	}
	if rows := e.audits(t, "pattern.propose"); len(rows) != 1 || auditField(t, rows[0], "voided") != "1" {
		t.Fatalf("the summary counts the voided skip: %+v", rows)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action = 'pattern.auto_merge'`); got != 0 {
		t.Fatalf("no merge row without a merge: %d", got)
	}
	// the ON flip's answer always counts it too (OFF first: the flip's skip count is the ON's)
	e.optIn(t, "acme", false)
	if out := e.optIn(t, "acme", true); out.Merged != 0 || out.Skipped != 1 {
		t.Fatalf("the flip's answer counts the skip: %+v", out)
	}
	// a later ACCEPT reactivates it (a human's hand)
	if _, err := e.svc.AcceptPluginRule(ctx, "developer", "p1", id, CustomPatternInput{}); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'new'`, pb); got != 1 {
		t.Fatalf("a later accept reactivates the pattern-born defect: %d", got)
	}
	if row := e.rule(t, id); row.lifecycle != "accepted" {
		t.Fatalf("accepted: %+v", row)
	}
}

// GUARD 5: N merges, N rows, actor plugin:<id>, accepted_by the admin —
// written IN the merge's transaction (the rows exist with NO
// after-commit hook wired); a booking that fails after a merge leaves
// no auto_merged row and no pattern.auto_merge row.
func TestPluginRuleAutoMergeWritesItsAuditRow(t *testing.T) {
	e := newMatchEnv(t)
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `alpha\s+boom`, ""), prop("k2", `beta\s+boom`, ""), prop("k3", `gamma\s+boom`, ""))
	rows := e.audits(t, "pattern.auto_merge")
	if len(rows) != 3 {
		t.Fatalf("N merges, N rows (s.Audit is nil here — the rows are the transaction's): %d", len(rows))
	}
	for _, a := range rows {
		if a.actor != "plugin:acme" || auditField(t, a, "acceptedBy") != "admin" {
			t.Fatalf("the merge's row: %+v", a)
		}
	}
	// the abort: the second rule of the answer does not compile — the
	// booking refuses after its first rule merged in-tx, and nothing lands
	summariesBefore := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action = 'pattern.propose'`)
	_, err := e.svc.ProposePluginRules(context.Background(), "p1", e.p1Org(t), "acme",
		[]plugin.RuleProposal{prop("k4", `delta\s+boom`, ""), prop("k5", `(`, "")})
	if code := apiCode(err); code != "400 bad-request" {
		t.Fatalf("the booking refuses the bad rule: %q %v", code, err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE rule_key IN ('k4','k5')`); got != 0 {
		t.Fatalf("an aborted booking lands no row: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE fingerprint = ?`, patternFingerprintOf(`delta\s+boom`, "")); got != 0 {
		t.Fatalf("the aborted merge's pattern-born defect vanished with the transaction: %d", got)
	}
	if got := len(e.audits(t, "pattern.auto_merge")); got != 3 {
		t.Fatalf("the aborted merge's row vanished with the transaction: %d rows", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action = 'pattern.propose'`); got != summariesBefore {
		t.Fatalf("no summary row for the aborted booking: %d before, %d after", summariesBefore, got)
	}
}

// R-R8 gate c: with the switch ON, booking content B of a key whose
// content A is auto_merged merges B and revokes A as superseded, A's
// suggestions released (still open, candidate-less); a key missing from
// a later answer changes nothing.
func TestPluginRuleMergeSupersedesTheKeysOtherContents(t *testing.T) {
	e := newMatchEnv(t)
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k", `alpha\s+one`, ""), prop("keep", `zeta\s+rule`, ""))
	a := e.ruleID(t, "acme", "k")
	aPB := e.patternBorn(t, `alpha\s+one`, "")
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.seedResultFull(t, "r1", "c1", "failed", "alpha one boom", "at A (a.ts:1)")
	e.poll(t)
	if got := e.openNaming(t, aPB); got != 1 {
		t.Fatalf("A's rule suggests on A's pattern-born defect: %d", got)
	}
	time.Sleep(2 * time.Millisecond)
	b := e.book(t, "acme", prop("k", `alpha\s+two`, ""), prop("keep", `zeta\s+rule`, ""))
	if b.Merged != 1 || b.Superseded != 1 || b.New != 1 || !b.Changed {
		t.Fatalf("B merges, A is superseded: %+v", b)
	}
	bID := e.ruleID(t, "acme", "k")
	if bID == a {
		t.Fatal("B is a new row")
	}
	if row := e.rule(t, a); row.lifecycle != "revoked" || row.revokedKind != "superseded" || row.active != 0 {
		t.Fatalf("A superseded: %+v", row)
	}
	if row := e.rule(t, bID); row.lifecycle != "auto_merged" || row.active != 1 {
		t.Fatalf("B merged: %+v", row)
	}
	if s := e.suggestion(t, "alpha one boom"); s.state != "open" || s.defectID != "" || s.proposedBy != "" || s.confidence != "" {
		t.Fatalf("A's suggestion released: still open, candidate-less: %+v", s)
	}
	if rows := e.audits(t, "pattern.revoke"); len(rows) != 1 || auditField(t, rows[0], "revokedKind") != "superseded" || rows[0].target != "pattern:"+a {
		t.Fatalf("A's supersede row: %+v", rows)
	}
	// the summary counts the supersede
	if rows := e.audits(t, "pattern.propose"); len(rows) != 2 || auditField(t, rows[1], "superseded") != "1" {
		t.Fatalf("the summary counts one superseded: %+v", rows)
	}
	// a key missing from a later answer changes nothing
	b2 := e.book(t, "acme", prop("k", `alpha\s+two`, ""))
	if b2.Changed {
		t.Fatalf("nothing changes: %+v", b2)
	}
	if row := e.rule(t, e.ruleID(t, "acme", "keep")); row.lifecycle != "auto_merged" {
		t.Fatalf("the key missing from the answer stays live: %+v", row)
	}
}

// GUARD 2 (the hand-written path adopts): a human merges the defect a
// merged rule's pattern-born defect is; the row reads accepted,
// created_by the actor, the re-point lands, the merge commits.
func TestPluginRuleMergeRepointAdopts(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k", `repoint\s+shape`, ""))
	id := e.ruleID(t, "acme", "k")
	x := e.patternBorn(t, `repoint\s+shape`, "")
	// a signature-less survivor, created by hand: the broaden skips (target-patternless)
	s, err := e.svc.CreateDefect(ctx, "human", "p1", "the survivor", CatProduct, "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.svc.MergeDefects(ctx, "human", "p1", x, s.ID, "", false)
	if err != nil {
		t.Fatalf("the merge must commit (the adoption keeps it atomic): %v", err)
	}
	if res.Reason != "target-patternless" || res.Broadened {
		t.Fatalf("the merge's shape: %+v", res)
	}
	row := e.rule(t, id)
	if row.lifecycle != "accepted" || row.createdBy != "human" || row.acceptedBy != "human" || row.target != s.ID || row.active != 1 {
		t.Fatalf("the re-point adopted the row for the human, then landed: %+v", row)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = ? AND target_defect_id = ? AND lifecycle = 'auto_merged'`, id, s.ID); got != 0 {
		t.Fatalf("no auto_merged row carries a target (the CHECK would have refused it): %d", got)
	}
	rows := e.audits(t, "pattern.accept")
	if len(rows) != 1 || rows[0].actor != "human" || auditField(t, rows[0], "via") != "merge-repoint" {
		t.Fatalf("a pattern.accept row naming the path: %+v", rows)
	}
}

// GUARD 2 (the two per-defect verbs never reach a merged row). Leg 1:
// the PUT on the merged rule's pattern-born defect X: the merged row's
// own pair answers 409 through the duplicate probe; a different pair
// answers 200 with a NEW human replace custom targeting X and X's gate
// set; the auto_merged row is byte-identical after each. Leg 2 (after
// leg 1, so X carries the gate): the DELETE on X deletes exactly leg
// 1's human custom and clears the gate; the row is byte-identical. Leg
// 3: merge X into a signature-less survivor — the re-point adopts the
// row — and the PUT on the survivor rewrites that accepted row (the new
// pair, replace) whose created_by is the human.
func TestPluginRuleOverrideVerbsNeverReachAMergedRow(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k", `override\s+shape`, ""))
	id := e.ruleID(t, "acme", "k")
	x := e.patternBorn(t, `override\s+shape`, "")
	byteIdentical := func(when string) {
		t.Helper()
		var lifecycle, createdBy, mode, target string
		var active, autoMerge int
		if err := e.d.Read.QueryRowContext(ctx, `SELECT lifecycle, created_by, mode, COALESCE(target_defect_id,''), active, auto_merge FROM custom_patterns WHERE id = ?`, id).
			Scan(&lifecycle, &createdBy, &mode, &target, &active, &autoMerge); err != nil {
			t.Fatalf("%s: the auto_merged row must still exist, byte-identical: %v", when, err)
		}
		if lifecycle != "auto_merged" || createdBy != "plugin:acme" || mode != ModeSupplement || target != "" || active != 1 || autoMerge != 0 {
			t.Fatalf("%s: the auto_merged row must be byte-identical: lifecycle=%s created_by=%s mode=%s target=%q active=%d auto_merge=%d", when, lifecycle, createdBy, mode, target, active, autoMerge)
		}
		if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = ? AND message_re = 'override\s+shape' AND trace_re = '' AND priority = 0`, id); got != 1 {
			t.Fatalf("%s: the pair and priority untouched: %d", when, got)
		}
	}
	// Leg 1: the PUT on X
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", x, `override\s+shape`, "", ""); apiCode(err) != "409 conflict" {
		t.Fatalf("leg 1, the own pair: the duplicate probe answers 409, got %q", apiCode(err))
	}
	byteIdentical("leg 1, after the own pair")
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", x, `override\s+other`, "", ""); err != nil {
		t.Fatalf("leg 1, a different pair: 200, got %v", err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE target_defect_id = ? AND active = 1 AND mode = 'replace' AND created_by = 'human' AND id <> ?`, x, id); got != 1 {
		t.Fatalf("leg 1: a NEW human replace custom targets X: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'override'`, x); got != 1 {
		t.Fatalf("leg 1: X's gate set: %d", got)
	}
	byteIdentical("leg 1, after the different pair")
	// Leg 2: the DELETE on X
	if _, err := e.svc.ClearPatternOverride(ctx, "human", "p1", x, ""); err != nil {
		t.Fatalf("leg 2: the DELETE answers 200, got %v", err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE target_defect_id = ?`, x); got != 0 {
		t.Fatalf("leg 2: exactly leg 1's custom is gone: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed'`, x); got != 1 {
		t.Fatalf("leg 2: the gate cleared: %d", got)
	}
	byteIdentical("leg 2")
	// Leg 3: the chain
	s, err := e.svc.CreateDefect(ctx, "human", "p1", "the survivor", CatProduct, "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.svc.MergeDefects(ctx, "human", "p1", x, s.ID, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Reason != "target-patternless" {
		t.Fatalf("a signature-less survivor: the broaden skips: %+v", res)
	}
	row := e.rule(t, id)
	if row.lifecycle != "accepted" || row.createdBy != "human" || row.target != s.ID {
		t.Fatalf("leg 3: the re-point adopted the row: %+v", row)
	}
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", s.ID, `survivor\s+pair`, "", ""); err != nil {
		t.Fatalf("leg 3: the PUT on the survivor rewrites the adopted row: %v", err)
	}
	row = e.rule(t, id)
	if row.lifecycle != "accepted" || row.createdBy != "human" || row.mode != ModeReplace || row.target != s.ID || row.active != 1 {
		t.Fatalf("leg 3: the adopted row rewritten: %+v", row)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = ? AND message_re = 'survivor\s+pair'`, id); got != 1 {
		t.Fatalf("leg 3: the new pair: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE target_defect_id = ?`, s.ID); got != 1 {
		t.Fatalf("leg 3: exactly one custom targets the survivor: %d", got)
	}
}

// R-R10 (an edit adopts): a PATCH on an auto_merged rule is the accept
// with the edits — the human the author; a PATCH on a proposed or
// revoked row answers 409 pattern-not-a-proposal.
func TestPluginRuleEditAdopts(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.ensureP1(t)
	e.book(t, "acme", prop("k", `edit\s+me`, ""), prop("p", `proposed\s+stays`, ""), prop("r", `revoked\s+stays`, ""))
	// a human rule holds p's pair: p stays proposed when the switch turns on
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`proposed\s+stays`)}); err != nil {
		t.Fatal(err)
	}
	e.optIn(t, "acme", true)
	merged := e.ruleID(t, "acme", "k")
	proposed := e.ruleID(t, "acme", "p")
	if row := e.rule(t, proposed); row.lifecycle != "proposed" {
		t.Fatalf("harness: p stays proposed (held): %+v", row)
	}
	if err := e.svc.RevokePluginRule(ctx, "developer", "p1", e.ruleID(t, "acme", "r"), "no"); err != nil {
		t.Fatal(err)
	}
	revoked := e.ruleID(t, "acme", "r")
	p, err := e.svc.UpdateCustomPattern(ctx, "developer", "p1", merged, CustomPatternInput{MessageRe: strPtr(`edit\s+me\s+now`)})
	if err != nil {
		t.Fatalf("the edit adopts: %v", err)
	}
	if p.Lifecycle != "accepted" || p.CreatedBy != "developer" || p.MessageRe != `edit\s+me\s+now` || p.ProposedBy != "plugin:acme" {
		t.Fatalf("the edit's answer: %+v", p)
	}
	if got := e.patternBorn(t, `edit\s+me\s+now`, ""); got == "" {
		t.Fatal("the standalone edit rehashed the pattern-born defect")
	}
	for _, id := range []string{proposed, revoked} {
		_, err := e.svc.UpdateCustomPattern(ctx, "developer", "p1", id, CustomPatternInput{MessageRe: strPtr(`nope`)})
		if code := apiCode(err); code != "409 pattern-not-a-proposal" {
			t.Fatalf("PATCH on %s: %q", id, code)
		}
	}
	if row := e.rule(t, proposed); row.lifecycle != "proposed" || row.createdBy != "plugin:acme" {
		t.Fatalf("the proposed row is untouched: %+v", row)
	}
}

// R-R8 (idempotent): the same event booked twice writes one row set
// and one summary row; the second booking writes nothing over a
// persistent skip either.
func TestPluginRuleReproposalIsIdempotent(t *testing.T) {
	e := newMatchEnv(t)
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.ensureP1(t)
	if _, err := e.svc.CreateCustomPattern(context.Background(), "human", "p1", CustomPatternInput{MessageRe: strPtr(`held\s+pair`)}); err != nil {
		t.Fatal(err)
	}
	e.optIn(t, "acme", true)
	answer := []plugin.RuleProposal{prop("k1", `alpha\s+boom`, ""), prop("k2", `beta\s+boom`, ""), prop("held", `held\s+pair`, "")}
	b1 := e.book(t, "acme", answer...)
	if b1.New != 3 || b1.Merged != 2 || b1.HeldPairs != 1 || !b1.Changed {
		t.Fatalf("the first booking: %+v", b1)
	}
	rowsBefore := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE proposed_by = 'plugin:acme'`)
	b2 := e.book(t, "acme", answer...)
	if b2.Changed || b2.New != 0 || b2.Merged != 0 || b2.Remerged != 0 || b2.HeldPairs != 1 {
		t.Fatalf("the second booking writes nothing: %+v", b2)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE proposed_by = 'plugin:acme'`); got != rowsBefore {
		t.Fatalf("one row set: %d then %d", rowsBefore, got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action IN ('pattern.propose', 'pattern.auto_merge')`); got != 3 {
		t.Fatalf("one summary row and two merge rows, once: %d", got)
	}
}

// R-R10: accepting content B of key K revokes content A.
func TestPluginRuleSupersededOnAccept(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.book(t, "acme", prop("k", `alpha\s+one`, ""))
	time.Sleep(2 * time.Millisecond)
	e.book(t, "acme", prop("k", `alpha\s+two`, ""))
	b := e.ruleID(t, "acme", "k")
	var a string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT id FROM custom_patterns WHERE proposed_by = 'plugin:acme' AND rule_key = 'k' AND id <> ?`, b).Scan(&a); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.AcceptPluginRule(ctx, "developer", "p1", b, CustomPatternInput{}); err != nil {
		t.Fatal(err)
	}
	if row := e.rule(t, b); row.lifecycle != "accepted" || row.createdBy != "developer" {
		t.Fatalf("B accepted: %+v", row)
	}
	if row := e.rule(t, a); row.lifecycle != "revoked" || row.revokedKind != "superseded" || row.active != 0 || row.revokedBy != "developer" {
		t.Fatalf("A superseded by the accept: %+v", row)
	}
	// FIX ROUND 1 (the code review of record, item 7b): the sibling's
	// pattern.revoke row carries the row's revoked_by as its actor (the
	// accepting human), as R-R7 names: the human, or system for the switch.
	if rows := e.audits(t, "pattern.revoke"); len(rows) != 1 || rows[0].actor != "developer" || !strings.HasSuffix(rows[0].target, "pattern:"+a) {
		t.Fatalf("the superseded sibling's pattern.revoke row: actor the accepting human, got %+v", rows)
	}
}

// R-R8 (the tombstone): a human-revoked content re-proposed stays
// revoked; the booking changes nothing and writes no row.
func TestPluginRuleTombstoneStaysRevoked(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k", `never\s+again`, ""))
	id := e.ruleID(t, "acme", "k")
	if err := e.svc.RevokePluginRule(ctx, "developer", "p1", id, "never this"); err != nil {
		t.Fatal(err)
	}
	if row := e.rule(t, id); row.lifecycle != "revoked" || row.revokedKind != "human" || row.revokedBy != "developer" || row.active != 0 {
		t.Fatalf("the human revoke: %+v", row)
	}
	if err := e.svc.RevokePluginRule(ctx, "developer", "p1", id, "again"); err != nil {
		t.Fatalf("a second revoke is a no-op: %v", err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action = 'pattern.propose'`); got != 1 {
		t.Fatalf("harness: one summary so far: %d", got)
	}
	b := e.book(t, "acme", prop("k", `never\s+again`, ""))
	if b.Changed || b.Tombstones != 1 || b.Merged != 0 || b.Remerged != 0 {
		t.Fatalf("the tombstone: %+v", b)
	}
	if row := e.rule(t, id); row.lifecycle != "revoked" || row.revokedKind != "human" {
		t.Fatalf("still revoked: %+v", row)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action IN ('pattern.propose', 'pattern.auto_merge')`); got != 2 {
		t.Fatalf("no row written over a tombstone: %d", got)
	}
	// a superseded content is a tombstone too
	e.book(t, "acme", prop("k2", `other\s+content`, ""))
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action = 'pattern.propose'`); got != 2 {
		t.Fatalf("harness: the k2 booking's summary: %d", got)
	}
	b3 := e.book(t, "acme", prop("k2", `other\s+content`, ""), prop("k", `never\s+again`, ""))
	if b3.Changed || b3.Tombstones != 1 {
		t.Fatalf("still nothing: %+v", b3)
	}
}

// R-R8 (the cap): a project holds 60 live rows and the plugin answers
// 100 new rules: 40 land, the summary counts 60 refused by the cap; a
// later spawn of the same answer writes no row.
func TestPluginRuleCapHolds(t *testing.T) {
	e := newMatchEnv(t)
	var first, next []plugin.RuleProposal
	for i := 0; i < 60; i++ {
		first = append(first, prop(fmt.Sprintf("seed%02d", i), fmt.Sprintf(`seed\s+%02d`, i), ""))
	}
	for i := 0; i < 100; i++ {
		next = append(next, prop(fmt.Sprintf("rule%03d", i), fmt.Sprintf(`rule\s+%03d`, i), ""))
	}
	e.book(t, "acme", first...)
	b := e.book(t, "acme", next...)
	if b.New != 40 || b.CapRefused != 60 || !b.Changed {
		t.Fatalf("the cap: %+v", b)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE proposed_by = 'plugin:acme'`); got != 100 {
		t.Fatalf("100 live-or-waiting rows: %d", got)
	}
	if rows := e.audits(t, "pattern.propose"); len(rows) != 2 || auditField(t, rows[1], "capRefused") != "60" || auditField(t, rows[1], "new") != "40" {
		t.Fatalf("the summary counts the refusals: %+v", rows)
	}
	b2 := e.book(t, "acme", next...)
	if b2.Changed || b2.CapRefused != 60 || b2.New != 0 {
		t.Fatalf("a later spawn of the same answer writes nothing: %+v", b2)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM audit_log WHERE action = 'pattern.propose'`); got != 2 {
		t.Fatalf("no third summary row: %d", got)
	}
	// the re-merge of a switch-revoked row is a live row again: the cap holds it too
	e.optIn(t, "acme", false)
	e.optIn(t, "acme", true)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE proposed_by = 'plugin:acme' AND lifecycle IN ('proposed','auto_merged','accepted')`); got != 100 {
		t.Fatalf("still 100 live-or-waiting (the OFF/ON cycle re-merged nothing: every row was proposed): %d", got)
	}
}

// GUARD 3 (the bound, honest): a `.*` rule merged and N distinct
// failure shapes: N open suggestions name the pattern-born defect,
// shapes already attached included; the switch OFF: 0 open NAME it and
// the N shapes' rows are still open, candidate-less; a later failure of
// a released MISS shape leaves its row OPEN and candidate-less; a human
// rule's confirm gate created after OFF on a released miss shape
// refills its candidate; a later failure of a released ATTACHED shape
// resolves its row. Red under a sticky dismiss on both legs.
func TestPluginRuleSuggestionsBoundByShape(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	// the attached shape's computed defect BEFORE the rule exists: its
	// first failure's candidate-less suggestion, confirmed (after the merge
	// every suggestion would name the rule's pattern-born defect)
	e.seedResultFull(t, "r0", "c0", "failed", "attached shape", "at D (d.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("star", `.*`, ""))
	p := e.patternBorn(t, `.*`, "")
	if p == "" {
		t.Fatal("the merged rule's pattern-born defect")
	}
	// N = 3 distinct shapes fail while the rule is on: two misses and the attached one
	shapes := []struct{ msg, trace string }{
		{"miss one", "at M1 (m.ts:1)"},
		{"miss two", "at M2 (m.ts:1)"},
		{"attached shape", "at D (d.ts:1)"},
	}
	for i, sh := range shapes {
		e.seedResultFull(t, fmt.Sprintf("r%d", i+1), fmt.Sprintf("c%d", i+1), "failed", sh.msg, sh.trace)
	}
	e.poll(t)
	if got := e.openNaming(t, p); got != int64(len(shapes)) {
		t.Fatalf("N shapes, N open suggestions name the pattern-born defect (the attached shape included): %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, p); got != 0 {
		t.Fatalf("nothing attaches to the pattern-born defect: %d", got)
	}
	for _, sh := range shapes {
		if s := e.suggestion(t, sh.msg); s.state != "open" || s.defectID != p || s.proposedBy != "custom" || s.confidence != ConfidenceMedium {
			t.Fatalf("before OFF: %+v → %+v", sh, s)
		}
	}
	// OFF
	e.optIn(t, "acme", false)
	if got := e.openNaming(t, p); got != 0 {
		t.Fatalf("after OFF: 0 open suggestions name the pattern-born defect: %d", got)
	}
	for _, sh := range shapes {
		if s := e.suggestion(t, sh.msg); s.state != "open" || s.defectID != "" || s.proposedBy != "" || s.confidence != "" {
			t.Fatalf("after OFF: the shape's row still open, candidate-less, never dismissed: %+v → %+v", sh, s)
		}
	}
	// later failures (ids that sort AFTER r9: the outbox cursor is a string)
	// a later failure of a released MISS shape: the row stays OPEN and candidate-less
	e.seedResultFull(t, "r9", "c9", "failed", "miss one", "at M1 (m.ts:1)")
	e.poll(t)
	if s := e.suggestion(t, "miss one"); s.state != "open" || s.defectID != "" || s.occurrences != 2 {
		t.Fatalf("the released MISS shape's later failure: open, candidate-less, bumped: %+v", s)
	}
	// a human rule's confirm gate created after OFF on the released miss shape refills its candidate
	// (its target a hand-made defect: gating D itself would abandon D's own computed shape)
	gate, err := e.svc.CreateDefect(ctx, "human", "p1", "the gate holder", CatProduct, "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`miss\s+one`), TargetDefectID: strPtr(gate.ID), AutoMerge: boolPtr(false)}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "ra", "ca", "failed", "miss one", "at M1 (m.ts:1)")
	e.poll(t)
	if s := e.suggestion(t, "miss one"); s.state != "open" || s.defectID == "" || s.defectID == p || s.proposedBy != "custom" {
		t.Fatalf("the human gate refills the candidate (never the plugin's): %+v", s)
	}
	// a later failure of the released ATTACHED shape resolves its row to the attached defect
	d := e.defectByTitle(t, "attached shape")
	e.seedResultFull(t, "rb", "cb", "failed", "attached shape", "at D (d.ts:1)")
	e.poll(t)
	if s := e.suggestion(t, "attached shape"); s.state != "confirmed" || s.defectID != d.ID {
		t.Fatalf("the released ATTACHED shape's later failure resolves its row: %+v (want defect %s)", s, d.ID)
	}
}

// --- the code review of record, round 1 (FIX-FIRST): the fix round's pins ---------

// ITEM 1 (guards 1 and 3): the adoption honours the body's `active`.
// PATCH {"active": false} on an auto_merged row adopts it INACTIVE —
// accepted, the human the author, a human standalone's cell — releases
// the confirm-gate suggestions the rule had minted, and nothing
// attaches: a matching failure resolves as it would with the rule off.
// RED on the reviewed tree: the accept never read in.Active, the
// compare-and-set wrote active 1 and the body's UPDATE wrote the
// standalone's flag on — a fenced, suggest-only plugin regex became an
// attaching, ladder-suppressing tier-0 rule by the standard toggle.
func TestPluginRuleEditAdoptsHonoursActive(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `boom\s+toggled`, ""))
	id := e.ruleID(t, "acme", "k1")
	pb := e.patternBorn(t, `boom\s+toggled`, "")
	if pb == "" {
		t.Fatal("harness: the merged rule's pattern-born defect")
	}
	// one matching failure while the rule is on: the confirm gate's suggestion
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.seedResultFull(t, "r1", "c1", "failed", "boom toggled one", "at A (a.ts:1)")
	e.poll(t)
	if got := e.openNaming(t, pb); got != 1 {
		t.Fatalf("harness: one open suggestion names the pattern-born defect before the PATCH: %d", got)
	}
	p, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(false)})
	if err != nil {
		t.Fatalf("PATCH {active:false} on an auto_merged row: %v", err)
	}
	row := e.rule(t, id)
	if row.lifecycle != "accepted" || row.createdBy != "human" || row.acceptedBy != "human" || row.active != 0 {
		t.Fatalf("the adoption honours the body: accepted, the human the author, INACTIVE: %+v (answer %+v)", row, p)
	}
	if row.target != "" || row.autoMerge != 1 || row.mode != ModeReplace {
		t.Fatalf("an inactive HUMAN standalone (the create path's cell): %+v", row)
	}
	if !p.Standalone || p.Active || p.Lifecycle != "accepted" {
		t.Fatalf("the answer: %+v", p)
	}
	// the rule is off: its confirm-gate suggestions are released (the OFF's and the revoke's release law)
	if got := e.openNaming(t, pb); got != 0 {
		t.Fatalf("a switched-off adopted rule leaves no open suggestion naming its pattern-born defect: %d", got)
	}
	if s := e.suggestion(t, "boom toggled one"); s.state != "open" || s.defectID != "" || s.proposedBy != "" || s.confidence != "" {
		t.Fatalf("released: still open, candidate-less: %+v", s)
	}
	// nothing attaches
	e.seedResultFull(t, "r2", "c2", "failed", "boom toggled two", "at B (b.ts:2)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, pb); got != 0 {
		t.Fatalf("a switched-off adopted rule attaches nothing: %d links on its pattern-born defect", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open' AND defect_id = ?`, pb); got != 0 {
		t.Fatalf("an inactive rule mints no confirm-gate suggestion either: %d", got)
	}
	// and back on: the human standalone attaches directly
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r3", "c3", "failed", "boom toggled three", "at C (c.ts:3)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'`, pb); got != 1 {
		t.Fatalf("switched back on, the human standalone attaches directly: %d match links", got)
	}
}

// ITEM 2: ONE final-shape law for the create and the accept. Leg 1: a
// proposal whose pair an active human rule holds (the switch skipped
// it, R-R8 gate a) cannot be accepted as it stands — the pair dedup's
// 409 naming the holder, never the pair index's raw 500. Leg 2: the
// same accept with an edited, unique pair answers 200 (the human
// rescues the proposal) and the holder's rule and defect are untouched.
// Leg 3: a `proposed` row never owned its old hash's pattern-born
// defect — an accept-with-edit rehashes nothing, so a human rule's
// defect on the ORIGINAL hash stays where it is and the accepted row
// mints its own on the final pair.
func TestPluginRuleAcceptRunsTheFinalShapeLaw(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.ensureP1(t)
	held, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+held`)})
	if err != nil {
		t.Fatal(err)
	}
	heldPB := e.patternBorn(t, `boom\s+held`, "")
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `boom\s+held`, ""))
	id := e.ruleID(t, "acme", "k1")
	if row := e.rule(t, id); row.lifecycle != "proposed" || row.active != 0 {
		t.Fatalf("harness: the held pair stays proposed: %+v", row)
	}
	// Leg 1: the accept as proposed — the dedup's 409, naming the holder
	_, err = e.svc.AcceptPluginRule(ctx, "developer", "p1", id, CustomPatternInput{})
	if code := apiCode(err); code != "409 conflict" || !strings.Contains(err.Error(), held.ID) {
		t.Fatalf("leg 1: the accept of a held proposal answers the pair dedup's 409 naming the holder, got %q (%v)", code, err)
	}
	if row := e.rule(t, id); row.lifecycle != "proposed" || row.active != 0 || row.createdBy != "plugin:acme" {
		t.Fatalf("leg 1: the refused accept leaves the row proposed: %+v", row)
	}
	if got := e.audits(t, "pattern.accept"); len(got) != 0 {
		t.Fatalf("leg 1: no accept row over a refusal: %+v", got)
	}
	// Leg 2: the same accept with an edited, unique pair
	p, err := e.svc.AcceptPluginRule(ctx, "developer", "p1", id, CustomPatternInput{MessageRe: strPtr(`held\s+rescued`)})
	if err != nil {
		t.Fatalf("leg 2: the accept with an edited unique pair: %v", err)
	}
	row := e.rule(t, id)
	if p.Lifecycle != "accepted" || p.CreatedBy != "developer" || p.MessageRe != `held\s+rescued` || !p.Active {
		t.Fatalf("leg 2: the rescued proposal: %+v", p)
	}
	if row.lifecycle != "accepted" || row.createdBy != "developer" || row.acceptedBy != "developer" || row.active != 1 || row.proposedBy != "plugin:acme" {
		t.Fatalf("leg 2: the stored row: %+v", row)
	}
	if pb := e.patternBorn(t, `held\s+rescued`, ""); pb == "" || pb == heldPB {
		t.Fatalf("leg 2: the accepted row's pattern-born defect on the FINAL pair: %q (the holder's is %s)", pb, heldPB)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = ? AND message_re = 'boom\s+held' AND lifecycle = 'authored' AND active = 1`, held.ID); got != 1 {
		t.Fatalf("leg 2: the holder is untouched: %d", got)
	}
	if got := e.patternBorn(t, `boom\s+held`, ""); got != heldPB {
		t.Fatalf("leg 2: the holder's pattern-born defect is untouched: %q, was %s", got, heldPB)
	}
	// Leg 3: a proposal whose ORIGINAL pair's pattern-born defect is a human rule's
	human, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+steal`)})
	if err != nil {
		t.Fatal(err)
	}
	_ = human
	humanPB := e.patternBorn(t, `boom\s+steal`, "")
	if humanPB == "" {
		t.Fatal("harness: the human rule's pattern-born defect")
	}
	e.book(t, "acme", prop("k2", `boom\s+steal`, ""))
	id2 := e.ruleID(t, "acme", "k2")
	if row := e.rule(t, id2); row.lifecycle != "proposed" {
		t.Fatalf("harness: k2 stays proposed (its pair is held): %+v", row)
	}
	if _, err := e.svc.AcceptPluginRule(ctx, "developer", "p1", id2, CustomPatternInput{MessageRe: strPtr(`zap\s+other`)}); err != nil {
		t.Fatalf("leg 3: the accept with an edit: %v", err)
	}
	if row := e.rule(t, id2); row.lifecycle != "accepted" || row.createdBy != "developer" {
		t.Fatalf("leg 3: the accepted row: %+v", row)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = ? AND message_re = 'zap\s+other' AND trace_re = '' AND active = 1`, id2); got != 1 {
		t.Fatalf("leg 3: the stored row carries the FINAL pair: %d", got)
	}
	if got := e.patternBorn(t, `boom\s+steal`, ""); got != humanPB {
		t.Fatalf("leg 3: the accept's edit moved ANOTHER rule's pattern-born defect off its hash (the probe answers %q, was %s)", got, humanPB)
	}
	if got := e.patternBorn(t, `zap\s+other`, ""); got == "" || got == humanPB {
		t.Fatalf("leg 3: the accepted row's NEW pair owns its own defect: %q", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = ? AND message_re = 'boom\s+steal' AND lifecycle = 'authored' AND active = 1`, human.ID); got != 1 {
		t.Fatalf("leg 3: the human rule is untouched: %d", got)
	}
}

// ITEM 4: the revoke's refusal of a human's rule answers the CODE the
// spec (R-R10) and the web's isNotPluginAuthored read —
// pattern-not-plugin-authored — not bad-request with the code buried
// in the message.
func TestPluginRuleRevokeRefusesAnAuthoredRowByCode(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.ensureP1(t)
	h, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`human\s+rule`)})
	if err != nil {
		t.Fatal(err)
	}
	err = e.svc.RevokePluginRule(ctx, "developer", "p1", h.ID, "no")
	if code := apiCode(err); code != "400 pattern-not-plugin-authored" {
		t.Fatalf("revoke on an authored row: %q, want 400 pattern-not-plugin-authored (%v)", code, err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = ? AND lifecycle = 'authored' AND active = 1`, h.ID); got != 1 {
		t.Fatalf("the authored row stands: %d", got)
	}
}

// ITEM 7a: the pattern.opt_in row audits the switch as it WAS, read
// inside the flip's transaction before the upsert — an ON→ON PUT
// records true→true, an OFF→OFF false→false, never a fabricated
// "!on → on".
func TestPluginRuleOptInAuditReadsTheSwitchBeforeTheFlip(t *testing.T) {
	e := newMatchEnv(t)
	type flip struct {
		before, after map[string]any
	}
	var rows []flip
	e.svc.Audit = func(_ context.Context, _, action, _ string, before, after any) {
		if action != "pattern.opt_in" {
			return
		}
		b, _ := before.(map[string]any)
		a, _ := after.(map[string]any)
		rows = append(rows, flip{before: b, after: a})
	}
	e.optIn(t, "acme", true)
	e.optIn(t, "acme", true)
	e.optIn(t, "acme", false)
	e.optIn(t, "acme", false)
	want := [][2]bool{{false, true}, {true, true}, {true, false}, {false, false}}
	if len(rows) != len(want) {
		t.Fatalf("one pattern.opt_in row per flip: %d", len(rows))
	}
	for i, w := range want {
		if rows[i].before == nil || rows[i].after == nil || rows[i].before["autoMerge"] != w[0] || rows[i].after["autoMerge"] != w[1] {
			t.Fatalf("flip %d: autoMerge %v → %v, want %v → %v", i+1, rows[i].before, rows[i].after, w[0], w[1])
		}
	}
}

// ITEM 3 (guard 4 on Postgres): the OFF serializes with a booking in
// flight. On Postgres (READ COMMITTED, a write pool of more than one
// connection) a booking that read the switch ON and merged a row,
// uncommitted, was invisible to an OFF beside it: the switch read OFF
// and the row stayed auto_merged and active. The booking's FIRST
// statement now locks the project's opt-in row (a portable no-op
// UPDATE), so a flip waits for a booking in flight and sees its rows.
// PINNED with the row lock held by the test: the booking must WAIT for
// it (on the reviewed tree it runs to its commit), the OFF queues
// behind the booking, and after both commit the switch reads OFF and
// the row the booking merged is revoked optin_off. Skips when docker
// is unavailable.
func TestPluginRuleOffWaitsForABookingOnPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — the OFF/booking serialization pin skipped (SQLite's single writer serializes the two): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`); err != nil {
		t.Fatal(err)
	}
	var org string
	if err := d.Read.QueryRowContext(ctx, `SELECT org_id FROM projects WHERE id = 'p1'`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	svc := NewService(d, DefaultSettings())
	if _, err := svc.SetPluginRuleOptIn(ctx, "admin", "p1", "acme", true); err != nil {
		t.Fatal(err)
	}
	// the test holds the opt-in row's lock
	t0, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = t0.Rollback() }()
	var on int
	if err := t0.QueryRowContext(ctx, `SELECT auto_merge FROM plugin_rule_optins WHERE project_id = $1 AND plugin_id = $2 FOR UPDATE`, "p1", "acme").Scan(&on); err != nil || on != 1 {
		t.Fatalf("the switch ON, locked by the test: %d %v", on, err)
	}
	// a backend waiting for a row lock: the booking's no-op UPDATE waits
	// on the holder's transactionid, the OFF's ON CONFLICT upsert on the
	// tuple lock first — both shapes count
	waiters := func() int {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM pg_locks WHERE locktype IN ('transactionid', 'tuple') AND NOT granted`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// the booking: it must wait for the lock
	type booked struct {
		b   PluginRuleBooking
		err error
	}
	bookCh := make(chan booked, 1)
	go func() {
		b, err := svc.ProposePluginRules(ctx, "p1", org, "acme", []plugin.RuleProposal{prop("k1", `boom\s+race`, "")})
		bookCh <- booked{b, err}
	}()
	deadline := time.Now().Add(15 * time.Second)
	for waiters() < 1 {
		select {
		case r := <-bookCh:
			t.Fatalf("the booking committed while the opt-in row was locked: it never serialized on the switch (%+v, %v)", r.b, r.err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the booking never waited for the opt-in row's lock")
		}
		time.Sleep(20 * time.Millisecond)
	}
	// the OFF: it queues behind the booking (both wait on the test's lock)
	type flipped struct {
		out PluginRuleOptInOut
		err error
	}
	offCh := make(chan flipped, 1)
	go func() {
		out, err := svc.SetPluginRuleOptIn(ctx, "admin", "p1", "acme", false)
		offCh <- flipped{out, err}
	}()
	deadline = time.Now().Add(15 * time.Second)
	for waiters() < 2 {
		select {
		case r := <-offCh:
			t.Fatalf("the OFF committed while the opt-in row was locked: %v (%+v)", r.err, r.out)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("the OFF never queued behind the booking; the backends: %s", pgBackends(t, ctx, d))
		}
		time.Sleep(20 * time.Millisecond)
	}
	// release: the booking goes first, the OFF after it
	if err := t0.Commit(); err != nil {
		t.Fatal(err)
	}
	rb := <-bookCh
	if rb.err != nil {
		t.Fatalf("the booking: %v", rb.err)
	}
	if rb.b.New != 1 || rb.b.Merged != 1 || !rb.b.Changed {
		t.Fatalf("the booking merged under the ON it read: %+v", rb.b)
	}
	ro := <-offCh
	if ro.err != nil {
		t.Fatalf("the OFF: %v", ro.err)
	}
	if ro.out.Revoked != 1 {
		t.Fatalf("the OFF sees the row the booking merged and revokes it: %+v", ro.out)
	}
	var id string
	if err := d.Read.QueryRowContext(ctx, `SELECT id FROM custom_patterns WHERE project_id = 'p1' AND proposed_by = 'plugin:acme' AND rule_key = 'k1'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	row, err := svc.GetCustomPattern(ctx, "p1", id)
	if err != nil {
		t.Fatal(err)
	}
	if row.Lifecycle != LifecycleRevoked || row.RevokedKind != RevokedKindOptInOff || row.Active || row.RevokedBy != ActorSystem {
		t.Fatalf("no row merged under ON survives the OFF: %+v", row)
	}
	var after int
	if err := d.Read.QueryRowContext(ctx, `SELECT auto_merge FROM plugin_rule_optins WHERE project_id = 'p1' AND plugin_id = 'acme'`).Scan(&after); err != nil || after != 0 {
		t.Fatalf("the switch reads OFF: %d %v", after, err)
	}
}

// pgBackends renders the container's other backends with their wait
// events — the failure-path evidence of the serialization pin (which
// backend waited on what).
func pgBackends(t *testing.T, ctx context.Context, d *db.DB) string {
	t.Helper()
	rows, err := d.Read.QueryContext(ctx, `SELECT pid, state, COALESCE(wait_event_type, ''), COALESCE(wait_event, ''), left(query, 60)
		FROM pg_stat_activity WHERE datname = current_database() AND pid <> pg_backend_pid() ORDER BY pid`)
	if err != nil {
		return err.Error()
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var pid int
		var state, waitType, waitEvent, query string
		if err := rows.Scan(&pid, &state, &waitType, &waitEvent, &query); err != nil {
			return err.Error()
		}
		out = append(out, fmt.Sprintf("pid=%d state=%s wait=%s/%s q=%q", pid, state, waitType, waitEvent, query))
	}
	if err := rows.Err(); err != nil {
		out = append(out, "rows: "+err.Error())
	}
	return strings.Join(out, " | ")
}

// ITEM 1, the release on an EDITED switch-off (the code review, round
// 2, item 1): an auto_merged row adopted with an edited pair AND
// switched off in ONE body releases the confirm-gate suggestions its
// pattern-born defect had minted. RED on the fix round's tree: the
// release looked the defect up by the OLD hash, after the rehash had
// moved it onto the final pair, found nothing and released nothing.
func TestPluginRuleEditAndOffReleasesTheRehashedDefectsSuggestions(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `boom\s+toggled`, ""))
	id := e.ruleID(t, "acme", "k1")
	pb := e.patternBorn(t, `boom\s+toggled`, "")
	if pb == "" {
		t.Fatal("harness: the merged rule's pattern-born defect")
	}
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.seedResultFull(t, "r1", "c1", "failed", "boom toggled one", "at A (a.ts:1)")
	e.poll(t)
	if got := e.openNaming(t, pb); got != 1 {
		t.Fatalf("harness: one open suggestion names the pattern-born defect before the PATCH: %d", got)
	}
	// the edit and the switch-off in ONE body
	p, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(false), MessageRe: strPtr(`boom\s+toggled\s+edited`)})
	if err != nil {
		t.Fatalf("PATCH {active:false, messageRe} on an auto_merged row: %v", err)
	}
	row := e.rule(t, id)
	if row.lifecycle != "accepted" || row.createdBy != "human" || row.active != 0 || p.MessageRe != `boom\s+toggled\s+edited` {
		t.Fatalf("the adopted row: accepted, the human the author, INACTIVE, the FINAL pair: %+v (answer %+v)", row, p)
	}
	if got := e.patternBorn(t, `boom\s+toggled\s+edited`, ""); got != pb {
		t.Fatalf("harness: the pattern-born defect followed the edit (the same id): %q, was %s", got, pb)
	}
	if got := e.openNaming(t, pb); got != 0 {
		t.Fatalf("an edited, switched-off adopted rule leaves no open suggestion naming its pattern-born defect: %d", got)
	}
	if s := e.suggestion(t, "boom toggled one"); s.state != "open" || s.defectID != "" || s.proposedBy != "" || s.confidence != "" {
		t.Fatalf("released: still open, candidate-less: %+v", s)
	}
}

// ITEM 3, the OTHER order on Postgres (the code review, round 2, item
// 2): the OFF queues for the opt-in row's lock FIRST, the booking
// behind it; released, the OFF commits first and the booking reads the
// switch OFF and merges nothing. Pins that the booking's lock is its
// FIRST statement, BEFORE its switch read: with the lock below the
// read, the booking reads the stale ON, waits, and merges a row under
// the OFF that just committed — the guard 4 hole again. Skips when
// docker is unavailable.
func TestPluginRuleOffFirstTheBookingReadsItOffOnPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — the OFF/booking serialization pin skipped (SQLite's single writer serializes the two): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`); err != nil {
		t.Fatal(err)
	}
	var org string
	if err := d.Read.QueryRowContext(ctx, `SELECT org_id FROM projects WHERE id = 'p1'`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	svc := NewService(d, DefaultSettings())
	if _, err := svc.SetPluginRuleOptIn(ctx, "admin", "p1", "acme", true); err != nil {
		t.Fatal(err)
	}
	// the test holds the opt-in row's lock
	t0, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = t0.Rollback() }()
	var on int
	if err := t0.QueryRowContext(ctx, `SELECT auto_merge FROM plugin_rule_optins WHERE project_id = $1 AND plugin_id = $2 FOR UPDATE`, "p1", "acme").Scan(&on); err != nil || on != 1 {
		t.Fatalf("the switch ON, locked by the test: %d %v", on, err)
	}
	waiters := func() int {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM pg_locks WHERE locktype IN ('transactionid', 'tuple') AND NOT granted`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// the OFF queues first
	type flipped struct {
		out PluginRuleOptInOut
		err error
	}
	offCh := make(chan flipped, 1)
	go func() {
		out, err := svc.SetPluginRuleOptIn(ctx, "admin", "p1", "acme", false)
		offCh <- flipped{out, err}
	}()
	deadline := time.Now().Add(15 * time.Second)
	for waiters() < 1 {
		select {
		case r := <-offCh:
			t.Fatalf("the OFF committed while the opt-in row was locked: %v (%+v)", r.err, r.out)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the OFF never waited for the opt-in row's lock")
		}
		time.Sleep(20 * time.Millisecond)
	}
	// the booking queues behind it: it must wait for the lock too
	type booked struct {
		b   PluginRuleBooking
		err error
	}
	bookCh := make(chan booked, 1)
	go func() {
		b, err := svc.ProposePluginRules(ctx, "p1", org, "acme", []plugin.RuleProposal{prop("k1", `boom\s+race`, "")})
		bookCh <- booked{b, err}
	}()
	deadline = time.Now().Add(15 * time.Second)
	for waiters() < 2 {
		select {
		case r := <-bookCh:
			t.Fatalf("the booking committed while the opt-in row was locked: it never serialized on the switch (%+v, %v)", r.b, r.err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("the booking never queued behind the OFF; the backends: %s", pgBackends(t, ctx, d))
		}
		time.Sleep(20 * time.Millisecond)
	}
	// release: the OFF goes first, the booking after it
	if err := t0.Commit(); err != nil {
		t.Fatal(err)
	}
	ro := <-offCh
	if ro.err != nil {
		t.Fatalf("the OFF: %v", ro.err)
	}
	rb := <-bookCh
	if rb.err != nil {
		t.Fatalf("the booking: %v", rb.err)
	}
	if rb.b.Merged != 0 || rb.b.New != 1 {
		t.Fatalf("the booking reads the switch AFTER the OFF committed and merges nothing (new 1, merged 0): %+v", rb.b)
	}
	var id string
	if err := d.Read.QueryRowContext(ctx, `SELECT id FROM custom_patterns WHERE project_id = 'p1' AND proposed_by = 'plugin:acme' AND rule_key = 'k1'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	row, err := svc.GetCustomPattern(ctx, "p1", id)
	if err != nil {
		t.Fatal(err)
	}
	if row.Lifecycle != LifecycleProposed || row.Active {
		t.Fatalf("no row merges under an OFF: %+v", row)
	}
	var after int
	if err := d.Read.QueryRowContext(ctx, `SELECT auto_merge FROM plugin_rule_optins WHERE project_id = 'p1' AND plugin_id = 'acme'`).Scan(&after); err != nil || after != 0 {
		t.Fatalf("the switch reads OFF: %d %v", after, err)
	}
}

// ITEM 1, the gate (the code review, round 2, item 3): a ref'd replace
// adopted INACTIVE sets no gate and narrows nothing — the state the
// edit path leaves after a deactivation; switched back on by the human,
// the edit path's maintenance sets the gate. RED when the accept's
// gate/narrowing block ignores the body's `active` (mutant: the `&&
// active` dropped).
func TestPluginRuleAdoptAnInactiveRefdReplaceSetsNoGate(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	msg, trace := "boom toggled shape", "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)
	// the shape's computed defect: a first failure, its suggestion confirmed
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("harness: the shape's first failure must open a suggestion")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	x := e.defectByTitle(t, msg)
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `boom\s+toggled`, ""))
	id := e.ruleID(t, "acme", "k1")
	pb := e.patternBorn(t, `boom\s+toggled`, "")
	// the body: the target, replace, switched off (the breadth confirmed: the pair covers the shape)
	p, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{TargetDefectID: strPtr(x.ID), Mode: strPtr(ModeReplace), Active: boolPtr(false), ConfirmBreadth: true})
	if err != nil {
		t.Fatalf("PATCH {targetDefectId, mode: replace, active: false} on an auto_merged row: %v", err)
	}
	row := e.rule(t, id)
	if row.lifecycle != "accepted" || row.createdBy != "human" || row.active != 0 || row.target != x.ID || row.mode != ModeReplace {
		t.Fatalf("the adopted row: accepted, the human the author, INACTIVE, a ref'd replace: %+v (answer %+v)", row, p)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'override'`, x.ID); got != 0 {
		t.Fatalf("an inactive adopted replace sets no gate on its target: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed'`, x.ID); got != 1 {
		t.Fatalf("the target keeps computing: %d", got)
	}
	// off: the rule routes nothing
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ?`, pb); got != 0 {
		t.Fatalf("an inactive adopted replace routes nothing to its pattern-born defect: %d links", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'match'`, x.ID); got != 1 {
		t.Fatalf("the computed match still lands on the target: %d", got)
	}
	// and back on: the human's edit sets the gate (the edit path's maintenance)
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'override'`, x.ID); got != 1 {
		t.Fatalf("switched back on, the ref'd replace's gate is set: %d", got)
	}
}

// ITEM 2, the other half of the rehash law (the code review, round 2,
// advisory): an `auto_merged` row that OWNED its pattern-born defect
// rehashes it on an accept-with-edit — the registry rewrite: the SAME
// defect carries the FINAL pair's hash and nothing stays on the old
// one. RED when the rehash is dropped (mutant: the lifecycle guard
// never matches; the mint then answers a second defect on the final
// pair and leaves the first on the old hash).
func TestPluginRuleAcceptWithEditRehashesAnOwnedDefect(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `boom\s+rehash`, ""))
	id := e.ruleID(t, "acme", "k1")
	pb := e.patternBorn(t, `boom\s+rehash`, "")
	if pb == "" {
		t.Fatal("harness: the merged rule's pattern-born defect")
	}
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{MessageRe: strPtr(`boom\s+rehash\s+edited`)}); err != nil {
		t.Fatalf("PATCH {messageRe} on an auto_merged row: %v", err)
	}
	if row := e.rule(t, id); row.lifecycle != "accepted" || row.createdBy != "human" || row.active != 1 {
		t.Fatalf("the adopted row: accepted, the human the author, on: %+v", row)
	}
	if got := e.patternBorn(t, `boom\s+rehash\s+edited`, ""); got != pb {
		t.Fatalf("the owned pattern-born defect followed the edit onto the FINAL pair (the same id): %q, was %s", got, pb)
	}
	if got := e.patternBorn(t, `boom\s+rehash`, ""); got != "" {
		t.Fatalf("nothing stays on the OLD hash (no orphan, no second defect): %q", got)
	}
}

// The switched-off adoption's release when the edit lands on a pair whose
// hash ALREADY owns a pattern-born defect (a deleted human rule's
// survivor): the edit's rehash puts the rule's own defect on that key
// beside the survivor, and the mint on the FINAL pair answers the
// survivor. The release names the rule's OWN defect, resolved before the
// rehash (the code review, round 3, advisory A-R3-1). RED on e7d4ba7d
// (the release names the mint's answer: 1 open suggestion stays on the
// rule's defect), GREEN with fold/A3.applied.diff.
func TestPluginRuleEditAndOffOntoAnOwnedHashReleasesItsOwnDefect(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.ensureP1(t)
	h, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+survivor`)})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.svc.DeleteCustomPattern(ctx, "human", "p1", h.ID); err != nil {
		t.Fatal(err)
	}
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `boom\s+toggled`, ""))
	id := e.ruleID(t, "acme", "k1")
	pb := e.patternBorn(t, `boom\s+toggled`, "")
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.seedResultFull(t, "r1", "c1", "failed", "boom toggled one", "at A (a.ts:1)")
	e.poll(t)
	if got := e.openNaming(t, pb); got != 1 {
		t.Fatalf("harness: one open suggestion names the rule's defect: %d", got)
	}
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(false), MessageRe: strPtr(`boom\s+survivor`)}); err != nil {
		t.Fatalf("PATCH {active:false, messageRe: the survivor's pair}: %v", err)
	}
	if got := e.openNaming(t, pb); got != 0 {
		t.Fatalf("the switched-off adopted rule's OWN defect keeps no open suggestion: %d", got)
	}
	if s := e.suggestion(t, "boom toggled one"); s.state != "open" || s.defectID != "" {
		t.Fatalf("released: still open, candidate-less: %+v", s)
	}
}

// voidedAdoptionRig books one auto-merged plugin rule, then a human voids
// its pattern-born defect; answers the rule's id and the defect's id.
func voidedAdoptionRig(t *testing.T, e *matchEnv) (id, pb string) {
	t.Helper()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `boom\s+voidme`, ""))
	id = e.ruleID(t, "acme", "k1")
	pb = e.patternBorn(t, `boom\s+voidme`, "")
	if pb == "" {
		t.Fatal("harness: the auto-merged rule's pattern-born defect")
	}
	if row := e.rule(t, id); row.lifecycle != "auto_merged" {
		t.Fatalf("harness: %+v", row)
	}
	if _, err := e.d.Write.ExecContext(context.Background(), `UPDATE defects SET state = 'invalid' WHERE id = ?`, pb); err != nil {
		t.Fatal(err)
	}
	return id, pb
}

// voidedProposalRig leaves one `proposed` plugin row whose pair's
// pattern-born defect a human voided (a deleted human rule's survivor, the
// booking's merge skipped); answers the row's id and the defect's id.
func voidedProposalRig(t *testing.T, e *matchEnv) (id, pb string) {
	t.Helper()
	ctx := context.Background()
	e.svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	e.ensureP1(t)
	h, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+voidme`)})
	if err != nil {
		t.Fatal(err)
	}
	pb = e.patternBorn(t, `boom\s+voidme`, "")
	if err := e.svc.DeleteCustomPattern(ctx, "human", "p1", h.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE defects SET state = 'invalid' WHERE id = ?`, pb); err != nil {
		t.Fatal(err)
	}
	e.optIn(t, "acme", true)
	e.book(t, "acme", prop("k1", `boom\s+voidme`, ""))
	id = e.ruleID(t, "acme", "k1")
	if row := e.rule(t, id); row.lifecycle != "proposed" {
		t.Fatalf("harness: the merge skips the voided pair: %+v", row)
	}
	return id, pb
}

// FIX ROUND 5 (A-R3-2, the owner's ruling of 2026-12-04, design 10): a
// switched-off adoption must NOT resurrect a human-voided pattern-born
// defect: the accept reactivates only when the adopted rule is ACTIVE in
// its final shape. Pinned through the edit's adoption ({active:false}) and
// the accept verb's body alike. Red on the accept's mint running with
// reactivate on for an off rule.
func TestPluginRuleSwitchedOffAdoptionLeavesAVoidedDefectVoid(t *testing.T) {
	ctx := context.Background()
	for _, via := range []string{"patch", "accept"} {
		t.Run(via, func(t *testing.T) {
			e := newMatchEnv(t)
			off := CustomPatternInput{Active: boolPtr(false)}
			var id, pb string
			var err error
			if via == "patch" {
				id, pb = voidedAdoptionRig(t, e)
				_, err = e.svc.UpdateCustomPattern(ctx, "human", "p1", id, off)
			} else {
				id, pb = voidedProposalRig(t, e)
				_, err = e.svc.AcceptPluginRule(ctx, "human", "p1", id, off)
			}
			if err != nil {
				t.Fatal(err)
			}
			if row := e.rule(t, id); row.lifecycle != "accepted" || row.active != 0 {
				t.Fatalf("adopted switched off: %+v", row)
			}
			if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'invalid'`, pb); got != 1 {
				t.Fatalf("the switched-off adoption reactivated the human's void: %d", got)
			}
		})
	}
}

// FIX ROUND 5, the second pin: after the switched-off adoption, a LATER
// activation of the rule leaves the voided defect void (the rule is quiet
// over it, as any human rule is over a voided defect today).
func TestPluginRuleLaterActivationLeavesTheVoidVoid(t *testing.T) {
	ctx := context.Background()
	e := newMatchEnv(t)
	id, pb := voidedAdoptionRig(t, e)
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	if row := e.rule(t, id); row.lifecycle != "accepted" || row.active != 1 {
		t.Fatalf("activated: %+v", row)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'invalid'`, pb); got != 1 {
		t.Fatalf("a later activation reactivated the human's void: %d", got)
	}
}

// FIX ROUND 5, the third pin: the accept law is unchanged — an ACTIVE
// adoption (the edit's {active:true} and the accept verb's default) still
// reactivates a voided pattern-born defect by a human's hand.
func TestPluginRuleActiveAdoptionStillReactivatesAVoidedDefect(t *testing.T) {
	ctx := context.Background()
	for _, via := range []string{"patch", "accept"} {
		t.Run(via, func(t *testing.T) {
			e := newMatchEnv(t)
			var id, pb string
			var err error
			if via == "patch" {
				id, pb = voidedAdoptionRig(t, e)
				_, err = e.svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(true)})
			} else {
				id, pb = voidedProposalRig(t, e)
				_, err = e.svc.AcceptPluginRule(ctx, "human", "p1", id, CustomPatternInput{})
			}
			if err != nil {
				t.Fatal(err)
			}
			if row := e.rule(t, id); row.lifecycle != "accepted" || row.active != 1 {
				t.Fatalf("adopted active: %+v", row)
			}
			if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'new'`, pb); got != 1 {
				t.Fatalf("an active adoption reactivates the void: %d", got)
			}
		})
	}
}

// FIX ROUND 5, the Postgres twin of the three pins (one container): the
// ruling holds on the second engine. Skips when docker is unavailable.
func TestPluginRuleVoidedDefectAdoptionRulingOnPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — the voided-defect adoption twin skipped: %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`); err != nil {
		t.Fatal(err)
	}
	var org string
	if err := d.Read.QueryRowContext(ctx, `SELECT org_id FROM projects WHERE id = 'p1'`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	svc := NewService(d, DefaultSettings())
	svc.AttachPluginDetectors(&stubPluginHost{running: map[string]bool{"acme": true}})
	if _, err := svc.SetPluginRuleOptIn(ctx, "admin", "p1", "acme", true); err != nil {
		t.Fatal(err)
	}
	// one auto-merged rule per leg (own key and own pair), its defect voided
	rig := func(key, re string) (id, pb string) {
		t.Helper()
		if _, err := svc.ProposePluginRules(ctx, "p1", org, "acme", []plugin.RuleProposal{prop(key, re, "")}); err != nil {
			t.Fatal(err)
		}
		if err := d.Read.QueryRowContext(ctx, `SELECT id FROM custom_patterns WHERE project_id = 'p1' AND rule_key = $1`, key).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if err := d.Read.QueryRowContext(ctx, `SELECT id FROM defects WHERE project_id = 'p1' AND fingerprint = $1 AND fp_type = $2`,
			patternFingerprintOf(re, ""), patternFPType(re, "")).Scan(&pb); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Write.ExecContext(ctx, `UPDATE defects SET state = 'invalid' WHERE id = $1`, pb); err != nil {
			t.Fatal(err)
		}
		return id, pb
	}
	state := func(pb string) string {
		var s string
		if err := d.Read.QueryRowContext(ctx, `SELECT state FROM defects WHERE id = $1`, pb).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	// pin 1 and pin 2: off adoption leaves the void; a later activation too
	id, pb := rig("k-off", `pg\s+voidoff`)
	if _, err := svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(false)}); err != nil {
		t.Fatal(err)
	}
	if got := state(pb); got != "invalid" {
		t.Fatalf("the switched-off adoption reactivated the human's void: %q", got)
	}
	if _, err := svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	if got := state(pb); got != "invalid" {
		t.Fatalf("a later activation reactivated the human's void: %q", got)
	}
	// pin 3: an active adoption still reactivates
	id, pb = rig("k-on", `pg\s+voidon`)
	if _, err := svc.UpdateCustomPattern(ctx, "human", "p1", id, CustomPatternInput{Active: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	if got := state(pb); got != "new" {
		t.Fatalf("an active adoption reactivates the void: %q", got)
	}
}
