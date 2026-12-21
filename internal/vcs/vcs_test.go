package vcs

// vcs_test.go — the capture battery (add-analytics-foundations tasks
// 3.1+3.2): CI env detection per provider, direct .git file reads
// (HEAD variants, detached HEAD, packed-refs with peels, loose tags,
// worktree indirection, missing/corrupt files), and the env-over-.git
// precedence chain. All fixtures are plain files — the package itself
// must never spawn a process (the no-git-runtime user law).

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// envOf builds a lookup from a flat map.
func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// --- CI env detection (task 3.1) ---------------------------------------------

func TestCaptureFromEnv(t *testing.T) {
	const sha1 = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b"
	cases := []struct {
		name         string
		env          map[string]string
		branch       string
		tag          string
		commit       string
		source       string
		mergeRequest string
	}{
		{
			name: "github branch pipeline",
			env: map[string]string{
				"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
				"GITHUB_REF_NAME": "main", "GITHUB_SHA": sha1,
			},
			branch: "main", commit: sha1, source: "github-actions",
		},
		{
			name: "github pull request prefers head ref",
			env: map[string]string{
				"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
				"GITHUB_REF_NAME": "42/merge", "GITHUB_HEAD_REF": "feat/milestones", "GITHUB_SHA": sha1,
			},
			branch: "feat/milestones", commit: sha1, source: "github-actions",
		},
		{
			name: "github tag pipeline",
			env: map[string]string{
				"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "tag",
				"GITHUB_REF_NAME": "v1.2.3", "GITHUB_SHA": sha1,
			},
			tag: "v1.2.3", commit: sha1, source: "github-actions",
		},
		{
			name: "github gate off falls through to gitlab",
			env: map[string]string{
				"GITHUB_ACTIONS": "false", "GITLAB_CI": "true",
				"CI_COMMIT_BRANCH": "main", "CI_COMMIT_SHA": sha1,
			},
			branch: "main", commit: sha1, source: "gitlab-ci",
		},
		{
			name: "gitlab branch pipeline",
			env: map[string]string{
				"GITLAB_CI": "true", "CI_COMMIT_BRANCH": "main", "CI_COMMIT_SHA": sha1,
			},
			branch: "main", commit: sha1, source: "gitlab-ci",
		},
		{
			name: "gitlab tag pipeline has no branch var",
			env: map[string]string{
				"GITLAB_CI": "true", "CI_COMMIT_TAG": "v2.0.0", "CI_COMMIT_SHA": sha1,
			},
			tag: "v2.0.0", commit: sha1, source: "gitlab-ci",
		},
		{
			name: "gitlab merge request pipeline captures the iid",
			env: map[string]string{
				"GITLAB_CI": "true", "CI_MERGE_REQUEST_IID": "123",
				"CI_MERGE_REQUEST_SOURCE_BRANCH_NAME": "feat/link",
				"CI_COMMIT_SHA":                       sha1,
			},
			branch: "feat/link", commit: sha1, source: "gitlab-ci", mergeRequest: "123",
		},
		{
			name: "github pull request ref carries the id",
			env: map[string]string{
				"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
				"GITHUB_REF_NAME": "456/merge", "GITHUB_HEAD_REF": "feat/link",
				"GITHUB_REF": "refs/pull/456/merge", "GITHUB_SHA": sha1,
			},
			branch: "feat/link", commit: sha1, source: "github-actions", mergeRequest: "456",
		},
		{
			name: "a non-digit iid writes none",
			env: map[string]string{
				"GITLAB_CI": "true", "CI_MERGE_REQUEST_IID": "abc",
				"CI_MERGE_REQUEST_SOURCE_BRANCH_NAME": "feat/link", "CI_COMMIT_SHA": sha1,
			},
			branch: "feat/link", commit: sha1, source: "gitlab-ci",
		},
		{
			name: "gitlab merge request falls back to source branch",
			env: map[string]string{
				"GITLAB_CI": "true", "CI_MERGE_REQUEST_SOURCE_BRANCH_NAME": "feat/milestones",
				"CI_COMMIT_SHA": sha1,
			},
			branch: "feat/milestones", commit: sha1, source: "gitlab-ci",
		},
		{
			name: "gitlab branch pipeline ignores the merge request var",
			env: map[string]string{
				"GITLAB_CI": "true", "CI_COMMIT_BRANCH": "main",
				"CI_MERGE_REQUEST_SOURCE_BRANCH_NAME": "someone-elses-branch", "CI_COMMIT_SHA": sha1,
			},
			branch: "main", commit: sha1, source: "gitlab-ci",
		},
		{
			name: "gitlab branch pipeline without mr vars writes none",
			env: map[string]string{
				"GITLAB_CI": "true", "CI_COMMIT_BRANCH": "main", "CI_COMMIT_SHA": sha1,
			},
			branch: "main", commit: sha1, source: "gitlab-ci",
		},
		{
			name: "woodpecker mirrors gitlab vocabulary",
			env: map[string]string{
				"CI_SYSTEM_NAME": "woodpecker", "CI_COMMIT_BRANCH": "main",
				"CI_COMMIT_TAG": "v0.9.0", "CI_COMMIT_SHA": sha1,
			},
			branch: "main", tag: "v0.9.0", commit: sha1, source: "woodpecker",
		},
		{
			name: "jenkins multibranch",
			env: map[string]string{
				"BUILD_URL": "https://ci.test/j/x/1/", "GIT_LOCAL_BRANCH": "release/1.4",
				"TAG_NAME": "", "GIT_COMMIT": sha1,
			},
			branch: "release/1.4", commit: sha1, source: "jenkins",
		},
		{
			name: "jenkins git_branch rides with remote prefix as-is",
			env: map[string]string{
				"JENKINS_URL": "https://ci.test/", "GIT_BRANCH": "origin/main", "GIT_COMMIT": sha1,
			},
			branch: "origin/main", commit: sha1, source: "jenkins",
		},
		{
			name: "jenkins tag build",
			env: map[string]string{
				"BUILD_URL": "https://ci.test/j/x/1/", "TAG_NAME": "v3.1.0", "GIT_COMMIT": sha1,
			},
			tag: "v3.1.0", commit: sha1, source: "jenkins",
		},
		{
			name: "buildkite",
			env: map[string]string{
				"BUILDKITE": "true", "BUILDKITE_BRANCH": "main",
				"BUILDKITE_TAG": "v1.0.0", "BUILDKITE_COMMIT": sha1,
			},
			branch: "main", tag: "v1.0.0", commit: sha1, source: "buildkite",
		},
		{
			name: "circleci",
			env: map[string]string{
				"CIRCLECI": "true", "CIRCLE_BRANCH": "main", "CIRCLE_TAG": "v1.0.0", "CIRCLE_SHA1": sha1,
			},
			branch: "main", tag: "v1.0.0", commit: sha1, source: "circleci",
		},
		{
			name: "bitbucket pipelines",
			env: map[string]string{
				"CI": "true", "BITBUCKET_BUILD_NUMBER": "3", "BITBUCKET_BRANCH": "main",
				"BITBUCKET_COMMIT": sha1,
			},
			branch: "main", commit: sha1, source: "bitbucket-pipelines",
		},
		{
			name: "azure branch build",
			env: map[string]string{
				"TF_BUILD": "True", "BUILD_SOURCEBRANCHNAME": "main", "BUILD_SOURCEVERSION": sha1,
			},
			branch: "main", commit: sha1, source: "azure-pipelines",
		},
		{
			name: "azure tag build via sourcebranch ref",
			env: map[string]string{
				"TF_BUILD": "True", "BUILD_SOURCEBRANCH": "refs/tags/v3.1.0",
				"BUILD_SOURCEVERSION": sha1,
			},
			tag: "v3.1.0", commit: sha1, source: "azure-pipelines",
		},
		{
			name:   "drone",
			env:    map[string]string{"DRONE": "true", "DRONE_BRANCH": "main", "DRONE_COMMIT": sha1},
			branch: "main", commit: sha1, source: "drone",
		},
		{
			name: "bare CI=true matches nothing",
			env:  map[string]string{"CI": "true"},
		},
		{
			name: "no CI environment",
			env:  map[string]string{},
		},
		{
			name: "empty values stay absent",
			env: map[string]string{
				"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
				"GITHUB_REF_NAME": "", "GITHUB_SHA": "",
			},
			source: "github-actions", // matched, but nothing extracted
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CaptureFromEnv(envOf(tc.env))
			if got.Branch != tc.branch {
				t.Errorf("branch = %q, want %q", got.Branch, tc.branch)
			}
			if got.Tag != tc.tag {
				t.Errorf("tag = %q, want %q", got.Tag, tc.tag)
			}
			if got.Commit != tc.commit {
				t.Errorf("commit = %q, want %q", got.Commit, tc.commit)
			}
			if got.MergeRequest != tc.mergeRequest {
				t.Errorf("mergeRequest = %q, want %q (P13)", got.MergeRequest, tc.mergeRequest)
			}
			for field, s := range map[string]struct{ val, src string }{
				"branch": {got.Branch, got.BranchSource},
				"tag":    {got.Tag, got.TagSource},
				"commit": {got.Commit, got.CommitSource},
			} {
				if s.val == "" && s.src != "" {
					t.Errorf("%s source = %q with empty value, want \"\"", field, s.src)
				}
				if s.val != "" && s.src != tc.source {
					t.Errorf("%s source = %q, want %q", field, s.src, tc.source)
				}
			}
		})
	}
}

