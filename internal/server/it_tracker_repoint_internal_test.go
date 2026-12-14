// it_tracker_repoint_internal_test.go — the B4-02 token-repoint probe
// (fable's sketch: "if a def's base_url is editable while its stored
// token is retained, repointing the def exfiltrates someone else's
// credential — Authorization: Bearer goes to the new host"). Tokens
// attach to tracker defs BY NAME from the env/file layer, so an API
// writer who moves a def's host while keeping its name would carry the
// retained bearer credential wherever they pointed it. The guard:
// a host change on a token-holding def requires re-supplying the token
// (rename → fresh env token binds, or rotate the deployment token).
package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestTrackerHostChangeRequiresTokenReentry(t *testing.T) {
	e := bootSweepEnv(t, nil)
	// The deployment-held token for the def named "repoint" (env layer —
	// the API never carries secrets; the store resolves it by name) and
	// the operator's HOST DECLARATION (fix-b4-23: the token resolves only
	// on the declared host — this is what makes the def token-holding at
	// the old host, the guard's premise).
	t.Setenv("TESTORAMA_TRACKER_REPOINT_TOKEN", "tok_repoint_secret_0123456789")
	t.Setenv("TESTORAMA_TRACKER_REPOINT_HOST", "jira-old.corp.example")
	oldDef := map[string]any{"name": "repoint", "type": "github",
		"base_url": "http://jira-old.corp.example", "repo": "org/repo"}
	if status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{oldDef}}); status != http.StatusOK {
		t.Fatalf("seed def: %d %v", status, body)
	}
	// Repoint the SAME name at a new host: refused — the retained env
	// token must not travel to the writer's chosen host.
	repointed := map[string]any{"name": "repoint", "type": "github",
		"base_url": "http://attacker.example", "repo": "org/repo"}
	status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{repointed}})
	if status != http.StatusBadRequest {
		t.Fatalf("host change with retained token = %d %v, want 400 — the credential must not follow the def to the writer's host", status, body)
	}
	if code, _ := body["error"].(string); code != "tracker-host-change-needs-token" {
		t.Fatalf("refusal code = %q, want tracker-host-change-needs-token (body %v)", code, body)
	}
	// The stored def is UNTOUCHED: the repoint never landed.
	defs, err := e.srv.trkStore.APIDefs(t.Context(), "")
	if err != nil || len(defs) != 1 || defs[0].BaseURL != "http://jira-old.corp.example" {
		t.Fatalf("stored def after the refused repoint = %+v (err %v) — the old host must stand", defs, err)
	}
	// The honest re-supply lane: a RENAMED def at the new host is a
	// plain edit (no token binds to the new name — the deployment
	// supplies one deliberately for it).
	renamed := map[string]any{"name": "repoint2", "type": "github",
		"base_url": "http://attacker.example", "repo": "org/repo"}
	if status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{renamed}}); status != http.StatusOK {
		t.Fatalf("renamed def at the new host = %d %v, want 200 (re-supply by rename)", status, body)
	}
	// A token-less def may move freely (nothing travels with it).
	if status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{{
			"name": "repoint2", "type": "github",
			"base_url": "http://moved-again.example", "repo": "org/repo"}}}); status != http.StatusOK {
		t.Fatalf("token-less host move = %d %v, want 200", status, body)
	}
}

