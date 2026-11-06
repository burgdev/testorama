package plugin

// resources_test.go — the capability grammar + resource registry
// (openspec: add-plugin-platform, tasks 1/14): canonicalization, alias
// windows, the dotted-namespaces rule (manifest id vs capability
// grammar), and registry-checked scopes.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonicalCapability(t *testing.T) {
	cases := []struct {
		in     string
		api    string
		want   string
		wantOK bool
	}{
		{CapResultsFormat, PluginAPI, CapResultsFormat, true},
		{CapResultsTransform, PluginAPI, CapResultsTransform, true},
		{CapTransform, PluginAPI, CapResultsTransform, true},
		{CapImportFormat, PluginAPI, CapResultsFormat, true},
		{CapIssueTemplate, PluginAPI, CapDefectsTemplate, true},
		{CapRequestEvent, PluginAPI, CapRequestsGate, true},
		{CapEvents, PluginAPI, CapEventsObserve, true},
		{CapAnalyticsBare, PluginAPI, CapAnalyticsCollector, true},
		// Aliases die at BareAliasRemovedIn.
		{CapTransform, "1.3.0", "", false},
		{CapImportFormat, "1.2.9", CapResultsFormat, true}, // last alias minor
		// Unknown grammar-shaped and garbage names.
		{"provider:future.thing", PluginAPI, "", false},
		{"hook:results", PluginAPI, "", false}, // qualifier-less: not in registry
		{"total-garbage", PluginAPI, "", false},
		{"", PluginAPI, "", false},
	}
	for _, tc := range cases {
		got, ok := CanonicalCapability(tc.in, tc.api)
		if ok != tc.wantOK || got != tc.want {
			t.Errorf("CanonicalCapability(%q, %s) = (%q, %v), want (%q, %v)", tc.in, tc.api, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestParseCapabilityGrammarShape(t *testing.T) {
	if _, _, _, err := parseCapabilityGrammar("provider:results.format"); err != nil {
		t.Fatalf("valid grammar rejected: %v", err)
	}
	for _, bad := range []string{"provider", "results.format", "wizard:results.format", "provider:", "provider:Results.Format", "provider:results.format.extra.deep"} {
		role, res, q, err := parseCapabilityGrammar(bad)
		// Deep qualifiers: the shape parser allows one qualifier only.
		if bad == "provider:results.format.extra.deep" && err == nil {
			t.Fatalf("multi-qualifier accepted: %v %v %v", role, res, q)
		}
		if bad != "provider:results.format.extra.deep" && err == nil {
			t.Fatalf("%q accepted, want refusal", bad)
		}
	}
	// The two dotted namespaces never confuse the parser: a manifest id
	// shape does not parse as a capability and vice versa.
	if _, _, _, err := parseCapabilityGrammar("testorama.hello"); err == nil {
		t.Fatal("manifest id parsed as a capability grammar form")
	}
	if !idPattern.MatchString("testorama.hello") {
		t.Fatal("id pattern broke")
	}
}

func TestManifestCapabilityNormalization(t *testing.T) {
	dir := t.TempDir()
	manifest := `
id: testorama.mixed
name: Mixed
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./x
capabilities: [transform, provider:analytics.collector, events]
`
	if err := writeManifestDir(dir, manifest); err != nil {
		t.Fatal(err)
	}
	m, err := LoadManifest(dir)
	if err != nil {
		t.Fatalf("mixed bare + grammar capabilities must load: %v", err)
	}
	want := []string{CapResultsTransform, CapAnalyticsCollector, CapEventsObserve}
	if len(m.Capabilities) != len(want) {
		t.Fatalf("normalized caps wrong: %v", m.Capabilities)
	}
	for i, w := range want {
		if m.Capabilities[i] != w {
			t.Fatalf("normalized caps wrong: %v (want %v)", m.Capabilities, want)
		}
	}
	if !m.HasCapability(CapTransform) || !m.HasCapability(CapResultsTransform) {
		t.Fatal("HasCapability must accept both spellings post-normalization")
	}
}

func TestManifestScopeRegistryCheck(t *testing.T) {
	good := []string{"results:read", "defects:write", "read:*", "*"}
	for _, s := range good {
		if err := ValidateScopeString(s); err != nil {
			t.Errorf("scope %q must pass: %v", s, err)
		}
	}
	bad := map[string]string{
		"analytics ":          "space-free",
		"infrastructure:read": "resource not in registry",
		"results:admin":       "action vocabulary",
		"results":             "missing action",
		"":                    "empty",
	}
	for s, why := range bad {
		err := ValidateScopeString(s)
		if err == nil {
			t.Errorf("scope %q must fail (%s)", s, why)
			continue
		}
		if strings.Contains(s, "infrastructure") && !strings.Contains(err.Error(), "registry") {
			t.Errorf("unknown-resource refusal should name the registry: %v", err)
		}
	}
}

func TestResourceRegistryCoversCapabilities(t *testing.T) {
	for _, c := range Capabilities() {
		if !knownResource(c.Resource) {
			t.Errorf("capability %s names resource %q which is not in the registry", c.Grammar(), c.Resource)
		}
		if c.Grammar() == "" {
			t.Fatal("empty grammar render")
		}
	}
	res := ResourceNames()
	if len(res) == 0 || res[0] != "results" {
		t.Fatalf("registry resources wrong: %v", res)
	}
}

func TestManifestFormatsDeclaration(t *testing.T) {
	dir := t.TempDir()
	base := `
id: testorama.fmt
name: Fmt
version: 1.0.0
api: %s
entrypoint: ./x
capabilities: [provider:results.format]
%s
`
	// api including 1.1.0 → formats required.
	if err := writeManifestDir(dir, fmt.Sprintf(base, `">=1.0.0 <2.0.0"`, "")); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(dir); err == nil {
		t.Fatal("formats: required when api includes 1.1.0")
	} else if !strings.Contains(err.Error(), "formats") {
		t.Fatalf("refusal should name formats: %v", err)
	}
	// A 1.0.0-only api range → no formats key needed (legacy path).
	if err := writeManifestDir(dir, fmt.Sprintf(base, `"=1.0.0"`, "")); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(dir); err != nil {
		t.Fatalf("1.0.0-only plugin must not need formats: %v", err)
	}
	// Declared formats must be shape-clean.
	if err := writeManifestDir(dir, fmt.Sprintf(base, `">=1.0.0 <2.0.0"`, "formats: [junit, \"bad id\"]")); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(dir); err == nil {
		t.Fatal("separator-carrying format id must fail")
	}
}

func writeManifestDir(dir, body string) error {
	return os.WriteFile(filepath.Join(dir, ManifestFile), []byte(body), 0o600)
}