// TestCapturePropertiesMergeRequest is P13's Properties surface: the
// merge-request context rides git.merge_request ONLY when captured (a
// branch pipeline and a non-digit id write none; add-project-git-link
// design §5.2).
func TestCapturePropertiesMergeRequest(t *testing.T) {
	mr := CaptureFromEnv(func(k string) string {
		if k == "GITLAB_CI" {
			return "true"
		}
		if k == "CI_MERGE_REQUEST_IID" {
			return "123"
		}
		if k == "CI_MERGE_REQUEST_SOURCE_BRANCH_NAME" {
			return "feat/link"
		}
		return ""
	})
	got := mr.Properties()
	var found bool
	for _, p := range got {
		if p.Key == "git.merge_request" {
			found = true
			if p.Value != "123" {
				t.Errorf("git.merge_request = %q, want 123", p.Value)
			}
		}
	}
	if !found {
		t.Fatal("no git.merge_request property on a merge-request pipeline (P13)")
	}

	branch := CaptureFromEnv(func(k string) string {
		if k == "GITLAB_CI" {
			return "true"
		}
		if k == "CI_COMMIT_BRANCH" {
			return "main"
		}
		return ""
	})
	for _, p := range branch.Properties() {
		if p.Key == "git.merge_request" {
			t.Errorf("a branch pipeline wrote git.merge_request (P13): %+v", p)
		}
	}

	nonDigit := CaptureFromEnv(func(k string) string {
		if k == "GITLAB_CI" {
			return "true"
		}
		if k == "CI_MERGE_REQUEST_IID" {
			return "abc"
		}
		return ""
	})
	for _, p := range nonDigit.Properties() {
		if p.Key == "git.merge_request" {
			t.Errorf("a non-digit iid wrote git.merge_request (P13/M13b): %+v", p)
		}
	}
}