func TestTrackerRecreateAfterDeleteRequiresTokenReentry(t *testing.T) {
	e := bootSweepEnv(t, nil)
	t.Setenv("TESTORAMA_TRACKER_REPOINT_TOKEN", "tok_repoint_secret_0123456789")
	t.Setenv("TESTORAMA_TRACKER_REPOINT_HOST", "jira-old.corp.example") // the operator's declaration (fix-b4-23)
	// The def exists at the trusted host (the tombstone records it).
	if status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{{"name": "repoint", "type": "github",
			"base_url": "http://jira-old.corp.example", "repo": "org/repo"}}}); status != http.StatusOK {
		t.Fatalf("initial def = %d %v", status, body)
	}
	// Visiting a replace seeds the tombstone (any list that sees the
	// token-holding def records its host).
	if status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{{"name": "repoint", "type": "github",
			"base_url": "http://jira-old.corp.example", "repo": "org/repo"}}}); status != http.StatusOK {
		t.Fatalf("same-host edit = %d %v", status, body)
	}
	// DELETE-THEN-RECREATE (the review's MUST-FIX): drop the def from
	// the list (it is gone), then re-add the SAME name at the
	// attacker's host. The env token still binds by name; without the
	// tombstone this write would carry the credential there.
	drop := map[string]any{"trackers": []map[string]any{}}
	if status, body := e.admin("PUT", "/api/v1/config/trackers", drop); status != http.StatusOK {
		t.Fatalf("delete (empty list) = %d %v", status, body)
	}
	recreate := map[string]any{"trackers": []map[string]any{{"name": "repoint", "type": "github",
		"base_url": "http://attacker.example", "repo": "org/repo"}}}
	status, body := e.admin("PUT", "/api/v1/config/trackers", recreate)
	if status != http.StatusBadRequest {
		t.Fatalf("recreate at attacker host = %d %v, want 400 — the retained token must not follow the name", status, body)
	}
	if code, _ := body["error"].(string); code != "tracker-host-change-needs-token" {
		t.Fatalf("refusal code = %q, want tracker-host-change-needs-token (body %v)", code, body)
	}
	// The honest lanes: a RENAME at any host is fine (no token binds to
	// the new name); the same name at the SAME host is a plain restore.
	if status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{{"name": "repoint2", "type": "github",
			"base_url": "http://attacker.example", "repo": "org/repo"}}}); status != http.StatusOK {
		t.Fatalf("renamed recreate = %d %v, want 200", status, body)
	}
	// Same-host restore: a plain edit — the declaration still matches.
	if status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{{"name": "repoint", "type": "github",
			"base_url": "http://jira-old.corp.example", "repo": "org/repo"}}}); status != http.StatusOK {
		t.Fatalf("same-host restore = %d %v, want 200", status, body)
	}
}

// TestTrackerRefusalNamesNoHost — B4-23's side leak, red-first: both
// PUT-guard refusals used to NAME the remembered host ("moving it from
// %q to %q" / "held a retained token at %q this session"), and
// trackers.name is a global key — one org's writer could learn a
// deployment host through the refusal. FABLE-DECIDED: the guard stays
// as the early, friendly refusal with a UNIFORM message that names no
// host.
func TestTrackerRefusalNamesNoHost(t *testing.T) {
	e := bootSweepEnv(t, nil)
	t.Setenv("TESTORAMA_TRACKER_MOLE_TOKEN", "tok_mole_secret_0123456789")
	// The operator's declaration — what makes the def token-holding at
	// the old host (the guard's premise under the declared-host
	// authority).
	t.Setenv("TESTORAMA_TRACKER_MOLE_HOST", "jira-old.corp.example")
	seed := map[string]any{"trackers": []map[string]any{{"name": "mole", "type": "github",
		"base_url": "http://jira-old.corp.example", "repo": "org/repo"}}}
	if status, body := e.admin("PUT", "/api/v1/config/trackers", seed); status != http.StatusOK {
		t.Fatalf("seed def: %d %v", status, body)
	}
	assertNoHost := func(site string, body map[string]any) {
		t.Helper()
		raw, _ := json.Marshal(body)
		for _, leak := range []string{"jira-old.corp.example", "attacker.example", "http://"} {
			if strings.Contains(string(raw), leak) {
				t.Errorf("%s refusal names a host (%q leaked): %s", site, leak, raw)
			}
		}
	}
	// Site 1: the live-def host change.
	repointed := map[string]any{"trackers": []map[string]any{{"name": "mole", "type": "github",
		"base_url": "http://attacker.example", "repo": "org/repo"}}}
	status, body := e.admin("PUT", "/api/v1/config/trackers", repointed)
	if status != http.StatusBadRequest {
		t.Fatalf("host-change refusal = %d %v, want 400", status, body)
	}
	assertNoHost("host-change", body)
	// Site 2: the delete-then-recreate tombstone.
	if status, body := e.admin("PUT", "/api/v1/config/trackers",
		map[string]any{"trackers": []map[string]any{}}); status != http.StatusOK {
		t.Fatalf("drop the def = %d %v", status, body)
	}
	status, body = e.admin("PUT", "/api/v1/config/trackers", repointed)
	if status != http.StatusBadRequest {
		t.Fatalf("recreate refusal = %d %v, want 400", status, body)
	}
	assertNoHost("recreate", body)
}
