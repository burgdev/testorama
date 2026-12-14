package dogfood

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// TestDogfoodRoundTrip is THE drift guard (openspec add-dogfood-tests):
// it spawns the palette suite as a real child `go test` run with allure
// output enabled, then feeds the REAL allure-go output through
// internal/ingest.ParseAllure2Result — the exact parser production
// uploads hit. If allure-go's wire format drifts from our parser's
// expectations (a field renamed, a status string changed, timestamps
// reshaped), this test fails before any user uploads a single result.
//
// It asserts the full status vocabulary (passed/failed/broken/skipped)
// plus the three false-green guards: a subtest dying via the RAW
// testing.T (Goexit past trailing code), a top-level body closing over
// the outer raw *testing.T, and fail-then-skip precedence. On top:
// statusDetails on failures, steps with real durations, labels,
// attachments on disk, container files, and the context files
// (executor.json / environment.properties) Main writes.
//
// Runs in both modes: plain `just check` exercises it with dogfooding
// off in the parent (the child turns it on explicitly); the CI dogfood
// lane runs it with dogfooding on, so its own result is uploaded too.
func TestDogfoodRoundTrip(t *testing.T) {
	Run(t, "real adapter output parses clean", func(t T) {
		t.Run("spawn palette child", func(t T) {
			goBin, err := exec.LookPath("go")
			if err != nil {
				t.Skipf("no go toolchain in PATH: %v", err)
			}
			realT := t.TB.(*testing.T)
			// Scratch dir via t.TempDir (under the mandated TMPDIR): no
			// global /tmp path racing other concurrently running agents.
			out := t.TempDir()
			t.Parameters("child_out", out)

			cmd := exec.Command(goBin, "test", "-count=1", "-run", `^TestPalette`, ".") //nolint:gosec // G204: the suite's own command: the go toolchain (LookPath) running go test of this package, a constant argv, in this package's directory (fix-lint-gosec, R-LG-6)
			cmd.Dir, err = os.Getwd()                                                   // child runs this package with its own CWD
			if err != nil {
				t.Fatalf("dogfood: getwd: %v", err)
			}
			cmd.Env = append(os.Environ(),
				EnvDogfood+"=1",
				EnvPalette+"=1",
				allureOutputPathEnv+"="+out,
			)
			// Keep the child's stdout+stderr: the deliberate failures print
			// their text there, and an unexpected child failure must surface
			// its output in this guard's failure log, not discard it.
			var childOut bytes.Buffer
			cmd.Stdout, cmd.Stderr = &childOut, &childOut
			realT.Cleanup(func() {
				if realT.Failed() {
					realT.Logf("palette child output:\n%s", childOut.String())
				}
			})
			runErr := cmd.Run()
			var ee *exec.ExitError
			if !errors.As(runErr, &ee) || ee.ExitCode() != 1 {
				t.Fatalf("palette child: want exit 1 (deliberate failed+broken), got %v (err %v)\nchild output:\n%s",
					exitCode(runErr), runErr, childOut.String())
			}
			t.Assert().True(true, "palette child failed as designed")
			verifyResults(realT, out)
		})
	})
}