// TestCaptureFromEnvProviderPrecedence: exactly one provider applies —
// the first whose gate matches in the fixed provider order.
func TestCaptureFromEnvProviderPrecedence(t *testing.T) {
	got := CaptureFromEnv(envOf(map[string]string{
		"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch", "GITHUB_REF_NAME": "gh-main",
		"GITLAB_CI": "true", "CI_COMMIT_BRANCH": "gl-main",
		"DRONE": "true", "DRONE_BRANCH": "dr-main",
	}))
	if got.Branch != "gh-main" || got.BranchSource != "github-actions" {
		t.Fatalf("branch = %q [%s], want gh-main [github-actions]", got.Branch, got.BranchSource)
	}
}

// TestCaptureFromEnvNilLookup: a nil environment reader is the empty
// environment, not a panic.
func TestCaptureFromEnvNilLookup(t *testing.T) {
	if got := CaptureFromEnv(nil); got != (Context{}) {
		t.Fatalf("capture from nil env = %+v, want the zero context", got)
	}
}

// --- direct .git file reads (task 3.2) ----------------------------------------

const (
	shaMain = "0e3d3e48149a8f4ebd7ab2c2e0f57d86f5b9f0bb"
	shaFeat = "1383539bb0b761a53a1fd7e5f3f2b6f0e2ba1d33"
	shaTagA = "4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a4a" // tag OBJECT for annotated
	sha256  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

// writeTree writes relative→content files under root (parent dirs made).
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCaptureFromDir(t *testing.T) {
	cases := []struct {
		name   string
		files  map[string]string // relative to the case root
		branch string
		tag    string
		commit string
	}{
		{
			name: "branch head with loose ref",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": shaMain + "\n",
			},
			branch: "main", commit: shaMain,
		},
		{
			name: "branch name with slashes",
			files: map[string]string{
				".git/HEAD":                          "ref: refs/heads/feature/milestones\n",
				".git/refs/heads/feature/milestones": shaFeat + "\n",
			},
			branch: "feature/milestones", commit: shaFeat,
		},
		{
			name: "branch head resolved from packed-refs only",
			files: map[string]string{
				".git/HEAD":        "ref: refs/heads/packed\n",
				".git/packed-refs": "# pack-refs with: peeled fully-peeled sorted \n" + shaFeat + " refs/heads/packed\n",
			},
			branch: "packed", commit: shaFeat,
		},
		{
			name:   "unborn branch keeps its name, no commit",
			files:  map[string]string{".git/HEAD": "ref: refs/heads/ghost\n"},
			branch: "ghost",
		},
		{
			name:   "detached head sha1",
			files:  map[string]string{".git/HEAD": shaMain + "\n"},
			commit: shaMain,
		},
		{
			name:   "detached head sha256 repository",
			files:  map[string]string{".git/HEAD": sha256 + "\n"},
			commit: sha256,
		},
		{
			name:   "detached head uppercase sha normalizes lowercase",
			files:  map[string]string{".git/HEAD": strings.ToUpper(shaMain) + "\n"},
			commit: shaMain,
		},
		{
			name: "lightweight loose tag at head",
			files: map[string]string{
				".git/HEAD":             "ref: refs/heads/main\n",
				".git/refs/heads/main":  shaMain + "\n",
				".git/refs/tags/v1.2.3": shaMain + "\n",
			},
			branch: "main", tag: "v1.2.3", commit: shaMain,
		},
		{
			name: "nested loose tag name with slash",
			files: map[string]string{
				".git/HEAD":                  "ref: refs/heads/main\n",
				".git/refs/heads/main":       shaMain + "\n",
				".git/refs/tags/release/1.2": shaMain + "\n",
			},
			branch: "main", tag: "release/1.2", commit: shaMain,
		},
		{
			name: "annotated tag peeled in packed-refs",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": shaMain + "\n",
				".git/packed-refs": "# pack-refs with: peeled fully-peeled sorted \n" +
					shaTagA + " refs/tags/v2.0.0\n" +
					"^" + shaMain + "\n",
			},
			branch: "main", tag: "v2.0.0", commit: shaMain,
		},
		{
			name: "explicit peeled ref spelling",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": shaMain + "\n",
				".git/packed-refs": shaTagA + " refs/tags/v2.0.0\n" +
					shaMain + " refs/tags/v2.0.0^{}\n",
			},
			branch: "main", tag: "v2.0.0", commit: shaMain,
		},
		{
			name: "lightweight packed tag",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": shaMain + "\n",
				".git/packed-refs":     shaMain + " refs/tags/v1.0.0\n",
			},
			branch: "main", tag: "v1.0.0", commit: shaMain,
		},
		{
			name: "loose tag wins over packed for the same name",
			files: map[string]string{
				".git/HEAD":             "ref: refs/heads/main\n",
				".git/refs/heads/main":  shaMain + "\n",
				".git/refs/tags/v1.0.0": shaMain + "\n",
				".git/packed-refs":      shaFeat + " refs/tags/v1.0.0\n" + "^" + shaFeat + "\n",
			},
			branch: "main", tag: "v1.0.0", commit: shaMain,
		},
		{
			name: "several tags at head pick lexicographically smallest",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": shaMain + "\n",
				".git/refs/tags/b-tag": shaMain + "\n",
				".git/refs/tags/a-tag": shaMain + "\n",
			},
			branch: "main", tag: "a-tag", commit: shaMain,
		},
		{
			name: "tag at another commit is not this run's tag",
			files: map[string]string{
				".git/HEAD":             "ref: refs/heads/main\n",
				".git/refs/heads/main":  shaMain + "\n",
				".git/refs/tags/v1.0.0": shaFeat + "\n",
			},
			branch: "main", commit: shaMain,
		},
		{
			name: "annotated loose tag without peel cannot match (object sha is not the commit)",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": shaMain + "\n",
				".git/refs/tags/loose": shaTagA + "\n",
			},
			branch: "main", commit: shaMain,
		},
		{
			name:  "corrupt head yields empty context, no error",
			files: map[string]string{".git/HEAD": "garbage, not a ref or sha\n"},
		},
		{
			name:  "missing head yields empty context, no error",
			files: map[string]string{".git/refs/heads/main": shaMain + "\n"},
		},
		{
			name: "corrupt packed-refs lines are skipped",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": shaMain + "\n",
				".git/packed-refs": "not-a-ref-line\n" +
					"zzzz refs/tags/x\n" + // non-hex sha
					shaMain + " refs/tags/v9.9.9\n",
			},
			branch: "main", tag: "v9.9.9", commit: shaMain,
		},
		{
			name: "ref file with garbage is ignored",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": "not a sha at all\n",
			},
			branch: "main", // branch kept; commit unresolvable
		},
		{
			name: "head ref outside refs/heads is not a branch",
			files: map[string]string{
				".git/HEAD":             "ref: refs/tags/v1.0.0\n",
				".git/refs/tags/v1.0.0": shaMain + "\n",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, tc.files)
			got, err := CaptureFromDir(root)
			if err != nil {
				t.Fatalf("CaptureFromDir: %v", err)
			}
			if got.Branch != tc.branch {
				t.Errorf("branch = %q, want %q", got.Branch, tc.branch)
			}
			if got.Tag != tc.tag {
				t.Errorf("tag = %q, want %q", got.Tag, tc.tag)
			}
			if got.Commit != tc.commit {
				t.Errorf("commit = %q, want %q", got.Commit, tc.commit)
			}
			for field, s := range map[string]struct{ val, src string }{
				"branch": {got.Branch, got.BranchSource},
				"tag":    {got.Tag, got.TagSource},
				"commit": {got.Commit, got.CommitSource},
			} {
				if (s.val == "") != (s.src == "") {
					t.Errorf("%s = %q has source %q — value and source must be absent together", field, s.val, s.src)
				}
				if s.src != "" && s.src != SourceGit {
					t.Errorf("%s source = %q, want %q", field, s.src, SourceGit)
				}
			}
		})
	}
}

