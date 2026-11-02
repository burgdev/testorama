// Results-tree unit tests (add-ui-refactor): the node-path codec, the
// grouping math (counts + verdict mix per node, Unknown fallbacks, lazy
// one-level expansion), and the children cap with the truncated flag.
// DB-backed behavior (label joins, filter interplay) is covered by the
// server e2e (internal/server/it_results_tree_test.go).
package query

import (
	"errors"
	"testing"
)

func mkRow(id, name, status string, seq int64, flaky bool, values ...string) treeRow {
	return treeRow{item: ResultItem{ID: id, Name: name, Status: status, Seq: seq, Flaky: flaky},
		values: values}
}

func TestTreePathCodec(t *testing.T) {
	for _, vals := range [][]string{
		{},
		{""},
		{"Auth tests"},
		{"a/b", `c\d`, "plain"},
		{"esc\\/aped", "\\", "//"},
	} {
		enc := encodeTreePath(vals)
		got, err := decodeTreePath(enc)
		if err != nil {
			t.Fatalf("decode(%q): %v", enc, err)
		}
		if len(got) != len(vals) {
			t.Fatalf("roundtrip %v -> %q -> %v", vals, enc, got)
		}
		for i := range vals {
			if got[i] != vals[i] {
				t.Fatalf("roundtrip %v -> %q -> %v", vals, enc, got)
			}
		}
	}
	for _, bad := range []string{"trail\\", "a\\xb"} {
		if _, err := decodeTreePath(bad); !errors.Is(err, errBadNodePath) {
			t.Errorf("decode(%q) err = %v, want errBadNodePath", bad, err)
		}
	}
}

func suiteLevels() []treeLevel {
	return []treeLevel{{key: "parentSuite"}, {key: "suite"}, {key: "subSuite"}}
}

func TestTreeGroupRootIsLazySummaries(t *testing.T) {
	levels := suiteLevels()
	rows := []treeRow{
		mkRow("r1", "login", "passed", 1, false, "Web", "Auth", "Login"),
		mkRow("r2", "logout", "failed", 2, true, "Web", "Auth", "Login"),
		mkRow("r3", "cart", "passed", 3, false, "Web", "Shop", "Cart"),
		mkRow("r4", "cli", "broken", 4, false, "", "", ""),
	}
	res, err := groupTree(levels, rows, nil, DefaultTreeChildren, "suite")
	if err != nil {
		t.Fatal(err)
	}
	// Root = depth-0 groups ONLY (lazy): no result leaves at the root.
	if len(res.Children) != 2 {
		t.Fatalf("root children = %d, want 2 (Web, Unknown)", len(res.Children))
	}
	for _, c := range res.Children {
		if c.Type != "group" || !c.Expandable {
			t.Errorf("root child %+v must be an expandable group", c)
		}
		if c.Result != nil {
			t.Errorf("root child %s must not carry a result (lazy)", c.Name)
		}
	}
	web, unk := res.Children[0], res.Children[1]
	if web.Key != "Web" || web.Name != "Web" {
		t.Errorf("first group = %+v, want Web (key asc, Unknown last)", web)
	}
	if web.Counters.Total != 3 || web.Counters.Passed != 2 || web.Counters.Failed != 1 || web.Counters.Flaky != 1 {
		t.Errorf("Web counters = %+v, want total=3 passed=2 failed=1 flaky=1", web.Counters)
	}
	if unk.Key != "" || unk.Name != "Unknown suite" {
		t.Errorf("unknown group = %+v, want key=\"\" name=\"Unknown suite\"", unk)
	}
	if unk.Counters.Broken != 1 || unk.Counters.Total != 1 {
		t.Errorf("Unknown counters = %+v, want broken=1 total=1", unk.Counters)
	}
	if res.Results != 4 || res.Truncated || res.TotalChildren != 2 {
		t.Errorf("root summary = results=%d truncated=%v totalChildren=%d", res.Results, res.Truncated, res.TotalChildren)
	}
	if len(res.Levels) != 3 || res.Node != "" {
		t.Errorf("levels/node = %v / %q", res.Levels, res.Node)
	}
}

