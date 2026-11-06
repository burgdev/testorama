package main

// model.go — the Open Test Reporting report tree (both flavors,
// schema 0.2.0), ported from the oracle implementation (allure3's
// open-test-reporting reader, PR #1117):
//
//   - HIERARCHICAL: root <e:execution> carries <h:root> nodes, each
//     with name/start/duration attributes and nested <h:child> nodes.
//   - EVENT-BASED: root <e:events> carries started/reported/finished
//     events; nodes are reconstructed by linking started events to
//     their parents (parentId), with cycle-breaking at the edge that
//     would close a cycle.
//
// Node info elements (metadata/sources/attachments/result) arrive from
// the CORE namespace on every node kind (direct children in the
// hierarchical flavor; accumulated across events in the event-based
// flavor).
//
// Timing: ISO-8601 datetimes; the hierarchical duration attribute is
// an ISO-8601 duration (PnYnMnDTnHnMnS — years/months anchored at the
// node's start when present).

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// defaultTestName matches the oracle's fallback for nameless nodes.
const defaultTestName = "Default Test Name"

// statusByOutcome maps core Status values to allure statuses.
var statusByOutcome = map[string]string{
	"SUCCESSFUL": "passed",
	"FAILED":     "failed",
	"ERRORED":    "broken",
	"SKIPPED":    "skipped",
	"ABORTED":    "skipped",
}

// reportNode is one node of the reconstructed hierarchy.
type reportNode struct {
	Name     string
	Start    int64 // unix ms (0 = absent)
	Stop     int64
	Duration int64
	Info     []*element
	Children []*reportNode
}

// resultElement returns the LAST core result element (later wins).
func resultElement(n *reportNode) *element {
	var last *element
	for _, e := range n.Info {
		if e.Namespace == nsCore && e.Name == "result" {
			last = e
		}
	}
	return last
}

// nodeStatus maps the node's result status (unknown → "unknown").
func nodeStatus(n *reportNode) string {
	res := resultElement(n)
	if res == nil {
		return "unknown"
	}
	if s, ok := statusByOutcome[res.attr("status")]; ok {
		return s
	}
	return "unknown"
}

// timeLayoutRe accepts ISO-8601 datetimes with optional fraction and
// mandatory zone (Z or ±HH:MM) — the oracle's validator.
var timeLayoutRe = regexp.MustCompile(`^\d{4,}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})?$`)

// parseISOTime parses one ISO-8601 datetime (0 when invalid).
func parseISOTime(v string) int64 {
	v = strings.TrimSpace(v)
	if v == "" || !timeLayoutRe.MatchString(v) {
		return 0
	}
	t, err := time.Parse(time.RFC3339Nano, v)
	if err != nil {
		return 0
	}
	return t.UnixMilli()
}

// durationRe matches ISO-8601 durations (PnYnMnDTnHnMn(.f)S).
var durationRe = regexp.MustCompile(`^(-)?P(?:(\d+)Y)?(?:(\d+)M)?(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+(?:\.\d+)?)S)?)?$`)

