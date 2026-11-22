// delegates.go — the DELEGATE commands: each resolves its pflag flags
// into a just recipe invocation (a runRecipePlan) and hands it to the
// RecipeRunner. just stays the engine; the devtool adds typed flags,
// --json/--quiet/--dry-run, and the help surface.
//
// Planners are pure functions (args → plan) so the mapping is pinned by
// tests without executing anything.
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/pflag"
)

// planCommon is what every planner consumes.
type planCommon struct {
	Opts commonOpts
}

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
	"test":    {JustArgs: []string{"web", "test"}},
	"vitest":  {JustArgs: []string{"_web-vitest"}},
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
		return usageErrf("web: one gate required (build | test | lint | vitest | e2e | journey)")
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
		return usageErrf("web: unknown gate %q (build | test | lint | vitest | e2e | journey)", gate)
	}
	return plan.run(ctx, opts, "web")
}

// --- docs -------------------------------------------------------------------

var docsActions = map[string]bool{
	"build": true, "serve": true, "serve-prod": true, "screenshots": true,
	"changelogs": true, "schemas": true, "api": true, "cli": true,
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
		return usageErrf("docs: an action is required (build | serve | serve-prod | screenshots | changelogs | schemas | api | cli)")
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
