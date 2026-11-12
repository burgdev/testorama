// Detail v2 subject-surface integration battery (openspec
// add-defect-view-refactoring V2-B1..B3): confirm-into-target (the
// Signature tab's "Merge into this defect"), the suggestion occurrence
// feed (Q7), the subject activity feeds (Q8 "always show activity"),
// the suggestion root-cause twin, the anchor on the defect wire — each
// with the adversarial legs the S0 battery pinned: foreign-project ids
// (404, byte-identical to unknown), and the scope boundary (viewer
// reads vs triager writes).
package server_test

import (
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
)

// v2Trace builds an N-frame trace: `extra` frames first, then a shared
// tail — two results whose ENTRY windows differ but whose bottom-3
// (root-cause) windows coincide share a root-cause key.
func v2Trace(extra, shared string) string {
	return extra + "\n" + shared
}

const v2SharedTail = `at lib.Pool.acquire (pool.py:301)
at lib.net.Conn.connect (conn.py:77)
at lib.net.Conn._raiseRefused (conn.py:52)`

// v2OpenSugg finds the open fingerprint suggestion whose sample trace
// carries a marker (same-message near-misses mint their own rows — the
// sample message alone is not an identity).
func v2OpenSugg(t *testing.T, e *triageEnv, marker string) map[string]any {
	t.Helper()
	var found map[string]any
	eventually(t, "suggestion with trace marker "+marker, func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if strings.Contains(mstr(t, s, "sampleTrace"), marker) {
				found = s
				return true
			}
		}
		return false
	})
	return found
}

// --- V2-B1: confirm into an arbitrary defect -----------------------------------------