// TestCaptureFromDirWalkUp: the repo is found from a subdirectory
// (mirrors git's own lookup — testo runs from checkout subdirs too).
func TestCaptureFromDirWalkUp(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		".git/HEAD":             "ref: refs/heads/main\n",
		".git/refs/heads/main":  shaMain + "\n",
		"pkg/tests/result.json": "{}\n",
	})
	got, err := CaptureFromDir(filepath.Join(root, "pkg", "tests"))
	if err != nil {
		t.Fatalf("CaptureFromDir from subdir: %v", err)
	}
	if got.Branch != "main" || got.Commit != shaMain {
		t.Fatalf("capture from subdir = %+v, want branch main commit %s", got, shaMain)
	}
}

// TestCaptureFromDirNoRepo: no .git anywhere → ErrNoRepo (the caller
// decides what that means; Capture treats it as "no fallback").
func TestCaptureFromDirNoRepo(t *testing.T) {
	if _, err := CaptureFromDir(t.TempDir()); !errors.Is(err, ErrNoRepo) {
		t.Fatalf("err = %v, want ErrNoRepo", err)
	}
}

// TestCaptureFromDirCorruptGitFile: a .git FILE without a gitdir
// pointer is corrupt — reported, never a panic.
func TestCaptureFromDirCorruptGitFile(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{".git": "not a gitdir pointer\n"})
	if _, err := CaptureFromDir(root); err == nil || errors.Is(err, ErrNoRepo) {
		t.Fatalf("err = %v, want a corrupt-.git error", err)
	}
}

