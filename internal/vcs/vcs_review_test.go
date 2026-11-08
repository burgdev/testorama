package vcs

// vcs_review_test.go — the review follow-up battery (add-analytics-
// foundations task 3.5b): the mixed-provenance cases the first round
// missed (env commit vs .git HEAD disagreement, GITHUB_HEAD_REF with
// the .git fallback), the hostile-input file shapes (CRLF endings,
// empty files, NUL bytes), packed-refs truncated exactly at the read
// cap, orphan ^{} peel lines, and the Go NATIVE fuzz target over a
// temp .git tree — arbitrary bytes in, capture invariants out, zero
// hangs or panics. All fixtures are plain files (the no-git-runtime
// user law holds for tests too).

import (
	"strings"
	"testing"
)

// TestCaptureEnvCommitDisagreesWithDotGitHead pins the mixed-provenance
// guard: the CI env names one commit, the local .git HEAD sits on a
// DIFFERENT one (merge-commit checkouts, reused workspaces). Branch and
// commit come from the env (env-over-.git, per field); the .git tag at
// the OTHER commit must never ride — a tag from a different commit is
// not this run's tag.
func TestCaptureEnvCommitDisagreesWithDotGitHead(t *testing.T) {
	env := envOf(map[string]string{
		"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
		"GITHUB_REF_NAME": "ci-main", "GITHUB_SHA": "1111111111111111111111111111111111111111",
	})
	newRepo := func(t *testing.T) string {
		t.Helper()
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			".git/HEAD":                    "ref: refs/heads/local-branch\n",
			".git/refs/heads/local-branch": shaFeat + "\n",
			".git/refs/tags/v9.9.9":        shaFeat + "\n",
		})
		return root
	}
	t.Run("env fields win, foreign-commit tag dropped", func(t *testing.T) {
		got := Capture(env, newRepo(t))
		if got.Branch != "ci-main" || got.BranchSource != "github-actions" {
			t.Errorf("branch = %q [%s], want ci-main [github-actions]", got.Branch, got.BranchSource)
		}
		if got.Commit != "1111111111111111111111111111111111111111" || got.CommitSource != "github-actions" {
			t.Errorf("commit = %q [%s], want the env sha [github-actions]", got.Commit, got.CommitSource)
		}
		if got.Tag != "" {
			t.Errorf("tag = %q [%s], want empty (the local tag sits at %s, not at the env commit)",
				got.Tag, got.TagSource, shaFeat)
		}
	})
	t.Run("env branch wins even when the commits agree", func(t *testing.T) {
		env := envOf(map[string]string{
			"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
			"GITHUB_REF_NAME": "ci-main", "GITHUB_SHA": shaFeat,
		})
		got := Capture(env, newRepo(t))
		if got.Branch != "ci-main" {
			t.Errorf("branch = %q, want ci-main (env over .git per field)", got.Branch)
		}
		if got.Tag != "v9.9.9" || got.TagSource != SourceGit {
			t.Errorf("tag = %q [%s], want v9.9.9 [git] (the .git fallback fills the tag at the effective commit)",
				got.Tag, got.TagSource)
		}
	})
}

