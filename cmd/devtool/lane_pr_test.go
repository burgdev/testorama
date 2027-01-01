package main

// lane_pr_test.go — the pins of scripts/lane-pr.sh (openspec
// add-pr-workflow, lot 2: design section 3, R5), the only caller of
// GitHub's merge and commit-status calls in the repository. The script runs
// directly against a scratch repository with its origin and a stand-in `gh`
// that keeps one pull request, its statuses, the rules of main and main's
// runs in a file; the pull request's head is the origin's branch, as on
// GitHub. No request leaves the box.

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const fakePRGH = `#!/usr/bin/env python3
import json, os, subprocess, sys

argv = sys.argv[1:]
with open(os.environ["FAKE_LOG"], "a") as log:
    log.write("gh " + " ".join(argv) + "\n")
path = os.environ["FAKE_GH_STATE"]
with open(path) as f:
    state = json.load(f)


def save():
    with open(path, "w") as f:
        json.dump(state, f)


def flag(name):
    return argv[argv.index(name) + 1] if name in argv else None


def head():
    return subprocess.check_output(["git", "--git-dir", os.environ["FAKE_ORIGIN"], "rev-parse",
                                    "refs/heads/" + state["pr"]["branch"]], text=True).strip()


def fail(text, code=1):
    print(text, file=sys.stderr)
    sys.exit(code)


joined = " ".join(argv)
for broken in state.get("fail") or []:
    if broken in joined:
        # the answer is printed, THEN the failure: a caller that swallows
        # the exit code reads it as proof
        print("[]")
        fail("fake gh: %s fails" % broken)

if argv[:2] == ["api", "graphql"]:
    print(json.dumps({"data": {"viewer": {"login": state["viewer"]}}}))
elif argv[:2] == ["repo", "view"]:
    print(json.dumps({"url": os.environ["FAKE_ORIGIN"].removesuffix(".git")}))
elif argv[:2] == ["pr", "create"]:
    with open(flag("--body-file")) as f:
        body = f.read()
    labels = [argv[i + 1] for i, a in enumerate(argv) if a == "--label"]
    state["created"] = {"title": flag("--title"), "base": flag("--base"), "head": flag("--head"),
                        "draft": "--draft" in argv, "labels": labels, "body": body}
    save()
    print("https://github.invalid/pull/12")
elif argv[:2] == ["pr", "view"]:
    pr = state.get("pr")
    if not pr or argv[2] != pr["branch"]:
        fail("no pull requests found for branch " + argv[2])
    print(json.dumps({"number": pr["number"], "state": pr["state"], "baseRefName": pr["base"], "headRefOid": head()}))
elif argv[:2] == ["pr", "merge"]:
    if argv[2] != str(state["pr"]["number"]):
        fail("fake gh: no pull request " + argv[2])
    if "--disable-auto" in argv:
        state["armed"] = None
    else:
        tip = "f" * 40 if state.get("race") else head()
        wanted = flag("--match-head-commit")
        if wanted and wanted != tip:
            fail("fake gh: Head branch was modified")
        state["armed"] = {"head": tip, "squash": "--squash" in argv, "auto": "--auto" in argv}
    save()
elif argv[0] == "api" and "--method" in argv:
    sha = next(a for a in argv if "/statuses/" in a).rsplit("/", 1)[1]
    fields = dict(argv[i + 1].split("=", 1) for i, a in enumerate(argv) if a == "-f")
    state["statuses"].setdefault(sha, []).insert(0, fields)
    save()
    print(json.dumps(fields))
elif argv[0] == "api" and argv[1].endswith("/statuses?per_page=100"):
    print(json.dumps(state["statuses"].get(argv[1].split("/commits/")[1].split("/")[0], [])))
elif argv[0] == "api" and argv[1].endswith("/rules/branches/main"):
    print(json.dumps(state["rules"]))
elif argv[:2] == ["run", "list"]:
    if flag("--workflow") != "ci.yaml" or flag("--branch") != "main" or flag("--status") != "completed":
        fail("fake gh: run list asked for something else: " + joined, 2)
    print(json.dumps(state["runs"]))
else:
    fail("fake gh: %s is not modelled" % joined, 2)
`

const lanePRBot = "tbxy-agent[bot]"

