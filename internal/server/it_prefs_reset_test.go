// it_prefs_reset_test.go (openspec add-settings-redesign R1, task 1.7):
// the prefs reset endpoint + the anonymous write walls, adversarially.
//
//   - RESET IS TOTAL: DELETE /me/prefs kills every row of the principal —
//     unregistered keys included (a reset must also clear keys a newer
//     UI left behind).
//   - ALL FOUR WRITES refuse the shared anonymous principal (auth=none)
//     with 403 prefs-need-identity; its list answers [] and its export
//     answers an empty document.
//   - ISOLATION (adversarial): one principal's reset never touches
//     another principal's rows — a second session cannot reach anyone
//     else's prefs through the reset lane.
//   - THE 4 KiB CAP (existing enforcement, now pinned adversarially):
//     an oversized value refuses with 400 naming the key.
package server_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// jbody marshals a request body for authEnv.call (io.Reader).
func jbody(v any) io.Reader {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return strings.NewReader(string(raw))
}

// prefsUser creates an admin-flagged user through the admin API and
// returns a login-session token (the only principal class that syncs).
func prefsUser(t *testing.T, e *authEnv, login string) string {
	t.Helper()
	st, _, body := e.admin("POST", "/api/v1/admin/users", jbody(map[string]any{
		"login": login, "password": "password-one", "display_name": login, "is_admin": true}))
	if st != http.StatusCreated {
		t.Fatalf("create user %s: %d %v", login, st, body)
	}
	st, _, body = e.call(http.MethodPost, "/api/v1/auth/login", "", jbody(map[string]any{
		"login": login, "password": "password-one", "session_name": "prefs-it"}), nil)
	if st != http.StatusOK {
		t.Fatalf("login %s: %d %v", login, st, body)
	}
	tok, _ := body["token"].(string)
	if tok == "" {
		t.Fatalf("login %s: no token in %v", login, body)
	}
	return tok
}

// TestPrefsResetIsTotal pins the reset contract on an authenticated
// session: every key dies — registered and unregistered alike.
func TestPrefsResetIsTotal(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	sess := prefsUser(t, e, "prefs.reset.admin")

	// registered + UNREGISTERED keys both persist (the open KV)
	if st, _, body := e.call(http.MethodPut, "/api/v1/me/prefs", sess, jbody(map[string]any{
		"values": map[string]any{"theme": "dark", "dashboards": map[string]any{}, "future.ui.key": "x"}}), nil); st != http.StatusOK {
		t.Fatalf("prefs put: %d %v", st, body)
	}
	if st, _, _ := e.call(http.MethodDelete, "/api/v1/me/prefs", sess, nil, nil); st != http.StatusNoContent {
		t.Fatalf("reset: %d (want 204)", st)
	}
	st, _, body := e.call(http.MethodGet, "/api/v1/me/prefs", sess, nil, nil)
	if st != http.StatusOK {
		t.Fatalf("get after reset: %d", st)
	}
	rows, _ := body["data"].([]any)
	if len(rows) != 0 {
		t.Fatalf("reset left rows behind (unregistered keys must die too): %v", rows)
	}
	// a second reset of an empty row is still a success
	if st, _, _ := e.call(http.MethodDelete, "/api/v1/me/prefs", sess, nil, nil); st != http.StatusNoContent {
		t.Fatalf("reset of empty row: %d", st)
	}
}

