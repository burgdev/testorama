// Push-time space resolution (openspec add-push-space-default): the
// owner's law — "Usually if a project is pushed it should go
// automatically into a space, if user (or token) belongs to only one
// space this is the default, if it has multiple a space needs to be
// defined when pushing test results". Full-stack reds: the session-user
// default (resolution 3), the explicit parameter (resolution 1 — slug
// AND id, every carrier), the honest multi-space refusal, the PAT-owner
// lane, the identity-free lanes (admin-issued key, auth=none) keeping
// ungrouped, and the mint-only law (a re-push never moves a project).
package server_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// projectSpaceID is the DB truth for one project's space ("" = NULL =
// ungrouped). The tests assert THE ROW, not an API projection — the
// resolution is a storage fact.
func projectSpaceID(t *testing.T, e *authEnv, project string) string {
	t.Helper()
	var space sql.NullString
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT space_id FROM projects WHERE id = ?`), project).Scan(&space); err != nil {
		t.Fatalf("read space of %s: %v", project, err)
	}
	return space.String
}

// pusherUser creates a user (org OWNER — the login role whose content
// wildcard carries results:write, the push scope) and returns
// (id, session bearer token). The org-role ride goes through the ADMIN
// API, never raw SQL — the store's cache invalidation is part of the
// contract (a stale membership would silently under-scope the session).
func pusherUser(t *testing.T, e *authEnv, login string) (string, string) {
	t.Helper()
	uid := apiCreateUser(t, e, login, "password-one", false)
	if st, _, body := e.call("PUT", "/api/v1/admin/users/"+uid+"/org-role",
		adminToken, jsonBody(t, map[string]string{"role": "owner"}), nil); st != http.StatusOK {
		t.Fatalf("set org role: %d %v", st, body)
	}
	return uid, loginAs(t, e, login, "password-one")
}

// pushResultJSON is one minimal result file — enough for a batch.
func pushResultJSON(name string) []byte {
	return []byte(fmt.Sprintf(`{"uuid":"%s","name":"%s","status":"passed"}`, name, name))
}

// pushBatch POSTs one result file as the project batch lane (the
// canonical mint path) with the given bearer token and extra headers.
func pushBatch(t *testing.T, e *authEnv, token, project, ref string, hdr map[string]string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+project+"/uploads",
		bytes.NewReader(pushResultJSON(ref)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	h := map[string]string{"X-Testrun-Ref": ref}
	for k, v := range hdr {
		h[k] = v
	}
	for k, v := range h {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var body map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	return resp.StatusCode, body
}

// pushMultipartField is the batch lane with a non-file form FIELD
// riding along (the curl-style carrier for the space parameter).
func pushMultipartField(t *testing.T, e *authEnv, token, project, ref, field, value string) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", ref+"-result.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(pushResultJSON(ref)); err != nil {
		t.Fatal(err)
	}
	if field != "" {
		if err := mw.WriteField(field, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+project+"/uploads", &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Testrun-Ref", ref)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var body map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	return resp.StatusCode, body
}

// createTestRunLane is the explicit create lane (the CLI's resolve
// handshake — often the FIRST call of a push, so it mints too).
func createTestRunLane(t *testing.T, e *authEnv, token, project, body string) (int, map[string]any) {
	t.Helper()
	st, _, parsed := e.call("POST", "/api/v1/projects/"+project+"/testruns", token,
		strings.NewReader(body), nil)
	return st, parsed
}

// pushSpaceEnv is newAuthEnv with the disk cap relaxed — the dev
// machine's /home sits above the default 0.90 ratio and would 507 every
// upload before the space law could run.
func pushSpaceEnv(t *testing.T) *authEnv {
	t.Helper()
	return newAuthEnv(t, func(cfg *config.Config) { cfg.DiskCapRatio = 0.99 })
}

// --- resolution 3: the single-space user's default -----------------------------

func TestPushSpaceSingleUserDefault(t *testing.T) {
	t.Parallel()
	e := pushSpaceEnv(t)
	space := apiCreateSpace(t, e, "Payments")
	uid, tok := pusherUser(t, e, "dev.one")
	status, _, body := e.call("PUT", "/api/v1/admin/users/"+uid+"/space-roles/"+space,
		adminToken, jsonBody(t, map[string]string{"role": "developer"}), nil)
	if status != http.StatusOK {
		t.Fatalf("space role: %d %v", status, body)
	}

	// The batch lane mints the project in the user's ONE space.
	if st, b := pushBatch(t, e, tok, "pay-api", "ci#1", nil); st != http.StatusOK {
		t.Fatalf("batch push: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "pay-api"); got != space {
		t.Fatalf("batch mint: project space = %q, want the user's single space %q", got, space)
	}

	// The create lane (the CLI's resolve handshake) mints the same way —
	// it is usually the FIRST call of a push.
	if st, b := createTestRunLane(t, e, tok, "pay-ui", `{"external_ref":"ci#1"}`); st != http.StatusCreated {
		t.Fatalf("create lane: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "pay-ui"); got != space {
		t.Fatalf("create-lane mint: project space = %q, want %q", got, space)
	}
}

// --- resolution 1: the explicit space wins (every carrier, slug AND id) --------

func TestPushSpaceExplicitWins(t *testing.T) {
	t.Parallel()
	e := pushSpaceEnv(t)
	spaceA := apiCreateSpace(t, e, "Payments")
	spaceB := apiCreateSpace(t, e, "Checkout")
	uid, tok := pusherUser(t, e, "dev.two")
	for _, sp := range []string{spaceA, spaceB} {
		if st, _, body := e.call("PUT", "/api/v1/admin/users/"+uid+"/space-roles/"+sp,
			adminToken, jsonBody(t, map[string]string{"role": "developer"}), nil); st != http.StatusOK {
			t.Fatalf("space role %s: %d %v", sp, st, body)
		}
	}

	// Explicit slug by header beats the (here ambiguous) user default.
	if st, b := pushBatch(t, e, tok, "proj-slug", "ci#1",
		map[string]string{"X-Space": "checkout"}); st != http.StatusOK {
		t.Fatalf("explicit slug: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-slug"); got != spaceB {
		t.Fatalf("explicit slug: space = %q, want %q (checkout)", got, spaceB)
	}

	// Explicit ID by query parameter.
	st, _, body := e.call("POST", "/api/v1/projects/proj-id/uploads?space="+spaceA, tok,
		bytes.NewReader(pushResultJSON("ci#1")), map[string]string{
			"Content-Type": "application/json", "X-Testrun-Ref": "ci#1"})
	if st != http.StatusOK {
		t.Fatalf("explicit id via query: %d %v", st, body)
	}
	if got := projectSpaceID(t, e, "proj-id"); got != spaceA {
		t.Fatalf("explicit id: space = %q, want %q", got, spaceA)
	}

	// Explicit slug as a multipart form field.
	if st, b := pushMultipartField(t, e, tok, "proj-form", "ci#1", "space", "checkout"); st != http.StatusOK {
		t.Fatalf("explicit form field: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-form"); got != spaceB {
		t.Fatalf("explicit form field: space = %q, want %q", got, spaceB)
	}

	// Explicit slug in the create-lane body (the CLI's carrier there).
	if st, b := createTestRunLane(t, e, tok, "proj-create",
		`{"external_ref":"ci#1","space":"payments"}`); st != http.StatusCreated {
		t.Fatalf("explicit on create lane: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-create"); got != spaceA {
		t.Fatalf("explicit on create lane: space = %q, want %q", got, spaceA)
	}

	// The reserved "general" segment = the explicit ungrouped choice
	// (the opaque-segment law: it is the NULL space's name).
	if st, b := createTestRunLane(t, e, tok, "proj-general",
		`{"external_ref":"ci#1","space":"general"}`); st != http.StatusCreated {
		t.Fatalf("explicit general: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-general"); got != "" {
		t.Fatalf("explicit general: space = %q, want ungrouped", got)
	}
}

// --- wrong/foreign space: the honest 400 naming what was sent -------------------

func TestPushSpaceExplicitRefused(t *testing.T) {
	t.Parallel()
	e := pushSpaceEnv(t)
	_, tok := pusherUser(t, e, "dev.three")

	for _, seg := range []string{"no-such-space", "spc_01234567890123456789012345"} {
		st, body := pushBatch(t, e, tok, "proj-refused", "ci#1",
			map[string]string{"X-Space": seg})
		if st != http.StatusBadRequest {
			t.Fatalf("space %q: status %d, want 400 (%v)", seg, st, body)
		}
		if code, _ := body["error"].(string); code != "space-not-found" {
			t.Fatalf("space %q: code = %v, want space-not-found", seg, body["error"])
		}
		if msg, _ := body["message"].(string); !strings.Contains(msg, seg) {
			t.Fatalf("space %q: message must name what was sent: %q", seg, msg)
		}
	}
	// Nothing was minted by the refused pushes.
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT COUNT(*) FROM projects WHERE id = ?`), "proj-refused").Scan(&n); err != nil || n != 0 {
		t.Fatalf("refused push minted a project anyway: n=%d err=%v", n, err)
	}
}

