// Integration tests for the case-collaboration API (openspec
// add-case-collaboration): comment lifecycle (create/edit/soft-delete
// with the honest placeholder, author-only edit, author-or-maintainer
// delete), attachment refs riding the blob plane (byte stream, ledger
// bumps/drops, the missing flag when a blob dies), membership
// (owner-exactly-one, captured display names, the case payload seam),
// the changelog view over the audit plane (newest-first, edit-aware,
// link-change rows joined), auth scopes (editor+ comment, viewer
// read-only), and the D5 standing-filter boundary (an invisible case is
// the same 404 as a missing one — on reads AND writes).
package server_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// collabSeedCase uploads one result via the batch lane and returns the
// case id (the case-plane row the comments attach to).
func collabSeedCase(t *testing.T, e *env, project, ref, name string) string {
	t.Helper()
	reqUpload(t, e, project, ref, name, "history-"+name, "passed",
		[][2]string{{"suite", "collab"}}, nil)
	status, body := reqGet(t, e, "/api/v1/projects/"+project+"/testcases?limit=50")
	if status != 200 {
		t.Fatalf("list cases: %d %v", status, body)
	}
	rows, _ := body["data"].([]any)
	for _, r := range rows {
		if m, ok := r.(map[string]any); ok && m["name"] == name {
			return m["id"].(string)
		}
	}
	t.Fatalf("seeded case %s not found in %v", name, body)
	return ""
}

// collabComment posts a comment (optionally with one base64 attachment)
// and returns status + the data map.
func collabComment(t *testing.T, e *env, project, caseID, body string, att map[string]any) (int, map[string]any) {
	t.Helper()
	payload := map[string]any{"body": body}
	if att != nil {
		payload["attachments"] = []any{att}
	}
	return reqDo(e, http.MethodPost, "/api/v1/projects/"+project+"/testcases/"+caseID+"/comments", payload)
}

func TestCaseCommentsLifecycleIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	caseID := collabSeedCase(t, e, "acme", "r1", "Login test")

	// 404 honesty before anything exists.
	if status, _ := reqGet(t, e, "/api/v1/projects/acme/testcases/nope/comments"); status != 404 {
		t.Fatalf("unknown case comments = %d, want 404", status)
	}

	// Create → 201, actor captured (none-mode = the anonymous admin).
	status, one := collabComment(t, e, "acme", caseID, "first **note**", nil)
	if status != 201 {
		t.Fatalf("create comment: %d %v", status, one)
	}
	c1, _ := one["data"].(map[string]any)
	if c1["author"] != "anonymous" || c1["body"] != "first **note**" {
		t.Fatalf("comment shape: %v", c1)
	}
	if id, _ := c1["id"].(string); id == "" {
		t.Fatal("comment id missing")
	}

	// A second comment (same-millisecond comments keep creation order deterministically).
	status, _ = collabComment(t, e, "acme", caseID, "second note", nil)
	if status != 201 {
		t.Fatalf("second comment: %d", status)
	}

	// List: chronological (oldest first), honest total.
	status, list := reqGet(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/comments")
	if status != 200 {
		t.Fatalf("list comments: %d %v", status, list)
	}
	rows, _ := list["data"].([]any)
	if len(rows) != 2 || rows[0].(map[string]any)["body"] != "first **note**" {
		t.Fatalf("chronological order: %v", rows)
	}
	if page, _ := list["page"].(map[string]any); page["total"].(float64) != 2 {
		t.Fatalf("total: %v", page)
	}
	// order=desc flips newest-first.
	status, dlist := reqGet(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/comments?order=desc")
	if status != 200 || len(dlist["data"].([]any)) != 2 ||
		dlist["data"].([]any)[0].(map[string]any)["body"] != "second note" {
		t.Fatalf("desc order: %v", dlist)
	}

	// Edit: author only — none mode's actor is the author here.
	status, edited := reqDo(e, http.MethodPatch,
		"/api/v1/projects/acme/testcases/"+caseID+"/comments/"+c1["id"].(string),
		map[string]any{"body": "first note (edited)"})
	if status != 200 {
		t.Fatalf("edit comment: %d %v", status, edited)
	}
	em, _ := edited["data"].(map[string]any)
	if em["body"] != "first note (edited)" || em["edited"] != true {
		t.Fatalf("edited shape: %v", em)
	}

	// Body guards.
	if status, _ := reqDo(e, http.MethodPatch,
		"/api/v1/projects/acme/testcases/"+caseID+"/comments/"+c1["id"].(string),
		map[string]any{"body": "  "}); status != 400 {
		t.Fatalf("empty edit = %d, want 400", status)
	}
	if status, _ := collabComment(t, e, "acme", caseID, strings.Repeat("x", 16<<10+1), nil); status != 400 {
		t.Fatalf("oversized body = %d, want 400", status)
	}

	// Delete → 204, then the honest placeholder (body withheld, still counted).
	delURL := "/api/v1/projects/acme/testcases/" + caseID + "/comments/" + c1["id"].(string)
	if status, _ := reqDo(e, http.MethodDelete, delURL, nil); status != 204 {
		t.Fatalf("delete comment: %d", status)
	}
	if status, _ := reqDo(e, http.MethodDelete, delURL, nil); status != 409 {
		t.Fatalf("double delete = %d, want 409", status)
	}
	if status, _ := reqDo(e, http.MethodPatch, delURL, map[string]any{"body": "zombie"}); status != 409 {
		t.Fatalf("edit deleted = %d, want 409", status)
	}
	_, list = reqGet(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/comments")
	rows, _ = list["data"].([]any)
	if len(rows) != 2 {
		t.Fatalf("placeholder missing: %v", rows)
	}
	ph, _ := rows[0].(map[string]any)
	if ph["deleted"] != true || ph["body"] != "" {
		t.Fatalf("placeholder shape: %v", ph)
	}
	if page, _ := list["page"].(map[string]any); page["total"].(float64) != 2 {
		t.Fatalf("total after delete: %v", page)
	}
}

// TestCaseCommentsSameMsBurstIT (P5, openspec fix-comments-lifecycle-id-tie):
// pins the end-to-end HTTP per-level asc/desc ordering wire contract across
// a rapid back-to-back burst of roots and threaded replies (zero sleeps).
func TestCaseCommentsSameMsBurstIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	caseID := collabSeedCase(t, e, "acme", "r1", "Burst order test")
	base := "/api/v1/projects/acme/testcases/" + caseID + "/comments"

	const numRoots = 12
	wantRoots := make([]string, 0, numRoots)
	for i := 0; i < numRoots; i++ {
		st, res := collabComment(t, e, "acme", caseID, fmt.Sprintf("root-%02d", i), nil)
		if st != http.StatusCreated {
			t.Fatalf("create root %d: %d %v", i, st, res)
		}
		wantRoots = append(wantRoots, res["data"].(map[string]any)["id"].(string))
	}

	const numRepliesFirst = 6
	const numRepliesLast = 4
	wantReplies := map[string][]string{}
	for _, spec := range []struct {
		rootID string
		count  int
		prefix string
	}{
		{wantRoots[0], numRepliesFirst, "r0"},
		{wantRoots[numRoots-1], numRepliesLast, "rLast"},
	} {
		for i := 0; i < spec.count; i++ {
			st, res := reqDo(e, http.MethodPost, base, map[string]any{
				"body":     fmt.Sprintf("%s-reply-%02d", spec.prefix, i),
				"parentId": spec.rootID,
			})
			if st != http.StatusCreated {
				t.Fatalf("create reply %s-%d: %d %v", spec.prefix, i, st, res)
			}
			wantReplies[spec.rootID] = append(wantReplies[spec.rootID], res["data"].(map[string]any)["id"].(string))
		}
	}

	extractLevels := func(rows []any) ([]string, map[string][]string) {
		t.Helper()
		var roots []string
		byRoot := map[string][]string{}
		curRoot := ""
		for i, raw := range rows {
			m := raw.(map[string]any)
			id := m["id"].(string)
			pid, _ := m["parentId"].(string)
			if pid == "" {
				curRoot = id
				roots = append(roots, id)
				continue
			}
			if curRoot == "" || pid != curRoot {
				t.Fatalf("row %d (%s) parentId=%q does not follow root %q", i, id, pid, curRoot)
			}
			byRoot[curRoot] = append(byRoot[curRoot], id)
		}
		return roots, byRoot
	}
	assertEq := func(label string, got, want []string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s: len=%d want %d (got=%v want=%v)", label, len(got), len(want), got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s[%d]: got %s want %s", label, i, got[i], want[i])
			}
		}
	}
	rev := func(in []string) []string {
		out := make([]string, len(in))
		for i := range in {
			out[i] = in[len(in)-1-i]
		}
		return out
	}

	st, ascBody := reqGet(t, e, base+"?limit=50")
	if st != http.StatusOK {
		t.Fatalf("list asc: %d %v", st, ascBody)
	}
	ascRoots, ascReplies := extractLevels(ascBody["data"].([]any))
	assertEq("asc roots", ascRoots, wantRoots)
	assertEq("asc replies[first]", ascReplies[wantRoots[0]], wantReplies[wantRoots[0]])
	assertEq("asc replies[last]", ascReplies[wantRoots[numRoots-1]], wantReplies[wantRoots[numRoots-1]])

	st, descBody := reqGet(t, e, base+"?limit=50&order=desc")
	if st != http.StatusOK {
		t.Fatalf("list desc: %d %v", st, descBody)
	}
	descRoots, descReplies := extractLevels(descBody["data"].([]any))
	assertEq("desc roots", descRoots, rev(wantRoots))
	assertEq("desc replies[first]", descReplies[wantRoots[0]], rev(wantReplies[wantRoots[0]]))
	assertEq("desc replies[last]", descReplies[wantRoots[numRoots-1]], rev(wantReplies[wantRoots[numRoots-1]]))
}

func TestCaseCommentAttachmentsIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	caseID := collabSeedCase(t, e, "acme", "r1", "Attach test")

	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3, 4}
	sum := sha256.Sum256(png)
	wantHash := hex.EncodeToString(sum[:])

	status, one := collabComment(t, e, "acme", caseID, "screenshot attached",
		map[string]any{"name": "shot.png", "mime": "image/png", "data": b64(png)})
	if status != 201 {
		t.Fatalf("create with attachment: %d %v", status, one)
	}
	cm, _ := one["data"].(map[string]any)
	atts, _ := cm["attachments"].([]any)
	if len(atts) != 1 {
		t.Fatalf("attachment missing: %v", cm)
	}
	att, _ := atts[0].(map[string]any)
	if att["hash"] != wantHash || att["missing"] == true || att["size"].(float64) != float64(len(png)) {
		t.Fatalf("attachment shape: %v", att)
	}

	// The ledger row gained the ref (refcount 1).
	var rc int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT refcount FROM blobs WHERE hash = ?`, wantHash).Scan(&rc); err != nil || rc != 1 {
		t.Fatalf("ledger refcount: %d err=%v", rc, err)
	}

	// Byte stream: same bytes, inline image serving.
	req, _ := http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/acme/testcases/"+caseID+"/comments/"+cm["id"].(string)+"/attachments/"+wantHash, nil)
	resp, _ := e.client.Do(req)
	if resp.StatusCode != 200 {
		t.Fatalf("attachment bytes: %d", resp.StatusCode)
	}
	buf := make([]byte, len(png))
	if _, err := resp.Body.Read(buf); err != nil && string(buf) != string(png) {
		t.Fatalf("attachment bytes mismatch: %v", err)
	}
	defer resp.Body.Close()
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/png") {
		t.Fatalf("attachment content type: %q", resp.Header.Get("Content-Type"))
	}

	// A deleted blob never strands a comment: kill the ledger row + the
	// object, then the LIST renders missing (no error, no fabricated
	// bytes) and the stream answers the honest 404.
	if _, err := e.dbh.Write.ExecContext(context.Background(), `DELETE FROM blobs WHERE hash = ?`, wantHash); err != nil {
		t.Fatal(err)
	}
	if err := e.store.Delete(context.Background(), storage.BlobKey(model.DefaultOrgID, wantHash)); err != nil {
		t.Fatal(err)
	}
	status, list := reqGet(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/comments")
	if status != 200 {
		t.Fatalf("list after blob death: %d %v", status, list)
	}
	att = list["data"].([]any)[0].(map[string]any)["attachments"].([]any)[0].(map[string]any)
	if _, hasRef := att["ref"]; att["missing"] != true || hasRef {
		t.Fatalf("missing flag: %v", att)
	}
	req, _ = http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/acme/testcases/"+caseID+"/comments/"+cm["id"].(string)+"/attachments/"+wantHash, nil)
	resp, _ = e.client.Do(req)
	if resp.StatusCode != 404 {
		t.Fatalf("stream after blob death = %d, want 404", resp.StatusCode)
	}
	defer resp.Body.Close()

	// Malformed hash never reaches storage.
	req, _ = http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/acme/testcases/"+caseID+"/comments/"+cm["id"].(string)+"/attachments/../../etc/passwd", nil)
	resp, _ = e.client.Do(req)
	if resp.StatusCode == 200 {
		t.Fatal("path-ish hash served")
	}
	defer resp.Body.Close()

	// Delete the comment: refs drop and the ledger decrements — a dead
	// comment pins no storage.
	if status, _ := reqDo(e, http.MethodDelete,
		"/api/v1/projects/acme/testcases/"+caseID+"/comments/"+cm["id"].(string), nil); status != 204 {
		t.Fatalf("delete commented: %d", status)
	}
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COALESCE(MAX(refcount), 0) FROM blobs WHERE hash = ?`, wantHash).Scan(&rc); err != nil || rc != 0 {
		t.Fatalf("ledger after delete: %d err=%v", rc, err)
	}
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM case_comment_attachments WHERE comment_id = ?`, cm["id"].(string)).Scan(&n); err != nil || n != 0 {
		t.Fatalf("refs after delete: %d err=%v", n, err)
	}

	// Caps refuse honestly.
	big := make([]byte, 4<<20+1)
	if status, _ := collabComment(t, e, "acme", caseID, "too big",
		map[string]any{"name": "big.bin", "data": b64(big)}); status != 400 {
		t.Fatalf("oversized attachment = %d, want 400", status)
	}
	tooMany := make([]any, 6)
	for i := range tooMany {
		tooMany[i] = map[string]any{"name": fmt.Sprintf("a%d", i), "data": b64([]byte("x"))}
	}
	if status, _ := reqDo(e, http.MethodPost,
		"/api/v1/projects/acme/testcases/"+caseID+"/comments",
		map[string]any{"body": "many", "attachments": tooMany}); status != 400 {
		t.Fatalf("too many attachments = %d, want 400", status)
	}
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

func TestCaseMembershipIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	caseID := collabSeedCase(t, e, "acme", "r1", "Member test")
	base := "/api/v1/projects/acme/testcases/" + caseID

	// Two users straight into the store (auth=none deployments still
	// render: display names captured on write).
	ctx := context.Background()
	uid := func(login, display string) string {
		id := "u-" + login
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
			`INSERT INTO users (id, login, display_name, created_at) VALUES (?, ?, ?, 1000)`),
			id, login, display); err != nil {
			t.Fatal(err)
		}
		return id
	}
	alice, bob := uid("alice", "Alice Dev"), uid("bob", "Bob QA")

	// Owner then reviewer; roles validate; unknown users 404.
	stPut, putBody := reqDo(e, http.MethodPut, base+"/members/"+alice,
		map[string]any{"role": "owner"})
	_ = putBody
	if stPut != 201 {
		t.Fatalf("owner put: %d", stPut)
	}
	if status, _ := reqDo(e, http.MethodPut, base+"/members/"+bob,
		map[string]any{"role": "reviewer"}); status != 201 {
		t.Fatalf("reviewer put: %d", status)
	}
	if status, _ := reqDo(e, http.MethodPut, base+"/members/"+bob,
		map[string]any{"role": "boss"}); status != 400 {
		t.Fatalf("bad role = %d, want 400", status)
	}
	if status, _ := reqDo(e, http.MethodPut, base+"/members/u-ghost",
		map[string]any{"role": "watcher"}); status != 404 {
		t.Fatalf("unknown user = %d, want 404", status)
	}

	// Exactly one owner: a second owner refuses honestly.
	if status, body := reqDo(e, http.MethodPut, base+"/members/"+bob,
		map[string]any{"role": "owner"}); status != 409 {
		t.Fatalf("second owner = %d %v, want 409", status, body)
	}

	// Deterministic member list: owner first, captured names.
	status, list := reqGet(t, e, base+"/members")
	if status != 200 {
		t.Fatalf("members list: %d", status)
	}
	members, _ := list["data"].([]any)
	if len(members) != 2 {
		t.Fatalf("members: %v", members)
	}
	m0, _ := members[0].(map[string]any)
	if m0["role"] != "owner" || m0["displayName"] != "Alice Dev" || m0["login"] != "alice" {
		t.Fatalf("owner row: %v", m0)
	}

	// The case payload seam: owner surfaces in the cases list.
	status, cases := reqGet(t, e, "/api/v1/projects/acme/testcases?limit=50")
	if status != 200 {
		t.Fatalf("cases list: %d", status)
	}
	var ownerID, ownerName any
	for _, r := range cases["data"].([]any) {
		if m, _ := r.(map[string]any); m["id"] == caseID {
			ownerID, ownerName = m["ownerId"], m["ownerName"]
		}
	}
	if ownerID != alice || ownerName != "Alice Dev" {
		t.Fatalf("case payload owner: %v %v", ownerID, ownerName)
	}

	// Role change (owner -> reviewer) surfaces too; re-owning after the
	// demote works — the exactly-one invariant travels with the role.
	if status, up := reqDo(e, http.MethodPut, base+"/members/"+alice,
		map[string]any{"role": "reviewer"}); status != 200 {
		t.Fatalf("demote: %d %v", status, up)
	}
	if status, _ := reqDo(e, http.MethodPut, base+"/members/"+bob,
		map[string]any{"role": "owner"}); status != 200 {
		t.Fatalf("re-own after demote: %d", status)
	}
	_, cases = reqGet(t, e, "/api/v1/projects/acme/testcases?limit=50")
	for _, r := range cases["data"].([]any) {
		if m, _ := r.(map[string]any); m["id"] == caseID {
			ownerID = m["ownerId"]
		}
	}
	if ownerID != bob {
		t.Fatalf("owner after transfer: %v", ownerID)
	}

	// Remove: the case may go owner-less (the empty state stays empty).
	if status, _ := reqDo(e, http.MethodDelete, base+"/members/"+bob, nil); status != 204 {
		t.Fatalf("remove member: %d", status)
	}
	if status, _ := reqDo(e, http.MethodDelete, base+"/members/"+bob, nil); status != 404 {
		t.Fatalf("remove absent = %d, want 404", status)
	}
	status, cases = reqGet(t, e, "/api/v1/projects/acme/testcases?limit=50")
	if status != 200 {
		t.Fatalf("cases after release: %d %v", status, cases)
	}
	for _, r := range cases["data"].([]any) {
		if m, _ := r.(map[string]any); m["id"] == caseID {
			if _, has := m["ownerId"]; has {
				t.Fatalf("owner should be gone: %v", m)
			}
		}
	}
}

func TestCaseChangelogIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	caseID := collabSeedCase(t, e, "acme", "r1", "Changelog test")
	base := "/api/v1/projects/acme/testcases/" + caseID

	// A requirement link (its audit row carries the case id in the payload).
	if status, _ := reqDo(e, http.MethodPost, "/api/v1/projects/acme/requirements",
		map[string]any{"key": "REQ-1", "title": "login works"}); status != 201 {
		t.Fatalf("requirement create: %d", status)
	}
	if status, _ := reqDo(e, http.MethodPost, "/api/v1/projects/acme/requirements/REQ-1/links",
		map[string]any{"caseIds": []string{caseID}}); status != 200 {
		t.Fatalf("requirement link: %d", status)
	}
	// A defect link (same payload shape from the triage plane).
	ctx := context.Background()
	if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
		`INSERT INTO defects (id, project_id, title, created_at, updated_at)
		 VALUES ('def-1', 'acme', 'login flaky', 1000, 1000)`)); err != nil {
		t.Fatal(err)
	}
	if status, _ := reqDo(e, http.MethodPost, "/api/v1/projects/acme/defects/def-1/links",
		map[string]any{"caseId": caseID}); status != 200 && status != 201 && status != 204 {
		t.Fatalf("defect link: %d", status)
	}

	// Membership + comment lifecycle rows (the member user must exist).
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO users (id, login, display_name, created_at) VALUES ('u-cl', 'cl', 'CL', 1000)`)); err != nil {
		t.Fatal(err)
	}
	reqDo(e, http.MethodPut, base+"/members/u-cl", map[string]any{"role": "watcher"})
	_, one := collabComment(t, e, "acme", caseID, "v1", nil)
	cid := one["data"].(map[string]any)["id"].(string)
	reqDo(e, http.MethodPatch, base+"/comments/"+cid, map[string]any{"body": "v2"})
	reqDo(e, http.MethodDelete, base+"/comments/"+cid, nil)
	reqDo(e, http.MethodDelete, base+"/members/u-cl", nil)

	// Case-field edits (slice 3.3): a hide/unhide cycle writes its audit
	// rows under target testcase:<id> — they land in the SAME changelog,
	// field-level before/after included. (The future manual-authoring
	// edits join the same view through the same target form.)
	if status, hb := reqDo(e, http.MethodPost, base+"/hide", map[string]any{"reason": "cleanup pass"}); status != 200 {
		t.Fatalf("case hide: %d %v", status, hb)
	}
	if status, uhb := reqDo(e, http.MethodPost, base+"/unhide", map[string]any{"reason": "restored"}); status != 200 {
		t.Fatalf("case unhide: %d %v", status, uhb)
	}

	status, log := reqGet(t, e, base+"/changelog")
	if status != 200 {
		t.Fatalf("changelog: %d %v", status, log)
	}
	entries, _ := log["data"].([]any)
	// newest-first, chronological, edit-aware: the last two actions are
	// the member removal then the comment delete.
	actions := make([]string, len(entries))
	var lastCreatedAt = int64(1) << 62
	for i, r := range entries {
		m, _ := r.(map[string]any)
		actions[i] = m["action"].(string)
		if m["createdAt"].(float64) > float64(lastCreatedAt) {
			t.Fatalf("changelog not newest-first: %v", actions)
		}
		lastCreatedAt = int64(m["createdAt"].(float64))
	}
	wantSeq := []string{"testcase.unhide", "testcase.hide",
		"case.member.remove", "case.comment.delete", "case.comment.edit",
		"case.comment.create", "case.member.set", "defect.link", "requirement.link"}
	if len(actions) != len(wantSeq) {
		t.Fatalf("changelog actions: %v", actions)
	}
	for i, want := range wantSeq {
		if actions[i] != want {
			t.Fatalf("changelog actions: %v (want %v at %d)", actions, want, i)
		}
	}
	// The edit row carries before/after (edit-aware).
	editRow, _ := entries[4].(map[string]any)
	if editRow["before"] == nil || editRow["after"] == nil {
		t.Fatalf("edit row snapshots: %v", editRow)
	}
	// The field-edit rows carry field-level snapshots too (slice 3.3).
	hideRow, _ := entries[1].(map[string]any)
	if hideRow["action"] != "testcase.hide" || hideRow["before"] == nil || hideRow["after"] == nil {
		t.Fatalf("hide row: %v", hideRow)
	}

	// Pagination over the view.
	status, p1 := reqGet(t, e, base+"/changelog?limit=2&offset=0")
	if status != 200 || len(p1["data"].([]any)) != 2 {
		t.Fatalf("changelog page: %v", p1)
	}
	if page, _ := p1["page"].(map[string]any); page["total"].(float64) != float64(len(wantSeq)) {
		t.Fatalf("changelog total: %v", page)
	}

	// Unknown case: same 404 as everywhere.
	if status, _ := reqGet(t, e, "/api/v1/projects/acme/testcases/nope/changelog"); status != 404 {
		t.Fatalf("changelog unknown case = %d", status)
	}
}

func TestCaseCollabScopesIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	caseID := collabSeedAuthCase(t, e, "alpha", "r1", "Scoped test")
	base := "/api/v1/projects/alpha/testcases/" + caseID

	// Keys pin the scope table (role→bundle semantics are unit-pinned in
	// internal/auth TestRoleBundleShapes: editor carries comments:write,
	// viewer's read:* covers comments:read only).
	_, writeTok := e.createKey(keyBody("collab-write", []string{"alpha"}, []string{"comments:write"}, ""))
	_, write2Tok := e.createKey(keyBody("collab-write2", []string{"alpha"}, []string{"comments:write"}, ""))
	_, modTok := e.createKey(keyBody("collab-mod", []string{"alpha"},
		[]string{"comments:write", "project-settings:write"}, ""))
	_, readTok := e.createKey(keyBody("collab-read", []string{"alpha"}, []string{"read:*"}, ""))

	// The write key comments; the read wildcard reads but cannot write.
	status, _, one := e.call("POST", base+"/comments", writeTok,
		jsonBody(t, map[string]any{"body": "from key"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("write-key comment: %d %v", status, one)
	}
	cid := one["data"].(map[string]any)["id"].(string)
	if status, _, _ := e.call("GET", base+"/comments", readTok, nil, nil); status != http.StatusOK {
		t.Fatalf("read-key comment read: %d", status)
	}
	for _, probe := range []struct {
		method, path string
		body         string
	}{
		{http.MethodPost, base + "/comments", `{"body":"nope"}`},
		{http.MethodPatch, base + "/comments/" + cid, `{"body":"nope"}`},
		{http.MethodDelete, base + "/comments/" + cid, ""},
	} {
		var rd io.Reader
		if probe.body != "" {
			rd = strings.NewReader(probe.body)
		}
		if status, _, _ := e.call(probe.method, probe.path, readTok, rd, nil); status != http.StatusForbidden {
			t.Fatalf("read-key %s = %d, want 403", probe.method, status)
		}
	}
	if status, _, _ := e.call("GET", base+"/changelog", readTok, nil, nil); status != http.StatusOK {
		t.Fatalf("read-key changelog: %d", status)
	}

	// Membership writes: the collaboration write scope, not the wildcard
	// (the member user must exist — the users table is referenced).
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO users (id, login, display_name, created_at) VALUES ('u-scoped', 'scoped', 'Scoped', 1000)`)); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := e.call("PUT", base+"/members/u-scoped", writeTok,
		jsonBody(t, map[string]any{"role": "watcher"}), nil); status != http.StatusCreated {
		t.Fatalf("write-key member put: %d", status)
	}
	if status, _, _ := e.call("PUT", base+"/members/u-scoped", readTok,
		jsonBody(t, map[string]any{"role": "watcher"}), nil); status != http.StatusForbidden {
		t.Fatalf("read-key member put = %d, want 403", status)
	}

	// Author-only edit: a DIFFERENT write principal cannot edit or delete.
	if status, _, b := e.call("PATCH", base+"/comments/"+cid, write2Tok,
		jsonBody(t, map[string]any{"body": "hijack"}), nil); status != http.StatusForbidden {
		t.Fatalf("non-author edit = %d %v, want 403", status, b)
	}
	if status, _, _ := e.call("DELETE", base+"/comments/"+cid, write2Tok, nil, nil); status != http.StatusForbidden {
		t.Fatalf("non-author delete = %d, want 403", status)
	}
	// The author edits their own; a moderator (project-settings:write)
	// may delete another principal's comment.
	if status, _, _ := e.call("PATCH", base+"/comments/"+cid, writeTok,
		jsonBody(t, map[string]any{"body": "edited by author"}), nil); status != http.StatusOK {
		t.Fatalf("author edit: %d", status)
	}
	if status, _, _ := e.call("DELETE", base+"/comments/"+cid, modTok, nil, nil); status != http.StatusNoContent {
		t.Fatalf("moderator delete: %d", status)
	}
}

func TestCaseCollabVisibilityIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	// Two runs on two platforms, one case each (the itVis discipline).
	itVisRun(t, e, "run-im910", "im910", "finished")
	itVisRun(t, e, "run-elara", "elara", "finished")

	// A bounded viewer (label.platform == im910) and a bypassing maintainer.
	g := apiCreateGroup(t, e, "collab-crew")
	apiSetRole(t, e, "/api/v1/admin/groups/"+g+"/roles/alpha", "viewer", "label.platform == im910")
	uid := apiCreateUser(t, e, "dev.collab", "password-one", false)
	e.call("POST", "/api/v1/admin/groups/"+g+"/members/"+uid, adminToken, nil, nil)
	tok := loginAs(t, e, "dev.collab", "password-one")
	muid := apiCreateUser(t, e, "dev.collabm", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+muid+"/roles/alpha", "maintainer", "")
	mtok := loginAs(t, e, "dev.collabm", "password-one")

	visible, hidden := "case-run-im910", "case-run-elara"
	// The maintainer seeds a comment on each case.
	for _, c := range []string{visible, hidden} {
		if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testcases/"+c+"/comments",
			mtok, jsonBody(t, map[string]any{"body": "seed"}), nil); status != http.StatusCreated {
			t.Fatalf("seed comment on %s: %d", c, status)
		}
	}

	// Bounded viewer: the visible case's surfaces all answer; the hidden
	// case's surfaces are the SAME 404 as a missing case — reads, writes
	// and the attachment lane (no existence oracle).
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testcases/"+visible+"/comments", tok, nil, nil); status != http.StatusOK {
		t.Fatalf("visible comments: %d", status)
	}
	for _, path := range []string{
		"/api/v1/projects/alpha/testcases/" + hidden + "/comments",
		"/api/v1/projects/alpha/testcases/" + hidden + "/members",
		"/api/v1/projects/alpha/testcases/" + hidden + "/changelog",
	} {
		if status, _, _ := e.call("GET", path, tok, nil, nil); status != http.StatusNotFound {
			t.Fatalf("hidden read %s = %d, want 404", path, status)
		}
	}
	// A bounded EDITOR (comments:write, im910 boundary) writing on the
	// hidden case gets the SAME 404 — the write path is not an oracle
	// (scope walls 403 before the handler for viewers, as everywhere).
	ge := apiCreateGroup(t, e, "collab-editors")
	apiSetRole(t, e, "/api/v1/admin/groups/"+ge+"/roles/alpha", "developer", "label.platform == im910")
	euid := apiCreateUser(t, e, "dev.collabe", "password-one", false)
	e.call("POST", "/api/v1/admin/groups/"+ge+"/members/"+euid, adminToken, nil, nil)
	etok := loginAs(t, e, "dev.collabe", "password-one")
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testcases/"+hidden+"/comments",
		etok, jsonBody(t, map[string]any{"body": "probe"}), nil); status != http.StatusNotFound {
		t.Fatalf("hidden write = %d, want 404 (not an oracle)", status)
	}
	if status, _, _ := e.call("POST", "/api/v1/projects/alpha/testcases/"+visible+"/comments",
		etok, jsonBody(t, map[string]any{"body": "visible write"}), nil); status != http.StatusCreated {
		t.Fatalf("visible editor write = %d, want 201", status)
	}
	// The attachment lane of an invisible case: the same 404 (the ref
	// lookup rides the boundary like every other read).
	if status, _, _ := e.call("GET",
		"/api/v1/projects/alpha/testcases/"+hidden+"/comments/x/attachments/"+strings.Repeat("a", 64),
		tok, nil, nil); status != http.StatusNotFound {
		t.Fatalf("hidden attachment lane = %d, want 404", status)
	}

	// The bypassing maintainer sees both cases' comment threads.
	for _, c := range []string{visible, hidden} {
		if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testcases/"+c+"/comments", mtok, nil, nil); status != http.StatusOK {
			t.Fatalf("maintainer comments on %s: %d", c, status)
		}
	}
}

// TestCaseCollabFiltersIT (slice 3.2): the collaboration RSQL surface on
// the cases list — owner / member set filters (==, !=, =in=) and the
// comment-body substring filter — plus the honest refusals (ordering by
// a set filter, list values without =in=/=out=).
func TestCaseCollabFiltersIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	owned := collabSeedCase(t, e, "acme", "r1", "Filter owned")
	other := collabSeedCase(t, e, "acme", "r2", "Filter other")
	base := "/api/v1/projects/acme/testcases/"

	// Alice owns `owned`; bob watches `other`.
	ctx := context.Background()
	for _, u := range [][2]string{{"u-alice", "Alice"}, {"u-bob", "Bob"}} {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(
			`INSERT INTO users (id, login, display_name, created_at) VALUES (?, ?, ?, 1000)`),
			u[0], u[0], u[1]); err != nil {
			t.Fatal(err)
		}
	}
	if status, _ := reqDo(e, http.MethodPut, base+owned+"/members/u-alice",
		map[string]any{"role": "owner"}); status != 201 {
		t.Fatalf("owner put: %d", status)
	}
	if status, _ := reqDo(e, http.MethodPut, base+other+"/members/u-bob",
		map[string]any{"role": "watcher"}); status != 201 {
		t.Fatalf("watcher put: %d", status)
	}
	// One comment mentioning im910 on `owned`; a deleted one must not match.
	if status, _ := collabComment(t, e, "acme", owned, "flaky on **im910** since Tuesday", nil); status != 201 {
		t.Fatalf("comment: %d", status)
	}
	if status, gone := collabComment(t, e, "acme", other, "im910 secret note", nil); status != 201 {
		t.Fatalf("comment 2: %d", status)
	} else if status, _ := reqDo(e, http.MethodDelete,
		base+other+"/comments/"+gone["data"].(map[string]any)["id"].(string), nil); status != 204 {
		t.Fatalf("delete comment 2: %d", status)
	}

	ids := func(filter string) []string {
		t.Helper()
		status, body := reqGet(t, e, "/api/v1/projects/acme/testcases?filter="+url.QueryEscape(filter)+"&limit=50")
		if status != 200 {
			t.Fatalf("filter %q: %d %v", filter, status, body)
		}
		var out []string
		for _, r := range body["data"].([]any) {
			out = append(out, r.(map[string]any)["id"].(string))
		}
		return out
	}
	only := func(filter, want string) {
		t.Helper()
		got := ids(filter)
		if len(got) != 1 || got[0] != want {
			t.Fatalf("filter %q = %v, want [%s]", filter, got, want)
		}
	}

	only("owner==u-alice", owned)
	// The complement is honest set logic: `owned` (owner=alice) AND the
	// owner-less `other` both match "not owned by bob".
	if got := ids("owner!=u-bob"); len(got) != 2 {
		t.Fatalf("owner!=u-bob = %v, want both", got)
	}
	only("member==u-bob", other)
	only("watcher==u-bob", other)
	only("comment==im910", owned)      // deleted bodies never match
	only("comment==IM910", owned)      // case-insensitive
	only("comment=='flaky on'", owned) // quoted substring, not exact body
	only("comment!=im910", other)
	if got := ids("owner=in=(u-alice,u-bob)"); len(got) != 1 || got[0] != owned {
		t.Fatalf("owner=in= = %v", got)
	}
	if got := ids("member=in=(u-alice,u-bob)"); len(got) != 2 {
		t.Fatalf("member=in= = %v", got)
	}
	if got := ids("comment==100%_done"); len(got) != 0 {
		t.Fatalf("escaped wildcard matched nothing: %v", got)
	}

	// Honest refusals.
	if status, _ := reqGet(t, e, "/api/v1/projects/acme/testcases?filter=owner=gt=u-alice"); status != 400 {
		t.Fatalf("owner range op = %d, want 400", status)
	}
	if status, _ := reqGet(t, e, "/api/v1/projects/acme/testcases?filter=comment=in=(a,b)"); status != 400 {
		t.Fatalf("comment =in= = %d, want 400", status)
	}
	if status, _ := reqGet(t, e, "/api/v1/projects/acme/testcases?order=owner:asc"); status != 400 {
		t.Fatalf("order by owner = %d, want 400", status)
	}
}

// collabSeedAuthCase inserts one run+case row pair directly (the auth env
// has no batch-lane helpers; the shape mirrors itVisRun).
func collabSeedAuthCase(t *testing.T, e *authEnv, project, runID, name string) string {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'passed', 1000, 1000, 0, 1)`, runID, project, "ref-"+runID)
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1000)`,
		"case-"+runID, project, "sk-"+runID, "fn-"+name, name, runID)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'passed', ?, ?, 1000)`,
		"res-"+runID, runID, project, "case-"+runID, name, "fn-"+name)
	return "case-" + runID
}
