package ops

import (
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
)

func envMap(kv map[string]string) func(string) string {
	return func(k string) string { return kv[k] }
}

func TestLadderValidate(t *testing.T) {
	if err := DefaultLadder().Validate(); err != nil {
		t.Fatalf("default ladder invalid: %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*Ladder)
	}{
		{"large after attachments", func(l *Ladder) { l.AttachmentsLargeDays = 31 }},
		{"raw passed after failed", func(l *Ladder) { l.RawPassedDays = 200 }},
		{"testRun before failed+grace", func(l *Ladder) { l.TestRunDays = 100 }},
		{"zero day", func(l *Ladder) { l.AttachmentsDays = 0 }},
		{"zero large size", func(l *Ladder) { l.LargeSizeBytes = 0 }},
	}
	for _, c := range cases {
		l := DefaultLadder()
		c.mutate(&l)
		if err := l.Validate(); err == nil {
			t.Errorf("%s: expected validation error", c.name)
		}
	}
}

func TestParseRule(t *testing.T) {
	if _, err := ParseRule("*.log", true, 0, 0); err != nil {
		t.Fatalf("keep rule: %v", err)
	}
	if _, err := ParseRule("type:video/*", false, 1, 0); err != nil {
		t.Fatalf("type rule: %v", err)
	}
	if _, err := ParseRule("case:login.*", false, 3, 0); err != nil {
		t.Fatalf("case rule: %v", err)
	}
	if _, err := ParseRule("attachment:trace-*", true, 0, 0); err != nil {
		t.Fatalf("explicit attachment rule: %v", err)
	}
	for bad, why := range map[string]string{
		"[":      "bad glob",
		"":       "empty",
		"type:":  "empty typed glob",
		"vid [x": "bad typed glob",
	} {
		if _, err := ParseRule(bad, true, 0, 0); err == nil {
			t.Errorf("pattern %q (%s): expected error", bad, why)
		}
	}
	if _, err := ParseRule("type:video/*", false, 0, 0); err == nil {
		t.Error("purge rule with no purge_after: expected error")
	}
	if _, err := ParseRule("type:video/*", false, -1, 0); err == nil {
		t.Error("purge rule with negative purge_after: expected error")
	}
}

// TestParseRulePurgeAfterBound (add-storage-ops review): a matched rule
// replaces the ladder TTL entirely, so a purge_after past the attachments
// ladder days would silently EXTEND retention (e.g. 60d on a broad glob
// outliving the 30d floor). ParseRule rejects it with the bound named;
// equal-to-bound is allowed; keep rules ignore the bound; 0 disables it.
func TestParseRulePurgeAfterBound(t *testing.T) {
	if _, err := ParseRule("type:video/*", false, 30, 30); err != nil {
		t.Fatalf("purge_after == ladder days must pass: %v", err)
	}
	_, err := ParseRule("type:video/*", false, 60, 30)
	if err == nil {
		t.Fatal("purge_after 60d beyond a 30d floor must be rejected")
	}
	if !strings.Contains(err.Error(), "30") {
		t.Fatalf("error must name the bound: %v", err)
	}
	if _, err := ParseRule("*.log", true, 999, 30); err != nil {
		t.Fatalf("keep rules carry no purge_after bound: %v", err)
	}
	if _, err := ParseRule("type:video/*", false, 999, 0); err != nil {
		t.Fatalf("bound 0 = unbounded (standalone validation): %v", err)
	}
}

// TestRuleMimeCaseInsensitive (add-storage-ops review): mime matching
// lowercases the declared mime, so the glob is lowercased too —
// type:Video/* must match video/mp4 exactly like type:video/* does.
func TestRuleMimeCaseInsensitive(t *testing.T) {
	r := mustRule(t, "type:Video/*", false, 1)
	if act := evalRules([]Rule{r}, "clip.mp4", "video/mp4", ""); act == nil || act.ttlDays != 1 {
		t.Fatalf("type:Video/* must match mime video/mp4: %+v", act)
	}
	if act := evalRules([]Rule{r}, "clip.bin", "Video/MP4", ""); act == nil {
		t.Fatal("uppercase declared mime must still match the rule")
	}
	if act := evalRules([]Rule{r}, "clip.bin", "application/json", ""); act != nil {
		t.Fatalf("non-video mime must not match: %+v", act)
	}
	// The lowercase twin behaves identically (regression guard).
	low := mustRule(t, "type:video/*", false, 1)
	if act := evalRules([]Rule{low}, "clip.mp4", "video/mp4", ""); act == nil {
		t.Fatal("type:video/* must match video/mp4")
	}
}

func TestEvalRulesFirstMatch(t *testing.T) {
	rules := []Rule{
		mustRule(t, "type:video/*", false, 1),
		mustRule(t, "*.log", true, 0),
		mustRule(t, "case:flaky.*", true, 0),
	}
	// video wins even though a later keep would match the name too
	act := evalRules(rules, "video.log", "video/mp4", "flaky.login")
	if act == nil || act.keep || act.ttlDays != 1 {
		t.Fatalf("first match must be the video rule, got %+v", act)
	}
	if act := evalRules(rules, "app.log", "", "some.case"); act == nil || !act.keep {
		t.Fatalf("log keep: %+v", act)
	}
	if act := evalRules(rules, "trace.json", "application/json", "flaky.login"); act == nil || !act.keep {
		t.Fatalf("case keep: %+v", act)
	}
	if act := evalRules(rules, "screenshot.png", "image/png", "stable.case"); act != nil {
		t.Fatalf("unmatched must fall through to the ladder, got %+v", act)
	}
}

func mustRule(t *testing.T, pattern string, keep bool, days int) Rule {
	t.Helper()
	r, err := ParseRule(pattern, keep, days, 0)
	if err != nil {
		t.Fatalf("rule %q: %v", pattern, err)
	}
	return r
}

func TestRetentionFromEnv(t *testing.T) {
	env, err := RetentionFromEnv(envMap(map[string]string{
		"TESTORAMA_RETENTION_RAW_PASSED_DAYS": "5",
		"TESTORAMA_RETENTION_LARGE_SIZE_MB":   "2",
		"TESTORAMA_RETENTION_AUDIT_DAYS":      "90",
	}))
	if err != nil {
		t.Fatalf("env parse: %v", err)
	}
	if env.Ladder.RawPassedDays != 5 || env.Ladder.LargeSizeBytes != 2<<20 || !env.AuditSet || env.AuditDays != 90 {
		t.Fatalf("parsed %+v", env)
	}
	for k, v := range map[string]string{
		"TESTORAMA_RETENTION_RAW_PASSED_DAYS": "zero",
		"TESTORAMA_RETENTION_LARGE_SIZE_MB":   "0",
	} {
		if _, err := RetentionFromEnv(envMap(map[string]string{k: v})); err == nil {
			t.Errorf("%s=%s: expected error", k, v)
		}
	}
	if _, err := RetentionFromEnv(envMap(map[string]string{"TESTORAMA_RETENTION_RAW_PASSED_DAYS": "-3"})); err == nil {
		t.Error("negative days: expected error")
	}
}

func TestResolveRetentionPrecedence(t *testing.T) {
	five, thirty := 5, 30
	dir := &config.DirConfig{
		Retention: &config.RetentionFile{RawPassedDays: &five, AuditDays: &thirty},
		Projects: map[string]config.ProjectFile{
			"ci": {Attachments: config.ProjectAttachmentsFile{Rules: []config.AttachmentRuleFile{
				{Pattern: "*.log", Keep: true},
				{Pattern: "type:video/*", PurgeAfterDays: &one},
			}}},
		},
	}
	env := EnvLadder{}
	view, err := ResolveRetention(env, dir)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if view.Global.RawPassedDays != 5 || view.AuditDays != 30 {
		t.Fatalf("dir values must apply: %+v", view.Global)
	}
	if len(view.RulesFor("ci")) != 2 {
		t.Fatalf("project rules missing")
	}
	// Env wins per-key over the dir (spec 09 precedence).
	env2, err := RetentionFromEnv(envMap(map[string]string{
		"TESTORAMA_RETENTION_RAW_PASSED_DAYS": "7",
	}))
	if err != nil {
		t.Fatal(err)
	}
	view2, err := ResolveRetention(env2, dir)
	if err != nil {
		t.Fatalf("resolve2: %v", err)
	}
	if view2.Global.RawPassedDays != 7 {
		t.Fatalf("env must win, got %d", view2.Global.RawPassedDays)
	}
	// Defaults with no dir, no env.
	view3, err := ResolveRetention(EnvLadder{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if view3.Global != DefaultLadder() {
		t.Fatalf("defaults: %+v", view3.Global)
	}
	// Invalid dir ladder fails resolution.
	bad := &config.DirConfig{Retention: &config.RetentionFile{RawPassedDays: &twoHundred}}
	if _, err := ResolveRetention(EnvLadder{}, bad); err == nil {
		t.Fatal("raw_passed > raw_failed must fail monotonic validation")
	}
}

var (
	one        = 1
	twoHundred = 200
)

func TestResolveRetentionProjectLadder(t *testing.T) {
	ten := 10
	dir := &config.DirConfig{Projects: map[string]config.ProjectFile{
		"short": {Retention: config.ProjectRetentionFile{AttachmentsDays: &ten}},
	}}
	view, err := ResolveRetention(EnvLadder{}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := view.LadderFor("short"); got.AttachmentsDays != 10 || got.TestRunDays != DefaultLadder().TestRunDays {
		t.Fatalf("project override must only replace set keys: %+v", got)
	}
	if view.LadderFor("other") != DefaultLadder() {
		t.Fatal("unknown project falls back to global")
	}
}

// TestResolveRetentionRuleBound (add-storage-ops review): rule bounds
// resolve against the EFFECTIVE per-project ladder — a purge_after past
// the floor fails config load (GC never silently extends retention), and
// raising the ladder lifts the bound with it.
func TestResolveRetentionRuleBound(t *testing.T) {
	sixty := 60
	base := &config.DirConfig{Projects: map[string]config.ProjectFile{
		"ci": {Attachments: config.ProjectAttachmentsFile{Rules: []config.AttachmentRuleFile{
			{Pattern: "type:video/*", PurgeAfterDays: &sixty},
		}}},
	}}
	_, err := ResolveRetention(EnvLadder{}, base)
	if err == nil {
		t.Fatal("purge_after 60d past the default 30d floor must fail resolution")
	}
	if !strings.Contains(err.Error(), "ci") {
		t.Fatalf("error must name the project: %v", err)
	}
	// A raised ladder lifts the bound: attachments_days 90 → 60d is valid.
	ninety := 90
	raised := &config.DirConfig{
		Retention: &config.RetentionFile{AttachmentsDays: &ninety},
		Projects:  base.Projects,
	}
	view, err := ResolveRetention(EnvLadder{}, raised)
	if err != nil {
		t.Fatalf("raised ladder must accept purge_after 60d: %v", err)
	}
	if got := view.RulesFor("ci")[0].PurgeAfterDays; got != 60 {
		t.Fatalf("rule must resolve: %d", got)
	}
}

func TestDaysBefore(t *testing.T) {
	now := time.UnixMilli(10_000_000)
	if got := daysBefore(now.UnixMilli(), 1); got != now.UnixMilli()-msPerDay {
		t.Fatalf("one day: %d", got)
	}
}
