package schedule

// schedule_test.go — validation rules, next-run math (cron / every /
// anchored every) and the env knobs.

import (
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	ok := Schedule{ProjectID: "p", Name: "nightly", Every: time.Hour,
		Action: Action{Type: ActionImport, URL: "https://ci.example.test/42/"}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid every schedule rejected: %v", err)
	}
	okCron := Schedule{ProjectID: "p", Name: "nightly", Cron: "0 2 * * *",
		Action: Action{Type: ActionImport, URL: "https://ci.example.test/42/"}}
	if err := okCron.Validate(); err != nil {
		t.Fatalf("valid cron schedule rejected: %v", err)
	}

	bad := map[string]Schedule{
		"no name":       {Every: time.Hour, Action: Action{Type: ActionImport, URL: "https://x.test/"}},
		"both cadences": {Name: "x", Cron: "* * * * *", Every: time.Hour, Action: Action{Type: ActionImport, URL: "https://x.test/"}},
		"no cadence":    {Name: "x", Action: Action{Type: ActionImport, URL: "https://x.test/"}},
		"bad cron":      {Name: "x", Cron: "99 * * * *", Action: Action{Type: ActionImport, URL: "https://x.test/"}},
		"every too small": {Name: "x", Every: 5 * time.Second,
			Action: Action{Type: ActionImport, URL: "https://x.test/"}},
		"anchor with cron": {Name: "x", Cron: "* * * * *", Anchor: "02:00",
			Action: Action{Type: ActionImport, URL: "https://x.test/"}},
		"bad anchor": {Name: "x", Every: time.Hour, Anchor: "25:00",
			Action: Action{Type: ActionImport, URL: "https://x.test/"}},
		"unknown action type": {Name: "x", Every: time.Hour,
			Action: Action{Type: "test-plan", URL: "https://x.test/"}},
		"relative url": {Name: "x", Every: time.Hour,
			Action: Action{Type: ActionImport, URL: "/artifacts/42/"}},
		"url userinfo": {Name: "x", Every: time.Hour,
			Action: Action{Type: ActionImport, URL: "https://user:pass@ci.example.test/42/"}}, //nolint:gosec // G101: a fixture: a URL with userinfo that the schedule validator must refuse; never deployed (fix-lint-gosec, R-LG-9)
	}
	for name, sc := range bad {
		if err := sc.Validate(); err == nil {
			t.Errorf("%s: accepted an invalid schedule", name)
		}
	}
}

func TestNextRunEvery(t *testing.T) {
	sc := Schedule{Every: 6 * time.Hour}
	now := at(2026, 3, 5, 10, 0)
	got, err := sc.NextRun(now)
	if err != nil || !got.Equal(at(2026, 3, 5, 16, 0)) {
		t.Fatalf("plain every: %s", got)
	}
}

func TestNextRunAnchored(t *testing.T) {
	sc := Schedule{Every: 6 * time.Hour, Anchor: "02:00"}
	// 2026-03-05 10:00 local: today's anchor (02:00) + 6h steps → 14:00.
	got, err := sc.NextRun(at(2026, 3, 5, 10, 0))
	if err != nil || !got.Equal(at(2026, 3, 5, 14, 0)) {
		t.Fatalf("anchored every: %s", got)
	}
	// Exactly on a slot → strictly after (20:00).
	got, err = sc.NextRun(at(2026, 3, 5, 14, 0))
	if err != nil || !got.Equal(at(2026, 3, 5, 20, 0)) {
		t.Fatalf("anchored on-slot: %s", got)
	}
	// Before the day's first anchor → the anchor itself.
	got, err = sc.NextRun(at(2026, 3, 5, 0, 30))
	if err != nil || !got.Equal(at(2026, 3, 5, 2, 0)) {
		t.Fatalf("anchored before anchor: %s", got)
	}
}

func TestNextRunCron(t *testing.T) {
	sc := Schedule{Cron: "30 3 * * *"}
	got, err := sc.NextRun(at(2026, 3, 5, 3, 30))
	if err != nil || !got.Equal(at(2026, 3, 6, 3, 30)) {
		t.Fatalf("cron next: %s", got)
	}
}

// TestPeriod: cron Period measures the slot-to-slot distance (daily
// expression → 24h; hourly → 1h).
func TestPeriod(t *testing.T) {
	daily := Schedule{Cron: "0 2 * * *"}
	if got := daily.Period(at(2026, 3, 5, 10, 0)); got != 24*time.Hour {
		t.Fatalf("daily cron period = %s", got)
	}
	hourly := Schedule{Every: time.Hour}
	if got := hourly.Period(at(2026, 3, 5, 10, 0)); got != time.Hour {
		t.Fatalf("every period = %s", got)
	}
	weekly := Schedule{Cron: "0 0 * * 0"}
	if got := weekly.Period(at(2026, 3, 5, 10, 0)); got != 7*24*time.Hour {
		t.Fatalf("weekly cron period = %s", got)
	}
}

func TestEnvKnobs(t *testing.T) {
	if p, err := CatchupFromEnv(func(string) string { return "" }); err != nil || p != CatchupSkip {
		t.Fatalf("default catchup = %v, %v", p, err)
	}
	if p, err := CatchupFromEnv(func(string) string { return "run-once" }); err != nil || p != CatchupRunOnce {
		t.Fatalf("run-once = %v, %v", p, err)
	}
	if _, err := CatchupFromEnv(func(string) string { return "replay" }); err == nil {
		t.Fatal("bad catchup accepted")
	}
	if n, err := AlertAfterFromEnv(func(string) string { return "" }); err != nil || n != DefaultAlertAfter {
		t.Fatalf("default alert = %d, %v", n, err)
	}
	if n, err := AlertAfterFromEnv(func(string) string { return "0" }); err != nil || n != 0 {
		t.Fatalf("alert 0 = %d, %v", n, err)
	}
	if _, err := AlertAfterFromEnv(func(string) string { return "-3" }); err == nil {
		t.Fatal("negative alert accepted")
	}
}
