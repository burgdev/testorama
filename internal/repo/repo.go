// Package repo — the repository address law (openspec add-project-git-link,
// design §3). A pure package: no I/O, no HTTP client — the server refuses a
// malformed address BY NAME and the web routes through the same helpers;
// nothing here ever dials the repository host.
package repo

import (
	"fmt"
	"net/url"
	"strings"
	"unicode"

	"github.com/burgdev/testorama/internal/vcs"
)

// Refusal is one named form the law refuses: the handler answers it as a
// `400` with code "bad-repo" (R0's "bad-repo-body" is the handler's own
// body-shape refusal, not this package's) and the message — and guidance
// where design §3 lists one — verbatim. Nothing is written on any refusal.
type Refusal struct {
	Code     string
	Message  string
	Guidance string
}

// Error makes a Refusal usable as an error.
func (r *Refusal) Error() string {
	if r.Guidance != "" {
		return r.Message + " " + r.Guidance
	}
	return r.Message
}

func badRepo(msg, guidance string) *Refusal {
	return &Refusal{Code: "bad-repo", Message: msg, Guidance: guidance}
}

// RepoRef is THE PAIR as stored on the project row: the normalized web
// address and its provider.
type RepoRef struct {
	URL      string
	Provider string
}

// maxAddressLen is R11's bound: 2048 characters.
const maxAddressLen = 2048

// ParseRepoAddress trims surrounding whitespace from the address, judges
// the pair and the raw string (R1, R11, R10 — before the parse), parses
// with net/url (R2 to R9, R8 and R9 on the path AFTER the two drops, by
// its decoded segments), then R12 and R13 (design §3's order; R0, the
// body's object shape, is the handler's). The stored form is the parsed
// URL re-serialized (url.URL.String) with scheme and host folded to lower
// case, one trailing "/" dropped from the path and then one trailing
// ".git"; a port stays; a quote or an angle bracket in the path is stored
// percent-encoded (RawPath cleared: the engine's own escaping), and in the
// HOST none is admitted (R4b — Go's String writes a quote back byte for
// byte). provider matches exactly; the address is trimmed.
func ParseRepoAddress(raw, provider string) (RepoRef, *Refusal) {
	raw = strings.TrimSpace(raw)

	// R1 — the pair: half a pair, or both empty. The handler has judged
	// R0 (an object with at least one key) before this.
	if raw == "" || provider == "" {
		return RepoRef{}, badRepo(
			`Set the repository address and the provider together; to remove both, use DELETE.`,
			"")
	}
	// R11 — length, in characters, on the trimmed address.
	if utf8Len(raw) > maxAddressLen {
		return RepoRef{}, badRepo(
			`The repository address is longer than 2048 characters.`,
			"")
	}
	// R10 — a control character anywhere, or whitespace inside the
	// address (the ends are trimmed; anything remaining is inside).
	for _, r := range raw {
		if r < 0x20 || r == 0x7f || unicode.IsSpace(r) {
			return RepoRef{}, badRepo(
				`The repository address contains whitespace or a control character.`,
				"")
		}
	}

	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		// R2 — unparsable, or no scheme (the bare host/path forms, the
		// remote form git@host:team/tool.git).
		return RepoRef{}, badRepo(
			`The repository address must be a full web address starting with http:// or https://.`,
			`Paste the address the repository opens at in a browser, not the git remote.`)
	}
	// R3 — the scheme allowlist.
	if u.Scheme != "http" && u.Scheme != "https" {
		return RepoRef{}, badRepo(
			fmt.Sprintf(`The repository address must use http or https; the scheme %q is not allowed.`, u.Scheme),
			"")
	}
	// R4 — no host.
	if u.Host == "" {
		return RepoRef{}, badRepo(
			`The repository address names no host.`,
			"")
	}
	// R4b — the host-name grammar: letters, digits, '-', '.', '_'; a
	// bracketed IP literal; a numeric port.
	if refusal := checkHostGrammar(u); refusal != nil {
		return RepoRef{}, refusal
	}
	// R5 — a user name or a password.
	if u.User != nil {
		return RepoRef{}, badRepo(
			`The repository address must not carry a user name or a password; remove the "user:password@" part.`,
			"")
	}
	// R6 — a query, the bare "?" too (ForceQuery).
	if u.RawQuery != "" || u.ForceQuery {
		return RepoRef{}, badRepo(
			`The repository address must not carry a query string; remove everything from "?" on.`,
			"")
	}
	// R7 — a fragment.
	if u.Fragment != "" || u.RawFragment != "" {
		return RepoRef{}, badRepo(
			`The repository address must not carry a "#" fragment.`,
			"")
	}

	// The two drops, on the decoded path: one trailing "/", then one
	// trailing ".git".
	path := strings.TrimSuffix(u.Path, "/")
	path = strings.TrimSuffix(path, ".git")
	// R8 — no repository path (the host alone, or a bare "/").
	if path == "" {
		return RepoRef{}, badRepo(
			`The repository address names no repository: it needs the path after the host, like https://gitlab.com/group/project.`,
			"")
	}
	// R9 — the path by its decoded segments: each non-empty, not "."
	// or "..", and free of a backslash, a space or a control character
	// (a percent-encoded space or control decodes into one here).
	for _, seg := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if seg == "" || seg == "." || seg == ".." {
			return RepoRef{}, badRepo(
				`The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`,
				"")
		}
		for _, r := range seg {
			if r < 0x20 || r == 0x7f || r == '\\' || unicode.IsSpace(r) {
				return RepoRef{}, badRepo(
					`The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`,
					"")
			}
		}
	}

	// R12 — the provider, exactly one of the two.
	if provider != "gitlab" && provider != "github" {
		return RepoRef{}, badRepo(
			`The provider must be "gitlab" or "github".`,
			"")
	}
	// R13 — the two known hosts, judged on the host NAME (u.Hostname(),
	// the port and one trailing "." dropped, folded).
	host := knownHostName(u.Hostname())
	if host == "github.com" && provider != "github" {
		return RepoRef{}, badRepo(
			fmt.Sprintf(`The host %q is GitHub's; the provider must be "github".`, host),
			"")
	}
	if host == "gitlab.com" && provider != "gitlab" {
		return RepoRef{}, badRepo(
			fmt.Sprintf(`The host %q is GitLab's; the provider must be "gitlab".`, host),
			"")
	}

	// The stored form: re-serialized with the scheme and the host folded,
	// the dropped path, RawPath cleared so the engine's escaping
	// percent-encodes a quote or an angle bracket (never raw in a stored
	// attribute).
	stored := *u
	stored.Scheme = strings.ToLower(u.Scheme)
	stored.Host = strings.ToLower(u.Host)
	stored.Path = path
	stored.RawPath = ""
	return RepoRef{URL: stored.String(), Provider: provider}, nil
}

