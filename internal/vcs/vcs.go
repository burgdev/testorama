// Package vcs captures the version-control context of a test run —
// branch, tag and commit — with ZERO dependency on the git runtime
// (the user law: "Do not depend on git runtime, read it directly (only
// file access) if .git exists"). No subprocess is ever spawned, no
// go-git dependency exists: the primary source is the CI environment
// (GitHub/GitLab/Jenkins and the other majors export the ref/sha as
// env vars), the fallback is direct reads of the .git directory
// (HEAD, refs/, packed-refs — pure file access), and the two compose
// through a precedence chain: env-over-.git per field.
//
// The capture never fails: missing or corrupt .git state simply yields
// an empty field, because an upload must never break on repo quirks.
// The captured context is exposed as Context.Properties() — the
// git.branch/git.tag/git.commit set — for the upload-time wiring (the
// ingest side owns the property source stamp).
package vcs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// SourceGit marks a field read directly from the .git directory; every
// other non-empty Context source is a CI provider name (see providers).
const SourceGit = "git"

// Property is one captured git context property: one of git.branch,
// git.tag, git.commit with its non-empty value.
type Property struct {
	Key   string
	Value string
}

// Context is the captured version-control context. Each field carries
// its own source: "" (unknown/absent), SourceGit, or the CI provider
// name that supplied it ("github-actions", …). Fields are independent —
// a CI branch pipeline yields branch+commit from the provider and
// possibly a tag from the .git fallback.
type Context struct {
	Branch       string
	BranchSource string
	Tag          string
	TagSource    string
	Commit       string
	CommitSource string
	// MergeRequest is the merge-request/pull-request id when the CI
	// pipeline is one (add-project-git-link design §5.2): GitLab's
	// CI_MERGE_REQUEST_IID, GitHub Actions' GITHUB_REF of the form
	// refs/pull/<digits>/merge — the ASCII digits alone. A non-digit
	// value and the other providers write nothing.
	MergeRequest       string
	MergeRequestSource string
}

// Properties renders the capture as the git.branch/git.tag/git.commit
// property set (empty fields dropped, fixed deterministic order; nil
// when nothing was captured). The caller owns the transport; the
// ingest side owns the source stamp.
func (c Context) Properties() []Property {
	var out []Property
	add := func(key, value string) {
		if value != "" {
			out = append(out, Property{Key: key, Value: value})
		}
	}
	add("git.branch", c.Branch)
	add("git.tag", c.Tag)
	add("git.commit", c.Commit)
	add("git.merge_request", c.MergeRequest)
	return out
}

// String renders the context one-line for CLI narration ("branch=…
// tag=… commit=… (source)" per field, comma-joined).
func (c Context) String() string {
	var parts []string
	add := func(name, value, source string) {
		if value == "" {
			return
		}
		if source == "" {
			parts = append(parts, fmt.Sprintf("%s=%s", name, value))
			return
		}
		parts = append(parts, fmt.Sprintf("%s=%s [%s]", name, value, source))
	}
	add("branch", c.Branch, c.BranchSource)
	add("tag", c.Tag, c.TagSource)
	add("commit", c.Commit, c.CommitSource)
	add("merge_request", c.MergeRequest, c.MergeRequestSource)
	return strings.Join(parts, ", ")
}

// pullRequestID extracts the ASCII digits from GitHub Actions' GITHUB_REF
// of the form refs/pull/<digits>/merge (add-project-git-link design
// §5.2); any other form answers "".
func pullRequestID(ref string) string {
	const prefix = "refs/pull/"
	if !strings.HasPrefix(ref, prefix) || !strings.HasSuffix(ref, "/merge") {
		return ""
	}
	return asciiDigits(strings.TrimSuffix(strings.TrimPrefix(ref, prefix), "/merge"))
}

// asciiDigits answers s when every rune is an ASCII digit (links.
// issueNumber's law: a unicode digit never mints), "" otherwise.
func asciiDigits(s string) string {
	if s == "" {
		return ""
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return ""
		}
	}
	return s
}

// ErrNoRepo reports that no .git exists at or above the given
// directory (both plain directories and .git files count).
var ErrNoRepo = errors.New("no .git repository found")