func TestDefectV2ConfirmIntoTarget(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// Two same-root-cause failures with different entry windows: two
	// separate suggestions (over-split beats over-merge), one shared
	// raise chain.
	if code, b := e.upload(t, failedResult("61000000-0000-0000-0000-00000000000a",
		"hist-v2a", "ShopTests.entryA", "SYNC A: entry differs",
		v2Trace("at tests.entryA (a.spec.ts:11)\nat fixtures.setup (fixtures.ts:2)", v2SharedTail))); code != 200 {
		t.Fatalf("upload A: %d %v", code, b)
	}
	if code, b := e.upload(t, failedResult("61000000-0000-0000-0000-00000000000b",
		"hist-v2b", "ShopTests.entryB", "SYNC B: entry differs",
		v2Trace("at tests.entryB (b.spec.ts:22)\nat fixtures.setup (fixtures.ts:2)", v2SharedTail))); code != 200 {
		t.Fatalf("upload B: %d %v", code, b)
	}
	sgA := v2OpenSugg(t, e, "tests.entryA")
	sgB := v2OpenSugg(t, e, "tests.entryB")

	// Confirm A the plain way: the defect is born (Known), and B's twin
	// must list it as a Merge-into-this-defect row.
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sgA, "id")+"/confirm",
		map[string]any{"category": "product"}, nil)
	if code != 200 {
		t.Fatalf("confirm A: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")

	code, tb := e.get(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sgB, "id"), nil)
	if code != 200 {
		t.Fatalf("suggestion detail: %d %v", code, tb)
	}
	twin := tb["rootCauseGroup"].(map[string]any)
	if mnum(t, twin, "defectTotal") != 1 {
		t.Fatalf("B's twin must list A's defect: %v", twin)
	}
	member := twin["defects"].([]any)[0].(map[string]any)
	if mstr(t, member, "id") != defectID || mstr(t, member, "state") != "known" {
		t.Fatalf("twin member = %v", member)
	}
	// The anchor rides the suggestion detail too (same shape as the
	// defect wire).
	if sa, ok := tb["signatureAnchor"].(map[string]any); !ok ||
		mstr(t, sa, "effectiveAnchor") != "top" || mstr(t, sa, "plane") != "default" {
		t.Fatalf("suggestion signatureAnchor = %v", tb["signatureAnchor"])
	}

	// The explicit target confirm: B merges INTO A's defect.
	code, mb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sgB, "id")+"/confirm",
		map[string]any{"targetDefectId": defectID, "note": "same raise chain"}, nil)
	if code != 200 {
		t.Fatalf("confirm into: %d %v", code, mb)
	}
	out := mb["data"].(map[string]any)
	if v, _ := out["attached"].(bool); !v || mstr(t, out, "defectId") != defectID {
		t.Fatalf("merge outcome = %v", out)
	}
	// The target gained B's result as an occurrence + B's case link, and
	// its fingerprint stayed unrewritten (entry A still first).
	code, db := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
	if code != 200 {
		t.Fatalf("defect detail: %d %v", code, db)
	}
	detail := db["data"].(map[string]any)
	occs := detail["occurrences"].([]any)
	if len(occs) != 2 {
		t.Fatalf("occurrences after merge = %d, want 2", len(occs))
	}
	sig := detail["defect"].(map[string]any)["signature"].(map[string]any)
	if tr := sig["trace"].([]any); len(tr) == 0 || !strings.Contains(tr[0].(string), "entrya") {
		t.Fatalf("fingerprint rewritten: %v", tr)
	}
	// The defect's group no longer lists B's (now confirmed) suggestion.
	if rcg, ok := detail["rootCauseGroup"].(map[string]any); ok {
		if n := mnum(t, rcg, "openSuggestions"); n != 0 {
			t.Fatalf("openSuggestions after merge = %v, want 0", n)
		}
	} else {
		t.Fatal("defect detail lacks rootCauseGroup")
	}

	// Adversarial: an invalid target refuses 409; a foreign-project
	// target answers the honest 404; a dismissed suggestion 409s.
	req409 := func(url string, body any) int {
		t.Helper()
		code, _ := e.post(t, url, body, nil)
		return code
	}
	if code, _ := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "invalid"}, nil); code != 200 {
		t.Fatalf("void defect: %d", code)
	}
	if code, b := e.upload(t, failedResult("61000000-0000-0000-0000-00000000000c",
		"hist-v2c", "ShopTests.entryA", "SYNC A: entry differs",
		v2Trace("at tests.entryA (a.spec.ts:11)\nat fixtures.setup (fixtures.ts:2)", v2SharedTail))); code != 200 {
		t.Fatalf("upload C: %d %v", code, b)
	}
	sgC := v2OpenSugg(t, e, "tests.entryA (a.spec.ts:11)")
	if c := req409("/api/v1/projects/proj/triage/queue/"+mstr(t, sgC, "id")+"/confirm",
		map[string]any{"targetDefectId": defectID}); c != 409 {
		t.Fatalf("invalid target: %d", c)
	}
	if c := req409("/api/v1/projects/proj/triage/queue/"+mstr(t, sgC, "id")+"/confirm",
		map[string]any{"targetDefectId": "defect-does-not-exist"}); c != 404 {
		t.Fatalf("unknown target: %d", c)
	}
	// Foreign-project byte-identity: the same suggestion id under another
	// project answers exactly like an unknown id.
	p1, b1 := e.get(t, "/api/v1/projects/other/triage/queue/"+mstr(t, sgC, "id"), nil)
	p2, b2 := e.get(t, "/api/v1/projects/other/triage/queue/sg-does-not-exist", nil)
	if p1 != 404 || p2 != 404 || mstr(t, b1, "error") != mstr(t, b2, "error") {
		t.Fatalf("foreign-id law: %d/%d %v %v", p1, p2, b1, b2)
	}
	if c := req409("/api/v1/projects/proj/triage/queue/"+mstr(t, sgC, "id")+"/dismiss", nil); c != 204 {
		t.Fatalf("dismiss C: %d", c)
	}
	if c := req409("/api/v1/projects/proj/triage/queue/"+mstr(t, sgC, "id")+"/confirm",
		map[string]any{"targetDefectId": defectID}); c != 409 {
		t.Fatalf("resolved suggestion: %d", c)
	}
}

