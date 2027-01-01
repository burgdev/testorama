package main

// docs_shots_test.go — THE PINS of the docs screenshot capture (openspec
// add-docs-screenshots-ci, design 8): the shot table's selectors, the
// workflow's trigger paths, the gate on the manifest, the freshness meta by
// content address, and the refusal's two lawful ways.
//
// THE TABLE IS DATA (scripts/docs-shots.table.json): this file reads it as
// the capture does. Every data-testid a kind's `ready` selector or a click
// names SHALL exist under web/src (.vue, .ts, .tsx):
//
//	L1  literally — a file carries data-testid="<id>" (either quote); or
//	L2  through a dynamic test id — a file carries the template
//	    `data-testid="<prefix>-${…}"` whose prefix is the id's up to its
//	    last hyphen AND lists the id's key (`key: '<key>'`, the iterating
//	    list). The key rule is what reds settings-nav-notifications: its
//	    prefix is dynamic (SettingsView.vue's settings-nav-${s.key}) and its
//	    key left that file for Preferences.
//
// Red names the kind and the selector. The fixtures pin the rule itself:
// the three ids that drifted (cases-table, board-menu — no literal, no
// dynamic prefix; settings-nav-notifications — the key rule) read absent;
// the three live settings-nav-* read present by L2.
//
// THE NAMED MUTANTS (each applied to the pin or the script, red, restored
// with sha256 before and after — the lane's record):
//
//	M1 the key rule dropped → settings-nav-notifications reads present (red);
//	M2 the dynamic rule dropped → the three live settings-nav-* read absent
//	   (the live table reds);
//	M3 the walk skips .vue → every kind reds;
//	M4 a guard message without one of the two ways → the message pin reds;
//	M5 --gate exits 0 over a failed kind → the gate pin reds (a fixture
//	   manifest, no browser);
//	M6 --ensure marks the meta fresh with an old kind → the meta pin reds;
//	M7 --ensure compares dates again → the shallow-clone case reads stale
//	   over an equal tree (the meta pin reds);
//	M8 retired with the plan step (the capture's workflow uses GitHub's own
//	   paths filter);
//	M9 web/vite.config.ts dropped from the workflow's paths → the paths pin
//	   reds.
//
// THE FIX ROUND'S (the code review's D1–D3): the refresh push's lease
// bound to the live remote value (D1), a `captured` kind without its pair on
// disk counted missing (D2), four more trigger globs pinned (D3):
//
//	M10 the bare --force-with-lease in the workflow → the second push is
//	   rejected (stale info) → the lease pin reds;
//	M11 the `hasPair &&` dropped from --ensure → a captured kind without
//	   its pair reads captured → the meta pin reds;
//	M12 examples/demo/tests/large/** dropped from the workflow's paths →
//	   the paths pin reds (and each of the four by name).
//
// node and git are the scripts' own tools: absent, the legs that need them
// skip naming it (a skip is reported, never silent).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	shotsTablePath  = "../../scripts/docs-shots.table.json"
	shotsScript     = "scripts/docs-screenshots.mjs"
	captureWorkflow = "../../.github/workflows/docs-screenshots.yml"
	webSrc          = "../../web/src"
	developmentDoc  = "../../DEVELOPMENT.md"
	shotsIgnoreGlob = "'docs-site/static/screenshots/**'"
	shotsTableGlob  = "scripts/docs-shots.table.json"
)

// The five workflows that fire on pull_request. Three ignore the refresh pull
// request's paths (R-D1); ci.yaml and security.yml ignore no path on a pull
// request, since their checks are required and a workflow that never starts
// would block its pull request (openspec add-pr-workflow, design 7).
var (
	prIgnoreWorkflow   = []string{"build.yml", "docker.yml", "dogfood.yml"}
	prRequiredWorkflow = []string{"ci.yaml", "security.yml"}
)

type shotsKind struct {
	Name   string   `json:"name"`
	Alt    string   `json:"alt"`
	Needs  []string `json:"needs"`
	Path   string   `json:"path"`
	Ready  string   `json:"ready"`
	Clicks []string `json:"clicks"`
}

type shotsTable struct {
	WebPaths []string    `json:"webPaths"`
	Kinds    []shotsKind `json:"kinds"`
}

func readShotsTable(t *testing.T) shotsTable {
	t.Helper()
	raw, err := os.ReadFile(shotsTablePath)
	if err != nil {
		t.Fatalf("the shot table is gone: %v", err)
	}
	var table shotsTable
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatalf("the shot table does not parse: %v", err)
	}
	if len(table.Kinds) == 0 || len(table.WebPaths) == 0 {
		t.Fatalf("the shot table carries no kinds or no webPaths")
	}
	return table
}

var (
	testidToken  = regexp.MustCompile(`data-testid=["']([^"']+)["']`)
	literalToken = regexp.MustCompile(`data-testid=["']([A-Za-z0-9_.:-]+)["']`)
	dynamicToken = regexp.MustCompile(`data-testid=["']` + "`" + `([A-Za-z0-9_.:-]+)-\$\{`)
	keyLiteral   = regexp.MustCompile(`key:\s*['"]([A-Za-z0-9_.:-]+)['"]`)
)

