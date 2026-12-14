package main

import (
	"strings"
	"testing"
	"time"
)

func TestSanitize(t *testing.T) {
	for in, want := range map[string]string{
		"series-run-1 [upload]": "series-run-1_[upload]",
		"nightly#3":             "nightly-3",
		"plain":                 "plain",
	} {
		if got := sanitize(in); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPlanVerdict(t *testing.T) {
	cases := map[string]string{
		"SEARCH t USING INDEX ix (k=?)":          "indexed",
		"SEARCH t USING COVERING INDEX ix (k=?)": "indexed",
		"SCAN t":                                 "SCAN (table) — review",
		"SEARCH a USING INDEX i (x=?) | SCAN b":  "SCAN (table) — review",
		"SCAN t USING COVERING INDEX ix":         "indexed",
	}
	for plan, want := range cases {
		if got := planVerdict(plan); got != want {
			t.Errorf("planVerdict(%q) = %q, want %q", plan, got, want)
		}
	}
}

func TestHumanBytes(t *testing.T) {
	if got := humanBytes(512); got != "512 B" {
		t.Errorf("humanBytes(512) = %q", got)
	}
	if got := humanBytes(2048); !strings.HasPrefix(got, "2.0 KiB") {
		t.Errorf("humanBytes(2048) = %q, want 2.0 KiB", got)
	}
}

func TestVerdict(t *testing.T) {
	if verdict(true) != "PASS" || verdict(false) != "FAIL" {
		t.Fatal("verdict flags inverted")
	}
}

func TestBudgetIngestMatchesShape(t *testing.T) {
	a := &audit{}
	rows := []struct {
		shape string
		want  time.Duration
	}{
		{"single-4000 [upload]", 5 * time.Minute},
		{"single-4000-twin [upload]", 5 * time.Minute},
		{"dedupe-reupload [upload]", 5 * time.Minute},
		{"budget-10000 [upload]", 5 * time.Minute},
		{"series-run-3 [upload]", 2 * time.Minute},
		{"live-600 [run-live]", 90 * time.Second},
	}
	for _, c := range rows {
		r := ingestRow{Shape: c.shape}
		a.budgetIngest(&r)
		if r.Budget != c.want {
			t.Errorf("budget for %q = %v, want %v", c.shape, r.Budget, c.want)
		}
	}
}