// Capture composes the two sources through the precedence chain
// (env-over-.git, per field): the CI environment supplies what it
// knows, and the first of dirs whose walk-up finds a .git fills the
// rest. A tag from .git only counts when it resolves (peeled, for
// annotated tags) to the EFFECTIVE commit — the env-provided sha when
// one exists, the .git-read HEAD sha otherwise — so mixed provenance
// never reports a tag from a different commit. Capture never returns
// an error; a missing repo just leaves the env fields as they are.
func Capture(get func(string) string, dirs ...string) Context {
	c := CaptureFromEnv(get)
	if c.Branch != "" && c.Tag != "" && c.Commit != "" {
		return c // complete from the environment — .git adds nothing
	}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		r, err := openRepo(dir)
		if err != nil {
			continue // no repo here — try the next dir
		}
		st := r.readStateWithTags()
		if c.Branch == "" && st.branch != "" {
			c.Branch, c.BranchSource = st.branch, SourceGit
		}
		if c.Commit == "" && st.commit != "" {
			c.Commit, c.CommitSource = st.commit, SourceGit
		}
		if c.Tag == "" {
			// Match against the effective commit: env sha wins, the
			// .git-read sha fills. A local tag pointing at some other
			// commit is not this run's tag.
			if tag := st.tagAt(c.Commit); tag != "" {
				c.Tag, c.TagSource = tag, SourceGit
			}
		}
		return c
	}
	return c
}

// CaptureFromEnv reads the CI-provider environment. The first provider
// whose gate matches supplies its fields; providers do not compose (a
// CI system exports its own vocabulary — nesting is the exception, and
// the fixed order below keeps it deterministic). Fields the provider
// leaves empty stay empty here (the .git fallback in Capture fills
// them). A nil get is treated as an empty environment.
func CaptureFromEnv(get func(string) string) Context {
	if get == nil {
		return Context{}
	}
	for _, p := range providers {
		if !p.match(get) {
			continue
		}
		branch, tag, commit, mergeRequest := p.fields(get)
		return Context{
			Branch: branch, BranchSource: p.source(branch),
			Tag: tag, TagSource: p.source(tag),
			Commit: commit, CommitSource: p.source(commit),
			MergeRequest: mergeRequest, MergeRequestSource: p.source(mergeRequest),
		}
	}
	return Context{}
}

// envProvider is one CI system's environment dialect: a gate that
// recognizes the system and the field extractors from its variables.
// The fourth value is the merge-request id (add-project-git-link design
// §5.2 — only the providers that carry one return a non-empty string).
type envProvider struct {
	name   string
	match  func(get func(string) string) bool
	fields func(get func(string) string) (branch, tag, commit, mergeRequest string)
}

// source labels a field with the provider name ("" stays "" for empty
// fields — absent is absent, not attributed).
func (p envProvider) source(v string) string {
	if v == "" {
		return ""
	}
	return p.name
}