// durationMillis parses an ISO-8601 duration anchored at startMs
// (years/months walk a calendar; 0 anchor = epoch). 0,ok=false for
// empty/garbage durations — matching the oracle's strictness (a
// duration with no components at all is invalid).
func durationMillis(v string, startMs int64) (int64, bool) {
	m := durationRe.FindStringSubmatch(v)
	if m == nil {
		return 0, false
	}
	comps := m[2:]
	any := false
	hasT := strings.Contains(v, "T")
	anyAfterT := false
	for i, c := range comps {
		if c != "" {
			any = true
			if i >= 3 { // H/M/S positions
				anyAfterT = true
			}
		}
	}
	if !any || (hasT && !anyAfterT) {
		return 0, false
	}
	sign := 1
	if m[1] == "-" {
		sign = -1
	}
	years, _ := strconv.Atoi(orZero(comps[0]))
	months, _ := strconv.Atoi(orZero(comps[1]))
	days, _ := strconv.Atoi(orZero(comps[2]))
	hours, _ := strconv.Atoi(orZero(comps[3]))
	minutes, _ := strconv.Atoi(orZero(comps[4]))
	seconds, _ := strconv.ParseFloat(orZero(comps[5]), 64)
	// Calendar (Y/M) durations need a start anchor to walk a calendar
	// against; the oracle refuses them when the node carries no start.
	if startMs == 0 && (years != 0 || months != 0) {
		return 0, false
	}

	anchor := time.UnixMilli(startMs).UTC()
	end := anchor
	if years != 0 || months != 0 {
		day := end.Day()
		end = time.Date(end.Year()+sign*years, end.Month()+time.Month(sign*months), 1,
			end.Hour(), end.Minute(), end.Second(), end.Nanosecond(), time.UTC)
		lastDay := time.Date(end.Year(), end.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		end = end.AddDate(0, 0, minInt(day, lastDay)-1)
	}
	ms := end.Sub(anchor).Milliseconds()
	calendarSeconds := (days*24+hours)*3600 + minutes*60
	ms += int64(float64(calendarSeconds)*1000*float64(sign)) + int64(seconds*1000*float64(sign))
	return ms, true
}

func orZero(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// reportNodes reconstructs the tree from whichever flavor the root is
// (nil when the root is neither — detection's answer).
func reportNodes(root *element) []*reportNode {
	if root.Namespace == nsEvents && root.Name == "events" {
		return eventNodes(root)
	}
	if root.Namespace == nsHierarchy && root.Name == "execution" {
		var out []*reportNode
		for _, r := range root.kids("root", nsHierarchy) {
			out = append(out, hierarchyNode(r))
		}
		return out
	}
	return nil
}

// hierarchyNode builds one node from an <h:root>/<h:child> element.
func hierarchyNode(e *element) *reportNode {
	n := &reportNode{Name: e.attr("name")}
	if n.Name == "" {
		n.Name = defaultTestName
	}
	n.Start = parseISOTime(e.attr("start"))
	if d, ok := durationMillis(e.attr("duration"), n.Start); ok {
		n.Duration = d
		// stop derives from duration only when a START anchors it (the
		// oracle emits stop=undefined for startless nodes — never a
		// 1970-epoch stop).
		if n.Start != 0 {
			n.Stop = n.Start + d
		}
	}
	n.Info = e.Children
	for _, c := range e.kids("child", nsHierarchy) {
		n.Children = append(n.Children, hierarchyNode(c))
	}
	return n
}

// eventNodes reconstructs the tree from started/reported/finished
// events: started creates nodes (id, name, time, parentId), every
// event's core children accumulate as node info, finished sets stop.
// Parent links that would close a cycle are broken at that edge.
func eventNodes(root *element) []*reportNode {
	var events []*element
	for _, e := range root.Children {
		if e.Namespace != nsEvents {
			continue
		}
		switch e.Name {
		case "started", "reported", "finished":
			events = append(events, e)
		}
	}
	nodes := map[string]*reportNode{}
	parents := map[string]string{}
	for _, e := range events {
		if e.Name != "started" {
			continue
		}
		id := e.attr("id")
		if id == "" {
			continue
		}
		if _, dup := nodes[id]; dup {
			continue
		}
		name := e.attr("name")
		if name == "" {
			name = defaultTestName
		}
		nodes[id] = &reportNode{Name: name, Start: parseISOTime(e.attr("time"))}
		if pid := e.attr("parentId"); pid != "" {
			parents[id] = pid
		}
	}
	for _, e := range events {
		id := e.attr("id")
		node, ok := nodes[id]
		if !ok {
			continue
		}
		node.Info = append(node.Info, e.Children...)
		if e.Name == "finished" {
			if t := parseISOTime(e.attr("time")); t != 0 {
				node.Stop = t
				if node.Start != 0 {
					node.Duration = t - node.Start
				}
			}
		}
	}
	// Link parents, breaking cycles at the closing edge.
	var roots []*reportNode
	linked := map[*reportNode]*reportNode{}
	for id, node := range nodes {
		parent := nodes[parents[id]]
		ancestor := parent
		for ancestor != nil && ancestor != node {
			ancestor = linked[ancestor]
		}
		if parent == nil || ancestor == node {
			roots = append(roots, node)
		} else {
			parent.Children = append(parent.Children, node)
			linked[node] = parent
		}
	}
	// Deterministic order: document order of the started events.
	var out []*reportNode
	for _, e := range events {
		if e.Name != "started" {
			continue
		}
		if n := nodes[e.attr("id")]; n != nil {
			out = append(out, n)
		}
	}
	// roots in started order (children attached by linkage above).
	var ordered []*reportNode
	rootSet := map[*reportNode]bool{}
	for _, n := range roots {
		rootSet[n] = true
	}
	for _, n := range out {
		if rootSet[n] {
			ordered = append(ordered, n)
		}
	}
	return ordered
}

var _ = fmt.Sprintf
