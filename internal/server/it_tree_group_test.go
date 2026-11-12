// Integration tests for the tree's DEFECT grouping (V3-E
// group-tests-by-defect, openspec add-defect-view-refactoring
// DESIGN-DETAIL-V3 §6): over the REAL ingest + triage lanes — a run
// with two confirmed defects (one covering three results, one covering
// one) plus defectless results renders defect groups with their results
// inline, defectless results as root leaves, honest counts; the
// report_tree_group setting default is OFF (nothing changes without
// opt-in), and the explicit group=defect / group=none params ride it.
// The advisor cut is pinned too: queue SUGGESTIONS never group, and a
// merged (voided) source never appears.
package server_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// tgdNode/tgdResp are local tree shapes carrying the group meta (the
// shared it_results_tree_test.go structs predate it).
type tgdMeta struct {
	Kind  string `json:"kind"`
	State string `json:"state"`
}

type tgdNode struct {
	Type       string       `json:"type"`
	Key        string       `json:"key"`
	Name       string       `json:"name"`
	Path       string       `json:"path"`
	Counters   treeCounters `json:"counters"`
	Expandable bool         `json:"expandable"`
	Meta       *tgdMeta     `json:"meta"`
	Result     *struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Name   string `json:"name"`
	} `json:"result"`
}

type tgdResp struct {
	GroupBy       string    `json:"groupBy"`
	Levels        []string  `json:"levels"`
	Node          string    `json:"node"`
	NodeName      string    `json:"nodeName"`
	Children      []tgdNode `json:"children"`
	Truncated     bool      `json:"truncated"`
	TotalChildren int       `json:"totalChildren"`
	Results       int64     `json:"results"`
}

func tgdTree(t *testing.T, e *triageEnv, path string) (int, tgdResp) {
	t.Helper()
	resp, err := e.client.Get(e.ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var env struct {
		Data tgdResp `json:"data"`
	}
	if resp.StatusCode == 200 {
		if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
			t.Fatalf("decode tree: %v", err)
		}
	}
	return resp.StatusCode, env.Data
}

// tgdDefect reads one defect row (title + wire state) for asserting the
// group node renders the triage truth without extra fetches.
func tgdDefect(t *testing.T, e *triageEnv, id string) (title, state string) {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+id, nil)
	if code != 200 {
		t.Fatalf("defect %s: %d %v", id, code, body)
	}
	d := body["data"].(map[string]any)["defect"].(map[string]any)
	return mstr(t, d, "title"), mstr(t, d, "state")
}