// TestCaptureGitHubHeadRefWithDotGitFallback: a GitHub PR pipeline —
// GITHUB_HEAD_REF carries the head branch (GITHUB_REF_NAME is
// "42/merge") while the workspace checkout sits on its own branch. The
// env head ref wins over the .git branch; the .git fallback still
// resolves the tag, but only at the effective commit (GITHUB_SHA).
func TestCaptureGitHubHeadRefWithDotGitFallback(t *testing.T) {
	env := envOf(map[string]string{
		"GITHUB_ACTIONS": "true", "GITHUB_REF_TYPE": "branch",
		"GITHUB_REF_NAME": "42/merge", "GITHUB_HEAD_REF": "feature-42", "GITHUB_SHA": shaMain,
	})
	t.Run("dot git fills the tag at the env commit", func(t *testing.T) {
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			".git/HEAD":             "ref: refs/heads/main\n",
			".git/refs/heads/main":  shaMain + "\n",
			".git/refs/tags/v1.0.0": shaMain + "\n",
		})
		got := Capture(env, root)
		if got.Branch != "feature-42" || got.BranchSource != "github-actions" {
			t.Errorf("branch = %q [%s], want feature-42 [github-actions] (head ref over 42/merge AND over the .git branch)",
				got.Branch, got.BranchSource)
		}
		if got.Tag != "v1.0.0" || got.TagSource != SourceGit {
			t.Errorf("tag = %q [%s], want v1.0.0 [git]", got.Tag, got.TagSource)
		}
		if got.Commit != shaMain {
			t.Errorf("commit = %q, want %s", got.Commit, shaMain)
		}
	})
	t.Run("local tag at another commit stays out", func(t *testing.T) {
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			".git/HEAD":             "ref: refs/heads/main\n",
			".git/refs/heads/main":  shaFeat + "\n",
			".git/refs/tags/v1.0.0": shaFeat + "\n",
		})
		got := Capture(env, root)
		if got.Tag != "" {
			t.Errorf("tag = %q [%s], want empty (workspace tag sits at %s, the env commit is %s)",
				got.Tag, got.TagSource, shaFeat, shaMain)
		}
	})
}

// TestCaptureFromDirCRLF: Windows-authored trees carry CRLF line
// endings in HEAD, loose refs and packed-refs — every first-line trim
// must strip the \r (a trailing \r makes a 41-char "sha" and a
// "branch\r" ref name).
func TestCaptureFromDirCRLF(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		".git/HEAD":            "ref: refs/heads/main\r\n",
		".git/refs/heads/main": shaMain + "\r\n",
		".git/packed-refs": "# pack-refs with: peeled fully-peeled sorted \r\n" +
			shaTagA + " refs/tags/v2.0.0\r\n" +
			"^" + shaMain + "\r\n",
	})
	got, err := CaptureFromDir(root)
	if err != nil {
		t.Fatalf("CaptureFromDir: %v", err)
	}
	if got.Branch != "main" {
		t.Errorf("branch = %q, want main (CR stripped)", got.Branch)
	}
	if got.Commit != shaMain {
		t.Errorf("commit = %q, want %s (CR stripped from the loose ref)", got.Commit, shaMain)
	}
	if got.Tag != "v2.0.0" {
		t.Errorf("tag = %q, want v2.0.0 (CR stripped from the packed entry and its peel)", got.Tag)
	}
	// Detached HEAD with CRLF resolves too.
	detached := t.TempDir()
	writeTree(t, detached, map[string]string{".git/HEAD": shaMain + "\r\n"})
	got, err = CaptureFromDir(detached)
	if err != nil {
		t.Fatalf("CaptureFromDir (detached): %v", err)
	}
	if got.Commit != shaMain {
		t.Errorf("detached commit = %q, want %s", got.Commit, shaMain)
	}
}

// TestCaptureFromDirEmptyFiles: zero-byte HEAD/packed-refs/ref files are
// corrupt-but-harmless — the empty context, never an error, never a
// panic.
func TestCaptureFromDirEmptyFiles(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		".git/HEAD":            "",
		".git/packed-refs":     "",
		".git/refs/heads/main": "",
	})
	got, err := CaptureFromDir(root)
	if err != nil {
		t.Fatalf("CaptureFromDir on empty files: %v", err)
	}
	if got != (Context{}) {
		t.Errorf("empty files must yield the zero context, got %+v", got)
	}
}

