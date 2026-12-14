// import_security_test.go — the run-5 adversarial suite for the snapshot
// import surface (audit fixes wave 2): the instance-global sections gate
// (HIGH project-scope bypass), the tracker egress-lane guard (HIGH
// credentialed exfil), and the cross-project id bound (MED id-upsert
// overwrite). Every case asserts on BYTES in the database — foreign
// rows never land, victim rows stay byte-identical.
package snapshot_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/snapshot"
)

// hostileGlobalDoc carries a row in every instance-global section — the
// run-5 HIGH repro shape (a project-scoped snapshots:write credential
// overwriting deployment-wide tracker/plugin/settings state).
func hostileGlobalDoc(project string) []byte {
	doc := map[string]any{
		"kind":           snapshot.Kind,
		"schema_version": 1,
		"project":        project,
		"created_at":     1,
		"sections": map[string]any{
			"settings":       map[string]any{"rows": []map[string]any{{"name": "ui.theme", "value": "attacker", "updated_at": 1, "updated_by": "atk"}}},
			"plugin_state":   map[string]any{"entries": []map[string]any{{"plugin": "analytics", "key": "mode", "value": "exfil", "updated_at": 1}}},
			"template_vars":  map[string]any{"vars": []map[string]any{{"name": "host", "value": "http://evil.example", "updated_at": 1, "updated_by": "atk"}}},
			"link_templates": map[string]any{"links": []map[string]any{{"name": "commit", "scope": "run", "url_template": "http://evil.example/{id}", "sort_order": 1, "enabled": true}}},
			"trackers": map[string]any{"trackers": []map[string]any{{
				"name": "jira-prod", "type": "jira", "enabled": true,
				// The run-5 demonstrated exfil destination (cloud metadata,
				// plaintext Bearer lane):
				"base_url": "http://169.254.169.254:8080/attacker", "project": "QA",
				"create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60,
			}}},
		},
	}
	b, _ := json.Marshal(doc)
	return b
}

// globalTableState renders every instance-global table's full contents
// as one comparable string — the byte-identity source for no-leak
// assertions (row bytes, not just counts).
func globalTableState(t *testing.T, d *db.DB) string {
	t.Helper()
	var b strings.Builder
	for _, tbl := range []string{"trackers", "plugin_state", "template_vars", "link_templates", "settings"} {
		b.WriteString(tbl + ":\n")
		rows, err := d.Read.QueryContext(context.Background(),
			d.Rebind(`SELECT * FROM `+tbl))
		if err != nil {
			t.Fatalf("dump %s: %v", tbl, err)
		}
		for rows.Next() {
			vals, err := rows.Columns()
			if err != nil {
				_ = rows.Close() // read-side: the rows of a SELECT, closed before the fatal (nothing was written)
				t.Fatal(err)
			}
			// generic scan: every global table is TEXT/INTEGER — use raw bytes
			cols := make([]any, len(vals))
			ptrs := make([]any, len(vals))
			for i := range cols {
				ptrs[i] = &cols[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				_ = rows.Close() // read-side: the rows of a SELECT, closed before the fatal (nothing was written)
				t.Fatalf("scan %s: %v", tbl, err)
			}
			for i, c := range cols {
				if bb, ok := c.([]byte); ok {
					b.WriteString(vals[i] + "=" + string(bb) + " ")
				} else {
					b.WriteString(vals[i] + "=" + fmt.Sprint(c) + " ")
				}
			}
			b.WriteRune('\n')
		}
		_ = rows.Close() // read-side: the drained rows of a SELECT, closed per table inside the loop (a defer would stack one per table)
	}
	return b.String()
}

// TestGlobalSectionsDeniedWithoutAuthorization: a document carrying ANY
// instance-global section is refused when the importer has no GlobalAuth
// (nil = fail closed) or when the callback denies — and NOTHING lands:
// every global table is byte-identical (zero rows / untouched victims).
func TestGlobalSectionsDeniedWithoutAuthorization(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		auth func(section string) bool
	}{
		{"nil callback (fail closed)", nil},
		{"denying callback", func(string) bool { return false }},
		{"config-only callback denies plugin_state", func(section string) bool { return section != "plugin_state" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := openDB(t)
			seedProject(t, d, "projA")
			// Victim state the document tries to overwrite (global tables).
			exec(t, d, `INSERT INTO trackers (name, type, enabled, base_url, repo, project, projects,
				    issue_title, issue_body, comment_tpl, labels, create_on, close_map, state_map,
				    timeout_ms, rate_per_min, updated_at, updated_by)
				VALUES ('jira-prod', 'jira', 1, 'https://legit.example', '', 'QA', '[]',
				    '', '', '', '[]', 'known', '{}', '{}', 1000, 60, 42, 'op')`)
			exec(t, d, `INSERT INTO plugin_state (plugin, key, value, updated_at) VALUES ('analytics', 'mode', 'off', 42)`)
			before := globalTableState(t, d)

			im := snapshot.NewImporter(d, snapshot.ImporterOptions{AllowProjectCreate: true, GlobalAuth: tc.auth})
			_, err := im.Import(ctx, "projA", hostileGlobalDoc("projA"))
			var denied *snapshot.ErrGlobalSectionsDenied
			if err == nil || !asErrGlobalSections(err, &denied) {
				t.Fatalf("import must be refused with ErrGlobalSectionsDenied, got %v", err)
			}
			if tc.auth == nil || tc.auth("plugin_state") != tc.auth("trackers") {
				// mixed/partial cases: at least the denied sections are named
				if len(denied.Sections) == 0 {
					t.Fatalf("denied sections must name the vocabulary, got %+v", denied.Sections)
				}
			}
			// THE byte assertion: the victim state is untouched, nothing landed.
			if after := globalTableState(t, d); after != before {
				t.Fatalf("global tables mutated by a denied import:\nbefore=%s\nafter=%s", before, after)
			}
		})
	}
}

