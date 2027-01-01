package main

// journey_plan_test.go — the pins of THE JOURNEY RUN'S FILE SET AND
// SHARDS (openspec fix-ci-journey-speed). scripts/journey-plan.sh runs
// DIRECTLY in temp repositories against a loopback stub of the Actions
// API; the `journey` recipe runs from a copy of the justfile, without its
// dependencies and with a stub pnpm; ci.yaml is read as YAML.
//
// NAMED MUTANTS, each red here: `web/*` dropped from the script's paths;
// the ancestor check dropped; `false` answered with no green base; `git
// diff` without `--no-renames`; the recipe ignoring JOURNEY_TOUCH_FLOORS;
// the matrix back at eight shards; `journeys` gated on `push` again; the
// base taken from the push's `before`; M11 a pull request's rule of
// scripts/pr-plan.sh applied to a push or a manual run.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

type journeyPlan struct {
	*fastPathRepo
	script string
	query  atomic.Value
}

func newJourneyPlan(t *testing.T) *journeyPlan {
	t.Helper()
	fastPathTools(t)
	script, err := filepath.Abs("../../scripts/journey-plan.sh")
	if err != nil {
		t.Fatal(err)
	}
	p := &journeyPlan{fastPathRepo: newFastPathRepo(t), script: script}
	p.writeFile("web/src/app.ts", "export const app = 'a body long enough for git to see a rename'\n")
	p.writeFile("internal/a.go", "package a\n")
	p.commitAll("base")
	return p
}

// commit writes one file and commits it.
func (p *journeyPlan) commit(rel string) string {
	p.t.Helper()
	p.writeFile(rel, "changed in "+rel+"\n")
	return p.commitAll("change " + rel)
}

func (p *journeyPlan) head() string { return p.git("rev-parse", "HEAD") }

// green is a completed, successful run on sha; runs are listed newest first.
func green(id int, sha string) fakeActionsRun {
	return fakeActionsRun{ID: id, HeadSHA: sha, Status: "completed", Conclusion: "success", CreatedAt: fmt.Sprintf("2027-01-01T00:00:%02dZ", id)}
}

// run answers the script's stdout for a push of after, with the API
// answering status and runs; env overrides the push's.
func (p *journeyPlan) run(after string, status int, runs []fakeActionsRun, env ...string) string {
	p.t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.query.Store(r.URL.Path + "?" + r.URL.RawQuery)
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"workflow_runs": runs})
	}))
	defer srv.Close()
	cmd := exec.Command("bash", p.script) //nolint:gosec // G204: the repository's own script in the test's temp repository
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(),
		"EVENT_NAME=push", "AFTER="+after, "ALL_JOURNEYS=", "GH_TOKEN=token", "REPO=o/r", "GITHUB_API_URL="+srv.URL)
	cmd.Env = append(cmd.Env, env...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		p.t.Fatalf("journey-plan.sh: %v\n%s", err, errOut.String())
	}
	p.t.Logf("%s", strings.TrimSpace(errOut.String()))
	return strings.TrimSpace(out.String())
}

const (
	floorsRun  = "touch_floors=true"
	floorsSkip = "touch_floors=false"
)

// TestJourneyPlanPaths: behind a green push, the touch floors run exactly
// when the push changes a path that can move them.
func TestJourneyPlanPaths(t *testing.T) {
	for path, want := range map[string]string{
		"web/src/App.vue":                     floorsRun,
		"web/src/Grösse.vue":                  floorsRun,
		"web/tests/journey/nav.e2e.ts":        floorsRun,
		"web/scripts/demo-seed.sh":            floorsRun,
		"web/pnpm-lock.yaml":                  floorsRun,
		"scripts/journey-shards.sh":           floorsRun,
		"scripts/journey-plan.sh":             floorsRun,
		"justfile":                            floorsRun,
		".github/workflows/ci.yaml":           floorsRun,
		"internal/server/server.go":           floorsSkip,
		"docs/specs/01.md":                    floorsSkip,
		"openspec/changes/x/proposal.md":      floorsSkip,
		"scripts/ci-fast-path.sh":             floorsSkip,
		".github/workflows/release.yml":       floorsSkip,
		"cmd/devtool/journey_plan_test.go":    floorsSkip,
		"docs-site/static/screenshots/a.webp": floorsSkip,
	} {
		t.Run(path, func(t *testing.T) {
			p := newJourneyPlan(t)
			base := p.head()
			after := p.commit(path)
			if got := p.run(after, http.StatusOK, []fakeActionsRun{green(1, base)}); got != want {
				t.Errorf("a push of %s alone: %s, want %s", path, got, want)
			}
			if q, _ := p.query.Load().(string); q != "/repos/o/r/actions/workflows/ci.yaml/runs?branch=main&event=push&status=success&per_page=20" {
				t.Errorf("the script asked %q, want the green push runs of ci.yaml on main", q)
			}
		})
	}
}