// TestCaptureFromDirNULBytes: NUL bytes in HEAD, refs and packed-refs
// (binary garbage, truncated writes) are rejected per component — a NUL
// is a control char, so ref names die in validRefName and shas die in
// isCommitSHA. Never a panic, never a hang.
func TestCaptureFromDirNULBytes(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
	}{
		{
			name:  "NUL in head branch name",
			files: map[string]string{".git/HEAD": "ref: refs/heads/ma\x00in\n"},
		},
		{
			name:  "NUL after detached sha",
			files: map[string]string{".git/HEAD": shaMain[:20] + "\x00" + shaMain[21:] + "\n"},
		},
		{
			name: "NUL in loose ref body",
			files: map[string]string{
				".git/HEAD":            "ref: refs/heads/main\n",
				".git/refs/heads/main": shaMain[:20] + "\x00" + shaMain[21:] + "\n",
			},
		},
		{
			name: "NUL in packed-refs sha and ref name",
			files: map[string]string{
				".git/HEAD": "ref: refs/heads/main\n",
				".git/packed-refs": "zz\x00zz refs/tags/x\n" +
					shaMain[:20] + "\x00" + shaMain[21:] + " refs/tags/y\n" +
					shaFeat + " refs/ta\x00gs/z\n",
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
			if got.Tag != "" {
				t.Errorf("tag = %q, want empty (every NUL-carrying entry rejected)", got.Tag)
			}
			if got.Commit != "" && strings.ContainsRune(got.Commit, 0) {
				t.Errorf("commit = %q carries a NUL", got.Commit)
			}
			if got.Branch != "" && strings.ContainsRune(got.Branch, 0) {
				t.Errorf("branch = %q carries a NUL", got.Branch)
			}
		})
	}
	// The surrounding tree still resolves when only SOME lines are
	// poisoned: the healthy packed entry survives the NUL ones.
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		".git/HEAD":            "ref: refs/heads/main\n",
		".git/refs/heads/main": shaMain + "\n",
		".git/packed-refs": "\x00\x00\x00 refs/tags/x\n" +
			shaMain + " refs/tags/v1.0.0\n",
	})
	got, err := CaptureFromDir(root)
	if err != nil {
		t.Fatalf("CaptureFromDir: %v", err)
	}
	if got.Tag != "v1.0.0" {
		t.Errorf("tag = %q, want v1.0.0 (the healthy line survives)", got.Tag)
	}
}

// TestReadPackedRefsTruncatedAtCap: a packed-refs larger than the read
// cap is cut mid-file — the cut line is a partial sha and must be
// skipped, the lines that landed whole keep resolving, and nothing
// panics. The filler is sized so the cap lands 25 bytes INTO the last
// line's 40-hex sha (deterministic mid-line cut).
func TestReadPackedRefsTruncatedAtCap(t *testing.T) {
	early := shaMain + " refs/heads/early\n"
	late := shaFeat + " refs/heads/late\n"
	filler := int(packedRefsCap) - len(early) - 25 - 1 // -1 for the filler's own newline
	body := early + strings.Repeat("#", filler) + "\n" + late
	if int64(len(body)) <= packedRefsCap {
		t.Fatalf("fixture (%d bytes) does not exceed the cap (%d)", len(body), packedRefsCap)
	}
	mk := func(head string) string {
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			".git/HEAD":        head,
			".git/packed-refs": body,
		})
		return root
	}
	t.Run("ref fully inside the cap resolves", func(t *testing.T) {
		got, err := CaptureFromDir(mk("ref: refs/heads/early\n"))
		if err != nil {
			t.Fatalf("CaptureFromDir: %v", err)
		}
		if got.Branch != "early" || got.Commit != shaMain {
			t.Errorf("capture = %q/%q, want early/%s (the whole line survived the cap)",
				got.Branch, got.Commit, shaMain)
		}
	})
	t.Run("ref cut mid-sha by the cap does not resolve", func(t *testing.T) {
		got, err := CaptureFromDir(mk("ref: refs/heads/late\n"))
		if err != nil {
			t.Fatalf("CaptureFromDir: %v", err)
		}
		if got.Commit != "" {
			t.Errorf("commit = %q, want empty (the line was cut mid-sha at the cap)", got.Commit)
		}
		if got.Branch != "late" {
			t.Errorf("branch = %q, want late (HEAD itself was read whole)", got.Branch)
		}
	})
}

