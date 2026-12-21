package repo_test

// repo_test.go — the address law's pins (openspec add-project-git-link,
// design §3, P2): every refusal R1 to R13 (R4b included) carries its
// message — and R2's guidance — EXACTLY as the design spells it; the
// probe's cells (github.com:443 + gitlab, github.com. + gitlab, the bare
// "?", the quote in the host) refuse too; the accepted forms normalize to
// the stored law (the owner's shape, a port, a nested path, folded
// scheme and host, an untouched path case); the value grammars and the
// six built-in templates pin their shapes. Pure package: nothing here
// dials anywhere (P12's server leg is the server's).

import (
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/repo"
)

func TestParseRepoAddressRefusals(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		provider string
		wantMsg  string
		// wantGuidance pins R2's guidance line (empty elsewhere).
		wantGuidance string
	}{
		// R1 — the pair.
		{"half pair: address only", "https://git.example.com/team/tool", "", `Set the repository address and the provider together; to remove both, use DELETE.`, ""},
		{"half pair: provider only", "", "gitlab", `Set the repository address and the provider together; to remove both, use DELETE.`, ""},
		{"both empty", "", "", `Set the repository address and the provider together; to remove both, use DELETE.`, ""},
		// R2 — no scheme, or unparsable.
		{"bare host form", "git.example.com/team/tool", "gitlab", `The repository address must be a full web address starting with http:// or https://.`, `Paste the address the repository opens at in a browser, not the git remote.`},
		{"rootless path", "/team/tool", "gitlab", `The repository address must be a full web address starting with http:// or https://.`, `Paste the address the repository opens at in a browser, not the git remote.`},
		{"the git remote form", "git@git.example.com:team/tool.git", "gitlab", `The repository address must be a full web address starting with http:// or https://.`, `Paste the address the repository opens at in a browser, not the git remote.`},
		{"unparsable", "%", "gitlab", `The repository address must be a full web address starting with http:// or https://.`, `Paste the address the repository opens at in a browser, not the git remote.`},
		{"protocol relative", "//git.example.com/team/tool", "gitlab", `The repository address must be a full web address starting with http:// or https://.`, `Paste the address the repository opens at in a browser, not the git remote.`},
		// R3 — the scheme allowlist.
		{"javascript scheme", "javascript:alert(1)", "gitlab", `The repository address must use http or https; the scheme "javascript" is not allowed.`, ""},
		{"data scheme", "data:text/html,<b>x</b>", "gitlab", `The repository address must use http or https; the scheme "data" is not allowed.`, ""},
		{"ftp scheme", "ftp://git.example.com/team/tool", "gitlab", `The repository address must use http or https; the scheme "ftp" is not allowed.`, ""},
		{"ssh scheme", "ssh://git@git.example.com/team/tool.git", "gitlab", `The repository address must use http or https; the scheme "ssh" is not allowed.`, ""},
		{"file scheme", "file:///team/tool", "gitlab", `The repository address must use http or https; the scheme "file" is not allowed.`, ""},
		{"vbscript scheme", "vbscript:msgbox(1)", "gitlab", `The repository address must use http or https; the scheme "vbscript" is not allowed.`, ""},
		// R4 — no host.
		{"no host", "https:///team/tool", "gitlab", `The repository address names no host.`, ""},
		// R4b — the host-name grammar.
		{"quote in host", `https://host"/o/r`, "gitlab", `The repository address's host carries a character a host name cannot have; an international name is pasted in its ASCII (punycode) form.`, ""},
		{"script in host", `https://host"><script>/o/r`, "gitlab", `The repository address's host carries a character a host name cannot have; an international name is pasted in its ASCII (punycode) form.`, ""},
		{"unicode host", "https://münchen.example.com/team/tool", "gitlab", `The repository address's host carries a character a host name cannot have; an international name is pasted in its ASCII (punycode) form.`, ""},
		// R5 — a user name or a password.
		{"user and password", "https://user:pw@git.example.com/team/tool", "gitlab", `The repository address must not carry a user name or a password; remove the "user:password@" part.`, ""},
		{"bare user", "https://git@git.example.com/team/tool", "gitlab", `The repository address must not carry a user name or a password; remove the "user:password@" part.`, ""},
		// R6 — a query.
		{"query", "https://git.example.com/team/tool?ref=main", "gitlab", `The repository address must not carry a query string; remove everything from "?" on.`, ""},
		{"the bare ?", "https://git.example.com/o/r?", "gitlab", `The repository address must not carry a query string; remove everything from "?" on.`, ""},
		// R7 — a fragment.
		{"fragment", "https://git.example.com/team/tool#readme", "gitlab", `The repository address must not carry a "#" fragment.`, ""},
		// R8 — no repository path.
		{"host alone", "https://gitlab.com", "gitlab", `The repository address names no repository: it needs the path after the host, like https://gitlab.com/group/project.`, ""},
		{"bare slash", "https://gitlab.com/", "gitlab", `The repository address names no repository: it needs the path after the host, like https://gitlab.com/group/project.`, ""},
		{"the .git whole path", "https://gitlab.com/.git", "gitlab", `The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`, ""},
		// R9 — the path segments.
		{"empty segment", "https://git.example.com/team//tool", "gitlab", `The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`, ""},
		{"dot segment", "https://git.example.com/./tool", "gitlab", `The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`, ""},
		{"dotdot segment", "https://git.example.com/a/../tool", "gitlab", `The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`, ""},
		{"encoded space in path", "https://git.example.com/a%20b/tool", "gitlab", `The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`, ""},
		{"encoded control in path", "https://git.example.com/a%00b/tool", "gitlab", `The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`, ""},
		{"backslash in path", `https://git.example.com/a\b`, "gitlab", `The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.`, ""},
		// R10 — a control character or whitespace inside.
		{"space inside host", "https://host /o/r", "gitlab", `The repository address contains whitespace or a control character.`, ""},
		{"newline inside", "https://git.example.com\n/o/r", "gitlab", `The repository address contains whitespace or a control character.`, ""},
		{"control inside", "https://git.example.com/o\r/r", "gitlab", `The repository address contains whitespace or a control character.`, ""},
		// R11 — length.
		{"too long", "https://git.example.com/o/" + strings.Repeat("x", 2048), "gitlab", `The repository address is longer than 2048 characters.`, ""},
		// R12 — the provider.
		{"foreign provider", "https://git.example.com/team/tool", "sourcehut", `The provider must be "gitlab" or "github".`, ""},
		{"provider with padding", "https://git.example.com/team/tool", " github", `The provider must be "gitlab" or "github".`, ""},
		// R13 — the two known hosts.
		{"github.com as gitlab", "https://github.com/o/r", "gitlab", `The host "github.com" is GitHub's; the provider must be "github".`, ""},
		{"gitlab.com as github", "https://gitlab.com/g/r", "github", `The host "gitlab.com" is GitLab's; the provider must be "gitlab".`, ""},
		// R13's probe cells: the port and one trailing dot drop from the
		// host NAME before the judgment.
		{"github.com:443 as gitlab", "https://github.com:443/o/r", "gitlab", `The host "github.com" is GitHub's; the provider must be "github".`, ""},
		{"github.com. as gitlab", "https://github.com./o/r", "gitlab", `The host "github.com" is GitHub's; the provider must be "github".`, ""},
		{"folded GitHub.com as gitlab", "https://GitHub.COM/o/r", "gitlab", `The host "github.com" is GitHub's; the provider must be "github".`, ""},
		// The address refusal precedes the provider's: an unparsable
		// address with a foreign provider answers R2, not R12.
		{"address before provider", "ssh://host/x", "sourcehut", `The repository address must use http or https; the scheme "ssh" is not allowed.`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref, refusal := repo.ParseRepoAddress(tt.raw, tt.provider)
			if refusal == nil {
				t.Fatalf("ParseRepoAddress(%q, %q) stored %+v, want a refusal", tt.raw, tt.provider, ref)
			}
			if refusal.Code != "bad-repo" {
				t.Errorf("code = %q, want bad-repo", refusal.Code)
			}
			if refusal.Message != tt.wantMsg {
				t.Errorf("message = %q, want %q", refusal.Message, tt.wantMsg)
			}
			if refusal.Guidance != tt.wantGuidance {
				t.Errorf("guidance = %q, want %q", refusal.Guidance, tt.wantGuidance)
			}
		})
	}
}

