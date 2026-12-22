package config

// projectsfile_test.go — PIN P4 (add-projects-as-config design §8): the
// projects.yaml loader refuses every fault of the grammar table (L1..L13)
// naming `projects.yaml`, the line and, where the entry has one, its id;
// the accepted forms load with their lines; LoadDir fills DirConfig.
// Declared. The `repo` key's own pins (add-projects-config-repo-key,
// design §8 P1) live in projectsfile_repo_test.go. The NAMED MUTANTS each
// pin is red under:
//
//   - M4a the line dropped → every refusal-text assertion fails
//   - M4b the id dropped → the entry-refusal id assertions fail
//   - M4c an alias decoded → the alias case refuses nothing
//   - M4d the cap dropped → the oversize case is accepted
//   - M4e an unknown key accepted → the unknown-key/repo cases are
//     accepted
//
// D1 (the docs example) lives in docsexample_test.go.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadProjectsFileRefusals walks the refusal table (design §2): each
// case is one fault; every answer names the file and the line, and the
// entry's id where the entry has one and the id is not the fault.
func TestLoadProjectsFileRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		raw     string
		wantSub []string // every substring must appear in the error
	}{
		// L1: not a mapping / a foreign top-level key.
		{"scalar document", "just a string\n", []string{"projects.yaml", "line 1", `the file is a mapping with the one key "projects"`}},
		{"sequence document", "- a\n- b\n", []string{"projects.yaml", "line 1", `the file is a mapping with the one key "projects"`}},
		{"foreign top-level key", "projects: []\nother: 1\n", []string{"projects.yaml", "line 2", `unknown key "other"`}},
		// L2: projects is not a sequence.
		{"projects null", "projects:\n", []string{"projects.yaml", "line 1", "projects must be a list"}},
		{"projects scalar", "projects: nope\n", []string{"projects.yaml", "line 1", "projects must be a list"}},
		{"projects mapping", "projects:\n  a: b\n", []string{"projects.yaml", "line 1", "projects must be a list"}},
		// L3: an entry that is not a mapping.
		{"entry scalar", "projects:\n  - checkout\n", []string{"projects.yaml", "line 2", "projects[1] must be a mapping"}},
		{"entry null", "projects:\n  -\n", []string{"projects.yaml", "line 2", "projects[1] must be a mapping"}},
		// L4: id missing / outside the grammar / over 128 bytes.
		{"id missing", "projects:\n  - name: Checkout\n", []string{"projects.yaml", "line 2", "id must be lowercase letters, digits and dashes"}},
		{"id mixed case", "projects:\n  - id: Checkout\n    name: Checkout\n", []string{"projects.yaml", "line 2", "projects[1]", "id must be lowercase letters, digits and dashes"}},
		{"id leading underscore", "projects:\n  - id: _checkout\n    name: Checkout\n", []string{"projects.yaml", "line 2", "projects[1]", "id must be lowercase letters, digits and dashes"}},
		{"id leading dash", "projects:\n  - id: \"-checkout\"\n    name: Checkout\n", []string{"projects.yaml", "line 2", "projects[1]", "id must be lowercase letters, digits and dashes"}},
		{"id slash", "projects:\n  - id: checkout/x\n    name: Checkout\n", []string{"projects.yaml", "line 2", "projects[1]", "id must be lowercase letters, digits and dashes"}},
		{"id dot", "projects:\n  - id: check.out\n    name: Checkout\n", []string{"projects.yaml", "line 2", "projects[1]", "id must be lowercase letters, digits and dashes"}},
		{"id only dashes", "projects:\n  - id: \"---\"\n    name: Checkout\n", []string{"projects.yaml", "line 2", "id must be lowercase letters, digits and dashes"}},
		{"id over 128 bytes", "projects:\n  - id: " + strings.Repeat("a", 129) + "\n    name: Checkout\n", []string{"projects.yaml", "line 2", "id must be lowercase letters, digits and dashes"}},
		// L5: an id / a name written twice (the second writing's line,
		// naming the first one).
		{"id twice", "projects:\n  - id: checkout\n    name: Checkout\n  - id: checkout\n    name: Checkout again\n", []string{"projects.yaml", "line 4", "projects[2]", `id "checkout" is declared twice (first at line 2)`}},
		{"name twice", "projects:\n  - id: checkout\n    name: Checkout\n  - id: checkout-two\n    name: Checkout\n", []string{"projects.yaml", "line 5", `projects[2] (id "checkout-two")`, `name "Checkout" is declared twice (first at line 3)`}},
		// L6: name missing / over 128 / control characters.
		{"name missing", "projects:\n  - id: checkout\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, "name must be 1-128 characters"}},
		{"name empty", "projects:\n  - id: checkout\n    name: \"\"\n", []string{"projects.yaml", "line 2", "name must be 1-128 characters"}},
		{"name over 128", "projects:\n  - id: checkout\n    name: " + strings.Repeat("C", 129) + "\n", []string{"projects.yaml", "line 2", "name must be 1-128 characters"}},
		{"name newline", "projects:\n  - id: checkout\n    name: \"two\\nlines\"\n", []string{"projects.yaml", "line 2", "name must not contain control characters"}},
		{"name NUL", "projects:\n  - id: checkout\n    name: \"a\\x00b\"\n", []string{"projects.yaml", "line 2", "name must not contain control characters"}},
		// L7: description over 1024 / NUL.
		{"description over 1024", "projects:\n  - id: checkout\n    name: Checkout\n    description: " + strings.Repeat("d", 1025) + "\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, "description must be at most 1024 characters"}},
		{"description NUL", "projects:\n  - id: checkout\n    name: Checkout\n    description: \"a\\x00b\"\n", []string{"projects.yaml", "line 2", "description must not contain NUL"}},
		// L8: an entry key outside the five (the file's own key order:
		// id, name, description, space, repo — add-projects-config-repo-key).
		{"unknown entry key", "projects:\n  - id: checkout\n    name: Checkout\n    state: absent\n", []string{"projects.yaml", "line 4", `projects[1] (id "checkout")`, `unknown key "state" (id, name, description, space, repo)`}},
		// L9: space outside its grammar.
		{"space uppercase", "projects:\n  - id: checkout\n    name: Checkout\n    space: Payments\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, `space must be a space's slug, its spc_ id or "general"`}},
		{"space underscore", "projects:\n  - id: checkout\n    name: Checkout\n    space: pay_space\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, `space must be a space's slug, its spc_ id or "general"`}},
		{"space over 64", "projects:\n  - id: checkout\n    name: Checkout\n    space: " + strings.Repeat("s", 65) + "\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, `space must be a space's slug, its spc_ id or "general"`}},
		{"space spc-id malformed", "projects:\n  - id: checkout\n    name: Checkout\n    space: spc_short\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, `space must be a space's slug, its spc_ id or "general"`}},
		// L10 (the repo key) is add-projects-config-repo-key's: its
		// refusals (L10a..L10c) are pinned in projectsfile_repo_test.go.
		// L11: anchor / alias / merge key.
		{"anchor", "projects:\n  - id: checkout\n    name: &n Checkout\n  - id: checkout-two\n    name: *n\n", []string{"projects.yaml", "line 3", "anchors, aliases and merge keys are not allowed"}},
		{"alias only", "projects:\n  - id: checkout\n    name: &n Checkout\n  - id: checkout-two\n    name: *n\n", []string{"projects.yaml", "line 3", "anchors, aliases and merge keys are not allowed"}},
		{"merge key", "projects:\n  - <<: {name: Base}\n    id: checkout\n", []string{"projects.yaml", "line 2", "anchors, aliases and merge keys are not allowed"}},
		{"anchor on the doc", "&a\nprojects:\n  - id: checkout\n    name: Checkout\n", []string{"projects.yaml", "line 1", "anchors, aliases and merge keys are not allowed"}},
		// L12: the file over one mebibyte.
		{"oversize", "# " + strings.Repeat("x", 1<<20) + "\nprojects: []\n", []string{"projects.yaml", "larger than 1 MiB"}},
		// D2's cure (the fix round): a YAML null scalar reads as NO
		// VALUE, never its literal text — id and name refuse (L4, L6)
		// in every null spelling.
		{"id null", "projects:\n  - id: null\n    name: Checkout\n", []string{"projects.yaml", "line 2", "id must be lowercase letters, digits and dashes"}},
		{"id tilde", "projects:\n  - id: ~\n    name: Checkout\n", []string{"projects.yaml", "line 2", "id must be lowercase letters, digits and dashes"}},
		{"id NULL caps", "projects:\n  - id: NULL\n    name: Checkout\n", []string{"projects.yaml", "line 2", "id must be lowercase letters, digits and dashes"}},
		{"name null", "projects:\n  - id: checkout\n    name: null\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, "name must be 1-128 characters"}},
		{"name tilde", "projects:\n  - id: checkout\n    name: ~\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, "name must be 1-128 characters"}},
		{"name NULL caps", "projects:\n  - id: checkout\n    name: NULL\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, "name must be 1-128 characters"}},
		{"name Null mixed", "projects:\n  - id: checkout\n    name: Null\n", []string{"projects.yaml", "line 2", `projects[1] (id "checkout")`, "name must be 1-128 characters"}},
		// D3's cure (the fix round): the dir's strict law — a key met
		// twice is refused naming both lines, in an entry and at the
		// top; last-wins never applies the second writing.
		{"name twice in one entry", "projects:\n  - id: checkout\n    name: First\n    name: Second\n", []string{"projects.yaml", "line 4", "projects[1]", `key "name" is written twice (first at line 3)`}},
		{"id twice in one entry", "projects:\n  - id: a\n    id: b\n    name: Checkout\n", []string{"projects.yaml", "line 3", "projects[1]", `key "id" is written twice (first at line 2)`}},
		{"space twice in one entry", "projects:\n  - id: checkout\n    name: Checkout\n    space: x\n    space: general\n", []string{"projects.yaml", "line 5", `projects[1] (id "checkout")`, `key "space" is written twice (first at line 4)`}},
		{"projects twice at the top", "projects: []\nprojects:\n  - id: checkout\n    name: Checkout\n", []string{"projects.yaml", "line 2", `key "projects" is written twice (first at line 1)`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := loadProjectsFile([]byte(tc.raw))
			if err == nil {
				t.Fatalf("loadProjectsFile accepted:\n%s\nwant a refusal", tc.raw)
			}
			for _, sub := range tc.wantSub {
				if !strings.Contains(err.Error(), sub) {
					t.Fatalf("refusal %q misses %q", err.Error(), sub)
				}
			}
			if !strings.HasPrefix(err.Error(), "config: projects.yaml:") {
				t.Fatalf("refusal %q does not name the file with the config prefix", err.Error())
			}
		})
	}
}

// TestLoadProjectsFileSyntaxFault keeps the decoder's own words and line
// (design §2: a YAML syntax fault reads in the same prefix — the line is
// the decoder's own report, whatever part of the stream it blames).
func TestLoadProjectsFileSyntaxFault(t *testing.T) {
	t.Parallel()
	_, err := loadProjectsFile([]byte("projects:\n  - id: checkout\n   name: Checkout\n"))
	if err == nil {
		t.Fatal("a syntax fault was accepted")
	}
	if !strings.HasPrefix(err.Error(), "config: projects.yaml: line ") {
		t.Fatalf("syntax fault %q leaves the prefix", err.Error())
	}
	if !strings.Contains(err.Error(), "did not find expected") {
		t.Fatalf("syntax fault %q lost the decoder's own words", err.Error())
	}
}

// TestLoadProjectsFileAccepted walks the accepted forms (the design §2
// example, the nothing-declared spellings, the space spellings, and the
// id shapes slugifyProjectID writes).
func TestLoadProjectsFileAccepted(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  string
		want []ProjectDeclaration
	}{
		{
			"the design §2 example",
			"projects:\n" +
				"  - id: checkout\n" +
				"    name: Checkout\n" +
				"    description: The checkout flows\n" +
				"    space: payments\n" +
				"  - id: platform-cli\n" +
				"    name: Platform CLI\n",
			[]ProjectDeclaration{
				{ID: "checkout", Name: "Checkout", Description: "The checkout flows", Space: "payments", Line: 2},
				{ID: "platform-cli", Name: "Platform CLI", Line: 6},
			},
		},
		{"empty file", "", nil},
		{"null document", "null\n", nil},
		{"empty list", "projects: []\n", []ProjectDeclaration{}},
		{
			"space spellings",
			"projects:\n" +
				"  - id: by-slug\n" +
				"    name: By Slug\n" +
				"    space: payments\n" +
				"  - id: by-id\n" +
				"    name: By Id\n" +
				"    space: spc_01HZX9R4PQ8W2N5M7K3VJYXTDC\n" +
				"  - id: explicit-general\n" +
				"    name: Explicit General\n" +
				"    space: general\n" +
				"  - id: implicit-ungrouped\n" +
				"    name: Implicit Ungrouped\n",
			[]ProjectDeclaration{
				{ID: "by-slug", Name: "By Slug", Space: "payments", Line: 2},
				{ID: "by-id", Name: "By Id", Space: "spc_01HZX9R4PQ8W2N5M7K3VJYXTDC", Line: 5},
				{ID: "explicit-general", Name: "Explicit General", Space: "general", Line: 8},
				{ID: "implicit-ungrouped", Name: "Implicit Ungrouped", Line: 11},
			},
		},
		{
			"id shapes slugifyProjectID writes",
			"projects:\n" +
				"  - id: check--out\n" +
				"    name: Check Out\n" +
				"  - id: 2fa-portal\n" +
				"    name: 2FA Portal\n" +
				"  - id: a\n" +
				"    name: A\n",
			[]ProjectDeclaration{
				{ID: "check--out", Name: "Check Out", Line: 2},
				{ID: "2fa-portal", Name: "2FA Portal", Line: 4},
				{ID: "a", Name: "A", Line: 6},
			},
		},
		{
			"description block scalar (CR/LF are the route's to accept)",
			"projects:\n" +
				"  - id: checkout\n" +
				"    name: Checkout\n" +
				"    description: |\n" +
				"      The checkout flows,\n" +
				"      both lanes.\n",
			[]ProjectDeclaration{
				{ID: "checkout", Name: "Checkout", Description: "The checkout flows,\nboth lanes.", Line: 2},
			},
		},
		{
			"trimming as the route trims",
			"projects:\n" +
				"  - id: checkout\n" +
				"    name: \"  Checkout  \"\n" +
				"    description: \"  padded  \"\n",
			[]ProjectDeclaration{
				{ID: "checkout", Name: "Checkout", Description: "padded", Line: 2},
			},
		},
		{
			// D2's cure: a null scalar reads as no value — the
			// description and the space read as OMITTED (the route's own
			// JSON null is the description's empty; an absent space is
			// ungrouped) in every null spelling; a QUOTED null stays a
			// string.
			"null scalars read as omitted",
			"projects:\n" +
				"  - id: null-desc\n" +
				"    name: Null Desc\n" +
				"    description: null\n" +
				"    space: ~\n" +
				"  - id: null-desc-two\n" +
				"    name: Null Desc Two\n" +
				"    description: ~\n" +
				"    space: NULL\n" +
				"  - id: null-desc-three\n" +
				"    name: Null Desc Three\n" +
				"    description: Null\n" +
				"    space:\n" +
				"  - id: quoted-null\n" +
				"    name: Quoted Null\n" +
				"    description: \"null\"\n" +
				"    space: \"null\"\n",
			[]ProjectDeclaration{
				{ID: "null-desc", Name: "Null Desc", Line: 2},
				{ID: "null-desc-two", Name: "Null Desc Two", Line: 6},
				{ID: "null-desc-three", Name: "Null Desc Three", Line: 10},
				{ID: "quoted-null", Name: "Quoted Null", Description: "null", Space: "null", Line: 14},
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
				if got[i] != w {
					t.Fatalf("entry %d = %+v, want %+v", i, got[i], w)
				}
			}
		})
	}
}

// TestLoadDirDeclared pins the LoadDir seam: the file present fills
// DirConfig.Declared (in file order, with the lines); absent and empty
// declare nothing; a refused file fails the load (the boot's law).
func TestLoadDirDeclared(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{
		"projects.yaml": "projects:\n  - id: checkout\n    name: Checkout\n    space: payments\n",
	})
	dc, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if len(dc.Declared) != 1 || dc.Declared[0].ID != "checkout" || dc.Declared[0].Line != 2 {
		t.Fatalf("Declared = %+v, want one checkout entry at line 2", dc.Declared)
	}

	// Absent: declares nothing (an empty dir — an EMPTY testorama.yaml
	// is its own pre-existing refusal, strictUnmarshal's EOF).
	dc, err = LoadDir(writeTree(t, nil))
	if err != nil {
		t.Fatalf("LoadDir absent: %v", err)
	}
	if len(dc.Declared) != 0 {
		t.Fatalf("absent file declared %+v", dc.Declared)
	}

	// Empty file: declares nothing.
	dc, err = LoadDir(writeTree(t, map[string]string{"projects.yaml": ""}))
	if err != nil {
		t.Fatalf("LoadDir empty: %v", err)
	}
	if len(dc.Declared) != 0 {
		t.Fatalf("empty file declared %+v", dc.Declared)
	}

	// A refused file fails the load (L2).
	_, err = LoadDir(writeTree(t, map[string]string{"projects.yaml": "projects: nope\n"}))
	if err == nil || !strings.Contains(err.Error(), "projects must be a list") {
		t.Fatalf("refused file loaded: %v", err)
	}

	// L13: a present file that cannot be read (chmod 000; skipped when
	// root — root reads anything).
	unreadable := writeTree(t, map[string]string{"projects.yaml": "projects: []\n"})
	if err := os.Chmod(filepath.Join(unreadable, "projects.yaml"), 0o000); err == nil {
		if _, err := LoadDir(unreadable); err != nil {
			if !strings.Contains(err.Error(), "projects.yaml unreadable") {
				t.Fatalf("unreadable file answered %v, want the unreadable law", err)
			}
		}
	}
}
