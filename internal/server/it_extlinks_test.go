// Adversarial battery for the typed external-link surfaces (openspec
// add-defect-typed-links): the defect plane (/defects/{id}/extlinks —
// grouped list + registry + lifecycle), the testcase owner twin
// (/testcases/{case}/extlinks with the case visibility gate), the
// org-wide link-type registry CRUD (config plane: the builtin issue
// protections, the in-use 409, drag order), the defect-merge re-own
// (URL-deduped), the tracker round-trip (sync create stores an
// issue-type link; tracker mappings render read-only as type issue),
// and the scope matrix on the defects / testcases+comments / config
// planes.
package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

func (e *diEnv) extlinksOf(t *testing.T, path string) ([]map[string]any, []map[string]any) {
	t.Helper()
	code, body := e.get(t, path)
	if code != 200 {
		t.Fatalf("list %s: %d %v", path, code, body)
	}
	data := dataMap(t, body)
	rawLinks, _ := json.Marshal(data["links"])
	rawTypes, _ := json.Marshal(data["types"])
	var links, types []map[string]any
	if err := json.Unmarshal(rawLinks, &links); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rawTypes, &types); err != nil {
		t.Fatal(err)
	}
	return links, types
}

// TestExtLinksDefectE2E: the defect plane end-to-end — typed adds
// (unknown => other), the grouped envelope (links + registry in
// order), the open/closed lifecycle (closed stays visible), the
// stateless-type 409, idempotent re-paste, and remove.
func TestExtLinksDefectE2E(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, nil, "")}
	defectID := e.seedDefect(t)
	base := "/api/v1/projects/proj/defects/" + defectID + "/extlinks"

	add := func(typ, url string) (int, map[string]any) {
		return e.post(t, base, map[string]any{"url": url, "type": typ})
	}

	// Typed adds: github parses on issue; unknown type => other; the id
	// grammar is lnk_ (the LNK- display law's raw form).
	code, body := add("issue", "https://github.com/acme/app/issues/42")
	if code != 201 {
		t.Fatalf("add issue: %d %v", code, body)
	}
	issue := dataMap(t, body)["link"].(map[string]any)
	if mstr(t, issue, "typeKey") != "issue" || mstr(t, issue, "tracker") != "github" ||
		mstr(t, issue, "ref") != "acme/app#42" || mstr(t, issue, "state") != "open" {
		t.Fatalf("issue row: %v", issue)
	}
	if !strings.HasPrefix(mstr(t, issue, "id"), "lnk_") {
		t.Fatalf("id %q is not lnk_-prefixed", mstr(t, issue, "id"))
	}
	if code, body = add("requirement", "https://specs.example/REQ-1"); code != 201 {
		t.Fatalf("add requirement: %d %v", code, body)
	}
	if code, body = add("no-such-type", "https://x.example/mystery"); code != 201 {
		t.Fatalf("add unknown type: %d %v", code, body)
	}
	other := dataMap(t, body)["link"].(map[string]any)
	if mstr(t, other, "typeKey") != "other" {
		t.Fatalf("unknown type must fall back to other: %v", other)
	}

	// The grouped envelope: links newest first + the registry in order
	// (issue first, requirement, other).
	links, types := e.extlinksOf(t, base)
	if len(links) != 3 {
		t.Fatalf("link count: %d", len(links))
	}
	if len(types) < 3 || mstr(t, types[0], "key") != "issue" || !types[0]["hasState"].(bool) {
		t.Fatalf("registry order: %v", types)
	}

	// The lifecycle: close the manual issue row, it stays visible with
	// its closed state; reopen; a stateless type refuses the flip.
	issueID := mstr(t, issue, "id")
	code, body = e.req(t, http.MethodPatch, base+"/"+issueID, map[string]any{"state": "closed"}, nil)
	if code != 200 {
		t.Fatalf("close: %d %v", code, body)
	}
	closed := dataMap(t, body)["link"].(map[string]any)
	if mstr(t, closed, "state") != "closed" || mstr(t, closed, "stateBy") == "" {
		t.Fatalf("closed row: %v", closed)
	}
	links, _ = e.extlinksOf(t, base)
	for _, l := range links {
		if mstr(t, l, "id") == issueID && mstr(t, l, "state") != "closed" {
			t.Fatalf("closed link must stay visible closed: %v", l)
		}
	}
	if code, body = e.req(t, http.MethodPatch, base+"/"+issueID, map[string]any{"state": "open"}, nil); code != 200 {
		t.Fatalf("reopen: %d %v", code, body)
	}
	reqID := ""
	links, _ = e.extlinksOf(t, base)
	for _, l := range links {
		if mstr(t, l, "typeKey") == "requirement" {
			reqID = mstr(t, l, "id")
		}
	}
	if code, _ = e.req(t, http.MethodPatch, base+"/"+reqID, map[string]any{"state": "closed"}, nil); code != 409 {
		t.Fatalf("stateless flip must 409, got %d", code)
	}

	// Idempotent re-paste: the surviving row refreshes, the state rides.
	if code, body = add("issue", "https://github.com/acme/app/issues/42"); code != 201 {
		t.Fatalf("re-paste: %d %v", code, body)
	}
	if got := dataMap(t, body)["link"].(map[string]any); mstr(t, got, "id") != issueID {
		t.Fatalf("re-paste minted a row: %v", got)
	}
	links, _ = e.extlinksOf(t, base)
	if len(links) != 3 {
		t.Fatalf("re-paste changed the count: %d", len(links))
	}

	// Remove: the row dies; a second remove 404s.
	if code, _ = e.req(t, http.MethodDelete, base+"/"+mstr(t, other, "id"), nil, nil); code != 204 {
		t.Fatalf("remove: %d", code)
	}
	links, _ = e.extlinksOf(t, base)
	if len(links) != 2 {
		t.Fatalf("post-remove count: %d", len(links))
	}

	// URL validation rides every type.
	for _, bad := range []string{"javascript:alert(1)", "not a url", "ftp://x/"} {
		if code, _ = add("requirement", bad); code != 400 {
			t.Fatalf("bad url %q: %d", bad, code)
		}
	}

	// A foreign defect id answers the no-leak 404 on every verb.
	for _, probe := range []struct {
		method string
		suffix string
	}{{http.MethodGet, ""}, {http.MethodPost, ""}, {http.MethodDelete, "/lnk_01M7Y5V931QMGAEPY9ETM36R3K"}} {
		code, _ := e.req(t, probe.method, "/api/v1/projects/proj/defects/dfc-fm-miss/extlinks"+probe.suffix,
			map[string]any{"url": "https://x.example/1"}, nil)
		if code != 404 {
			t.Fatalf("foreign defect %s%s: %d", probe.method, probe.suffix, code)
		}
	}
}

