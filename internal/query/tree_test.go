// Results-tree unit tests (add-ui-refactor): the node-path codec, the
// grouping math (counts + verdict mix per node, Unknown fallbacks, lazy
// one-level expansion), and the children cap with the truncated flag.
// DB-backed behavior (label joins, filter interplay) is covered by the
// server e2e (internal/server/it_results_tree_test.go).
package query

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func mkRow(id, name, status string, seq int64, flaky bool, values ...string) treeRow {
	return treeRow{item: ResultItem{ID: id, Name: name, Status: status, Seq: seq, Flaky: flaky},
		values: values}
}

func TestTreePathCodec(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	// Root = the Web group summary + the label-less CLI result AS A LEAF
	// (the unknown-skip law: no "Unknown suite" node — a result with no
	// levels attaches to the root, exactly upstream's root.leaves).
	if len(res.Children) != 2 {
		t.Fatalf("root children = %d (%+v), want the Web group + one leaf", len(res.Children), res.Children)
	}
	web, cli := res.Children[0], res.Children[1]
	if web.Type != "group" || !web.Expandable || web.Key != "Web" || web.Name != "Web" {
		t.Errorf("first child = %+v, want the expandable Web group", web)
	}
	if web.Result != nil {
		t.Errorf("group child %s must not carry a result (lazy)", web.Name)
	}
	if web.Counters.Total != 3 || web.Counters.Passed != 2 || web.Counters.Failed != 1 || web.Counters.Flaky != 1 {
		t.Errorf("Web counters = %+v, want total=3 passed=2 failed=1 flaky=1", web.Counters)
	}
	if cli.Type != "result" || cli.Result == nil || cli.Result.ID != "r4" || cli.Expandable {
		t.Errorf("root leaf = %+v, want the label-less r4 result (not expandable)", cli)
	}
	if strings.ToLower(cli.Name) != "cli" || strings.Contains(strings.ToLower(cli.Name), "unknown") {
		t.Errorf("root leaf name = %q", cli.Name)
	}
	if res.Results != 4 || res.Truncated || res.TotalChildren != 2 {
		t.Errorf("root summary = results=%d truncated=%v totalChildren=%d", res.Results, res.Truncated, res.TotalChildren)
	}
	if len(res.Levels) != 3 || res.Node != "" {
		t.Errorf("levels/node = %v / %q", res.Levels, res.Node)
	}
}

func TestTreeLazyExpansionPerLevel(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
	levels := []treeLevel{{key: "package"}}
	if _, err := groupTree(levels, nil, []string{"a", "b"}, 10, "package"); err == nil {
		t.Fatal("node deeper than the grouper must fail")
	}
}

// TestTreeUnknownLevelSkipping pins the unknown-skip law (add-grouping-settings):
// a result missing INTERMEDIATE labels attaches to its nearest known
// ancestor — never an "Unknown <level>" node (upstream byLabels drops
// empty layers; see tree.go's oracle comment for the file + behavior).
func TestTreeUnknownLevelSkipping(t *testing.T) {
	t.Parallel()
	// effPath: values minus empty entries, order preserved.
	r := treeRow{values: []string{"", "Auth", ""}}
	if p := r.effPath(); len(p) != 1 || p[0] != "Auth" {
		t.Fatalf("effPath = %v, want [Auth]", p)
	}
	if p := (treeRow{values: []string{"", "", ""}}).effPath(); len(p) != 0 {
		t.Fatalf("effPath empty = %v, want []", p)
	}

	// behaviors (epic > feature > story) with a story-only result: the
	// story value IS the nearest known ancestor → a root-level group.
	beh := []treeLevel{{key: "epic"}, {key: "feature"}, {key: "story"}}
	rows := []treeRow{
		mkRow("r1", "full", "passed", 1, false, "Auth", "signin", "user"),
		mkRow("r2", "story-only", "failed", 2, false, "", "", "Rendering"),
		mkRow("r3", "feature-only", "passed", 3, false, "", "Payments", ""),
	}
	res, err := groupTree(beh, rows, nil, DefaultTreeChildren, "behaviors")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]TreeNode{}
	for _, c := range res.Children {
		names[c.Name] = c
		if strings.Contains(strings.ToLower(c.Name), "unknown") {
			t.Errorf("node %q is unknown-named — the skip law forbids it", c.Name)
		}
	}
	// Root: Auth (epic), Payments (feature — its nearest known level),
	// Rendering (story — its nearest known level). All at depth 0.
	for _, want := range []string{"Auth", "Payments", "Rendering"} {
		if n, ok := names[want]; !ok || n.Type != "group" {
			t.Errorf("root group %q missing (children: %+v)", want, res.Children)
		}
	}
	// Rendering is a LEAF-bearing group: expanding it answers the result
	// directly (no epic/feature wrappers to walk through).
	if n, err := groupTree(beh, rows, []string{"Rendering"}, DefaultTreeChildren, "behaviors"); err != nil {
		t.Fatal(err)
	} else if len(n.Children) != 1 || n.Children[0].Type != "result" || n.Children[0].Result.ID != "r2" {
		t.Errorf("Rendering children = %+v, want the story-only result leaf", n.Children)
	}

	// suite with a missing parentSuite: the suite value sits at the root.
	suiteLv := suiteLevels()
	rows2 := []treeRow{
		mkRow("r1", "no parent", "passed", 1, false, "", "Auth", "Login"),
		mkRow("r2", "full", "passed", 2, false, "Web", "Auth", "Login"),
	}
	res2, err := groupTree(suiteLv, rows2, nil, DefaultTreeChildren, "suite")
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.Children) != 2 {
		t.Fatalf("root children = %+v, want Auth (suite at root) + Web", res2.Children)
	}
	if res2.Children[0].Name != "Auth" || res2.Children[0].Type != "group" {
		t.Errorf("first root child = %+v, want the bare Auth suite group", res2.Children[0])
	}
	// Expanding root Auth (the suite) answers the subSuite Login group
	// directly; node [Auth, Login] → the leaf.
	auth, err := groupTree(suiteLv, rows2, []string{"Auth"}, DefaultTreeChildren, "suite")
	if err != nil || len(auth.Children) != 1 || auth.Children[0].Name != "Login" {
		t.Fatalf("Auth children = %+v err=%v, want the Login subSuite", auth.Children, err)
	}
	leaf, err := groupTree(suiteLv, rows2, []string{"Auth", "Login"}, DefaultTreeChildren, "suite")
	if err != nil || len(leaf.Children) != 1 || leaf.Children[0].Type != "result" {
		t.Fatalf("Auth/Login leaves = %+v err=%v", leaf.Children, err)
	}
}