// TestCaptureFromDirWorktree: .git file indirection — the worktree's
// gitdir owns HEAD, the commondir file points refs/tags back at the
// main repository's .git (relative path, as git writes it).
func TestCaptureFromDirWorktree(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		// main checkout
		".git/HEAD":                 "ref: refs/heads/main\n",
		".git/refs/heads/main":      shaMain + "\n",
		".git/refs/heads/wt-branch": shaFeat + "\n",
		".git/refs/tags/v1.0.0":     shaFeat + "\n",
		".git/packed-refs":          shaMain + " refs/heads/packed-wt\n",
		// linked worktree (commondir is relative to the gitdir:
		// ../.. from .git/worktrees/dev back to .git)
		"wt/.git":                      "gitdir: ../.git/worktrees/dev\n",
		".git/worktrees/dev/HEAD":      "ref: refs/heads/wt-branch\n",
		".git/worktrees/dev/commondir": "../..\n",
	})
	got, err := CaptureFromDir(filepath.Join(root, "wt"))
	if err != nil {
		t.Fatalf("worktree capture: %v", err)
	}
	if got.Branch != "wt-branch" {
		t.Errorf("branch = %q, want wt-branch (the worktree's own HEAD)", got.Branch)
	}
	if got.Commit != shaFeat {
		t.Errorf("commit = %q, want %q (resolved through the common dir)", got.Commit, shaFeat)
	}
	if got.Tag != "v1.0.0" {
		t.Errorf("tag = %q, want v1.0.0 (refs/tags live in the common dir)", got.Tag)
	}
}

