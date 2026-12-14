// Milestone derivation engine tests (pure half): rule walk, value
// precedence, patterns + name templates, and the guard-rail refusals
// (label-as-source, ReDoS-bounded patterns, name validation).
package model

import (
	"strings"
	"testing"
	"time"
)

func props(kv ...string) []Property {
	out := []Property{}
	for i := 0; i+1 < len(kv); i += 2 {
		out = append(out, Property{Key: kv[i], Value: kv[i+1], Source: "file"})
	}
	return out
}

func TestResolveDefaultRuleWholeValue(t *testing.T) {
	rules := []MilestoneSourceRule{DefaultMilestoneSourceRule()}
	d, ok := ResolveMilestoneName(rules, props("milestone", "1.2.3"))
	if !ok || d.Name != "1.2.3" {
		t.Fatalf("whole-value default: got %+v ok=%v", d, ok)
	}
	// No matching property: unassigned (first-class).
	if _, ok := ResolveMilestoneName(rules, props("build.name", "ci-42")); ok {
		t.Fatal("run without the milestone property must stay unassigned")
	}
}

func TestResolveFirstMatchingRuleWins(t *testing.T) {
	rules := []MilestoneSourceRule{
		{Name: "tag", PropertyKey: "git.tag", KeyPattern: `^v?(\d+\.\d+\.\d+)$`, Enabled: true},
		{Name: "branch", PropertyKey: "git.branch", KeyPattern: `^release/(.+)$`, Enabled: true},
		{Name: "version", PropertyKey: "version", KeyPattern: `^(\d+\.\d+)`, Enabled: true},
	}
	d, ok := ResolveMilestoneName(rules, props("git.tag", "v1.2.3"))
	if !ok || d.Name != "1.2.3" || d.RuleName != "tag" {
		t.Fatalf("tag rule: got %+v ok=%v", d, ok)
	}
	// git.tag present but NOT matching → the walk continues to branch.
	d, ok = ResolveMilestoneName(rules, props("git.tag", "nightly", "git.branch", "release/1.4"))
	if !ok || d.Name != "1.4" || d.RuleName != "branch" {
		t.Fatalf("fallthrough to branch: got %+v ok=%v", d, ok)
	}
	// main/feat branches never become milestones (the Opus law).
	if _, ok := ResolveMilestoneName(rules, props("git.branch", "feat/x")); ok {
		t.Fatal("feat branch must not match a release rule")
	}
	// A non-matching rule does not stop the walk: version still derives.
	d, ok = ResolveMilestoneName(rules, props("git.tag", "nightly", "version", "1.2.3-rc.4"))
	if !ok || d.Name != "1.2" {
		t.Fatalf("version prefix rule: got %+v ok=%v", d, ok)
	}
}

func TestResolveValuePrecedence(t *testing.T) {
	rules := []MilestoneSourceRule{{Name: "m", PropertyKey: "milestone", Enabled: true}}
	all := []Property{
		{Key: "milestone", Value: "from-file", Source: "file"},
		{Key: "milestone", Value: "from-executor", Source: "executor"},
		{Key: "milestone", Value: "from-ci", Source: "ci"},
		{Key: "milestone", Value: "from-api", Source: "api"},
	}
	d, ok := ResolveMilestoneName(rules, all)
	if !ok || d.Name != "from-api" {
		t.Fatalf("api must win: got %+v", d)
	}
	noAPI := all[:3] // file, executor, ci
	if d, _ = ResolveMilestoneName(rules, noAPI); d.Name != "from-ci" {
		t.Fatalf("ci must beat executor/file: got %s", d.Name)
	}
	noCI := all[:2] // file, executor
	if d, _ = ResolveMilestoneName(rules, noCI); d.Name != "from-executor" {
		t.Fatalf("executor must beat file: got %s", d.Name)
	}
	// transform:<id> sits between executor and file.
	if d, _ = ResolveMilestoneName(rules, []Property{
		{Key: "milestone", Value: "from-file", Source: "file"},
		{Key: "milestone", Value: "from-transform", Source: "transform:myplug"},
	}); d.Name != "from-transform" {
		t.Fatalf("transform must beat file: got %s", d.Name)
	}
}

func TestResolveNameTemplate(t *testing.T) {
	rules := []MilestoneSourceRule{
		{Name: "tag", PropertyKey: "git.tag", KeyPattern: `^v(\d+)\.(\d+)$`, NameTemplate: "{g1}.{g2}-series", Enabled: true},
	}
	d, ok := ResolveMilestoneName(rules, props("git.tag", "v12x.5"))
	if ok {
		t.Fatal("v12x.5 must not match")
	}
	d, ok = ResolveMilestoneName(rules, props("git.tag", "v1.4"))
	if !ok || d.Name != "1.4-series" {
		t.Fatalf("template render: got %+v", d)
	}
	// {g0} = whole match; unknown groups render empty.
	rules[0].NameTemplate = "rel-{g0}-{g9}"
	if d, _ = ResolveMilestoneName(rules, props("git.tag", "v1.4")); d.Name != "rel-v1.4-" {
		t.Fatalf("g0 + missing g9: got %q", d.Name)
	}
	// Whole-value rule with a template: {g0} is the value.
	rules[0] = MilestoneSourceRule{Name: "m", PropertyKey: "milestone", NameTemplate: "release {g0}", Enabled: true}
	if d, _ := ResolveMilestoneName(rules, props("milestone", "1.2")); d.Name != "release 1.2" {
		t.Fatalf("whole-value template: got %q", d.Name)
	}
}

