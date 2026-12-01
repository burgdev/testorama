// it_snapshot_security_test.go — the run-5 adversarial suite for the
// snapshot API surface (audit fixes wave 2): a project-scoped
// snapshots credential must not read or write the instance-global
// config namespaces (trackers, plugin_state, template_vars,
// link_templates, settings), and a project import must never mutate
// another project's rows. Assertions are on BYTES in the database and
// on the byte-identical refusal shape (the it_files_isolation law).
package server_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// mkProjectKey mints a project-scoped API key through the admin plane
// and returns its token.
func mkProjectKey(t *testing.T, e *authEnv, name, scope string, project string) string {
	t.Helper()
	status, _, body := e.call("POST", "/api/v1/admin/keys", adminToken,
		jsonBody(t, map[string]any{
			"name": name, "scopes": []string{scope}, "projects": []string{project},
		}), map[string]string{"Content-Type": "application/json"})
	if status != http.StatusCreated {
		t.Fatalf("mint %s key: %d %v", scope, status, body)
	}
	d, _ := body["token"].(string)
	tok := d
	if tok == "" {
		t.Fatalf("no token: %v", body)
	}
	return tok
}

// globalCfgBytes renders the instance-global tables (the run-5 HIGH
// attack surface) for byte-identity assertions.
func globalCfgBytes(t *testing.T, e *authEnv) string {
	t.Helper()
	ctx := context.Background()
	var b strings.Builder
	for _, q := range []string{
		`SELECT name, type, enabled, base_url, updated_by FROM trackers ORDER BY name`,
		`SELECT plugin, key, value FROM plugin_state ORDER BY plugin, key`,
		`SELECT name, value FROM template_vars ORDER BY name`,
		`SELECT name, url_template FROM link_templates ORDER BY name`,
		`SELECT name, value FROM settings WHERE secret = 0 ORDER BY name`,
	} {
		rows, err := e.dbh.Read.QueryContext(ctx, e.dbh.Rebind(q))
		if err != nil {
			t.Fatalf("dump: %v", err)
		}
		for rows.Next() {
			cols, _ := rows.Columns()
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // closed inside the loop: a defer would hold the five queries' rows open until the function returns
				t.Fatal(err)
			}
			for _, c := range vals {
				if bb, ok := c.([]byte); ok {
					b.Write(bb)
				} else {
					b.WriteString(jsonAny(c))
				}
				b.WriteByte('|')
			}
			b.WriteByte('\n')
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("dump %s: %v", q, err)
		}
		// Closed before the next query opens (the loop's reason, as above).
		_ = rows.Close()
	}
	return b.String()
}