// --- the honest multi-space refusal ---------------------------------------------

func TestPushSpaceAmbiguousRefusal(t *testing.T) {
	t.Parallel()
	e := pushSpaceEnv(t)
	spaceA := apiCreateSpace(t, e, "Payments")
	spaceB := apiCreateSpace(t, e, "Checkout")
	uid, tok := pusherUser(t, e, "dev.four")
	for _, sp := range []string{spaceA, spaceB} {
		if st, _, body := e.call("PUT", "/api/v1/admin/users/"+uid+"/space-roles/"+sp,
			adminToken, jsonBody(t, map[string]string{"role": "developer"}), nil); st != http.StatusOK {
			t.Fatalf("space role: %d %v", st, body)
		}
	}

	// No explicit choice: the push REFUSES, naming the spaces — never a
	// silent ungrouped landing.
	st, body := pushBatch(t, e, tok, "proj-amb", "ci#1", nil)
	if st != http.StatusBadRequest {
		t.Fatalf("ambiguous push: status %d, want 400 (%v)", st, body)
	}
	if code, _ := body["error"].(string); code != "space-ambiguous" {
		t.Fatalf("ambiguous push: code = %v, want space-ambiguous", body["error"])
	}
	msg, _ := body["message"].(string)
	for _, want := range []string{"Payments", "Checkout", "payments", "checkout",
		"a space needs to be defined"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("refusal message must name %q: %q", want, msg)
		}
	}

	// Nothing minted, no silent ungrouped.
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT COUNT(*) FROM projects WHERE id = ?`), "proj-amb").Scan(&n); err != nil || n != 0 {
		t.Fatalf("ambiguous push minted a project: n=%d err=%v", n, err)
	}

	// The explicit choice resolves the ambiguity (the refusal's remedy).
	if st, b := pushBatch(t, e, tok, "proj-amb", "ci#1",
		map[string]string{"X-Space": "payments"}); st != http.StatusOK {
		t.Fatalf("ambiguous resolved: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-amb"); got != spaceA {
		t.Fatalf("ambiguous resolved: space = %q, want %q", got, spaceA)
	}
}

// --- the identity-free lanes keep ungrouped; the PAT owner resolves --------------

func TestPushSpaceIdentityLanes(t *testing.T) {
	t.Parallel()
	e := pushSpaceEnv(t)
	space := apiCreateSpace(t, e, "Payments")

	// An ADMIN-ISSUED key pushes: no user identity behind it, ungrouped
	// stays the default (today's behavior).
	_, key := e.createKey(keyBody("ci-admin-key", []string{}, []string{"results:write", "read:*"}, ""))
	if st, b := pushBatch(t, e, key, "proj-adminkey", "ci#1", nil); st != http.StatusOK {
		t.Fatalf("admin-key push: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-adminkey"); got != "" {
		t.Fatalf("admin-key push: space = %q, want ungrouped (no user identity)", got)
	}

	// A PAT owned by a single-space user resolves the OWNER's space (the
	// owner's law: "if user (or token) belongs to only one space").
	uid := apiCreateUserWithEmail(t, e, "dev.pat", "dev.pat@example.com", "password-one")
	if st, _, body := e.call("PUT", "/api/v1/admin/users/"+uid+"/org-role",
		adminToken, jsonBody(t, map[string]string{"role": "owner"}), nil); st != http.StatusOK {
		t.Fatalf("set org role: %d %v", st, body)
	}
	if st, _, body := e.call("PUT", "/api/v1/admin/users/"+uid+"/space-roles/"+space,
		adminToken, jsonBody(t, map[string]string{"role": "developer"}), nil); st != http.StatusOK {
		t.Fatalf("space role: %d %v", st, body)
	}
	sess := loginAs(t, e, "dev.pat", "password-one")
	st, _, body := e.call("POST", "/api/v1/me/tokens", sess,
		jsonBody(t, map[string]any{"name": "push-pat", "scopes": []string{"results:write"}}), nil)
	if st != http.StatusCreated {
		t.Fatalf("mint PAT = %d %v", st, body)
	}
	pat, _ := body["token"].(string)
	if st, b := pushBatch(t, e, pat, "proj-pat", "ci#1", nil); st != http.StatusOK {
		t.Fatalf("PAT push: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-pat"); got != space {
		t.Fatalf("PAT push: space = %q, want the owner's single space %q", got, space)
	}
}

// --- auth=none: no identity, ungrouped stays the default -------------------------

func TestPushSpaceAuthNoneUngrouped(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, svcOpts *ingest.Options) {
		cfg.DiskCapRatio = 0.99
		svcOpts.DiskCapRatio = 0.99 // the dev machine's /home sits over the default cap
	})
	files := map[string][]byte{"ci#1-result.json": pushResultJSON("ci#1")}
	resp, body := e.postMultipart(t, "/api/v1/projects/none-proj/uploads?testrun_ref=ci%231", files, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("none-mode push: %d %v", resp.StatusCode, body)
	}
	var space sql.NullString
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT space_id FROM projects WHERE id = ?`), "none-proj").Scan(&space); err != nil {
		t.Fatal(err)
	}
	if space.Valid && space.String != "" {
		t.Fatalf("none-mode push: space = %q, want ungrouped (no identity)", space.String)
	}
}