// checkHostGrammar is R4b: the host (with its port) admits only the
// host-name grammar — letters, digits, '-', '.', '_'; a bracketed IP
// literal; a numeric port.
func checkHostGrammar(u *url.URL) *Refusal {
	const msg = `The repository address's host carries a character a host name cannot have; an international name is pasted in its ASCII (punycode) form.`
	if port := u.Port(); port != "" {
		for i := 0; i < len(port); i++ {
			if port[i] < '0' || port[i] > '9' {
				return badRepo(msg, "")
			}
		}
	}
	host := u.Hostname()
	if strings.HasPrefix(u.Host, "[") {
		// A bracketed IP literal: Go's parse has validated the bracket
		// balance; the admitted characters are the literal's own.
		for _, r := range host {
			if r != ':' && r != '.' && r != '%' &&
				(r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
				return badRepo(msg, "")
			}
		}
		return nil
	}
	for _, r := range host {
		if r != '-' && r != '.' && r != '_' &&
			(r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return badRepo(msg, "")
		}
	}
	return nil
}

// knownHostName folds the host name and drops one trailing dot, as
// links.ParseIssueURL reads it and R13 judges it.
func knownHostName(hostname string) string {
	name := strings.ToLower(hostname)
	return strings.TrimSuffix(name, ".")
}

// ValidProvider reports whether p is one of the two providers, exactly.
func ValidProvider(p string) bool {
	return p == "gitlab" || p == "github"
}

// ValidCommitSHA is the value grammar for a commit: 7 to 64 hex digits.
func ValidCommitSHA(sha string) bool {
	if len(sha) < 7 || len(sha) > 64 {
		return false
	}
	for i := 0; i < len(sha); i++ {
		c := sha[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

// ValidBranchName is the ref-name grammar internal/vcs applies to names
// read from disk (vcs.ValidRefName, exported for this reader), at most
// 255 bytes.
func ValidBranchName(name string) bool {
	return len(name) <= 255 && vcs.ValidRefName(name)
}

// ValidMergeRequestID is the id grammar: 1 to 12 ASCII digits, not all
// zeros (a unicode digit never mints).
func ValidMergeRequestID(id string) bool {
	if len(id) < 1 || len(id) > 12 {
		return false
	}
	anyNonZero := false
	for i := 0; i < len(id); i++ {
		c := id[i]
		if c < '0' || c > '9' {
			return false
		}
		if c != '0' {
			anyNonZero = true
		}
	}
	return anyNonZero
}

// Template is one built-in template of design §5.1: its link name, the
// reader-facing label, and the template body in the links.yaml grammar
// over {base} (the stored address, the literal prefix) and the repo
// context.
type Template struct {
	Name     string
	Label    string
	Template string
}

// Templates answers the provider's three built-in templates of design
// §5.1 (commit, branch, merge_request; on GitHub the merge-request link
// is a pull request). An unknown provider answers none.
func Templates(provider string) []Template {
	switch provider {
	case "gitlab":
		return []Template{
			{Name: "commit", Label: "Commit", Template: "{base}/-/commit/{repo.commit}"},
			{Name: "branch", Label: "Branch", Template: "{base}/-/tree/{repo.branch}"},
			{Name: "merge_request", Label: "Merge request", Template: "{base}/-/merge_requests/{repo.merge_request}"},
		}
	case "github":
		return []Template{
			{Name: "commit", Label: "Commit", Template: "{base}/commit/{repo.commit}"},
			{Name: "branch", Label: "Branch", Template: "{base}/tree/{repo.branch}"},
			{Name: "merge_request", Label: "Pull request", Template: "{base}/pull/{repo.merge_request}"},
		}
	default:
		return nil
	}
}

// utf8Len counts characters (runes), R11's unit.
func utf8Len(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