// TestJourneyPlanBase: the difference is read from the newest GREEN
// ancestor, so a web change whose own run was cancelled or red is still
// owed its touch floors by the server-only push behind it.
func TestJourneyPlanBase(t *testing.T) {
	t.Run("a web push with no verdict, then a server-only push", func(t *testing.T) {
		p := newJourneyPlan(t)
		base := p.head()
		web := p.commit("web/src/app.ts")
		after := p.commit("internal/a.go")
		cancelled := fakeActionsRun{ID: 2, HeadSHA: web, Status: "completed", Conclusion: "cancelled", CreatedAt: "2027-01-01T00:00:02Z"}
		if got := p.run(after, http.StatusOK, []fakeActionsRun{cancelled, green(1, base)}); got != floorsRun {
			t.Errorf("got %s, want %s", got, floorsRun)
		}
		// the same push behind a GREEN web run owes nothing
		if got := p.run(after, http.StatusOK, []fakeActionsRun{green(2, web), green(1, base)}); got != floorsSkip {
			t.Errorf("behind a green web run: %s, want %s", got, floorsSkip)
		}
	})
	t.Run("a green run that is no ancestor is no base", func(t *testing.T) {
		p := newJourneyPlan(t)
		base := p.head()
		web := p.commit("web/src/app.ts")
		p.git("checkout", "-q", "-b", "side")
		side := p.commit("docs/side.md")
		p.git("checkout", "-q", "-B", "main", web)
		after := p.commit("internal/a.go")
		if got := p.run(after, http.StatusOK, []fakeActionsRun{green(2, side), green(1, base)}); got != floorsRun {
			t.Errorf("got %s, want %s", got, floorsRun)
		}
	})
	t.Run("a file moved out of web", func(t *testing.T) {
		p := newJourneyPlan(t)
		base := p.head()
		after := p.renameCommit("web/src/app.ts", "internal/app.ts", "move out of web")
		if got := p.run(after, http.StatusOK, []fakeActionsRun{green(1, base)}); got != floorsRun {
			t.Errorf("got %s, want %s", got, floorsRun)
		}
	})
}

// TestJourneyPlanDoubt: whatever the script cannot establish answers true,
// on a server-only push that a readable answer would skip.
func TestJourneyPlanDoubt(t *testing.T) {
	p := newJourneyPlan(t)
	base := p.head()
	after := p.commit("internal/a.go")
	runs := []fakeActionsRun{green(1, base)}
	if got := p.run(after, http.StatusOK, runs); got != floorsSkip {
		t.Fatalf("the control: %s, want %s", got, floorsSkip)
	}
	unknown := strings.Repeat("1", 40)
	for name, got := range map[string]string{
		"the API refuses":            p.run(after, http.StatusForbidden, runs),
		"no green run":               p.run(after, http.StatusOK, []fakeActionsRun{}),
		"an answer without its list": p.run(after, http.StatusOK, nil),
		"a green run not in local":   p.run(after, http.StatusOK, []fakeActionsRun{green(1, unknown)}),
		"an empty diff":              p.run(after, http.StatusOK, []fakeActionsRun{green(1, after)}),
		"no token":                   p.run(after, http.StatusOK, runs, "GH_TOKEN="),
		"an unknown commit":          p.run(unknown, http.StatusOK, runs),
		"all_journeys":               p.run(after, http.StatusOK, runs, "ALL_JOURNEYS=true"),
		"a pull request":             p.run(after, http.StatusOK, runs, "EVENT_NAME=pull_request"),
	} {
		if got != floorsRun {
			t.Errorf("%s: %s, want %s", name, got, floorsRun)
		}
	}
	// a manual run without the force is classified as a push is
	if got := p.run(after, http.StatusOK, runs, "EVENT_NAME=workflow_dispatch", "ALL_JOURNEYS=false"); got != floorsSkip {
		t.Errorf("a manual run without all_journeys: %s, want %s", got, floorsSkip)
	}
}

