package triage

import "testing"

// Focused tests for the scope-matching evaluator (point evaluation over
// one testRun's props — the subset defect scopes need, spec 12 step 2).
func TestMatchProps(t *testing.T) {
	props := map[string]string{"branch": "main", "env": "staging", "stage": "2"}
	cases := []struct {
		expr string
		want bool
	}{
		{"branch==main", true},
		{"branch==dev", false},
		{"branch!=dev", true},
		{"env==staging;branch==main", true},
		{"env==staging;branch==dev", false},
		{"env==prod,branch==main", true},                // OR
		{"env==prod,branch==dev", false},                // OR false
		{"(env==prod,env==staging);branch==main", true}, // parens
		{"branch=in=(main,release)", true},
		{"branch=in=(dev,release)", false},
		{"branch=out=(dev,release)", true},
		{"branch=out=(main,release)", false},
		{"absent==x", false},
		{"absent=out=(x)", true}, // absent key is outside the set
		{"stage=gt=1", true},     // numeric compare when both parse
		{"stage=lt=2", false},
		{"stage=ge=2", true},
		{`branch=="main"`, true}, // quoted value
		{"env=='staging';branch=='main'", true},
	}
	for _, c := range cases {
		got, err := MatchProps(c.expr, props)
		if err != nil {
			t.Errorf("%q: error: %v", c.expr, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q: got %v want %v", c.expr, got, c.want)
		}
	}
}

func TestMatchPropsMalformed(t *testing.T) {
	for _, expr := range []string{"", "   ", "branch", "branch==", "==main", "branch==(x", "branch=in=()", "a==b;"} {
		if _, err := MatchProps(expr, map[string]string{}); err == nil {
			t.Errorf("%q: expected error", expr)
		}
	}
}

func TestMatchPropsLexicographicFallback(t *testing.T) {
	// non-numeric values compare lexicographically (dates as strings)
	ok, err := MatchProps("since=gt=2024-01-01", map[string]string{"since": "2024-03-15"})
	if err != nil || !ok {
		t.Errorf("lexicographic compare: ok=%v err=%v", ok, err)
	}
	ok, err = MatchProps("since=gt=2024-06-01", map[string]string{"since": "2024-03-15"})
	if err != nil || ok {
		t.Errorf("lexicographic compare (false case): ok=%v err=%v", ok, err)
	}
}
