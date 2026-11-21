// Threads on case comments (openspec fix-case-view task 2): the
// GitLab-style one-level threading wire — parent_id on create, the
// validation ladder (no reply-to-reply, same case only, deleted parents
// keep their replies under the placeholder), and the LIST shape (the
// page walks ROOTS chronologically; every reply of a paged root rides
// with it, ordered asc under its parent; the envelope's page carries
// the root total for the "load earlier" walk).
package server_test

import (
	"net/http"
	"testing"
)

// threadRoot posts a root comment; threadReply posts a reply to parent.
func threadReply(t *testing.T, e *env, project, caseID, parent, body string) (int, map[string]any) {
	t.Helper()
	return reqDo(e, http.MethodPost, "/api/v1/projects/"+project+"/testcases/"+caseID+"/comments",
		map[string]any{"body": body, "parentId": parent})
}

func TestCaseCommentThreadsIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	caseID := collabSeedCase(t, e, "acme", "r1", "Threads test")
	other := collabSeedCase(t, e, "acme", "r2", "Other case")

	// a root + a reply
	status, root := collabComment(t, e, "acme", caseID, "the root note", nil)
	if status != 201 {
		t.Fatalf("root create: %d %v", status, root)
	}
	rootID := root["data"].(map[string]any)["id"].(string)

	status, reply := threadReply(t, e, "acme", caseID, rootID, "the reply")
	if status != 201 {
		t.Fatalf("reply create: %d %v", status, reply)
	}
	ritem := reply["data"].(map[string]any)
	if ritem["parentId"] != rootID {
		t.Fatalf("reply wire: parentId %v", ritem["parentId"])
	}

	// no reply-to-reply: the reply's own parent is refused
	status, _ = threadReply(t, e, "acme", caseID, ritem["id"].(string), "nested")
	if status != 400 && status != 409 {
		t.Fatalf("reply-to-reply accepted: %d", status)
	}

	// same case only: a parent from another case is the same 404 as a
	// missing one (the write path is not an existence oracle)
	status, _ = threadReply(t, e, "acme", other, rootID, "cross-case")
	if status != 404 {
		t.Fatalf("cross-case parent accepted: %d", status)
	}
	// a missing parent is a 404 too
	status, _ = threadReply(t, e, "acme", caseID, "nope", "ghost")
	if status != 404 {
		t.Fatalf("missing parent accepted: %d", status)
	}

	// the list shape: roots walk chronologically, replies ride with
	// their root, ordered asc; the envelope carries the root total
	_, second := collabComment(t, e, "acme", caseID, "second root", nil)
	secondID := second["data"].(map[string]any)["id"].(string)
	status, list := reqGet(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/comments?order=desc&limit=1")
	if status != 200 {
		t.Fatalf("list: %d %v", status, list)
	}
	rows := list["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("the limit pages ROOTS: %d rows %v", len(rows), rows)
	}
	newest := rows[0].(map[string]any)
	if newest["id"] != secondID || newest["parentId"] != nil {
		t.Fatalf("newest root first: %v", newest)
	}
	// the older root's page carries the root AND its reply together
	status, listR := reqGet(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/comments?order=desc&limit=1&offset=1")
	if status != 200 {
		t.Fatalf("older root page: %d", status)
	}
	rowsR := listR["data"].([]any)
	if len(rowsR) != 2 {
		t.Fatalf("the root rides with its reply: %d rows", len(rowsR))
	}
	replyRow := rowsR[1].(map[string]any)
	if replyRow["parentId"] != rootID {
		t.Fatalf("reply rides under its root: %v", replyRow)
	}
	page := listR["page"].(map[string]any)
	if page["total"].(float64) != 3 {
		t.Fatalf("total counts every comment: %v", page)
	}
	if page["roots"].(float64) != 2 {
		t.Fatalf("roots counts only root comments: %v", page)
	}

	// deleted parent keeps its replies under the placeholder
	status, _ = reqDo(e, http.MethodDelete, "/api/v1/projects/acme/testcases/"+caseID+"/comments/"+rootID, nil)
	if status != 204 {
		t.Fatalf("delete root: %d", status)
	}
	// a reply to a deleted parent is allowed (the placeholder holds it)
	status, late := threadReply(t, e, "acme", caseID, rootID, "late reply")
	if status != 201 {
		t.Fatalf("reply to deleted parent refused: %d %v", status, late)
	}
	status, list2 := reqGet(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/comments?order=desc&limit=1")
	if status != 200 {
		t.Fatalf("list after delete: %d", status)
	}
	rows2 := list2["data"].([]any)
	// newest root = second root; its page carries only itself (1 row)
	if len(rows2) != 1 {
		t.Fatalf("second root page: %d rows", len(rows2))
	}
	// walk to the OLDER root page (the deleted one) and see placeholder + replies
	status, list3 := reqGet(t, e, "/api/v1/projects/acme/testcases/"+caseID+"/comments?order=desc&limit=1&offset=1")
	if status != 200 {
		t.Fatalf("older page: %d", status)
	}
	rows3 := list3["data"].([]any)
	if len(rows3) != 3 {
		t.Fatalf("deleted root page carries placeholder + both replies: %d rows %v", len(rows3), rows3)
	}
	first := rows3[0].(map[string]any)
	if first["id"] != rootID || first["deleted"] != true {
		t.Fatalf("deleted root placeholder leads: %v", first)
	}
	for _, r := range rows3[1:] {
		if r.(map[string]any)["parentId"] != rootID {
			t.Fatalf("replies stay under the deleted root: %v", r)
		}
	}
}