// TestJourneyRecipeTouchFloors: JOURNEY_TOUCH_FLOORS=false widens the
// gate's negative lookahead by the one file and says so; anything else
// leaves the gate whole and silent.
func TestJourneyRecipeTouchFloors(t *testing.T) {
	just, err := exec.LookPath("just")
	if err != nil {
		t.Skipf("journey recipe pin: just is not on PATH (%v)", err)
	}
	box := newFastPathRepo(t)
	for rel, src := range map[string]string{"justfile": "../../justfile", "scripts/web-workers.sh": "../../scripts/web-workers.sh"} {
		box.writeFile(rel, readText(t, src))
	}
	// the recipe installs into a real node_modules and runs Playwright: one stub answers both
	box.writeFile("bin/pnpm", "#!/usr/bin/env bash\nprintf 'pnpm %s\\n' \"$*\"\n")
	if err := os.Chmod(filepath.Join(box.dir, "bin", "pnpm"), 0o700); err != nil { //nolint:gosec // G302: the test's own stub has to run
		t.Fatal(err)
	}
	box.writeFile("web/package.json", "{}\n")

	const whole = `tests/journey/playwright.config.ts ^(?!.*scale\.e2e\.ts) --list`
	const skipped = `tests/journey/playwright.config.ts ^(?!.*scale\.e2e\.ts)(?!.*touch-floors\.e2e\.ts) --list`
	const said = "journeys: touch-floors skipped by the plan (no web change)"
	for value, want := range map[string]string{"false": skipped, "true": whole, "": whole} {
		cmd := exec.Command(just, "--justfile", filepath.Join(box.dir, "justfile"), "--no-deps", "journey", "--list") //nolint:gosec // G204: the repository's own recipe in the test's tree
		cmd.Env = append(os.Environ(),
			"PATH="+filepath.Join(box.dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
			"JOURNEY_PORT=8891", "JOURNEY_TOUCH_FLOORS="+value)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("just journey: %v\n%s", err, out)
		}
		if !strings.Contains(string(out), want) {
			t.Errorf("JOURNEY_TOUCH_FLOORS=%q: Playwright got not %q:\n%s", value, want, out)
		}
		// the recipe's own text is echoed by no line: a shebang recipe
		if got := strings.Contains(string(out), said); got != (want == skipped) {
			t.Errorf("JOURNEY_TOUCH_FLOORS=%q: the skip said: %v:\n%s", value, got, out)
		}
	}
}