// providers lists the supported CI systems in fixed precedence order.
// Gates are specific (a bare CI=true matches nothing — half the
// systems set it), so nesting CI systems resolves deterministically.
//
// Jenkins GIT_BRANCH may carry a remote prefix ("origin/main"); the
// value rides as-is (GIT_LOCAL_BRANCH is preferred when the pipeline
// sets it) — milestone rules match either form, and inventing a strip
// would silently rewrite what the CI reported.
var providers = []envProvider{
	{
		name:  "github-actions",
		match: func(get func(string) string) bool { return get("GITHUB_ACTIONS") == "true" },
		fields: func(get func(string) string) (string, string, string, string) {
			branch := ""
			if get("GITHUB_HEAD_REF") != "" { // pull_request: the head branch, not "123/merge"
				branch = get("GITHUB_HEAD_REF")
			} else if get("GITHUB_REF_TYPE") == "branch" {
				branch = get("GITHUB_REF_NAME")
			}
			tag := ""
			if get("GITHUB_REF_TYPE") == "tag" {
				tag = get("GITHUB_REF_NAME")
			}
			return branch, tag, get("GITHUB_SHA"), pullRequestID(get("GITHUB_REF"))
		},
	},
	{
		name:  "gitlab-ci",
		match: func(get func(string) string) bool { return get("GITLAB_CI") != "" },
		fields: func(get func(string) string) (string, string, string, string) {
			branch := get("CI_COMMIT_BRANCH")
			if branch == "" {
				// Merge-request pipelines export no CI_COMMIT_BRANCH — the
				// SOURCE branch is the run's branch (PR-pipeline branch
				// resolution, review 3.5d). Branch pipelines are untouched:
				// CI_COMMIT_BRANCH wins whenever it is set.
				branch = get("CI_MERGE_REQUEST_SOURCE_BRANCH_NAME")
			}
			return branch, get("CI_COMMIT_TAG"), get("CI_COMMIT_SHA"), asciiDigits(get("CI_MERGE_REQUEST_IID"))
		},
	},
	{
		// Woodpecker mirrors GitLab's CI_COMMIT_* vocabulary; its own
		// markers keep it distinguishable from a real GitLab runner.
		name: "woodpecker",
		match: func(get func(string) string) bool {
			return get("CI_SYSTEM_NAME") == "woodpecker" || get("CI") == "woodpecker"
		},
		fields: func(get func(string) string) (string, string, string, string) {
			return get("CI_COMMIT_BRANCH"), get("CI_COMMIT_TAG"), get("CI_COMMIT_SHA"), ""
		},
	},
	{
		name: "jenkins",
		match: func(get func(string) string) bool {
			return get("BUILD_URL") != "" || get("JENKINS_URL") != ""
		},
		fields: func(get func(string) string) (string, string, string, string) {
			branch := get("GIT_LOCAL_BRANCH")
			if branch == "" {
				branch = get("GIT_BRANCH")
			}
			return branch, get("TAG_NAME"), get("GIT_COMMIT"), ""
		},
	},
	{
		name:  "buildkite",
		match: func(get func(string) string) bool { return get("BUILDKITE") == "true" },
		fields: func(get func(string) string) (string, string, string, string) {
			return get("BUILDKITE_BRANCH"), get("BUILDKITE_TAG"), get("BUILDKITE_COMMIT"), ""
		},
	},
	{
		name:  "circleci",
		match: func(get func(string) string) bool { return get("CIRCLECI") == "true" },
		fields: func(get func(string) string) (string, string, string, string) {
			return get("CIRCLE_BRANCH"), get("CIRCLE_TAG"), get("CIRCLE_SHA1"), ""
		},
	},
	{
		name: "bitbucket-pipelines",
		match: func(get func(string) string) bool {
			return get("BITBUCKET_BUILD_NUMBER") != "" || get("BITBUCKET_COMMIT") != ""
		},
		fields: func(get func(string) string) (string, string, string, string) {
			return get("BITBUCKET_BRANCH"), get("BITBUCKET_TAG"), get("BITBUCKET_COMMIT"), ""
		},
	},
	{
		name:  "azure-pipelines",
		match: func(get func(string) string) bool { return get("TF_BUILD") != "" },
		fields: func(get func(string) string) (string, string, string, string) {
			tag := ""
			if ref := get("BUILD_SOURCEBRANCH"); strings.HasPrefix(ref, "refs/tags/") {
				tag = strings.TrimPrefix(ref, "refs/tags/")
			}
			return get("BUILD_SOURCEBRANCHNAME"), tag, get("BUILD_SOURCEVERSION"), ""
		},
	},
	{
		name:  "drone",
		match: func(get func(string) string) bool { return get("DRONE") != "" },
		fields: func(get func(string) string) (string, string, string, string) {
			return get("DRONE_BRANCH"), get("DRONE_TAG"), get("DRONE_COMMIT"), ""
		},
	},
}

// --- direct .git reads (pure file access — NO git binary, ever) --------------

// Read caps: .git metadata files are tiny; the caps are rails against
// a corrupt or hostile tree, not spec (packed-refs with ~100k refs is
// comfortably under 8 MiB).
const (
	headCap       = 4 << 10
	commonDirCap  = 4 << 10
	packedRefsCap = 8 << 20
)

