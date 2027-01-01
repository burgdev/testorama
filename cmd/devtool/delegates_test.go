package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestPlanCheck(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantArgs []string
		wantEnv  []string
		wantErr  string
	}{
		{name: "default lane", args: nil, wantArgs: []string{"check"}},
		{name: "tier short", args: []string{"-t", "fast"}, wantArgs: []string{"_fast"}},
		{name: "tier long", args: []string{"--tier", "full"}, wantArgs: []string{"check", "full"}},
		{name: "committed", args: []string{"--tier", "committed"}, wantArgs: []string{"check", "committed"}},
		{name: "fast pkgs", args: []string{"--tier", "fast", "--pkgs", "./internal/cli,./cmd/devtool"},
			wantArgs: []string{"_fast", "./internal/cli ./cmd/devtool"}},
		{name: "lane pkgs rejected", args: []string{"--pkgs", "./x"}, wantErr: "--pkgs applies to --tier fast"},
		{name: "bad tier", args: []string{"-t", "quick"}, wantErr: "unknown tier"},
		{name: "stray positional", args: []string{"fast"}, wantErr: "unexpected argument"},
	}
	for _, c := range cases {
		var opts commonOpts
		plan, err := planCheck(c.args, &opts)
		switch {
		case c.wantErr != "":
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%s: err = %v, want ~ %q", c.name, err, c.wantErr)
			}
		default:
			if err != nil {
				t.Errorf("%s: unexpected err %v", c.name, err)
				continue
			}
			if !reflect.DeepEqual(plan.JustArgs, c.wantArgs) {
				t.Errorf("%s: JustArgs = %v, want %v", c.name, plan.JustArgs, c.wantArgs)
			}
			if len(plan.Env) != 0 {
				t.Errorf("%s: env = %v, want none", c.name, plan.Env)
			}
		}
	}
}

func TestPlanTest(t *testing.T) {
	var opts commonOpts
	plan, err := planTest([]string{"TestE2ETus"}, &opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"testf", "TestE2ETus", "./..."}; !reflect.DeepEqual(plan.JustArgs, want) {
		t.Fatalf("= %v, want %v", plan.JustArgs, want)
	}
	plan, err = planTest([]string{"TestE2ETus", "./cmd/testorama"}, &opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"testf", "TestE2ETus", "./cmd/testorama"}; !reflect.DeepEqual(plan.JustArgs, want) {
		t.Fatalf("= %v, want %v", plan.JustArgs, want)
	}
	// Multiple pkgs ride as one space-joined element (testf's {{ PKG }}
	// word-splits in the recipe shell).
	plan, err = planTest([]string{"X", "./a", "./b"}, &opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"testf", "X", "./a ./b"}; !reflect.DeepEqual(plan.JustArgs, want) {
		t.Fatalf("= %v, want %v", plan.JustArgs, want)
	}
	if _, err := planTest(nil, &opts); err == nil {
		t.Fatal("missing Focus must error")
	}
}

func TestPlanBuild(t *testing.T) {
	var opts commonOpts
	plan, err := planBuild(nil, &opts)
	if err != nil || !reflect.DeepEqual(plan.JustArgs, []string{"build"}) || len(plan.Env) != 0 {
		t.Fatalf("default: %+v err=%v", plan, err)
	}
	plan, err = planBuild([]string{"--release"}, &opts)
	if err != nil || !reflect.DeepEqual(plan.JustArgs, []string{"build", "release"}) {
		t.Fatalf("release: %+v err=%v", plan, err)
	}
	plan, err = planBuild([]string{"--os", "windows", "--release"}, &opts)
	if err != nil || !reflect.DeepEqual(plan.Env, []string{"GOOS=windows"}) {
		t.Fatalf("os: %+v err=%v", plan, err)
	}
}