// TestJourneyCIShape: sixteen shards at 60 minutes, the plan's answer
// handed to the recipe, and a manual run that runs what a push runs.
func TestJourneyCIShape(t *testing.T) {
	jobs := workflowJobs(t, ciWorkflowPath)
	journeys := jobs["journeys"]
	strategy, _ := journeys["strategy"].(map[string]any)
	matrix, _ := strategy["matrix"].(map[string]any)
	if got := fmt.Sprint(matrix["shard"]); got != "[1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16]" {
		t.Errorf("journeys matrix.shard = %s, want 1 to 16", got)
	}
	if got := fmt.Sprint(journeys["needs"]); got != "plan" {
		t.Errorf("journeys needs = %s, want plan", got)
	}
	steps := jobSteps(t, ciWorkflowPath, journeys)
	shard := steps[len(steps)-1]
	env, _ := shard["env"].(map[string]any)
	for name, want := range map[string]string{
		"timeout-minutes":      "60",
		"run":                  `JOURNEY_PORT=$((8890 + SHARD)) just journey "--shard=$SHARD/$SHARDS"`,
		"JOURNEY_TOUCH_FLOORS": "${{ needs.plan.outputs.touch_floors }}",
	} {
		got := shard[name]
		if name == "JOURNEY_TOUCH_FLOORS" {
			got = env[name]
		}
		if strings.TrimSpace(fmt.Sprint(got)) != want {
			t.Errorf("the journey step's %s = %v, want %s", name, got, want)
		}
	}

	outputs, _ := jobs["plan"]["outputs"].(map[string]any)
	if got := fmt.Sprint(outputs["touch_floors"]); got != "${{ steps.journeys.outputs.touch_floors }}" {
		t.Errorf("plan publishes touch_floors = %s", got)
	}
	var decide string
	for _, step := range jobSteps(t, ciWorkflowPath, jobs["plan"]) {
		if step["id"] == "journeys" {
			decide = fmt.Sprint(step["env"], step["run"])
		}
	}
	for _, want := range []string{"bash scripts/journey-plan.sh", "ALL_JOURNEYS:${{ inputs.all_journeys }}", "AFTER:${{ github.sha }}"} {
		if !strings.Contains(decide, want) {
			t.Errorf("plan's journeys step lacks %q: %s", want, decide)
		}
	}

	on, _ := readYAML(t, ciWorkflowPath)["on"].(map[string]any)
	dispatch, _ := on["workflow_dispatch"].(map[string]any)
	inputs, _ := dispatch["inputs"].(map[string]any)
	all, _ := inputs["all_journeys"].(map[string]any)
	if all["type"] != "boolean" || all["default"] != false {
		t.Errorf("workflow_dispatch's all_journeys = %v, want a boolean, default false", all)
	}
	// a gate left at `== 'push'` would skip its leg on a manual run
	text := readText(t, ciWorkflowPath)
	for _, banned := range []string{"event_name == 'push'", `"$EVENT_NAME" = "push"`} {
		if strings.Contains(text, banned) {
			t.Errorf("ci.yaml still gates on %s: a manual run would skip that leg", banned)
		}
	}
}

// TestMainRunsTheWholeBattery: a push to main and a manual run owe every leg,
// whatever the diff (openspec add-pr-workflow), and the coverage profiles are
// made and merged there, the only runs that see every package (R9).
func TestMainRunsTheWholeBattery(t *testing.T) {
	for _, event := range []string{"push", "workflow_dispatch"} {
		r := newPlanRepo(t)
		r.pr("openspec/changes/x/proposal.md")
		got, errOut, err := r.plan("EVENT_NAME="+event, "RUN=true")
		if err != nil {
			t.Fatalf("pr-plan.sh: %v\n%s", err, errOut)
		}
		for key, want := range map[string]string{
			"web": "true", "server": "true", "dogfood": "true", "has_sweep": "true", "has_heavy": "true",
			"sweep_shards": "[1,2,3,4,5,6]", "sweep_packages": "", "heavy_json": `["internal/heavy"]`,
			"expected_profiles": "11", "readers": "false", "has_journeys": "false",
		} {
			if got[key] != want {
				t.Errorf("a %s: %s = %q, want %q", event, key, got[key], want)
			}
		}
	}

	jobs := workflowJobs(t, ciWorkflowPath)
	covering := 0
	for _, name := range []string{"go-sweep", "go-heavy", "go-server", "ci"} {
		for _, step := range jobSteps(t, ciWorkflowPath, jobs[name]) {
			// the steps that keep or merge a profile; in `ci` all that follow
			// the verdict serve the merge
			title := fmt.Sprint(step["name"])
			kept := strings.Contains(title, "coverage") && !strings.HasPrefix(title, "Run ")
			if !kept && (name != "ci" || strings.HasPrefix(title, "Verify ")) {
				continue
			}
			covering++
			if got := step["if"]; got != "github.event_name != 'pull_request'" {
				t.Errorf("%s: %v runs if %v, want every run but a pull request's", name, step["name"], got)
			}
		}
	}
	// three uploads; the aggregator's checkout, go, download, merge and upload
	if covering < 8 {
		t.Errorf("%d coverage steps found, want at least 8", covering)
	}
}