// tgdSeed drives the full lane dance: run 1 seeds signature A (one
// failure → suggestion → confirm → defect D1, known); run 2 is the tree
// target — three DIFFERENT cases failing with signature A (one
// fingerprint, no case key in the hash: they all attach to D1), one
// failure with signature B (its own suggestion → confirm → D2), and two
// defectless passes. Returns the run id plus both defect ids.
func tgdSeed(t *testing.T) (*triageEnv, string, string, string) {
	t.Helper()
	e := newTriageEnv(t, nil, nil)

	// Run 1: one signature-A failure → confirm → D1.
	if code, b := e.upload(t, failedResult("a1000000-0000-0000-0000-000000000001",
		"hist-tgd-a", "TgdTests.signature a seed", msgDeclined, traceDeclined(42))); code != 200 {
		t.Fatalf("seed upload: %d %v", code, b)
	}
	eventually(t, "signature-A suggestion opens", func() bool {
		return len(e.queueSuggestions(t, "open")) == 1
	})
	var d1 string
	for _, s := range e.queueSuggestions(t, "open") {
		code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, s, "id")+"/confirm",
			map[string]any{}, nil)
		if code != 200 {
			t.Fatalf("confirm A: %d %v", code, cb)
		}
		d1 = mstr(t, cb["data"].(map[string]any), "defectId")
	}
	if d1 == "" {
		t.Fatal("no defect id from confirm A")
	}

	// Run 2 (the tree target): 3× signature A across distinct cases, 1×
	// signature B, 2 defectless passes — one multipart batch, one run.
	files := map[string][]byte{}
	aNames := []string{"TgdTests.login matrix chrome", "TgdTests.login matrix firefox", "TgdTests.checkout total"}
	for i, name := range aNames {
		raw, _ := json.Marshal(failedResult(
			fmt.Sprintf("b2000000-0000-0000-0000-00000000000%d", i+1),
			fmt.Sprintf("hist-tgd-a%d", i+1), name, msgDeclined, traceDeclined(100+i)))
		files[fmt.Sprintf("b2000000-0000-0000-0000-00000000000%d-result.json", i+1)] = raw
	}
	raw, _ := json.Marshal(failedResult("b2000000-0000-0000-0000-000000000009",
		"hist-tgd-b", "TgdTests.pay works", msgTimeout,
		"TimeoutError: page.waitForSelector: Timeout 30000ms exceeded\n    at ShopTests.pay (pay.spec.ts:9)"))
	files["b2000000-0000-0000-0000-000000000009-result.json"] = raw
	for i, name := range []string{"TgdTests.search returns results", "TgdTests.sort works"} {
		raw, _ := json.Marshal(passedResult(
			fmt.Sprintf("b2000000-0000-0000-0000-00000000001%d", i),
			fmt.Sprintf("hist-tgd-p%d", i), name))
		files[fmt.Sprintf("b2000000-0000-0000-0000-00000000001%d-result.json", i)] = raw
	}
	code, ub := e.uploadMultipart(t, files, "tgd-run-2")
	if code != 200 {
		t.Fatalf("run 2 upload: %d %v", code, ub)
	}
	runID := mstr(t, ub, "testrunId")

	// The three signature-A failures attach to D1 (the consumer lane).
	eventually(t, "D1 owns run-2's three occurrences", func() bool {
		code, dd := e.get(t, "/api/v1/projects/proj/defects/"+d1, nil)
		return code == 200 && mnum(t, dd["data"].(map[string]any)["defect"].(map[string]any), "occurrences") == 4
	})

	// Signature B: its own suggestion → confirm → D2 (owns that result).
	var d2 string
	eventually(t, "signature-B suggestion opens", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if mstr(t, s, "kind") == "fingerprint" && s["defectId"] == nil {
				d2 = ""
				return true
			}
		}
		return false
	})
	for _, s := range e.queueSuggestions(t, "open") {
		if mstr(t, s, "kind") != "fingerprint" || s["defectId"] != nil {
			continue
		}
		if strings.Contains(mstr(t, s, "sampleMessage"), "Timeout") {
			code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, s, "id")+"/confirm",
				map[string]any{}, nil)
			if code != 200 {
				t.Fatalf("confirm B: %d %v", code, cb)
			}
			d2 = mstr(t, cb["data"].(map[string]any), "defectId")
		}
	}
	if d2 == "" {
		t.Fatal("no defect id from confirm B")
	}
	return e, runID, d1, d2
}

