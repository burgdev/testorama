// steps.go — the result detail's steps tree: the three stage groups
// (SET UP / TEST BODY / TEAR DOWN) as collapsible roots, steps nested
// under them, attachments folded in as leaf rows (the synthesizer's
// exact node shape), per-step status icons, parameters, and the result's
// error block + history strip. The tree renders as a flat, scrollable
// list of visible rows — one cursor over rows, enter/space toggles,
// o opens attachments.
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// stage names for the three groups.
const (
	stageSetup    = "SET UP"
	stageBody     = "TEST BODY"
	stageTeardown = "TEAR DOWN"
)

// nodeKind tags one flattened tree row.
type nodeKind int

const (
	nodeGroup nodeKind = iota // stage group header (SET UP / TEST BODY / …)
	nodeStep
	nodeAttachment
	nodeMeta // metadata / parameter / error rows outside the tree
)

// treeNode is one row in the flattened tree.
type treeNode struct {
	kind     nodeKind
	label    string
	step     *stepNode   // step rows
	att      *attMeta    // attachment rows
	children []*treeNode // group/step rows
	expanded bool        // group/step rows
	depth    int
	// status is the row's verdict coloring (groups derive theirs from
	// their subtree's worst status).
	status string
}

// worstStatus derives a group's rollup status: failed > broken > unknown
// > skipped > passed (the failure-first law the verdicts use).
func worstStatus(sts []string) string {
	rank := map[string]int{"failed": 5, "broken": 4, "unknown": 3, "skipped": 2, "passed": 1}
	best := ""
	for _, s := range sts {
		if rank[s] > rank[best] {
			best = s
		}
	}
	return best
}

// subtreeStatus collects a node subtree's step statuses.
func subtreeStatus(n *treeNode) string {
	var sts []string
	var walk func(*treeNode)
	walk = func(x *treeNode) {
		if x.kind == nodeStep && x.step != nil {
			sts = append(sts, x.step.Status)
		}
		for _, c := range x.children {
			walk(c)
		}
	}
	walk(n)
	return worstStatus(sts)
}

// buildStepNodes converts one step list into tree nodes (default
// expanded to depth 2 — the first level of nesting shows, deep trees
// collapse).
func buildStepNodes(steps []stepNode, depth int) []*treeNode {
	out := make([]*treeNode, 0, len(steps))
	for i := range steps {
		s := &steps[i]
		if s.IsAttachment() {
			att := *s.Link
			// Labels are server strings sanitized at the tree boundary
			// (run-5): step/attachment names render raw into the frame.
			out = append(out, &treeNode{kind: nodeAttachment, label: sanitizeText(att.DisplayName()), att: &att, depth: depth})
			continue
		}
		n := &treeNode{kind: nodeStep, label: sanitizeText(s.Name), step: s, status: s.Status, depth: depth,
			expanded: depth < 2}
		n.children = buildStepNodes(s.Steps, depth+1)
		out = append(out, n)
	}
	return out
}

// stepTree is the flattened result-detail tree.
type stepTree struct {
	roots  []*treeNode
	flat   []*treeNode // visible rows (recomputed on every toggle)
	cursor int
}

// newStepTree builds the three-group tree from the detail document.
// Empty groups render as a dim single row (honest absence, not hidden).
func newStepTree(doc *resultDetailDoc) *stepTree {
	t := &stepTree{}
	mkGroup := func(name string, steps []stepNode, empty string) *treeNode {
		g := &treeNode{kind: nodeGroup, label: name, expanded: true, depth: 0}
		if len(steps) == 0 {
			g.children = []*treeNode{{kind: nodeMeta, label: empty, depth: 1}}
		} else {
			g.children = buildStepNodes(steps, 1)
		}
		g.status = subtreeStatus(g)
		return g
	}
	t.roots = []*treeNode{
		mkGroup(stageSetup, doc.Setup, "no before-stages recorded"),
		mkGroup(stageBody, doc.Steps, "no steps recorded"),
		mkGroup(stageTeardown, doc.Teardown, "no after-stages recorded"),
	}
	// Result-level attachments ride as a fourth group (step-level ones
	// are already folded into their steps).
	if len(doc.Attachments) > 0 {
		g := &treeNode{kind: nodeGroup, label: "ATTACHMENTS", expanded: true, depth: 0}
		for i := range doc.Attachments {
			att := doc.Attachments[i].Link
			g.children = append(g.children, &treeNode{kind: nodeAttachment,
				label: sanitizeText(att.DisplayName()), att: &att, depth: 1})
		}
		t.roots = append(t.roots, g)
	}
	t.reflatten()
	return t
}

// reflatten rebuilds the visible-rows slice from the expansion state.
func (t *stepTree) reflatten() {
	t.flat = t.flat[:0]
	var walk func(nodes []*treeNode)
	walk = func(nodes []*treeNode) {
		for _, n := range nodes {
			t.flat = append(t.flat, n)
			if (n.kind == nodeGroup || n.kind == nodeStep) && n.expanded {
				walk(n.children)
			}
		}
	}
	walk(t.roots)
	if t.cursor >= len(t.flat) {
		t.cursor = maxInt(len(t.flat)-1, 0)
	}
	if t.cursor < 0 {
		t.cursor = 0
	}
}

