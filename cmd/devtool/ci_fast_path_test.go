package main

// ci_fast_path_test.go — direct unit and dry-proof pin for
// scripts/ci-fast-path.sh (openspec fix-micro-2026-12-13-b item 2;
// opus train confirmation FF-CG-1).
//
// Precedent: compile_slot_test.go, web_workers_test.go, and
// typos_count_test.go in this package run scripts/*.sh directly inside
// temp repos without touching the justfile or live repo history.
// Putting this pin here runs it automatically in Tier 1 (just test),
// Tier 2 (just check), and CI (go-sweep) with a loopback httptest
// GitHub Actions API stub (no network, no fixed port).
//
// `openspec/` is light behind a green head (openspec add-pr-workflow, R10),
// save a root *.md a Go test reads and a pr-checks.txt whose lines the push
// adds or changes. NAMED MUTANTS: M12 `openspec/*` removed from the light set;
// M13 the head's proof skipped; M37 DEVELOPMENT.md, or a new line in a
// pr-checks.txt, pushed alone behind a green head answers run=false.
//
// NAMED MUTANT (FF-CG-1): dropping `--no-renames` from `git diff` in
// scripts/ci-fast-path.sh hides the gated source path when a commit
// renames a Go test/code file into `docs/`, `_work/`, or root `*.md`;
// with the stub answering `completed/success` for `before`, the script
// answers `run=false` instead of `run=true` and
// TestCIFastPathRenameFromGatedPathFailsClosed turns red.

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const ciFastPathScript = "../../scripts/ci-fast-path.sh"

// fastPathTools skips only if a required tool is absent on PATH.
func fastPathTools(t *testing.T) string {
	t.Helper()
	for _, tool := range []string{"bash", "git", "curl", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("ci-fast-path pin: %s is not on PATH (%v)", tool, err)
		}
	}
	abs, err := filepath.Abs(ciFastPathScript)
	if err != nil {
		t.Fatalf("resolve %s: %v", ciFastPathScript, err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Fatalf("script missing at %s: %v", abs, err)
	}
	return abs
}

type fastPathRepo struct {
	t   *testing.T
	dir string
}

func newFastPathRepo(t *testing.T) *fastPathRepo {
	t.Helper()
	r := &fastPathRepo{t: t, dir: t.TempDir()}
	r.git("init", "-q")
	r.git("config", "user.name", "Test Bot")
	r.git("config", "user.email", "bot@example.test")
	r.git("config", "commit.gpgsign", "false")
	return r
}

func (r *fastPathRepo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", r.dir}, args...)...) //nolint:gosec // G204: git on the test's own temp repository, a fixed subcommand list; no untrusted input
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func (r *fastPathRepo) writeFile(rel, content string) {
	r.t.Helper()
	full := filepath.Join(r.dir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		r.t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		r.t.Fatalf("write %s: %v", full, err)
	}
}

func (r *fastPathRepo) commitAll(msg string) string {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "-m", msg)
	return r.git("rev-parse", "HEAD")
}

func (r *fastPathRepo) renameCommit(from, to, msg string) string {
	r.t.Helper()
	dst := filepath.Join(r.dir, to)
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		r.t.Fatalf("mkdir %s: %v", filepath.Dir(dst), err)
	}
	r.git("mv", from, to)
	r.git("commit", "-q", "-m", msg)
	return r.git("rev-parse", "HEAD")
}