// TestTreeGroupByDefectE2E pins the honest tree: defect groups with
// their results inline (title + state ride the node meta), defectless
// results as ROOT leaves in their normal place, one node per defect
// however many suites it spans, and counts that never double-count.
func TestTreeGroupByDefectE2E(t *testing.T) {
	t.Parallel()
	e, runID, d1, d2 := tgdSeed(t)
	base := "/api/v1/projects/proj/testruns/" + runID + "/results/tree"

	status, root := tgdTree(t, e, base+"?group=defect")
	if status != 200 {
		t.Fatalf("tree status = %d", status)
	}
	if root.GroupBy != "defect" || len(root.Levels) != 1 || root.Levels[0] != "defect" {
		t.Fatalf("envelope = groupBy=%s levels=%v", root.GroupBy, root.Levels)
	}
	// Two defect groups + the two defectless passes as root leaves.
	if len(root.Children) != 4 {
		t.Fatalf("root children = %d (%+v), want 2 defect groups + 2 root leaves", len(root.Children), root.Children)
	}
	g1, g2, l1, l2 := root.Children[0], root.Children[1], root.Children[2], root.Children[3]
	t1, s1 := tgdDefect(t, e, d1)
	t2, s2 := tgdDefect(t, e, d2)
	// Both known: equal state rank → count desc (3 before 1).
	if g1.Key != d1 || g1.Name != t1 || g1.Meta == nil || g1.Meta.Kind != "defect" || g1.Meta.State != s1 {
		t.Errorf("D1 group = %+v meta=%+v, want key=%s name=%q state=%s", g1, g1.Meta, d1, t1, s1)
	}
	if g1.Counters.Total != 3 || g1.Counters.Failed != 3 || !g1.Expandable {
		t.Errorf("D1 counters = %+v, want total=3 failed=3 (one node, three results inline)", g1.Counters)
	}
	if g2.Key != d2 || g2.Name != t2 || g2.Meta == nil || g2.Meta.State != s2 || g2.Counters.Total != 1 {
		t.Errorf("D2 group = %+v meta=%+v, want its title/state and ONE result", g2, g2.Meta)
	}
	// Defectless passes: plain result leaves at the root — no synthetic
	// "Other"/"No defect" group, meta never set on leaves.
	for _, l := range []tgdNode{l1, l2} {
		if l.Type != "result" || l.Result == nil || l.Result.Status != "passed" || l.Meta != nil || l.Expandable {
			t.Errorf("defectless child %+v must be a plain passed leaf at the root", l)
		}
	}
	// Honest totals: every latest result counted exactly once.
	if root.Results != 6 || root.TotalChildren != 4 || root.Truncated {
		t.Errorf("root summary = results=%d totalChildren=%d truncated=%v; want 6/4/false", root.Results, root.TotalChildren, root.Truncated)
	}

	// Expansion: D1's node answers its three results (seq order).
	status, d1node := tgdTree(t, e, base+"?group=defect&node="+g1.Path)
	if status != 200 || d1node.NodeName != t1 {
		t.Fatalf("expand D1: status=%d nodeName=%q", status, d1node.NodeName)
	}
	if len(d1node.Children) != 3 || d1node.Results != 3 {
		t.Fatalf("D1 children = %d (results=%d), want its 3 results", len(d1node.Children), d1node.Results)
	}
	for _, c := range d1node.Children {
		if c.Type != "result" || c.Result == nil || c.Result.Status != "failed" {
			t.Errorf("D1 leaf = %+v, want an inline failed result", c)
		}
	}

	// The queue's open SUGGESTIONS never group (the advisor cut): the
	// signature-A seed run also left no suggestion behind, and nothing
	// named like a suggestion (kind != defect) appears anywhere.
	for _, c := range root.Children {
		if c.Type == "group" && (c.Meta == nil || c.Meta.Kind != "defect") {
			t.Errorf("non-defect group node in the tree: %+v", c)
		}
	}
}