// ghState is the stand-in's GitHub.
type ghState struct {
	Viewer   string                         `json:"viewer"`
	PR       *ghPull                        `json:"pr,omitempty"`
	Created  *ghCreated                     `json:"created,omitempty"`
	Statuses map[string][]map[string]string `json:"statuses"`
	Rules    []map[string]any               `json:"rules"`
	Runs     []ghRun                        `json:"runs"`
	Armed    *ghArmed                       `json:"armed,omitempty"`
	Race     bool                           `json:"race,omitempty"`
	Fail     []string                       `json:"fail,omitempty"`
}

type ghPull struct {
	Number int    `json:"number"`
	State  string `json:"state"`
	Base   string `json:"base"`
	Branch string `json:"branch"`
}

type ghCreated struct {
	Title  string   `json:"title"`
	Base   string   `json:"base"`
	Head   string   `json:"head"`
	Draft  bool     `json:"draft"`
	Labels []string `json:"labels"`
	Body   string   `json:"body"`
}

type ghRun struct {
	Conclusion string `json:"conclusion"`
	CreatedAt  string `json:"createdAt"`
	DatabaseID int    `json:"databaseId"`
	Event      string `json:"event"`
	HeadSha    string `json:"headSha"`
}

type ghArmed struct {
	Head   string `json:"head"`
	Squash bool   `json:"squash"`
	Auto   bool   `json:"auto"`
}

var laneChecks = []string{"ci", "lane-review", "just security (all gates)"}

// requiredRules is the branch's rules as GitHub answers them.
func requiredRules(checks ...string) []map[string]any {
	var list []map[string]any
	for _, c := range checks {
		list = append(list, map[string]any{"context": c})
	}
	return []map[string]any{
		{"type": "deletion"},
		{"type": "required_status_checks", "parameters": map[string]any{"required_status_checks": list}},
	}
}

// prBox is the main checkout, its origin and the change's workspace.
type prBox struct {
	seedBox
	repo, ws string
}

// newPRBox: main with three files, the branch add-x in its own worktree
// with one product commit (a line in feature.go), not pushed.
func newPRBox(t *testing.T) prBox {
	t.Helper()
	for _, tool := range []string{"bash", "git", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("lane-pr pin: %s is not on PATH (%v)", tool, err)
		}
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	b := prBox{seedBox: seedBox{t: t, bash: bash, dir: t.TempDir()}}
	b.repo, b.ws = b.path("main"), b.path("add-x")
	b.write(filepath.Join("bin", "gh"), fakePRGH, 0o755)
	b.write(filepath.Join("tmp", "filler"), "", 0o600)
	b.write(filepath.Join("home", "filler"), "", 0o600)
	for _, name := range []string{".gitignore", "scripts/lane-pr.sh"} {
		body, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		b.write(filepath.Join("main", filepath.FromSlash(name)), string(body), 0o600)
	}
	b.write("main/feature.go", numbered("feature"), 0o600)
	b.write("main/other.go", numbered("other"), 0o600)
	b.write("main/openspec/notes.md", numbered("notes"), 0o600)
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.name", "Test Bot"},
		{"config", "user.email", "bot@example.test"},
		{"config", "commit.gpgsign", "false"},
		{"add", "-A"},
		{"commit", "-q", "-m", "the tree"},
	} {
		laneBoxGit(t, b.repo, args...)
	}
	laneBoxGit(t, b.dir, "init", "-q", "--bare", "-b", "main", "origin.git")
	laneBoxGit(t, b.repo, "remote", "add", "origin", b.path("origin.git"))
	laneBoxGit(t, b.repo, "push", "-q", "origin", "main")
	laneBoxGit(t, b.repo, "fetch", "-q", "origin")
	laneBoxGit(t, b.repo, "worktree", "add", "-q", "-b", "add-x", b.ws, "main")
	b.change(b.ws, "feature.go", 10, "the lot's line")
	b.commit(b.ws, "the lot")
	b.state(ghState{
		Viewer:   lanePRBot,
		PR:       &ghPull{Number: 12, State: "OPEN", Base: "main", Branch: "add-x"},
		Statuses: map[string][]map[string]string{},
		Rules:    requiredRules(laneChecks...),
		Runs:     []ghRun{{Conclusion: "success", CreatedAt: "2026-01-01T10:00:00Z", DatabaseID: 1, Event: "push", HeadSha: "a"}},
	})
	return b
}

