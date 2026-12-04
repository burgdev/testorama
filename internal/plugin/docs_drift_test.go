package plugin

// docs_drift_test.go — the generated-docs drift gate (openspec:
// add-plugin-platform, task 6): the committed artifacts
// (schemas/plugin-protocol.v1.json + docs-site/docs/reference/plugins.md)
// must match plugin.ProtocolDocument() exactly. A stale artifact fails
// the lane gate; regenerate with `go generate ./internal/plugin`.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// renderMarkdownMirror mirrors gendocs' markdown renderer. The generator
// cannot be imported from here (it is a main package), so the renderer
// logic lives twice BY TEST LAW: this test asserts the ARTIFACTS match
// the source document, and gendocs embeds the same renderer — when the
// markdown shape changes, gendocs and this mirror change together (the
// drift test catches a mirror that forgot).
func TestProtocolDocsNotDrifted(t *testing.T) {
	if testing.Short() {
		t.Skip("docs drift: full mode only")
	}
	doc := ProtocolDocument()

	schemaPath := filepath.Join("..", "..", "schemas", "plugin-protocol.v1.json")
	raw, err := os.ReadFile(schemaPath) //nolint:gosec // G304: the test's own committed artifact: the generated schema under the repository root, a constant relative path (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("generated schema missing (%s): %v — run `go generate ./internal/plugin` and commit the artifacts", schemaPath, err)
	}
	var committed DocDocument
	if err := json.Unmarshal(raw, &committed); err != nil {
		t.Fatalf("schemas/plugin-protocol.v1.json is not valid JSON: %v", err)
	}
	// Compare via canonical marshal (whitespace-insensitive).
	want, _ := json.Marshal(doc)
	got, _ := json.Marshal(committed)
	if string(want) != string(got) {
		t.Errorf("schemas/plugin-protocol.v1.json is stale: regenerate with `go generate ./internal/plugin`")
	}

	mdPath := filepath.Join("..", "..", "docs-site", "docs", "reference", "plugins.md")
	mdRaw, err := os.ReadFile(mdPath) //nolint:gosec // G304: the test's own committed artifact: the generated reference page under the repository root, a constant relative path (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("generated reference missing (%s): %v — run `go generate ./internal/plugin` and commit the artifacts", mdPath, err)
	}
	md := string(mdRaw)
	// Spot-anchors (full-text equality would duplicate the renderer):
	// every method, every capability grammar name and the API version
	// must appear in the committed markdown.
	for _, m := range doc.Methods {
		if !strings.Contains(md, "`"+m.Name+"`") {
			t.Errorf("docs-site/docs/reference/plugins.md is stale: method %q missing — regenerate with `go generate ./internal/plugin`", m.Name)
		}
	}
	for _, c := range doc.Capabilities {
		if !strings.Contains(md, "`"+c.Grammar()+"`") {
			t.Errorf("docs-site/docs/reference/plugins.md is stale: capability %q missing — regenerate", c.Grammar())
		}
	}
	if !strings.Contains(md, "**"+doc.API+"**") {
		t.Errorf("docs-site/docs/reference/plugins.md is stale: current API %s missing — regenerate", doc.API)
	}
	// Alpha law: the bare 1.0.0 aliases are gone — their names must NOT
	// appear anywhere in the committed reference (canonical forms only).
	// Only the four unambiguous spellings are asserted: "transform" and
	// "events" collide with legitimate registry tokens (the resource
	// `events`, `transforms[]` manifest keys) and cannot be grepped
	// safely in rendered markdown.
	for _, bare := range []string{"analytics-provider", "import-format", "issue-template", "request-event"} {
		if strings.Contains(md, "`"+bare+"`") {
			t.Errorf("docs-site/docs/reference/plugins.md still mentions bare 1.0.0 name %q — regenerate", bare)
		}
	}
}

func TestProtocolDocSanity(t *testing.T) {
	doc := ProtocolDocument()
	if doc.API != PluginAPI {
		t.Fatalf("doc API %q != PluginAPI %q", doc.API, PluginAPI)
	}
	if len(doc.Methods) < 10 {
		t.Fatalf("suspiciously few documented methods: %d", len(doc.Methods))
	}
	seen := map[string]bool{}
	for _, m := range doc.Methods {
		if seen[m.Name] {
			t.Errorf("method %q documented twice", m.Name)
		}
		seen[m.Name] = true
	}
	for _, c := range doc.Capabilities {
		for _, m := range c.Methods {
			if !seen[m] {
				t.Errorf("capability %s gates method %q which is not documented", c.Grammar(), m)
			}
		}
	}
}
