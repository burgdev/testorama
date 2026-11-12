// No-results verdict IT (openspec fix-honest-verdicts, audit C1 + M6):
// a finished run that uploaded NOTHING must present `no-results` on
// every wire surface — finish response, run detail, run list, report
// status JSON, the RSQL verdict filter and order — never `passed`
// (a CI job that uploaded nothing must not read green). Also pins the
// new/known derivation the audit doubted (M6): a repeated failure
// becomes known once a confirmed defect matches the case — the
// derivation is per-RUN at finish from the defect state of that
// moment, NOT per-run-isolated across runs.
package server_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// nrCase builds one allure2 result for case id with a status.
func nrCase(caseID, status string, start int64) map[string][]byte {
	return map[string][]byte{caseID + "-result.json": []byte(fmt.Sprintf(
		`{"historyId":%q,"name":%q,"fullName":"Suite.%s","status":%q,"start":%d,"stop":%d}`,
		caseID, caseID, caseID, status, start, start+500))}
}

// TestVerdictNoResultsWire: the empty finished run presents no-results
// everywhere; a live empty run still presents "" (verdict omitted); a
// skipped-only finished run (total > 0) stays passed; the RSQL filter
// and severity order know the new value.
func TestVerdictNoResultsWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		c.SSEPollInterval = 30 * time.Millisecond
		c.HeartbeatTimeout = 10 * time.Second // no race with the finisher
	})

	// The empty finished run: create via the testruns endpoint (an
	// upload batch with zero files is rejected as empty — creation is
	// its own resource), then explicit finish, ZERO results (exactly
	// what the demo watcher race produced — audit C1).
	create := func(ref string) string {
		code, _, body := postJSON(t, e, "/api/v1/projects/acme/testruns",
			map[string]any{"external_ref": ref})
		if code != 201 && code != 200 {
			t.Fatalf("create %s: %d %v", ref, code, body)
		}
		data := body
		id, _ := data["id"].(string)
		if id == "" {
			t.Fatalf("create %s: no id in %v", ref, body)
		}
		return id
	}
	emptyID := create("nr#empty")
	fin := finishViaAPI(t, e, "acme", emptyID)

	// Finish response view: the presented verdict is no-results.
	if v, _ := fin["verdict"].(string); v != "no-results" {
		t.Fatalf("finish response verdict = %q, want no-results", v)
	}
	if c, _ := fin["counters"].(map[string]any); c == nil || int(c["total"].(float64)) != 0 {
		t.Fatalf("finish response counters = %v, want total=0", fin["counters"])
	}

	// Run detail (the ingest service's TestRunView).
	_, _, d := getJSON(t, e, "/api/v1/projects/acme/testruns/"+emptyID)
	data := listData(t, d)
	if data["verdict"] != "no-results" {
		t.Fatalf("detail verdict = %v, want no-results", data["verdict"])
	}

	// Run list row (the query service's TestRunItem). The ref carries
	// '#' — the filter value MUST be query-escaped or everything after
	// it reads as the URL fragment (0 rows).
	listRow := func(ref string) map[string]any {
		st, _, b := getJSON(t, e, "/api/v1/projects/acme/testruns?filter="+
			url.QueryEscape("external_ref=="+ref))
		if st != 200 {
			t.Fatalf("list %s: %d", ref, st)
		}
		items, _ := b["data"].([]any)
		if len(items) != 1 {
			t.Fatalf("list %s: %d rows", ref, len(items))
		}
		m, _ := items[0].(map[string]any)
		return m
	}
	if row := listRow("nr#empty"); row["verdict"] != "no-results" {
		t.Fatalf("list row verdict = %v, want no-results", row["verdict"])
	}

	// Report status JSON (the reports store's TestRunMeta).
	_, _, rb := getJSON(t, e, "/api/v1/projects/acme/testruns/"+emptyID+"/report")
	if rdata := listData(t, rb); rdata["verdict"] != "no-results" {
		t.Fatalf("report status verdict = %v, want no-results", rdata["verdict"])
	}

	// RSQL: verdict==no-results matches the empty run; verdict==passed
	// does not (the old lie).
	filtered := func(filter string) int {
		st, _, b := getJSON(t, e, "/api/v1/projects/acme/testruns?filter="+url.QueryEscape(filter))
		if st != 200 {
			t.Fatalf("list %q: %d %v", filter, st, b)
		}
		items, _ := b["data"].([]any)
		return len(items)
	}
	if n := filtered("verdict==no-results"); n != 1 {
		t.Errorf("verdict==no-results matched %d runs, want 1", n)
	}
	if n := filtered("verdict==passed"); n != 0 {
		t.Errorf("verdict==passed matched %d runs, want 0 (the empty run is not a pass)", n)
	}

	// Contrast: a LIVE empty run presents no verdict at all (nothing
	// derived yet — the field omits), and a skipped-only finished run
	// (total > 0) still presents passed.
	liveID := create("nr#live")
	_ = liveID
	if row := listRow("nr#live"); row["verdict"] != nil {
		t.Errorf("live empty run carries verdict %v, want omitted", row["verdict"])
	}
	skippedID := create("nr#skipped")
	uploadFiles(t, e, "/api/v1/projects/acme/testruns/"+skippedID+"/results",
		nrCase("case-skip", "skipped", 1000), nil)
	finishViaAPI(t, e, "acme", skippedID)
	if row := listRow("nr#skipped"); row["verdict"] != "passed" {
		t.Errorf("skipped-only run verdict = %v, want passed (results exist)", row["verdict"])
	}

	// Severity order (asc = healthiest first): passed < no-results.
	// order=verdict must place the passed row before the no-results row
	// (both before any failed — the empty state is NOT a healthy pass).
	st, _, ob := getJSON(t, e, "/api/v1/projects/acme/testruns?filter=lifecycle==finished&order=verdict:asc&limit=10")
	if st != 200 {
		t.Fatalf("order=verdict:asc: %d", st)
	}
	var refs []string
	for _, it := range ob["data"].([]any) {
		m, _ := it.(map[string]any)
		refs = append(refs, m["externalRef"].(string))
	}
	pi, ni := indexOf(refs, "nr#skipped"), indexOf(refs, "nr#empty")
	if pi < 0 || ni < 0 {
		t.Fatalf("order=verdict:asc missing rows: %v", refs)
	}
	if pi > ni {
		t.Errorf("order=verdict:asc = %v: passed row must sort before no-results", refs)
	}
}