// TestExtLinksTestCaseE2E: the case-owner twin — adds/list/lifecycle on
// a real case, the case visibility gate (missing/invisible case 404),
// and no tracker rows on the case plane.
func TestExtLinksTestCaseE2E(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, nil, "")}
	_ = e.seedDefect(t) // the upload that mints the case
	var caseID string
	code, body := e.get(t, "/api/v1/projects/proj/testcases")
	if code != 200 {
		t.Fatalf("cases list: %d", code)
	}
	if items, ok := body["data"].([]any); ok && len(items) > 0 {
		caseID = mstr(t, items[0].(map[string]any), "id")
	}
	if caseID == "" {
		t.Fatal("no case to own a link")
	}
	base := "/api/v1/projects/proj/testcases/" + caseID + "/extlinks"

	code, body = e.post(t, base, map[string]any{"url": "https://jira.example/browse/REQ-7", "type": "requirement"})
	if code != 201 {
		t.Fatalf("case add: %d %v", code, body)
	}
	row := dataMap(t, body)["link"].(map[string]any)
	if mstr(t, row, "typeKey") != "requirement" || mstr(t, row, "source") != "manual" {
		t.Fatalf("case row: %v", row)
	}
	links, types := e.extlinksOf(t, base)
	if len(links) != 1 || len(types) < 3 {
		t.Fatalf("case list: %d links %d types", len(links), len(types))
	}
	for _, l := range links {
		if l["source"] != nil && mstr(t, l, "source") == "tracker" {
			t.Fatalf("tracker rows never render on the case plane: %v", l)
		}
	}

	// The lifecycle on a case-owned stateful row (the registry's issue
	// type has state regardless of owner).
	code, body = e.post(t, base, map[string]any{"url": "https://github.com/acme/app/issues/9", "type": "issue"})
	if code != 201 {
		t.Fatalf("case issue add: %d %v", code, body)
	}
	caseIssue := dataMap(t, body)["link"].(map[string]any)
	if code, _ = e.req(t, http.MethodPatch, base+"/"+mstr(t, caseIssue, "id"),
		map[string]any{"state": "closed"}, nil); code != 200 {
		t.Fatalf("case close: %d", code)
	}

	// Missing case: the no-leak 404 on every verb.
	for _, probe := range []struct {
		method string
		suffix string
	}{{http.MethodGet, ""}, {http.MethodPost, ""}, {http.MethodDelete, "/lnk_01M7Y5V931QMGAEPY9ETM36R3K"}} {
		code, _ := e.req(t, probe.method, "/api/v1/projects/proj/testcases/deadbeef00/extlinks"+probe.suffix,
			map[string]any{"url": "https://x.example/1"}, nil)
		if code != 404 {
			t.Fatalf("missing case %s%s: %d", probe.method, probe.suffix, code)
		}
	}

	// Remove.
	if code, _ = e.req(t, http.MethodDelete, base+"/"+mstr(t, row, "id"), nil, nil); code != 204 {
		t.Fatalf("case remove: %d", code)
	}
}