func TestResolveTreeGrouper(t *testing.T) {
	t.Parallel()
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

// TestCustomTreeGrouper (report-v3 custom label hierarchies): the
// custom:<id> group_by resolves to its label-key levels, unknown ids
// 400 honestly, and — the spec's scenario — the per-level unknown-skip
// attaches a result missing a mid-level key to its nearest known
// ancestor (no "Unknown subplatform" node).
func TestCustomTreeGrouper(t *testing.T) {
	t.Parallel()
	s := newSettingsTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()
	// pi-lens-ignore: typecheck
	if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "proj", "alice", map[string]json.RawMessage{
		CustomGroupingKey: mustJSON(t, []CustomGrouping{{
			ID: "plat", Name: "Platform tree", Levels: []string{"platform", "subplatform"},
		}})}); aerr != nil {
		t.Fatal(aerr)
	}

	levels, aerr := s.resolveCustomTreeGrouper(ctx, model.DefaultOrgID, "proj", "custom:plat")
	if aerr != nil || len(levels) != 2 || levels[0].key != "platform" || levels[1].key != "subplatform" {
		t.Fatalf("custom grouper = %+v err=%v, want platform > subplatform", levels, aerr)
	}
	if _, aerr := s.resolveCustomTreeGrouper(ctx, model.DefaultOrgID, "proj", "custom:gone"); aerr == nil || aerr.Code != "bad-group-by" {
		t.Fatalf("unknown custom id err = %v, want bad-group-by", aerr)
	}

	// the nested-skip law on the custom levels (groupTree is pure): a
	// result with BOTH keys nests fully; a platform-only result attaches
	// UNDER ITS PLATFORM NODE at the level it has; a key-less result is a
	// root leaf — never an unknown-mid node
	rows := []treeRow{
		mkRow("r1", "full", "passed", 1, false, "Elara", "gpu"),
		mkRow("r2", "plat-only", "failed", 2, false, "Elara", ""),
		mkRow("r3", "bare", "passed", 3, false, "", ""),
	}
	res, err := groupTree(levels, rows, nil, DefaultTreeChildren, "custom:plat")
	if err != nil {
		t.Fatal(err)
	}
	// root children: the Elara group + the bare leaf
	if len(res.Children) != 2 {
		t.Fatalf("root children = %+v, want Elara + the bare leaf", res.Children)
	}
	elara := res.Children[0]
	if elara.Type != "group" || elara.Key != "Elara" || elara.Counters.Total != 2 {
		t.Fatalf("Elara = %+v, want the 2-result group", elara)
	}
	if res.Children[1].Type != "result" || res.Children[1].Result.ID != "r3" {
		t.Fatalf("bare row = %+v, want a root leaf", res.Children[1])
	}
	// Elara's children: the gpu subplatform group + the platform-only
	// leaf riding directly under its platform node (the unknown-skip)
	sub, err := groupTree(levels, rows, []string{"Elara"}, DefaultTreeChildren, "custom:plat")
	if err != nil {
		t.Fatal(err)
	}
	if len(sub.Children) != 2 {
		t.Fatalf("Elara children = %+v, want the gpu group + the plat-only leaf", sub.Children)
	}
	kinds := map[string]string{}
	for _, c := range sub.Children {
		kinds[c.Name] = c.Type
	}
	if kinds["gpu"] != "group" || kinds["plat-only"] != "result" {
		t.Fatalf("Elara child kinds = %v, want gpu=group + plat-only=result (no unknown node)", kinds)
	}
}