func exitCode(err error) int {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// verifyResults walks the child's allure-results dir and asserts every
// file the real adapter wrote behaves the way Testorama's ingest expects.
func verifyResults(t *testing.T, out string) {
	dir := filepath.Join(out, "allure-results")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("dogfood: child results dir %s unreadable: %v", dir, err)
	}

	var (
		results                  int
		statuses                 []model.Status
		containers               int
		attachFiles              int
		sawExecutor, sawEnvProps bool
		containerFile            string
		byName                   = map[string]model.Result{}
	)
	for _, e := range entries {
		name, data := e.Name(), readOrFail(t, filepath.Join(dir, e.Name()))
		switch {
		case ingest.IsAllure2Result(name):
			results++
			r, err := ingest.ParseAllure2Result(name, data)
			if err != nil {
				t.Fatalf("dogfood: drift! parser rejected real allure-go output %s: %v", name, err)
			}
			statuses = append(statuses, r.Status)
			byName[r.Name] = r
			if r.UUID == "" || !strings.HasPrefix(name, r.UUID+"-") {
				t.Fatalf("dogfood: result %s: uuid %q does not match filename", name, r.UUID)
			}
			if r.StartMs <= 0 || r.StopMs < r.StartMs {
				t.Fatalf("dogfood: result %s: bogus timing start=%d stop=%d", name, r.StartMs, r.StopMs)
			}
			if !hasLabel(r.Labels, "package", "github.com/burgdev/testorama/internal/dogfood") {
				t.Fatalf("dogfood: result %s: missing package label (got %v)", name, r.Labels)
			}
			if !labelPresent(r.Labels, "suite") && !labelPresent(r.Labels, "parentSuite") {
				t.Fatalf("dogfood: result %s: no suite-family label (got %v)", name, r.Labels)
			}
		case name == "executor.json":
			sawExecutor = true
			_, extRef, props := ingest.ParseExecutor(data)
			if extRef == "" {
				t.Fatalf("dogfood: executor.json derived no external_ref (want build#order)")
			}
			if len(props) == 0 {
				t.Fatalf("dogfood: executor.json produced no properties")
			}
		case name == "environment.properties":
			sawEnvProps = true
			props := ingest.ParseEnvironmentProperties(data)
			if !propsHasKey(props, "go") {
				t.Fatalf("dogfood: environment.properties missing go key (got %v)", props)
			}
		case strings.HasSuffix(name, "-container.json"):
			containers++
			containerFile = name
		case ingest.IsAllure2Attachment(name):
			attachFiles++
			if len(data) == 0 {
				t.Fatalf("dogfood: attachment %s is empty", name)
			}
		default:
			t.Fatalf("dogfood: unexpected file in results dir: %s", name)
		}
	}

	// The full palette must be present: exactly one passed, broken and
	// skipped result, four failed (the adapter Errorf case plus the
	// three false-green guards: raw subtest Fatal/Goexit, top-level
	// raw-t.Fatal, fail-then-skip) — the vocabulary Testorama counts
	// separately, each path proven unable to report green.
	want := map[model.Status]int{
		model.StatusPassed:  1,
		model.StatusFailed:  4,
		model.StatusBroken:  1,
		model.StatusSkipped: 1,
	}
	got := map[model.Status]int{}
	for _, s := range statuses {
		got[s]++
	}
	for s, n := range want {
		if got[s] != n {
			t.Fatalf("dogfood: status %s: want %d result(s), got %d (all: %v)", s, n, got[s], got)
		}
	}
	if results != 7 {
		t.Fatalf("dogfood: want 7 result files, got %d", results)
	}
	if containers != 1 {
		t.Fatalf("dogfood: want 1 container file (hooked test only), got %d", containers)
	}
	if attachFiles == 0 {
		t.Fatal("dogfood: no attachment files on disk — attachment naming drifted")
	}
	if !sawExecutor || !sawEnvProps {
		t.Fatalf("dogfood: context files missing (executor=%v envProps=%v)", sawExecutor, sawEnvProps)
	}

	// Failure detail contract: message + trace carried in statusDetails.
	if failed := byName["palette failed"]; failed.Message == "" || failed.Trace == "" {
		t.Fatalf("dogfood: failed result lost statusDetails: %+v", failed)
	} else if !strings.Contains(failed.Trace, "expected failure") {
		t.Fatalf("dogfood: failed trace does not carry the error text: %q", failed.Trace)
	}
	if broken := byName["palette broken"]; broken.Message == "" {
		t.Fatalf("dogfood: broken result lost its message: %+v", broken)
	}
	if skipped := byName["palette skipped"]; skipped.Message == "" {
		t.Fatalf("dogfood: skipped result lost its reason: %+v", skipped)
	}

	// False-green guards: raw testing.T failures must land failed in the
	// written result, and a failure must survive a later Skip (never
	// downgraded to skipped).
	rawFatal := byName["palette raw fatal"]
	if rawFatal.Status != model.StatusFailed || !strings.Contains(rawFatal.Message, "dies via raw testing.T") {
		t.Fatalf("dogfood: raw subtest Fatal (Goexit) did not land failed: %+v", rawFatal)
	}
	topRaw := byName["palette top-level raw fatal"]
	if topRaw.Status != model.StatusFailed || !strings.Contains(topRaw.Message, "raw testing.T") {
		t.Fatalf("dogfood: top-level raw Fatal did not land failed (post-run patch/rewrite missed): %+v", topRaw)
	}
	failThenSkip := byName["palette fail then skip"]
	if failThenSkip.Status != model.StatusFailed || !strings.Contains(failThenSkip.Trace, "expected failure before the skip") {
		t.Fatalf("dogfood: fail-then-skip did not stay failed: %+v", failThenSkip)
	}

	// Steps contract: subtests map to top-level steps with real timings,
	// assertion steps NEST under the subtest they ran in, and the
	// attachment + parameters are referenced from the result.
	passed := byName["palette passed"]
	top := stepNames(t, passed.Steps, "")
	if len(top) != 2 || top[0] != "happy subtest" || top[1] != "second subtest" {
		t.Fatalf("dogfood: passed result steps = %v, want [happy subtest second subtest]", top)
	}
	nested := stepNames(t, passed.Steps, "happy subtest")
	if len(nested) != 1 || nested[0] != "Equal" {
		t.Fatalf("dogfood: assert step did not nest under its subtest: %v", nested)
	}
	if len(passed.Attachments) == 0 {
		t.Fatalf("dogfood: passed result does not reference its attachment: %+v", passed.Attachments)
	}
	if !paramNamed(passed.Parameters, "carrier") {
		t.Fatalf("dogfood: result parameters lost: %+v", passed.Parameters)
	}

	// Container contract: hook steps (Setup/Teardown) live in the test's
	// container — before/after blocks with the result as a child.
	var container struct {
		Children []string    `json:"children"`
		Befores  []stepShape `json:"befores"`
		Afters   []stepShape `json:"afters"`
	}
	if err := json.Unmarshal(readOrFail(t, filepath.Join(dir, containerFile)), &container); err != nil {
		t.Fatalf("dogfood: container %s unparseable: %v", containerFile, err)
	}
	if len(container.Befores) == 0 || len(container.Afters) == 0 {
		t.Fatalf("dogfood: container lost hook steps: %+v", container)
	}
	childOK := false
	for _, c := range container.Children {
		if c == passed.UUID {
			childOK = true
		}
	}
	if !childOK {
		t.Fatalf("dogfood: container does not reference the passed result (%s): %v", passed.UUID, container.Children)
	}
}