// TestCaptureFromDirWorktreeAbsolutePath: gitdir and commondir may be
// absolute (worktrees created from outside the tree, tests relocating
// fixtures).
func TestCaptureFromDirWorktreeAbsolutePath(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		".git/HEAD":             "ref: refs/heads/main\n",
		".git/refs/heads/main":  shaMain + "\n",
		".git/refs/tags/v1.0.0": shaMain + "\n",
	})
	wt := filepath.Join(t.TempDir(), "wt") // a DIFFERENT temp root
	if err := os.MkdirAll(wt, 0o750); err != nil {
		t.Fatal(err)
	}
	gitdir := filepath.Join(root, ".git", "worktrees", "far")
	writeTree(t, root, map[string]string{
		".git/worktrees/far/HEAD":      "ref: refs/heads/main\n",
		".git/worktrees/far/commondir": filepath.Join(root, ".git") + "\n",
	})
	if err := os.WriteFile(filepath.Join(wt, ".git"),
		[]byte("gitdir: "+gitdir+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := CaptureFromDir(wt)
	if err != nil {
		t.Fatalf("worktree capture (absolute): %v", err)
	}
	if got.Branch != "main" || got.Commit != shaMain || got.Tag != "v1.0.0" {
		t.Fatalf("capture = %+v, want main/%s/v1.0.0", got, shaMain)
	}
}

// --- the precedence chain: env over .git, per field ---------------------------

func TestCapture(t *testing.T) {
	ghBranch := envOf(map[string]string{
		"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
		"GITHUB_REF_NAME": "ci-main", "GITHUB_SHA": shaMain,
	})
	repoFiles := map[string]string{
		".git/HEAD":                    "ref: refs/heads/local-branch\n",
		".git/refs/heads/local-branch": shaFeat + "\n",
		".git/refs/tags/v9.9.9":        shaMain + "\n",
	}
	t.Run("env wins per field, git fills tag against the env commit", func(t *testing.T) {
		root := t.TempDir()
		writeTree(t, root, repoFiles)
		got := Capture(ghBranch, root)
		if got.Branch != "ci-main" || got.BranchSource != "github-actions" {
			t.Errorf("branch = %q [%s], want ci-main [github-actions]", got.Branch, got.BranchSource)
		}
		if got.Commit != shaMain || got.CommitSource != "github-actions" {
			t.Errorf("commit = %q [%s], want %s [github-actions]", got.Commit, got.CommitSource, shaMain)
		}
		if got.Tag != "v9.9.9" || got.TagSource != SourceGit {
			t.Errorf("tag = %q [%s], want v9.9.9 [%s] (resolved at the env commit)", got.Tag, got.TagSource, SourceGit)
		}
	})
	t.Run("git tag never matches a different commit than the effective one", func(t *testing.T) {
		root := t.TempDir()
		writeTree(t, root, repoFiles)
		got := Capture(envOf(map[string]string{
			"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
			"GITHUB_REF_NAME": "ci-main", "GITHUB_SHA": "1111111111111111111111111111111111111111",
		}), root)
		if got.Tag != "" {
			t.Errorf("tag = %q, want empty (local tag sits at %s, not at the env commit)", got.Tag, shaMain)
		}
	})
	t.Run("no env, git supplies everything", func(t *testing.T) {
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			".git/HEAD":             "ref: refs/heads/main\n",
			".git/refs/heads/main":  shaMain + "\n",
			".git/refs/tags/v1.0.0": shaMain + "\n",
		})
		got := Capture(nil, root)
		if got.Branch != "main" || got.Tag != "v1.0.0" || got.Commit != shaMain {
			t.Fatalf("capture = %+v, want main/v1.0.0/%s", got, shaMain)
		}
		if got.BranchSource != SourceGit || got.TagSource != SourceGit || got.CommitSource != SourceGit {
			t.Fatalf("sources = %q/%q/%q, want git/git/git", got.BranchSource, got.TagSource, got.CommitSource)
		}
	})
	t.Run("first dir with a repo wins; empty and repo-less dirs skipped", func(t *testing.T) {
		withRepo := t.TempDir()
		writeTree(t, withRepo, map[string]string{
			".git/HEAD":              "ref: refs/heads/second\n",
			".git/refs/heads/second": shaMain + "\n",
		})
		got := Capture(nil, "", t.TempDir(), filepath.Join(withRepo, "deep", "missing"), withRepo)
		if got.Branch != "second" {
			t.Fatalf("branch = %q, want second (walk-up from the missing subdir)", got.Branch)
		}
	})
	t.Run("no repo anywhere keeps the env fields", func(t *testing.T) {
		got := Capture(ghBranch, t.TempDir())
		if got.Branch != "ci-main" || got.Commit != shaMain || got.Tag != "" {
			t.Fatalf("capture = %+v, want ci-main/-/%s", got, shaMain)
		}
	})
}

