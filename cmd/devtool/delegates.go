// delegates.go — the DELEGATE commands: each resolves its pflag flags
// into a just recipe invocation (a runRecipePlan) and hands it to the
// RecipeRunner. just stays the engine; the devtool adds typed flags,
// --json/--quiet/--dry-run, and the help surface.
//
// Planners are pure functions (args → plan) so the mapping is pinned by
// tests without executing anything.
package main

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/pflag"
)

// parseCommon parses a command's flag set (common flags pre-wired) and
// returns the remaining positional args.
func parseCommon(fs *pflag.FlagSet, name string, args []string, opts *commonOpts) ([]string, error) {
	addCommonFlags(fs, opts)
	if err := fs.Parse(args); err != nil {
		return nil, usageErrf("%s: %v", name, err)
	}
	return fs.Args(), nil
}

// --- setup ----------------------------------------------------------------

func runSetup(ctx context.Context, args []string) error {
	var opts commonOpts
	fs := newFlagSet("dev setup")
	if _, err := parseCommon(fs, "setup", args, &opts); err != nil {
		return err
	}
	return (runRecipePlan{JustArgs: []string{"setup"}}).run(ctx, opts, "setup")
}

// --- lane --------------------------------------------------------------------

// laneActions maps `dev lane <action>` to its just recipe, the number of
// arguments after it and what too few of them lack (openspec
// lane-workspaces-workz and add-pr-workflow): behind them are
// scripts/lane-workspace.sh, the only caller of workz and of the Paseo CLI
// in the repository, and scripts/lane-pr.sh, the only caller of GitHub's
// merge and status calls; all of it the master's alone. A max below zero is
// no bound.
var laneActions = map[string]struct {
	recipe   string
	min, max int
	lacks    string
}{
	"new":       {recipe: "lane-new", min: 1, max: 3},
	"provision": {recipe: "lane-provision", min: 1, max: 1},
	"box":       {recipe: "lane-box", min: 2, max: 2, lacks: "a change and its minutes are required"},
	"seeds":     {recipe: "lane-seeds"},
	"release":   {recipe: "lane-release", min: 1, max: 1},
	"show":      {recipe: "lane-show", min: 1, max: 1},
	"pr":        {recipe: "lane-pr", min: 2, max: -1, lacks: "a verb and a change are required"},
}

const laneActionNames = "new | provision | box | seeds | release | show | pr"

