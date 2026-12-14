package server_test

// The defects list's RSQL filter dimension (openspec
// fix-defects-surfaces, task 1): GET /defects?filter= speaks the defect
// field registry — status / category / testcase / testrun. The owner's
// shape is the TESTRUN dimension: defects?filter=testrun==<ref> lists
// only defects with occurrences in that run (the occurrences → testrun
// join, answered server-side; the registry filter and the run page's
// Defects tab both ride it).
//
// Adversarial legs keep the registry's laws: unknown fields 400 (never
// a silent empty), closed vocabularies 400 on junk values, =in= lists
// compose, and the composed filter ANDs with the legacy params.

import (
	"net/url"
	"testing"
)

// seedDefectRun uploads ONE failing result (its own testrun via the
// unique ref), confirms the minted suggestion, and answers
// (defectID, runID, caseID) — the three ids the filter dimensions
// address.
func seedDefectRun(t *testing.T, e *triageEnv, uuid, historyID, fullName, message, trace string) (string, string, string) {
	t.Helper()
	if code, ub := e.upload(t, failedResult(uuid, historyID, fullName, message, trace)); code != 200 {
		t.Fatalf("seed upload %s: %d %v", fullName, code, ub)
	} else {
		_ = ub // the run id is read back below (one source of truth)
	}
	var sugg map[string]any
	eventually(t, "open suggestion "+fullName, func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if mstr(t, s, "sampleMessage") == message {
				sugg = s
			}
		}
		return sugg != nil
	})
	code, body := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sugg, "id")+"/confirm",
		map[string]any{"note": "filter seed"}, nil)
	if code != 200 {
		t.Fatalf("seed confirm %s: %d %v", fullName, code, body)
	}
	defectID := mstr(t, body["data"].(map[string]any), "defectId")
	eventually(t, "defect "+defectID+" carries its occurrence", func() bool {
		return e.s0OccCount(t, defectID) == 1
	})
	// fingerprint suggestions aggregate across runs and carry no run
	// of their own: this seed uploads exactly one result, so the
	// occurrence's run IS the run (read back from the confirmed
	// occurrence)
	var runID string
	if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
		`SELECT o.testrun_id FROM defect_occurrences o WHERE o.defect_id = ? LIMIT 1`), defectID).Scan(&runID); err != nil {
		t.Fatalf("run of defect %s: %v", defectID, err)
	}
	var caseID string
	if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
		`SELECT case_id FROM test_results WHERE testrun_id = ? ORDER BY seq LIMIT 1`), runID).Scan(&caseID); err != nil {
		t.Fatalf("case of run %s: %v", runID, err)
	}
	return defectID, runID, caseID
}

// defectIDsOf reads the list envelope's defect ids in order.
func defectIDsOf(t *testing.T, body map[string]any) []string {
	t.Helper()
	out := []string{}
	for _, r := range body["data"].([]any) {
		out = append(out, mstr(t, r.(map[string]any), "id"))
	}
	return out
}

func hasOnly(t *testing.T, ids []string, want ...string) {
	t.Helper()
	if len(ids) != len(want) {
		t.Fatalf("want exactly %v, got %v", want, ids)
	}
	set := map[string]bool{}
	for _, id := range ids {
		set[id] = true
	}
	for _, w := range want {
		if !set[w] {
			t.Fatalf("want exactly %v, got %v", want, ids)
		}
	}
}