func TestParseRepoAddressAccepts(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		provider string
		wantURL  string
	}{
		{
			// The owner's shape: the host folds, the trailing "/" and the
			// trailing ".git" drop.
			"owner shape", "https://Git.Example.com/team/tool.git/", "gitlab",
			"https://git.example.com/team/tool",
		},
		{
			"a port stays", "https://Git.Example.com:8443/team/tool", "gitlab",
			"https://git.example.com:8443/team/tool",
		},
		{
			"a nested path", "https://git.example.com/group/sub/team/tool", "gitlab",
			"https://git.example.com/group/sub/team/tool",
		},
		{
			// The scheme and the host fold; the PATH's case stays.
			"folded scheme and host", "HTTPS://GIT.EXAMPLE.COM/TEAM/Tool", "gitlab",
			"https://git.example.com/TEAM/Tool",
		},
		{
			"surrounding whitespace trimmed", "  https://git.example.com/team/tool\n", "gitlab",
			"https://git.example.com/team/tool",
		},
		{
			"a dot-underscore name is a host name", "https://my_host.example.com/team/tool", "gitlab",
			"https://my_host.example.com/team/tool",
		},
		{
			"a bracketed IP literal", "https://[::1]:8443/team/tool", "gitlab",
			"https://[::1]:8443/team/tool",
		},
		{
			"known hosts take their own provider", "https://gitlab.com/group/project", "gitlab",
			"https://gitlab.com/group/project",
		},
		{
			"github.com as github", "https://github.com/o/r", "github",
			"https://github.com/o/r",
		},
		{
			// A quote in the PATH is stored percent-encoded, never raw.
			"quote in path percent-encoded", `https://git.example.com/team/to"ol`, "gitlab",
			"https://git.example.com/team/to%22ol",
		},
		{
			// The trailing ".git" drops once; a repo literally named
			// "x.git.git" keeps one.
			"one .git drops", "https://git.example.com/team/tool.git", "gitlab",
			"https://git.example.com/team/tool",
		},
		{
			// Exactly the 2048 characters pass (R11 is "longer than").
			"2048 characters pass", "https://git.example.com/o/" + strings.Repeat("x", 2022), "gitlab",
			"https://git.example.com/o/" + strings.Repeat("x", 2022),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref, refusal := repo.ParseRepoAddress(tt.raw, tt.provider)
			if refusal != nil {
				t.Fatalf("ParseRepoAddress(%q, %q) refused: %s", tt.raw, tt.provider, refusal.Message)
			}
			if ref.URL != tt.wantURL {
				t.Errorf("stored URL = %q, want %q", ref.URL, tt.wantURL)
			}
			if ref.Provider != tt.provider {
				t.Errorf("stored provider = %q, want %q", ref.Provider, tt.provider)
			}
		})
	}
}