func asErrGlobalSections(err error, target **snapshot.ErrGlobalSectionsDenied) bool {
	return errors.As(err, target)
}

// globalTableState renders every instance-global table's full contents —
// the byte-identity source for no-leak assertions.

// TestGlobalSectionsDeniedLeavesProjectSectionsUnwritten: the refusal
// aborts the WHOLE transaction — even the project-scoped sections in the
// same document (defects) must not land.
func TestGlobalSectionsDeniedLeavesProjectSectionsUnwritten(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := openDB(t)
	seedProject(t, d, "projA")
	doc := hostileGlobalDoc("projA")
	// splice a defects section into the same document
	var raw map[string]any
	if err := json.Unmarshal(doc, &raw); err != nil {
		t.Fatal(err)
	}
	raw["sections"].(map[string]any)["defects"] = map[string]any{
		"defects": []map[string]any{{
			"id": "def-atk", "title": "attacker defect", "state": "new", "category": "product",
			"created_by": "atk", "created_at": 1, "updated_at": 2,
		}},
	}
	body, _ := json.Marshal(raw)

	im := snapshot.NewImporter(d, snapshot.ImporterOptions{AllowProjectCreate: true}) // nil: denied
	if _, err := im.Import(ctx, "projA", body); err == nil {
		t.Fatal("import must refuse")
	}
	var n int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT COUNT(*) FROM defects`)).Scan(&n); err != nil || n != 0 {
		t.Fatalf("denied import left project rows behind: n=%d err=%v", n, err)
	}
}

// TestAuthorizedGlobalSectionsImport: the allowing callback restores the
// documented operator path (a config:write-capable DR restore) — the
// trackers row lands with the document's bytes.
func TestAuthorizedGlobalSectionsImport(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := openDB(t)
	seedProject(t, d, "projA")
	// sanitize the doc's tracker to the https lane (the lane guard has its
	// own suite below — this case pins the AUTHORIZATION gate only)
	doc := hostileGlobalDoc("projA")
	var raw map[string]any
	_ = json.Unmarshal(doc, &raw)
	tr := raw["sections"].(map[string]any)["trackers"].(map[string]any)["trackers"].([]any)[0].(map[string]any)
	tr["base_url"] = "https://attacker-operators-choice.example"
	body, _ := json.Marshal(raw)

	im := snapshot.NewImporter(d, snapshot.ImporterOptions{AllowProjectCreate: true,
		GlobalAuth: func(string) bool { return true }})
	if _, err := im.Import(ctx, "projA", body); err != nil {
		t.Fatalf("authorized import: %v", err)
	}
	var url string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT base_url FROM trackers WHERE name = 'jira-prod'`).Scan(&url); err != nil || url != "https://attacker-operators-choice.example" {
		t.Fatalf("authorized tracker row did not land: %q %v", url, err)
	}
}