// TestPlanWrappers pins R-C3's mappings (openspec add-compile-slot):
// each wrapper delegates to the right recipe, and each refuses what the
// recipe cannot carry.
func TestPlanWrappers(t *testing.T) {
	cases := []struct {
		name   string
		plan   func([]string, *commonOpts) (runRecipePlan, error)
		args   []string
		want   []string
		wantEr string
	}{
		{name: "lint", plan: planLint, want: []string{"lint"}},
		{name: "lint refuses an argument", plan: planLint, args: []string{"fix"}, wantEr: "lint: unexpected argument"},
		{name: "sqlc", plan: planSqlc, want: []string{"sqlc"}},
		{name: "sqlc diff", plan: planSqlc, args: []string{"diff"}, want: []string{"_sqlc-check"}},
		{name: "sqlc refuses another word", plan: planSqlc, args: []string{"generate"}, wantEr: "sqlc: unknown argument"},
		{name: "sqlc refuses two words", plan: planSqlc, args: []string{"diff", "x"}, wantEr: "sqlc: one argument at most"},
		{name: "visual", plan: planVisual, want: []string{"visual"}},
		{name: "visual update", plan: planVisual, args: []string{"update"}, want: []string{"visual", "update"}},
		{name: "visual refuses another word", plan: planVisual, args: []string{"refresh"}, wantEr: "visual: unknown argument"},
		{name: "audit-sheets", plan: planAuditSheets, want: []string{"audit-sheets"}},
		{name: "audit-sheets run and args, each its own element", plan: planAuditSheets,
			args: []string{"p-after", "light", "1440,390"}, want: []string{"audit-sheets", "p-after", "light", "1440,390"}},
		{name: "audit-sheets refuses a space inside an argument", plan: planAuditSheets,
			args: []string{"light dark"}, wantEr: "audit-sheets: argument \"light dark\" holds whitespace"},
		{name: "audit-sheets flags first", plan: planAuditSheets,
			args: []string{"--quiet", "p-after"}, want: []string{"audit-sheets", "p-after"}},
		// fix-micro-2026-12-05-tools, R1: the count gate takes no argument (the
		// recorded count is the recipe's own).
		{name: "typos", plan: planTypos, want: []string{"typos"}},
		{name: "typos refuses an argument", plan: planTypos, args: []string{"3"}, wantEr: "typos: unexpected argument"},
		{name: "typos flags first", plan: planTypos, args: []string{"--json"}, want: []string{"typos"}},
	}
	for _, c := range cases {
		var opts commonOpts
		plan, err := c.plan(c.args, &opts)
		switch {
		case c.wantEr != "":
			if err == nil || !strings.Contains(err.Error(), c.wantEr) {
				t.Errorf("%s: err = %v, want ~ %q", c.name, err, c.wantEr)
			}
		default:
			if err != nil {
				t.Errorf("%s: unexpected err %v", c.name, err)
				continue
			}
			if !reflect.DeepEqual(plan.JustArgs, c.want) {
				t.Errorf("%s: JustArgs = %v, want %v", c.name, plan.JustArgs, c.want)
			}
		}
	}
	// The quiet flag of the last case parsed into the options.
	var opts commonOpts
	if _, err := planAuditSheets([]string{"--quiet"}, &opts); err != nil || !opts.Quiet {
		t.Errorf("audit-sheets: --quiet: quiet=%v err=%v", opts.Quiet, err)
	}
	if _, err := planAuditSheets([]string{"--uncapped"}, &opts); err != nil || !opts.Uncapped {
		t.Errorf("audit-sheets: --uncapped: uncapped=%v err=%v", opts.Uncapped, err)
	}
	// The json flag of the typos case parsed into the options.
	var topts commonOpts
	if _, err := planTypos([]string{"--json"}, &topts); err != nil || !topts.JSON {
		t.Errorf("typos: --json: json=%v err=%v", topts.JSON, err)
	}
}

// TestPlanLane pins the lane workspaces' dispatch (openspec
// lane-workspaces-workz, lot 2): each action reaches its recipe with every
// argument its own element, `new` takes a base as its second, and each
// refuses what the recipe cannot carry.
func TestPlanLane(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		want   []string
		wantEr string
	}{
		{name: "new", args: []string{"new", "add-x"}, want: []string{"lane-new", "add-x"}},
		{name: "new with a base", args: []string{"new", "add-x", "abc123"}, want: []string{"lane-new", "add-x", "abc123"}},
		{name: "new flags first", args: []string{"--quiet", "new", "add-x"}, want: []string{"lane-new", "add-x"}},
		{name: "provision", args: []string{"provision", "/p/ws"}, want: []string{"lane-provision", "/p/ws"}},
		{name: "release", args: []string{"release", "add-x"}, want: []string{"lane-release", "add-x"}},
		{name: "show", args: []string{"show", "add-x"}, want: []string{"lane-show", "add-x"}},
		{name: "no action", args: nil, wantEr: "lane: an action is required"},
		{name: "unknown action", args: []string{"make", "add-x"}, wantEr: "lane: unknown action"},
		{name: "new without a change", args: []string{"new"}, wantEr: "lane new: a change or a path is required"},
		{name: "provision without a path", args: []string{"provision"}, wantEr: "lane provision: a change or a path is required"},
		{name: "new with a base and a box", args: []string{"new", "add-x", "abc123", "180"}, want: []string{"lane-new", "add-x", "abc123", "180"}},
		{name: "new with four arguments", args: []string{"new", "a", "b", "c", "d"}, wantEr: "lane new: 3 argument(s) at most, got 4"},
		{name: "box", args: []string{"box", "add-x", "30"}, want: []string{"lane-box", "add-x", "30"}},
		{name: "box without minutes", args: []string{"box", "add-x"}, wantEr: "lane box: a change and its minutes are required"},
		{name: "seeds", args: []string{"seeds"}, want: []string{"lane-seeds"}},
		{name: "seeds with an argument", args: []string{"seeds", "x"}, wantEr: "lane seeds: 0 argument(s) at most, got 1"},
		{name: "pr open", args: []string{"pr", "open", "add-x"}, want: []string{"lane-pr", "open", "add-x"}},
		{name: "pr approve with folds", args: []string{"pr", "approve", "add-x", "abc123", "--folds", "a.go", "b.md"}, want: []string{"lane-pr", "approve", "add-x", "abc123", "--folds", "a.go", "b.md"}},
		{name: "pr merge with a cure, its words kept", args: []string{"--quiet", "pr", "merge", "add-x", "--cure", "the red"}, want: []string{"lane-pr", "merge", "add-x", "--cure", "the red"}},
		{name: "pr without a change", args: []string{"pr", "merge"}, wantEr: "lane pr: a verb and a change are required"},
		{name: "pr with a devtool flag behind it", args: []string{"pr", "approve", "add-x", "abc123", "--folds", "a.go", "--dry-run"}, wantEr: "lane pr: --dry-run is the devtool's: put it before pr"},
		{name: "release with two", args: []string{"release", "a", "b"}, wantEr: "lane release: 1 argument(s) at most, got 2"},
		{name: "a path with a space", args: []string{"provision", "/a b"}, wantEr: "lane provision: argument \"/a b\" holds whitespace"},
	}
	for _, c := range cases {
		var opts commonOpts
		plan, err := planLane(c.args, &opts)
		switch {
		case c.wantEr != "":
			if err == nil || !strings.Contains(err.Error(), c.wantEr) {
				t.Errorf("%s: err = %v, want ~ %q", c.name, err, c.wantEr)
			}
		default:
			if err != nil {
				t.Errorf("%s: unexpected err %v", c.name, err)
				continue
			}
			if !reflect.DeepEqual(plan.JustArgs, c.want) {
				t.Errorf("%s: JustArgs = %v, want %v", c.name, plan.JustArgs, c.want)
			}
			if len(plan.Env) != 0 {
				t.Errorf("%s: env = %v, want none", c.name, plan.Env)
			}
		}
	}
	var opts commonOpts
	if _, err := planLane([]string{"--quiet", "show", "add-x"}, &opts); err != nil || !opts.Quiet {
		t.Errorf("lane --quiet: quiet=%v err=%v", opts.Quiet, err)
	}
	for action, spec := range laneActions {
		if spec.recipe != "lane-"+action {
			t.Errorf("lane %s reaches recipe %q", action, spec.recipe)
		}
	}
}