// TestTreeGroupModeParamsAndSettingDefault pins the opt-in law end to
// end: without the setting, an absent group param changes NOTHING (the
// classic suite tree, group_by still required); the project setting
// flips the default; the explicit param beats the setting both ways.
func TestTreeGroupModeParamsAndSettingDefault(t *testing.T) {
	t.Parallel()
	e, runID, d1, d2 := tgdSeed(t)
	base := "/api/v1/projects/proj/testruns/" + runID + "/results/tree"

	// Default OFF: absent group → the classic tree, byte-for-byte today's
	// behavior (group_by drives, no defect nodes, no meta anywhere).
	if status, _ := tgdTree(t, e, base); status != 400 {
		t.Errorf("absent group_by status = %d, want today's 400 (nothing changes without opt-in)", status)
	}
	status, classic := tgdTree(t, e, base+"?group_by=suite")
	if status != 200 || classic.GroupBy != "suite" {
		t.Fatalf("classic tree: %d groupBy=%s", status, classic.GroupBy)
	}
	for _, c := range classic.Children {
		if c.Meta != nil {
			t.Errorf("classic child carries defect meta: %+v", c)
		}
	}
	// group=none states the same explicitly.
	status, none := tgdTree(t, e, base+"?group=none&group_by=suite")
	if status != 200 || none.GroupBy != "suite" || len(none.Children) != len(classic.Children) {
		t.Errorf("group=none = %d groupBy=%s children=%d; want the classic tree", status, none.GroupBy, len(none.Children))
	}
	// A bogus mode is the honest 400.
	if status, _ := tgdTree(t, e, base+"?group=sometimes&group_by=suite"); status != 400 {
		t.Errorf("bad group status = %d, want 400", status)
	}

	// The project setting flips the DEFAULT (absent group param).
	code, sb := e.put(t, "/api/v1/projects/proj/settings",
		map[string]any{"values": map[string]any{"report_tree_group": "defect"}})
	if code != 200 {
		t.Fatalf("set report_tree_group: %d %v", code, sb)
	}
	status, defaulted := tgdTree(t, e, base+"?group_by=suite")
	if status != 200 || defaulted.GroupBy != "defect" || len(defaulted.Children) != 4 || defaulted.Children[0].Meta == nil {
		t.Fatalf("setting-defaulted tree = %d groupBy=%s children=%d, want the defect tree", status, defaulted.GroupBy, len(defaulted.Children))
	}
	if defaulted.Children[0].Key != d1 && defaulted.Children[0].Key != d2 {
		t.Errorf("first group = %+v, want a defect id", defaulted.Children[0])
	}
	// The effective-settings seam states the key and its source.
	code, eff := e.get(t, "/api/v1/projects/proj/settings/effective", nil)
	if code != 200 {
		t.Fatalf("effective: %d %v", code, eff)
	}
	found := false
	for _, r := range eff["data"].([]any) {
		if m, _ := r.(map[string]any); m["key"] == "report_tree_group" && m["value"] == "defect" && m["source"] == "project" {
			found = true
		}
	}
	if !found {
		t.Errorf("report_tree_group missing from effective: %v", eff["data"])
	}
	// The explicit group=none still beats the setting default.
	status, explicitNone := tgdTree(t, e, base+"?group=none&group_by=suite")
	if status != 200 || explicitNone.GroupBy != "suite" || explicitNone.Children[0].Meta != nil {
		t.Errorf("explicit none over the setting: %d groupBy=%s; want the classic tree", status, explicitNone.GroupBy)
	}
	// Bogus setting values are refused at write (the key's shape).
	if code, bb := e.put(t, "/api/v1/projects/proj/settings",
		map[string]any{"values": map[string]any{"report_tree_group": "sometimes"}}); code != 400 {
		t.Errorf("bad report_tree_group write = %d %v, want 400", code, bb)
	}
}

// TestTreeGroupMergedSourceNeverAppears pins the advisor's merge law:
// a merge DETACHES the source's occurrences — the voided defect never
// groups (no merged_into resurrection path exists).
func TestTreeGroupMergedSourceNeverAppears(t *testing.T) {
	t.Parallel()
	e, runID, d1, d2 := tgdSeed(t)
	base := "/api/v1/projects/proj/testruns/" + runID + "/results/tree"

	// D2 owns its one result before the merge.
	status, root := tgdTree(t, e, base+"?group=defect")
	if status != 200 {
		t.Fatalf("tree: %d", status)
	}
	sawD2 := false
	for _, c := range root.Children {
		if c.Key == d2 {
			sawD2 = true
		}
	}
	if !sawD2 {
		t.Fatalf("D2 group missing before the merge: %+v", root.Children)
	}

	// Merge D2 (source) into D1 (target): occurrences detach.
	if code, mb := e.post(t, "/api/v1/projects/proj/defects/"+d2+"/merge",
		map[string]any{"into": d1}, nil); code != 200 {
		t.Fatalf("merge: %d %v", code, mb)
	}
	eventually(t, "voided source never groups", func() bool {
		status, root := tgdTree(t, e, base+"?group=defect")
		if status != 200 {
			return false
		}
		for _, c := range root.Children {
			if c.Key == d2 {
				return false
			}
		}
		return true
	})
	// And its node is the honest miss afterwards.
	if status, _ := tgdTree(t, e, base+"?group=defect&node="+d2); status != 404 {
		t.Errorf("voided source node status = %d, want 404", status)
	}
}
