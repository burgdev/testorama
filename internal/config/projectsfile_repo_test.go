package config

// projectsfile_repo_test.go — PIN P1 (add-projects-config-repo-key design
// §8): the `repo` key of projects.yaml at the LOAD. The refusal table
// walks L10a (not a mapping, or a non-scalar url / provider), L10b (an
// unknown key, a key written twice — the dir's strict words) and L10c
// (every family the address law refuses, once each, with the law's own
// message and guidance VERBATIM — except R1, the half pair, which since
// fix-micro-2026-12-24-owner-defaults answers the FILE's own tail: the
// two keys named, the file never removes a link, no route wording in
// the file's mouth), each pinning the WHOLE refusal: the prefix, the
// FAULTING KEY's line (repo for R1, url for R2..R11,
// provider for R12 and R13, the unknown or twice-written key's for
// L10b), the ordinal and the entry's id. The accepted table pins the
// design §2 example (the first declaration's pair normalized, the
// second's absence) and the null rule. The NAMED MUTANTS:
//
//   - M1a the parser bypassed → a refused address loads (every L10c
//     cell reds) or the pair rides raw (the normalized cell reds)
//   - M1b the half pair accepted → the R1 cells red
//   - M1c an unknown key inside the mapping accepted → the L10b cells red
//   - M1d the line or the id dropped → every whole-refusal equality reds
//   - M1e the message rewritten → the law cells red (the expectation is
//     the parser's own answer, never a copy); the R1 tail leaking the
//     parser's route wording (a "use DELETE" in the file's mouth) reds
//     the R1 cells and the guard (P2 of the same micro)

import (
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/repo"
)

// repoEntryPrefix is the entry every P1 cell hangs its `repo` key on:
// the id and the name first (the key walk has met the id by the time it
// reads `repo`), so the refusal names `projects[1] (id "checkout")` and
// the `repo` key sits on line 4.
const repoEntryPrefix = "projects:\n  - id: checkout\n    name: Checkout\n"

// repoHalfPairTail is the FILE's own tail for R1 (P2 of
// fix-micro-2026-12-24-owner-defaults), pinned whole: the two keys
// named, the truth that the file never removes a link — and never the
// route's "use DELETE" wording in the file's mouth (the API route keeps
// the law's one wording for the route).
const repoHalfPairTail = "set `url` and `provider` together; the file never removes a link (to remove one: the project's General settings or the API)"

// repoRefusal builds the WHOLE expected refusal for an entry cell.
func repoRefusal(line int, what string) string {
	return fmt.Sprintf("config: projects.yaml: line %d: projects[1] (id %q): %s", line, "checkout", what)
}