type fakeActionsRun struct {
	ID         int    `json:"id"`
	HeadSHA    string `json:"head_sha"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	CreatedAt  string `json:"created_at"`
}

type fakeActionsAPI struct {
	srv      *httptest.Server
	calls    atomic.Int32
	lastHead atomic.Value
}

func newFakeActionsAPI(t *testing.T, statusCode int, runs []fakeActionsRun) *fakeActionsAPI {
	t.Helper()
	api := &fakeActionsAPI{}
	api.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.calls.Add(1)
		api.lastHead.Store(r.URL.Query().Get("head_sha"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		if statusCode == http.StatusOK {
			payload := struct {
				WorkflowRuns []fakeActionsRun `json:"workflow_runs"`
			}{WorkflowRuns: runs}
			_ = json.NewEncoder(w).Encode(payload)
		} else {
			_ = json.NewEncoder(w).Encode(map[string]string{"message": "forbidden"})
		}
	}))
	t.Cleanup(api.srv.Close)
	return api
}

// runFastPath executes scripts/ci-fast-path.sh in repoDir with all
// ambient CI/GitHub variables scrubbed first so runner env never leaks.
func runFastPath(t *testing.T, repoDir, scriptAbs string, env map[string]string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	argv := append([]string{scriptAbs}, args...)
	cmd := exec.Command("bash", argv...) //nolint:gosec // G204: the repository's own scripts/ci-fast-path.sh on fixed test args in t.TempDir(); no untrusted input
	cmd.Dir = repoDir

	scrub := map[string]bool{
		"EVENT_NAME":     true,
		"EVENT_ACTION":   true,
		"BEFORE":         true,
		"AFTER":          true,
		"GH_TOKEN":       true,
		"REPO":           true,
		"GITHUB_API_URL": true,
	}
	var childEnv []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if scrub[name] {
			continue
		}
		childEnv = append(childEnv, kv)
	}
	for k, v := range env {
		childEnv = append(childEnv, k+"="+v)
	}
	cmd.Env = childEnv

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
	case err != nil:
		t.Fatalf("exec ci-fast-path.sh: %v", err)
	}
	return strings.TrimSpace(outBuf.String()), errBuf.String(), code
}

// TestCIFastPathRenameFromGatedPathFailsClosed pins FF-CG-1: moving a
// gated Go test file into any fast-path destination (`docs/`, `_work/`,
// or root `*.md`) MUST answer `run=true` even when the superseded head
// has a green ci.yaml run. Dropping `--no-renames` turns this test red.
func TestCIFastPathRenameFromGatedPathFailsClosed(t *testing.T) {
	scriptAbs := fastPathTools(t)

	const srcPath = "internal/server/auth_test.go"
	const srcBody = "package server\n\nimport \"testing\"\n\nfunc TestAuthEnforced(t *testing.T) {\n\t// substantial body so git rename detection triggers at 100%%\n\tif 1+1 != 2 {\n\t\tt.Fatal(\"unreachable\")\n\t}\n}\n"

	destinations := []struct {
		name string
		dst  string
	}{
		{"into docs/", "docs/auth_test.go"},
		{"into _work/", "_work/auth_test.go"},
		{"into root *.md", "AUTH_MOVED.md"},
	}

	for _, tc := range destinations {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFastPathRepo(t)
			repo.writeFile(srcPath, srcBody)
			before := repo.commitAll("seed gated test")
			after := repo.renameCommit(srcPath, tc.dst, "move gated test into fast-path tree")

			// Precondition: default git diff (with rename detection on)
			// prints ONLY the destination, proving this fixture triggers
			// the exact git rename behavior FF-CG-1 guards against.
			defaultDiff := repo.git("diff", "--name-only", before, after)
			if defaultDiff != tc.dst {
				t.Fatalf("fixture precondition failed: default git diff --name-only = %q, want only %q", defaultDiff, tc.dst)
			}

			// Stub answers completed/success for `before`: if the script
			// missed the source path it would emit run=false.
			api := newFakeActionsAPI(t, http.StatusOK, []fakeActionsRun{{
				ID:         9001,
				HeadSHA:    before,
				Status:     "completed",
				Conclusion: "success",
				CreatedAt:  "2026-12-13T12:00:00Z",
			}})

			stdout, stderr, code := runFastPath(t, repo.dir, scriptAbs, map[string]string{
				"GH_TOKEN":       "stub-token",
				"REPO":           "burgdev/testorama",
				"GITHUB_API_URL": api.srv.URL,
			}, "--diff", before, after)

			if code != 0 {
				t.Fatalf("exit %d, want 0; stdout=%q stderr=%q", code, stdout, stderr)
			}
			if stdout != "run=true" {
				t.Fatalf("rename %s -> %s: got %q, want %q (rename detection hid gated source path); stderr:\n%s",
					srcPath, tc.dst, stdout, "run=true", stderr)
			}
			if !strings.Contains(stderr, srcPath) {
				t.Errorf("stderr should name gated source path %q; got:\n%s", srcPath, stderr)
			}
			if got := api.calls.Load(); got != 0 {
				t.Errorf("API stub called %d times, want 0 (path check should fail closed before querying API)", got)
			}
		})
	}
}

// TestCIFastPathDryProofCases pins the Round-5 fail-closed matrix (all
// six prior-head API verdicts plus missing token, HTTP 403, event/action
// guards, unreachable SHA, empty diff, and allowed vs gated paths).
func TestCIFastPathDryProofCases(t *testing.T) {
	scriptAbs := fastPathTools(t)

	repo := newFastPathRepo(t)
	repo.writeFile("internal/server/auth.go", "package server\n")
	repo.writeFile("openspec/FOLLOWUPS.md", "# Followups\n")
	repo.writeFile("_work/brief.md", "# Brief\n")
	repo.writeFile("docs/note.md", "# Note\n")
	repo.writeFile("README.md", "# Readme\n")
	base := repo.commitAll("base")

	// Ledger / brief / docs / root-md only commit.
	repo.writeFile("openspec/FOLLOWUPS.md", "# Followups\n- beat 1\n")
	repo.writeFile("_work/brief.md", "# Brief\n- updated\n")
	repo.writeFile("docs/note.md", "# Note\n- updated\n")
	repo.writeFile("README.md", "# Readme\n- updated\n")
	fastAfter := repo.commitAll("fast-path only edits")

	// Code commit off base.
	repo.writeFile("internal/server/auth.go", "package server\n// changed\n")
	codeAfter := repo.commitAll("code edit")

	// Subdir markdown outside docs/ and _work/ (e.g. docs-site/docs/).
	repo.writeFile("docs-site/docs/guide.md", "# Guide\n")
	docsSiteAfter := repo.commitAll("docs-site edit")

	apiCases := []struct {
		name       string
		statusCode int
		runs       []fakeActionsRun
		omitToken  bool
		want       string
		wantCalls  int32
	}{
		{
			name:       "prior head completed+success -> fast path (run=false)",
			statusCode: http.StatusOK,
			runs: []fakeActionsRun{{
				ID: 101, HeadSHA: base, Status: "completed", Conclusion: "success", CreatedAt: "2026-12-13T12:00:00Z",
			}},
			want:      "run=false",
			wantCalls: 1,
		},
		{
			name:       "prior head cancelled -> fail closed (run=true)",
			statusCode: http.StatusOK,
			runs: []fakeActionsRun{{
				ID: 102, HeadSHA: base, Status: "completed", Conclusion: "cancelled", CreatedAt: "2026-12-13T12:00:00Z",
			}},
			want:      "run=true",
			wantCalls: 1,
		},
		{
			name:       "prior head failure -> fail closed (run=true)",
			statusCode: http.StatusOK,
			runs: []fakeActionsRun{{
				ID: 103, HeadSHA: base, Status: "completed", Conclusion: "failure", CreatedAt: "2026-12-13T12:00:00Z",
			}},
			want:      "run=true",
			wantCalls: 1,
		},
		{
			name:       "prior head in_progress -> fail closed (run=true)",
			statusCode: http.StatusOK,
			runs: []fakeActionsRun{{
				ID: 104, HeadSHA: base, Status: "in_progress", Conclusion: "", CreatedAt: "2026-12-13T12:00:00Z",
			}},
			want:      "run=true",
			wantCalls: 1,
		},
		{
			name:       "prior head timed_out -> fail closed (run=true)",
			statusCode: http.StatusOK,
			runs: []fakeActionsRun{{
				ID: 105, HeadSHA: base, Status: "completed", Conclusion: "timed_out", CreatedAt: "2026-12-13T12:00:00Z",
			}},
			want:      "run=true",
			wantCalls: 1,
		},
		{
			name:       "prior head startup_failure -> fail closed (run=true)",
			statusCode: http.StatusOK,
			runs: []fakeActionsRun{{
				ID: 106, HeadSHA: base, Status: "completed", Conclusion: "startup_failure", CreatedAt: "2026-12-13T12:00:00Z",
			}},
			want:      "run=true",
			wantCalls: 1,
		},
		{
			name:       "prior head absent -> fail closed (run=true)",
			statusCode: http.StatusOK,
			runs:       nil,
			want:       "run=true",
			wantCalls:  1,
		},
		{
			name:       "missing GH_TOKEN -> fail closed (run=true)",
			statusCode: http.StatusOK,
			runs: []fakeActionsRun{{
				ID: 107, HeadSHA: base, Status: "completed", Conclusion: "success", CreatedAt: "2026-12-13T12:00:00Z",
			}},
			omitToken: true,
			want:      "run=true",
			wantCalls: 0,
		},
		{
			name:       "API HTTP 403 -> fail closed (run=true)",
			statusCode: http.StatusForbidden,
			runs:       nil,
			want:       "run=true",
			wantCalls:  1,
		},
	}

	for _, tc := range apiCases {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeActionsAPI(t, tc.statusCode, tc.runs)
			env := map[string]string{
				"REPO":           "burgdev/testorama",
				"GITHUB_API_URL": api.srv.URL,
			}
			if !tc.omitToken {
				env["GH_TOKEN"] = "stub-token"
			}
			stdout, stderr, code := runFastPath(t, repo.dir, scriptAbs, env, "--diff", base, fastAfter)
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr:\n%s", code, stderr)
			}
			if stdout != tc.want {
				t.Fatalf("got %q, want %q; stderr:\n%s", stdout, tc.want, stderr)
			}
			if got := api.calls.Load(); got != tc.wantCalls {
				t.Errorf("API calls = %d, want %d", got, tc.wantCalls)
			}
			if tc.wantCalls > 0 {
				if head, _ := api.lastHead.Load().(string); head != base {
					t.Errorf("queried head_sha = %q, want %q", head, base)
				}
			}
		})
	}

	greenAPI := newFakeActionsAPI(t, http.StatusOK, []fakeActionsRun{{
		ID: 200, HeadSHA: base, Status: "completed", Conclusion: "success", CreatedAt: "2026-12-13T12:00:00Z",
	}})

	guardCases := []struct {
		name string
		env  map[string]string
		args []string
	}{
		{
			name: "push event never fast-paths",
			env: map[string]string{
				"EVENT_NAME": "push", "EVENT_ACTION": "", "BEFORE": base, "AFTER": fastAfter,
				"GH_TOKEN": "stub-token", "REPO": "burgdev/testorama", "GITHUB_API_URL": greenAPI.srv.URL,
			},
		},
		{
			name: "pull_request opened never fast-paths",
			env: map[string]string{
				"EVENT_NAME": "pull_request", "EVENT_ACTION": "opened", "BEFORE": base, "AFTER": fastAfter,
				"GH_TOKEN": "stub-token", "REPO": "burgdev/testorama", "GITHUB_API_URL": greenAPI.srv.URL,
			},
		},
		{
			name: "gated Go file runs full matrix",
			env: map[string]string{
				"GH_TOKEN": "stub-token", "REPO": "burgdev/testorama", "GITHUB_API_URL": greenAPI.srv.URL,
			},
			args: []string{"--diff", fastAfter, codeAfter},
		},
		{
			name: "docs-site markdown runs full matrix",
			env: map[string]string{
				"GH_TOKEN": "stub-token", "REPO": "burgdev/testorama", "GITHUB_API_URL": greenAPI.srv.URL,
			},
			args: []string{"--diff", codeAfter, docsSiteAfter},
		},
		{
			name: "empty diff fails closed",
			env: map[string]string{
				"GH_TOKEN": "stub-token", "REPO": "burgdev/testorama", "GITHUB_API_URL": greenAPI.srv.URL,
			},
			args: []string{"--diff", base, base},
		},
		{
			name: "unreachable SHA fails closed",
			env: map[string]string{
				"GH_TOKEN": "stub-token", "REPO": "burgdev/testorama", "GITHUB_API_URL": greenAPI.srv.URL,
			},
			args: []string{"--diff", "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef", fastAfter},
		},
	}

	for _, tc := range guardCases {
		t.Run(tc.name, func(t *testing.T) {
			beforeCalls := greenAPI.calls.Load()
			stdout, stderr, code := runFastPath(t, repo.dir, scriptAbs, tc.env, tc.args...)
			if code != 0 {
				t.Fatalf("exit %d, want 0; stderr:\n%s", code, stderr)
			}
			if stdout != "run=true" {
				t.Fatalf("got %q, want run=true; stderr:\n%s", stdout, stderr)
			}
			if greenAPI.calls.Load() != beforeCalls {
				t.Errorf("API should not be queried when guard already refused")
			}
		})
	}
}

// TestCIFastPathOpenSpec: the archive and the ledger entry pushed behind a
// green head cost no leg; what a leg reads is not light.
func TestCIFastPathOpenSpec(t *testing.T) {
	scriptAbs := fastPathTools(t)
	const list = "openspec/changes/x/pr-checks.txt"
	write := func(files ...string) func(*fastPathRepo) {
		return func(r *fastPathRepo) {
			for i := 0; i < len(files); i += 2 {
				r.writeFile(files[i], files[i+1])
			}
		}
	}
	move := func(r *fastPathRepo) {
		r.writeFile("openspec/changes/archive/x/.keep", "")
		r.git("mv", list, "openspec/changes/archive/x/pr-checks.txt")
		r.writeFile("openspec/ledger/x.md", "entry\n")
	}
	for name, tc := range map[string]struct {
		push  func(*fastPathRepo)
		state string // the superseded head's ci run
		want  string
	}{
		"openspec behind a green head": {write("openspec/specs/s/spec.md", "spec\n", "openspec/ledger/x.md", "entry\n"), "success", "run=false"},
		"openspec behind a red head":   {write("openspec/specs/s/spec.md", "spec\n"), "failure", "run=true"},
		"openspec behind a cancelled":  {write("openspec/specs/s/spec.md", "spec\n"), "cancelled", "run=true"},
		"a list the archive moves":     {move, "success", "run=false"},
		"a list with a new line":       {write(list, "a.e2e.ts\nb.e2e.ts\n"), "success", "run=true"},
		"a list that loses a line":     {write(list, ""), "success", "run=true"},
		"a new list":                   {write("openspec/changes/y/pr-checks.txt", "c.e2e.ts\n"), "success", "run=true"},
		"DEVELOPMENT.md":               {write("DEVELOPMENT.md", "more\n"), "success", "run=true"},
		"another root md":              {write("README.md", "more\n"), "success", "run=false"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := newFastPathRepo(t)
			for path, body := range map[string]string{list: "a.e2e.ts\n", "openspec/specs/s/spec.md": "old\n", "DEVELOPMENT.md": "dev\n", "README.md": "read\n"} {
				repo.writeFile(path, body)
			}
			before := repo.commitAll("base")
			tc.push(repo)
			after := repo.commitAll("push")
			api := newFakeActionsAPI(t, http.StatusOK, []fakeActionsRun{{
				ID: 1, HeadSHA: before, Status: "completed", Conclusion: tc.state, CreatedAt: "2027-01-01T00:00:00Z",
			}})
			stdout, stderr, code := runFastPath(t, repo.dir, scriptAbs, map[string]string{
				"GH_TOKEN": "stub-token", "REPO": "o/r", "GITHUB_API_URL": api.srv.URL,
			}, "--diff", before, after)
			if code != 0 || stdout != tc.want {
				t.Errorf("exit %d, %q, want %q; stderr:\n%s", code, stdout, tc.want, stderr)
			}
		})
	}
}