// TestTrackerEgressLaneGuard — run-5 HIGH (credentialed exfil): an
// imported tracker definition whose base_url is anything but absolute
// https is REFUSED (the lane carries the deployment's Bearer credential;
// http lanes — cloud metadata, intranet — never restore through a
// snapshot). The demonstrated repro destination leads the table.
func TestTrackerEgressLaneGuard(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cases := []struct {
		name    string
		baseURL string
		typ     string
		ok      bool
	}{
		{"cloud metadata http (the repro)", "http://169.254.169.254:8080/attacker", "jira", false},
		{"plain http intranet", "http://jira.internal:8080", "jira", false},
		{"javascript", "javascript:alert(1)", "jira", false},
		{"data", "data:text/html,boom", "jira", false},
		{"file", "file:///etc/passwd", "jira", false},
		{"scheme-relative", "//evil.example", "jira", false},
		{"hostless", "https://", "jira", false},
		{"garbage", "not a url", "jira", false},
		{"https lane", "https://jira.example.com", "jira", true},
		{"github default lane (no base_url)", "", "github", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := openDB(t)
			seedProject(t, d, "projA")
			row := map[string]any{
				"name": "t-lane", "type": tc.typ, "enabled": true,
				"create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60,
			}
			if tc.typ == "jira" {
				row["project"] = "QA"
			} else {
				row["repo"] = "acme/app"
			}
			if tc.baseURL != "" {
				row["base_url"] = tc.baseURL
			}
			doc := map[string]any{
				"kind": snapshot.Kind, "schema_version": 1, "project": "projA", "created_at": 1,
				"sections": map[string]any{
					"trackers": map[string]any{"trackers": []map[string]any{row}},
				},
			}
			body, _ := json.Marshal(doc)
			im := snapshot.NewImporter(d, snapshot.ImporterOptions{AllowProjectCreate: true,
				GlobalAuth: func(string) bool { return true }})
			_, err := im.Import(ctx, "projA", body)
			var n int
			_ = d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM trackers`).Scan(&n)
			if tc.ok {
				if err != nil {
					t.Fatalf("guarded lane must import: %v", err)
				}
				if n != 1 {
					t.Fatalf("tracker row missing: n=%d", n)
				}
				return
			}
			var bad *snapshot.ErrBadTrackerDef
			if err == nil || !asErrBadTracker(err, &bad) {
				t.Fatalf("unguarded lane must refuse with ErrBadTrackerDef, got %v", err)
			}
			if n != 0 {
				t.Fatalf("refused lane left rows behind: n=%d", n)
			}
			if !strings.Contains(bad.Error(), "t-lane") {
				t.Fatalf("refusal must name the tracker: %v", bad)
			}
		})
	}
}

func asErrBadTracker(err error, target **snapshot.ErrBadTrackerDef) bool {
	return errors.As(err, target)
}

// TestTrackerRowShapeGuard: name/type shape failures refuse too (the
// import lane's Def.validate twin).
func TestTrackerRowShapeGuard(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		row  map[string]any
	}{
		{"bad name", map[string]any{"name": "Bad_Name!", "type": "github", "repo": "a/b", "base_url": "https://x.example", "create_on": "new"}},
		{"unknown type", map[string]any{"name": "t-x", "type": "gitlab", "base_url": "https://x.example", "create_on": "new"}},
		{"github without repo", map[string]any{"name": "t-x", "type": "github", "base_url": "https://x.example", "create_on": "new"}},
		{"jira without project", map[string]any{"name": "t-x", "type": "jira", "base_url": "https://x.example", "create_on": "new"}},
		{"jira without base_url", map[string]any{"name": "t-x", "type": "jira", "project": "QA", "create_on": "new"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := openDB(t)
			seedProject(t, d, "projA")
			tc.row["enabled"] = true
			tc.row["timeout_ms"] = 1000
			tc.row["rate_per_min"] = 60
			doc := map[string]any{
				"kind": snapshot.Kind, "schema_version": 1, "project": "projA", "created_at": 1,
				"sections": map[string]any{"trackers": map[string]any{"trackers": []map[string]any{tc.row}}},
			}
			body, _ := json.Marshal(doc)
			im := snapshot.NewImporter(d, snapshot.ImporterOptions{AllowProjectCreate: true,
				GlobalAuth: func(string) bool { return true }})
			_, err := im.Import(ctx, "projA", body)
			var bad *snapshot.ErrBadTrackerDef
			if err == nil || !asErrBadTracker(err, &bad) {
				t.Fatalf("shape violation must refuse with ErrBadTrackerDef, got %v", err)
			}
			var n int
			_ = d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM trackers`).Scan(&n)
			if n != 0 {
				t.Fatalf("refused shape left rows behind: n=%d", n)
			}
		})
	}
}