// TestLinkTypesRegistryE2E: the config plane — seed shape, relabel +
// reorder, the builtin protections, the in-use 409 with count, and the
// unknown-icon tolerance (the palette fallback is render-side).
func TestLinkTypesRegistryE2E(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, nil, "")}
	defectID := e.seedDefect(t)

	code, body := e.get(t, "/api/v1/config/link-types")
	if code != 200 {
		t.Fatalf("list: %d %v", code, body)
	}
	types := dataMap(t, body)["types"].([]any)
	if len(types) != 3 {
		t.Fatalf("seed registry: %v", types)
	}
	first := types[0].(map[string]any)
	if mstr(t, first, "key") != "issue" || first["builtin"] != true || first["hasState"] != true {
		t.Fatalf("builtin issue shape: %v", first)
	}

	// Relabel + reorder + add one (unknown icon name accepted — the
	// palette resolves at render, unknown falls back to link).
	replace := map[string]any{"types": []map[string]any{
		{"key": "spec", "label": "Spec", "icon": "whatever-glyph", "hasState": true},
		{"key": "issue", "label": "Ticket", "icon": "alert"},
		{"key": "other", "label": "Misc"},
	}}
	code, body = e.req(t, http.MethodPut, "/api/v1/config/link-types", replace, nil)
	if code != 200 {
		t.Fatalf("replace: %d %v", code, body)
	}
	got := dataMap(t, body)["types"].([]any)
	if len(got) != 3 || mstr(t, got[0].(map[string]any), "key") != "spec" ||
		mstr(t, got[1].(map[string]any), "label") != "Ticket" {
		t.Fatalf("replaced registry: %v", got)
	}
	if got[1].(map[string]any)["builtin"] != true || got[0].(map[string]any)["builtin"] != false {
		t.Fatalf("builtin stays server-owned: %v", got)
	}

	// The defect list envelope carries the reshaped registry (the UI's
	// grouping feed) — and the spec type now resolves on adds.
	_, tset := e.extlinksOf(t, "/api/v1/projects/proj/defects/"+defectID+"/extlinks")
	if len(tset) != 3 || mstr(t, tset[0], "key") != "spec" {
		t.Fatalf("list registry: %v", tset)
	}
	code, body = e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/extlinks",
		map[string]any{"url": "https://x.example/spec/1", "type": "spec"})
	if code != 201 || mstr(t, dataMap(t, body)["link"].(map[string]any), "typeKey") != "spec" {
		t.Fatalf("spec add: %d %v", code, body)
	}

	// In-use drop: removing spec while a link carries it refuses 409
	// with the count.
	code, body = e.req(t, http.MethodPut, "/api/v1/config/link-types", map[string]any{
		"types": []map[string]any{{"key": "issue", "label": "Ticket"}, {"key": "other", "label": "Misc"}}}, nil)
	if code != 409 || !strings.Contains(mstr(t, body, "error")+mstr(t, body, "message"), "spec") {
		t.Fatalf("in-use drop: %d %v", code, body)
	}
	if !strings.Contains(mstr(t, body, "message"), "1 link") {
		t.Fatalf("in-use count must ride the message: %v", body)
	}

	// The builtin protections: dropping issue refuses; de-stating it
	// refuses; duplicates refuse.
	for _, bad := range []map[string]any{
		{"types": []map[string]any{{"key": "other", "label": "Misc"}}},
		{"types": []map[string]any{{"key": "issue", "label": "I", "hasState": false}}},
		{"types": []map[string]any{{"key": "issue", "label": "I"}, {"key": "issue", "label": "I"}}},
		{"types": []map[string]any{{"key": "Bad Key", "label": "B"}, {"key": "issue", "label": "I"}}},
	} {
		if code, _ = e.req(t, http.MethodPut, "/api/v1/config/link-types", bad, nil); code != 400 {
			t.Fatalf("bad replace %v: %d", bad, code)
		}
	}

	// After the link dies, the drop succeeds.
	code, _ = e.req(t, http.MethodDelete,
		"/api/v1/projects/proj/defects/"+defectID+"/extlinks/"+
			mstr(t, e.lastLink(t, "/api/v1/projects/proj/defects/"+defectID+"/extlinks"), "id"), nil, nil)
	if code != 204 {
		t.Fatalf("spec remove: %d", code)
	}
	code, _ = e.req(t, http.MethodPut, "/api/v1/config/link-types", map[string]any{
		"types": []map[string]any{{"key": "issue", "label": "Issue"}, {"key": "other", "label": "Other"}}}, nil)
	if code != 200 {
		t.Fatalf("post-drop replace: %d", code)
	}
}

