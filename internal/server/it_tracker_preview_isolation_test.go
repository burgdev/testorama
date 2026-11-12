package server_test

// it_tracker_preview_isolation_test.go — the run-4 LOW regression
// (tracker-preview-config-read-cross-project-defect-disclosure): a
// narrow admin-issued config:read global key must NOT read another
// project's defect data through the config-plane preview — after
// LoadDefect the principal needs defects:read in the DEFECT's own
// project; the refusal is the same no-leak 404 as the project plane.

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestTrackerPreviewConfigReadCrossProjectDefectDisclosure(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO projects (id, name, created_at) VALUES ('victim', 'victim', ?), ('own-proj', 'own-proj', ?)`), now, now); err != nil {
		t.Fatal(err)
	}
	// The fix-round case's own-project defect.
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
		 VALUES ('defect-own-1', 'own-proj', 'OWN-DEFECT-TITLE', 'known', 'product', 'alice', 1, 2, 3)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, message, occurrences)
		 VALUES ('defect-victim-1', 'victim', 'SECRET-VICTIM-TITLE', 'known', 'product', 'alice', 1, 2, 'SECRET-FP', 'SECRET-VICTIM-MESSAGE', 7)`)); err != nil {
		t.Fatal(err)
	}

	// The attacker: an admin-issued narrow global key scoped ONLY to
	// config:read (the documented delegation the plane deliberately
	// admits — e.g. a CI template-lint key).
	_, _, out := e.call("POST", "/api/v1/admin/keys", adminToken,
		jsonBody(t, map[string]any{"name": "ci-template-lint", "scopes": []string{"config:read"}}), nil)
	cfgTok, _ := out["token"].(string)
	if cfgTok == "" {
		t.Fatalf("key mint: %v", out)
	}

	preview := map[string]any{
		"def": map[string]any{
			"name": "preview-probe", "type": "github", "repo": "acme/probe",
			"issue_title": "[{defect.category}] {defect.title}",
			"issue_body":  "MSG:{defect.message} FP:{defect.fingerprint} OCC:{defect.occurrences}",
		},
		"defect_id": "defect-victim-1",
	}

	// Control: the key really is on the config plane (preview reachable —
	// a bogus defect id answers the defect 404, not a scope 403).
	code, _, body := e.call("POST", "/api/v1/config/trackers/preview", cfgTok,
		jsonBody(t, map[string]any{
			"def": preview["def"], "defect_id": "no-such-defect"}), nil)
	if code != 404 || !strings.Contains(fmt.Sprint(body), "no such defect") {
		t.Fatalf("control preview (bogus id) = %d %v, want the defect 404", code, body)
	}

	// The attack: the foreign project's defect must NOT render — the
	// same 404 bytes as the bogus-id control (no existence oracle).
	code, _, body = e.call("POST", "/api/v1/config/trackers/preview", cfgTok, jsonBody(t, preview), nil)
	if code != 404 {
		t.Fatalf("foreign-defect preview = %d %v, want 404", code, body)
	}
	if b := fmt.Sprint(body); !strings.Contains(b, "SECRET") {
		_ = b // no secrets may leak — checked below on the raw render
	}
	for _, leak := range []string{"SECRET-VICTIM-TITLE", "SECRET-VICTIM-MESSAGE", "SECRET-FP"} {
		if strings.Contains(fmt.Sprint(body), leak) {
			t.Fatalf("cross-project leak: %s rendered: %v", leak, body)
		}
	}
	if strings.Contains(fmt.Sprint(body), "OCC:7") {
		t.Fatalf("occurrence count leaked: %v", body)
	}

	// The same key stays OFF the project defect plane (the control the
	// audit demonstrated: 403 there).
	if code, _, _ := e.call("GET", "/api/v1/projects/victim/defects", cfgTok, nil, nil); code != 404 && code != 403 {
		t.Fatalf("project plane via config key = %d, want 403/404", code)
	}

	// Fix-round regression: a key RESTRICTED to one project holding BOTH
	// defects:read and config:read (KindKey has nil ProjectScopes, so
	// GrantsIn alone fell back to the flat set with no project check):
	// the foreign project's defect is still the no-leak 404, the key's
	// OWN project's defect renders.
	_, _, out = e.call("POST", "/api/v1/admin/keys", adminToken,
		jsonBody(t, map[string]any{"name": "own-scoped", "scopes": []string{"config:read", "defects:read"},
			"projects": []string{"own-proj"}}), nil)
	scopedTok, _ := out["token"].(string)
	if scopedTok == "" {
		t.Fatalf("scoped key mint: %v", out)
	}
	if code, _, body := e.call("POST", "/api/v1/config/trackers/preview", scopedTok,
		jsonBody(t, map[string]any{"def": preview["def"], "defect_id": "defect-victim-1"}), nil); code != http.StatusNotFound {
		t.Fatalf("restricted-key foreign-defect preview = %d %v, want 404", code, body)
	}
	if code, _, body := e.call("POST", "/api/v1/config/trackers/preview", scopedTok,
		jsonBody(t, map[string]any{"def": preview["def"], "defect_id": "defect-own-1"}), nil); code != http.StatusOK || !strings.Contains(fmt.Sprint(body), "OWN-DEFECT-TITLE") {
		t.Fatalf("restricted-key own-defect preview = %d %v, want 200 with render", code, body)
	}

	// Legit holders keep the preview: the admin token (unrestricted) and
	// a read:* key of the defect's OWN project both render.
	code, _, body = e.call("POST", "/api/v1/config/trackers/preview", adminToken, jsonBody(t, preview), nil)
	if code != 200 || !strings.Contains(fmt.Sprint(body), "SECRET-VICTIM-TITLE") {
		t.Fatalf("admin preview = %d %v, want 200 with render", code, body)
	}
	_, _, out = e.call("POST", "/api/v1/admin/keys", adminToken,
		jsonBody(t, map[string]any{"name": "victim-reader", "scopes": []string{"read:*"}, "projects": []string{"victim"}}), nil)
	victimTok, _ := out["token"].(string)
	// read:* grants defects:read in the own project — but the preview
	// route itself needs config:read (admin resource): the reader key
	// pi-lens-ignore: typecheck
	// answers 403 there, proving the gate only admits config-plane
	// holders whose grants ALSO cover the defect's project.
	if code, _, _ := e.call("POST", "/api/v1/config/trackers/preview", victimTok, jsonBody(t, preview), nil); code != 403 {
		t.Fatalf("victim read:* preview = %d, want 403 (config:read needed)", code)
	}
}