func TestTreeLazyExpansionPerLevel(t *testing.T) {
	levels := suiteLevels()
	rows := []treeRow{
		mkRow("r1", "login", "passed", 1, false, "Web", "Auth", "Login"),
		mkRow("r2", "logout", "failed", 2, false, "Web", "Auth", "Login"),
		mkRow("r3", "cart", "passed", 3, false, "Web", "Shop", "Cart"),
	}
	// Level 1: expand Web → its suites.
	res, err := groupTree(levels, rows, []string{"Web"}, DefaultTreeChildren, "suite")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Children) != 2 || res.Children[0].Key != "Auth" || res.Children[1].Key != "Shop" {
		t.Fatalf("Web children = %+v, want Auth + Shop", res.Children)
	}
	if res.Node != "Web" || res.NodeName != "Web" {
		t.Errorf("node echo = %q / %q", res.Node, res.NodeName)
	}
	auth := res.Children[0]
	if auth.Path != "Web/Auth" {
		t.Errorf("Auth path = %q, want Web/Auth", auth.Path)
	}
	if auth.Counters.Total != 2 || auth.Counters.Passed != 1 || auth.Counters.Failed != 1 {
		t.Errorf("Auth counters = %+v", auth.Counters)
	}

	// Level 2: expand Web/Auth → its subSuites (still groups).
	res, err = groupTree(levels, rows, []string{"Web", "Auth"}, DefaultTreeChildren, "suite")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Children) != 1 || res.Children[0].Key != "Login" || res.Children[0].Type != "group" {
		t.Fatalf("Web/Auth children = %+v, want one Login group", res.Children)
	}

	// Level 3 (leaf level): the results themselves, in seq order.
	res, err = groupTree(levels, rows, []string{"Web", "Auth", "Login"}, DefaultTreeChildren, "suite")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Children) != 2 || res.Children[0].Type != "result" || res.Children[1].Type != "result" {
		t.Fatalf("leaf children = %+v, want two result leaves", res.Children)
	}
	if res.Children[0].Result.ID != "r1" || res.Children[1].Result.ID != "r2" {
		t.Errorf("leaf order = %s, %s; want seq order r1, r2",
			res.Children[0].Result.ID, res.Children[1].Result.ID)
	}
	if res.Children[0].Expandable {
		t.Error("result leaves are not expandable")
	}
}

func TestTreeChildrenCapAndTruncated(t *testing.T) {
	levels := []treeLevel{{key: "severity"}}
	var rows []treeRow
	for i := 0; i < 5; i++ {
		rows = append(rows, mkRow("r", "t", "passed", int64(i), false, "high"))
	}
	res, err := groupTree(levels, rows, nil, 2, "severity")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Children) != 1 { // one group ("high"), the cap is per-level children
		t.Fatalf("children = %d, want 1", len(res.Children))
	}
	res, err = groupTree(levels, rows, []string{"high"}, 2, "severity")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Children) != 2 || !res.Truncated || res.TotalChildren != 5 {
		t.Errorf("capped leaves = %d truncated=%v total=%d; want 2/true/5",
			len(res.Children), res.Truncated, res.TotalChildren)
	}
	if res.Results != 5 {
		t.Errorf("results under node = %d, want 5 (pre-cap)", res.Results)
	}
}

func TestTreeNodeDeeperThanGrouperRejected(t *testing.T) {
	levels := []treeLevel{{key: "package"}}
	if _, err := groupTree(levels, nil, []string{"a", "b"}, 10, "package"); err == nil {
		t.Fatal("node deeper than the grouper must fail")
	}
}

func TestResolveTreeGrouper(t *testing.T) {
	if lv, aerr := resolveTreeGrouper("suite"); aerr != nil || len(lv) != 3 || lv[0].key != "parentSuite" {
		t.Errorf("suite grouper = %+v err=%v", lv, aerr)
	}
	if lv, aerr := resolveTreeGrouper("behaviors"); aerr != nil || lv[2].key != "story" {
		t.Errorf("behaviors grouper = %+v err=%v", lv, aerr)
	}
	if lv, aerr := resolveTreeGrouper("file"); aerr != nil || !lv[0].file {
		t.Errorf("file grouper = %+v err=%v", lv, aerr)
	}
	if lv, aerr := resolveTreeGrouper("severity"); aerr != nil || lv[0].key != "severity" {
		t.Errorf("label-key grouper = %+v err=%v", lv, aerr)
	}
	if _, aerr := resolveTreeGrouper(`bad"key`); aerr == nil || aerr.Code != "bad-group-by" {
		t.Errorf("malformed key err = %v, want bad-group-by", aerr)
	}
}