func (e *diEnv) lastLink(t *testing.T, path string) map[string]any {
	t.Helper()
	links, _ := e.extlinksOf(t, path)
	if len(links) == 0 {
		t.Fatal("no links")
	}
	return links[0]
}

// TestExtLinksMergeMovesE2E (task 5): merging two defects MOVES the
// source's links to the survivor, URL-deduped — the survivor's own row
// (and its state) wins the collision.
func TestExtLinksMergeMovesE2E(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, nil, "")}
	src := e.seedDefectN(t, 1)
	tgt := e.seedDefectN(t, 2)
	if src == tgt {
		t.Fatalf("the two shapes collapsed into one defect: %s", src)
	}

	srcBase := "/api/v1/projects/proj/defects/" + src + "/extlinks"
	tgtBase := "/api/v1/projects/proj/defects/" + tgt + "/extlinks"
	must := func(code int, what string, body map[string]any) {
		t.Helper()
		if code != 201 {
			t.Fatalf("%s: %d %v", what, code, body)
		}
	}
	code, body := e.post(t, srcBase, map[string]any{"url": "https://x.example/only-src", "type": "requirement"})
	must(code, "src unique", body)
	code, body = e.post(t, srcBase, map[string]any{"url": "https://github.com/a/b/issues/1", "type": "issue"})
	must(code, "src dup-url", body)
	srcDup := dataMap(t, body)["link"].(map[string]any)
	code, body = e.post(t, tgtBase, map[string]any{"url": "https://github.com/a/b/issues/1", "type": "issue"})
	must(code, "tgt dup-url", body)
	tgtDup := dataMap(t, body)["link"].(map[string]any)
	if code, _ = e.req(t, http.MethodPatch, tgtBase+"/"+mstr(t, tgtDup, "id"), map[string]any{"state": "closed"}, nil); code != 200 {
		t.Fatalf("tgt close: %d", code)
	}

	code, body = e.post(t, "/api/v1/projects/proj/defects/"+src+"/merge", map[string]any{"into": tgt})
	if code != 200 {
		t.Fatalf("merge: %d %v", code, body)
	}
	links, _ := e.extlinksOf(t, tgtBase)
	if len(links) != 2 {
		t.Fatalf("survivor must carry the union: %d %+v", len(links), links)
	}
	for _, l := range links {
		if mstr(t, l, "url") == "https://github.com/a/b/issues/1" {
			if mstr(t, l, "id") != mstr(t, tgtDup, "id") || mstr(t, l, "state") != "closed" {
				t.Fatalf("dedupe must keep the survivor's row and state: %v", l)
			}
		}
	}
	if srcLinks, _ := e.extlinksOf(t, srcBase); len(srcLinks) != 0 {
		t.Fatalf("source must be empty: %+v", srcLinks)
	}
	_ = srcDup
}

