// it_result_defects_test.go — the manual secondary verbs' ROUTE pin
// (add-custom-patterns §7, found by the UI lane's live smoke): the
// result-defects handlers read PathValue("result") — the landed code
// read PathValue("id") against the {result} placeholder, so every
// verb 404'd on any real id (the foreign-id matrix only probes
// unknown ids, where the empty placeholder's 404 and the honest 404
// are indistinguishable). This pins the happy path over HTTP: the
// upload's result id attaches a defect by hand, the list answers the
// evidence row, the detach removes it.
package server_test

import (
	"testing"
	"time"
)

func TestResultDefectsRoutes(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// one failing result: the attach verb's subject
	upCode, up := e.upload(t, failedResult("res-defects-1", "hist-rd-1", "shop.checkout", "boom card form", "at Shop.checkout (shop.spec.ts:9)"))
	if upCode != 200 {
		t.Fatalf("upload = %d: %v", upCode, up)
	}
	if s, _ := up["testrunId"].(string); s == "" {
		t.Fatalf("upload carried no testrunId: %v", up)
	}
	runID := up["testrunId"].(string)
	code, list := e.get(t, "/api/v1/projects/proj/testruns/"+runID+"/results?limit=1", nil)
	if code != 200 {
		t.Fatalf("results list = %d", code)
	}
	rows, _ := list["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("results list rows = %d, want 1", len(rows))
	}
	rid, _ := rows[0].(map[string]any)["id"].(string)
	if rid == "" {
		t.Fatalf("no result id on the row: %v", rows[0])
	}

	// the failure's suggestion opens on the async consumer (~40ms);
	// the backfill below replays from the queue's world, so wait for
	// the failure to settle first (deterministic, not a sleep)
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, q := e.get(t, "/api/v1/projects/proj/triage/queue?state=open&limit=5", nil)
		if qrows, _ := q["data"].([]any); len(qrows) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the uploaded failure never opened a suggestion")
		}
		time.Sleep(40 * time.Millisecond)
	}

	// a standalone custom pattern matching the failure: its pattern-born
	// defect becomes the primary once the backfill below replays the
	// failure through it (a standalone create attaches nothing itself)
	code, pat := e.post(t, "/api/v1/projects/proj/custom-patterns",
		map[string]any{"messageRe": "boom card form", "traceRe": ""}, nil)
	if code != 201 {
		t.Fatalf("custom pattern create = %d: %v", code, pat)
	}
	// a SECOND standalone pattern: its pattern-born defect is the
	// manual secondary's target
	code, _ = e.post(t, "/api/v1/projects/proj/custom-patterns",
		map[string]any{"messageRe": "unrelated flake shape", "traceRe": ""}, nil)
	if code != 201 {
		t.Fatalf("second custom pattern create = %d", code)
	}
	code, dl := e.get(t, "/api/v1/projects/proj/defects?state=all&limit=5", nil)
	if code != 200 {
		t.Fatalf("defects list = %d", code)
	}
	drows, _ := dl["data"].([]any)
	if len(drows) != 2 {
		t.Fatalf("defects rows = %d, want the two pattern-born defects", len(drows))
	}
	// the primary: pattern #1's optional BACKFILL replays the failure
	// through the pattern (the no-backfill default's escape hatch — a
	// standalone create attaches nothing on its own), writing the match
	// link; poll the job to done
	code, _ = e.post(t, "/api/v1/projects/proj/custom-patterns/"+
		pat["data"].(map[string]any)["id"].(string)+"/backfill", map[string]any{}, nil)
	if code != 202 {
		t.Fatalf("backfill start = %d", code)
	}
	var links map[string]any
	var lrows []any
	deadline = time.Now().Add(10 * time.Second)
	for {
		_, links = e.get(t, "/api/v1/projects/proj/results/"+rid+"/defects", nil)
		lrows, _ = links["data"].([]any)
		if len(lrows) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the pattern backfill never wrote the match link")
		}
		time.Sleep(40 * time.Millisecond)
	}
	primary, _ := lrows[0].(map[string]any)["defectId"].(string)
	if k, _ := lrows[0].(map[string]any)["kind"].(string); k != "match" || primary == "" {
		t.Fatalf("the first row is the match primary: %v", lrows[0])
	}
	var dfc string
	for _, d := range drows {
		if id, _ := d.(map[string]any)["id"].(string); id != primary {
			dfc = id
		}
	}
	if dfc == "" {
		t.Fatalf("no secondary defect found: primary %q among %d defects", primary, len(drows))
	}

	// THE ROUTE PIN: the real result id routes (the {result} placeholder
	// reaches the service; the pre-fix empty id 404'd here)
	code, link := e.post(t, "/api/v1/projects/proj/results/"+rid+"/defects",
		map[string]any{"defectId": dfc}, nil)
	if code != 201 {
		t.Fatalf("attach = %d: %v", code, link)
	}
	if k, _ := link["data"].(map[string]any)["kind"].(string); k != "manual" {
		t.Fatalf("attach kind = %v, want manual", link)
	}

	code, links = e.get(t, "/api/v1/projects/proj/results/"+rid+"/defects", nil)
	if code != 200 {
		t.Fatalf("list = %d: %v", code, links)
	}
	if n := len(links["data"].([]any)); n != 2 {
		t.Fatalf("list rows = %d, want the primary + the manual secondary", n)
	}

	// THE LAW: the match row is automation's — the manual verb refuses
	// with the 409 that names the move path
	if code, _ = e.del(t, "/api/v1/projects/proj/results/"+rid+"/defects/"+primary); code != 409 {
		t.Fatalf("detach the primary = %d, want the honest 409", code)
	}

	code, _ = e.del(t, "/api/v1/projects/proj/results/"+rid+"/defects/"+dfc)
	if code != 204 {
		t.Fatalf("detach = %d, want 204", code)
	}
	_, links = e.get(t, "/api/v1/projects/proj/results/"+rid+"/defects", nil)
	if n := len(links["data"].([]any)); n != 1 {
		t.Fatalf("post-detach rows = %d, want the primary alone", n)
	}
}
