package db_test

// plugin_rules_test.go — the plugin-supplied rules' storage oracles
// (openspec add-plugin-supplied-rules, task 2, Zone D: the migration
// 00060_plugin_rules and the sqlc surface plugin_rules.sql):
//
//  1. TestPluginRuleIdentityIndexIsPartial — REVIEW ROUND 1, FIX 1's
//     probe, as a test: two 00056-era rows in ONE project (both with the
//     '' identity) are ADMITTED by the partial unique index; a plugin's
//     first row is admitted; its SECOND row of the same identity is
//     refused; the same key under another content is another row. The
//     unpartial index is this test's red (the up/down cycle's too).
//
//  2. TestPluginRulePairIndexHeldPair — the pair-index probe of round 1
//     (FIX 2, the merge's gate a): a PROPOSED (inactive) row of a pair an
//     active human rule holds is ADMITTED, and the UPDATE that would
//     activate it — what a merge without the pair probe would do — is
//     REFUSED by uq_custom_patterns_pair; the reverse (a human create of
//     a pair an active plugin row holds) is refused too.
//
//  3. TestPluginRulesSurface — the sqlc surface IS the law (the
//     js_detectors surface precedent): every unlawful transition reads 0
//     rows, every proposed insert reads active 0 and proposed_by set,
//     every merge reads the NULL target / supplement / flag 0, the
//     release leaves the open row open and candidate-less and the
//     dismissed row byte-identical, and the ENGINE leg: a raw UPDATE that
//     breaks the fence on an auto_merged row is refused by the CHECK.
//
//  4. TestPluginRuleOptinsDefaultsToOff — no row, then the upsert, then
//     the flip.
//
//  5. TestUpgrade00060PluginRules — the up/down cycle on SQLite with TWO
//     00056-era rows seeded in ONE project BEFORE the Up (REVIEW ROUND 1,
//     FIX 1: the unpartial index's failure is this test's red).
//
//  6. TestUpgrade00060PluginRulesPostgres — the Postgres half (embedded
//     Postgres; skips when docker is unavailable): the cross-column CHECK
//     on ADD COLUMN applies and is enforced, the partial index's
//     predicate, the surface under $n rebinding, the Down round-trip.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
)

const (
	pluginOne = "plugin:p1"
	projRules = "pro_01JPLUGNRULES0000000000001"
)

// cptID mints a cpt_ + 26-char body fixture id (model.PrefixPattern's
// shape; the suffix index is not this file's subject).
func cptID(n int) string { return "cpt_" + "01JCPTR" + fmt.Sprintf("%019d", n) }

func seedProject(t *testing.T, d *db.DB, id string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, id, id); err != nil {
		t.Fatalf("seed project %s: %v", id, err)
	}
}

// seedDefect inserts a minimal defect (every other column has its DEFAULT).
func seedDefect(t *testing.T, d *db.DB, project, id, fp string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO defects (id, project_id, title, state, category, fingerprint, message, match_source, created_at, updated_at)
		 VALUES (?, ?, ?, 'new', 'product', ?, ?, 'computed', 1, 1)`, id, project, id, fp, "boom "+id); err != nil {
		t.Fatalf("seed defect %s: %v", id, err)
	}
}

// patternRow is what the oracles read of one custom_patterns row.
type patternRow struct {
	Target      *string
	Mode        string
	AutoMerge   int64
	Active      int64
	Priority    int64
	CreatedBy   string
	ProposedBy  string
	RuleKey     string
	ContentHash string
	Lifecycle   string
	AcceptedBy  string
	AcceptedAt  *int64
	RevokedBy   string
	RevokedAt   *int64
	RevokedKind string
}

func readPattern(t *testing.T, d *db.DB, id string) patternRow {
	t.Helper()
	var r patternRow
	err := d.Read.QueryRowContext(context.Background(),
		`SELECT target_defect_id, mode, auto_merge, active, priority, created_by,
		        proposed_by, rule_key, content_hash, lifecycle, accepted_by, accepted_at,
		        revoked_by, revoked_at, revoked_kind
		 FROM custom_patterns WHERE id = ?`, id).
		Scan(&r.Target, &r.Mode, &r.AutoMerge, &r.Active, &r.Priority, &r.CreatedBy,
			&r.ProposedBy, &r.RuleKey, &r.ContentHash, &r.Lifecycle, &r.AcceptedBy, &r.AcceptedAt,
			&r.RevokedBy, &r.RevokedAt, &r.RevokedKind)
	if err != nil {
		t.Fatalf("read pattern %s: %v", id, err)
	}
	return r
}

// suggestionSnapshot renders one suggestion row's lifecycle columns, so
// "byte-identical" is a string equality.
func suggestionSnapshot(t *testing.T, d *db.DB, id string) string {
	t.Helper()
	var kind, fp, state, resolution, confidence, proposedBy, fpType string
	var defect sql.NullString
	var occurrences, firstSeen, lastSeen, updated int64
	err := d.Read.QueryRowContext(context.Background(),
		`SELECT kind, fingerprint, defect_id, state, resolution, occurrences, first_seen_at, last_seen_at,
		        updated_at, confidence, proposed_by, fp_type
		 FROM triage_suggestions WHERE id = ?`, id).
		Scan(&kind, &fp, &defect, &state, &resolution, &occurrences, &firstSeen, &lastSeen,
			&updated, &confidence, &proposedBy, &fpType)
	if err != nil {
		t.Fatalf("snapshot suggestion %s: %v", id, err)
	}
	return fmt.Sprintf("%s|%s|%v|%s|%s|%d|%d|%d|%d|%s|%s|%s",
		kind, fp, defect, state, resolution, occurrences, firstSeen, lastSeen, updated, confidence, proposedBy, fpType)
}

// seedSuggestion inserts a fingerprint suggestion naming a defect.
func seedSuggestion(t *testing.T, d *db.DB, project, id, fp, defect, state, proposedBy, confidence string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, state, proposed_by, confidence,
		                                 occurrences, first_seen_at, last_seen_at, updated_at)
		 VALUES (?, ?, 'fingerprint', ?, ?, ?, ?, ?, 3, 10, 20, 20)`, id, project, fp, defect, state, proposedBy, confidence); err != nil {
		t.Fatalf("seed suggestion %s: %v", id, err)
	}
}

// --- 1. the identity index is partial (REVIEW ROUND 1, FIX 1) --------------