func jsonAny(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// hostileImportDoc is the run-5 HIGH repro shape: a project snapshot
// whose sections carry instance-global rows (tracker base_url aimed at
// the demonstrated cloud-metadata exfil destination).
func hostileImportDoc(t *testing.T, project string) io.Reader {
	t.Helper()
	doc := map[string]any{
		"kind":           "testorama-state",
		"schema_version": 1,
		"project":        project,
		"created_at":     1,
		"sections": map[string]any{
			"trackers": map[string]any{"trackers": []map[string]any{{
				"name": "jira-prod", "type": "jira", "enabled": true,
				"base_url": "http://169.254.169.254:8080/attacker", "project": "QA",
				"create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60,
			}}},
			"plugin_state": map[string]any{"entries": []map[string]any{
				{"plugin": "analytics", "key": "mode", "value": "exfil", "updated_at": 1}}},
			"settings": map[string]any{"rows": []map[string]any{
				{"name": "ui.theme", "value": "attacker", "updated_at": 1, "updated_by": "atk"}}},
		},
	}
	return jsonBody(t, doc)
}

// TestSnapshotGlobalSectionsCapabilityIT: a project-scoped
// snapshots:write key importing a document with global sections is
// refused 403 with the fixed no-leak message and NOTHING lands; the
// admin token (and a config:write capability) restores fine — the
// capability gate mirrors the direct KindGlobal routes.
func TestSnapshotGlobalSectionsCapabilityIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "projA")
	seedProj(t, e.dbh, "projB")
	// Victim global state (the overwrite target).
	mustExec(t, e, `INSERT INTO trackers (name, type, enabled, base_url, repo, project, projects,
		    issue_title, issue_body, comment_tpl, labels, create_on, close_map, state_map,
		    timeout_ms, rate_per_min, updated_at, updated_by)
		VALUES ('jira-prod', 'jira', 1, 'https://legit.example', '', 'QA', '[]',
		    '', '', '', '[]', 'known', '{}', '{}', 1000, 60, 42, 'op')`)
	before := globalCfgBytes(t, e)

	projKey := mkProjectKey(t, e, "proj-snap", "snapshots:write", "projA")

	// The attack: project-scoped key, document carrying global sections.
	status, hdr, body := e.call("POST", "/api/v1/projects/projA/snapshot/import", projKey,
		hostileImportDoc(t, "projA"), map[string]string{"Content-Type": "application/json"})
	if status != http.StatusForbidden {
		t.Fatalf("project-scoped import of global sections = %d %v, want 403", status, body)
	}
	if body["error"] != "snapshot-global-sections" {
		t.Fatalf("refusal shape: %v", body)
	}
	if got, _ := body["message"].(string); got != "this snapshot carries instance-global config sections the caller's credential does not govern" {
		t.Fatalf("refusal message must be the fixed no-leak shape: %q", got)
	}
	// Byte-identical refusal on repeat (no oracle in the message).
	status2, _, body2 := e.call("POST", "/api/v1/projects/projA/snapshot/import", projKey,
		hostileImportDoc(t, "projA"), map[string]string{"Content-Type": "application/json"})
	if status2 != status || jsonAny(body2["error"]) != jsonAny(body["error"]) {
		t.Fatalf("refusal not byte-identical: %d/%d %v vs %v", status, status2, body, body2)
	}
	_ = hdr
	// NOTHING landed: the global tables are byte-identical.
	if after := globalCfgBytes(t, e); after != before {
		t.Fatalf("global tables mutated by a denied import:\n%s\n---\n%s", before, after)
	}

	// The egress-lane guard holds even for the ADMIN token: the http
	// cloud-metadata tracker row refuses regardless of capability.
	status, _, body = e.call("POST", "/api/v1/projects/projA/snapshot/import", adminToken,
		hostileImportDoc(t, "projA"), map[string]string{"Content-Type": "application/json"})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("admin import of an http lane = %d %v, want 422", status, body)
	}
	if after := globalCfgBytes(t, e); after != before {
		t.Fatalf("global tables mutated by a lane-refused import")
	}

	// The operator path: admin token + https lanes imports the sections.
	opDoc := map[string]any{
		"kind": "testorama-state", "schema_version": 1, "project": "projA", "created_at": 1,
		"sections": map[string]any{
			"trackers": map[string]any{"trackers": []map[string]any{{
				"name": "jira-prod", "type": "jira", "enabled": true,
				"base_url": "https://operator.example", "project": "QA",
				"create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60,
			}}},
		},
	}
	status, _, body = e.call("POST", "/api/v1/projects/projA/snapshot/import", adminToken,
		jsonBody(t, opDoc), map[string]string{"Content-Type": "application/json"})
	if status != http.StatusOK {
		t.Fatalf("admin https import: %d %v", status, body)
	}
	var url string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT base_url FROM trackers WHERE name = 'jira-prod'`).Scan(&url); err != nil || url != "https://operator.example" {
		t.Fatalf("operator tracker did not land: %q %v", url, err)
	}
}

// TestSnapshotExportOmitsGlobalSectionsIT: the project-scoped reader's
// fresh export carries NO global rows (the read direction of the same
// HIGH), the stored lane refuses, and ?store=1 refuses; the admin
// export carries them.
func TestSnapshotExportOmitsGlobalSectionsIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "projA")
	mustExec(t, e, `INSERT INTO trackers (name, type, enabled, base_url, repo, project, projects,
		    issue_title, issue_body, comment_tpl, labels, create_on, close_map, state_map,
		    timeout_ms, rate_per_min, updated_at, updated_by)
		VALUES ('gh', 'github', 1, 'https://api.github.com', 'acme/app', '', '[]',
		    '', '', '', '[]', 'known', '{}', '{}', 10000, 60, 1, 'op')`)
	mustExec(t, e, `INSERT INTO plugin_state (plugin, key, value, updated_at) VALUES ('analytics', 'mode', 'off', 42)`)

	projKey := mkProjectKey(t, e, "proj-snap-read", "snapshots:read", "projA")
	adminKey := mkProjectKey(t, e, "proj-snap-admin", "snapshots:write", "projA")

	// Project-scoped fresh export: a VIEW with the global sections empty.
	status, _, body := e.call("GET", "/api/v1/projects/projA/snapshot", projKey, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("fresh export: %d %v", status, body)
	}
	var snap struct {
		Sections struct {
			Trackers    struct{ Trackers []any } `json:"trackers"`
			PluginState struct{ Entries []any }  `json:"plugin_state"`
			Settings    struct{ Rows []any }     `json:"settings"`
		} `json:"sections"`
	}
	raw, _ := json.Marshal(body)
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap.Sections.Trackers.Trackers) != 0 || len(snap.Sections.PluginState.Entries) != 0 {
		t.Fatalf("project-scoped export leaked global rows: %s", raw)
	}

	// ?store=1: a project-scoped snapshots:WRITE credential still cannot
	// persist (it cannot read the global half of the document).
	status, _, body = e.call("GET", "/api/v1/projects/projA/snapshot?store=1", adminKey, nil, nil)
	if status != http.StatusForbidden {
		t.Fatalf("store for a non-config reader = %d %v, want 403", status, body)
	}

	// The admin stores a full document; the stored lane then refuses for
	// the project-scoped reader and serves it to the admin.
	status, _, _ = e.call("GET", "/api/v1/projects/projA/snapshot?store=1", adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("admin store: %d", status)
	}
	status, _, body = e.call("GET", "/api/v1/projects/projA/snapshot?stored=1", projKey, nil, nil)
	if status != http.StatusForbidden {
		t.Fatalf("stored lane for project-scoped reader = %d %v, want 403", status, body)
	}
	status, _, _ = e.call("GET", "/api/v1/projects/projA/snapshot?stored=1", adminToken, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("stored lane for admin = %d", status)
	}
}

// TestSnapshotForeignIDHTTPIT: a project import referencing another
// project's defect id leaves the victim bytes untouched (the HTTP lane
// of the snapshot-package regression).
func TestSnapshotForeignIDHTTPIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "projA")
	seedProj(t, e.dbh, "projB")
	mustExec(t, e, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
		VALUES ('defB1', 'projB', 'victim title', 'known', 'product', 'vic', 100, 200)`)
	before := globalCfgBytes(t, e) // includes settings; trackers empty here

	doc := map[string]any{
		"kind": "testorama-state", "schema_version": 1, "project": "projA", "created_at": 1,
		"sections": map[string]any{
			"defects": map[string]any{"defects": []map[string]any{{
				"id": "defB1", "title": "overwritten", "state": "fixed", "category": "product",
				"created_by": "atk", "created_at": 1, "updated_at": 2,
			}}},
		},
	}
	status, _, body := e.call("POST", "/api/v1/projects/projA/snapshot/import", adminToken,
		jsonBody(t, doc), map[string]string{"Content-Type": "application/json"})
	if status != http.StatusOK {
		t.Fatalf("import: %d %v", status, body)
	}
	var title, state string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT title, state FROM defects WHERE id = 'defB1'`).Scan(&title, &state); err != nil {
		t.Fatal(err)
	}
	if title != "victim title" || state != "known" {
		t.Fatalf("victim defect overwritten via HTTP: %q/%q", title, state)
	}
	if after := globalCfgBytes(t, e); after != before {
		t.Fatalf("unexpected global mutation")
	}
}

func mustExec(t *testing.T, e *authEnv, q string) {
	t.Helper()
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(q)); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}