// repo is a located .git: gitDir is where HEAD lives (a worktree's own
// directory when .git is a file), commonDir is where refs and
// packed-refs live (the main repository's .git — same as gitDir for a
// plain checkout).
type repo struct {
	gitDir    string
	commonDir string
}

// openRepo finds the repository at or above dir: .git may be a
// directory (plain checkout) or a FILE ("gitdir: <path>" — linked
// worktrees), and the walk-up mirrors git's own lookup so testo can
// run from any subdirectory of the checkout.
func openRepo(dir string) (*repo, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for cur := abs; ; {
		p := filepath.Join(cur, ".git")
		if fi, serr := os.Stat(p); serr == nil {
			if fi.IsDir() {
				return resolveGitDir(p)
			}
			if fi.Mode().IsRegular() {
				// Linked worktree: ".git" is a file pointing at the
				// worktree's gitdir (relative to this file's directory).
				data, rerr := readCapped(p, headCap)
				if rerr != nil {
					return nil, fmt.Errorf(".git file unreadable: %w", rerr)
				}
				line := firstLine(data)
				target, ok := strings.CutPrefix(line, "gitdir:")
				if !ok || strings.TrimSpace(target) == "" {
					return nil, fmt.Errorf(".git file at %s is corrupt (want \"gitdir: <path>\")", p)
				}
				gitDir := filepath.Clean(strings.TrimSpace(target))
				if !filepath.IsAbs(gitDir) {
					gitDir = filepath.Join(cur, gitDir)
				}
				return resolveGitDir(gitDir)
			}
			return nil, fmt.Errorf("%s is neither a directory nor a gitdir file", p)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return nil, ErrNoRepo
		}
		cur = parent
	}
}

// resolveGitDir finalizes a gitdir: HEAD lives in it, while refs and
// packed-refs live in the COMMON dir — a worktree's gitdir carries a
// "commondir" file naming the main repository's .git (relative to the
// gitdir unless absolute). Without one, gitDir is its own common dir.
func resolveGitDir(gitDir string) (*repo, error) {
	if fi, err := os.Stat(gitDir); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("gitdir %s is not a directory", gitDir)
	}
	common := gitDir
	if data, err := readCapped(filepath.Join(gitDir, "commondir"), commonDirCap); err == nil {
		if c := strings.TrimSpace(string(data)); c != "" {
			if !filepath.IsAbs(c) {
				c = filepath.Join(gitDir, c)
			}
			common = filepath.Clean(c)
		}
	}
	return &repo{gitDir: gitDir, commonDir: common}, nil
}

// gitState is the raw state read from a repo: what HEAD names, the sha
// it resolves to (if any), and every tag whose commit is resolvable.
type gitState struct {
	branch string // "" on detached HEAD
	commit string // "" when HEAD names an unborn/unresolvable ref
	tags   []tagEntry
}

// tagEntry is one tag with the commit it resolves to: the peeled sha
// for annotated tags in packed-refs, the ref's own sha for lightweight
// tags. A loose ANNOTATED tag cannot be peeled without parsing git
// objects — out of scope for pure file access — so it only matches
// when the tag object's sha IS the commit (git writes peels into
// packed-refs on pack-refs, which is where annotated tags resolve).
type tagEntry struct {
	name   string
	commit string
}

// readState reads HEAD and the tag table. Any missing or corrupt piece
// degrades to an empty value — never an error (a repo with a missing
// packed-refs is a normal loose-refs checkout).
func (r *repo) readState() gitState {
	st := gitState{}
	data, err := readCapped(filepath.Join(r.gitDir, "HEAD"), headCap)
	if err != nil {
		return st
	}
	line := firstLine(data)
	if ref, ok := strings.CutPrefix(line, "ref: "); ok {
		ref = strings.TrimSpace(ref)
		if branch, ok := strings.CutPrefix(ref, "refs/heads/"); ok && validRefName(branch) {
			st.branch = branch
			st.commit = r.resolveRef(ref)
		}
		return st
	}
	if isCommitSHA(line) {
		st.commit = strings.ToLower(line)
	}
	return st
}

