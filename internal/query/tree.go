// Results-tree grouping (add-ui-refactor D5/D7): server-side grouped tree
// nodes for one testRun — per-node counts + verdict mix, children loaded
// lazily one level per request. Grouping keys: suite (parentSuite/suite/
// subSuite composite), behaviors (epic/feature/story), package, file (the
// case's source file), or any single label key (Allure-3-style flexible
// grouping). Label values resolve through the indexed test_labels joins —
// the same machinery the metrics series group_by uses, mirrored here for
// the results plane.
package query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// Tree children caps: the default bound per node expansion (the UI fetches
// summaries first, children on expand), and the hard ceiling a client may
// ask for.
const (
	DefaultTreeChildren = 200
	MaxTreeChildren     = 1000
)

// treeGroupers are the named composite groupings (Allure viewer tabs).
// "file" and any other key are handled separately (single level).
var treeGroupers = map[string][]string{
	"suite":     {"parentSuite", "suite", "subSuite"},
	"behaviors": {"epic", "feature", "story"},
	"package":   {"package"},
}

// TreeOpts is the results-tree request shape.
type TreeOpts struct {
	GroupBy string // suite | behaviors | package | file | <label key>
	Node    string // expansion path of the node to fetch ("" = root)
	Filter  string // RSQL filter over the results grammar (optional)
	Limit   int    // max children returned (default 200)
}

// TreeNode is one child of a tree response: a group node (aggregated
// counters over its subtree, children fetchable via ?node=<path>) or a
// result leaf (the row itself).
type TreeNode struct {
	Type       string       `json:"type"` // "group" | "result"
	Key        string       `json:"key"`  // raw group value ("" = Unknown)
	Name       string       `json:"name"` // display name ("" = Unknown <level>)
	Path       string       `json:"path"` // expansion token for ?node=
	Counters   model.Counts `json:"counters"`
	Expandable bool         `json:"expandable"`
	Result     *ResultItem  `json:"result,omitempty"` // type=result only
}

// TreeResult is one node's response: the node's children (one level), the
// aggregated result count under it, and the cap state.
type TreeResult struct {
	GroupBy       string     `json:"groupBy"`
	Levels        []string   `json:"levels"` // the group keys per depth (file/label keys included)
	Node          string     `json:"node"`   // echoed expansion path ("" = root)
	NodeName      string     `json:"nodeName,omitempty"`
	Children      []TreeNode `json:"children"`
	Truncated     bool       `json:"truncated"`     // children capped at limit
	TotalChildren int        `json:"totalChildren"` // children at this node, pre-cap
	Results       int64      `json:"results"`       // results under this node (post-filter)
}

// treeLevel is one depth of a grouper: a label name, or the result's
// source file.
type treeLevel struct {
	key  string
	file bool
}

// UNKNOWN-LEVEL SKIPPING (openspec add-grouping-settings — Allure
// parity, the user's thrice-given law: "Do not show levels which are
// unknown (same as allure does it, check the source code)"). The
// upstream oracle is the vendored report's own tree builder,
// @allurereport/plugin-api (allure-framework/allure3), file
// packages/plugin-api/src/utils/tree.ts: `byLabels` maps each grouping
// label name to its values and then
// `.filter((layer) => layer.length > 0)` — a level whose label is
// ABSENT is dropped from the result's chain entirely; `createTree`
// then nests the leaf under `parentGroups`, i.e. its NEAREST KNOWN
// ANCESTOR. No "Unknown <level>" node is ever synthesized. We implement
// the same semantics as the per-row EFFECTIVE PATH: the grouper's
// level values with empty entries removed — `groupTree` partitions on
// those paths, so a result missing intermediate labels attaches to its
// nearest known ancestor (or the root) and never creates unknown nodes.
//
// Two DELIBERATE divergences from upstream (fix-round small, stated
// rather than aligned):
//
//  1. PRESENT-BUT-EMPTY label values. Upstream `byLabels` maps a
//     present label with an undefined value to the literal group
//     "__unknown"; we DROP empty values like absent ones. Reason: our
//     label rows are (label, value) pairs with NOT NULL values — an
//     empty string is indistinguishable from "no meaningful level"
//     here, and the user's law is "do not show levels which are
//     unknown": an empty-named group IS an unknown level.
//
//  2. MULTI-VALUED labels. Upstream maps a level to EVERY value of
//     that label (flatMap) and attaches the result under EACH value's
//     group; we take the FIRST (lowest) value only. Reason: one
//     result, one count — our counters stay additive (a result under
//     two sibling groups would double every aggregate in the tree,
//     the metrics seam, and the totals the gates evaluate); the
//     metrics group_by join uses the same first-value rule, so the
//     two surfaces agree.