// toggle expands/collapses the row under the cursor (steps and groups;
// a group whose only child is the honest-absence placeholder never
// toggles — there is nothing to hide).
func (t *stepTree) toggle() {
	n := t.selected()
	if n == nil || (n.kind != nodeGroup && n.kind != nodeStep) || len(n.children) == 0 {
		return
	}
	if n.kind == nodeGroup && len(n.children) == 1 && n.children[0].kind == nodeMeta {
		return
	}
	n.expanded = !n.expanded
	t.reflatten()
}

// toggleAt toggles one arbitrary node (mouse clicks).
func (t *stepTree) toggleAt(i int) {
	t.cursor = i
	t.toggle()
}

// selected is the row under the cursor.
func (t *stepTree) selected() *treeNode {
	if t.cursor < 0 || t.cursor >= len(t.flat) {
		return nil
	}
	return t.flat[t.cursor]
}

// selectedAttachment is the attachment row under the cursor (nil unless
// the cursor sits on an attachment row).
func (t *stepTree) selectedAttachment() *attMeta {
	if n := t.selected(); n != nil && n.kind == nodeAttachment {
		return n.att
	}
	return nil
}

// expandAll / collapseAll set every step node (groups stay open — they
// are the tree's skeleton).
func (t *stepTree) expandAll(v bool) {
	var walk func(nodes []*treeNode)
	walk = func(nodes []*treeNode) {
		for _, n := range nodes {
			if n.kind == nodeStep && len(n.children) > 0 {
				n.expanded = v
			}
			walk(n.children)
		}
	}
	walk(t.roots)
	t.reflatten()
}

// filterRows keeps rows whose label/status matches q (case-insensitive);
// groups stay when any child matches. Returns the new flat slice without
// mutating expansion (a view filter, not a tree edit).
func (t *stepTree) filterRows(q string) []*treeNode {
	if q == "" {
		return t.flat
	}
	ql := strings.ToLower(q)
	var out []*treeNode
	var walk func(nodes []*treeNode, keep bool)
	walk = func(nodes []*treeNode, keep bool) {
		for _, n := range nodes {
			match := keep || strings.Contains(strings.ToLower(n.label), ql) ||
				strings.Contains(strings.ToLower(n.status), ql)
			if match {
				out = append(out, n)
			}
			if n.expanded || match {
				walk(n.children, match)
			}
		}
	}
	walk(t.roots, false)
	return out
}

// render draws the tree rows; width caps labels; sel is the cursor index
// for the selection marker; theme colors icons by status.
func (t *stepTree) render(m *Model, width, height, scroll int) []string {
	rows := make([]string, 0, len(t.flat))
	for i, n := range t.flat {
		marker := "  "
		if i == t.cursor {
			// ❯ = the cursor; ▸/▾ stays the EXPAND marker (two triangles
			// of the same glyph read as one duplicated marker)
			marker = m.theme.accent.Render("❯ ")
		}
		var line string
		indent := strings.Repeat("  ", n.depth)
		switch n.kind {
		case nodeGroup:
			tw := "▾"
			if !n.expanded {
				tw = "▸"
			}
			icon := statusSymbolStyled(m, n.status)
			line = indent + m.theme.bold.Render(tw+" "+n.label) + "  " + icon +
				m.theme.dim.Render(groupSummary(n))
		case nodeStep:
			tw := "·"
			if len(n.children) > 0 {
				tw = "▾"
				if !n.expanded {
					tw = "▸"
				}
			}
			icon := statusSymbolStyled(m, n.step.Status)
			dur := ""
			if n.step.Duration > 0 {
				dur = " " + m.theme.dim.Render(fmtDur(n.step.Duration))
			} else if n.step.StopMs > n.step.StartMs {
				dur = " " + m.theme.dim.Render(fmtDur(n.step.StopMs-n.step.StartMs))
			}
			params := ""
			if len(n.step.Parameters) > 0 {
				var ps []string
				for _, p := range n.step.Parameters {
					ps = append(ps, sanitizeText(p.Name)+"="+sanitizeText(p.Value))
				}
				params = " " + m.theme.dim.Render("["+strings.Join(ps, ", ")+"]")
			}
			line = indent + tw + " " + icon + " " + n.label + dur + params
		case nodeAttachment:
			size := ""
			if n.att != nil {
				size = fmt.Sprintf(" (%s, %s)", n.att.ContentType, fmtBytes(n.att.ContentLength))
				if n.att.Missed {
					size += " " + m.theme.failed.Render("pruned")
				}
			}
			line = indent + "📎 " + m.theme.accent.Render(n.label) + m.theme.dim.Render(size) +
				" " + m.theme.keyHint.Render("o open")
		default: // nodeMeta — the honest-absence rows
			line = indent + m.theme.dim.Render(n.label)
		}
		line = marker + line
		if i == t.cursor {
			line = m.cursorRowWash(line, width)
		}
		rows = append(rows, truncateStyled(m, line, width))
	}
	// window by scroll
	if scroll > 0 && scroll < len(rows) {
		rows = rows[scroll:]
	}
	if len(rows) > height {
		rows = rows[:height]
	}
	return rows
}