// resolveRef reads a full ref name ("refs/heads/x"): the loose file
// wins (git's own precedence), packed-refs fills when there is none.
func (r *repo) resolveRef(ref string) string {
	if sha, ok := readRefFile(filepath.Join(r.commonDir, filepath.FromSlash(ref))); ok {
		return sha
	}
	for _, e := range r.readPackedRefs().refs {
		if e.ref == ref {
			return e.sha
		}
	}
	return ""
}

// tagAt picks the tag pointing at commit (lexicographically smallest
// when several do — deterministic under filesystem order).
func (st gitState) tagAt(commit string) string {
	if commit == "" {
		return ""
	}
	best := ""
	for _, t := range st.tags {
		if t.commit == commit && (best == "" || t.name < best) {
			best = t.name
		}
	}
	return best
}

// readRefFile reads a single loose ref file: one line, a 40/64-hex
// sha. Anything else (missing, multi-line, garbage) is not a ref.
func readRefFile(path string) (string, bool) {
	data, err := readCapped(path, headCap)
	if err != nil {
		return "", false
	}
	sha := firstLine(data)
	if !isCommitSHA(sha) {
		return "", false
	}
	return strings.ToLower(sha), true
}

// packedRef is one packed-refs entry; peeled carries the annotated
// tag's underlying commit sha when the file has a "^<sha>" peel line.
type packedRef struct {
	ref    string
	sha    string
	peeled string
}

// packedRefs is a parsed packed-refs file: the ref lines (for branch
// resolution) and the tag subset with peels (for tag resolution).
type packedRefs struct {
	refs []packedRef
}

// readPackedRefs parses commonDir/packed-refs once per readState/
// resolveRef call. Tolerated shapes: the canonical
//
//	<sha> <ref>
//	^<peeled-sha>            (peel of the PREVIOUS ref line)
//
//	plus the explicit "refs/tags/T^{}" spelling some tooling writes;
//
// corrupt lines are skipped, never fatal.
func (r *repo) readPackedRefs() packedRefs {
	var out packedRefs
	data, err := readCapped(filepath.Join(r.commonDir, "packed-refs"), packedRefsCap)
	if err != nil {
		return out
	}
	var last *packedRef
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if peeled, ok := strings.CutPrefix(line, "^"); ok {
			if isCommitSHA(peeled) && last != nil {
				last.peeled = strings.ToLower(peeled)
			}
			continue
		}
		sha, ref, ok := strings.Cut(line, " ")
		sha, ref = strings.TrimSpace(sha), strings.TrimSpace(ref)
		if !ok || !isCommitSHA(sha) || !validRefName(strings.TrimSuffix(strings.TrimPrefix(ref, "refs/"), "^{}")) {
			last = nil
			continue
		}
		out.refs = append(out.refs, packedRef{ref: ref, sha: strings.ToLower(sha)})
		last = &out.refs[len(out.refs)-1]
	}
	return out
}

// CaptureFromDir reads the version-control context directly from the
// .git at or above dir (the fallback source — the checkout case where
// no CI vars exist). Branch comes from HEAD ("ref: refs/heads/x"),
// the commit from the ref's loose file or packed-refs (or HEAD itself
// on a detached checkout), and the tag from refs/tags/* plus
// packed-refs: a tag counts only when it resolves to the commit HEAD
// names. The ONLY error is ErrNoRepo — corrupt state yields empty
// fields, because reading a quirky repo must never break a caller.
func CaptureFromDir(dir string) (Context, error) {
	r, err := openRepo(dir)
	if err != nil {
		return Context{}, err
	}
	st := r.readStateWithTags()
	tag := st.tagAt(st.commit)
	return Context{
		Branch: st.branch, BranchSource: sourceOf(st.branch),
		Tag: tag, TagSource: sourceOf(tag),
		Commit: st.commit, CommitSource: sourceOf(st.commit),
	}, nil
}

// sourceOf labels a non-empty value with SourceGit (absent stays "").
func sourceOf(v string) string {
	if v == "" {
		return ""
	}
	return SourceGit
}

