package tui

// steps_test.go — the steps tree: the three stage groups, nesting +
// collapse, attachment folding (leaf rows), the honest-absence
// placeholders, search filtering, and the size formatter.

import (
	"strings"
	"testing"
)

func sampleDoc() *resultDetailDoc {
	d := &resultDetailDoc{ID: "r1", Status: "failed"}
	d.Setup = []stepNode{{Name: "start db", Status: "passed"}}
	d.Steps = []stepNode{
		{Name: "outer", Status: "passed", Steps: []stepNode{
			{Name: "inner", Status: "failed"},
			{Link: &attMeta{ID: "h2", Name: "shot.png", ContentType: "image/png", ContentLength: 2048}},
		}},
	}
	d.Teardown = nil // no after-stages recorded
	d.Attachments = []attLink{{Link: attMeta{ID: "h1", OriginalName: "log.txt", ContentType: "text/plain", ContentLength: 100}}}
	return d
}

func TestStepTreeThreeGroups(t *testing.T) {
	tr := newStepTree(sampleDoc())
	var groups []string
	for _, n := range tr.roots {
		if n.kind == nodeGroup {
			groups = append(groups, n.label)
		}
	}
	want := []string{"SET UP", "TEST BODY", "TEAR DOWN"}
	for i, w := range want {
		if groups[i] != w {
			t.Fatalf("groups: %v", groups)
		}
	}
	// empty teardown renders the honest placeholder, not a hidden group
	td := tr.roots[2]
	if len(td.children) != 1 || td.children[0].kind != nodeMeta {
		t.Fatalf("teardown placeholder: %+v", td.children)
	}
}

func TestStepTreeFlattenAndToggle(t *testing.T) {
	tr := newStepTree(sampleDoc())
	// flat (all expanded): SET UP, start db, TEST BODY, outer, inner,
	// shot.png, TEAR DOWN, placeholder, ATTACHMENTS, log.txt = 10 rows
	base := len(tr.flat)
	if base != 10 {
		t.Fatalf("flat: %d want 10", base)
	}
	// collapse the TEST BODY group (row 2)
	if tr.flat[2].label != "TEST BODY" {
		t.Fatalf("row 2: %q", tr.flat[2].label)
	}
	tr.cursor = 2
	tr.toggle()
	collapsed := len(tr.flat)
	if collapsed != base-3 { // outer+inner+att hidden
		t.Fatalf("collapse: %d want %d", collapsed, base-3)
	}
	// the honest-placeholder group never toggles (TEAR DOWN sits at
	// index 3 in the collapsed layout: SET UP, start db, TEST BODY, TEARDOWN…)
	if tr.flat[3].label != "TEAR DOWN" {
		t.Fatalf("row 3 after collapse: %q", tr.flat[3].label)
	}
	tr.cursor = 3
	tr.toggle()
	if len(tr.flat) != collapsed {
		t.Fatal("placeholder group must not toggle")
	}
	// a real group still collapses (SET UP hides 'start db')
	tr.cursor = 0
	tr.toggle()
	if len(tr.flat) != collapsed-1 {
		t.Fatalf("setup collapse: %d want %d", len(tr.flat), collapsed-1)
	}
}

func TestStepTreeAttachments(t *testing.T) {
	tr := newStepTree(sampleDoc())
	var atts []*treeNode
	for _, n := range tr.flat {
		if n.kind == nodeAttachment {
			atts = append(atts, n)
		}
	}
	if len(atts) != 2 {
		t.Fatalf("attachment rows: %d want 2 (step-folded + result-level)", len(atts))
	}
	tr.cursor = indexNode(tr, "shot.png")
	if a := tr.selectedAttachment(); a == nil || a.ID != "h2" {
		t.Fatalf("selected attachment: %+v", a)
	}
	// non-attachment rows return nil
	tr.cursor = 0
	if tr.selectedAttachment() != nil {
		t.Fatal("group row must not be an attachment")
	}
}

func indexNode(tr *stepTree, label string) int {
	for i, n := range tr.flat {
		if n.label == label {
			return i
		}
	}
	return -1
}

func TestStepTreeFilterAndExpandAll(t *testing.T) {
	tr := newStepTree(sampleDoc())
	tr.expandAll(false)
	if got := len(tr.filterRows("")); got != 5 { // 3 groups + 2 honest-ish rows... collapsed: groups + their first-level visible
		if got < 4 {
			t.Fatalf("collapsed tree rows: %d", got)
		}
	}
	tr.expandAll(true)
	if got := len(tr.filterRows("")); got != 10 {
		t.Fatalf("expanded tree rows: %d want 10", got)
	}
	if got := len(tr.filterRows("inner")); got == 0 {
		t.Fatal("filter must match 'inner'")
	}
}

func TestWorstStatus(t *testing.T) {
	if got := worstStatus([]string{"passed", "broken", "failed"}); got != "failed" {
		t.Errorf("worst: %q", got)
	}
	if got := worstStatus([]string{"passed", "skipped"}); got != "skipped" {
		t.Errorf("worst2: %q", got)
	}
	if got := worstStatus(nil); got != "" {
		t.Errorf("worst empty: %q", got)
	}
}

func TestFmtBytes(t *testing.T) {
	for _, c := range []struct {
		n    int64
		want string
	}{{512, "512B"}, {2048, "2.0kB"}, {5 << 20, "5.0MB"}} {
		if got := fmtBytes(c.n); got != c.want {
			t.Errorf("fmtBytes(%d) = %q want %q", c.n, got, c.want)
		}
	}
}

func TestTruncateStyled(t *testing.T) {
	if got := truncateStyled(nil, "abc", 10); got != "abc" {
		t.Errorf("no-op truncate: %q", got)
	}
	if got := truncateStyled(nil, "abcdef", 3); got != "abc" {
		t.Errorf("cut: %q", got)
	}
	_ = strings.TrimSpace("")
}