func TestPlanRelease(t *testing.T) {
	var opts commonOpts
	plan, err := planRelease(nil, &opts)
	if err != nil || !reflect.DeepEqual(plan.JustArgs, []string{"release"}) {
		t.Fatalf("default: %+v err=%v", plan, err)
	}
	plan, err = planRelease([]string{"--cut", "minor"}, &opts)
	if err != nil || !reflect.DeepEqual(plan.JustArgs, []string{"release", "cut", "minor"}) {
		t.Fatalf("cut: %+v err=%v", plan, err)
	}
	if _, err := planRelease([]string{"--cut", "huge"}, &opts); err == nil {
		t.Fatal("bad cut level must error")
	}
}

func TestParseCommonFlags(t *testing.T) {
	// The POSIX long+short forms all parse (the pflag ruling).
	for _, args := range [][]string{
		{"-q"}, {"--quiet"},
		{"--json"},
		{"-n"}, {"--dry-run"},
		{"-q", "--json", "-n"},
	} {
		var opts commonOpts
		fs := newFlagSet("dev t")
		rest, err := parseCommon(fs, "t", args, &opts)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if len(rest) != 0 {
			t.Fatalf("%v: rest = %v", args, rest)
		}
	}
	var opts commonOpts
	fs := newFlagSet("dev t")
	fs.StringP("series", "s", "", "")
	rest, err := parseCommon(fs, "t", []string{"large", "60", "-s", "probe", "-r", "2", "--", "-flat", "-x"}, &opts)
	// (-r not defined on this ad-hoc set: parse must fail cleanly)
	_ = rest
	if err == nil {
		t.Fatal("unknown flag must error")
	}
}

func TestWebGates(t *testing.T) {
	for gate, want := range map[string][]string{
		"build":   {"web", "build"},
		"bundle":  {"_web-bundle"},
		"test":    {"web", "test"},
		"vitest":  {"_web-vitest"},
		"types":   {"_web-types"},
		"e2e":     {"e2e"},
		"journey": {"journey"},
	} {
		plan, ok := webGates[gate]
		if !ok || !reflect.DeepEqual(plan.JustArgs, want) {
			t.Errorf("web %s = %v, want %v", gate, plan.JustArgs, want)
		}
	}
	if _, ok := webGates["lint"]; ok {
		t.Error("lint is the NATIVE gate, not a recipe plan")
	}
}

func TestDocsActions(t *testing.T) {
	for a := range docsActions {
		if a == "" {
			t.Error("empty action registered")
		}
	}
	for _, want := range []string{"build", "serve", "serve-prod", "mobile-check", "hit-check"} {
		if !docsActions[want] {
			t.Errorf("docs action %q missing", want)
		}
	}
}

func TestDemoRunsActions(t *testing.T) {
	if !demoRunsActions["live"] || !demoRunsActions["all"] {
		t.Fatal("live/all must accept runs")
	}
}