// TestLoadProjectsFileRepoRefusals is P1's refusal table.
func TestLoadProjectsFileRepoRefusals(t *testing.T) {
	t.Parallel()
	const shape = `repo must be a mapping whose "url" and "provider" are single values`
	cases := []struct {
		name string
		raw  string
		want string
		// law: the cell's pair for the parser and the FAULTING KEY's
		// line (repo for R1, url for R2..R11, provider for R12/R13);
		// the expected refusal is "… : repo: " + the parser's own
		// answer for R2..R13 — the law's words, never a copy the
		// loader could drift from. R1 (the half pair) is the file's
		// own tail: a want string, the file's words pinned (P2).
		line          int
		url, provider string
	}{
		// L10a — not a mapping, or a non-scalar url / provider: the
		// `repo` key's line, the loader's own words.
		{name: "repo a scalar", raw: repoEntryPrefix + "    repo: github.com/org/checkout\n", want: repoRefusal(4, shape)},
		{name: "repo an empty string", raw: repoEntryPrefix + "    repo: \"\"\n", want: repoRefusal(4, shape)},
		{name: "repo a sequence", raw: repoEntryPrefix + "    repo: [a, b]\n", want: repoRefusal(4, shape)},
		{name: "repo url a sequence", raw: repoEntryPrefix + "    repo:\n      url: [a, b]\n      provider: gitlab\n", want: repoRefusal(4, shape)},
		{name: "repo provider a mapping", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: {a: b}\n", want: repoRefusal(4, shape)},

		// L10b — an unknown key, a key written twice: that key's line,
		// the dir's strict words.
		{name: "repo unknown key", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: gitlab\n      extra: 1\n",
			want: repoRefusal(7, `unknown key "extra" (url, provider)`)},
		{name: "repo url twice", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: gitlab\n      url: https://git.example.com/team/other\n",
			want: repoRefusal(7, `key "url" is written twice (first at line 5)`)},
		{name: "repo provider twice", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: gitlab\n      provider: github\n",
			want: repoRefusal(7, `key "provider" is written twice (first at line 6)`)},
		// L14 — the entry's own key walk: `repo` written twice in one entry.
		{name: "repo twice in one entry", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: gitlab\n    repo:\n      url: https://git.example.com/team/other\n      provider: gitlab\n",
			want: repoRefusal(7, `key "repo" is written twice (first at line 4)`)},

		// L10c — R1, the half pair (one key absent, null or empty; both
		// empty; the empty mapping): the `repo` key's line, the FILE's
		// own tail (fix-micro-2026-12-24-owner-defaults: the two keys
		// named, the file never removes a link — never the route's
		// wording in the file's mouth).
		{name: "half pair url alone", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n", want: repoRefusal(4, "repo: "+repoHalfPairTail)},
		{name: "half pair provider alone", raw: repoEntryPrefix + "    repo:\n      provider: gitlab\n", want: repoRefusal(4, "repo: "+repoHalfPairTail)},
		{name: "empty mapping", raw: repoEntryPrefix + "    repo: {}\n", want: repoRefusal(4, "repo: "+repoHalfPairTail)},
		{name: "both empty", raw: repoEntryPrefix + "    repo: {url: \"\", provider: \"\"}\n", want: repoRefusal(4, "repo: "+repoHalfPairTail)},
		{name: "null url", raw: repoEntryPrefix + "    repo:\n      url: null\n      provider: gitlab\n", want: repoRefusal(4, "repo: "+repoHalfPairTail)},
		{name: "null provider tilde", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: ~\n", want: repoRefusal(4, "repo: "+repoHalfPairTail)},
		{name: "whitespace url", raw: repoEntryPrefix + "    repo:\n      url: \"   \"\n      provider: gitlab\n", want: repoRefusal(4, "repo: "+repoHalfPairTail)},

		// L10c — R2 to R11, the address: the `url` key's line (line 5).
		{name: "the git remote", raw: repoEntryPrefix + "    repo:\n      url: git@host:team/tool.git\n      provider: gitlab\n", line: 5, url: "git@host:team/tool.git", provider: "gitlab"},
		{name: "javascript scheme", raw: repoEntryPrefix + "    repo:\n      url: javascript:alert(1)\n      provider: gitlab\n", line: 5, url: "javascript:alert(1)", provider: "gitlab"},
		{name: "a password", raw: repoEntryPrefix + "    repo:\n      url: https://user:pw@host/o/r\n      provider: gitlab\n", line: 5, url: "https://user:pw@host/o/r", provider: "gitlab"}, //nolint:gosec // G101: the credentialed input the R5 refusal must name — a fixture, not a credential (fix-lint-gosec, R-LG-9)
		{name: "a bare question mark", raw: repoEntryPrefix + "    repo:\n      url: https://host/o/r?\n      provider: gitlab\n", line: 5, url: "https://host/o/r?", provider: "gitlab"},
		{name: "a fragment", raw: repoEntryPrefix + "    repo:\n      url: https://host/o/r#readme\n      provider: gitlab\n", line: 5, url: "https://host/o/r#readme", provider: "gitlab"},
		{name: "no path", raw: repoEntryPrefix + "    repo:\n      url: https://gitlab.com\n      provider: gitlab\n", line: 5, url: "https://gitlab.com", provider: "gitlab"},
		{name: "a dotdot segment", raw: repoEntryPrefix + "    repo:\n      url: https://host/a/../r\n      provider: gitlab\n", line: 5, url: "https://host/a/../r", provider: "gitlab"},
		{name: "a space inside", raw: repoEntryPrefix + "    repo:\n      url: \"https://host /o/r\"\n      provider: gitlab\n", line: 5, url: "https://host /o/r", provider: "gitlab"},
		{name: "over 2048 characters", raw: repoEntryPrefix + "    repo:\n      url: https://host/o/" + strings.Repeat("x", 2048) + "\n      provider: gitlab\n", line: 5, url: "https://host/o/" + strings.Repeat("x", 2048), provider: "gitlab"},

		// L10c — R12 and R13, the provider: the `provider` key's line
		// (line 6). A refused provider judged exactly (never trimmed).
		{name: "provider gitea", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: gitea\n", line: 6, url: "https://git.example.com/team/checkout", provider: "gitea"},
		{name: "the known host with the other provider", raw: repoEntryPrefix + "    repo:\n      url: https://github.com/a/b\n      provider: gitlab\n", line: 6, url: "https://github.com/a/b", provider: "gitlab"},
		{name: "the provider not trimmed", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: \" gitlab\"\n", line: 6, url: "https://git.example.com/team/checkout", provider: " gitlab"},

		// The null rule: a QUOTED null is a string — R2 as an address
		// (the url's line), R12 as a provider (the provider's line).
		{name: "a quoted null url", raw: repoEntryPrefix + "    repo:\n      url: \"null\"\n      provider: gitlab\n", line: 5, url: "null", provider: "gitlab"},
		{name: "a quoted null provider", raw: repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: \"null\"\n", line: 6, url: "https://git.example.com/team/checkout", provider: "null"},

		// The parser's order: a refused address answers before a refused
		// provider — the url's line, the address's words.
		{name: "a refused address before a refused provider", raw: repoEntryPrefix + "    repo:\n      url: git@host:team/tool.git\n      provider: gitea\n", line: 5, url: "git@host:team/tool.git", provider: "gitea"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			want := tc.want
			if tc.line != 0 {
				// The law cell (line > 0, the faulting key's): the
				// expectation is the parser's own answer.
				_, refusal := repo.ParseRepoAddress(tc.url, tc.provider)
				if refusal == nil {
					t.Fatalf("the test's pair is not a refused one: %q / %q", tc.url, tc.provider)
				}
				want = fmt.Sprintf("config: projects.yaml: line %d: projects[1] (id %q): repo: %s", tc.line, "checkout", refusal.Error())
			}
			_, err := loadProjectsFile([]byte(tc.raw))
			if err == nil {
				t.Fatalf("loadProjectsFile accepted:\n%s\nwant %q", tc.raw, want)
			}
			if err.Error() != want {
				t.Fatalf("refusal\n  %q\nwant\n  %q", err.Error(), want)
			}
		})
	}
}

// TestLoadProjectsFileRepoRefusalLines pins the lines the law cells
// above compute through the parser's message and three shapes the table
// cannot carry: the reader-facing sentence of the git remote (the same
// sentence the form shows — one law, one wording, spelled out), the id
// NOT yet met by the key walk (`repo` written before `id`: the prefix
// omits it, the entry-level law of partialID), and the YAML-bomb walk
// over the mapping (an anchor or a merge key inside `repo` is L11, the
// file-level refusal by ITS line).
func TestLoadProjectsFileRepoRefusalLines(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			"the git remote's sentence, spelled out",
			repoEntryPrefix + "    repo:\n      url: git@host:team/tool.git\n      provider: gitlab\n",
			`config: projects.yaml: line 5: projects[1] (id "checkout"): repo: The repository address must be a full web address starting with http:// or https://. Paste the address the repository opens at in a browser, not the git remote.`,
		},
		{
			"the half pair's sentence, spelled out",
			repoEntryPrefix + "    repo:\n      provider: gitlab\n",
			"config: projects.yaml: line 4: projects[1] (id \"checkout\"): repo: " + repoHalfPairTail,
		},
		{
			"the provider's sentence, spelled out",
			repoEntryPrefix + "    repo:\n      url: https://git.example.com/team/checkout\n      provider: gitea\n",
			`config: projects.yaml: line 6: projects[1] (id "checkout"): repo: The provider must be "gitlab" or "github".`,
		},
		{
			// `repo` precedes `id`: the key walk has not met the id when
			// it judges the pair — the prefix omits it (the entry-level
			// law the unknown-key refusal keeps too). The line is the
			// FAULTING key's: `url` (line 4), not `repo` (line 3).
			"the id not yet met by the key walk",
			"projects:\n  - name: Checkout\n    repo:\n      url: git@host:team/tool.git\n      provider: gitlab\n    id: checkout\n",
			`config: projects.yaml: line 4: projects[1]: repo: The repository address must be a full web address starting with http:// or https://. Paste the address the repository opens at in a browser, not the git remote.`,
		},
		{
			"an anchor inside the mapping is L11",
			repoEntryPrefix + "    repo:\n      url: &u https://git.example.com/team/checkout\n      provider: gitlab\n",
			`config: projects.yaml: line 5: anchors, aliases and merge keys are not allowed in projects.yaml`,
		},
		{
			"a merge key inside the mapping is L11",
			repoEntryPrefix + "    repo:\n      <<: {url: https://git.example.com/team/checkout, provider: gitlab}\n",
			`config: projects.yaml: line 5: anchors, aliases and merge keys are not allowed in projects.yaml`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := loadProjectsFile([]byte(tc.raw))
			if err == nil {
				t.Fatalf("loadProjectsFile accepted:\n%s\nwant %q", tc.raw, tc.want)
			}
			if err.Error() != tc.want {
				t.Fatalf("refusal\n  %q\nwant\n  %q", err.Error(), tc.want)
			}
		})
	}
}

