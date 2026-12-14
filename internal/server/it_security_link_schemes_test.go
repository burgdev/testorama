// it_security_link_schemes_test.go — the link-template scheme allowlist
// battery (openspec add-security-gates task 8.4, link-templates delta):
// http/https/mailto on save (400 naming the disallowed scheme), the drop
// of disallowed links after rendering (a variable value can never widen
// the scheme), and the stored-offender admin check (the config surface's
// invalid_scheme flag — the "doctor" equivalent for legacy rows).
package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// TestLinkSchemeAllowlistOnSave — the save-time gate: disallowed and
// schemeless prefixes answer 400 naming the scheme; http(s) and mailto
// prefixes (and templates that OPEN with a variable) save cleanly.
func TestLinkSchemeAllowlistOnSave(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)

	bad := []struct{ tpl, wantErr string }{
		{"javascript:alert(1)", "javascript"},
		{"javascript:alert(1)/{props.branch}", "javascript"},
		{"data:text/html,<b>/{props.branch}", "data"},
		{"vbscript:msgbox/{props.branch}", "vbscript"},
		{"file:///etc/{props.branch}", "file"},
		{"gitlab.com/{props.branch}/-/commit/{props.hash}", "no scheme"},
		{"//cdn.example.com/{props.branch}", "no scheme"},
	}
	for _, b := range bad {
		st, body := putJSON(t, e, "/api/v1/config/links", map[string]any{
			"links": []map[string]any{{"name": "probe", "url_template": b.tpl}},
		})
		if st != http.StatusBadRequest {
			t.Fatalf("save %q = %d, want 400 (body %v)", b.tpl, st, body)
		}
		msg, _ := body["message"].(string)
		if !strings.Contains(msg, b.wantErr) {
			t.Errorf("save %q refusal = %q, want it naming %q", b.tpl, msg, b.wantErr)
		}
	}

	good := []struct{ name, tpl string }{
		{"ok-https", "https://git.example.com/{props.project}/-/commit/{props.hash}"},
		{"ok-http", "http://ci.internal/{props.branch|raw}"},
		{"ok-mailto", "mailto:team+{props.project}@example.com"},
		{"ok-var", "{props.link}"}, // opens with a variable: the render gate owns it
	}
	for _, g := range good {
		st, body := putJSON(t, e, "/api/v1/config/links", map[string]any{
			"links": []map[string]any{{"name": g.name, "url_template": g.tpl}},
		})
		if st != http.StatusOK {
			t.Fatalf("save %q = %d, want 200 (body %v)", g.tpl, st, body)
		}
	}
}

// TestLinkSchemeDropsRenderedOffenders — the render-side gate: a
// template whose VARIABLE injects a disallowed scheme renders NO link
// (the value stays plain text client-side), and a mailto render
// survives.
func TestLinkSchemeDropsRenderedOffenders(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	// The fixture run (branch=main) plus two crafted props: the payload
	// and a mailto address (planted as ingest data would write them).
	id := seedTestRun(t, e, "demo", "link-scheme-render", true)
	for k, v := range map[string]string{
		"payload": "javascript:alert(1)",
		"mailto":  "team@example.com",
	} {
		if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
			`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'file')`),
			id, k, v); err != nil {
			t.Fatal(err)
		}
	}
	putJSON(t, e, "/api/v1/config/links", map[string]any{
		"links": []map[string]any{
			{"name": "payload", "url_template": "{props.payload}"},
			{"name": "mailto", "url_template": "mailto:{props.mailto}"},
			{"name": "site", "url_template": "https://example.com/{props.mailto}"},
		}})

	st, _, body := getJSON(t, e, "/api/v1/projects/demo/testruns/"+id)
	if st != http.StatusOK {
		t.Fatalf("run detail: %d %v", st, body)
	}
	links := listLinks(t, dataMap(t, body))
	var names []string
	for _, l := range links {
		names = append(names, l["name"])
		if u, ok := l["url"]; ok && strings.HasPrefix(u, "javascript:") {
			t.Fatalf("LEAK: rendered link carries the payload URL: %v", l)
		}
	}
	joined := strings.Join(names, ",")
	if !strings.Contains(joined, "mailto") {
		t.Errorf("mailto link dropped by the render gate (the allowlist carries it): links=%v", names)
	}
	if !strings.Contains(joined, "site") {
		t.Errorf("plain https link dropped: links=%v", names)
	}
	if strings.Contains(joined, "payload") {
		t.Errorf("javascript:-payload link rendered: links=%v", names)
	}
}

// TestLinkSchemeStoredOffenderFlag — the equivalent admin check: a legacy
// row (planted by SQL, predating the save-time gate) is REPORTED by the
// config surface (invalid_scheme) and its links never render.
func TestLinkSchemeStoredOffenderFlag(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	// The legacy offender, straight into the table the way an
	// pre-allowlist deployment would have stored it.
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO link_templates (name, scope, label, icon, url_template, condition, description, sort_order, enabled)
		 VALUES ('legacy-js', 'run', '', '', 'javascript:alert(1)/{props.branch}', '', '', 0, 1)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO link_templates (name, scope, label, icon, url_template, condition, description, sort_order, enabled)
		 VALUES ('legacy-ok', 'run', '', '', 'https://example.com/{props.branch}', '', '', 1, 1)`)); err != nil {
		t.Fatal(err)
	}

	st, body := doJSON(t, e, http.MethodGet, "/api/v1/config/links", nil)
	if st != http.StatusOK {
		t.Fatalf("links list: %d %v", st, body)
	}
	var flagged, clean bool
	for _, l := range dataMap(t, body)["links"].([]any) {
		m, _ := l.(map[string]any)
		switch m["name"] {
		case "legacy-js":
			flagged = m["invalid_scheme"] == true
		case "legacy-ok":
			clean = m["invalid_scheme"] == nil || m["invalid_scheme"] == false
		}
	}
	if !flagged {
		t.Errorf("stored javascript: offender not flagged invalid_scheme: %v", dataMap(t, body)["links"])
	}
	if !clean {
		t.Errorf("the clean https template wrongly flagged: %v", dataMap(t, body)["links"])
	}
}