// stepShape is the slice of the allure step JSON the guard asserts on.
type stepShape struct {
	Name   string      `json:"name"`
	Status string      `json:"status"`
	Start  int64       `json:"start"`
	Stop   int64       `json:"stop"`
	Steps  []stepShape `json:"steps"`
}

// stepNames flattens the step names under parent ("" = top level).
func stepNames(t *testing.T, raw json.RawMessage, parent string) []string {
	t.Helper()
	var steps []stepShape
	if err := json.Unmarshal(raw, &steps); err != nil {
		t.Fatalf("dogfood: steps unparseable: %v (%s)", err, raw)
	}
	var names []string
	for _, s := range steps {
		if parent == "" {
			names = append(names, s.Name)
			continue
		}
		if s.Name == parent {
			for _, nested := range s.Steps {
				names = append(names, nested.Name)
			}
		}
	}
	return names
}

func readOrFail(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // G304: the test's own results tree (the dogfood child's allure-results dir under its temp dir) joined with an entry name ReadDir listed from it or the constant container file name (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("dogfood: %s unreadable: %v", path, err)
	}
	return data
}

func hasLabel(labels []model.Label, name, value string) bool {
	for _, l := range labels {
		if l.Name == name && l.Value == value {
			return true
		}
	}
	return false
}

func labelPresent(labels []model.Label, name string) bool {
	for _, l := range labels {
		if l.Name == name && l.Value != "" {
			return true
		}
	}
	return false
}

func propsHasKey(props []model.Property, key string) bool {
	for _, p := range props {
		if p.Key == key && p.Value != "" {
			return true
		}
	}
	return false
}

func paramNamed(params []model.Param, name string) bool {
	for _, p := range params {
		if p.Name == name {
			return true
		}
	}
	return false
}