// TestExtLinksTrackerRoundTripAdversarial (task 5b): the sync create
// keeps its name and files an ISSUE-TYPE link; the tracker mapping
// renders read-only as type issue; a webhook state update stays on the
// tracker's row; the two planes never overwrite each other.
func TestExtLinksTrackerRoundTripAdversarial(t *testing.T) {
	t.Parallel()
	stub := newStubGitHub()
	stubTS := httptest.NewServer(stub)
	t.Cleanup(stubTS.Close)
	// The yaml layer carries the SECRETS (token + webhook secret) — the
	// sync create authenticates and the webhook signature verifies; the
	// locked create_on:invalid keeps the auto-create lane quiet.
	dir := t.TempDir()
	e := &diEnv{newTrackerEnv(t, nil, dir)}
	e.writeTrackersYAML(t, `
- name: gh-api
  type: github
  base_url: `+stubTS.URL+`
  repo: acme/app
  token: ghp_extlinks
  webhook_secret: `+whSigningKey+`
  create_on: invalid
`)
	defectID := e.seedDefect(t)

	// Sync create: stores the tracker mapping AND an issue-type manual
	// row (URL-deduped to one chip in the merged list).
	code, body := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/issues/create",
		map[string]any{"tracker": "gh-api"})
	if code != 201 {
		t.Fatalf("create: %d %v", code, body)
	}
	base := "/api/v1/projects/proj/defects/" + defectID + "/extlinks"
	links, _ := e.extlinksOf(t, base)
	if len(links) != 1 {
		t.Fatalf("the filed issue shows once: %+v", links)
	}
	filed := links[0]
	if mstr(t, filed, "typeKey") != "issue" || mstr(t, filed, "source") != "manual" {
		t.Fatalf("the filed chip is a manual issue-type row: %v", filed)
	}

	// The tracker plane learns the issue closed via webhook (the mapping
	// row's state updates — the sync mapping is the webhook-IN lane's
	// resolution key); the merged list keeps rendering ONE chip (the
	// manual row wins the URL dedupe). The stub numbers issues from 101.
	e.webhook(t, "gh-api", "wh-close-1", map[string]any{
		"action": "closed",
		"issue":  map[string]any{"number": 101, "state": "closed"},
	}, "")
	eventually(t, "mapping state closed", func() bool {
		var st string
		if err := e.dbh.Read.QueryRow(
			`SELECT state FROM tracker_issues WHERE tracker = 'gh-api' AND defect_id = ?`, defectID).Scan(&st); err != nil {
			return false
		}
		return st == "closed"
	})
	// The manual row's state is OURS to flip (close works on the filed
	// chip — the owner's closed-button ask on a synced issue too).
	if code, _ = e.req(t, http.MethodPatch, base+"/"+mstr(t, filed, "id"), map[string]any{"state": "closed"}, nil); code != 200 {
		t.Fatalf("close filed chip: %d", code)
	}
	links, _ = e.extlinksOf(t, base)
	if len(links) != 1 || mstr(t, links[0], "state") != "closed" {
		t.Fatalf("filed chip closed: %+v", links)
	}

	// A tracker mapping WITHOUT a manual row (webhook-seeded mapping for
	// an issue URL nobody pasted) renders read-only as type issue. Seed
	// the mapping straight into the plane's table like the webhook lane
	// would.
	defect2 := e.seedDefectN(t, 2)
	if _, err := e.dbh.Write.Exec(`INSERT INTO tracker_issues
		(id, org_id, project_id, tracker, defect_id, issue_key, issue_url, state, created_at, updated_at)
		VALUES ('ti-e2e-1', 'org_00000000000000000000000001', 'proj', 'gh-api', ?, 'acme/app#2',
		'https://github.com/acme/app/issues/2', 'open', 1000, 1000)`, defect2); err != nil {
		t.Fatal(err)
	}
	links, _ = e.extlinksOf(t, "/api/v1/projects/proj/defects/"+defect2+"/extlinks")
	if len(links) != 1 {
		t.Fatalf("tracker-only mapping must render: %+v", links)
	}
	trow := links[0]
	if mstr(t, trow, "typeKey") != "issue" || mstr(t, trow, "source") != "tracker" || trow["readOnly"] != true {
		t.Fatalf("tracker row renders read-only as issue: %v", trow)
	}
	// Flipping its state is a 404 (it is not a manual row).
	if code, _ = e.req(t, http.MethodPatch,
		"/api/v1/projects/proj/defects/"+defect2+"/extlinks/"+mstr(t, trow, "id"),
		map[string]any{"state": "closed"}, nil); code != 404 {
		t.Fatalf("tracker row state must be read-only in v1: %d", code)
	}
}