// TestTrackerPreviewRestrictedKeyProjectBound (fix round): a key
// RESTRICTED to its own project carrying BOTH defects:read and
// config:read still cannot preview a foreign project's defect -
// GrantsIn alone fell back to flat scopes for keys (ProjectScopes is
// nil for KindKey), so the AllowedProject bound is required too.
func TestTrackerPreviewRestrictedKeyProjectBound(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	for _, p := range []string{"alpha", "victim"} {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
			`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`), p, p, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, message, occurrences)
		 VALUES ('defect-victim-2', 'victim', 'SECRET2-TITLE', 'known', 'product', 'alice', 1, 2, 'SECRET2-FP', 'SECRET2-MSG', 3)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, message, occurrences)
		 VALUES ('defect-alpha-1', 'alpha', 'OWN-TITLE', 'known', 'product', 'alice', 1, 2, 'OWN-FP', 'OWN-MSG', 1)`)); err != nil {
		t.Fatal(err)
	}

	_, restricted := e.createKey(keyBody("alpha-both", []string{"alpha"},
		[]string{"defects:read", "config:read"}, ""))

	preview := func(defectID string) (int, http.Header, map[string]any) {
		return e.call("POST", "/api/v1/config/trackers/preview", restricted,
			jsonBody(t, map[string]any{
				"def": map[string]any{
					"name": "probe", "type": "github", "repo": "acme/probe",
					"issue_title": "[{defect.category}] {defect.title}",
					"issue_body":  "M:{defect.message}",
				},
				"defect_id": defectID}), nil)
	}

	// Foreign defect: the same no-leak 404 (no existence oracle, no bytes).
	if code, _, body := preview("defect-victim-2"); code != 404 {
		t.Fatalf("restricted-key foreign preview = %d %v, want 404", code, body)
	} else if b := fmt.Sprint(body); strings.Contains(b, "SECRET2") {
		t.Fatalf("cross-project leak: %v", body)
	}

	// Own project: renders (the restriction must not over-block).
	if code, _, body := preview("defect-alpha-1"); code != 200 || !strings.Contains(fmt.Sprint(body), "OWN-TITLE") {
		t.Fatalf("restricted-key own-project preview = %d %v, want 200 render", code, body)
	}
}