// webFiles reads every .vue/.ts/.tsx under web/src (path → text).
func webFiles(t *testing.T, skipVue bool) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(webSrc, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		switch filepath.Ext(path) {
		case ".vue":
			if skipVue {
				return nil
			}
		case ".ts", ".tsx":
		default:
			return nil
		}
		raw, rerr := os.ReadFile(path) //nolint:gosec // G304, G122: web/src's own files, walked from the repository root; no untrusted input
		if rerr != nil {
			return rerr
		}
		files[filepath.ToSlash(path)] = string(raw)
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", webSrc, err)
	}
	if len(files) == 0 {
		t.Fatalf("no .vue/.ts/.tsx under %s", webSrc)
	}
	return files
}

// testidPresent reports whether an id exists under the files by L1 or L2,
// with the rule that found it (the dynamic rule keyed on the id's prefix
// up to its last hyphen and the key that file lists).
func testidPresent(id string, files map[string]string, allowDynamic, allowKey bool) (bool, string) {
	for path, text := range files {
		for _, m := range literalToken.FindAllStringSubmatch(text, -1) {
			if m[1] == id {
				return true, "literal in " + path
			}
		}
	}
	if !allowDynamic {
		return false, "no literal; the dynamic rule is off"
	}
	cut := strings.LastIndex(id, "-")
	if cut < 0 {
		return false, "no literal; the id has no prefix for a dynamic test id"
	}
	prefix, key := id[:cut+1], id[cut+1:]
	for path, text := range files {
		for _, m := range dynamicToken.FindAllStringSubmatch(text, -1) {
			if m[1]+"-" != prefix {
				continue
			}
			if !allowKey {
				return true, "dynamic prefix in " + path + " (the key rule is off)"
			}
			for _, k := range keyLiteral.FindAllStringSubmatch(text, -1) {
				if k[1] == key {
					return true, "dynamic test id with key '" + key + "' in " + path
				}
			}
			return false, "the dynamic prefix is in " + path + " but its key '" + key + "' is not listed there"
		}
	}
	return false, "no literal and no dynamic prefix under web/src"
}

func kindTestids(k shotsKind) []string {
	var ids []string
	seen := map[string]bool{}
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, m := range testidToken.FindAllStringSubmatch(k.Ready, -1) {
		add(m[1])
	}
	for _, c := range k.Clicks {
		add(c)
	}
	sort.Strings(ids)
	return ids
}

// TestDocsShotsTableSelectorsPresent — the live table: every id present.
func TestDocsShotsTableSelectorsPresent(t *testing.T) {
	table := readShotsTable(t)
	files := webFiles(t, false)
	for _, k := range table.Kinds {
		for _, id := range kindTestids(k) {
			ok, why := testidPresent(id, files, true, true)
			if !ok {
				t.Errorf("kind %q names data-testid=%q: absent under web/src (%s)", k.Name, id, why)
			} else if testing.Verbose() {
				t.Logf("kind %q: %q present (%s)", k.Name, id, why)
			}
		}
	}
}

// TestDocsShotsSelectorRule — the rule's fixtures: the three drifted ids
// absent for the stated reason, the three live settings-nav-* present by
// the key rule, the walk sees .vue.
func TestDocsShotsSelectorRule(t *testing.T) {
	files := webFiles(t, false)
	absent := map[string]string{
		"cases-table":                "no literal and no dynamic prefix",
		"board-menu":                 "no literal and no dynamic prefix",
		"settings-nav-notifications": "its key 'notifications' is not listed",
	}
	for id, want := range absent {
		ok, why := testidPresent(id, files, true, true)
		if ok {
			t.Errorf("%q reads present (%s); the fixture says absent — %s", id, why, want)
		}
		if !strings.Contains(why, want) {
			t.Errorf("%q: absent for %q, the fixture names %q", id, why, want)
		}
	}
	for _, id := range []string{"settings-nav-general", "settings-nav-spaces", "settings-nav-requirements"} {
		ok, why := testidPresent(id, files, true, true)
		if !ok {
			t.Errorf("%q reads absent (%s); the live settings view lists its key", id, why)
		}
		if !strings.Contains(why, "dynamic") {
			t.Errorf("%q present by %q; the fixture says the dynamic key rule", id, why)
		}
	}
	if _, why := testidPresent("settings-nav-general", files, true, false); !strings.Contains(why, "key rule is off") {
		t.Errorf("with the key rule off the id should read present by the prefix alone; got %q", why)
	}
	// the walk's .vue leg matters: ids that live in .vue files alone
	// vanish when the walk skips them (M3's red)
	vueless := webFiles(t, true)
	for _, id := range []string{"notif-create-open", "builder-editbar", "cases-list"} {
		if ok, _ := testidPresent(id, vueless, true, true); ok {
			t.Errorf("%q reads present without the .vue files — the fixture expected it to vanish (M3)", id)
		}
	}
}