// TestLoadProjectsFileRepoHalfPairTail is P2's named leg
// (fix-micro-2026-12-24-owner-defaults): the file's own tail answers a
// half pair, whole, and the file's answer never carries the route's
// wording — no "DELETE" in the file's mouth (the API route keeps the
// law's one wording for the route, pinned untouched in internal/repo
// and internal/server).
func TestLoadProjectsFileRepoHalfPairTail(t *testing.T) {
	t.Parallel()
	_, err := loadProjectsFile([]byte(repoEntryPrefix + "    repo:\n      provider: gitlab\n"))
	if err == nil {
		t.Fatal("loadProjectsFile accepted a half pair")
	}
	want := repoRefusal(4, "repo: "+repoHalfPairTail)
	if err.Error() != want {
		t.Fatalf("refusal\n  %q\nwant\n  %q", err.Error(), want)
	}
	if strings.Contains(err.Error(), "DELETE") {
		t.Fatalf("the file's mouth carries the route's wording (a DELETE): %q", err.Error())
	}
}

// TestLoadProjectsFileRepoAccepted is P1's accepted half: the design §2
// example loads with the first declaration's pair NORMALIZED (exactly
// what the repository route would store — the parser's answer, never
// the raw text) and the second's absence; the null rule reads `repo:`
// null in every spelling as ABSENT (no claim); the pair rides the
// declaration through LoadDir. Red under M1a's second half (the pair
// carried raw).
func TestLoadProjectsFileRepoAccepted(t *testing.T) {
	t.Parallel()
	pair := func(url, provider string) *repo.RepoRef {
		t.Helper()
		ref, refusal := repo.ParseRepoAddress(url, provider)
		if refusal != nil {
			t.Fatalf("the fixture pair is refused: %v", refusal)
		}
		return &ref
	}
	type want struct {
		id, name, description, space string
		line                         int
		repo                         *repo.RepoRef
	}
	cases := []struct {
		name string
		raw  string
		want []want
	}{
		{
			// The design §2 example — the page's own block (D1 pins the
			// page; this pins the loader).
			"the design §2 example",
			"projects:\n" +
				"  - id: checkout\n" +
				"    name: Checkout\n" +
				"    description: The checkout flows\n" +
				"    space: payments\n" +
				"    repo:\n" +
				"      url: https://git.example.com/team/checkout\n" +
				"      provider: gitlab\n" +
				"  - id: platform-cli\n" +
				"    name: Platform CLI\n",
			[]want{
				{id: "checkout", name: "Checkout", description: "The checkout flows", space: "payments", line: 2,
					repo: pair("https://git.example.com/team/checkout", "gitlab")},
				{id: "platform-cli", name: "Platform CLI", line: 9, repo: nil},
			},
		},
		{
			// The owner's spelling normalizes exactly as the route
			// stores it (config's delta: "The repository pair loads
			// normalized"): the capital host, the trailing slash and the
			// .git suffix dropped; a padded address trimmed.
			"normalized as the route would store it",
			"projects:\n" +
				"  - id: by-owner\n" +
				"    name: By Owner\n" +
				"    repo:\n" +
				"      url: https://Git.Example.com/team/tool.git/\n" +
				"      provider: gitlab\n" +
				"  - id: padded\n" +
				"    name: Padded\n" +
				"    repo: {url: \"  https://git.example.com/team/padded  \", provider: github}\n" +
				"  - id: on-github\n" +
				"    name: On GitHub\n" +
				"    repo: {url: https://github.com/team/on-github, provider: github}\n",
			[]want{
				{id: "by-owner", name: "By Owner", line: 2, repo: pair("https://Git.Example.com/team/tool.git/", "gitlab")},
				{id: "padded", name: "Padded", line: 7, repo: pair("  https://git.example.com/team/padded  ", "github")},
				{id: "on-github", name: "On GitHub", line: 10, repo: pair("https://github.com/team/on-github", "github")},
			},
		},
		{
			// The null rule: `repo:` with an empty value, null, ~, Null
			// and NULL reads as NO VALUE — the key is absent, no claim.
			"the null spellings read as absent",
			"projects:\n" +
				"  - id: null-empty\n    name: Null Empty\n    repo:\n" +
				"  - id: null-lower\n    name: Null Lower\n    repo: null\n" +
				"  - id: null-tilde\n    name: Null Tilde\n    repo: ~\n" +
				"  - id: null-mixed\n    name: Null Mixed\n    repo: Null\n" +
				"  - id: null-caps\n    name: Null Caps\n    repo: NULL\n",
			[]want{
				{id: "null-empty", name: "Null Empty", line: 2},
				{id: "null-lower", name: "Null Lower", line: 5},
				{id: "null-tilde", name: "Null Tilde", line: 8},
				{id: "null-mixed", name: "Null Mixed", line: 11},
				{id: "null-caps", name: "Null Caps", line: 14},
			},
		},
		{
			// A pair in the other order and in flow style: the mapping's
			// key order is not meaning.
			"provider before url, flow style",
			"projects:\n" +
				"  - id: flow\n" +
				"    name: Flow\n" +
				"    repo: {provider: github, url: https://git.example.com/team/flow}\n",
			[]want{
				{id: "flow", name: "Flow", line: 2, repo: pair("https://git.example.com/team/flow", "github")},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := loadProjectsFile([]byte(tc.raw))
			if err != nil {
				t.Fatalf("loadProjectsFile refused an accepted form: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("declared %d entries, want %d: %+v", len(got), len(tc.want), got)
			}
			for i, w := range tc.want {
				g := got[i]
				if g.ID != w.id || g.Name != w.name || g.Description != w.description || g.Space != w.space || g.Line != w.line {
					t.Fatalf("entry %d = %+v, want %s/%s/%q/%q at line %d", i, g, w.id, w.name, w.description, w.space, w.line)
				}
				switch {
				case w.repo == nil && g.Repo != nil:
					t.Fatalf("entry %s carries a pair %+v, want none (no claim)", g.ID, g.Repo)
				case w.repo != nil && g.Repo == nil:
					t.Fatalf("entry %s carries no pair, want %+v (M1a: the pair dropped)", g.ID, w.repo)
				case w.repo != nil && *g.Repo != *w.repo:
					t.Fatalf("entry %s pair = %+v, want %+v (M1a: the pair carried raw)", g.ID, *g.Repo, *w.repo)
				}
			}
		})
	}
}

// TestLoadDirDeclaredRepo pins the LoadDir seam for the pair: the
// declaration's pair rides DirConfig.Declared exactly as the loader
// judged it, and a refused pair fails the LoadDir (the boot's law: the
// file is refused as an unknown key is).
func TestLoadDirDeclaredRepo(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{
		"projects.yaml": "projects:\n  - id: checkout\n    name: Checkout\n    repo: {url: https://Git.Example.com/team/checkout.git/, provider: gitlab}\n",
	})
	dc, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if len(dc.Declared) != 1 || dc.Declared[0].ID != "checkout" || dc.Declared[0].Line != 2 {
		t.Fatalf("Declared = %+v, want one checkout entry at line 2", dc.Declared)
	}
	if dc.Declared[0].Repo == nil || dc.Declared[0].Repo.URL != "https://git.example.com/team/checkout" || dc.Declared[0].Repo.Provider != "gitlab" {
		t.Fatalf("the declared pair = %+v, want the normalized checkout pair", dc.Declared[0].Repo)
	}
	_, err = LoadDir(writeTree(t, map[string]string{"projects.yaml": "projects:\n  - id: checkout\n    name: Checkout\n    repo: {url: git@host:team/tool.git, provider: gitlab}\n"}))
	if err == nil || !strings.Contains(err.Error(), `line 4: projects[1] (id "checkout"): repo: The repository address must be a full web address`) {
		t.Fatalf("a refused pair loaded through LoadDir: %v", err)
	}
}