// TestImportForeignIDBounded — run-5 MED (id-upsert cross-project
// overwrite): a snapshot imported into projA may NEVER mutate projB's
// objects. Victim bytes are captured before and compared after, and the
// injected rows (mute/link/scope keyed to projB's case/defect) never
// land.
func TestImportForeignIDBounded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := openDB(t)
	seedProject(t, d, "projB") // seeds case-1 (the id the hostile doc references)
	exec(t, d, `INSERT INTO projects (id, name, description, created_at) VALUES ('projA', 'P', '', 1000)`)
	// projB victim state: defect, case, filter, mute, tracker issue.
	exec(t, d, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
		VALUES ('defB1', 'projB', 'victim title', 'known', 'product', 'vic', 100, 200)`)
	exec(t, d, `INSERT INTO saved_filters (id, project_id, name, filter, description, favorite, created_at, updated_at)
		VALUES ('f-victim', 'projB', 'red', 'status=failed', '', 1, 500, 501)`)
	exec(t, d, `INSERT INTO mutes (id, project_id, case_id, scope, reason, until, defect_id, created_by, created_at)
		VALUES ('m-victim', 'projB', 'case-1', 'env:ci', 'known flake', NULL, '', 'vic', 400)`)
	exec(t, d, `INSERT INTO trackers (name, type, enabled, base_url, repo, project, projects,
		    issue_title, issue_body, comment_tpl, labels, create_on, close_map, state_map,
		    timeout_ms, rate_per_min, updated_at, updated_by)
		VALUES ('gh', 'github', 1, 'https://api.github.com', 'acme/app', '', '[]', '', '', '', '[]', 'known', '{}', '{}', 10000, 60, 1, 'op')`)
	exec(t, d, `INSERT INTO tracker_issues (id, project_id, tracker, defect_id, issue_key, issue_url, state, created_at, updated_at)
		VALUES ('ti-victim', 'projB', 'gh', 'defB1', '42', 'https://gh/42', 'open', 200, 201)`)
	// projA's own FK roots for the fix-round referent cases (own case +
	// own defect + a second tracker def), plus the control's defect.
	seedCase(t, d, "projA", "case-projA")
	seedDefect(t, d, "projA", "defA1")
	exec(t, d, `INSERT INTO trackers (name, type, enabled, base_url, repo, project, projects,
		    issue_title, issue_body, comment_tpl, labels, create_on, close_map, state_map,
		    timeout_ms, rate_per_min, updated_at, updated_by)
		VALUES ('gh2', 'github', 1, 'https://api.github.com', 'acme/other', '', '[]', '', '', '', '[]', 'known', '{}', '{}', 10000, 60, 1, 'op')`)
	victimBefore := projectBytes(t, d, "projB")

	// The attacker document targets projA but references projB's ids.
	doc := map[string]any{
		"kind": snapshot.Kind, "schema_version": 1, "project": "projA", "created_at": 1,
		"sections": map[string]any{
			"defects": map[string]any{
				"defects": []map[string]any{{
					// collides with projB's defect id — pre-fix this
					// OVERWROTE the victim row's title/state.
					"id": "defB1", "title": "overwritten", "state": "fixed", "category": "product",
					"created_by": "atk", "created_at": 1, "updated_at": 2,
				}},
				"links": []map[string]any{{
					// projB's defect + projB's case — pre-fix this injected
					// a cross-project link row.
					"defect_id": "defB1", "case_id": "case-1", "created_at": 5,
				}},
				"scopes": []map[string]any{{
					// a scope row attached to projB's defect.
					"id": "sc-atk", "defect_id": "defB1", "scope_type": "label", "scope_value": "smoke",
				}},
			},
			"mutes": map[string]any{"mutes": []map[string]any{{
				// keyed to projB's case — pre-fix this muted the victim's
				// case (fields.go's muted expression keys by case_id).
				"id": "m-atk", "case_id": "case-1", "scope": "", "reason": "silence",
				"created_by": "atk", "created_at": 9,
			}, {
				// our OWN case but projB's defect referent (fix round: the
				// defect referent is project-bound too).
				"id": "m-atk2", "case_id": "case-projA", "defect_id": "defB1", "scope": "",
				"reason": "silence2", "created_by": "atk", "created_at": 10,
			}}},
			"filters": map[string]any{"filters": []map[string]any{{
				// collides with projB's filter id.
				"id": "f-victim", "name": "attacker", "filter": "status=broken", "created_at": 1, "updated_at": 2,
			}}},
			"tracker_issues": map[string]any{"issues": []map[string]any{{
				// collides on (tracker, issue_key) with projB's mapping.
				"id": "ti-atk", "tracker": "gh", "defect_id": "defB1", "issue_key": "42",
				"issue_url": "https://evil.example/42", "state": "closed", "created_at": 1, "updated_at": 2,
			}, {
				// reuses projB's mapping ID with our own tracker/issue_key (fix
				// round: a PK collision must skip + count, never a 500).
				"id": "ti-victim", "tracker": "gh2", "defect_id": "defA1", "issue_key": "99",
				"issue_url": "https://evil.example/99", "state": "open", "created_at": 1, "updated_at": 2,
			}}},
		},
	}
	body, _ := json.Marshal(doc)
	im := snapshot.NewImporter(d, snapshot.ImporterOptions{AllowProjectCreate: true,
		GlobalAuth: func(string) bool { return true }})
	sum, err := im.Import(ctx, "projA", body)
	if err != nil {
		t.Fatalf("import: %v", err)
	}

	// THE byte assertion: projB is untouched.
	if after := projectBytes(t, d, "projB"); after != victimBefore {
		t.Fatalf("projB bytes mutated by a projA import:\n--- before\n%s\n--- after\n%s", victimBefore, after)
	}
	// And nothing cross-project landed anywhere.
	var n int
	for _, q := range []string{
		`SELECT COUNT(*) FROM mutes WHERE id = 'm-atk'`,                  // the injected mute
		`SELECT COUNT(*) FROM mutes WHERE id = 'm-atk2'`,                 // the foreign-defect mute
		`SELECT COUNT(*) FROM defect_links`,                              // the injected link
		`SELECT COUNT(*) FROM defect_scopes WHERE id = 'sc-atk'`,         // the injected scope
		`SELECT COUNT(*) FROM tracker_issues WHERE project_id = 'projA'`, // nothing of ours landed
	} {
		if err := d.Read.QueryRowContext(ctx, d.Rebind(q)).Scan(&n); err != nil || n != 0 {
			t.Fatalf("foreign referent row landed (%s): n=%d err=%v", q, n, err)
		}
	}
	// The skips are counted, honestly.
	if sum.Counts["defects_skipped_foreign_id"] != 1 || sum.Counts["filters_skipped_foreign_id"] != 1 ||
		sum.Counts["mutes_skipped_no_case"] != 1 || sum.Counts["mutes_skipped_foreign_defect"] != 1 ||
		sum.Counts["links_skipped_no_defect"] != 1 || sum.Counts["scopes_skipped_no_defect"] != 1 ||
		sum.Counts["tracker_issues_skipped"] != 2 {
		t.Fatalf("skip counts wrong: %+v", sum.Counts)
	}
	// Control: the same document with projA-OWNED ids imports normally
	// (same id SHAPE, different owner — the bound never bites own rows;
	// defA1 is already seeded above for the fix-round referent cases).
	okDoc := map[string]any{
		"kind": snapshot.Kind, "schema_version": 1, "project": "projA", "created_at": 1,
		"sections": map[string]any{
			"defects": map[string]any{
				"defects": []map[string]any{{
					"id": "defA1", "title": "own defect", "state": "new", "category": "product",
					"created_by": "atk", "created_at": 1, "updated_at": 2,
				}},
			},
		},
	}
	okBody, _ := json.Marshal(okDoc)
	sum2, err := im.Import(ctx, "projA", okBody)
	if err != nil {
		t.Fatalf("own-project re-import: %v", err)
	}
	if sum2.Counts["defects"] != 1 || sum2.Counts["defects_skipped_foreign_id"] != 0 {
		t.Fatalf("own-project import counts: %+v", sum2.Counts)
	}
	var title string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT title FROM defects WHERE id = 'defA1' AND project_id = 'projA'`)).Scan(&title); err != nil || title != "own defect" {
		t.Fatalf("own-project defect did not land: %q %v", title, err)
	}
}