func mapify(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("not an object: %v", v)
	}
	return m
}

// --- V2-B2: the suggestion occurrence feed ---------------------------------------------

func TestDefectV2SuggestionOccurrences(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	msg := "SYNC_ERROR: replication lag"
	trace := "at tests.Sync.testEleven (test_sync.py:41)\nat fixtures.Client (fixtures.py:88)\nat lib.Client.open (client.py:12)"
	near := "at tests.Sync.testOther (test_other.py:1)\nat fixtures.Client (fixtures.py:88)\nat lib.Client.open (client.py:12)"

	// Same shape across TWO cases (case_scoped off by default) + a
	// same-message near-miss whose trace differs.
	for i, tc := range []struct{ uuid, hist, name, trace string }{
		{"62000000-0000-0000-0000-000000000001", "hist-s1", "SyncTests.one", trace},
		{"62000000-0000-0000-0000-000000000002", "hist-s2", "SyncTests.two", trace},
		{"62000000-0000-0000-0000-000000000003", "hist-s3", "SyncTests.near", near},
	} {
		if code, b := e.upload(t, failedResult(tc.uuid, tc.hist, tc.name, msg, tc.trace)); code != 200 {
			t.Fatalf("upload %d: %d %v", i, code, b)
		}
	}
	sg := v2OpenSugg(t, e, "testEleven")
	id := mstr(t, sg, "id")

	code, ob := e.get(t, "/api/v1/projects/proj/triage/queue/"+id+"/occurrences?limit=1", nil)
	if code != 200 {
		t.Fatalf("occurrences: %d %v", code, ob)
	}
	page := ob["page"].(map[string]any)
	if mnum(t, page, "total") != 2 {
		t.Fatalf("total = %v, want 2 (the near-miss is another suggestion)", page["total"])
	}
	rows := ob["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("limit=1 must page: %d rows", len(rows))
	}
	next := mstr(t, ob["links"].(map[string]any), "next")
	if !strings.Contains(next, "cursor=") {
		t.Fatalf("links.next = %q", next)
	}
	// Walk page 2 via the served link: the last row, no further cursor.
	code, p2b := e.get(t, next, nil)
	if code != 200 {
		t.Fatalf("page 2: %d %v", code, p2b)
	}
	if rows2 := p2b["data"].([]any); len(rows2) != 1 {
		t.Fatalf("page 2 rows = %d", len(rows2))
	}
	if nx := mstr(t, p2b["links"].(map[string]any), "next"); nx != "" {
		t.Fatalf("final page advertised next: %q", nx)
	}
	// Both rows carry the run/case fields the grouped UI needs; the
	// near-miss never appears (page 2 rides the served link).
	seen := map[string]bool{}
	for _, rv := range rows {
		r := mapify(t, rv)
		seen[mstr(t, r, "caseId")] = true
		if mstr(t, r, "testrunId") == "" || mstr(t, r, "messageFirstLine") != msg {
			t.Fatalf("row context missing: %v", r)
		}
		if v, _ := r["bodyDiffers"].(bool); v {
			t.Fatal("bodyDiffers must stay false on the suggestion feed")
		}
	}
	for _, rv := range p2b["data"].([]any) {
		seen[mstr(t, mapify(t, rv), "caseId")] = true
	}
	if len(seen) != 2 {
		t.Fatalf("feed must span both cases, saw %v", seen)
	}
	// Bad order and a stale cursor refuse honestly.
	if code, _ := e.get(t, "/api/v1/projects/proj/triage/queue/"+id+"/occurrences?order=sideways", nil); code != 400 {
		t.Fatal("bad order must 400")
	}
	if code, _ := e.get(t, "/api/v1/projects/proj/triage/queue/"+id+"/occurrences?cursor=garbage", nil); code != 400 {
		t.Fatal("garbage cursor must 400")
	}
}

// --- V2-B3: the subject activity feeds ---------------------------------------------------