// resolveTreeGrouper maps group_by to its levels. The CUSTOM hierarchy
// token (custom:<id>, report-v3) needs the project's definitions — see
// resolveCustomTreeGrouper; this pure map stays for the fixed groupers.
func resolveTreeGrouper(groupBy string) ([]treeLevel, *ingest.APIError) {
	switch groupBy {
	case "file":
		return []treeLevel{{key: "file", file: true}}, nil
	case "suite", "behaviors", "package":
		names := treeGroupers[groupBy]
		levels := make([]treeLevel, len(names))
		for i, n := range names {
			levels[i] = treeLevel{key: n}
		}
		return levels, nil
	}
	// Any other key: a single label-key grouper (Allure-3-style flexible).
	// Guard the shape: label names are short identifier-ish strings; a
	// pathological key only ever misses every label (everything lands under
	// Unknown), but bound it anyway so the error surfaces at the API edge.
	if len(groupBy) > 128 || strings.ContainsAny(groupBy, "\"'\\\x00") {
		return nil, &ingest.APIError{Status: 400, Code: "bad-group-by",
			Message: fmt.Sprintf("invalid group_by %q (want suite | behaviors | package | file | a label key)", groupBy)}
	}
	return []treeLevel{{key: groupBy}}, nil
}

// resolveCustomTreeGrouper resolves a custom:<id> group_by to its
// label-key levels (report-v3 custom hierarchies). Unknown id (or a
// definition that no longer passes its own write-time shape) → the same
// honest 400 the fixed groupers give a bad key. The unknown-level SKIP
// law applies per level for free: groupTree partitions on EFFECTIVE
// paths (empty level values dropped), so a result missing a mid-level
// key attaches to its nearest known ancestor — no "Unknown <level>"
// nodes, exactly like the built-in composites.
func (s *Service) resolveCustomTreeGrouper(ctx context.Context, org, project, gb string) ([]treeLevel, *ingest.APIError) {
	bad := &ingest.APIError{Status: 400, Code: "bad-group-by",
		Message: fmt.Sprintf("invalid group_by %q (unknown custom hierarchy)", gb)}
	id, ok := parseCustomGroupingToken(gb)
	if !ok {
		return nil, bad
	}
	customs, aerr := s.ListCustomGroupings(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	for _, c := range customs {
		if c.ID != id {
			continue
		}
		// defense in depth: the KV shape is validated at write, but a
		// hand-edited/stale row must 400 cleanly, never build a junk tree
		if ve := validateCustomGroupings([]CustomGrouping{c}); ve != nil {
			return nil, bad
		}
		levels := make([]treeLevel, len(c.Levels))
		for i, k := range c.Levels {
			levels[i] = treeLevel{key: k}
		}
		return levels, nil
	}
	return nil, bad
}

// --- node path codec -----------------------------------------------------------
//
// A node path is the group VALUES down the chain, "/"-joined with per-value
// escaping (backslash and slash) so values containing the separator stay
// unambiguous. The client treats it as opaque: echo the path a response
// handed you.

func encodeTreePath(vals []string) string {
	esc := make([]string, len(vals))
	for i, v := range vals {
		if v == "" {
			esc[i] = `\e` // empty segment: distinguishable from "no segment" (root)
			continue
		}
		r := strings.ReplaceAll(v, `\`, `\\`)
		r = strings.ReplaceAll(r, `/`, `\/`)
		esc[i] = r
	}
	return strings.Join(esc, "/")
}

var errBadNodePath = errors.New("malformed node path")

func decodeTreePath(p string) ([]string, error) {
	if p == "" {
		return nil, nil
	}
	var vals []string
	var cur strings.Builder
	escaped := false
	for _, c := range p {
		if escaped {
			switch c {
			case '\\', '/':
				cur.WriteRune(c)
			case 'e': // \e encodes an empty segment (Unknown groups)
			default:
				return nil, fmt.Errorf("%w: dangling escape before %q", errBadNodePath, string(c))
			}
			escaped = false
			continue
		}
		switch c {
		case '\\':
			escaped = true
		case '/':
			vals = append(vals, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(c)
		}
	}
	if escaped {
		return nil, fmt.Errorf("%w: trailing escape", errBadNodePath)
	}
	return append(vals, cur.String()), nil
}

// --- grouping engine ------------------------------------------------------------

// treeRow is one latest-attempt result with its resolved group values.
type treeRow struct {
	item   ResultItem
	values []string // one value per level ("" = absent)
}

// effPath is the row's EFFECTIVE PATH (the unknown-skip law, above):
// level values with empty entries dropped, order preserved. A result
// missing intermediate labels chains directly under its nearest known
// ancestor — never an "Unknown" node.
func (r treeRow) effPath() []string {
	out := make([]string, 0, len(r.values))
	for _, v := range r.values {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

// groupTree partitions rows under the requested node and builds one
// level of children. rows arrive in seq order (leaf order is ingest
// order). The node is a chain of GROUP VALUES (an effective-path
// prefix — every segment non-empty by construction); children at a
// node are the next distinct path segment (groups, key ascending)
// followed by the rows whose path ENDS at the node (result leaves, seq
// order) — the upstream tree mixes leaves and subgroups at one node
// exactly this way (root.leaves + root.groups).
func groupTree(levels []treeLevel, rows []treeRow, node []string, limit int, gb string) (*TreeResult, error) {
	if len(node) > len(levels) {
		return nil, fmt.Errorf("%w: node deeper (%d) than the grouper's %d levels",
			errBadNodePath, len(node), len(levels))
	}
	// Rows under the requested node (prefix match on effective paths).
	matching := make([]treeRow, 0, len(rows))
	for _, r := range rows {
		p := r.effPath()
		if len(p) < len(node) {
			continue
		}
		ok := true
		for i, nv := range node {
			if p[i] != nv {
				ok = false
				break
			}
		}
		if ok {
			matching = append(matching, r)
		}
	}
	res := &TreeResult{GroupBy: gb, Node: encodeTreePath(node), Children: []TreeNode{},
		Levels: make([]string, len(levels))}
	for i, lv := range levels {
		res.Levels[i] = lv.key
	}
	if len(node) > 0 {
		res.NodeName = node[len(node)-1]
	}
	counts := func(rows []treeRow) model.Counts {
		var c model.Counts
		for _, r := range rows {
			switch r.item.Status {
			case "passed":
				c.Passed++
			case "failed":
				c.Failed++
			case "broken":
				c.Broken++
			case "skipped":
				c.Skipped++
			default:
				c.Unknown++
			}
			if r.item.Flaky {
				c.Flaky++
			}
			c.Total++
		}
		return c
	}
	res.Results = int64(len(matching))

	// Group children: the next distinct effective-path segment. Keys are
	// non-empty by construction (no Unknown bucket, no empty-last sort).
	depth := len(node)
	type bucket struct {
		key  string
		rows []treeRow
	}
	buckets := map[string]*bucket{}
	var order []string
	leaves := make([]treeRow, 0, len(matching))
	for _, r := range matching {
		p := r.effPath()
		if len(p) == depth {
			leaves = append(leaves, r) // path ends here: the nearest known ancestor
			continue
		}
		k := p[depth]
		b, ok := buckets[k]
		if !ok {
			b = &bucket{key: k}
			buckets[k] = b
			order = append(order, k)
		}
		b.rows = append(b.rows, r)
	}
	sort.Strings(order) // deterministic: key ascending
	for _, k := range order {
		if len(res.Children) == limit {
			res.Truncated = true
			break
		}
		b := buckets[k]
		res.Children = append(res.Children, TreeNode{
			Type: "group", Key: b.key, Name: b.key,
			Path:       encodeTreePath(append(append([]string{}, node...), b.key)),
			Counters:   counts(b.rows),
			Expandable: true,
		})
	}
	// Leaf children follow the groups (seq = ingest order), under the
	// same cap — a node whose children are all leaves answers exactly
	// the old leaf level, one level earlier when intermediates drop.
	for _, r := range leaves {
		if len(res.Children) == limit {
			res.Truncated = true
			break
		}
		res.Children = append(res.Children, TreeNode{
			Type: "result", Name: r.item.Name, Path: res.Node,
			Counters: counts([]treeRow{r}), Result: &r.item,
		})
	}
	res.TotalChildren = len(order) + len(leaves)
	return res, nil
}

// ResultsTree serves GET /testruns/{l}/results/tree: one level of the
// grouped tree (root without ?node=), over the testRun's LATEST attempts
// (retries stay per-result detail, matching the viewer tree) after any
// RSQL filter.
func (s *Service) ResultsTree(ctx context.Context, org, project, testRun string, o TreeOpts) (*TreeResult, *ingest.APIError) {
	gb := strings.TrimSpace(o.GroupBy)
	if gb == "" {
		return nil, &ingest.APIError{Status: 400, Code: "bad-group-by",
			Message: "group_by selects the tree grouping (suite | behaviors | package | file | any label key)"}
	}
	var levels []treeLevel
	var aerr *ingest.APIError
	if _, custom := parseCustomGroupingToken(gb); custom {
		levels, aerr = s.resolveCustomTreeGrouper(ctx, org, project, gb)
	} else {
		levels, aerr = resolveTreeGrouper(gb)
	}
	if aerr != nil {
		return nil, aerr
	}
	node, nerr := decodeTreePath(o.Node)
	if nerr != nil {
		return nil, &ingest.APIError{Status: 400, Code: "bad-node",
			Message: "invalid node path: " + nerr.Error()}
	}
	if len(node) > len(levels) {
		return nil, &ingest.APIError{Status: 400, Code: "bad-node",
			Message: fmt.Sprintf("node path has %d segments but group_by=%s has %d levels", len(node), gb, len(levels))}
	}
	if o.Limit <= 0 {
		o.Limit = DefaultTreeChildren
	}
	if o.Limit > MaxTreeChildren {
		o.Limit = MaxTreeChildren
	}

	// Existence + ownership: the clean 404 before any grouping work
	// (mirrors ListResults) — and an invisible run is a missing run
	// (slice 3). A VIRTUAL scope folds both into RunVisible (member set +
	// predicate + per-member boundary in one query).
	var one int
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	if sc.virtual != nil {
		if ok, rerr := s.RunVisible(ctx, org, project, testRun); rerr != nil {
			return nil, rerr
		} else if !ok {
			return nil, notFound("test run", testRun)
		}
	} else {
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT 1 FROM testruns WHERE id = ? AND project_id = ? AND hidden = 0`), testRun, project).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("test run", testRun)
		}
		if err != nil {
			return nil, s.internalQ(err)
		}
		if vis, vaerr := s.visibility(ctx, org, project); vaerr != nil {
			return nil, vaerr
		} else if vis.Active() {
			if ok, rerr := s.RunVisible(ctx, org, project, testRun); rerr != nil {
				return nil, rerr
			} else if !ok {
				return nil, notFound("test run", testRun)
			}
		}
	}
	_ = one

	// The tree inherits the boundary twice-over: the results WHERE seam
	// (s.resultsWhere ANDs the visibility fragment) and the run-existence
	// 404 above — a tree over an invisible run is a missing tree.
	// The explicit filter keeps the results grammar; the boundary rides
	// resultsWhere's own fragment (its AST is testRun RSQL).
	ast, aerr := parseFilterAST(ListOpts{Filter: o.Filter})
	if aerr != nil {
		return nil, aerr
	}
	where, args, aerr := s.resultsWhere(ctx, org, project, testRun, ast, false)
	if aerr != nil {
		return nil, aerr
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		"SELECT "+resultCols+" FROM test_results r JOIN testruns l ON l.id = r.testrun_id WHERE "+where+
			" AND r.is_latest = 1 ORDER BY r.seq"), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var items []ResultItem
	for rows.Next() {
		it, err := scanResultInto(rows, nil)
		if err != nil {
			return nil, s.internalQ(err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}

	// Label values for the grouper's label levels, one indexed read per
	// name set (mirrors the metrics group_by label join; the file level
	// reads the result's own source filename).
	labelNames := make([]string, 0, len(levels))
	for _, lv := range levels {
		if !lv.file {
			labelNames = append(labelNames, lv.key)
		}
	}
	labels := map[string]map[string]string{} // result id -> name -> first value
	if len(labelNames) > 0 {
		ph := make([]string, len(labelNames))
		largs := make([]any, 0, len(labelNames)+1)
		largs = append(largs, testRun)
		for i, n := range labelNames {
			ph[i] = "?"
			largs = append(largs, n)
		}
		lrows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
			SELECT l.result_id, l.name, l.value
			FROM test_labels l JOIN test_results r ON r.id = l.result_id
			WHERE r.testrun_id = ? AND r.is_latest = 1 AND l.name IN (`+
			strings.Join(ph, ",")+`) ORDER BY l.result_id, l.name, l.value`), largs...)
		if err != nil {
			return nil, s.internalQ(err)
		}
		defer func() { _ = lrows.Close() }()
		for lrows.Next() {
			var rid, name, value string
			if err := lrows.Scan(&rid, &name, &value); err != nil {
				return nil, s.internalQ(err)
			}
			m := labels[rid]
			if m == nil {
				m = map[string]string{}
				labels[rid] = m
			}
			if _, dup := m[name]; !dup { // first (lowest) value wins — one result, one count
				m[name] = value
			}
		}
		if err := lrows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
	}

	trows := make([]treeRow, 0, len(items))
	for _, it := range items {
		tr := treeRow{item: it, values: make([]string, len(levels))}
		for i, lv := range levels {
			if lv.file {
				tr.values[i] = it.Filename
			} else {
				tr.values[i] = labels[it.ID][lv.key]
			}
		}
		trows = append(trows, tr)
	}

	// A node that matches nothing under the current (filtered) set is a
	// miss: the client refetches from the root when its filter moves.
	// The match rides EFFECTIVE PATHS (the unknown-skip law) — the node
	// is a chain of real group values, so a prefix test is exact.
	hasPrefix := func(vals []string) bool {
		for i, nv := range node {
			if vals[i] != nv {
				return false
			}
		}
		return true
	}
	found := false
	for _, r := range trows {
		p := r.effPath()
		if len(p) >= len(node) && hasPrefix(p) {
			found = true
			break
		}
	}
	if !found {
		return nil, &ingest.APIError{Status: 404, Code: "tree-node-not-found",
			Message:  fmt.Sprintf("node %q matches no results under group_by=%s with this filter", o.Node, gb),
			Guidance: "refetch the root without ?node= when the filter changes"}
	}

	res, err := groupTree(levels, trows, node, o.Limit, gb)
	if err != nil {
		return nil, &ingest.APIError{Status: 400, Code: "bad-node", Message: err.Error()}
	}
	return res, nil
}