func TestResolveDisabledRulesSkipped(t *testing.T) {
	rules := []MilestoneSourceRule{
		{Name: "off", PropertyKey: "milestone", Enabled: false},
		{Name: "on", PropertyKey: "version", Enabled: true},
	}
	d, ok := ResolveMilestoneName(rules, props("milestone", "1.1", "version", "2.0"))
	if !ok || d.RuleName != "on" {
		t.Fatalf("disabled rule must be skipped: got %+v ok=%v", d, ok)
	}
}

func TestResolveInvalidNameDoesNotMatch(t *testing.T) {
	rules := []MilestoneSourceRule{{Name: "m", PropertyKey: "milestone"}}
	if _, ok := ResolveMilestoneName(rules, props("milestone", "   ")); ok {
		t.Fatal("whitespace-only name must not match")
	}
	if _, ok := ResolveMilestoneName(rules, props("milestone", strings.Repeat("x", 300))); ok {
		t.Fatal("over-long name must not match")
	}
}

// --- guard rails ----------------------------------------------------------------

func TestLabelAsSourceRefusal(t *testing.T) {
	for _, key := range []string{"label.severity", "label:severity", "LABEL.story"} {
		if ValidMilestonePropertyKey(key) {
			t.Fatalf("label-shaped key %q must be refused as a source", key)
		}
	}
	for _, key := range []string{"milestone", "git.tag", "git.branch", "build.name", "version"} {
		if !ValidMilestonePropertyKey(key) {
			t.Fatalf("run property key %q must be accepted", key)
		}
	}
	err := ValidateMilestoneSourceRule(MilestoneSourceRule{PropertyKey: "label.severity"})
	if err == nil || !strings.Contains(err.Error(), "not a run property") {
		t.Fatalf("label-as-source validation error: %v", err)
	}
}

func TestReDoSBoundedPatterns(t *testing.T) {
	// The classic catastrophic-backtracking shape must be harmless:
	// Go's RE2 is linear-time by construction; the guard rail is the
	// compile check + length bound. A no-match over a long input must
	// finish fast (well under a second).
	rules := []MilestoneSourceRule{{
		Name: "evil", PropertyKey: "milestone",
		KeyPattern: `^(a+)+$`,
	}}
	long := strings.Repeat("a", 50000) + "b"
	start := time.Now()
	if _, ok := ResolveMilestoneName(rules, props("milestone", long)); ok {
		t.Fatal("must not match")
	}
	if el := time.Since(start); el > 2*time.Second {
		t.Fatalf("ReDoS shape took %v — patterns must stay linear", el)
	}
	// Length bound refusal.
	err := ValidateMilestoneSourceRule(MilestoneSourceRule{
		PropertyKey: "milestone", KeyPattern: strings.Repeat("a", 600)})
	if err == nil || !strings.Contains(err.Error(), "longer than") {
		t.Fatalf("pattern length bound: %v", err)
	}
	// Compile refusal.
	err = ValidateMilestoneSourceRule(MilestoneSourceRule{PropertyKey: "milestone", KeyPattern: "("})
	if err == nil || !strings.Contains(err.Error(), "does not compile") {
		t.Fatalf("compile refusal: %v", err)
	}
	// Template grammar.
	if err := ValidateGroupNameTemplate("{var.x}"); err == nil {
		t.Fatal("non-group tokens must be refused")
	}
	if err := ValidateGroupNameTemplate("rel-{g1}.{g2}"); err != nil {
		t.Fatalf("valid template refused: %v", err)
	}
}

func TestValidMilestoneName(t *testing.T) {
	for _, ok := range []string{"1.2.3", "2026-Q4", "release 1.2", strings.Repeat("a", 256)} {
		if !ValidMilestoneName(ok) {
			t.Fatalf("%q must be valid", ok)
		}
	}
	for _, bad := range []string{"", "   ", strings.Repeat("a", 257), "bad\x00name", "nl\nname"} {
		if ValidMilestoneName(bad) {
			t.Fatalf("%q must be invalid", bad)
		}
	}
}

func TestVocabularies(t *testing.T) {
	for _, s := range []string{MilestoneOpen, MilestoneReleased, MilestoneArchived} {
		if !ValidMilestoneStatus(s) {
			t.Fatalf("status %q must be valid", s)
		}
	}
	if ValidMilestoneStatus("closed") {
		t.Fatal("closed is not a milestone status")
	}
	for _, v := range []string{MilestoneAutoCreateAuto, MilestoneAutoCreateTrackerOnly, MilestoneAutoCreateOff} {
		if !ValidMilestoneAutoCreate(v) {
			t.Fatalf("auto-create %q must be valid", v)
		}
	}
	if !ValidMilestoneKind(MilestoneKindIteration) || ValidMilestoneKind("sprint") {
		t.Fatal("kind vocabulary")
	}
	if !ValidMilestoneOrigin(MilestoneOriginTracker) || ValidMilestoneOrigin("ci") {
		t.Fatal("origin vocabulary")
	}
}
