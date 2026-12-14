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

func TestValidateCapabilityStringCanonicalOnly(t *testing.T) {
	// The registry's canonical grammar forms are the ONLY accepted
	// spellings (alpha law: the pre-grammar 1.0.0 bare names were
	// dropped — no compat shims, no version window).
	for _, canonical := range []string{
		CapResultsFormat, CapDefectsTemplate, CapAnalyticsCollector,
		CapResultsTransform, CapRequestsGate, CapEventsObserve,
		CapTriageDetector, CapTriageRules,
	} {
		got, err := ValidateCapabilityString(canonical)
		if err != nil || got != canonical {
			t.Errorf("ValidateCapabilityString(%q) = (%q, %v), want (%q, nil)", canonical, got, err, canonical)
		}
	}
	// EVERY bare 1.0.0 name is refused like any other unknown name.
	for _, bare := range []string{
		"transform", "import-format", "issue-template",
		"request-event", "events", "analytics-provider",
	} {
		if _, err := ValidateCapabilityString(bare); err == nil {
			t.Errorf("bare 1.0.0 name %q must be refused (alpha: no compat aliases)", bare)
		}
	}
	// Unknown grammar-shaped and garbage names.
	for _, bad := range []string{"provider:future.thing", "hook:results", "total-garbage", ""} {
		if _, err := ValidateCapabilityString(bad); err == nil {
			t.Errorf("%q must be refused", bad)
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

func TestManifestBareNamesRefused(t *testing.T) {
	// Alpha law: a manifest declaring a bare 1.0.0 name is REFUSED at
	// load (no alias resolution, no version window). Every bare name.
	for _, bare := range []string{
		"transform", "import-format", "issue-template",
		"request-event", "events", "analytics-provider",
	} {
		dir := t.TempDir()
		manifest := "id: testorama.bare\nname: Bare\nversion: 1.0.0\napi: \">=1.0.0 <2.0.0\"\nentrypoint: ./x\ncapabilities: [" + bare + "]\n"
		if err := writeManifestDir(dir, manifest); err != nil {
			t.Fatal(err)
		}
		_, err := LoadManifest(dir)
		if err == nil {
			t.Errorf("manifest with bare 1.0.0 capability %q must be refused", bare)
			continue
		}
		if !strings.Contains(err.Error(), bare) {
			t.Errorf("refusal should name the capability: %v", err)
		}
	}
}

func TestManifestCanonicalCapabilitiesLoad(t *testing.T) {
	dir := t.TempDir()
	manifest := `
id: testorama.mixed
name: Mixed
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./x
capabilities: [hook:results.transform, provider:analytics.collector, observer:events]
`
	if err := writeManifestDir(dir, manifest); err != nil {
		t.Fatal(err)
	}
	m, err := LoadManifest(dir)
	if err != nil {
		t.Fatalf("canonical capabilities must load: %v", err)
	}
	want := []string{CapResultsTransform, CapAnalyticsCollector, CapEventsObserve}
	if len(m.Capabilities) != len(want) {
		t.Fatalf("capabilities wrong: %v", m.Capabilities)
	}
	for i, w := range want {
		if m.Capabilities[i] != w {
			t.Fatalf("capabilities wrong: %v (want %v)", m.Capabilities, want)
		}
	}
	if !m.HasCapability(CapResultsTransform) {
		t.Fatal("HasCapability must accept the canonical spelling")
	}
	// The dropped bare name must NOT match (canonical-only lookups).
	if m.HasCapability("transform") {
		t.Fatal("HasCapability(transform) must be false: bare names are gone")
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