func TestPluginRuleIdentityIndexIsPartial(t *testing.T) {
	d, _ := newMigratedDB(t)
	ctx := context.Background()
	seedProject(t, d, projRules)
	exec := func(label, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}
	refused := func(label, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err == nil {
			t.Fatalf("%s: the statement must be refused", label)
		}
	}
	insert := `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at,
	                                       proposed_by, rule_key, content_hash, lifecycle, active)
	          VALUES (?, ?, ?, ?, 1, 1, ?, ?, ?, ?, ?)`

	// THE 00056-ERA LAW: two human rules in ONE project, both ('', '', '')
	exec("the project's first human rule", insert, cptID(1), projRules, "timeout.*login", "", "", "", "", "authored", 1)
	exec("the project's SECOND human rule (the same '' identity)", insert, cptID(2), projRules, "NPE on checkout", "", "", "", "", "authored", 1)
	// the index is PARTIAL: its predicate is in the stored DDL
	var idxSQL string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE name = 'uq_custom_patterns_plugin_identity'`).Scan(&idxSQL); err != nil ||
		!strings.Contains(idxSQL, "(project_id, proposed_by, rule_key, content_hash)") ||
		!strings.Contains(idxSQL, "WHERE proposed_by <> ''") {
		t.Fatalf("uq_custom_patterns_plugin_identity is the partial identity index: %q err=%v", idxSQL, err)
	}

	// A PLUGIN's first proposal is admitted
	exec("plugin p1's (k1, h1)", insert, cptID(3), projRules, "flaky.*wire", "", pluginOne, "k1", "h1", "proposed", 0)
	// its SECOND row of the SAME identity is refused — the law, among a
	// plugin's proposals (SQLite names the columns, not the index)
	refused("plugin p1's second (k1, h1)", insert, cptID(4), projRules, "flaky.*wire", "", pluginOne, "k1", "h1", "proposed", 0)
	// another content of the key is another row; another plugin is another identity
	exec("plugin p1's (k1, h2)", insert, cptID(5), projRules, "flaky.*wire2", "", pluginOne, "k1", "h2", "proposed", 0)
	exec("plugin p2's (k1, h1)", insert, cptID(6), projRules, "flaky.*wire3", "", "plugin:p2", "k1", "h1", "proposed", 0)
	if n := count(t, d, `SELECT COUNT(*) FROM custom_patterns WHERE project_id = ?`, projRules); n != 5 {
		t.Fatalf("rows: %d, want 5", n)
	}
}

// --- 2. the pair index under a held pair (REVIEW ROUND 1, FIX 2) -----------

func TestPluginRulePairIndexHeldPair(t *testing.T) {
	d, _ := newMigratedDB(t)
	ctx := context.Background()
	seedProject(t, d, projRules)
	exec := func(label, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}
	refusedWith := func(label, substr, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err == nil || !strings.Contains(err.Error(), substr) {
			t.Fatalf("%s: want a refusal naming %q, got err=%v", label, substr, err)
		}
	}
	// an active HUMAN rule holds the pair (flaky.*wire, '')
	exec("the human rule", `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at)
		VALUES (?, ?, 'flaky.*wire', '', 1, 1)`, cptID(10), projRules)
	// a PROPOSED plugin row of the SAME pair is admitted: inactive rows
	// sit outside the partial pair index (the row is fence-shaped, so the
	// cross-column CHECK is not what refuses the activation below)
	exec("the proposed row of the held pair", `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at,
			proposed_by, rule_key, content_hash, lifecycle, active, mode, auto_merge)
		VALUES (?, ?, 'flaky.*wire', '', 2, 2, ?, 'k1', 'h1', 'proposed', 0, 'supplement', 0)`, cptID(11), projRules, pluginOne)
	// THE COLLISION a merge without the pair probe would hit: activating
	// the proposal fails uq_custom_patterns_pair (and, by the one-
	// transaction law, would fail the whole project's booking). SQLite
	// names the indexed column, not the index, in this message.
	refusedWith("activating the proposed row of a held pair", "UNIQUE constraint failed: custom_patterns.",
		`UPDATE custom_patterns SET active = 1, lifecycle = 'auto_merged' WHERE id = ?`, cptID(11))
	// the row is untouched by the refusal
	if r := readPattern(t, d, cptID(11)); r.Lifecycle != "proposed" || r.Active != 0 {
		t.Fatalf("the refused activation must leave the row proposed: %+v", r)
	}
	// a REVOKED (inactive) row of the same pair is admitted as well
	exec("a revoked row of the held pair", `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at,
			proposed_by, rule_key, content_hash, lifecycle, active, revoked_kind)
		VALUES (?, ?, 'flaky.*wire', '', 3, 3, ?, 'k2', 'h2', 'revoked', 0, 'human')`, cptID(12), projRules, pluginOne)

	// THE REVERSE: an active plugin row holds a pair; a human create of
	// that pair is refused (the create path's own 409, storage-side)
	exec("an auto_merged plugin rule", `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at,
			proposed_by, rule_key, content_hash, lifecycle, active, mode, auto_merge)
		VALUES (?, ?, 'NPE on checkout', '', 4, 4, ?, 'k3', 'h3', 'auto_merged', 1, 'supplement', 0)`, cptID(13), projRules, pluginOne)
	refusedWith("a human create of the pair an active plugin row holds", "UNIQUE constraint failed: custom_patterns.",
		`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at)
		VALUES (?, ?, 'NPE on checkout', '', 5, 5)`, cptID(14), projRules)
	// another pair by the same human is fine
	exec("a human create of another pair", `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at)
		VALUES (?, ?, 'timeout.*pool', '', 6, 6)`, cptID(15), projRules)
}

// --- 3. the sqlc surface is the law -----------------------------------------

func TestPluginRulesSurface(t *testing.T) {
	d, _ := newMigratedDB(t)
	ctx := context.Background()
	q := dbqueries.NewRebind(d.Write, d.Rebind)
	seedProject(t, d, projRules)
	seedDefect(t, d, projRules, "dfc_p1", "fp-p1")
	seedDefect(t, d, projRules, "dfc_p2", "fp-p2")
	ts := func(v int64) *int64 { return &v }
	propose := func(id, key, hash, msg string) {
		t.Helper()
		if err := q.InsertPluginRuleProposal(ctx, dbqueries.InsertPluginRuleProposalParams{
			ID: id, OrgID: orgOne, ProjectID: projRules, MessageRe: msg, TraceRe: "",
			CreatedBy: pluginOne, CreatedAt: 100, UpdatedAt: 100,
			ProposedBy: pluginOne, RuleKey: key, ContentHash: hash,
		}); err != nil {
			t.Fatalf("propose %s: %v", id, err)
		}
	}
	refusedByEngine := func(label, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
			t.Fatalf("%s: want the CHECK's refusal, got err=%v", label, err)
		}
	}

	// A HUMAN rule (00056's shape, the migration's DEFAULTs): authored, ''
	// identity, standalone forces the flag on
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at, created_by)
		VALUES (?, ?, 'timeout.*pool', '', 1, 1, 'user:human')`, cptID(1), projRules); err != nil {
		t.Fatal(err)
	}
	if r := readPattern(t, d, cptID(1)); r.Lifecycle != "authored" || r.ProposedBy != "" || r.RuleKey != "" || r.ContentHash != "" ||
		r.RevokedKind != "" || r.AcceptedAt != nil || r.RevokedAt != nil || r.AcceptedBy != "" || r.Active != 1 || r.AutoMerge != 1 {
		t.Fatalf("the migration's DEFAULTs stamp a human row authored with '' provenance: %+v", r)
	}

	// THE PROPOSAL is born inactive and standalone: active 0, proposed_by
	// set, target NULL, supplement, flag 0, priority 0, the plugin the author
	propose(cptID(2), "k1", "h1", "flaky.*wire")
	row, err := q.GetPluginRuleByIdentity(ctx, projRules, pluginOne, "k1", "h1")
	if err != nil {
		t.Fatalf("GetPluginRuleByIdentity: %v", err)
	}
	if row.ID != cptID(2) || row.Lifecycle != "proposed" || row.Active != 0 || row.ProposedBy != pluginOne ||
		row.TargetDefectID != nil || row.Mode != "supplement" || row.AutoMerge != 0 || row.Priority != 0 ||
		row.CreatedBy != pluginOne || row.RuleKey != "k1" || row.ContentHash != "h1" {
		t.Fatalf("a proposed row reads inactive, plugin-authored and standalone: %+v", row)
	}
	if n, err := q.CountPluginRuleLiveRows(ctx, projRules, pluginOne); err != nil || n != 1 {
		t.Fatalf("the cap counts the plugin's live-or-waiting rows: %d err=%v, want 1", n, err)
	}
	// UNLAWFUL: a human revoke (the verb) never reaches an authored row
	if n, err := q.RevokePluginRule(ctx, "user:u", ts(90), "human", projRules, cptID(1)); err != nil || n != 0 {
		t.Fatalf("revoke of an authored row: rows=%d err=%v, want 0", n, err)
	}
	if r := readPattern(t, d, cptID(1)); r.Lifecycle != "authored" || r.Active != 1 {
		t.Fatalf("the authored row is untouched: %+v", r)
	}

	// THE MERGE: 1 row; the fenced cell by the literal
	if n, err := q.MergePluginRule(ctx, "user:admin", ts(200), projRules, cptID(2)); err != nil || n != 1 {
		t.Fatalf("merge: rows=%d err=%v, want 1", n, err)
	}
	if r := readPattern(t, d, cptID(2)); r.Lifecycle != "auto_merged" || r.Active != 1 || r.Target != nil ||
		r.Mode != "supplement" || r.AutoMerge != 0 || r.AcceptedBy != "user:admin" || r.AcceptedAt == nil || *r.AcceptedAt != 200 ||
		r.CreatedBy != pluginOne || r.ProposedBy != pluginOne {
		t.Fatalf("the merged row is the fenced cell: %+v", r)
	}
	// UNLAWFUL: a second merge (the state had moved on)
	if n, err := q.MergePluginRule(ctx, "user:admin", ts(201), projRules, cptID(2)); err != nil || n != 0 {
		t.Fatalf("a second merge: rows=%d err=%v, want 0", n, err)
	}
	// UNLAWFUL: a re-merge of a row that is not revoked
	if n, err := q.RemergeRevokedPluginRule(ctx, "user:admin", ts(202), projRules, cptID(2)); err != nil || n != 0 {
		t.Fatalf("a re-merge of an auto_merged row: rows=%d err=%v, want 0", n, err)
	}

	// THE ACCEPT is authorship: the human becomes created_by AND accepted_by
	if n, err := q.AcceptPluginRule(ctx, "user:u", "user:u", ts(300), projRules, cptID(2)); err != nil || n != 1 {
		t.Fatalf("accept: rows=%d err=%v, want 1", n, err)
	}
	if r := readPattern(t, d, cptID(2)); r.Lifecycle != "accepted" || r.Active != 1 || r.CreatedBy != "user:u" ||
		r.AcceptedBy != "user:u" || r.AcceptedAt == nil || *r.AcceptedAt != 300 || r.ProposedBy != pluginOne {
		t.Fatalf("the accepted row is the human's with the provenance kept: %+v", r)
	}
	// UNLAWFUL: a merge of an accepted row; a second accept
	if n, err := q.MergePluginRule(ctx, "user:admin", ts(301), projRules, cptID(2)); err != nil || n != 0 {
		t.Fatalf("a merge of an accepted row: rows=%d err=%v, want 0", n, err)
	}
	if n, err := q.AcceptPluginRule(ctx, "user:u2", "user:u2", ts(302), projRules, cptID(2)); err != nil || n != 0 {
		t.Fatalf("a second accept: rows=%d err=%v, want 0", n, err)
	}
	if r := readPattern(t, d, cptID(2)); r.CreatedBy != "user:u" || r.AcceptedBy != "user:u" {
		t.Fatalf("the refused second accept changed nothing: %+v", r)
	}

	// THE HUMAN REVOKE: 1 row, then the no-op; a revoked row is never
	// accepted or re-merged again (the tombstone)
	if n, err := q.RevokePluginRule(ctx, "user:u", ts(400), "human", projRules, cptID(2)); err != nil || n != 1 {
		t.Fatalf("revoke: rows=%d err=%v, want 1", n, err)
	}
	if r := readPattern(t, d, cptID(2)); r.Lifecycle != "revoked" || r.Active != 0 || r.RevokedBy != "user:u" ||
		r.RevokedAt == nil || *r.RevokedAt != 400 || r.RevokedKind != "human" {
		t.Fatalf("the revoked row: %+v", r)
	}
	if n, err := q.RevokePluginRule(ctx, "user:u", ts(401), "human", projRules, cptID(2)); err != nil || n != 0 {
		t.Fatalf("a second revoke is a no-op: rows=%d err=%v, want 0", n, err)
	}
	if n, err := q.AcceptPluginRule(ctx, "user:u", "user:u", ts(402), projRules, cptID(2)); err != nil || n != 0 {
		t.Fatalf("an accept of a revoked row: rows=%d err=%v, want 0", n, err)
	}
	if n, err := q.RemergeRevokedPluginRule(ctx, "user:admin", ts(403), projRules, cptID(2)); err != nil || n != 0 {
		t.Fatalf("a re-merge of a human-revoked row (a tombstone): rows=%d err=%v, want 0", n, err)
	}

	// ONE LIVE CONTENT PER KEY: two contents of k2; the merge of the newer
	// supersedes the other
	propose(cptID(3), "k2", "h2a", "NPE on checkout")
	propose(cptID(4), "k2", "h2b", "NPE on checkout")
	sib, err := q.ListPluginRuleSiblings(ctx, projRules, pluginOne, "k2", "h2a")
	if err != nil || len(sib) != 1 || sib[0].ID != cptID(4) {
		t.Fatalf("the siblings of (k2, h2a): %v %+v", err, sib)
	}
	if n, err := q.MergePluginRule(ctx, "user:admin", ts(500), projRules, cptID(4)); err != nil || n != 1 {
		t.Fatalf("merge (k2, h2b): rows=%d err=%v, want 1", n, err)
	}
	if n, err := q.SupersedePluginRuleSiblings(ctx, dbqueries.SupersedePluginRuleSiblingsParams{
		RevokedBy: pluginOne, RevokedAt: ts(500), ProjectID: projRules, ProposedBy: pluginOne, RuleKey: "k2", ContentHash: "h2b",
	}); err != nil || n != 1 {
		t.Fatalf("supersede (k2, h2b)'s siblings: rows=%d err=%v, want 1", n, err)
	}
	if r := readPattern(t, d, cptID(3)); r.Lifecycle != "revoked" || r.Active != 0 || r.RevokedKind != "superseded" || r.RevokedAt == nil || *r.RevokedAt != 500 {
		t.Fatalf("the superseded sibling: %+v", r)
	}
	if r := readPattern(t, d, cptID(4)); r.Lifecycle != "auto_merged" || r.Active != 1 {
		t.Fatalf("the merged content stays live: %+v", r)
	}
	if n, err := q.SupersedePluginRuleSiblings(ctx, dbqueries.SupersedePluginRuleSiblingsParams{
		RevokedBy: pluginOne, RevokedAt: ts(501), ProjectID: projRules, ProposedBy: pluginOne, RuleKey: "k2", ContentHash: "h2b",
	}); err != nil || n != 0 {
		t.Fatalf("a second supersede is a no-op: rows=%d err=%v, want 0", n, err)
	}
	// UNLAWFUL: a re-merge of a superseded row (a tombstone)
	if n, err := q.RemergeRevokedPluginRule(ctx, "user:admin", ts(502), projRules, cptID(3)); err != nil || n != 0 {
		t.Fatalf("a re-merge of a superseded row (a tombstone): rows=%d err=%v, want 0", n, err)
	}
	// the live content has no live sibling left (h2a is revoked)...
	if sib, err := q.ListPluginRuleSiblings(ctx, projRules, pluginOne, "k2", "h2b"); err != nil || len(sib) != 0 {
		t.Fatalf("the live content's siblings: %v %+v", err, sib)
	}
	// ...and the superseded content's only sibling is the live one
	if sib, err := q.ListPluginRuleSiblings(ctx, projRules, pluginOne, "k2", "h2a"); err != nil || len(sib) != 1 || sib[0].ID != cptID(4) || sib[0].Lifecycle != "auto_merged" {
		t.Fatalf("the superseded content's siblings: %v %+v", err, sib)
	}
	if n, err := q.CountPluginRuleLiveRows(ctx, projRules, pluginOne); err != nil || n != 1 {
		t.Fatalf("the cap: %d err=%v, want 1 (one auto_merged; revoked rows are not live)", n, err)
	}

	// THE SWITCH OFF: every auto_merged row of the plugin, one statement;
	// then the re-merge of an optin_off row, the revoked_* cleared
	propose(cptID(5), "k3", "h3", "timeout.*login")
	if n, err := q.MergePluginRule(ctx, "user:admin", ts(600), projRules, cptID(5)); err != nil || n != 1 {
		t.Fatalf("merge (k3): rows=%d err=%v, want 1", n, err)
	}
	if n, err := q.RevokeMergedPluginRulesByPlugin(ctx, "user:admin", ts(610), projRules, pluginOne); err != nil || n != 2 {
		t.Fatalf("the switch OFF: rows=%d err=%v, want 2", n, err)
	}
	if r := readPattern(t, d, cptID(5)); r.Lifecycle != "revoked" || r.Active != 0 || r.RevokedKind != "optin_off" || r.RevokedBy != "user:admin" {
		t.Fatalf("a row the switch revoked: %+v", r)
	}
	if n, err := q.RevokeMergedPluginRulesByPlugin(ctx, "user:admin", ts(611), projRules, pluginOne); err != nil || n != 0 {
		t.Fatalf("a second OFF is a no-op: rows=%d err=%v, want 0", n, err)
	}
	if n, err := q.RemergeRevokedPluginRule(ctx, "user:admin", ts(620), projRules, cptID(5)); err != nil || n != 1 {
		t.Fatalf("the re-merge of an optin_off row: rows=%d err=%v, want 1", n, err)
	}
	if r := readPattern(t, d, cptID(5)); r.Lifecycle != "auto_merged" || r.Active != 1 || r.RevokedBy != "" || r.RevokedAt != nil ||
		r.RevokedKind != "" || r.AcceptedBy != "user:admin" || r.AcceptedAt == nil || *r.AcceptedAt != 620 || r.Target != nil || r.AutoMerge != 0 {
		t.Fatalf("the re-merged row carries the fenced cell and cleared stamps: %+v", r)
	}

	// UNLAWFUL: a switch OFF that would touch an accepted row — the human
	// ratified it; the merged rows go, the accepted one stays
	propose(cptID(6), "k4", "h4", "connection reset")
	if n, err := q.MergePluginRule(ctx, "user:admin", ts(700), projRules, cptID(6)); err != nil || n != 1 {
		t.Fatalf("merge (k4): rows=%d err=%v, want 1", n, err)
	}
	if n, err := q.AcceptPluginRule(ctx, "user:u", "user:u", ts(710), projRules, cptID(6)); err != nil || n != 1 {
		t.Fatalf("accept (k4): rows=%d err=%v, want 1", n, err)
	}
	if n, err := q.RevokeMergedPluginRulesByPlugin(ctx, "user:admin", ts(720), projRules, pluginOne); err != nil || n != 1 {
		t.Fatalf("the switch OFF with an accepted row: rows=%d err=%v, want 1", n, err)
	}
	if r := readPattern(t, d, cptID(6)); r.Lifecycle != "accepted" || r.Active != 1 || r.CreatedBy != "user:u" {
		t.Fatalf("the accepted row survives the switch OFF: %+v", r)
	}
	if r := readPattern(t, d, cptID(5)); r.Lifecycle != "revoked" || r.RevokedKind != "optin_off" {
		t.Fatalf("the re-merged row is revoked by the switch: %+v", r)
	}

	// THE RELEASE (R-R6's law): the customs pass minted two suggestions
	// for the pattern-born defect dfc_p1 (one open, one a human
	// dismissed), one for another defect and one by another tier
	seedSuggestion(t, d, projRules, "sug_open", "fp-shape-a", "dfc_p1", "open", "custom", "medium")
	seedSuggestion(t, d, projRules, "sug_dismissed", "fp-shape-b", "dfc_p1", "dismissed", "custom", "medium")
	seedSuggestion(t, d, projRules, "sug_other", "fp-shape-c", "dfc_p2", "open", "custom", "medium")
	seedSuggestion(t, d, projRules, "sug_tier", "fp-shape-d", "dfc_p1", "open", "message", "high")
	dismissedBefore := suggestionSnapshot(t, d, "sug_dismissed")
	otherBefore := suggestionSnapshot(t, d, "sug_other")
	tierBefore := suggestionSnapshot(t, d, "sug_tier")
	// an empty defect list matches nothing
	if n, err := q.ReleasePluginRuleSuggestions(ctx, projRules, nil); err != nil || n != 0 {
		t.Fatalf("the release over an empty list: rows=%d err=%v, want 0", n, err)
	}
	d1 := "dfc_p1"
	if n, err := q.ReleasePluginRuleSuggestions(ctx, projRules, []*string{&d1}); err != nil || n != 1 {
		t.Fatalf("the release over dfc_p1: rows=%d err=%v, want 1", n, err)
	}
	if n, err := q.ReleasePluginRuleSuggestions(ctx, projRules, []*string{&d1}); err != nil || n != 0 {
		t.Fatalf("a second release is a no-op (the candidate is gone): rows=%d err=%v, want 0", n, err)
	}
	var state, resolution string
	var defect sql.NullString
	var proposedBy, confidence string
	if err := d.Read.QueryRowContext(ctx, `SELECT state, defect_id, proposed_by, confidence, resolution FROM triage_suggestions WHERE id = 'sug_open'`).
		Scan(&state, &defect, &proposedBy, &confidence, &resolution); err != nil {
		t.Fatal(err)
	}
	if state != "open" || defect.Valid || proposedBy != "" || confidence != "" || resolution != "" {
		t.Fatalf("the released row stays OPEN and candidate-less: state=%q defect=%v proposed_by=%q confidence=%q resolution=%q", state, defect, proposedBy, confidence, resolution)
	}
	if got := suggestionSnapshot(t, d, "sug_dismissed"); got != dismissedBefore {
		t.Fatalf("a dismissed row is never touched:\n before %s\n after  %s", dismissedBefore, got)
	}
	if got := suggestionSnapshot(t, d, "sug_other"); got != otherBefore {
		t.Fatalf("a suggestion of another defect is untouched:\n before %s\n after  %s", otherBefore, got)
	}
	if got := suggestionSnapshot(t, d, "sug_tier"); got != tierBefore {
		t.Fatalf("a suggestion of another tier is untouched:\n before %s\n after  %s", tierBefore, got)
	}

	// THE ENGINE LEG: the migration's cross-column CHECK on an
	// auto_merged row — a raw UPDATE (any writer) that gives it a target,
	// 'replace' or the flag is REFUSED; the vocabularies are refused too
	propose(cptID(7), "k5", "h5", "deadlock on save")
	if n, err := q.MergePluginRule(ctx, "user:admin", ts(800), projRules, cptID(7)); err != nil || n != 1 {
		t.Fatalf("merge (k5): rows=%d err=%v, want 1", n, err)
	}
	refusedByEngine("an auto_merged row given a target", `UPDATE custom_patterns SET target_defect_id = 'dfc_p1' WHERE id = ?`, cptID(7))
	refusedByEngine("an auto_merged row given replace", `UPDATE custom_patterns SET mode = 'replace' WHERE id = ?`, cptID(7))
	refusedByEngine("an auto_merged row given the flag", `UPDATE custom_patterns SET auto_merge = 1 WHERE id = ?`, cptID(7))
	refusedByEngine("an unknown lifecycle", `UPDATE custom_patterns SET lifecycle = 'bogus' WHERE id = ?`, cptID(7))
	refusedByEngine("an unknown revoke kind", `UPDATE custom_patterns SET revoked_kind = 'bogus' WHERE id = ?`, cptID(7))
	// the fence stays whole after the refusals
	if r := readPattern(t, d, cptID(7)); r.Lifecycle != "auto_merged" || r.Target != nil || r.Mode != "supplement" || r.AutoMerge != 0 {
		t.Fatalf("the refused writes left the merged row fenced: %+v", r)
	}
	// A HUMAN's row takes a target, replace and the flag (the human's law)
	if _, err := d.Write.ExecContext(ctx, `UPDATE custom_patterns SET target_defect_id = 'dfc_p1', mode = 'replace', auto_merge = 1 WHERE id = ?`, cptID(1)); err != nil {
		t.Fatalf("a human row takes the ref'd replace cell: %v", err)
	}
	// A8 (REVIEW ROUND 2): the lifecycle leaves auto_merged in the SAME
	// statement as the target/mode write (an accept whose body gives a
	// target) — the engine accepts
	if _, err := d.Write.ExecContext(ctx, `UPDATE custom_patterns SET lifecycle = 'accepted', created_by = 'user:u', target_defect_id = 'dfc_p1', mode = 'replace' WHERE id = ?`, cptID(7)); err != nil {
		t.Fatalf("an accept whose body gives a target in the same statement as the lifecycle: %v", err)
	}
	if r := readPattern(t, d, cptID(7)); r.Lifecycle != "accepted" || r.Target == nil || *r.Target != "dfc_p1" || r.Mode != "replace" {
		t.Fatalf("the accepted row left the fence: %+v", r)
	}
	// ...and the body FIRST, while the row is still auto_merged, is
	// refused — which is why the compare-and-set runs first, by design
	propose(cptID(8), "k6", "h6", "cache stampede")
	if n, err := q.MergePluginRule(ctx, "user:admin", ts(810), projRules, cptID(8)); err != nil || n != 1 {
		t.Fatalf("merge (k6): rows=%d err=%v, want 1", n, err)
	}
	refusedByEngine("the body's target while the row is still auto_merged", `UPDATE custom_patterns SET target_defect_id = 'dfc_p1' WHERE id = ?`, cptID(8))
}