func TestParseRepoAddressLengthBoundary(t *testing.T) {
	// R11's boundary: 2048 passes, 2049 refuses (the trimmed length; the
	// same address with surrounding whitespace still passes at 2048).
	at2048 := "https://git.example.com/o/" + strings.Repeat("x", 2022)
	if _, refusal := repo.ParseRepoAddress(at2048, "gitlab"); refusal != nil {
		t.Fatalf("2048 characters refused: %s", refusal.Message)
	}
	if _, refusal := repo.ParseRepoAddress("   "+at2048+"  ", "gitlab"); refusal != nil {
		t.Fatalf("2048 characters with padding refused: %s", refusal.Message)
	}
	if _, refusal := repo.ParseRepoAddress(at2048+"x", "gitlab"); refusal == nil {
		t.Fatal("2049 characters accepted, want R11")
	}
}

func TestValidProvider(t *testing.T) {
	for _, ok := range []string{"gitlab", "github"} {
		if !repo.ValidProvider(ok) {
			t.Errorf("ValidProvider(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"", "gitlab ", "GitLab", "sourcehut", "bitbucket"} {
		if repo.ValidProvider(bad) {
			t.Errorf("ValidProvider(%q) = true, want false", bad)
		}
	}
}

func TestValidCommitSHA(t *testing.T) {
	for _, ok := range []string{"1234567", strings.Repeat("a", 40), strings.Repeat("f", 64), "ABCDEF0", "d34db33fc0ffee"} {
		if !repo.ValidCommitSHA(ok) {
			t.Errorf("ValidCommitSHA(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"", "123456", strings.Repeat("a", 65), "123456g", "with space", "12 4567"} {
		if repo.ValidCommitSHA(bad) {
			t.Errorf("ValidCommitSHA(%q) = true, want false", bad)
		}
	}
}

func TestValidBranchName(t *testing.T) {
	for _, ok := range []string{"main", "feature/one", "release-1.2", strings.Repeat("a", 255), "v1.0"} {
		if !repo.ValidBranchName(ok) {
			t.Errorf("ValidBranchName(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"", "..", "a..b", "-dash", "name.lock", "ends/", "/leads", "do\\uble", "has space", "ti~lde", "ca^ret", "co:lon", "que?stion", "sta*r", "brack[et", "at@{brace", strings.Repeat("a", 256)} {
		if repo.ValidBranchName(bad) {
			t.Errorf("ValidBranchName(%q) = true, want false", bad)
		}
	}
}

func TestValidMergeRequestID(t *testing.T) {
	for _, ok := range []string{"1", "12", "123456789012", "0123"} {
		if !repo.ValidMergeRequestID(ok) {
			t.Errorf("ValidMergeRequestID(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"", "0", "000", "000000000000", "12a", "１２", strings.Repeat("1", 13), "-1", " 1"} {
		if repo.ValidMergeRequestID(bad) {
			t.Errorf("ValidMergeRequestID(%q) = true, want false", bad)
		}
	}
}

func TestTemplates(t *testing.T) {
	gitlab := repo.Templates("gitlab")
	if len(gitlab) != 3 {
		t.Fatalf("gitlab templates = %d, want 3", len(gitlab))
	}
	wantGitlab := map[string][2]string{
		"commit":        {"Commit", "{base}/-/commit/{repo.commit}"},
		"branch":        {"Branch", "{base}/-/tree/{repo.branch}"},
		"merge_request": {"Merge request", "{base}/-/merge_requests/{repo.merge_request}"},
	}
	for _, tp := range gitlab {
		want, ok := wantGitlab[tp.Name]
		if !ok {
			t.Fatalf("unexpected gitlab template %q", tp.Name)
		}
		if tp.Label != want[0] || tp.Template != want[1] {
			t.Errorf("gitlab %s = (%q, %q), want (%q, %q)", tp.Name, tp.Label, tp.Template, want[0], want[1])
		}
	}
	github := repo.Templates("github")
	if len(github) != 3 {
		t.Fatalf("github templates = %d, want 3", len(github))
	}
	wantGithub := map[string][2]string{
		"commit":        {"Commit", "{base}/commit/{repo.commit}"},
		"branch":        {"Branch", "{base}/tree/{repo.branch}"},
		"merge_request": {"Pull request", "{base}/pull/{repo.merge_request}"},
	}
	for _, tp := range github {
		want, ok := wantGithub[tp.Name]
		if !ok {
			t.Fatalf("unexpected github template %q", tp.Name)
		}
		if tp.Label != want[0] || tp.Template != want[1] {
			t.Errorf("github %s = (%q, %q), want (%q, %q)", tp.Name, tp.Label, tp.Template, want[0], want[1])
		}
	}
	if got := repo.Templates("sourcehut"); got != nil {
		t.Errorf("unknown provider answered %v, want none", got)
	}
}