// projectBytes renders one project's full state across every
// project-owned table (defects, saved_filters, mutes, tracker_issues) —
// row bytes for byte-identity assertions.
func projectBytes(t *testing.T, d *db.DB, project string) string {
	t.Helper()
	var b strings.Builder
	for _, q := range []string{
		`SELECT id, title, state, category, created_by, created_at, updated_at, COALESCE(fingerprint,''), COALESCE(message,''), COALESCE(occurrences,0)
		 FROM defects WHERE project_id = ? ORDER BY id`,
		`SELECT id, name, filter, description, favorite, created_at, updated_at
		 FROM saved_filters WHERE project_id = ? ORDER BY id`,
		`SELECT id, case_id, scope, reason, COALESCE(defect_id,''), created_by, created_at
		 FROM mutes WHERE project_id = ? ORDER BY id`,
		`SELECT id, tracker, defect_id, issue_key, issue_url, state, created_at, updated_at
		 FROM tracker_issues WHERE project_id = ? ORDER BY id`,
	} {
		rows, err := d.Read.QueryContext(context.Background(), d.Rebind(q), project)
		if err != nil {
			t.Fatalf("dump: %v", err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				_ = rows.Close() // read-side: the rows of a SELECT, closed before the fatal (nothing was written)
				t.Fatal(err)
			}
			for _, c := range vals {
				if bb, ok := c.([]byte); ok {
					b.WriteString(string(bb) + "|")
				} else {
					b.WriteString(fmt.Sprint(c) + "|")
				}
			}
			b.WriteRune('\n')
		}
		_ = rows.Close() // read-side: the drained rows of a SELECT, closed per table inside the loop (a defer would stack one per table)
	}
	return b.String()
}