// readTags collects every resolvable tag: loose refs/tags/** first
// (they win per name — git's precedence), packed-refs filling the
// names that have no loose file. Wired into readState via
// withTags; called lazily so branch-only reads skip the walk.
func (r *repo) readTags() []tagEntry {
	byName := map[string]tagEntry{}
	// Loose: walk refs/tags recursively (names may contain slashes —
	// "refs/tags/v1/2" is the tag "v1/2").
	root := filepath.Join(r.commonDir, "refs", "tags")
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, werr error) error {
		if werr != nil || d == nil || !d.Type().IsRegular() {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		name := filepath.ToSlash(rel)
		if !validRefName(name) {
			return nil
		}
		if sha, ok := readRefFile(p); ok {
			byName[name] = tagEntry{name: name, commit: sha}
		}
		return nil
	})
	// Packed: a peel line (^sha) makes the entry an annotated tag
	// whose commit is the PEELED sha; without one the ref's own sha is
	// the commit (lightweight). Explicit "refs/tags/T^{}" lines carry
	// the peeled sha directly.
	for _, e := range r.readPackedRefs().refs {
		name, ok := strings.CutPrefix(e.ref, "refs/tags/")
		if !ok {
			continue
		}
		if bare, isPeeled := strings.CutSuffix(name, "^{}"); isPeeled {
			// Explicit peel spelling: the entry IS the tag's commit — it
			// overrides the base line for the same name whatever the order
			// (matching needs the peeled sha; the base line only has the
			// tag object's).
			byName[bare] = tagEntry{name: bare, commit: e.sha}
			continue
		}
		if _, exists := byName[name]; exists {
			continue // loose wins
		}
		commit := e.sha
		if e.peeled != "" {
			commit = e.peeled
		}
		byName[name] = tagEntry{name: name, commit: commit}
	}
	tags := make([]tagEntry, 0, len(byName))
	for _, t := range byName {
		tags = append(tags, t)
	}
	return tags
}

// readStateWithTags is readState including the tag table (tag
// resolution needs it; plain HEAD reads do not).
func (r *repo) readStateWithTags() gitState {
	st := r.readState()
	st.tags = r.readTags()
	return st
}

// isCommitSHA accepts the two object-id shapes a repository can use:
// 40 hex chars (SHA-1) or 64 (SHA-256), case-insensitive.
func isCommitSHA(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isHexDigit(s[i]) {
			return false
		}
	}
	return true
}

// isHexDigit: [0-9a-fA-F].
func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// validRefName guards the ref components read from disk: non-empty,
// no "." or ".." components, no leading "-", no control chars or
// ":", "~", "^", " ", or a trailing ".lock" — the git check-ref-format
// rules that matter for names assembled from filesystem paths.
func validRefName(name string) bool {
	if name == "" || strings.HasPrefix(name, "-") || strings.HasSuffix(name, ".lock") ||
		strings.HasSuffix(name, "/") || strings.HasPrefix(name, "/") {
		return false
	}
	if strings.Contains(name, "//") || strings.Contains(name, "..") || strings.Contains(name, "@{") {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c < 0x20 || c == 0x7f || c == ' ' || c == '~' || c == '^' || c == ':' || c == '?' ||
			c == '*' || c == '[' || c == '\\' {
			return false
		}
	}
	return true
}

// firstLine trims a small file's body to its first line (ref files and
// HEAD are one line; trailing newline/space dropped).
func firstLine(data []byte) string {
	s := string(data)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// readCapped reads at most cap bytes of a file (whole-file reads of
// bounded metadata; the caps are rails, not spec). Non-regular files
// are rejected BEFORE the open (review 3.5a): opening a FIFO for
// reading blocks until a writer appears, so a hostile or quirky tree
// with a FIFO at .git/HEAD or packed-refs would hang the capture
// forever. os.Stat follows symlinks — the check asks about what open
// would actually read.
func readCapped(path string, cap int64) ([]byte, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	f, err := os.Open(path) //nolint:gosec // paths are assembled from the caller's own .git tree, not user input
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, cap))
}

// ValidRefName is validRefName exported (openspec add-project-git-link
// design §3: the repo package's ValidBranchName is the ref-name grammar the
// reader already applies, exported, at most 255 bytes).
func ValidRefName(name string) bool {
	return validRefName(name)
}