func TestDefectsListFilterTestrun(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// Two defects, each born in its OWN run (different cases, different
	// failure shapes so the fingerprints never merge).
	d1, run1, _ := seedDefectRun(t, e, "72000000-0000-0000-0000-000000000001", "hist-flt-a",
		"FilterTests.checkout card", msgDeclined, traceDeclined(41))
	d2, run2, _ := seedDefectRun(t, e, "72000000-0000-0000-0000-000000000002", "hist-flt-b",
		"FilterTests.pay timeout", msgTimeout, traceDeclined(42))

	// baseline: both defects list
	code, body := e.get(t, "/api/v1/projects/proj/defects?limit=50", nil)
	if code != 200 {
		t.Fatalf("baseline list: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d1, d2)

	// THE owner shape: only defects from one test run
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=testrun=="+run1, nil)
	if code != 200 {
		t.Fatalf("filter testrun==run1: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d1)
	if int64(mnum(t, body["page"].(map[string]any), "total")) != 1 {
		t.Fatalf("total under testrun filter: %v", body["page"])
	}

	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=testrun=="+run2, nil)
	if code != 200 {
		t.Fatalf("filter testrun==run2: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d2)

	// a run with no occurrences answers the honest empty list
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=testrun==trn_doesnotexist", nil)
	if code != 200 {
		t.Fatalf("filter testrun==unknown: %d %v", code, body)
	}
	if ids := defectIDsOf(t, body); len(ids) != 0 {
		t.Fatalf("unknown run must answer empty, got %v", ids)
	}
	if int64(mnum(t, body["page"].(map[string]any), "total")) != 0 {
		t.Fatalf("unknown run total: %v", body["page"])
	}
}

func TestDefectsListFilterDimensions(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	d1, _, case1 := seedDefectRun(t, e, "72000000-0000-0000-0000-000000000011", "hist-flt-c",
		"FilterTests.checkout card", msgDeclined, traceDeclined(43))
	d2, run2, _ := seedDefectRun(t, e, "72000000-0000-0000-0000-000000000012", "hist-flt-d",
		"FilterTests.pay timeout", msgTimeout, traceDeclined(44))

	// status: the closed vocabulary of the five defect states (a
	// confirmed suggestion's defect lands in known)
	code, body := e.get(t, "/api/v1/projects/proj/defects?filter=status==known", nil)
	if code != 200 {
		t.Fatalf("filter status==known: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d1, d2)
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=status=in=(new,known)", nil)
	if code != 200 {
		t.Fatalf("filter status=in=(new,known): %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d1, d2)
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=status==new", nil)
	if code != 200 {
		t.Fatalf("filter status==new: %d %v", code, body)
	}
	if ids := defectIDsOf(t, body); len(ids) != 0 {
		t.Fatalf("status==new over two known defects must answer empty, got %v", ids)
	}
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=status==exploded", nil)
	if code != 400 {
		t.Fatalf("status==exploded must 400, got %d %v", code, body)
	}

	// category: the four-way vocabulary (both seeds default to product)
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=category==product", nil)
	if code != 200 {
		t.Fatalf("filter category==product: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d1, d2)
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=category==nope", nil)
	if code != 400 {
		t.Fatalf("category==nope must 400, got %d %v", code, body)
	}

	// testcase: the defect's case universe (linked or occurring)
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=testcase=="+case1, nil)
	if code != 200 {
		t.Fatalf("filter testcase==case1: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d1)
	// a linked-only defect still matches: link d2 to case1 by hand
	if code, body := e.post(t, "/api/v1/projects/proj/defects/"+d2+"/links",
		map[string]any{"caseId": case1}, nil); code != 200 {
		t.Fatalf("link d2 to case1: %d %v", code, body)
	}
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=testcase=="+case1, nil)
	if code != 200 {
		t.Fatalf("filter testcase==case1 after link: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d1, d2)

	// the unknown-field law (the registry is closed): 400, never a
	// silent empty list
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=flavor==salty", nil)
	if code != 400 {
		t.Fatalf("unknown field must 400, got %d %v", code, body)
	}

	// composition: AND semantics across dimensions + the legacy params.
	// The third upload repeats d2's shape in a THIRD run: no new defect —
	// the failure attaches to d2 (occurrences in run2 AND run3), the
	// honest multi-run shape the testrun dimension must cut through.
	code, ub := e.upload(t, failedResult("72000000-0000-0000-0000-000000000013", "hist-flt-d",
		"FilterTests.pay timeout", msgTimeout, traceDeclined(45)))
	if code != 200 {
		t.Fatalf("third upload: %d %v", code, ub)
	}
	run3 := mstr(t, ub, "testrunId")
	e.s0WaitOcc(t, d2, 2)
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter="+url.QueryEscape("testrun=="+run3+";category==product"), nil)
	if code != 200 {
		t.Fatalf("composed filter: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d2)
	// the same defect still answers for its FIRST run: one defect, two
	// runs, each filter picks its own slice
	code, body = e.get(t, "/api/v1/projects/proj/defects?filter=testrun=="+run2, nil)
	if code != 200 {
		t.Fatalf("filter testrun==run2: %d %v", code, body)
	}
	hasOnly(t, defectIDsOf(t, body), d2)
}