// numbered is a file of forty distinct lines, so changes far apart merge.
func numbered(name string) string {
	var sb strings.Builder
	for i := 1; i <= 40; i++ {
		sb.WriteString(name + " line " + strings.Repeat("i", i) + "\n")
	}
	return sb.String()
}

// change replaces one line (1-based) of a file in a tree.
func (b prBox) change(tree, file string, line int, text string) {
	b.t.Helper()
	path := filepath.Join(tree, filepath.FromSlash(file))
	body, err := os.ReadFile(path) //nolint:gosec // G304: a file of the test's own temp directory
	if err != nil {
		b.t.Fatal(err)
	}
	lines := strings.Split(string(body), "\n")
	lines[line-1] = text
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o600); err != nil { //nolint:gosec // G703: the test's own temp directory
		b.t.Fatal(err)
	}
}

func (b prBox) commit(tree, subject string) string {
	b.t.Helper()
	laneBoxGit(b.t, tree, "add", "-A")
	laneBoxGit(b.t, tree, "commit", "-q", "-m", subject)
	return b.tip(tree)
}

func (b prBox) tip(tree string) string {
	b.t.Helper()
	return strings.TrimSpace((laneBox{seedBox: b.seedBox}).git(b.t, tree, "rev-parse", "HEAD"))
}

func (b prBox) push() { laneBoxGit(b.t, b.ws, "push", "-q", "-f", "origin", "add-x") }

// mainMoves commits on main in the main checkout and pushes it.
func (b prBox) mainMoves(file string, line int, text string) {
	b.t.Helper()
	b.change(b.repo, file, line, text)
	b.commit(b.repo, "main moves")
	laneBoxGit(b.t, b.repo, "push", "-q", "origin", "main")
}

// mergeMain merges origin/main into the branch; resolve, when given, writes
// the conflicted file by hand.
func (b prBox) mergeMain(resolve map[string]string) {
	b.t.Helper()
	laneBoxGit(b.t, b.ws, "fetch", "-q", "origin")
	cmd := exec.Command("git", "-C", b.ws, "merge", "-q", "--no-edit", "origin/main") //nolint:gosec // G204: git on the test's own temp repository
	out, err := cmd.CombinedOutput()
	if (err != nil) != (resolve != nil) {
		b.t.Fatalf("merge main: %v (a conflict wanted: %v)\n%s", err, resolve != nil, out)
	}
	if resolve == nil {
		return
	}
	for file, body := range resolve {
		if err := os.WriteFile(filepath.Join(b.ws, file), []byte(body), 0o600); err != nil {
			b.t.Fatal(err)
		}
	}
	b.commit(b.ws, "the conflict, by hand")
}

func (b prBox) state(s ghState) {
	b.t.Helper()
	body, err := json.Marshal(s)
	if err != nil {
		b.t.Fatal(err)
	}
	b.write("gh.json", string(body), 0o600)
}

func (b prBox) gh() ghState {
	b.t.Helper()
	var s ghState
	if err := json.Unmarshal([]byte(b.read("gh.json")), &s); err != nil {
		b.t.Fatal(err)
	}
	return s
}

// set changes the stand-in's state.
func (b prBox) set(change func(*ghState)) {
	b.t.Helper()
	s := b.gh()
	change(&s)
	b.state(s)
}

