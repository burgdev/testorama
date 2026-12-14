// Package notify is the people-facing notification ROUTER (openspec:
// add-notifications, slice 2). It tails the canonical event_outbox,
// matches events against subscriptions (per user/group/project, with a
// simple predicate), batches per the digest mode, honours quiet hours +
// mute, and pushes each routed notification to a CHANNEL PLUGIN via a
// Deliverer. Core carries zero channel logic — email/Slack/Teams are
// first-party plugins (the plugin-first principle).
package notify

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Predicate is a single comparison over an event's payload: "<field> <op>
// <value>". An empty predicate matches everything. Fields resolve against
// the payload top level first, then its "counters" sub-map — so both
// "verdict != passed" and "newFails > 0" work on a testrun.finished
// payload ({verdict, reason, counters:{newFails,…}}).
//
// This is deliberately a ONE-comparison grammar, not an expression
// language: the spec's examples are single predicates, and a closed,
// un-nestable form is auditable and cannot smuggle logic. Compound needs
// are met by declaring multiple subscriptions.
type Predicate struct {
	raw   string
	field string
	op    string
	value string
}

// predicateOps is the operator vocabulary, scanned longest-first: the
// two-character ops (>=, <=, ==, !=) MUST precede the one-character
// ops (> <) or "a >= b" would mis-parse as ">" with value "= b".
// ParsePredicate returns the FIRST op (in this order) present anywhere
// in the string — deterministic by construction, not by input.
var predicateOps = []string{"!=", ">=", "<=", "==", ">", "<"}

// ParsePredicate parses a predicate string. The empty string is the
// always-match predicate (zero value).
func ParsePredicate(s string) (Predicate, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Predicate{}, nil
	}
	for _, op := range predicateOps {
		if i := strings.Index(s, op); i >= 0 {
			field := strings.TrimSpace(s[:i])
			value := strings.TrimSpace(s[i+len(op):])
			if field == "" || value == "" {
				return Predicate{}, fmt.Errorf("predicate %q: field and value required around %q", s, op)
			}
			value = strings.Trim(value, `"'`)
			return Predicate{raw: s, field: field, op: op, value: value}, nil
		}
	}
	return Predicate{}, fmt.Errorf("predicate %q: no operator (one of %s)", s, strings.Join(predicateOps, " "))
}

// Empty reports the always-match predicate.
func (p Predicate) Empty() bool { return p.op == "" }

// String returns the canonical predicate text.
func (p Predicate) String() string { return p.raw }

// Matches evaluates the predicate against an event payload. The
// always-match predicate returns true. A field absent from the payload
// never matches (a predicate that cannot be evaluated does not fire — the
// conservative default for a notification filter).
func (p Predicate) Matches(payload map[string]any) bool {
	if p.Empty() {
		return true
	}
	actual, ok := resolveField(payload, p.field)
	if !ok {
		return false
	}
	// Numeric comparison when both sides are numbers; else string equality.
	an, aerr := toFloat(actual)
	bn, berr := strconv.ParseFloat(p.value, 64)
	if aerr == nil && berr == nil {
		return compareNum(an, p.op, bn)
	}
	as := fmt.Sprintf("%v", actual)
	switch p.op {
	case "==":
		return as == p.value
	case "!=":
		return as != p.value
	default:
		return false // ordered ops on non-numbers never match
	}
}

// resolveField looks up field at the payload top level, then in the
// nested "counters" map (the testrun.finished shape).
func resolveField(payload map[string]any, field string) (any, bool) {
	if v, ok := payload[field]; ok {
		return v, true
	}
	if c, ok := payload["counters"].(map[string]any); ok {
		if v, ok := c[field]; ok {
			return v, true
		}
	}
	return nil, false
}

func toFloat(v any) (float64, error) {
	switch n := v.(type) {
	case float64:
		return n, nil
	case float32:
		return float64(n), nil
	case int:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case json.Number:
		return n.Float64()
	case string:
		return strconv.ParseFloat(n, 64)
	default:
		return 0, fmt.Errorf("not numeric: %T", v)
	}
}

func compareNum(a float64, op string, b float64) bool {
	switch op {
	case "==":
		return a == b
	case "!=":
		return a != b
	case ">":
		return a > b
	case "<":
		return a < b
	case ">=":
		return a >= b
	case "<=":
		return a <= b
	default:
		return false
	}
}