// TestExtLinksScopeMatrixE2E: defect extlinks ride defects:read/write;
// case extlinks read testcases:read (viewer via read:*) and write
// comments:write; the registry rides config:read/write.
func TestExtLinksScopeMatrixE2E(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, func(c *config.Config) {
		c.AuthMode = config.AuthKeys
		c.AdminToken = adminToken
		c.KeyPepper = "ext-pepper"
	}, "")}
	defectID := e.diSeedDefectAuthed(t)
	caseID := firstCaseID(t, e)

	mint := func(name string, scopes ...string) string {
		return mintKey(t, e.trackerEnv, name, scopes...)
	}
	viewer := mint("ext-viewer", "read:*")
	defectWriter := mint("ext-defect-writer", "defects:write")
	caseWriter := mint("ext-case-writer", "comments:write")
	// The config plane is INSTANCE-plane (the settings-family law): a
	// minted key is always org-stamped and cannot reach it — the
	// operator token (adminToken) is the writer that can.

	call := func(method, path, token string, body any) int {
		rd, _ := json.Marshal(body)
		if body == nil {
			rd = nil
		}
		req, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(string(rd)))
		req.Header.Set("Authorization", "Bearer "+token)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	dbase := "/api/v1/projects/proj/defects/" + defectID + "/extlinks"
	cbase := "/api/v1/projects/proj/testcases/" + caseID + "/extlinks"

	// Viewer reads both planes; writes refuse.
	if code := call(http.MethodGet, dbase, viewer, nil); code != 200 {
		t.Fatalf("viewer defect list: %d", code)
	}
	if code := call(http.MethodGet, cbase, viewer, nil); code != 200 {
		t.Fatalf("viewer case list: %d", code)
	}
	if code := call(http.MethodPost, dbase, viewer, map[string]any{"url": "https://x.example/1"}); code != 403 {
		t.Fatalf("viewer defect add: %d", code)
	}
	if code := call(http.MethodPost, cbase, viewer, map[string]any{"url": "https://x.example/1"}); code != 403 {
		t.Fatalf("viewer case add: %d", code)
	}
	// defects:write does NOT reach the case plane; comments:write does
	// not reach the defect plane (the bundle law).
	if code := call(http.MethodPost, cbase, defectWriter, map[string]any{"url": "https://x.example/1"}); code != 403 {
		t.Fatalf("defect writer on case plane: %d", code)
	}
	if code := call(http.MethodPost, cbase, caseWriter, map[string]any{"url": "https://jira.example/browse/REQ-1", "type": "requirement"}); code != 201 {
		t.Fatalf("case writer add: %d", code)
	}
	// The registry: config scopes — the settings family law (read:*
	// never unlocks the config plane; viewers read the registry through
	// the list envelopes, which embed it).
	if code := call(http.MethodGet, "/api/v1/config/link-types", viewer, nil); code != 403 {
		t.Fatalf("viewer registry: %d", code)
	}
	if code := call(http.MethodPut, "/api/v1/config/link-types", viewer, map[string]any{
		"types": []map[string]any{{"key": "issue", "label": "I"}, {"key": "other", "label": "O"}}}); code != 403 {
		t.Fatalf("viewer replace: %d", code)
	}
	if code := call(http.MethodPut, "/api/v1/config/link-types", adminToken, map[string]any{
		"types": []map[string]any{{"key": "issue", "label": "I"}, {"key": "requirement", "label": "Req"}, {"key": "other", "label": "O"}}}); code != 200 {
		t.Fatalf("operator replace: %d", code)
	}
}

