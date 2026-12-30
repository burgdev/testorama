package main

// web_gate_test.go — the pins of THE WEB GATE (openspec
// improve-build-time, R3: P10, P11, P12, P14). The script is run
// DIRECTLY, in a private slot directory, with the shape and the helpers
// of compile_slot_test.go; the memory it reads is a file the test
// writes (TESTORAMA_MEMINFO_FILE). P13, the pool's width under load,
// lives in web_workers_test.go.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// webEnv is a --web run's environment: the private slot directory, the
// gate on, no CI (the memory rule is not asked there), the memory read
// from meminfo and the floor left to the script unless minGB is set.
func webEnv(dir, meminfo, minGB string) []string {
	return append(slotEnv("1", dir), "CI=", "TESTORAMA_MEMINFO_FILE="+meminfo, "TESTORAMA_WEB_MIN_GB="+minGB)
}

// writeMeminfo writes a /proc/meminfo stand-in (whole GB) by a rename,
// so a waiter never reads half a file.
func writeMeminfo(t *testing.T, path string, totalGB, availableGB int) {
	t.Helper()
	tmp := path + ".new"
	body := fmt.Sprintf("MemTotal:       %d kB\nMemFree:          1024 kB\nMemAvailable:   %d kB\n", totalGB<<20, availableGB<<20)
	if err := os.WriteFile(tmp, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}

// startWebHolder starts a --web run that holds on its release file.
func startWebHolder(t *testing.T, name string, env []string, bash, dir string) slotHolder {
	t.Helper()
	h := slotHolder{
		release: filepath.Join(dir, "release-"+name),
		marker:  filepath.Join(dir, "marker-"+name),
	}
	h.slotProc = startSlotProc(t, name, env, "--web", bash, "-c", slotHolderBody, name, h.release, h.marker)
	h.slot = tookSlot(t, h.waitLine(t, "compile-slot: took slot ", slotTakeWithin))
	return h
}

// startWebTaker starts a --web run of one marker.
func startWebTaker(t *testing.T, name string, env []string, bash, dir string) (*slotProc, string) {
	t.Helper()
	marker := filepath.Join(dir, "marker-"+name)
	return startSlotProc(t, name, env, "--web", bash, "-c", slotTakerBody, name, marker), marker
}

// mustRun waits for the taker's marker and clean end.
func mustRun(t *testing.T, p *slotProc, marker string, within time.Duration) {
	t.Helper()
	waitMarker(t, marker, within)
	if err := p.waitExit(t, slotExitWithin); err != nil {
		t.Fatalf("%s: %v; output:\n  %s", p.name, err, strings.Join(p.lines(), "\n  "))
	}
}

// release frees each holder and waits for its clean end.
func release(t *testing.T, holders ...slotHolder) {
	t.Helper()
	for _, h := range holders {
		h.free(t)
		if err := h.waitExit(t, slotExitWithin); err != nil {
			t.Fatalf("%s: %v", h.name, err)
		}
	}
}

// TestWebGateOneWebRunAndAGoGateBeside is P10: a second --web run waits,
// naming the web slot's holder, and holds no compile slot, so a Go gate
// started meanwhile takes the free one. THE NAMED MUTANTS: the web slot
// dropped; the waiter keeping a compile slot.
func TestWebGateOneWebRunAndAGoGateBeside(t *testing.T) {
	bash := slotBash(t)
	dir := t.TempDir()
	mem := filepath.Join(dir, "meminfo")
	writeMeminfo(t, mem, 32, 16)
	env := webEnv(dir, mem, "")

	w1 := startWebHolder(t, "W1", env, bash, dir)
	w2, marker2 := startWebTaker(t, "W2", env, bash, dir)
	got := w2.waitLine(t, "compile-slot: waiting: ", slotTakeWithin)
	if want := fmt.Sprintf("compile-slot: waiting: the web slot is taken (web slot: holder %d)", w1.pid()); got != want {
		t.Fatalf("wait line:\n  got  %q\n  want %q", got, want)
	}
	// Past a poll round, so the waiter has asked again.
	time.Sleep(1500 * time.Millisecond)
	assertNoMarker(t, marker2)

	g := startSlotHolder(t, "G", slotEnv("1", dir), bash, dir)
	if g.slot == w1.slot {
		t.Fatalf("G shares W1's slot %d", g.slot)
	}
	assertNoMarker(t, marker2)
	release(t, g)

	release(t, w1)
	mustRun(t, w2, marker2, slotPollBound)
	if n := countLines(w2, "waiting"); n != 1 {
		t.Errorf("W2 printed %d wait lines for one unchanged reason, want 1:\n  %s", n, strings.Join(w2.lines(), "\n  "))
	}
	// The holder's export: a gate nested in a --web run takes none.
	if got := markerText(t, w1.marker); got != "0" {
		t.Errorf("W1 saw TESTORAMA_COMPILE_SLOTS=%q, want the exported 0", got)
	}
}

// countLines counts the output lines that hold sub.
func countLines(p *slotProc, sub string) int {
	n := 0
	for _, ln := range p.lines() {
		if strings.Contains(ln, sub) {
			n++
		}
	}
	return n
}

// TestWebGateWaitsForACompileSlotAndHoldsNoWebSlot: with both compile
// slots held by Go gates, a --web run waits for one, naming them, and
// keeps the web slot free while it waits.
func TestWebGateWaitsForACompileSlotAndHoldsNoWebSlot(t *testing.T) {
	bash := slotBash(t)
	dir := t.TempDir()
	mem := filepath.Join(dir, "meminfo")
	writeMeminfo(t, mem, 32, 16)
	env := webEnv(dir, mem, "")

	a := startSlotHolder(t, "A", slotEnv("1", dir), bash, dir)
	b := startSlotHolder(t, "B", slotEnv("1", dir), bash, dir)
	w, marker := startWebTaker(t, "W", env, bash, dir)
	waitLineNamesHolders(t, w, map[int]int{a.slot: a.pid(), b.slot: b.pid()})
	// Another --web run finds the web slot free: its line names the
	// compile slots, not W.
	v, markerV := startWebTaker(t, "V", env, bash, dir)
	waitLineNamesHolders(t, v, map[int]int{a.slot: a.pid(), b.slot: b.pid()})
	assertNoMarker(t, marker)
	assertNoMarker(t, markerV)

	release(t, a, b)
	mustRun(t, w, marker, slotPollBound)
	mustRun(t, v, markerV, slotPollBound)
}

// TestWebGateMemory is P11: a --web run short of memory waits with the
// numbers on its line, holding neither the web slot nor a compile slot,
// while a plain run starts; the memory back, it starts. THE NAMED
// MUTANTS: the memory test dropped; asked of every run.
func TestWebGateMemory(t *testing.T) {
	bash := slotBash(t)
	dir := t.TempDir()
	mem := filepath.Join(dir, "meminfo")
	writeMeminfo(t, mem, 32, 4)

	w, marker := startWebTaker(t, "W", webEnv(dir, mem, ""), bash, dir)
	got := w.waitLine(t, "compile-slot: waiting: ", slotTakeWithin)
	if want := "compile-slot: waiting: memory is short: 4 GB available, 6 GB needed"; got != want {
		t.Fatalf("wait line:\n  got  %q\n  want %q", got, want)
	}
	// A new number is no new reason.
	writeMeminfo(t, mem, 32, 5)
	time.Sleep(2500 * time.Millisecond)
	assertNoMarker(t, marker)
	if n := countLines(w, "waiting"); n != 1 {
		t.Errorf("W printed %d wait lines for one unchanged reason, want 1:\n  %s", n, strings.Join(w.lines(), "\n  "))
	}

	// Plain runs are not asked, and W holds neither compile slot.
	plain := append(slotEnv("1", dir), "CI=", "TESTORAMA_MEMINFO_FILE="+mem)
	a := startSlotHolder(t, "A", plain, bash, dir)
	b := startSlotHolder(t, "B", plain, bash, dir)
	release(t, a, b)
	// Nor does W hold the web slot: a --web run with memory takes it.
	rich := filepath.Join(dir, "meminfo-rich")
	writeMeminfo(t, rich, 32, 16)
	v, markerV := startWebTaker(t, "V", webEnv(dir, rich, ""), bash, dir)
	mustRun(t, v, markerV, slotAtOnceBound)
	assertNoMarker(t, marker)

	writeMeminfo(t, mem, 32, 6)
	mustRun(t, w, marker, slotPollBound)
}

// TestWebGateMemoryFloor: the floor's rule, case by case. A run that
// must wait names its need; one that must not starts at once.
func TestWebGateMemoryFloor(t *testing.T) {
	bash := slotBash(t)
	cases := []struct {
		name             string
		total, available int
		minGB            string
		extra            []string
		noMeminfo        bool
		wantLine         string // "" = starts at once
	}{
		{name: "enough", total: 32, available: 6},
		{name: "half a small machine", total: 8, available: 4},
		{name: "short of half a small machine", total: 8, available: 3, wantLine: "3 GB available, 4 GB needed"},
		{name: "a floor of the caller's", total: 32, available: 8, minGB: "10", wantLine: "8 GB available, 10 GB needed"},
		{name: "the caller's floor read base ten", total: 32, available: 8, minGB: "08"},
		{name: "0 turns the rule off", total: 32, available: 1, minGB: "0"},
		{name: "not asked under CI", total: 32, available: 1, extra: []string{"CI=true"}},
		{name: "a machine that does not report", noMeminfo: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			mem := filepath.Join(dir, "meminfo")
			if !c.noMeminfo {
				writeMeminfo(t, mem, c.total, c.available)
			}
			w, marker := startWebTaker(t, "W", append(webEnv(dir, mem, c.minGB), c.extra...), bash, dir)
			if c.wantLine == "" {
				mustRun(t, w, marker, slotAtOnceBound)
				if n := countLines(w, "waiting"); n != 0 {
					t.Errorf("W waited:\n  %s", strings.Join(w.lines(), "\n  "))
				}
				return
			}
			w.waitLine(t, "compile-slot: waiting: memory is short: "+c.wantLine, slotTakeWithin)
			assertNoMarker(t, marker)
		})
	}
}