// planLane maps `dev lane <action> <args>` to `just lane-<action> <args>`:
// each argument its own argv element. The recipes substitute their
// arguments into one shell line, so an argument holding whitespace is
// refused here rather than split there (the audit-sheets ruling). `pr` is
// the exception: its words after the action are lane-pr.sh's own, flags
// included (--folds, --cure), and its recipe passes them as they are.
func planLane(args []string, opts *commonOpts) (runRecipePlan, error) {
	var passed []string
	// the devtool's common flags are all switches: the first word that is no
	// flag is the action
	if i := slices.IndexFunc(args, func(a string) bool { return !strings.HasPrefix(a, "-") }); i >= 0 && args[i] == "pr" {
		args, passed = args[:i+1], args[i+1:]
	}
	fs := newFlagSet("dev lane")
	rest, err := parseCommon(fs, "lane", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	// a devtool flag there would reach the script as a word of its own (a
	// --dry-run as one more fold of an approve that then runs for real)
	for _, a := range passed {
		if slices.Contains([]string{"--quiet", "-q", "--json", "--dry-run", "-n", "--uncapped"}, a) {
			return runRecipePlan{}, usageErrf("lane pr: %s is the devtool's: put it before pr", a)
		}
	}
	rest = append(rest, passed...)
	if len(rest) == 0 {
		return runRecipePlan{}, usageErrf("lane: an action is required (%s)", laneActionNames)
	}
	action := rest[0]
	spec, ok := laneActions[action]
	if !ok {
		return runRecipePlan{}, usageErrf("lane: unknown action %q (%s)", action, laneActionNames)
	}
	rest = rest[1:]
	switch {
	case len(rest) < spec.min:
		return runRecipePlan{}, usageErrf("lane %s: %s", action, cmp.Or(spec.lacks, "a change or a path is required"))
	case spec.max >= 0 && len(rest) > spec.max:
		return runRecipePlan{}, usageErrf("lane %s: %d argument(s) at most, got %d", action, spec.max, len(rest))
	}
	for _, a := range rest {
		if action != "pr" && strings.ContainsAny(a, " \t\n") {
			return runRecipePlan{}, usageErrf("lane %s: argument %q holds whitespace (the recipe hands it to one shell line: pass it as its own word)", action, a)
		}
	}
	return runRecipePlan{JustArgs: append([]string{spec.recipe}, rest...)}, nil
}

func runLane(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planLane(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "lane")
}

// --- check ------------------------------------------------------------------

// planCheck maps `dev check` flags → the just tier. fast goes to the
// internal `_fast` recipe directly: the public `just check fast`
// dispatcher cannot carry more than one package (its *rest word-splits
// into extra positional args for _fast's single PKG param), and the
// devtool's --pkgs is a list.
func planCheck(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev check")
	tier := fs.StringP("tier", "t", "lane", "verify tier: fast | lane | full | committed")
	pkgs := fs.StringSlice("pkgs", nil, "packages, comma-separated (fast tier only)")
	rest, err := parseCommon(fs, "check", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	if len(rest) > 0 {
		return runRecipePlan{}, usageErrf("check: unexpected argument %q (flags only: --tier/--pkgs)", rest[0])
	}
	pkgsJoined := strings.Join(*pkgs, " ")
	switch *tier {
	case "lane":
		if pkgsJoined != "" {
			return runRecipePlan{}, usageErrf("check: --pkgs applies to --tier fast only (the lane tier runs the whole gate)")
		}
		return runRecipePlan{JustArgs: []string{"check"}}, nil
	case "fast":
		if pkgsJoined == "" {
			return runRecipePlan{JustArgs: []string{"_fast"}}, nil
		}
		// ONE argv element: _fast's single PKG parameter word-splits in
		// the recipe shell (`go test ... ./a ./b`).
		return runRecipePlan{JustArgs: []string{"_fast", pkgsJoined}}, nil
	case "full":
		if pkgsJoined != "" {
			return runRecipePlan{}, usageErrf("check: --pkgs applies to --tier fast only")
		}
		return runRecipePlan{JustArgs: []string{"check", "full"}}, nil
	case "committed":
		if pkgsJoined != "" {
			return runRecipePlan{}, usageErrf("check: --pkgs applies to --tier fast only")
		}
		return runRecipePlan{JustArgs: []string{"check", "committed"}}, nil
	default:
		return runRecipePlan{}, usageErrf("check: unknown tier %q (fast | lane | full | committed)", *tier)
	}
}

func runCheck(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planCheck(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "check")
}

// --- test -------------------------------------------------------------------

// planTest maps `dev test <Focus> [pkg...]` → just testf. Multiple
// packages ride as one space-joined PKG element (testf's `{{ PKG }}`
// word-splits in the recipe shell).
func planTest(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev test")
	rest, err := parseCommon(fs, "test", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	if len(rest) == 0 {
		return runRecipePlan{}, usageErrf("test: missing <Focus> (e.g. dev test TestE2ETus ./cmd/testorama)")
	}
	pkgs := "./..."
	if len(rest) >= 2 {
		pkgs = strings.Join(rest[1:], " ")
	}
	return runRecipePlan{JustArgs: []string{"testf", rest[0], pkgs}}, nil
}

func runTest(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planTest(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "test")
}

// --- build ------------------------------------------------------------------

func planBuild(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev build")
	release := fs.Bool("release", false, "release build (default: the fast dev build)")
	goos := fs.String("os", "", "GOOS for cross builds (e.g. windows, darwin)")
	rest, err := parseCommon(fs, "build", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	if len(rest) > 0 {
		return runRecipePlan{}, usageErrf("build: unexpected argument %q (flags only: --release/--os)", rest[0])
	}
	plan := runRecipePlan{JustArgs: []string{"build"}}
	if *release {
		plan.JustArgs = append(plan.JustArgs, "release")
	}
	if *goos != "" {
		plan.Env = append(plan.Env, "GOOS="+*goos)
	}
	return plan, nil
}

func runBuild(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planBuild(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "build")
}

// --- web --------------------------------------------------------------------

// webGates maps the gate → the just recipe. lint has NO just recipe
// (the lint slice lives inside `just web test`): it is a thin NATIVE
// exec of the same command _web-test runs — recorded as a ruling in the
// change's design notes; a future _web-lint recipe can replace it.
var webGates = map[string]runRecipePlan{
	"build":   {JustArgs: []string{"web", "build"}},
	"bundle":  {JustArgs: []string{"_web-bundle"}},
	"test":    {JustArgs: []string{"web", "test"}},
	"vitest":  {JustArgs: []string{"_web-vitest"}},
	"types":   {JustArgs: []string{"_web-types"}},
	"install": {JustArgs: []string{"web", "install"}},
	"e2e":     {JustArgs: []string{"e2e"}},
	"journey": {JustArgs: []string{"journey"}},
}

const webLintDir = "web"

func runWeb(ctx context.Context, args []string) error {
	var opts commonOpts
	fs := newFlagSet("dev web")
	rest, err := parseCommon(fs, "web", args, &opts)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return usageErrf("web: one gate required (build | bundle | test | lint | vitest | types | e2e | journey)")
	}
	gate := rest[0]
	if gate == "lint" {
		// NATIVE thin exec (no recipe exists): `pnpm run lint` in web/,
		// exactly the line _web-test runs.
		argv := []string{"pnpm", "run", "lint"}
		if opts.DryRun {
			fmt.Println("dev: dry run — would execute (native, no recipe):")
			fmt.Println("  " + fmtCommand(argv) + "   # in " + webLintDir + "/")
			return nil
		}
		if !opts.Quiet && !opts.JSON {
			fmt.Println("dev: → " + fmtCommand(argv) + " (native — web/ has no lint recipe; see dev help web)")
		}
		res := runStream(ctx, argv, execOpts{Quiet: opts.Quiet, JSON: opts.JSON, Dir: webLintDir})
		if opts.JSON {
			return emitJSON(Result{OK: res.ExitCode == 0, Command: fmtCommand(argv), ExitCode: res.ExitCode,
				DurationMS: durationMS(res.Duration), Tail: res.Tail})
		}
		if opts.Quiet && res.ExitCode != 0 {
			printTail(osStdout(), "web lint failed", res.Tail)
		}
		if res.ExitCode != 0 {
			return &exitError{code: res.ExitCode}
		}
		return nil
	}
	plan, ok := webGates[gate]
	if !ok {
		return usageErrf("web: unknown gate %q (build | bundle | test | lint | vitest | types | e2e | journey)", gate)
	}
	return plan.run(ctx, opts, "web")
}

// --- docs -------------------------------------------------------------------

var docsActions = map[string]bool{
	"build": true, "serve": true, "serve-prod": true, "screenshots": true,
	"changelogs": true, "schemas": true, "api": true, "cli": true,
	"mobile-check": true,
	"hit-check":    true,
}

func runDocs(ctx context.Context, args []string) error {
	var opts commonOpts
	fs := newFlagSet("dev docs")
	rest, err := parseCommon(fs, "docs", args, &opts)
	if err != nil {
		return err
	}
	if len(rest) == 0 {
		// No default action: just's default (serve) BLOCKS — require an
		// explicit choice.
		return usageErrf("docs: an action is required (build | serve | serve-prod | mobile-check | hit-check | screenshots | changelogs | schemas | api | cli)")
	}
	if !docsActions[rest[0]] {
		return usageErrf("docs: unknown action %q", rest[0])
	}
	justArgs := append([]string{"docs"}, rest...)
	return (runRecipePlan{JustArgs: justArgs}).run(ctx, opts, "docs")
}

// --- demo -------------------------------------------------------------------

var demoRunsActions = map[string]bool{"live": true, "all": true}

func runDemo(ctx context.Context, args []string) error {
	var opts commonOpts
	fs := newFlagSet("dev demo")
	rest, err := parseCommon(fs, "demo", args, &opts)
	if err != nil {
		return err
	}
	if len(rest) == 0 {
		// just demo's default runs the FULL blocking tour — require an
		// explicit action.
		return usageErrf("demo: an action is required (serve | tests | live | all | stop | restart | rebuild | clean)")
	}
	justArgs := append([]string{"demo"}, rest[0])
	if len(rest) > 1 {
		if !demoRunsActions[rest[0]] {
			return usageErrf("demo: %s takes no extra argument (%q)", rest[0], rest[1])
		}
		justArgs = append(justArgs, rest[1])
	}
	return (runRecipePlan{JustArgs: justArgs}).run(ctx, opts, "demo")
}

// --- shots / openapi ----------------------------------------------------------

func runShots(ctx context.Context, args []string) error {
	var opts commonOpts
	fs := newFlagSet("dev shots")
	if _, err := parseCommon(fs, "shots", args, &opts); err != nil {
		return err
	}
	return (runRecipePlan{JustArgs: []string{"docs", "screenshots"}}).run(ctx, opts, "shots")
}

func runOpenAPI(ctx context.Context, args []string) error {
	var opts commonOpts
	fs := newFlagSet("dev openapi")
	if _, err := parseCommon(fs, "openapi", args, &opts); err != nil {
		return err
	}
	return (runRecipePlan{JustArgs: []string{"openapi"}}).run(ctx, opts, "openapi")
}

// --- lint / sqlc / visual / audit-sheets (the wrappers) -------------------------
//
// The four just recipes a lane used to leave the devtool for (openspec
// add-compile-slot, R-C3). Each is a plain delegate to its recipe, under
// the common flags and the compile budget like every delegate.

// planLint maps `dev lint` → just lint: no argument (the recipe takes
// none; the fresh private cache is the recipe's own).
func planLint(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev lint")
	rest, err := parseCommon(fs, "lint", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	if len(rest) > 0 {
		return runRecipePlan{}, usageErrf("lint: unexpected argument %q (takes none)", rest[0])
	}
	return runRecipePlan{JustArgs: []string{"lint"}}, nil
}

func runLint(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planLint(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "lint")
}

// planSqlc maps `dev sqlc` → just sqlc (generate) and `dev sqlc diff` →
// just _sqlc-check (the orphans, the version pin, sqlc diff). Not
// `just sqlc diff`: the recipe takes no argument, and just would read
// `diff` as a second recipe name.
func planSqlc(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev sqlc")
	rest, err := parseCommon(fs, "sqlc", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	switch {
	case len(rest) == 0:
		return runRecipePlan{JustArgs: []string{"sqlc"}}, nil
	case len(rest) == 1 && rest[0] == "diff":
		return runRecipePlan{JustArgs: []string{"_sqlc-check"}}, nil
	case len(rest) == 1:
		return runRecipePlan{}, usageErrf("sqlc: unknown argument %q (the only one is diff)", rest[0])
	default:
		return runRecipePlan{}, usageErrf("sqlc: one argument at most (diff), got %d", len(rest))
	}
}

func runSqlc(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planSqlc(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "sqlc")
}

// planVisual maps `dev visual` → just visual and `dev visual update` →
// just visual update: the recipe's own two forms (it starts
// _journey-serve itself; a lane that changed visuals on purpose runs
// update, and the diff images ride with its review).
func planVisual(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev visual")
	rest, err := parseCommon(fs, "visual", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	switch {
	case len(rest) == 0:
		return runRecipePlan{JustArgs: []string{"visual"}}, nil
	case len(rest) == 1 && rest[0] == "update":
		return runRecipePlan{JustArgs: []string{"visual", "update"}}, nil
	case len(rest) == 1:
		return runRecipePlan{}, usageErrf("visual: unknown argument %q (the only one is update)", rest[0])
	default:
		return runRecipePlan{}, usageErrf("visual: one argument at most (update), got %d", len(rest))
	}
}

func runVisual(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planVisual(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "visual")
}

// planAuditSheets maps `dev audit-sheets [run] [args...]` → just
// audit-sheets with each argument its own argv element: the first is
// the run (the recipe's default when absent), the rest pass through
// (themes, then widths). The recipe's *args re-splits on spaces, so an
// argument holding a space is refused here rather than split there.
func planAuditSheets(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev audit-sheets")
	rest, err := parseCommon(fs, "audit-sheets", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	for _, a := range rest {
		if strings.ContainsAny(a, " \t\n") {
			return runRecipePlan{}, usageErrf("audit-sheets: argument %q holds whitespace (the recipe re-splits its arguments on spaces: pass each as its own)", a)
		}
	}
	return runRecipePlan{JustArgs: append([]string{"audit-sheets"}, rest...)}, nil
}

func runAuditSheets(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planAuditSheets(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "audit-sheets")
}

// --- typos (the wrapper) --------------------------------------------------------

// planTypos maps `dev typos` → just typos: no argument (the recipe reads
// the dictionary's recorded count from its own variable; the count is
// the gate's, never the caller's).
func planTypos(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev typos")
	rest, err := parseCommon(fs, "typos", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	if len(rest) > 0 {
		return runRecipePlan{}, usageErrf("typos: unexpected argument %q (takes none)", rest[0])
	}
	return runRecipePlan{JustArgs: []string{"typos"}}, nil
}

func runTypos(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planTypos(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "typos")
}

// --- release -------------------------------------------------------------------

func planRelease(args []string, opts *commonOpts) (runRecipePlan, error) {
	fs := newFlagSet("dev release")
	cut := fs.String("cut", "", "version cut level: major | minor | patch (default: run the Tier-3 verify battery)")
	rest, err := parseCommon(fs, "release", args, opts)
	if err != nil {
		return runRecipePlan{}, err
	}
	if len(rest) > 0 {
		return runRecipePlan{}, usageErrf("release: unexpected argument %q (flags only: --cut)", rest[0])
	}
	if *cut == "" {
		return runRecipePlan{JustArgs: []string{"release"}}, nil
	}
	switch *cut {
	case "major", "minor", "patch":
		return runRecipePlan{JustArgs: []string{"release", "cut", *cut}}, nil
	default:
		return runRecipePlan{}, usageErrf("release: --cut must be major | minor | patch (got %q)", *cut)
	}
}

func runRelease(ctx context.Context, args []string) error {
	var opts commonOpts
	plan, err := planRelease(args, &opts)
	if err != nil {
		return err
	}
	return plan.run(ctx, opts, "release")
}