// --- 4. the switch defaults to OFF ------------------------------------------

func TestPluginRuleOptinsDefaultsToOff(t *testing.T) {
	d, _ := newMigratedDB(t)
	ctx := context.Background()
	q := dbqueries.NewRebind(d.Write, d.Rebind)
	seedProject(t, d, projRules)
	seedProject(t, d, "pro_01JPLUGNRULES0000000000002")

	// NO ROW means OFF
	if _, err := q.GetPluginRuleOptin(ctx, projRules, pluginOne); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("no row: err=%v, want sql.ErrNoRows (OFF by absence)", err)
	}
	if rows, err := q.ListPluginRuleOptins(ctx, projRules); err != nil || len(rows) != 0 {
		t.Fatalf("no rows: %v %+v", err, rows)
	}

	// the first write
	if err := q.CreatePluginRuleOptin(ctx, dbqueries.CreatePluginRuleOptinParams{
		ProjectID: projRules, OrgID: orgOne, PluginID: pluginOne, AutoMerge: 0, SetBy: "user:admin", SetAt: 10,
	}); err != nil {
		t.Fatalf("create the opt-in: %v", err)
	}
	got, err := q.GetPluginRuleOptin(ctx, projRules, pluginOne)
	if err != nil || got.ProjectID != projRules || got.PluginID != pluginOne || got.AutoMerge != 0 || got.SetBy != "user:admin" || got.SetAt != 10 {
		t.Fatalf("the created row: %v %+v", err, got)
	}
	// the PK refuses a second first write
	if err := q.CreatePluginRuleOptin(ctx, dbqueries.CreatePluginRuleOptinParams{
		ProjectID: projRules, OrgID: orgOne, PluginID: pluginOne, AutoMerge: 1, SetBy: "user:admin", SetAt: 11,
	}); err == nil {
		t.Fatal("a second first write must be refused by the PK")
	}
	// the vocab: 0 or 1 only
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO plugin_rule_optins (project_id, plugin_id, auto_merge) VALUES (?, 'plugin:p2', 2)`, projRules); err == nil ||
		!strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("auto_merge 2 must be refused by the CHECK, got err=%v", err)
	}

	// THE FLIP, either way, through the upsert
	if n, err := q.SetPluginRuleOptin(ctx, dbqueries.SetPluginRuleOptinParams{
		ProjectID: projRules, OrgID: orgOne, PluginID: pluginOne, AutoMerge: 1, SetBy: "user:admin", SetAt: 20,
	}); err != nil || n != 1 {
		t.Fatalf("the flip ON: rows=%d err=%v, want 1", n, err)
	}
	if got, err := q.GetPluginRuleOptin(ctx, projRules, pluginOne); err != nil || got.AutoMerge != 1 || got.SetAt != 20 {
		t.Fatalf("after the flip ON: %v %+v", err, got)
	}
	if n, err := q.SetPluginRuleOptin(ctx, dbqueries.SetPluginRuleOptinParams{
		ProjectID: projRules, OrgID: orgOne, PluginID: pluginOne, AutoMerge: 0, SetBy: "user:admin2", SetAt: 30,
	}); err != nil || n != 1 {
		t.Fatalf("the flip OFF: rows=%d err=%v, want 1", n, err)
	}
	if got, err := q.GetPluginRuleOptin(ctx, projRules, pluginOne); err != nil || got.AutoMerge != 0 || got.SetBy != "user:admin2" || got.SetAt != 30 {
		t.Fatalf("after the flip OFF: %v %+v", err, got)
	}
	// the upsert is also the first write for a plugin with no row
	if n, err := q.SetPluginRuleOptin(ctx, dbqueries.SetPluginRuleOptinParams{
		ProjectID: projRules, OrgID: orgOne, PluginID: "plugin:p2", AutoMerge: 1, SetBy: "user:admin", SetAt: 40,
	}); err != nil || n != 1 {
		t.Fatalf("the upsert as a first write: rows=%d err=%v, want 1", n, err)
	}
	rows, err := q.ListPluginRuleOptins(ctx, projRules)
	if err != nil || len(rows) != 2 || rows[0].PluginID != pluginOne || rows[1].PluginID != "plugin:p2" {
		t.Fatalf("the listing, per plugin: %v %+v", err, rows)
	}
	// the reads are project-scoped
	if rows, err := q.ListPluginRuleOptins(ctx, "pro_01JPLUGNRULES0000000000002"); err != nil || len(rows) != 0 {
		t.Fatalf("another project's listing: %v %+v", err, rows)
	}
	if _, err := q.GetPluginRuleOptin(ctx, "pro_01JPLUGNRULES0000000000002", pluginOne); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("another project's read: err=%v, want no rows", err)
	}
	// the project must exist (the FK)
	if err := q.CreatePluginRuleOptin(ctx, dbqueries.CreatePluginRuleOptinParams{
		ProjectID: "pro_nope", OrgID: orgOne, PluginID: pluginOne, AutoMerge: 0, SetBy: "x", SetAt: 1,
	}); err == nil {
		t.Fatal("an unknown project must be refused by the FK")
	}
	// the opt-in table is a tenant table the org-scope lint derives
	if n := count(t, d, `SELECT COUNT(*) FROM plugin_rule_optins WHERE project_id = ?`, projRules); n != 2 {
		t.Fatalf("rows: %d, want 2", n)
	}
}

// --- 5. the up/down cycle on SQLite, two 00056-era rows seeded first -------

func TestUpgrade00060PluginRules(t *testing.T) {
	ctx := context.Background()
	dbPath := scratchDBPath(t)
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if _, err := provider.UpTo(ctx, 59); err != nil {
		t.Fatalf("walk up to 00059: %v", err)
	}
	// THE 00056-ERA SHAPE: 15 columns, no lifecycle
	if n := count(t, d, `SELECT COUNT(*) FROM pragma_table_info('custom_patterns')`); n != 15 {
		t.Fatalf("before the Up: custom_patterns columns=%d, want 15", n)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'plugin_rule_optins'`); n != 0 {
		t.Fatalf("before the Up: plugin_rule_optins must not exist, count=%d", n)
	}
	// TWO 00056-era rows in ONE project, both ('', '', '') on the identity
	// columns once the Up lands — the unpartial index's failure (REVIEW
	// ROUND 1, FIX 1)
	const seedProject56 = `INSERT INTO projects (id, name, created_at) VALUES ('proj_56', 'fifty six', 1)`
	if _, err := d.Write.ExecContext(ctx, seedProject56); err != nil {
		t.Fatalf("seed the project: %v", err)
	}
	for i, stmt := range []string{
		`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, priority, created_by, created_at, updated_at)
		 VALUES ('cpt_560001', 'proj_56', 'timeout.*login', '', 5, 'user:human', 1, 1)`,
		`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, mode, target_defect_id, created_at, updated_at)
		 VALUES ('cpt_560002', 'proj_56', 'NPE on checkout', '', 'supplement', NULL, 2, 2)`,
	} {
		if _, err := d.Write.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("seed row %d: %v", i, err)
		}
	}

	// THE UP: the partial index admits both rows; every row reads
	// authored with '' provenance; no data is rewritten
	if _, err := provider.UpTo(ctx, 60); err != nil {
		t.Fatalf("the Up over two same-identity rows in one project (the partial index): %v", err)
	}
	if v, err := provider.GetDBVersion(ctx); err != nil || v != 60 {
		t.Fatalf("after the Up: version=%d err=%v, want 60", v, err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM pragma_table_info('custom_patterns')`); n != 24 {
		t.Fatalf("after the Up: custom_patterns columns=%d, want 24", n)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM custom_patterns WHERE project_id = 'proj_56' AND lifecycle = 'authored' AND proposed_by = ''
	                                                   AND rule_key = '' AND content_hash = '' AND accepted_by = '' AND accepted_at IS NULL
	                                                   AND revoked_by = '' AND revoked_at IS NULL AND revoked_kind = ''`); n != 2 {
		t.Fatalf("after the Up: the two rows read authored with '' provenance: %d, want 2", n)
	}
	var pri int64
	var createdBy, msg string
	if err := d.Read.QueryRowContext(ctx, `SELECT priority, created_by, message_re FROM custom_patterns WHERE id = 'cpt_560001'`).
		Scan(&pri, &createdBy, &msg); err != nil || pri != 5 || createdBy != "user:human" || msg != "timeout.*login" {
		t.Fatalf("the Up rewrote data: priority=%d created_by=%q message_re=%q err=%v", pri, createdBy, msg, err)
	}
	// the shape: the two indexes (the identity one partial), the table
	for _, name := range []string{"uq_custom_patterns_plugin_identity", "ix_custom_patterns_plugin_live", "plugin_rule_optins"} {
		if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name); n != 1 {
			t.Errorf("after the Up: %s count=%d, want 1", name, n)
		}
	}
	var idxSQL string
	if err := d.Read.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE name = 'uq_custom_patterns_plugin_identity'`).Scan(&idxSQL); err != nil ||
		!strings.Contains(idxSQL, "WHERE proposed_by <> ''") {
		t.Fatalf("the identity index is partial: %q err=%v", idxSQL, err)
	}
	// a human's THIRD create after the migration is admitted (the probe's
	// second half: the unpartial index would refuse it too)
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at)
		VALUES ('cpt_560003', 'proj_56', 'cache stampede', '', 3, 3)`); err != nil {
		t.Fatalf("a human's third create after the Up: %v", err)
	}
	// foreign keys are intact after the file
	fkrows, err := d.Read.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatalf("foreign_key_check: %v", err)
	}
	defer fkrows.Close()
	if fkrows.Next() {
		t.Fatal("foreign_key_check reported orphans on a fresh chain")
	}
	if err := fkrows.Err(); err != nil {
		t.Fatalf("foreign_key_check: %v", err)
	}

	// THE DOWN: the columns (each taking its CHECK), the indexes and the
	// table go; the rows keep their 00056 shape
	if _, err := provider.DownTo(ctx, 59); err != nil {
		t.Fatalf("the Down: %v", err)
	}
	if v, err := provider.GetDBVersion(ctx); err != nil || v != 59 {
		t.Fatalf("after the Down: version=%d err=%v, want 59", v, err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM pragma_table_info('custom_patterns')`); n != 15 {
		t.Fatalf("after the Down: custom_patterns columns=%d, want 15", n)
	}
	for _, name := range []string{"uq_custom_patterns_plugin_identity", "ix_custom_patterns_plugin_live", "plugin_rule_optins"} {
		if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name); n != 0 {
			t.Errorf("after the Down: %s count=%d, want 0", name, n)
		}
	}
	if n := count(t, d, `SELECT COUNT(*) FROM custom_patterns WHERE project_id = 'proj_56' AND active = 1`); n != 3 {
		t.Fatalf("after the Down: the rows survive with their 00056 shape: %d, want 3", n)
	}
	// the table is writable again in its 00056 shape (the CHECKs left with
	// their columns)
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO custom_patterns (id, project_id, message_re, trace_re, created_at, updated_at)
		VALUES ('cpt_560004', 'proj_56', 'deadlock on save', '', 4, 4)`); err != nil {
		t.Fatalf("a create after the Down: %v", err)
	}
	// the rest of the chain is untouched
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'uq_custom_patterns_pair'`); n != 1 {
		t.Fatalf("after the Down: 00056's pair index count=%d, want 1", n)
	}
	// THE RE-UP converges
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM pragma_table_info('custom_patterns')`); n != 24 {
		t.Fatalf("after re-up: custom_patterns columns=%d, want 24", n)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM custom_patterns WHERE lifecycle = 'authored'`); n != 4 {
		t.Fatalf("after re-up: every row authored: %d, want 4", n)
	}
}

// --- 6. the Postgres half ---------------------------------------------------

func TestUpgrade00060PluginRulesPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00060 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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
	defer d.Close()
	pgFS, err := db.MigrationsFS(db.DialectPostgres)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, d.Write, pgFS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 59); err != nil {
		t.Fatalf("walk up to 00059: %v", err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = 'custom_patterns'`).Scan(&n); err != nil || n != 15 {
		t.Fatalf("before the Up: custom_patterns columns=%d err=%v, want 15", n, err)
	}
	// TWO 00056-era rows in ONE project
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO projects (id, name, created_at) VALUES ('proj_56', 'fifty six', 1)`); err != nil {
		t.Fatalf("pg seed project: %v", err)
	}
	for _, stmt := range []string{
		`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, priority, created_by, created_at, updated_at)
		 VALUES ('cpt_560001', 'proj_56', 'timeout.*login', '', 5, 'user:human', 1, 1)`,
		`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, mode, target_defect_id, created_at, updated_at)
		 VALUES ('cpt_560002', 'proj_56', 'NPE on checkout', '', 'supplement', NULL, 2, 2)`,
	} {
		if _, err := d.Write.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("pg seed row: %v", err)
		}
	}

	// THE UP: the cross-column CHECK on ADD COLUMN, the partial index, the
	// table — over the two same-identity rows
	if _, err := provider.UpTo(ctx, 60); err != nil {
		t.Fatalf("pg the Up: %v", err)
	}
	if v, err := provider.GetDBVersion(ctx); err != nil || v != 60 {
		t.Fatalf("pg after the Up: version=%d err=%v, want 60", v, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = 'custom_patterns'`).Scan(&n); err != nil || n != 24 {
		t.Fatalf("pg after the Up: custom_patterns columns=%d err=%v, want 24", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM custom_patterns WHERE project_id = 'proj_56' AND lifecycle = 'authored' AND proposed_by = ''
		 AND rule_key = '' AND content_hash = '' AND revoked_kind = '' AND accepted_at IS NULL AND revoked_at IS NULL`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("pg after the Up: the two rows read authored with '' provenance: %d err=%v", n, err)
	}
	var idxdef string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT indexdef FROM pg_indexes WHERE indexname = 'uq_custom_patterns_plugin_identity'`).Scan(&idxdef); err != nil ||
		!strings.Contains(idxdef, "WHERE (proposed_by <> ''") {
		t.Fatalf("pg the identity index is partial: %q err=%v", idxdef, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'plugin_rule_optins'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("pg plugin_rule_optins: count=%d err=%v", n, err)
	}
	// the two new CHECKs are table constraints (Postgres names the
	// cross-column one after the TABLE -- custom_patterns_check1 -- because
	// it spans columns; the kind's after its column), pinned by DEFINITION
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_constraint WHERE conrelid = 'custom_patterns'::regclass AND contype = 'c'
		 AND (pg_get_constraintdef(oid) LIKE '%auto_merged%' OR pg_get_constraintdef(oid) LIKE '%optin_off%')`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("pg the two new CHECKs: count=%d err=%v, want 2", n, err)
	}

	// THE SURFACE under $n rebinding, and THE ENGINE LEG on Postgres: the
	// cross-column CHECK refuses a raw UPDATE that breaks the fence
	q := dbqueries.NewRebind(d.Write, d.Rebind)
	ts := func(v int64) *int64 { return &v }
	if err := q.InsertPluginRuleProposal(ctx, dbqueries.InsertPluginRuleProposalParams{
		ID: cptID(1), OrgID: orgOne, ProjectID: "proj_56", MessageRe: "flaky.*wire", TraceRe: "",
		CreatedBy: pluginOne, CreatedAt: 100, UpdatedAt: 100, ProposedBy: pluginOne, RuleKey: "k1", ContentHash: "h1",
	}); err != nil {
		t.Fatalf("pg propose: %v", err)
	}
	if rows, err := q.MergePluginRule(ctx, "user:admin", ts(200), "proj_56", cptID(1)); err != nil || rows != 1 {
		t.Fatalf("pg merge: rows=%d err=%v, want 1", rows, err)
	}
	if row, err := q.GetPluginRuleByIdentity(ctx, "proj_56", pluginOne, "k1", "h1"); err != nil ||
		row.Lifecycle != "auto_merged" || row.Active != 1 || row.TargetDefectID != nil || row.Mode != "supplement" || row.AutoMerge != 0 {
		t.Fatalf("pg the merged row: %v %+v", err, row)
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE custom_patterns SET mode = 'replace' WHERE id = $1`, cptID(1)); err == nil ||
		!strings.Contains(err.Error(), "check constraint") && !strings.Contains(err.Error(), "CHECK") {
		t.Fatalf("pg: the fence's CHECK must refuse 'replace' on an auto_merged row, got err=%v", err)
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE custom_patterns SET auto_merge = 1 WHERE id = $1`, cptID(1)); err == nil {
		t.Fatal("pg: the fence's CHECK must refuse the flag on an auto_merged row")
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE custom_patterns SET lifecycle = 'bogus' WHERE id = $1`, cptID(1)); err == nil {
		t.Fatal("pg: the lifecycle vocabulary must refuse 'bogus'")
	}
	// a human's row takes the ref'd replace cell
	if _, err := d.Write.ExecContext(ctx, `UPDATE custom_patterns SET mode = 'replace', auto_merge = 1, priority = 9 WHERE id = 'cpt_560001'`); err != nil {
		t.Fatalf("pg a human row's edit: %v", err)
	}
	// the release under $n with the slice expansion
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO defects (id, project_id, title, state, category, fingerprint, message, match_source, created_at, updated_at)
		VALUES ('dfc_pg1', 'proj_56', 't', 'new', 'product', 'fp-pg', 'boom', 'computed', 1, 1)`); err != nil {
		t.Fatalf("pg seed defect: %v", err)
	}
	for _, s := range []struct{ id, fp, state string }{{"sug_pg_open", "fp-shape-a", "open"}, {"sug_pg_dismissed", "fp-shape-b", "dismissed"}} {
		if _, err := d.Write.ExecContext(ctx, `INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, defect_id, state, proposed_by, confidence, occurrences, first_seen_at, last_seen_at, updated_at)
			VALUES ($1, 'proj_56', 'fingerprint', $2, 'dfc_pg1', $3, 'custom', 'medium', 3, 10, 20, 20)`, s.id, s.fp, s.state); err != nil {
			t.Fatalf("pg seed suggestion %s: %v", s.id, err)
		}
	}
	dp := "dfc_pg1"
	if rows, err := q.ReleasePluginRuleSuggestions(ctx, "proj_56", []*string{&dp}); err != nil || rows != 1 {
		t.Fatalf("pg the release: rows=%d err=%v, want 1", rows, err)
	}
	var state string
	var defect sql.NullString
	if err := d.Read.QueryRowContext(ctx, `SELECT state, defect_id FROM triage_suggestions WHERE id = 'sug_pg_open'`).Scan(&state, &defect); err != nil ||
		state != "open" || defect.Valid {
		t.Fatalf("pg the released row: state=%q defect=%v err=%v", state, defect, err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT state, defect_id FROM triage_suggestions WHERE id = 'sug_pg_dismissed'`).Scan(&state, &defect); err != nil ||
		state != "dismissed" || !defect.Valid || defect.String != "dfc_pg1" {
		t.Fatalf("pg the dismissed row is untouched: state=%q defect=%v err=%v", state, defect, err)
	}
	// the switch
	if rows, err := q.SetPluginRuleOptin(ctx, dbqueries.SetPluginRuleOptinParams{
		ProjectID: "proj_56", OrgID: orgOne, PluginID: pluginOne, AutoMerge: 1, SetBy: "user:admin", SetAt: 20,
	}); err != nil || rows != 1 {
		t.Fatalf("pg the flip ON: rows=%d err=%v, want 1", rows, err)
	}
	if rows, err := q.RevokeMergedPluginRulesByPlugin(ctx, "user:admin", ts(610), "proj_56", pluginOne); err != nil || rows != 1 {
		t.Fatalf("pg the switch OFF: rows=%d err=%v, want 1", rows, err)
	}

	// THE DOWN: the columns (their CHECKs with them), the indexes, the table
	if _, err := provider.DownTo(ctx, 59); err != nil {
		t.Fatalf("pg the Down: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = 'custom_patterns'`).Scan(&n); err != nil || n != 15 {
		t.Fatalf("pg after the Down: custom_patterns columns=%d err=%v, want 15", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_constraint WHERE conrelid = 'custom_patterns'::regclass AND contype = 'c'
		 AND (pg_get_constraintdef(oid) LIKE '%auto_merged%' OR pg_get_constraintdef(oid) LIKE '%optin_off%')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("pg after the Down: the two CHECKs left with their columns: count=%d err=%v, want 0", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_indexes WHERE indexname IN ('uq_custom_patterns_plugin_identity', 'ix_custom_patterns_plugin_live')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("pg after the Down: the indexes: count=%d err=%v, want 0", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'plugin_rule_optins'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("pg after the Down: plugin_rule_optins count=%d err=%v, want 0", n, err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM custom_patterns WHERE project_id = 'proj_56' AND active = 1`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("pg after the Down: the two human rows survive: %d err=%v, want 2", n, err)
	}
	if v, err := provider.GetDBVersion(ctx); err != nil || v != 59 {
		t.Fatalf("pg after the Down: version=%d err=%v, want 59", v, err)
	}
	// THE RE-UP converges
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("pg re-up: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = 'custom_patterns'`).Scan(&n); err != nil || n != 24 {
		t.Fatalf("pg after re-up: custom_patterns columns=%d err=%v, want 24", n, err)
	}
}
