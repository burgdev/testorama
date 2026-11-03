package schedule

// cron_test.go — the 5-field engine's parse + Next matrix, pinned to
// fixed instants (parse errors name their field; Next walks vixie day
// semantics, Sunday 0/7, steps, ranges and lists).

import (
	"testing"
	"time"
)

// at builds a local time (the engine is local-time by contract).
func at(year int, month time.Month, day, hour, min int) time.Time {
	return time.Date(year, month, day, hour, min, 0, 0, time.Local)
}

func TestCronParseErrors(t *testing.T) {
	bad := []string{
		"", "* * * *", "* * * * * *", "60 * * * *", "* 24 * * *",
		"* * 0 * *", "* * * 0 *", "* * * * 8", "*/0 * * * *",
		"a * * * *", "1-5-9 * * * *", "5-1 * * * *", "*/x * * * *",
		"1,,2 * * * *",
	}
	for _, expr := range bad {
		if _, err := parseCron(expr); err == nil {
			t.Errorf("parseCron(%q) accepted a bad expression", expr)
		}
	}
}

func TestCronNext(t *testing.T) {
	cases := []struct {
		name  string
		expr  string
		after time.Time
		want  time.Time
	}{
		{"daily 02:00", "0 2 * * *", at(2026, 3, 5, 10, 15), at(2026, 3, 6, 2, 0)},
		{"same-day later slot", "0 2 * * *", at(2026, 3, 5, 1, 0), at(2026, 3, 5, 2, 0)},
		{"strictly after (equal input)", "0 2 * * *", at(2026, 3, 5, 2, 0), at(2026, 3, 6, 2, 0)},
		{"every 30 minutes", "*/30 * * * *", at(2026, 3, 5, 10, 31), at(2026, 3, 5, 11, 0)},
		{"work-hours half-hourly in-window", "*/30 9-17 * * 1-5", at(2026, 3, 5, 17, 0), at(2026, 3, 5, 17, 30)}, // Thu 17:00 → 17:30 (hour 17 is in 9-17)
		{"work-hours rollover to Friday", "*/30 9-17 * * 1-5", at(2026, 3, 5, 17, 30), at(2026, 3, 6, 9, 0)},     // last Thu slot → Fri 09:00
		{"weekend skip", "0 12 * * 1-5", at(2026, 3, 6, 12, 0), at(2026, 3, 9, 12, 0)},                           // Fri → Mon
		{"sunday as 7", "0 12 * * 7", at(2026, 3, 5, 13, 0), at(2026, 3, 8, 12, 0)},                              // → Sun
		{"sunday as 0", "0 12 * * 0", at(2026, 3, 5, 13, 0), at(2026, 3, 8, 12, 0)},
		{"month day", "0 0 15 * *", at(2026, 3, 20, 0, 0), at(2026, 4, 15, 0, 0)},
		{"list of minutes", "5,35 * * * *", at(2026, 3, 5, 10, 6), at(2026, 3, 5, 10, 35)},
		{"range with step hours", "0 8-18/4 * * *", at(2026, 3, 5, 9, 0), at(2026, 3, 5, 12, 0)},
		{"feb 29 yearly walk", "0 0 29 2 *", at(2026, 3, 1, 0, 0), at(2028, 2, 29, 0, 0)},
		{"vixie dom-only", "0 0 31 * *", at(2026, 2, 1, 0, 0), at(2026, 3, 31, 0, 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sp, err := parseCron(tc.expr)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			got := sp.Next(tc.after)
			if !got.Equal(tc.want) {
				t.Fatalf("Next(%q, %s) = %s, want %s", tc.expr, tc.after, got, tc.want)
			}
		})
	}
}

// TestCronVixieDaySemantics: BOTH dom and dow restricted → either
// matches. "0 0 13 * 5" = the 13th OR any Friday.
func TestCronVixieDaySemantics(t *testing.T) {
	sp, err := parseCron("0 0 13 * 5")
	if err != nil {
		t.Fatal(err)
	}
	// 2026-03-08 is a Sunday. Next midnight-0 slots: Fri 13th.
	got := sp.Next(at(2026, 3, 8, 1, 0))
	if want := at(2026, 3, 13, 0, 0); !got.Equal(want) {
		t.Fatalf("dom-or-dow = %s, want the Friday 13th %s", got, want)
	}
	// After the 13th: the next Friday (20th), not the 13th of April.
	if got := sp.Next(at(2026, 3, 13, 1, 0)); !got.Equal(at(2026, 3, 20, 0, 0)) {
		t.Fatalf("after the 13th = %s, want Fri the 20th", got)
	}
}

// TestCronDegenerateNeverMatches: a month-day combo that never lands
// (Feb 30) yields the zero time, not a hang.
func TestCronDegenerateNeverMatches(t *testing.T) {
	sp, err := parseCron("0 0 30 2 *")
	if err != nil {
		t.Fatal(err)
	}
	if got := sp.Next(at(2026, 1, 1, 0, 0)); !got.IsZero() {
		t.Fatalf("Feb 30 expression matched %s; want zero time", got)
	}
}