func TestDefectV2SubjectActivity(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// A suggestion: created (synthesized) → confirmed (keyed row).
	if code, b := e.upload(t, failedResult("63000000-0000-0000-0000-000000000001",
		"hist-act1", "Activity.one", "ACT one", "at one.A (a.py:1)\nat one.B (b.py:2)")); code != 200 {
		t.Fatalf("upload: %d %v", code, b)
	}
	sg := v2OpenSugg(t, e, "one.A")
	sid := mstr(t, sg, "id")

	code, ab := e.get(t, "/api/v1/projects/proj/triage/queue/"+sid+"/activity", nil)
	if code != 200 {
		t.Fatalf("suggestion activity: %d %v", code, ab)
	}
	if mnum(t, ab["page"].(map[string]any), "total") != 1 || len(ab["data"].([]any)) != 1 {
		t.Fatalf("fresh suggestion feed = %v", ab)
	}
	opened := mapify(t, ab["data"].([]any)[0])
	if mstr(t, opened, "actor") != "system" || !strings.Contains(mstr(t, opened, "note"), "no defect matched") {
		t.Fatalf("mint event = %v", opened)
	}

	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+sid+"/confirm",
		map[string]any{"note": "triaged by hand"}, nil)
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")
	code, ab = e.get(t, "/api/v1/projects/proj/triage/queue/"+sid+"/activity", nil)
	if code != 200 || mnum(t, ab["page"].(map[string]any), "total") != 2 {
		t.Fatalf("post-confirm feed = %v", ab)
	}
	confRow := mapify(t, ab["data"].([]any)[0])
	if mstr(t, confRow, "note") != "triaged by hand" {
		t.Fatalf("keyed row = %v", confRow)
	}
	// The SAME event shows on the defect's feed (one row, two subjects).
	code, df := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/activity", nil)
	if code != 200 {
		t.Fatalf("defect activity: %d %v", code, df)
	}
	found := false
	for _, rv := range df["data"].([]any) {
		if strings.Contains(mstr(t, mapify(t, rv), "note"), "triaged by hand") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the confirm row never reached the defect feed: %v", df["data"])
	}

	// A mute: created while it lives, 404 once lifted.
	code, mcb := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": mstr(t, sg, "caseId"), "reason": "noisy neighbour"}, nil)
	if code != 201 {
		t.Fatalf("mute: %d %v", code, mcb)
	}
	muteID := mstr(t, mapify(t, mcb["data"].([]any)[0]), "id")
	code, mb := e.get(t, "/api/v1/projects/proj/mutes/"+muteID+"/activity", nil)
	if code != 200 || mnum(t, mb["page"].(map[string]any), "total") != 1 {
		t.Fatalf("mute activity = %v", mb)
	}
	mrow := mapify(t, mb["data"].([]any)[0])
	if !strings.Contains(mstr(t, mrow, "note"), "noisy neighbour") {
		t.Fatalf("mute row = %v", mrow)
	}
	if code, _ := e.del(t, "/api/v1/projects/proj/mutes/"+muteID); code != 204 {
		t.Fatal("lift mute")
	}
	if code, _ := e.get(t, "/api/v1/projects/proj/mutes/"+muteID+"/activity", nil); code != 404 {
		t.Fatal("lifted mute must 404")
	}
}

// --- the anchor on the defect wire + scope boundaries ------------------------------------