func (b prBox) run(args ...string) (string, string, error) {
	b.t.Helper()
	cmd := exec.Command(b.bash, append([]string{filepath.Join(b.repo, "scripts", "lane-pr.sh")}, args...)...) //nolint:gosec // G204: the repository's own script in the test's own tree, a fixed argv
	cmd.Dir = b.dir
	cmd.Env = append(withoutEnv(os.Environ(), "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GH_TOKEN", "GITHUB_TOKEN"),
		"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+b.path("home"), "TMPDIR="+b.path("tmp"),
		"FAKE_LOG="+b.path("tools.log"), "FAKE_GH_STATE="+b.path("gh.json"), "FAKE_ORIGIN="+b.path("origin.git"),
		// no request leaves the box: a push over SSH fails at once
		"GIT_SSH_COMMAND=false")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// refused runs a verb that must end non-zero, print nothing on stdout and
// name every one of wants.
func (b prBox) refused(why string, wants []string, args ...string) {
	b.t.Helper()
	stdout, stderr, err := b.run(args...)
	if err == nil || stdout != "" {
		b.t.Errorf("%s: %v, stdout %q; want a refusal:\n%s", why, err, stdout, stderr)
	}
	for _, want := range wants {
		if !strings.Contains(stderr, want) {
			b.t.Errorf("%s: the refusal lacks %q:\n%s", why, want, stderr)
		}
	}
}

// done runs a verb that must succeed with one line on stdout.
func (b prBox) done(why string, args ...string) string {
	b.t.Helper()
	stdout, stderr, err := b.run(args...)
	if err != nil {
		b.t.Errorf("%s: %v\n%s", why, err, stderr)
		return ""
	}
	if strings.Count(strings.TrimSpace(stdout), "\n") != 0 || stdout == "" {
		b.t.Errorf("%s: want one line on stdout, got %q", why, stdout)
	}
	return stdout
}

func (b prBox) logged(part string) []string {
	body, err := os.ReadFile(b.path("tools.log"))
	if err != nil {
		return nil
	}
	return linesWith(string(body), part)
}

// reviewed marks sha with a green lane-review.
func (b prBox) reviewed(sha string) {
	b.set(func(s *ghState) {
		s.Statuses[sha] = []map[string]string{{"context": "lane-review", "state": "success"}}
	})
}

const prRequest = "## The owner's request\n\n> Yes, do the runner optimization.\n\n## What changed\n\nOne line.\n"

// TestLanePROpensTheDraft: `open` pushes the branch and opens the draft from
// _work/pr.md; a body without the owner's request, a title with an em dash,
// or labels without exactly one type: label or INTERNAL open nothing and
// push nothing. THE NAMED MUTANTS: each of the three checks dropped; the
// push moved before them; --draft dropped.
func TestLanePROpensTheDraft(t *testing.T) {
	t.Parallel()
	md := func(title, labels, body string) string {
		return "Title: " + title + "\nLabels: " + labels + "\n\n" + body
	}
	b := newPRBox(t)
	b.set(func(s *ghState) { s.PR = nil })
	for _, c := range []struct{ why, md, want string }{
		{"no request", md("Faster runners", "type:tooling", "## What changed\n\nx\n"), "owner's request"},
		{"an empty request", md("Faster runners", "type:tooling", "## The owner's request\n\n## What changed\n\nx\n"), "owner's request"},
		{"an em dash", md("Runners \u2014 faster", "type:tooling", prRequest), "em dash"},
		{"no title", "Labels: type:tooling\n\n" + prRequest, "Title:"},
		{"no labels", "Title: Faster runners\n\n" + prRequest, "type:"},
		{"a domain alone", md("Faster runners", "domain:web", prRequest), "type:"},
		{"two types", md("Faster runners", "type:bug, type:feature", prRequest), "type:"},
		{"two types and INTERNAL", md("Faster runners", "type:bug, type:feature, INTERNAL", prRequest), "type:"},
	} {
		b.write("add-x/_work/pr.md", c.md, 0o600)
		b.refused(c.why, []string{c.want}, "open", "add-x")
		if b.gh().Created != nil {
			t.Fatalf("%s: a pull request was opened", c.why)
		}
		if got := (laneBox{seedBox: b.seedBox}).git(t, b.path("origin.git"), "branch", "--list", "add-x"); got != "" {
			t.Fatalf("%s: the branch was pushed", c.why)
		}
	}
	if err := os.Remove(b.path("add-x", "_work", "pr.md")); err != nil {
		t.Fatal(err)
	}
	b.refused("no pr.md", []string{"_work/pr.md"}, "open", "add-x")
	b.refused("no workspace", []string{"nope"}, "open", "nope")

	b.write("add-x/_work/pr.md", md("Faster runners", "type:tooling, domain:infra", prRequest), 0o600)
	b.done("open", "open", "add-x")
	got := b.gh().Created
	if got == nil {
		t.Fatal("no pull request was opened")
	}
	if got.Title != "Faster runners" || got.Base != "main" || got.Head != "add-x" || !got.Draft ||
		!slices.Equal(got.Labels, []string{"type:tooling", "domain:infra"}) || strings.TrimSpace(got.Body) != strings.TrimSpace(prRequest) {
		t.Errorf("the draft reads %+v", got)
	}
	if pushed := (laneBox{seedBox: b.seedBox}).git(t, b.path("origin.git"), "rev-parse", "add-x"); strings.TrimSpace(pushed) != b.tip(b.ws) {
		t.Errorf("origin's add-x is %s, want %s", pushed, b.tip(b.ws))
	}

	b.write("add-x/_work/pr.md", md("Faster runners", "INTERNAL", prRequest), 0o600)
	b.done("INTERNAL alone", "open", "add-x")
}

// TestLanePRPushesOverHTTPSAsTheBot: the checkout's origin is an SSH address,
// where git never asks a credential helper and would push under the box's own
// key; `open` pushes to the repository's https address as gh answers it, and
// opens nothing when that cannot be read. THE NAMED MUTANT: the pushurl
// override dropped.
func TestLanePRPushesOverHTTPSAsTheBot(t *testing.T) {
	t.Parallel()
	b := newPRBox(t)
	b.set(func(s *ghState) { s.PR = nil })
	b.write("add-x/_work/pr.md", "Title: x\nLabels: INTERNAL\n\n"+prRequest, 0o600)
	laneBoxGit(t, b.repo, "remote", "set-url", "origin", "git@github.invalid:o/r.git")
	pushed := func() string {
		return strings.TrimSpace((laneBox{seedBox: b.seedBox}).git(t, b.path("origin.git"), "branch", "--list", "add-x"))
	}

	b.set(func(s *ghState) { s.Fail = []string{"repo view"} })
	b.refused("the address cannot be read", []string{"https address", "nothing was pushed or opened"}, "open", "add-x")
	if pushed() != "" || b.gh().Created != nil {
		t.Errorf("a refused open pushed %q or opened %+v", pushed(), b.gh().Created)
	}

	b.set(func(s *ghState) { s.Fail = nil })
	// a pushurl of the checkout's own is replaced, never pushed to beside
	laneBoxGit(t, b.repo, "config", "remote.origin.pushurl", "git@github.invalid:o/r.git")
	b.done("open over an SSH origin", "open", "add-x")
	if pushed() == "" || b.gh().Created == nil {
		t.Errorf("open left origin's add-x %q and the draft %+v", pushed(), b.gh().Created)
	}
}

// TestLanePRActsAsTheBotAlone: every verb refuses under any identity but the
// bot's app, naming it, and writes nothing. THE NAMED MUTANT: M36, a user
// token accepted.
func TestLanePRActsAsTheBotAlone(t *testing.T) {
	t.Parallel()
	b := newPRBox(t)
	b.push()
	head := b.tip(b.ws)
	b.reviewed(head)
	b.write("add-x/_work/pr.md", "Title: x\nLabels: INTERNAL\n\n"+prRequest, 0o600)
	verbs := [][]string{{"open", "add-x"}, {"approve", "add-x", head}, {"merge", "add-x"}, {"disarm", "add-x"}}
	b.set(func(s *ghState) { s.Viewer = "TBxy" })
	for _, args := range verbs {
		b.refused(args[0]+" under a user's token", []string{"TBxy", lanePRBot}, args...)
	}
	b.set(func(s *ghState) { s.Viewer = lanePRBot; s.Fail = []string{"graphql"} })
	for _, args := range verbs {
		b.refused(args[0]+" with an identity that cannot be read", []string{lanePRBot}, args...)
	}
	s := b.gh()
	if s.Armed != nil || s.Created != nil || len(s.Statuses[head]) != 1 {
		t.Errorf("a refused verb wrote: %+v", s)
	}
	if got := b.logged("pr merge"); len(got) != 0 {
		t.Errorf("a refused verb called %v", got)
	}
}

// TestLanePRApprove: `approve` sets lane-review on the head; it carries over
// to a later head only when the pull request's own diff, openspec/ left
// out, is the one the reviewers read, a named fold excepted; a clean merge
// of main leaves it, a conflict resolved by hand does not. THE NAMED
// MUTANTS: M21, a moved path let through; M33, main's files counted as the
// pull request's; M34, a hand-resolved file let through.
func TestLanePRApprove(t *testing.T) {
	t.Parallel()
	approved := func(b prBox, why, reviewed string, extra ...string) {
		t.Helper()
		head := b.tip(b.ws)
		b.done(why, append([]string{"approve", "add-x", reviewed}, extra...)...)
		got := b.gh().Statuses[head]
		if len(got) == 0 || got[0]["context"] != "lane-review" || got[0]["state"] != "success" {
			t.Errorf("%s: the head %s carries %v, want a green lane-review", why, head[:12], got)
		}
	}
	refused := func(b prBox, why, reviewed string, wants []string, extra ...string) {
		t.Helper()
		b.refused(why, wants, append([]string{"approve", "add-x", reviewed}, extra...)...)
		if got := b.gh().Statuses[b.tip(b.ws)]; len(got) != 0 {
			t.Errorf("%s: a refused approve set %v", why, got)
		}
	}
	made := func() (prBox, string) {
		b := newPRBox(t)
		b.push()
		return b, b.tip(b.ws)
	}

	b, read := made()
	approved(b, "the reviewed head", read)
	approved(b, "the reviewed head, abbreviated", read[:10])

	b, read = made()
	b.change(b.ws, "openspec/notes.md", 3, "the archive and the ledger entry")
	b.commit(b.ws, "archive")
	b.push()
	approved(b, "the archive after the approval", read)

	b, read = made()
	b.change(b.ws, "other.go", 3, "new code")
	b.commit(b.ws, "new code")
	b.push()
	refused(b, "new code after the approval", read, []string{"other.go"})
	// a ref's name resolves to the head, which nobody read
	refused(b, "the branch named as the reviewed commit", "add-x", []string{"add-x", "no commit id"})
	refused(b, "the origin's branch named as the reviewed commit", "origin/add-x", []string{"no commit id"})
	// dev lane pr passes --dry-run=true on: it is no fold
	refused(b, "a flag among the folds", read, []string{"--dry-run=true", "a flag"}, "--folds", "other.go", "--dry-run=true")
	approved(b, "the new code named as a fold", read, "--folds", "other.go")

	b, read = made()
	b.change(b.ws, "other.go", 3, "a fold")
	b.change(b.ws, "feature.go", 30, "more code")
	b.commit(b.ws, "a fold and more")
	b.push()
	refused(b, "a fold beside more code", read, []string{"feature.go"}, "--folds", "other.go")

	b, read = made()
	laneBoxGit(t, b.ws, "mv", "other.go", "openspec/other.go")
	b.commit(b.ws, "moved")
	b.push()
	refused(b, "a moved path", read, []string{"other.go"})

	// main moves and the branch merges it cleanly: another file, and other
	// lines of the file the pull request changes
	b, read = made()
	b.mainMoves("other.go", 5, "main's own")
	b.mainMoves("feature.go", 35, "main's own, far from the lot's")
	b.mergeMain(nil)
	b.push()
	approved(b, "a clean merge of main", read)
	// and main moves again, unmerged: the head is what it was
	b.mainMoves("other.go", 20, "later")
	approved(b, "main moved after the merge", read)

	// the branch rebased on main, cleanly
	b, read = made()
	b.mainMoves("other.go", 5, "main's own")
	laneBoxGit(t, b.ws, "fetch", "-q", "origin")
	laneBoxGit(t, b.ws, "rebase", "-q", "origin/main")
	b.push()
	approved(b, "a clean rebase", read)

	// a conflict resolved by hand
	b, read = made()
	b.mainMoves("feature.go", 10, "main's line at the same place")
	b.mergeMain(map[string]string{"feature.go": numbered("feature")})
	b.push()
	refused(b, "a conflict resolved by hand", read, []string{"feature.go", "by hand"})
	// the resolved head, read again, is approved
	approved(b, "the re-checked head", b.tip(b.ws))

	// what the reviewers read must be a commit here, the pull request open
	b, read = made()
	b.refused("no such commit", []string{"0000000"}, "approve", "add-x", "0000000")
	b.set(func(s *ghState) { s.PR.State = "MERGED" })
	refused(b, "a merged pull request", read, []string{"MERGED"})
	b.set(func(s *ghState) { s.PR = nil })
	b.refused("no pull request", []string{"add-x"}, "approve", "add-x", read)
}

// TestLanePRMerge: `merge` arms the squash for the exact head it read; it
// refuses without lane-review on that head, refuses while main's newest
// completed and uncancelled ci run is red unless --cure names the red, and
// refuses unless main requires all three checks by name. THE NAMED MUTANTS:
// M22, the merge not tied to the head; M23, lane-review not required,
// accepted; M31, a red main accepted without --cure, a cancelled run after
// the red one included.
func TestLanePRMerge(t *testing.T) {
	t.Parallel()
	b := newPRBox(t)
	b.push()
	head := b.tip(b.ws)

	notArmed := func(why string, wants []string, args ...string) {
		t.Helper()
		b.set(func(s *ghState) { s.Armed = nil })
		b.refused(why, wants, append([]string{"merge", "add-x"}, args...)...)
		if got := b.gh().Armed; got != nil {
			t.Errorf("%s: a merge was armed: %+v", why, got)
		}
	}
	armed := func(why string, args ...string) {
		t.Helper()
		b.set(func(s *ghState) { s.Armed = nil })
		b.done(why, append([]string{"merge", "add-x"}, args...)...)
		got := b.gh().Armed
		if got == nil || got.Head != head || !got.Squash || !got.Auto {
			t.Errorf("%s: armed = %+v, want the squash of %s on the checks", why, got, head[:12])
		}
	}

	notArmed("no lane-review on the head", []string{"lane-review", head[:12]})
	b.reviewed("0123456789012345678901234567890123456789")
	notArmed("lane-review on another commit", []string{"lane-review"})
	b.set(func(s *ghState) {
		s.Statuses[head] = []map[string]string{{"context": "lane-review", "state": "failure"}, {"context": "lane-review", "state": "success"}}
	})
	notArmed("the newest lane-review a failure", []string{"lane-review"})
	b.reviewed(head)
	armed("reviewed, green, protected")
	if got := b.logged("pr merge 12 "); len(got) == 0 || !strings.Contains(got[0], "--match-head-commit "+head) {
		t.Errorf("the merge is not tied to the head: %v", got)
	}

	b.set(func(s *ghState) { s.Race = true })
	notArmed("a push between the read and the merge", []string{"Head branch was modified"})
	b.set(func(s *ghState) { s.Race = false })

	for i, missing := range laneChecks {
		others := slices.Delete(slices.Clone(laneChecks), i, i+1)
		b.set(func(s *ghState) { s.Rules = requiredRules(others...) })
		notArmed("main does not require "+missing, []string{missing, "settings"})
	}
	b.set(func(s *ghState) { s.Rules = []map[string]any{} })
	notArmed("main is not protected", []string{"ci", "lane-review", "just security (all gates)"})
	b.set(func(s *ghState) { s.Rules = requiredRules(laneChecks...); s.Fail = []string{"rules/branches"} })
	notArmed("the rules cannot be read", []string{"rules"})
	b.set(func(s *ghState) { s.Fail = nil })

	green := ghRun{Conclusion: "success", CreatedAt: "2026-01-01T10:00:00Z", DatabaseID: 100, Event: "push", HeadSha: "aaaa"}
	red := ghRun{Conclusion: "failure", CreatedAt: "2026-01-01T11:00:00Z", DatabaseID: 200, Event: "push", HeadSha: "bbbb"}
	cancelled := ghRun{Conclusion: "cancelled", CreatedAt: "2026-01-01T12:00:00Z", DatabaseID: 300, Event: "push", HeadSha: "cccc"}
	proposed := ghRun{Conclusion: "success", CreatedAt: "2026-01-01T12:30:00Z", DatabaseID: 400, Event: "pull_request", HeadSha: "dddd"}
	runs := func(list ...ghRun) { b.set(func(s *ghState) { s.Runs = list }) }

	runs(red, green)
	notArmed("a red main", []string{"200", "--cure"})
	runs(cancelled, red, green)
	notArmed("a cancelled run after the red one", []string{"200"})
	runs(green, red, cancelled) // the order of the answer is not the order of the runs
	notArmed("a red main, the answer in another order", []string{"200"})
	runs(proposed, red)
	notArmed("a fork's branch named main", []string{"200"})
	armed("the cure of the red", "--cure", "run 200")
	notArmed("--cure with no red named", []string{"--cure"}, "--cure")
	notArmed("--cure with an empty name", []string{"--cure"}, "--cure", "")
	later := green
	later.CreatedAt, later.DatabaseID = "2026-01-01T13:00:00Z", 500
	runs(later, cancelled, red)
	armed("green again")
	runs(cancelled)
	notArmed("no completed run to read", []string{"main"})
	runs(green)
	b.set(func(s *ghState) { s.Fail = []string{"run list"} })
	notArmed("main's runs cannot be read", []string{"main"})
	b.set(func(s *ghState) { s.Fail = []string{"/statuses"} })
	notArmed("the statuses cannot be read", []string{"lane-review"})
}

// TestLanePRDisarm: `disarm` cancels an armed merge. THE NAMED MUTANT: M32,
// a disarm that leaves the merge armed.
func TestLanePRDisarm(t *testing.T) {
	t.Parallel()
	b := newPRBox(t)
	b.push()
	b.set(func(s *ghState) { s.Armed = &ghArmed{Head: "x", Squash: true, Auto: true} })
	b.done("disarm", "disarm", "add-x")
	if got := b.gh().Armed; got != nil {
		t.Errorf("the merge is still armed: %+v", got)
	}
	if got := b.logged("pr merge"); len(got) != 1 || got[0] != "gh pr merge 12 --disable-auto" {
		t.Errorf("disarm called %v", got)
	}
	b.set(func(s *ghState) { s.Armed = &ghArmed{Head: "x"}; s.Fail = []string{"--disable-auto"} })
	b.refused("a disarm GitHub refuses", []string{"disarm"}, "disarm", "add-x")
}

// laneMergeCalls matches a line that merges a pull request or sets a commit
// status on GitHub: gh's own verb, the REST paths and the GraphQL
// mutations.
var laneMergeCalls = regexp.MustCompile(`\bgh\b.*\bpr\s+merge\b|\bgh\b.*\bapi\b.*(/statuses/|/pulls/[^ ]+/merge\b|/merges\b)|mergePullRequest|enablePullRequestAutoMerge|createCommitStatus|api\.github\.com/.*(/statuses/|/merge\b|/merges\b)`)

// TestOnlyLanePRMergesOrSetsAStatus: no script and no recipe but
// scripts/lane-pr.sh merges or sets a status. THE NAMED MUTANT: M24, a
// merge call in the justfile.
func TestOnlyLanePRMergesOrSetsAStatus(t *testing.T) {
	t.Parallel()
	files := []string{filepath.Join("..", "..", "justfile"), filepath.Join("..", "..", "web", "justfile")}
	err := filepath.WalkDir(filepath.Join("..", "..", "scripts"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 12 {
		t.Fatalf("the walk found %d files: a broken walk is no proof", len(files))
	}
	own := 0
	for _, path := range files {
		body, err := os.ReadFile(path) //nolint:gosec // G304: the repository's own scripts and justfiles
		if err != nil {
			t.Fatal(err)
		}
		if bytes.IndexByte(body[:min(len(body), 4096)], 0) >= 0 {
			continue // binary
		}
		for n, line := range pinText(string(body)) {
			if !laneMergeCalls.MatchString(line) {
				continue
			}
			if filepath.Base(path) == "lane-pr.sh" {
				own++
				continue
			}
			t.Errorf("%s:%d merges or sets a status; scripts/lane-pr.sh alone does: %s", path, n+1, strings.TrimSpace(line))
		}
	}
	// arm, disarm and the status: the pin sees the script's own calls
	if own < 3 {
		t.Errorf("the pin reads %d call(s) in lane-pr.sh, want the arm, the disarm and the status", own)
	}
	for line, want := range map[string]bool{
		`gh pr merge 12 --squash`:                                        true,
		`    @gh -R o/r pr merge "{{ n }}" --auto`:                       true,
		`gh api --method POST "repos/o/r/statuses/$sha" -f state=x`:      true,
		`gh api -X PUT repos/o/r/pulls/12/merge`:                         true,
		`gh api repos/o/r/merges -f base=main`:                           true,
		`curl -X POST https://api.github.com/repos/o/r/statuses/abc`:     true,
		`gh api graphql -f query='mutation{mergePullRequest(input:{})}'`: true,
		`gh pr list --state merged --head "$change"`:                     false,
		`git merge --ff-only origin/main`:                                false,
		`gh api repos/o/r/commits/$sha/statuses?per_page=100`:            false,
		`git merge-base --is-ancestor a b`:                               false,
	} {
		if got := laneMergeCalls.MatchString(line); got != want {
			t.Errorf("the pin reads %q as %v, want %v", line, got, want)
		}
	}
}
