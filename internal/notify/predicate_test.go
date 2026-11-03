package notify

// predicate_test.go — the one-comparison filter grammar: parsing, the
// payload/counters field resolution, numeric vs string comparison, and
// the conservative no-match defaults.

import "testing"

func TestParsePredicate(t *testing.T) {
	cases := []struct {
		in    string
		field string
		op    string
		value string
		err   bool
	}{
		{in: "", field: "", op: "", value: ""},
		{in: "verdict != passed", field: "verdict", op: "!=", value: "passed"},
		{in: "newFails > 0", field: "newFails", op: ">", value: "0"},
		{in: "  knownFails>=3 ", field: "knownFails", op: ">=", value: "3"},
		{in: `flaky == "yes"`, field: "flaky", op: "==", value: "yes"},
		{in: "count <= 10", field: "count", op: "<=", value: "10"},
		{in: "total < 100", field: "total", op: "<", value: "100"},
		{in: "verdict", err: true},                                 // no operator
		{in: "!= passed", err: true},                               // no field
		{in: "verdict !=", err: true},                              // no value
		{in: "verdict ~= passed", err: true},                       // not a grammar operator
		{in: "verdict != ", err: true},                             // value is whitespace
		{in: "a != b != c", field: "a", op: "!=", value: "b != c"}, // first op wins; value keeps the rest
	}
	for _, c := range cases {
		p, err := ParsePredicate(c.in)
		if c.err {
			if err == nil {
				t.Errorf("ParsePredicate(%q) = %+v, want error", c.in, p)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParsePredicate(%q): %v", c.in, err)
			continue
		}
		if p.field != c.field || p.op != c.op || p.value != c.value {
			t.Errorf("ParsePredicate(%q) = %+v, want {%s %s %s}", c.in, p, c.field, c.op, c.value)
		}
	}
}

func TestPredicateMatches(t *testing.T) {
	finPayload := map[string]any{
		"reason":  "explicit",
		"verdict": "failed",
		"counters": map[string]any{
			"passed": 8.0, "failed": 2.0, "newFails": 1.0, "knownFails": 1.0,
		},
	}
	cases := []struct {
		pred    string
		payload map[string]any
		want    bool
	}{
		{"", finPayload, true},                  // always-match
		{"verdict != passed", finPayload, true}, // string inequality
		{"verdict == failed", finPayload, true},
		{"verdict == passed", finPayload, false},
		{"newFails > 0", finPayload, true}, // counters sub-map
		{"newFails > 1", finPayload, false},
		{"knownFails >= 1", finPayload, true},
		{"passed <= 7", finPayload, false},
		{"nope > 0", finPayload, false},         // absent field never matches
		{"newFails != 0", nil, false},           // no payload → no match
		{"verdict > passed", finPayload, false}, // ordered op on strings never matches
	}
	for _, c := range cases {
		p, err := ParsePredicate(c.pred)
		if err != nil {
			t.Fatalf("ParsePredicate(%q): %v", c.pred, err)
		}
		if got := p.Matches(c.payload); got != c.want {
			t.Errorf("predicate %q on payload: got %v, want %v", c.pred, got, c.want)
		}
	}
}

func TestPredicateEmptyAndString(t *testing.T) {
	p, err := ParsePredicate("")
	if err != nil || !p.Empty() {
		t.Fatalf("empty predicate: %+v err=%v", p, err)
	}
	if !p.Matches(map[string]any{"anything": 1}) || !p.Matches(nil) {
		t.Error("always-match predicate must match everything")
	}
	if p.String() != "" {
		t.Errorf("String() = %q, want empty", p.String())
	}
	p, _ = ParsePredicate("verdict != passed")
	if p.String() != "verdict != passed" {
		t.Errorf("String() = %q", p.String())
	}
}

// TestPredicateOpsScanLongestFirst pins the scan-order invariant: a
// one-character op preceding its two-character superstring would
// mis-parse "a >= b" as ">" with value "= b" — the vocabulary must
// scan longest-first, deterministically.
func TestPredicateOpsScanLongestFirst(t *testing.T) {
	for i, a := range predicateOps {
		for _, b := range predicateOps[i+1:] {
			if len(a) < len(b) {
				t.Fatalf("predicateOps order: %q (index %d) is shorter than later %q — longest-first is load-bearing", a, i, b)
			}
		}
	}
	for _, in := range []string{"a >= b", "a <= b", "a == b", "a != b"} {
		p, err := ParsePredicate(in)
		if err != nil {
			t.Fatalf("ParsePredicate(%q): %v", in, err)
		}
		if len(p.op) != 2 {
			t.Errorf("ParsePredicate(%q) picked op %q — a one-char op shadowed its two-char superstring", in, p.op)
		}
	}
}