// TestDocsShotsWorkflowPaths — the two docs workflows run on a push to
// `main` only when a page under docs-site/ moved (openspec
// fix-micro-2026-12-29-docs-and-gates, item 6: the owner's words), else by
// hand; the capture leaves out its own refresh directory, whose landing
// would otherwise start the next capture. Of the five pull_request workflows
// the three with no required check ignore that directory alone (R-D1), ci and
// security ignore nothing, and none ignores the shot table.
func TestDocsShotsWorkflowPaths(t *testing.T) {
	raw, err := os.ReadFile(captureWorkflow)
	if err != nil {
		t.Fatalf("the capture workflow is gone: %v", err)
	}
	text := string(raw)
	for path, want := range map[string][]any{
		"../../.github/workflows/docs.yml": {"docs-site/**"},
		captureWorkflow:                    {"docs-site/**", "!docs-site/static/screenshots/**"},
	} {
		on, _ := readYAML(t, path)["on"].(map[string]any)
		if _, ok := on["workflow_dispatch"]; !ok || len(on) != 2 {
			t.Errorf("%s: the triggers are push and workflow_dispatch alone, got %v", path, on)
		}
		push, _ := on["push"].(map[string]any)
		if got, _ := push["paths"].([]any); !reflect.DeepEqual(got, want) || len(push) != 2 {
			t.Errorf("%s: push is branches and paths %v alone, got %v", path, want, push)
		}
	}
	if strings.Contains(text, "needs:") {
		t.Errorf("the capture workflow shares nothing with the docs deploy: no `needs:` (design R14)")
	}
	for _, name := range append(append([]string{}, prIgnoreWorkflow...), prRequiredWorkflow...) {
		raw, err := os.ReadFile(filepath.Join("../../.github/workflows", name)) //nolint:gosec // G304: the repository's own workflows, name from the fixed lists above; no untrusted input
		if err != nil {
			t.Fatalf("%s is gone: %v", name, err)
		}
		if strings.Contains(string(raw), "'"+shotsTableGlob+"'") {
			t.Errorf("%s: the shot table %s is CODE and must run CI — never in paths-ignore (the master's ruling on flag (a))", name, shotsTableGlob)
		}
	}
	prTrigger := func(name string) map[string]any {
		on, _ := readYAML(t, filepath.Join("../../.github/workflows", name))["on"].(map[string]any)
		trigger, ok := on["pull_request"]
		if !ok {
			t.Errorf("%s: no pull_request trigger", name)
		}
		pr, _ := trigger.(map[string]any)
		return pr
	}
	refresh := strings.Trim(shotsIgnoreGlob, "'")
	for _, name := range prIgnoreWorkflow {
		if got, _ := prTrigger(name)["paths-ignore"].([]any); !slices.Contains(got, any(refresh)) {
			t.Errorf("%s: the refresh pull request's paths-ignore does not name %s (R-D1): %v", name, refresh, got)
		}
	}
	for _, name := range prRequiredWorkflow {
		pr := prTrigger(name)
		for _, filter := range []string{"paths", "paths-ignore"} {
			if got, ok := pr[filter]; ok {
				t.Errorf("%s: pull_request carries %s %v — a required check that never starts blocks its pull request", name, filter, got)
			}
		}
	}
}

// ── the gate and the meta: the script's own legs, run on fixtures ──

func nodeAvailable(t *testing.T) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skipf("node is not on PATH: the gate and meta legs run the capture script; skipping (named, never silent)")
	}
	return node
}

func gitAvailable(t *testing.T) string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skipf("git is not on PATH: the content-address leg needs a repository; skipping (named, never silent)")
	}
	return git
}

func runNode(t *testing.T, env map[string]string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(nodeAvailable(t), append([]string{shotsScript}, args...)...) //nolint:gosec // G204: node from PATH on the repository's own script and the test's own arguments; no untrusted input
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), "DOCS_SHOTS_DIR="+env["dir"], "DOCS_SHOTS_REG_DIR="+env["reg"], "DOCS_SHOTS_REPO="+env["repo"])
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	rc := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		rc = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("node %v: %v", args, err)
	}
	return out.String(), errb.String(), rc
}

// capturedAtNow — the fixtures' capture time: the test sets it to the
// moment the manifest is written, so a commit BEFORE it (the web's) reads
// fresh by dates too and only the shallow boundary (a later ledger commit)
// tells the date compare from the content address (M7's named case).
var capturedAtNow = "2026-12-19T10:00:00.000Z"

func writeManifest(t *testing.T, dir string, kinds map[string]map[string]any, webHash string) {
	t.Helper()
	m := map[string]any{"schema": 2, "capturedAt": capturedAtNow, "commit": "0123456789abcdef", "webHash": webHash, "base": "http://127.0.0.1:1", "kinds": kinds, "shots": []any{}}
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), append(raw, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}

func allKindsCaptured(table shotsTable) map[string]map[string]any {
	kinds := map[string]map[string]any{}
	for _, k := range table.Kinds {
		kinds[k.Name] = map[string]any{"state": "captured", "capturedAt": capturedAtNow, "commit": "0123456789abcdef"}
	}
	return kinds
}