// TestWebGateRefusesABadFloor: any other value of the variable is a
// usage error before anything runs, the quiet window's runs included.
func TestWebGateRefusesABadFloor(t *testing.T) {
	bash := slotBash(t)
	for _, mode := range []string{"1", "0"} {
		for _, v := range []string{"abc", "-1", "2.5", " 6"} {
			dir := t.TempDir()
			env := append(slotEnv(mode, dir), "CI=", "TESTORAMA_WEB_MIN_GB="+v)
			w, marker := startWebTaker(t, "W", env, bash, dir)
			if err := w.waitExit(t, slotExitWithin); err == nil || exitCode(err) != 2 {
				t.Fatalf("mode %s, %q: exit = %v (%d), want 2", mode, v, err, exitCode(err))
			}
			w.waitLine(t, "compile-slot: TESTORAMA_WEB_MIN_GB must be a whole number of GB (0 turns the memory rule off); got '"+v+"'", time.Second)
			assertNoMarker(t, marker)
		}
	}
}

// runCombined runs bin to its end and returns its output.
func runCombined(bin string, args, env []string) (string, error) {
	cmd := exec.Command(bin, args...) //nolint:gosec // G204: the pin starts the repository's own slot script on a fixed argv; no untrusted input
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestSlotChildrenCarryTheOOMScore is P12: the command the script runs,
// and its own children, read at least 900 from their oom_score_adj; a
// higher value stays. The parent writes its own value first (a test run
// that sits inside the slot inherited 900 and would prove nothing).
// THE NAMED MUTANTS: the write dropped; an unconditional write.
func TestSlotChildrenCarryTheOOMScore(t *testing.T) {
	bash := slotBash(t)
	const own = "/proc/self/oom_score_adj"
	if _, err := os.Stat(own); err != nil {
		t.Skipf("no %s here", own)
	}
	// parent starts `bash compile-slot.sh argv` from a shell that first
	// sets its own score; a shell that cannot says so.
	parent := func(start int, mode string, argv ...string) []string {
		t.Helper()
		dir := t.TempDir()
		mem := filepath.Join(dir, "meminfo")
		writeMeminfo(t, mem, 32, 16)
		script := `echo "$1" 2>/dev/null >/proc/$$/oom_score_adj || { echo CANNOT; exit 0; }; shift; exec "$@"`
		args := append([]string{"-c", script, "parent", strconv.Itoa(start), bash, compileSlotScript}, argv...)
		out, err := runCombined(bash, args, append(webEnv(dir, mem, ""), "TESTORAMA_COMPILE_SLOTS="+mode))
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if lines[0] == "CANNOT" {
			t.Skipf("this process may not set its oom_score_adj to %d", start)
		}
		return lines
	}
	read := []string{bash, "-c", "cat " + own}
	for _, c := range []struct {
		name  string
		start int
		mode  string
		web   bool
		want  string
	}{
		{name: "a slotted run", start: 500, mode: "1", want: "900"},
		{name: "the quiet window", start: 500, mode: "0", want: "900"},
		{name: "a web run", start: 500, mode: "1", web: true, want: "900"},
		{name: "a higher value stays", start: 950, mode: "1", want: "950"},
	} {
		argv := read
		if c.web {
			argv = append([]string{"--web"}, read...)
		}
		lines := parent(c.start, c.mode, argv...)
		if got := lines[len(lines)-1]; got != c.want {
			t.Errorf("%s from %d: the child's child reads %q, want %s", c.name, c.start, got, c.want)
		}
	}
}

// webCommand matches a line that builds or type-checks the web app.
var webCommand = regexp.MustCompile(`pnpm (run )?(build|check)\b|\bvue-tsc\b|\bvite build\b`)

// webGated matches a line whose web command is run by the gate itself.
var webGated = regexp.MustCompile(`compile-slot\.sh"? --web (bash -c "$|pnpm (run )?(build|check)\b)`)

// webReads: the exact forms by which a line READS the installed type
// checker, naming it and running nothing. Each is taken out of the line
// before webCommand reads it; the rest of the line is read as any other,
// so a run beside a form is still a site. An allowlist of FORMS, never of
// lines or of files, and it stays this short: a new read joins it by its
// exact form, with its reason (openspec
// fix-small-2026-12-30-lane-workspace-web-gate-pin).
var webReads = []string{
	// scripts/web-types-seed.sh, seed_key: the installed version of
	// vue-tsc is the seed's key; that substitution alone runs no check.
	`"$(version vue-tsc)"`,
	// scripts/lane-workspace.sh, holds_type_check: the loop head names the
	// two packages the type seed keys on; its body reads each package.json
	// for the version.
	`for pkg in typescript vue-tsc; do`,
	// scripts/lane-workspace.sh, shared_install: its refusal names what the
	// shared install must hold; a message runs nothing.
	`(typescript and vue-tsc under it)`,
}

// TestEveryWebBuildAndCheckGoesThroughTheGate is P14: every recipe or
// script line that builds or checks the web app, read from both
// justfiles, scripts/ and web/tests/journey/, goes through --web; a
// script that builds in another clone calls its OWN tree's slot script
// (that clone's may predate --web and refuse it). The train's check is
// the one that reads no cache: its line carries --force. A line that only
// READS the installed type checker (webReads) is no site. THE NAMED
// MUTANTS: one call site back on the plain slot; one back on the clone's
// script; --force dropped from the train's check; a read's form dropped
// from webReads; a run beside a read's form.
func TestEveryWebBuildAndCheckGoesThroughTheGate(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	files := []string{"justfile", "web/justfile"}
	for _, pattern := range []string{"scripts/*.sh", "scripts/*.mjs", "web/tests/journey/*.sh"} {
		m, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil || len(m) == 0 {
			t.Fatalf("%s: %v %v", pattern, m, err)
		}
		for _, f := range m {
			rel, err := filepath.Rel(root, f)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, filepath.ToSlash(rel))
		}
	}
	// The evidence-pair scripts build in the clone they are given, whose
	// slot script may predate --web.
	pairs := []string{
		"scripts/declared-pair.sh",
		"scripts/git-link-evidence-pair.sh",
		"scripts/packs-evidence-pair.sh",
		"scripts/projects-repo-key-pair.sh",
	}
	var sites []string
	stepsCalls, bundleStepsCalls := 0, 0
	for _, file := range files {
		if file == "scripts/compile-slot.sh" {
			continue // the gate itself
		}
		b, err := os.ReadFile(filepath.Join(root, file)) //nolint:gosec // G304: the repository's own files, named or globbed above
		if err != nil {
			t.Fatal(err)
		}
		recipe, inGatedBlock := "", false
		for i, line := range strings.Split(string(b), "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
				continue
			}
			if strings.HasSuffix(file, "justfile") && line != "" && line == strings.TrimLeft(line, " \t[") {
				if name, _, ok := strings.Cut(line, ":"); ok && !strings.HasPrefix(line, "export ") {
					recipe, _, _ = strings.Cut(name, " ")
					continue
				}
			}
			if recipe == "_check-committed-full" && strings.Contains(line, "pnpm run check") && !strings.Contains(line, "pnpm run check --force ") {
				t.Errorf("%s:%d is the train's check and reads no cache (--force): %q", file, i+1, trimmed)
			}
			if strings.HasSuffix(trimmed, `just _web-build-steps`) {
				stepsCalls++
				if !strings.HasSuffix(trimmed, `scripts/compile-slot.sh --web just _web-build-steps`) {
					t.Errorf("%s:%d reaches _web-build-steps past the web gate: %q", file, i+1, trimmed)
				}
			}
			if strings.HasSuffix(trimmed, `just _web-bundle-steps`) {
				bundleStepsCalls++
				if !strings.HasSuffix(trimmed, `scripts/compile-slot.sh --web just _web-bundle-steps`) {
					t.Errorf("%s:%d reaches _web-bundle-steps past the web gate: %q", file, i+1, trimmed)
				}
			}
			if inGatedBlock && strings.HasPrefix(trimmed, `"`) {
				inGatedBlock = false
			}
			if m := webGated.FindStringSubmatch(line); m != nil && strings.HasPrefix(m[1], "bash -c") {
				inGatedBlock = true
				own := `bash "$RECIPE_ROOT/scripts/compile-slot.sh" --web`
				if file == "web/tests/journey/viewer-cookie-recipe.sh" {
					own = `bash "$ROOT/scripts/compile-slot.sh" --web`
				}
				if (slices.Contains(pairs, file) || file == "web/tests/journey/viewer-cookie-recipe.sh") && !strings.Contains(line, own) {
					t.Errorf("%s:%d builds in another clone and must call its own tree's slot script (%s): %q", file, i+1, own, trimmed)
				}
				continue
			}
			// A line that READS the installed type checker (webReads) is no
			// site: each read's form is taken out before the match.
			code := line
			for _, read := range webReads {
				code = strings.ReplaceAll(code, read, "")
			}
			if !webCommand.MatchString(code) || strings.Contains(line, "cd docs-site") || strings.HasPrefix(trimmed, "echo ") {
				continue
			}
			where := file
			if recipe != "" {
				where += " " + recipe
			}
			sites = append(sites, where)
			// The two steps recipes are unslotted: their callers take the
			// gate (the counts below).
			if webGated.MatchString(line) || inGatedBlock || (file == "justfile" && (recipe == "_web-build-steps" || recipe == "_web-bundle-steps")) {
				continue
			}
			t.Errorf("%s:%d builds or checks the web app outside the web gate (scripts/compile-slot.sh --web): %q", file, i+1, trimmed)
		}
	}
	want := []string{
		"justfile _web-build-steps",
		"justfile _web-bundle-steps",
		"justfile _web-test",
		"justfile _check-committed-full",
		"justfile _web-types",
		"web/justfile build",
		"web/justfile check",
		"web/tests/journey/viewer-cookie-recipe.sh",
		"scripts/declared-pair.sh",
		"scripts/git-link-evidence-pair.sh",
		"scripts/packs-evidence-pair.sh",
		"scripts/projects-repo-key-pair.sh",
		"scripts/web-types-seed.sh",
	}
	slices.Sort(sites)
	slices.Sort(want)
	if !slices.Equal(sites, want) {
		t.Errorf("the web build and check sites are\n  %q\nwant\n  %q\n(a new site goes through --web and joins this list)", sites, want)
	}
	if stepsCalls != 1 {
		t.Errorf("_web-build-steps is run from %d places, want 1 (_web-build)", stepsCalls)
	}
	if bundleStepsCalls != 1 {
		t.Errorf("_web-bundle-steps is run from %d places, want 1 (_web-bundle)", bundleStepsCalls)
	}
}

// TestWebWorkspaceNeverInstallsBeforeARun — a lane's web/node_modules is
// another tree's install, linked; a pnpm whose default installs before
// `run` or `exec` would install through the link (openspec
// fix-micro-2026-12-29-docs-and-gates, item 9). THE NAMED MUTANT: the line
// gone, or `install`, reds.
func TestWebWorkspaceNeverInstallsBeforeARun(t *testing.T) {
	if got := readYAML(t, "../../web/pnpm-workspace.yaml")["verifyDepsBeforeRun"]; got != false {
		t.Errorf("web/pnpm-workspace.yaml: verifyDepsBeforeRun = %v, want false", got)
	}
}