func indexOf(xs []string, v string) int {
	for i, x := range xs {
		if x == v {
			return i
		}
	}
	return -1
}

// TestVerdictRepeatFailBecomesKnown pins the audit M6 question: "new 2"
// repeating on consecutive runs — is the new/known derivation
// per-run-isolated? It is NOT: the finish snapshot recomputes from the
// defect state of ITS moment, so a defect confirmed after run 1 flips
// run 2's same-case failure to known (unstable). Run 1 stays frozen at
// failed (the snapshot law — history never rewrites).
func TestVerdictRepeatFailBecomesKnown(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		c.HeartbeatTimeout = 10 * time.Second
	})
	up := func(ref string, files map[string][]byte) string {
		body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1", files,
			map[string]string{"X-Testrun-Ref": ref})
		id, _ := body["testrunId"].(string)
		if id == "" {
			t.Fatalf("upload %s: no testrunId in %v", ref, body)
		}
		return id
	}

	// Run 1: case X fails, no defect yet → new 1, verdict failed.
	id1 := up("m6#1", nrCase("case-x", "failed", 1000))
	fin1 := finishViaAPI(t, e, "acme", id1)
	if v, _ := fin1["verdict"].(string); v != "failed" {
		t.Fatalf("run1 verdict = %v, want failed", fin1["verdict"])
	}
	if c, _ := fin1["counters"].(map[string]any); c == nil ||
		int(c["newFails"].(float64)) != 1 || int(c["knownFails"].(float64)) != 0 {
		t.Fatalf("run1 counters = %v, want newFails=1 knownFails=0", fin1["counters"])
	}

	// The defect is confirmed AFTER run 1 finished (case-level link —
	// the suggestion-confirm path lands in the same tables).
	seedOpenDefect(t, e, "acme", id1, 0)

	// Run 2: the SAME case fails again → known 1, verdict unstable.
	id2 := up("m6#2", nrCase("case-x", "failed", 2000))
	fin2 := finishViaAPI(t, e, "acme", id2)
	if v, _ := fin2["verdict"].(string); v != "unstable" {
		t.Fatalf("run2 verdict = %v, want unstable (repeat fail matched by confirmed defect)", fin2["verdict"])
	}
	if c, _ := fin2["counters"].(map[string]any); c == nil ||
		int(c["newFails"].(float64)) != 0 || int(c["knownFails"].(float64)) != 1 {
		t.Fatalf("run2 counters = %v, want newFails=0 knownFails=1", fin2["counters"])
	}

	// Run 1 stays frozen: the snapshot law (history never rewrites).
	_, _, d := getJSON(t, e, "/api/v1/projects/acme/testruns/"+id1)
	data := listData(t, d)
	if data["verdict"] != "failed" {
		t.Errorf("run1 verdict rewrote to %v, want failed (snapshot frozen)", data["verdict"])
	}
	if c, _ := data["counters"].(map[string]any); int(c["newFails"].(float64)) != 1 {
		t.Errorf("run1 newFails rewrote to %v, want 1 (snapshot frozen)", c["newFails"])
	}

	// The audit's demo read: 3 fails, one matching an open defect →
	// "new 2" with a KNOWN counterpart — honest per-run knowledge, not
	// an isolation bug (the UI owes the known half of the story).
	st, _, lb := getJSON(t, e, "/api/v1/projects/acme/testruns?filter="+url.QueryEscape("verdict==unstable"))
	if st != 200 || !strings.Contains(fmt.Sprint(lb), "m6#2") {
		t.Errorf("verdict==unstable must match run2 (the known-fail flip)")
	}
}