// TestReadPackedRefsOrphanPeel: a ^<sha> peel line with no preceding
// ref (first line of the file, or after a corrupt line the parser
// dropped) attaches to NOTHING — dropped, never fatal, and never
// misattached to a LATER line. The closing sub-case pins that a
// legitimate peel still attaches after the orphans.
func TestReadPackedRefsOrphanPeel(t *testing.T) {
	mk := func(packed string) string {
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			".git/HEAD":            "ref: refs/heads/main\n",
			".git/refs/heads/main": shaMain + "\n",
			".git/packed-refs":     packed,
		})
		return root
	}
	t.Run("peel before any ref is dropped", func(t *testing.T) {
		got, err := CaptureFromDir(mk("^" + shaMain + "\n" + shaTagA + " refs/tags/v2.0.0\n"))
		if err != nil {
			t.Fatalf("CaptureFromDir: %v", err)
		}
		if got.Tag != "" {
			t.Errorf("tag = %q, want empty (orphan peel dropped — the entry keeps its tag-object sha %s, not the commit)",
				got.Tag, shaTagA)
		}
	})
	t.Run("peel after a corrupt line is dropped, later valid peel attaches", func(t *testing.T) {
		got, err := CaptureFromDir(mk("zzzz not-a-ref-line\n" +
			"^" + shaMain + "\n" + // orphan: the corrupt line above was dropped
			shaTagA + " refs/tags/v2.0.0\n" +
			"^" + shaMain + "\n"))
		if err != nil {
			t.Fatalf("CaptureFromDir: %v", err)
		}
		if got.Tag != "v2.0.0" {
			t.Errorf("tag = %q, want v2.0.0 (only the orphan peel dropped; the valid one still peels to %s)",
				got.Tag, shaMain)
		}
	})
	t.Run("non-sha peel line is dropped", func(t *testing.T) {
		got, err := CaptureFromDir(mk("zzzz\n" + shaTagA + " refs/tags/v2.0.0\n"))
		if err != nil {
			t.Fatalf("CaptureFromDir: %v", err)
		}
		if got.Tag != "" {
			t.Errorf("tag = %q, want empty (a non-hex peel line attaches nothing)", got.Tag)
		}
	})
}

// FuzzCaptureFromDir is the NATIVE fuzz target (testing.F, task 3.5b):
// arbitrary bytes become a temp .git tree's HEAD, loose ref, loose tag
// and packed-refs; the capture must never panic or hang and must keep
// its semantic invariants — a non-empty branch/tag passes validRefName,
// a non-empty commit is a 40/64-hex sha, a tag implies a commit, and
// every value is attributed to SourceGit exactly when non-empty.
func FuzzCaptureFromDir(f *testing.F) {
	f.Add("ref: refs/heads/main\n", shaMain+"\n",
		"# pack-refs with: peeled fully-peeled sorted \n"+shaTagA+" refs/tags/v2.0.0\n^"+shaMain+"\n",
		shaMain+"\n")
	f.Add("ref: refs/heads/main\r\n", shaMain+"\r\n", shaMain+" refs/tags/v1.0.0\r\n", "\x00")
	f.Add("", "", "", "")
	f.Add("garbage, not a ref or sha\n", "not a sha at all\n", "\x00\x00\x00 refs/tags/x\n", "zzz")
	f.Add(shaMain, shaFeat, shaTagA+" refs/tags/t\n^"+shaMain+"\n", sha256+"\n")
	f.Add("ref: refs/heads/ma\x00in\n", "ref: refs/heads/x\n", "^"+shaMain+"\n", "")
	f.Fuzz(func(t *testing.T, head, looseMain, packed, looseTag string) {
		root := t.TempDir()
		writeTree(t, root, map[string]string{
			".git/HEAD":            head,
			".git/refs/heads/main": looseMain,
			".git/packed-refs":     packed,
			".git/refs/tags/v1":    looseTag,
		})
		got, err := CaptureFromDir(root)
		if err != nil {
			t.Fatalf("CaptureFromDir must never error on a readable tree: %v", err)
		}
		if got.Branch != "" && !validRefName(got.Branch) {
			t.Errorf("branch %q fails validRefName", got.Branch)
		}
		if got.Commit != "" && !isCommitSHA(got.Commit) {
			t.Errorf("commit %q fails isCommitSHA", got.Commit)
		}
		if got.Tag != "" {
			if !validRefName(got.Tag) {
				t.Errorf("tag %q fails validRefName", got.Tag)
			}
			if got.Commit == "" {
				t.Errorf("tag %q with no commit — tags only count at the effective commit", got.Tag)
			}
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