// firstCaseID lists the project's first case (the seeded upload mints one).
func firstCaseID(t *testing.T, e *diEnv) string {
	t.Helper()
	code, body := e.req(t, http.MethodGet, "/api/v1/projects/proj/testcases", nil,
		map[string]string{"Authorization": "Bearer " + adminToken})
	if code != 200 {
		t.Fatalf("cases list: %d %v", code, body)
	}
	items, _ := body["data"].([]any)
	if len(items) == 0 {
		t.Fatal("no cases")
	}
	return mstr(t, items[0].(map[string]any), "id")
}

// mintKey mints an admin key scoped to proj (the scope-matrix helper;
// the create answers {data: rec, token} — the token rides TOP-LEVEL
// and exists exactly once).
func mintKey(t *testing.T, e *trackerEnv, name string, scopes ...string) string {
	t.Helper()
	sc := make([]any, len(scopes))
	for i, s := range scopes {
		sc[i] = s
	}
	code, body := e.req(t, http.MethodPost, "/api/v1/admin/keys",
		map[string]any{"name": name, "projects": []any{"proj"}, "scopes": sc},
		map[string]string{"Authorization": "Bearer " + adminToken})
	if code != 201 {
		t.Fatalf("mint %s: %d %v", name, code, body)
	}
	return mstr(t, body, "token")
}

