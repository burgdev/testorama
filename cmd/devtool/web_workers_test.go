package main

// web_workers_test.go — the pin of the web pool cap (openspec
// fix-micro-2026-12-05-tools, R2; the master's ruling of 2026-12-04: "the web
// lanes' last gate must cap its workers"). The test runs
// scripts/web-workers.sh DIRECTLY, as compile_slot_test.go runs the slot
// script: the rule is the script's, read in five cases; and it reads the
// justfile as text, since no recipe here may run vitest without the
// flag. THE NAMED MUTANT (M5): a recipe's `pnpm run test` loses its
// --maxWorkers, or the variable stops reading the script — the source
// pin reds naming the line.

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// webWorkersScript is the script, relative to this package's directory
// (go test's working directory).
const webWorkersScript = "../../scripts/web-workers.sh"

// TestWebWorkersScript pins the script's rule: the knob when set (base
// ten; refused otherwise, exit 2, naming the variable), half the cores
// by default, four on a loaded box (openspec improve-build-time, P13),
// the cores less one under CI. The load it reads is a file the test
// writes (TESTORAMA_LOADAVG_FILE), so the box's own load decides
// nothing here. P13's NAMED MUTANTS: >= for >; the load read before
// the variable.
func TestWebWorkersScript(t *testing.T) {
	if _, err := os.Stat(webWorkersScript); err != nil {
		t.Fatalf("the script is gone: %v", err)
	}
	ncpu := runtime.NumCPU()
	half, ci := ncpu/2, ncpu-1
	if half < 1 {
		half = 1
	}
	if ci < 1 {
		ci = 1
	}
	loaded := min(4, half)
	dir := t.TempDir()
	loadFile := func(oneMinute string) string {
		t.Helper()
		f := filepath.Join(dir, "loadavg-"+oneMinute)
		if err := os.WriteFile(f, []byte(oneMinute+" 3.10 2.90 2/1234 4321\n"), 0o600); err != nil { //nolint:gosec // G703: the pin's own file under t.TempDir(), named by its own cases
			t.Fatal(err)
		}
		return "TESTORAMA_LOADAVG_FILE=" + f
	}
	idle := loadFile("0.50")
	run := func(env ...string) (string, int, string) {
		t.Helper()
		cmd := exec.Command("bash", webWorkersScript)
		cmd.Env = append(os.Environ(), "TESTORAMA_WEB_WORKERS=", "CI=", idle) // both unset and the box idle unless a case sets them
		for _, kv := range env {
			name := strings.SplitN(kv, "=", 2)[0]
			for i, e := range cmd.Env {
				if strings.HasPrefix(e, name+"=") {
					cmd.Env = append(cmd.Env[:i], cmd.Env[i+1:]...)
					break
				}
			}
			cmd.Env = append(cmd.Env, kv)
		}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		code := 0
		var ee *exec.ExitError
		switch {
		case errors.As(err, &ee):
			code = ee.ExitCode()
		case err != nil:
			t.Fatalf("run the script: %v", err)
		}
		return strings.TrimSpace(stdout.String()), code, stderr.String()
	}
	pass := func(name string, want int, env ...string) {
		t.Helper()
		out, code, stderr := run(env...)
		if code != 0 || out != strconv.Itoa(want) {
			t.Errorf("%s: stdout %q exit %d stderr %q; want %d and exit 0", name, out, code, stderr, want)
		}
	}
	refuse := func(name, value string) {
		t.Helper()
		out, code, stderr := run("TESTORAMA_WEB_WORKERS=" + value)
		if code != 2 || out != "" || !strings.Contains(stderr, "TESTORAMA_WEB_WORKERS") || !strings.Contains(stderr, "'"+value+"'") {
			t.Errorf("%s: stdout %q exit %d stderr %q; want exit 2, nothing on stdout, the variable and the value named", name, out, code, stderr)
		}
	}
	pass("unset: half the cores", half)
	pass("the knob", 3, "TESTORAMA_WEB_WORKERS=3")
	pass("the knob is read base ten (08 is eight)", 8, "TESTORAMA_WEB_WORKERS=08")
	pass("under CI, unset: the cores less one (vitest's run-mode default)", ci, "CI=true")
	pass("under CI, the knob still wins", 2, "CI=true", "TESTORAMA_WEB_WORKERS=2")
	pass("a load of 12.00 is not above 12: half the cores", half, loadFile("12.00"))
	pass("a load of 12.01: four, or half the cores if fewer", loaded, loadFile("12.01"))
	pass("a load of 15: four, or half the cores if fewer", loaded, loadFile("15.73"))
	pass("a load written without decimals", loaded, loadFile("13"))
	pass("the knob wins over a loaded box", 8, loadFile("15.00"), "TESTORAMA_WEB_WORKERS=8")
	pass("CI keeps its width on a loaded runner", ci, loadFile("15.00"), "CI=true")
	pass("a machine that does not report its load counts as unloaded", half, "TESTORAMA_LOADAVG_FILE="+filepath.Join(dir, "absent"))
	refuse("zero", "0")
	refuse("negative", "-1")
	refuse("a word", "abc")
	refuse("a digit and a letter", "1x")
	refuse("a leading space", " 2")
	refuse("a decimal", "2.5")
}

// TestJustfileWebGatesCarryThePoolCap reads the justfile as text: every
// recipe line that runs the web unit suite passes --maxWorkers from the
// one variable, and the variable reads the script. THE NAMED MUTANT
// (M5): the flag dropped from one recipe, or the variable pointed
// elsewhere — red, naming the line.
func TestJustfileWebGatesCarryThePoolCap(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "justfile"))
	if err != nil {
		t.Fatal(err)
	}
	const flag = "--maxWorkers={{ web_workers }}"
	sites := 0
	for i, line := range strings.Split(string(raw), "\n") {
		if !strings.Contains(line, "pnpm run test") || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		sites++
		if !strings.Contains(line, flag) {
			t.Errorf("justfile:%d runs vitest without the pool cap: %q — every pnpm run test carries %s (fix-micro-2026-12-05-tools, R2)", i+1, strings.TrimSpace(line), flag)
		}
	}
	if sites != 4 {
		t.Errorf("justfile: %d recipes run `pnpm run test`; want 4 (Tier 1's web slice, _web-vitest, _web-test, _check-committed-full's web leg) — a new site must carry the flag, a removed one this count", sites)
	}
	if got := strings.Count(string(raw), `web_workers := shell("bash scripts/web-workers.sh")`); got != 1 {
		t.Errorf("justfile: the web_workers variable reads scripts/web-workers.sh in %d places; want exactly 1", got)
	}
}