// --- mint-only: existing projects never move ------------------------------------

func TestPushSpaceMintOnly(t *testing.T) {
	t.Parallel()
	e := pushSpaceEnv(t)
	spaceA := apiCreateSpace(t, e, "Payments")
	uid, tok := pusherUser(t, e, "dev.five")
	if st, _, body := e.call("PUT", "/api/v1/admin/users/"+uid+"/space-roles/"+spaceA,
		adminToken, jsonBody(t, map[string]string{"role": "developer"}), nil); st != http.StatusOK {
		t.Fatalf("space role: %d %v", st, body)
	}

	// First push (mint) resolves; a re-push with a DIFFERENT explicit
	// space must NOT move the existing project.
	if st, b := pushBatch(t, e, tok, "proj-move", "ci#1", nil); st != http.StatusOK {
		t.Fatalf("mint push: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-move"); got != spaceA {
		t.Fatalf("mint: space = %q, want %q", got, spaceA)
	}
	if st, b := pushBatch(t, e, tok, "proj-move", "ci#2",
		map[string]string{"X-Space": "checkout"}); st != http.StatusOK {
		t.Fatalf("re-push: %d %v", st, b)
	}
	if got := projectSpaceID(t, e, "proj-move"); got != spaceA {
		t.Fatalf("re-push MOVED the project: space = %q, still want %q (resolution fires at mint only)", got, spaceA)
	}
}