func TestDefectV2AnchorAndAuthScopes(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, func(c *config.Config) {
		c.AuthMode = config.AuthKeys
		c.AdminToken = adminToken
		c.KeyPepper = "v2-pepper"
		c.RateReadPerMin = 0
	}, nil)
	adminHdr := map[string]string{"Authorization": "Bearer " + adminToken}
	mkKey := func(role string) map[string]string {
		code, kb := e.post(t, "/api/v1/admin/keys",
			map[string]any{"name": role, "projects": []string{"proj"}, "role": role}, adminHdr)
		if code != 201 {
			t.Fatalf("create %s key: %d %v", role, code, kb)
		}
		return map[string]string{"Authorization": "Bearer " + mstr(t, kb, "token")}
	}
	viewer, triager := mkKey("viewer"), mkKey("triager")

	if code, ub := e.uploadResult(t, failedResult("64000000-0000-0000-0000-000000000001",
		"hist-v2auth", "Auth.v2", "AUTH anchor", "at auth.A (a.py:1)\nat auth.B (b.py:2)"), adminHdr); code != 200 {
		t.Fatalf("seed: %d %v", code, ub)
	}
	var sg map[string]any
	eventually(t, "suggestion", func() bool {
		rows := e.queueSuggestionsAdmin(t)
		if len(rows) == 0 {
			return false
		}
		sg = rows[0]
		return true
	})
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sg, "id")+"/confirm",
		map[string]any{}, adminHdr)
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")

	// The anchor rides the defect detail (default posture: top/default).
	code, db := e.get(t, "/api/v1/projects/proj/defects/"+defectID, adminHdr)
	if code != 200 {
		t.Fatalf("detail: %d %v", code, db)
	}
	if sa, ok := db["data"].(map[string]any)["signatureAnchor"].(map[string]any); !ok ||
		mstr(t, sa, "anchor") != "top" || mstr(t, sa, "effectiveAnchor") != "top" || mstr(t, sa, "plane") != "default" {
		t.Fatalf("defect signatureAnchor = %v", db["data"].(map[string]any)["signatureAnchor"])
	}

	// Viewer (read:*) reaches every new subject GET; the writes stay
	// triager-plane.
	for _, path := range []string{
		"/api/v1/projects/proj/triage/queue/" + mstr(t, sg, "id"),
		"/api/v1/projects/proj/triage/queue/" + mstr(t, sg, "id") + "/occurrences",
		"/api/v1/projects/proj/triage/queue/" + mstr(t, sg, "id") + "/activity",
	} {
		if code, rb := e.get(t, path, viewer); code != 200 {
			t.Fatalf("viewer read %s: %d %v", path, code, rb)
		}
	}
	// A second suggestion for the write probes.
	if code, ub := e.uploadResult(t, failedResult("64000000-0000-0000-0000-000000000002",
		"hist-v2auth2", "Auth.v2b", "AUTH anchor two", "at auth.C (c.py:1)\nat auth.D (d.py:2)"), adminHdr); code != 200 {
		t.Fatalf("seed 2: %d %v", code, ub)
	}
	var sg2 map[string]any
	eventually(t, "suggestion 2", func() bool {
		for _, s := range e.queueSuggestionsAdmin(t) {
			if strings.Contains(mstr(t, s, "sampleMessage"), "anchor two") {
				sg2 = s
			}
		}
		return sg2 != nil
	})
	sg2Path := "/api/v1/projects/proj/triage/queue/" + mstr(t, sg2, "id") + "/confirm"
	if code, vb := e.post(t, sg2Path, map[string]any{"targetDefectId": defectID}, viewer); code != 403 {
		t.Fatalf("viewer confirm-into: %d %v", code, vb)
	}
	if code, tb := e.post(t, sg2Path, map[string]any{"targetDefectId": defectID}, triager); code != 200 {
		t.Fatalf("triager confirm-into: %d %v", code, tb)
	}
	// The mutes activity read rides mutes:read (viewer via read:*).
	code, ml := e.get(t, "/api/v1/projects/proj/mutes?limit=1", viewer)
	if code != 200 || len(ml["data"].([]any)) == 0 {
		t.Fatalf("mutes list (viewer): %d %v", code, ml)
	}
	muteID := mstr(t, mapify(t, ml["data"].([]any)[0]), "id")
	if code, ma := e.get(t, "/api/v1/projects/proj/mutes/"+muteID+"/activity", viewer); code != 200 {
		t.Fatalf("viewer mute activity: %d %v", code, ma)
	}
}