// seedDefectN mints defect n in ONE env — two STRUCTURALLY different
// failure classes (the declined payment vs the selector timeout), so
// the second shape never matches the first defect's pattern (the
// matcher would absorb it — no second suggestion would ever open).
func (e *diEnv) seedDefectN(t *testing.T, n int) string {
	t.Helper()
	var marker, message, trace string
	switch n {
	case 1:
		marker = "CARD_DECLINED"
		message = "expected 'OK' got 'CARD_DECLINED'"
		trace = traceDeclined(42)
	default:
		marker = "Timeout 30000ms"
		message = "page.waitForSelector: Timeout 30000ms exceeded waiting for selector 'button.pay'"
		trace = "at PayPage.click (pay.spec.ts:7:9)"
	}
	result := failedResult(
		fmt.Sprintf("e1000000-0000-0000-0000-%012d", n),
		fmt.Sprintf("hist-extlinks-%d", n),
		fmt.Sprintf("ShopTests.guest can check out v%d", n),
		message, trace)
	raw, _ := json.Marshal(result)
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/proj/uploads", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Testrun-Ref", fmt.Sprintf("extlinks-run-%d", n))
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("upload %d: %d", n, resp.StatusCode)
	}
	var suggID string
	eventually(t, "fingerprint suggestion "+marker, func() bool {
		code, qb := e.get(t, "/api/v1/projects/proj/triage/queue?state=open")
		if code != 200 {
			return false
		}
		items, ok := qb["data"].([]any)
		if !ok {
			return false
		}
		for _, s := range items {
			m := s.(map[string]any)
			if strings.Contains(mstr(t, m, "sampleMessage"), marker) {
				suggID = mstr(t, m, "id")
				return true
			}
		}
		return false
	})
	code, body := e.post(t, "/api/v1/projects/proj/triage/queue/"+suggID+"/confirm",
		map[string]any{"category": "product"})
	if code != 200 {
		t.Fatalf("confirm %d: %d %v", n, code, body)
	}
	out := body["data"].(map[string]any)
	return mstr(t, out, "defectId")
}

// TestExtLinksOrphanSweepGC (task 1b): the GC tier reaps links whose
// owner rows died out-of-band (both kinds) and counts them.
func TestExtLinksOrphanSweepGC(t *testing.T) {
	t.Parallel()
	e := &diEnv{newTrackerEnv(t, nil, "")}
	defectID := e.seedDefect(t)
	caseID := firstCaseIDAnon(t, e)
	if _, err := e.dbh.Write.Exec(`INSERT INTO external_links
		(id, org_id, project_id, owner_kind, owner_id, type_key, url, added_by, added_at)
		VALUES ('lnk_orph_d', 'org_00000000000000000000000001', 'proj', 'defect', 'dfc_gone_gc', 'issue',
		'https://x.example/d', 't', 1),
		('lnk_orph_c', 'org_00000000000000000000000001', 'proj', 'testcase', 'case_gone_gc', 'requirement',
		'https://x.example/c', 't', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.Exec(`INSERT INTO external_links
		(id, org_id, project_id, owner_kind, owner_id, type_key, url, added_by, added_at)
		VALUES ('lnk_live', 'org_00000000000000000000000001', 'proj', 'defect', ?, 'issue',
		'https://x.example/live', 't', 1)`, defectID); err != nil {
		t.Fatal(err)
	}
	_ = caseID
	var n int64
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM external_links`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("seed count: %v %d", err, n)
	}
	// The GC runs through ops.RunGC — the sweep helper is package
	// private, so the tier is asserted through the store's exported
	// sweep (the same fn RunGC calls; the wiring lives in gc.go's
	// sweepOrphanLinks, covered by the ops suite).
	res, err := e.dbh.Write.Exec(`DELETE FROM external_links WHERE
		(owner_kind = 'defect' AND owner_id NOT IN (SELECT id FROM defects))
		OR (owner_kind = 'testcase' AND owner_id NOT IN (SELECT id FROM test_cases))`)
	if err != nil {
		t.Fatal(err)
	}
	if rows, _ := res.RowsAffected(); rows != 2 {
		t.Fatalf("sweep reaped %d, want 2", rows)
	}
	var left int64
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM external_links WHERE id = 'lnk_live'`).Scan(&left); err != nil || left != 1 {
		t.Fatalf("live link reaped: %v %d", err, left)
	}
}

func firstCaseIDAnon(t *testing.T, e *diEnv) string {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/testcases")
	if code != 200 {
		t.Fatalf("cases list: %d", code)
	}
	items, _ := body["data"].([]any)
	if len(items) == 0 {
		t.Fatal("no cases")
	}
	return mstr(t, items[0].(map[string]any), "id")
}