// TestDocsShotsGate — `--gate <manifest.json>`: green iff every kind is
// captured (M5's seam; a failed kind reds, a v1 manifest reads old and reds).
func TestDocsShotsGate(t *testing.T) {
	table := readShotsTable(t)
	dir := t.TempDir()
	env := map[string]string{"dir": dir, "reg": t.TempDir(), "repo": "../.."}
	green := filepath.Join(dir, "green.json")
	raw, _ := json.Marshal(map[string]any{"schema": 2, "kinds": allKindsCaptured(table)})
	if err := os.WriteFile(green, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if out, _, rc := runNode(t, env, "--gate", green); rc != 0 {
		t.Errorf("--gate over an all-captured manifest exited %d: %s", rc, out)
	}
	red := allKindsCaptured(table)
	red[table.Kinds[0].Name] = map[string]any{"state": "failed", "error": "TimeoutError: waiting for locator"}
	redFile := filepath.Join(dir, "failed.json")
	raw, _ = json.Marshal(map[string]any{"schema": 2, "kinds": red})
	if err := os.WriteFile(redFile, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if out, errb, rc := runNode(t, env, "--gate", redFile); rc == 0 {
		t.Errorf("--gate over a manifest with a failed kind exited 0 — the workflow would publish a partial capture; stderr: %s stdout: %s", errb, out)
	} else if !strings.Contains(errb, table.Kinds[0].Name) {
		t.Errorf("--gate red names the kind; got %q", errb)
	}
	v1 := filepath.Join(dir, "v1.json")
	raw, _ = json.Marshal(map[string]any{"capturedAt": "2026-11-19T14:49:33.928Z", "commit": "1828cb1", "shots": []any{}})
	if err := os.WriteFile(v1, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, rc := runNode(t, env, "--gate", v1); rc == 0 {
		t.Errorf("--gate over a v1 manifest (every kind old) exited 0")
	}
}

// contentAddress mirrors the script's webHash: sha256 over `git ls-tree -r
// HEAD -- <webPaths>` (trimmed, one trailing newline).
func contentAddress(t *testing.T, repo string, paths []string) string {
	t.Helper()
	out, err := exec.Command(gitAvailable(t), append([]string{"-C", repo, "ls-tree", "-r", "HEAD", "--"}, paths...)...).Output() //nolint:gosec // G204: git from PATH on a fixed argv over the test's own repository; no untrusted input
	if err != nil {
		t.Fatalf("git ls-tree in %s: %v", repo, err)
	}
	sum := sha256.Sum256(append([]byte(strings.TrimSpace(string(out))), '\n'))
	return hex.EncodeToString(sum[:])
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command(gitAvailable(t), append([]string{"-C", dir, "-c", "user.name=pin", "-c", "user.email=pin@example.test", "-c", "commit.gpgsign=false"}, args...)...) //nolint:gosec // G204: git from PATH on the test's own temp repository and the test's own arguments; no untrusted input
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
}

// TestDocsShotsEnsureByContentAddress — `--ensure` writes the meta by the
// content address: an equal tree reads fresh even on a depth-1 checkout
// whose boundary commit touched nothing under web/src (the date compare
// read that stale — M7); a kind `old` reads stale, never fresh (M6); a
// changed tree reads stale.
func TestDocsShotsEnsureByContentAddress(t *testing.T) {
	table := readShotsTable(t)
	gitAvailable(t)
	capturedAtNow = time.Now().UTC().Format(time.RFC3339Nano)
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q", "-b", "main")
	// the keyed paths as the repository carries them: web/src and
	// web/public are directories (one file inside each), the rest files
	for _, p := range table.WebPaths {
		if strings.HasSuffix(p, "/src") || strings.HasSuffix(p, "/public") {
			if err := os.MkdirAll(filepath.Join(repo, p), 0o750); err != nil {
				t.Fatal(err)
			}
			p = p + "/one.ts"
		} else if err := os.MkdirAll(filepath.Join(repo, filepath.Dir(p)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, p), []byte("v1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "the web's source and build inputs")
	hash := contentAddress(t, repo, table.WebPaths)

	shots := t.TempDir()
	for _, k := range table.Kinds {
		for _, theme := range []string{"light", "dark"} {
			if err := os.WriteFile(filepath.Join(shots, k.Name+"-"+theme+".png"), []byte("png"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	reg := t.TempDir()
	env := map[string]string{"dir": shots, "reg": reg, "repo": repo}
	writeManifest(t, shots, allKindsCaptured(table), hash)
	runNode(t, env, "--ensure")
	meta := readMeta(t, reg)
	if meta.Web != "fresh" || meta.State != "fresh" || meta.Captured != len(table.Kinds) {
		t.Errorf("an equal tree with every kind captured reads web=%q state=%q captured=%d; want fresh/fresh/%d", meta.Web, meta.State, meta.Captured, len(table.Kinds))
	}

	// a ledger commit after the capture (nothing under the keyed paths),
	// then a depth-1 checkout of it: the listing equals, the boundary's
	// date is later than the capture's — the date compare read stale. The
	// commit waits past a second boundary so the two dates separate (git
	// dates have second resolution; the test runs faster than that).
	time.Sleep(1100 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(repo, "LEDGER.md"), []byte("a ledger line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "Ledger: a commit that touches nothing under the keyed paths")
	shallow := t.TempDir()
	gitIn(t, shallow, "clone", "-q", "--depth", "1", "file://"+repo, shallow)
	env["repo"] = shallow
	runNode(t, env, "--ensure")
	meta = readMeta(t, reg)
	if meta.Web != "fresh" || meta.State != "fresh" {
		t.Errorf("a depth-1 checkout whose boundary commit touched nothing under the keyed paths reads web=%q state=%q; the content address says fresh (the date compare said stale)", meta.Web, meta.State)
	}

	// a changed tree reads stale
	if err := os.WriteFile(filepath.Join(repo, "web/src", "changed.ts"), []byte("export const changed = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "web: a change under web/src")
	env["repo"] = repo
	runNode(t, env, "--ensure")
	meta = readMeta(t, reg)
	if meta.Web != "stale" || meta.State != "stale" {
		t.Errorf("a changed tree reads web=%q state=%q; want stale/stale", meta.Web, meta.State)
	}

	// an old kind is never fresh, even over an equal tree: back to the
	// first commit's tree (drop the change), one kind `old`
	gitIn(t, repo, "rm", "-q", "web/src/changed.ts")
	gitIn(t, repo, "commit", "-q", "-m", "web: revert the change")
	kinds := allKindsCaptured(table)
	kinds[table.Kinds[3].Name] = map[string]any{"state": "old", "capturedAt": "2026-11-19T14:49:33.928Z", "commit": "1828cb1"}
	writeManifest(t, shots, kinds, contentAddress(t, repo, table.WebPaths))
	runNode(t, env, "--ensure")
	meta = readMeta(t, reg)
	if meta.State != "stale" || meta.Web != "fresh" || len(meta.Older) != 1 || meta.Older[0].Name != table.Kinds[3].Name || meta.Captured != len(table.Kinds)-1 {
		t.Errorf("an old kind over an equal tree reads state=%q web=%q older=%v captured=%d; want stale/fresh/[%s]/%d", meta.State, meta.Web, meta.Older, meta.Captured, table.Kinds[3].Name, len(table.Kinds)-1)
	}
	registry := readRegistry(t, reg)
	if registry[table.Kinds[3].Name] != "real" {
		t.Errorf("an old kind with its pair on disk shows the real pair; registry says %q", registry[table.Kinds[3].Name])
	}
	// a failed kind without a previous pair is the placeholder
	kinds[table.Kinds[3].Name] = map[string]any{"state": "failed", "error": "timeout"}
	writeManifest(t, shots, kinds, hash)
	if err := os.Remove(filepath.Join(shots, table.Kinds[3].Name+"-light.png")); err != nil {
		t.Fatal(err)
	}
	runNode(t, env, "--ensure")
	registry = readRegistry(t, reg)
	if registry[table.Kinds[3].Name] != "placeholder" || len(readMeta(t, reg).Missing) != 1 {
		t.Errorf("a failed kind without a pair is the placeholder and is named missing; registry %q, missing %v", registry[table.Kinds[3].Name], readMeta(t, reg).Missing)
	}

	// a CAPTURED kind whose pair is not on disk (the code review's D2: a
	// hand deletion, a merge that dropped a PNG, a rename without the
	// manifest) is missing — never counted captured, never fresh over an
	// absent pair; the half-pair case too
	writeManifest(t, shots, allKindsCaptured(table), contentAddress(t, repo, table.WebPaths))
	if err := os.WriteFile(filepath.Join(shots, table.Kinds[3].Name+"-light.png"), []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	light := filepath.Join(shots, table.Kinds[0].Name+"-light.png")
	if err := os.Remove(light); err != nil {
		t.Fatal(err)
	}
	runNode(t, env, "--ensure")
	meta = readMeta(t, reg)
	registry = readRegistry(t, reg)
	if meta.State != "stale" || meta.Web != "fresh" || meta.Captured != len(table.Kinds)-1 || len(meta.Missing) != 1 || meta.Missing[0] != table.Kinds[0].Name || registry[table.Kinds[0].Name] != "placeholder" {
		t.Errorf("a captured kind without its pair on disk reads state=%q web=%q captured=%d missing=%v registry=%q; want stale/fresh/%d/[%s]/placeholder", meta.State, meta.Web, meta.Captured, meta.Missing, registry[table.Kinds[0].Name], len(table.Kinds)-1, table.Kinds[0].Name)
	}
	if out, _, rc := runNode(t, env, "--gate", filepath.Join(shots, "manifest.json")); rc != 0 {
		t.Errorf("--gate reads the manifest alone (the kind is captured there): rc %d: %s", rc, out)
	}
}

type shotsMeta struct {
	State    string `json:"state"`
	Web      string `json:"web"`
	Captured int    `json:"captured"`
	Older    []struct {
		Name string `json:"name"`
	} `json:"older"`
	Missing []string `json:"missing"`
}

func readMeta(t *testing.T, reg string) shotsMeta {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(reg, "shots-meta.json")) //nolint:gosec // G304: a file the script under test wrote under the test's own t.TempDir(); no untrusted input
	if err != nil {
		t.Fatalf("--ensure wrote no shots-meta.json: %v", err)
	}
	var m shotsMeta
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("shots-meta.json does not parse: %v\n%s", err, raw)
	}
	return m
}

func readRegistry(t *testing.T, reg string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(reg, "shots.json")) //nolint:gosec // G304: a file the script under test wrote under the test's own t.TempDir(); no untrusted input
	if err != nil {
		t.Fatalf("--ensure wrote no shots.json: %v", err)
	}
	var r map[string]string
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatalf("shots.json does not parse: %v", err)
	}
	return r
}

// TestDocsShotsRefusalNamesBothWays — the guard's message names the two
// lawful ways in all three homes (R12): `just docs screenshots` (the
// scratch demo of its own) and `DEMO_FORCE=1`.
func TestDocsShotsRefusalNamesBothWays(t *testing.T) {
	cases := map[string]func(string) string{
		demoSeedScript: func(text string) string {
			i := strings.Index(text, "demo guard:")
			if i < 0 {
				return ""
			}
			return text[i:]
		},
		justfile: func(text string) string {
			i := strings.Index(text, `echo "demo guard: .demo carries`)
			if i < 0 {
				return ""
			}
			return text[i:]
		},
		developmentDoc: func(text string) string {
			i := strings.Index(text, "### Run the demo suite")
			if i < 0 {
				return ""
			}
			return text[i:]
		},
	}
	for path, window := range cases {
		raw, err := os.ReadFile(path) //nolint:gosec // G304: the repository's own seed script, justfile and DEVELOPMENT.md, read as text; no untrusted input
		if err != nil {
			t.Fatalf("%s is gone: %v", path, err)
		}
		w := window(string(raw))
		if w == "" {
			t.Fatalf("%s: the guard's window is not found", path)
		}
		if i := strings.Index(w, "exit 1"); i >= 0 {
			w = w[:i+len("exit 1")]
		}
		for _, needle := range []string{"just docs screenshots", "DEMO_FORCE=1"} {
			if !strings.Contains(w, needle) {
				t.Errorf("%s: the guard's message does not name %s (R12: the two lawful ways — the capture's own scratch demo, or the force flag once the data is disposable)", path, needle)
			}
		}
	}
}

// TestDocsShotsRefreshPushLease — THE LEASE OF THE REFRESH PUSH (the code
// review's D1): the commit step's two lines — the expected sha read with
// ls-remote, the push bound to it — are extracted from the workflow AS
// SHIPPED and run in scratch SINGLE-REF checkouts (the shape of
// actions/checkout: one branch, one refspec, so the refresh branch maps to
// no tracking ref): the first push (the branch absent — an empty expectation
// means must-not-exist) and the second (the branch exists) both land, and a
// branch moved between the reading and the push is refused (stale info) —
// the protection the design wanted. The bare --force-with-lease compares the
// remote against an empty expectation and reds the second push (M10).
func TestDocsShotsRefreshPushLease(t *testing.T) {
	gitAvailable(t)
	raw, err := os.ReadFile(captureWorkflow)
	if err != nil {
		t.Fatalf("the capture workflow is gone: %v", err)
	}
	var leaseLine, pushLine string
	for _, line := range strings.Split(string(raw), "\n") {
		l := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(l, "expected=$(git ls-remote origin refs/heads/docs/screenshots-refresh"):
			leaseLine = l
		case strings.HasPrefix(l, "git push ") && strings.HasSuffix(l, " origin docs/screenshots-refresh"):
			pushLine = l
		}
	}
	if leaseLine == "" || pushLine == "" {
		t.Fatalf("the commit step's lease lines are not in the workflow as shipped: the ls-remote line %q, the push line %q", leaseLine, pushLine)
	}
	// the shipped shape: the lease bound to the value ls-remote read (a bare
	// --force-with-lease is run below only to SHOW its rejection — M10)
	if !strings.Contains(pushLine, `--force-with-lease=refs/heads/docs/screenshots-refresh:${expected}`) {
		t.Errorf("the push line is not bound to ls-remote's value (the single-ref checkout maps no refspec for the branch): %q", pushLine)
	}

	// the scratch: a bare origin carrying main, then single-ref clones of it
	bare := filepath.Join(t.TempDir(), "origin.git")
	gitIn(t, filepath.Dir(bare), "init", "-q", "--bare", bare)
	seedParent := t.TempDir()
	seed := filepath.Join(seedParent, "seed")
	gitIn(t, seedParent, "init", "-q", "-b", "main", seed)
	if err := os.WriteFile(filepath.Join(seed, "README.md"), []byte("seed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitIn(t, seed, "add", "-A")
	gitIn(t, seed, "commit", "-q", "-m", "seed")
	gitIn(t, seed, "push", "-q", "file://"+bare, "main")
	clone := func(name string) string {
		dir := filepath.Join(t.TempDir(), name)
		gitIn(t, filepath.Dir(dir), "clone", "-q", "--single-branch", "--branch", "main", "file://"+bare, dir)
		return dir
	}
	commit := func(dir, text string) {
		gitIn(t, dir, "checkout", "-q", "-B", "docs/screenshots-refresh")
		if err := os.WriteFile(filepath.Join(dir, "pairs.txt"), []byte(text+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		gitIn(t, dir, "add", "-A")
		gitIn(t, dir, "commit", "-q", "-m", text)
	}
	gitEnv := append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_AUTHOR_NAME=pin", "GIT_AUTHOR_EMAIL=pin@example.test", "GIT_COMMITTER_NAME=pin", "GIT_COMMITTER_EMAIL=pin@example.test")
	run := func(dir, script string) (string, int) {
		t.Helper()
		cmd := exec.Command("bash", "-c", script) //nolint:gosec // G204: bash on the workflow's own two lines (or their reading), in the test's own scratch clone; no untrusted input
		cmd.Dir = dir
		cmd.Env = gitEnv
		out, err := cmd.CombinedOutput()
		rc := 0
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			rc = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("bash in %s: %v\n%s", dir, err, out)
		}
		return string(out), rc
	}

	// RUN 1: the branch absent — an empty expectation means must-not-exist
	one := clone("one")
	commit(one, "the first capture")
	if out, rc := run(one, leaseLine+" && "+pushLine); rc != 0 {
		t.Errorf("the first push (the branch absent) exited %d — an empty expectation must mean must-not-exist:\n%s", rc, out)
	}
	// RUN 2: a fresh single-ref checkout, the branch present — the lease is
	// bound to the live remote value, so the push lands (forced update)
	two := clone("two")
	commit(two, "the second capture")
	out, rc := run(two, leaseLine+" && "+pushLine)
	if rc != 0 || !strings.Contains(out, "forced update") {
		t.Errorf("the second push (the branch present, a single-ref checkout) exited %d — the bare lease is rejected here (stale info); the lease bound to ls-remote's value lands:\n%s", rc, out)
	}
	// RUN 3: the branch moved between the reading and the push (a human's
	// force-push) — refused
	three := clone("three")
	commit(three, "the third capture")
	read, rc := run(three, leaseLine+`; printf '%s' "$expected"`)
	if rc != 0 || len(strings.TrimSpace(read)) != 40 {
		t.Fatalf("reading the expected sha exited %d: %q", rc, read)
	}
	expected := strings.TrimSpace(read)
	four := clone("four")
	commit(four, "a human's force-push")
	gitIn(t, four, "push", "-q", "--force", "file://"+bare, "HEAD:refs/heads/docs/screenshots-refresh")
	out, rc = run(three, "expected="+expected+" && "+pushLine)
	if rc == 0 || !strings.Contains(out, "stale info") {
		t.Errorf("the push over a branch moved since the reading exited %d — the lease must refuse it (stale info):\n%s", rc, out)
	}
	// the remote carries the human's commit, not the third capture
	remote := gitOut(t, bare, "rev-parse", "refs/heads/docs/screenshots-refresh")
	human := gitOut(t, four, "rev-parse", "HEAD")
	if remote != human {
		t.Errorf("the remote branch is %s; the refused push must leave the human's %s", remote[:8], human[:8])
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command(gitAvailable(t), append([]string{"-C", dir}, args...)...).Output() //nolint:gosec // G204: git from PATH on a fixed argv over the test's own scratch repository; no untrusted input
	if err != nil {
		t.Fatalf("git %v in %s: %v", args, dir, err)
	}
	return strings.TrimSpace(string(out))
}

// THE REFRESH PULL REQUEST'S CYCLE (openspec fix-docs-screenshots-pr-cycle):
// the first live cycle found the step editing a MERGED pull request (the
// branch lookup finds it by head) and failing the job over the repository
// setting that forbids Actions to create one. Its mutants (each applied,
// red, restored):
//
//	M13 `--state open` dropped from the step's lookup → the static pin reds
//	    and the merged-only scenario edits instead of creating;
//	M14 the refusal match dropped (any create failure fails, or none does)
//	    → the static pin reds and the refused scenario exits non-zero;
//	M15 the refused branch exits non-zero → the refused scenario reds;
//	M16 any other create failure swallowed → the other-failure scenario reds;
//	M17 `--state open` dropped from the verdict's or the annotation's
//	    lookup → the static pin reds.
const (
	prStepName      = "Open or update the one refresh pull request"
	verdictStepName = "Publish the verdict as a check run"
	annotateName    = "A red capture names the kinds on the open pull request"
	refusedMatch    = "not permitted to create or approve pull requests"
	refusedLine     = "docs-shots: refresh pushed; the pull request is the master's to open (the setting forbids Actions to create it)"
)

// workflowStepRun returns the `run: |` script of the named step, dedented.
func workflowStepRun(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(captureWorkflow)
	if err != nil {
		t.Fatalf("the capture workflow is gone: %v", err)
	}
	lines := strings.Split(string(raw), "\n")
	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "- name: "+name {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("the workflow has no step %q", name)
	}
	var script []string
	in := false
	for _, l := range lines[start+1:] {
		if strings.HasPrefix(l, "      - ") || strings.HasPrefix(l, "      #") {
			break
		}
		if !in {
			if strings.TrimSpace(l) == "run: |" {
				in = true
			}
			continue
		}
		script = append(script, strings.TrimPrefix(l, "          "))
	}
	if len(script) == 0 {
		t.Fatalf("step %q has no `run: |` script", name)
	}
	return strings.Join(script, "\n")
}

// TestDocsShotsPullRequestLookupsOpenOnly — the three steps that look the
// refresh pull request up by its head read OPEN pull requests only, and the
// step that opens or updates it names the setting's refusal.
func TestDocsShotsPullRequestLookupsOpenOnly(t *testing.T) {
	for _, name := range []string{prStepName, verdictStepName, annotateName} {
		script := workflowStepRun(t, name)
		if !strings.Contains(script, "gh pr list --head docs/screenshots-refresh --state open") {
			t.Errorf("step %q does not look the refresh pull request up with `gh pr list --head docs/screenshots-refresh --state open` (a merged pull request is found by its branch and must not be)", name)
		}
		if strings.Contains(script, "gh pr view docs/screenshots-refresh") {
			t.Errorf("step %q still looks the pull request up with `gh pr view` by branch (finds a MERGED one)", name)
		}
	}
	script := workflowStepRun(t, prStepName)
	if !strings.Contains(script, refusedMatch) {
		t.Errorf("step %q does not match the setting's refusal %q", prStepName, refusedMatch)
	}
	if !strings.Contains(script, refusedLine) {
		t.Errorf("step %q does not print the beat's grep line %q", prStepName, refusedLine)
	}
}

// TestDocsShotsPullRequestStepBranches — the step's script AS SHIPPED, run
// under bash -e -o pipefail with stub `gh` and `node` on the PATH: an open
// pull request is edited; none open and create allowed creates; none open
// and create refused by the setting prints the named line and exits 0; any
// other create failure fails the step. A merged pull request is invisible
// (the stub's list honours --state).
func TestDocsShotsPullRequestStepBranches(t *testing.T) {
	script := workflowStepRun(t, prStepName)
	bin := t.TempDir()
	stub := `#!/usr/bin/env bash
echo "gh $*" >> "$STUB_LOG"
case "$1 $2" in
  "pr list")
    state=""
    prev=""
    for a in "$@"; do if [ "$prev" = "--state" ]; then state="$a"; fi; prev="$a"; done
    case "$STUB_PRS" in
      open) echo 7 ;;
      merged-only) if [ "$state" = "open" ]; then :; else echo 5; fi ;;
      none) : ;;
    esac ;;
  "pr view")
    if [ "$STUB_PRS" != none ]; then echo 5; fi ;;
  "pr edit") ;;
  "pr create")
    case "$STUB_CREATE" in
      ok) echo https://example.test/pull/9 ;;
      refused) echo "pull request create failed: GraphQL: GitHub Actions is not permitted to create or approve pull requests (createPullRequest)" >&2; exit 1 ;;
      other) echo "HTTP 502: bad gateway" >&2; exit 1 ;;
    esac ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(stub), 0o700); err != nil { //nolint:gosec // G306: a scratch stub the test executes
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "node"), []byte("#!/usr/bin/env bash\necho '| kind | state |'\n"), 0o700); err != nil { //nolint:gosec // G306: a scratch stub the test executes
		t.Fatal(err)
	}
	cases := []struct {
		name, prs, create string
		wantExit          bool // exit 0
		want, mustNot     []string
	}{
		{"an open pull request is edited", "open", "refused", true, []string{"gh pr edit 7"}, []string{"gh pr create", "docs-shots:"}},
		{"a merged one is invisible: create, not edit", "merged-only", "ok", true, []string{"gh pr create"}, []string{"gh pr edit"}},
		{"none open, create allowed: created", "none", "ok", true, []string{"gh pr create"}, []string{"gh pr edit", "docs-shots:"}},
		{"none open, the setting forbids: the named line, exit 0", "none", "refused", true, []string{"gh pr create", refusedLine}, []string{"gh pr edit"}},
		{"none open, another create failure: the step fails", "none", "other", false, []string{"gh pr create", "bad gateway"}, []string{"docs-shots:"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			logPath := filepath.Join(dir, "stub.log")
			cmd := exec.Command("bash", "-e", "-o", "pipefail", "-c", script) //nolint:gosec // G204: bash on the workflow's own step script, with stubs, in a scratch dir; no untrusted input
			cmd.Dir = dir
			cmd.Env = append(os.Environ(),
				"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
				"STUB_LOG="+logPath, "STUB_PRS="+tc.prs, "STUB_CREATE="+tc.create,
				"RUNNER_TEMP="+dir, "WEB_SHA=0123456789abcdef", "RUN_URL=https://example.test/run", "GH_TOKEN=x")
			out, err := cmd.CombinedOutput()
			logged, _ := os.ReadFile(logPath) //nolint:gosec // G304: the scratch log
			all := string(out) + "\n" + string(logged)
			if tc.wantExit && err != nil {
				t.Errorf("the step failed, want exit 0: %v\n%s", err, all)
			}
			if !tc.wantExit && err == nil {
				t.Errorf("the step passed, want a failure\n%s", all)
			}
			for _, w := range tc.want {
				if !strings.Contains(all, w) {
					t.Errorf("missing %q\n%s", w, all)
				}
			}
			for _, w := range tc.mustNot {
				if strings.Contains(all, w) {
					t.Errorf("unexpected %q\n%s", w, all)
				}
			}
		})
	}
}
