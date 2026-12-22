package config

// docsexample_test.go — PIN D1 (add-projects-as-config design §8/§9;
// add-projects-config-repo-key task 1.2): the Configuration page's
// `projects.yaml` example is extracted from the docs page and loaded
// through the loader. The example and the loader cannot drift: a grammar
// change without the page update reds here, and a page edit the loader
// would refuse reds too — the repository pair included: the first
// declaration's pair is the page's, the second declares none, and the
// entries sit where the page spells them.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDocsExampleLoads pins the docs example (design §9): the FIRST
// ```yaml block of the "Projects as configuration" section of the
// self-hosting Configuration page must be exactly what the loader
// accepts — two declarations, the first carrying its description, its
// space and its repository (the pair of add-projects-config-repo-key
// design §2), the second an empty description, no space and no pair;
// the second entry sits seven lines under the first, where the page
// spells it (the repo block's three lines included).
func TestDocsExampleLoads(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs-site", "docs", "self-hosting", "configuration.md"))
	if err != nil {
		t.Fatalf("read the configuration page: %v", err)
	}
	page := string(raw)
	start := strings.Index(page, "## Projects as configuration")
	if start < 0 {
		t.Fatal("the Configuration page carries no `## Projects as configuration` section")
	}
	section := page[start:]
	if end := strings.Index(section[1:], "\n## "); end >= 0 {
		section = section[:end+1]
	}
	open := strings.Index(section, "```yaml")
	if open < 0 {
		t.Fatal("the section carries no ```yaml example block")
	}
	section = section[open+len("```yaml"):]
	close := strings.Index(section, "```")
	if close < 0 {
		t.Fatal("the example block is not closed")
	}
	example := section[:close]

	decls, err := loadProjectsFile([]byte(example))
	if err != nil {
		t.Fatalf("the page's example does not load: %v\n---\n%s", err, example)
	}
	if len(decls) != 2 {
		t.Fatalf("the example declares %d entries, want 2: %+v", len(decls), decls)
	}
	first, second := decls[0], decls[1]
	if first.ID != "checkout" || first.Name != "Checkout" || first.Description != "The checkout flows" || first.Space != "payments" {
		t.Fatalf("the example's first declaration = %+v, want checkout/Checkout/The checkout flows/payments", first)
	}
	if second.ID != "platform-cli" || second.Name != "Platform CLI" || second.Description != "" || second.Space != "" {
		t.Fatalf("the example's second declaration = %+v, want platform-cli/Platform CLI/ungrouped", second)
	}
	// The repository pair (add-projects-config-repo-key design §7): the
	// first declaration carries the page's pair exactly; the second
	// declares none.
	if first.Repo == nil || first.Repo.URL != "https://git.example.com/team/checkout" || first.Repo.Provider != "gitlab" {
		t.Fatalf("the example's first declaration carries repo %+v, want https://git.example.com/team/checkout on gitlab", first.Repo)
	}
	if second.Repo != nil {
		t.Fatalf("the example's second declaration carries repo %+v, want none", second.Repo)
	}
	if first.Line <= 1 || second.Line != first.Line+7 {
		t.Fatalf("the example's lines = %d, %d: the entries must sit where the page spells them (the repo block's three lines included)", first.Line, second.Line)
	}
}