// TestPrefsAnonymousWriteWalls pins the four refusals on the shared
// anonymous principal (auth=none): PUT, reset DELETE, per-key DELETE and
// import all answer 403 prefs-need-identity; the list answers [] and the
// export an empty document — the browser keeps its local bucket.
func TestPrefsAnonymousWriteWalls(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil) // none-mode: everyone is the anonymous principal

	// PUT refuses
	if st, body := reqDo(e, http.MethodPut, "/api/v1/me/prefs", map[string]any{
		"values": map[string]any{"theme": "dark"}}); st != http.StatusForbidden {
		t.Fatalf("anonymous put: %d %v (want 403)", st, body)
	}
	// reset DELETE refuses
	if st, body := reqDo(e, http.MethodDelete, "/api/v1/me/prefs", nil); st != http.StatusForbidden {
		t.Fatalf("anonymous reset: %d %v (want 403)", st, body)
	}
	// per-key DELETE refuses
	if st, body := reqDo(e, http.MethodDelete, "/api/v1/me/prefs/theme", nil); st != http.StatusForbidden {
		t.Fatalf("anonymous per-key delete: %d %v (want 403)", st, body)
	}
	// import refuses
	if st, body := reqDo(e, http.MethodPost, "/api/v1/me/prefs/import", map[string]any{
		"apply": true, "doc": map[string]any{"schema_version": 1, "plane": "user",
			"settings": map[string]any{"theme": "dark"}}}); st != http.StatusForbidden {
		t.Fatalf("anonymous import: %d %v (want 403)", st, body)
	}
	// the list answers empty (never a refusal — the UI renders defaults)
	st, body := reqGet(t, e, "/api/v1/me/prefs")
	if st != http.StatusOK || len(settingEntries(t, body)) != 0 {
		t.Fatalf("anonymous list: %d %v (want 200 + [])", st, body)
	}
	// the export answers an empty user-plane document
	st, body = reqGet(t, e, "/api/v1/me/prefs/export")
	if st != http.StatusOK {
		t.Fatalf("anonymous export: %d", st)
	}
	doc, _ := dataMap(t, body)["settings"].(map[string]any)
	if len(doc) != 0 {
		t.Fatalf("anonymous export carried settings: %v", doc)
	}
}

// TestPrefsResetIsolation (adversarial): a second principal's reset
// cannot touch the first principal's rows — the self lane binds every
// row to the caller's own actor.
func TestPrefsResetIsolation(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	a := prefsUser(t, e, "prefs.iso.a")
	b := prefsUser(t, e, "prefs.iso.b")

	if st, _, _ := e.call(http.MethodPut, "/api/v1/me/prefs", a, jbody(map[string]any{
		"values": map[string]any{"theme": "dark"}}), nil); st != http.StatusOK {
		t.Fatalf("a put: %d", st)
	}
	// B resets — A's row must survive (B only ever touches B's own row)
	if st, _, _ := e.call(http.MethodDelete, "/api/v1/me/prefs", b, nil, nil); st != http.StatusNoContent {
		t.Fatalf("b reset: %d", st)
	}
	st, _, body := e.call(http.MethodGet, "/api/v1/me/prefs", a, nil, nil)
	if st != http.StatusOK {
		t.Fatalf("a get: %d", st)
	}
	rows := settingEntries(t, body)
	if len(rows) != 1 || rows[0]["key"] != "theme" {
		t.Fatalf("b's reset reached a's prefs: %v", rows)
	}
}

// TestPrefsValueCapAdversarial pins the existing 4 KiB value cap
// (query.maxSettingValue) on the prefs lane: an oversized value refuses
// with 400 naming the key — registered AND unregistered keys alike (the
// open KV's bound, not a registry rule).
func TestPrefsValueCapAdversarial(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	sess := prefsUser(t, e, "prefs.cap.admin")

	oversized := strings.Repeat("x", 4097)
	st, _, body := e.call(http.MethodPut, "/api/v1/me/prefs", sess, jbody(map[string]any{
		"values": map[string]any{"theme": "dark", "junk.big": oversized}}), nil)
	if st != http.StatusBadRequest {
		t.Fatalf("oversized value accepted: %d %v", st, body)
	}
	raw, _ := json.Marshal(body)
	if !strings.Contains(string(raw), "junk.big") {
		t.Fatalf("400 does not name the offending key: %v", body)
	}
	// the true edge: the cap counts the JSON bytes — a 4094-char string
	// is exactly 4096 raw bytes (quotes included) and still fits
	if st, _, _ := e.call(http.MethodPut, "/api/v1/me/prefs", sess, jbody(map[string]any{
		"values": map[string]any{"junk.edge": strings.Repeat("x", 4094)}}), nil); st != http.StatusOK {
		t.Fatalf("edge-size value refused: %d", st)
	}
}