// --- the property projection ---------------------------------------------------

func TestContextProperties(t *testing.T) {
	c := Context{Branch: "main", Tag: "", Commit: shaMain,
		BranchSource: SourceGit, CommitSource: SourceGit}
	props := c.Properties()
	want := []Property{{Key: "git.branch", Value: "main"}, {Key: "git.commit", Value: shaMain}}
	if len(props) != len(want) {
		t.Fatalf("properties = %+v, want %+v", props, want)
	}
	for i, p := range props {
		if p != want[i] {
			t.Fatalf("properties[%d] = %+v, want %+v", i, p, want[i])
		}
	}
	if (Context{}).Properties() != nil {
		t.Fatal("zero context must yield no properties")
	}
}

func TestContextString(t *testing.T) {
	c := Context{Branch: "main", Tag: "v1.0", Commit: shaMain,
		BranchSource: "github-actions", TagSource: SourceGit, CommitSource: "github-actions"}
	got := c.String()
	for _, want := range []string{"branch=main [github-actions]", "tag=v1.0 [git]", "commit=" + shaMain + " [github-actions]"} {
		if !strings.Contains(got, want) {
			t.Errorf("String() missing %q: %q", want, got)
		}
	}
	if (Context{}).String() != "" {
		t.Error("zero context String() must be empty")
	}
}