// groupSummary is the group's compact rollup (n steps · worst status).
func groupSummary(n *treeNode) string {
	steps := 0
	atts := 0
	var walk func(*treeNode)
	walk = func(x *treeNode) {
		if x.kind == nodeStep {
			steps++
		}
		if x.kind == nodeAttachment {
			atts++
		}
		for _, c := range x.children {
			walk(c)
		}
	}
	walk(n)
	plural := func(n int, word string) string {
		if n == 1 {
			return "1 " + word
		}
		return fmt.Sprintf("%d %ss", n, word)
	}
	parts := []string{plural(steps, "step")}
	if atts > 0 {
		parts = append(parts, plural(atts, "attachment"))
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

// fmtBytes renders byte counts humanly.
func fmtBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1fMB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1fkB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}

// statusSymbolStyled renders the status icon in its token color (the
// overlay/legend symbol set — the same glyphs everywhere).
func statusSymbolStyled(m *Model, status string) string {
	icon := statusSymbol(status)
	switch strings.ToLower(status) {
	case "passed":
		return m.theme.passed.Render(icon)
	case "failed":
		return m.theme.failed.Render(icon)
	case "broken":
		return m.theme.broken.Render(icon)
	case "skipped":
		return m.theme.skipped.Render(icon)
	case "unknown":
		return m.theme.unknown.Render(icon)
	default:
		return m.theme.dim.Render(icon)
	}
}

// statusSymbol is the coherent status glyph set (✓ ✗ ✱ ↷ ?).
func statusSymbol(status string) string {
	switch strings.ToLower(status) {
	case "passed":
		return "✓"
	case "failed":
		return "✗"
	case "broken":
		return "✱"
	case "skipped":
		return "↷"
	case "unknown":
		return "?"
	default:
		return "·"
	}
}

// truncateStyled cuts a styled line to width cells (best-effort: the
// callers pass widths with slack; this only guards wrap blowups on very
// narrow terminals by cutting runes).
//
// Escape-boundary guards (run-5 fix round): (1) the frame BELT — a
// styled line may carry only lipgloss's own CSI-SGR sequences, so any
// other escape or raw control byte inside the line (a sink that forgot
// its brace) is dropped BEFORE anything else; (2) a rune-cut can still
// split an SGR mid-sequence — a dangling partial escape at the cut edge
// never reaches the output buffer (the wash layer re-arms resets).
func truncateStyled(_ *Model, s string, w int) string {
	s = sanitizeStyled(s)
	if lipgloss.Width(s) <= w {
		return s
	}
	// WIDTH-aware, not rune-aware (2.9): wide glyphs (📎 …) count 2
	// cells but 1 rune — a rune-cut left rows 1-2 cells over, pushing
	// the right border past the corner column (the detached-corner
	// defect). Trim until the MEASURED width fits.
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r)) > w {
		r = r[:len(r)-1]
	}
	out := string(r)
	if i := strings.LastIndexByte(out, 0x1b); i >= 0 {
		if !styledEscapeComplete(out[i:]) {
			out = out[:i]
		}
	}
	return out
}

// sanitizeStyled passes ONLY complete CSI-SGR sequences (lipgloss's
// own styling) and printable text; every other escape sequence
// (OSC/DCS/APC/charset/private CSI) and every raw control byte is
// dropped. Deliberately stricter than sanitizeText: by the time a line
// is styled, legitimate ESC bytes can only be SGR.
func sanitizeStyled(s string) string {
	clean := true
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c == 0x7f {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		c := s[i]
		if c != 0x1b {
			if c >= 0x20 && c != 0x7f {
				b.WriteByte(c)
			}
			i++
			continue
		}
		// ESC: keep ONLY complete CSI-SGR sequences
		if i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && s[j] >= 0x20 && s[j] <= 0x3f {
				j++
			}
			if j < len(s) && s[j] >= 0x40 && s[j] <= 0x7e {
				if s[j] == 'm' {
					b.WriteString(s[i : j+1]) // SGR — keep
				}
				i = j + 1
				continue
			}
			i = j // dangling CSI — drop what is parseable
			continue
		}
		i = skipEscape(s, i+1) // any other escape — consume, drop
	}
	return b.String()
}

// styledEscapeComplete reports whether the escape sequence starting at
// s[0] (an ESC byte) is COMPLETE within s. Styled lines carry only
// lipgloss SGR (CSI …m) sequences; a trailing ESC-introduced fragment
// without its final byte is a cut artifact.
func styledEscapeComplete(s string) bool {
	if len(s) < 2 {
		return false
	}
	if s[1] != '[' {
		return true // non-CSI escapes are two-byte and always complete here
	}
	i := 2
	for i < len(s) && s[i] >= 0x20 && s[i] <= 0x3f {
		i++
	}
	return i < len(s) && s[i] >= 0x40 && s[i] <= 0x7e
}
