package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goodManifest = `
id: testorama.good
name: Good plugin
description: exercised by tests
version: 1.2.3
api: ">=1.0.0 <2.0.0"
entrypoint: ./good
capabilities: [hook:results.transform, provider:results.format]
formats: [good.fmt]
transforms:
  - hook: transform_results
    fail: fail-closed
scopes: ["defects:write"]
`

func writeManifest(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestManifestLoadValid pins the happy path and resolved accessors.
func TestManifestLoadValid(t *testing.T) {
	m, err := LoadManifest(writeManifest(t, goodManifest))
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if m.ID != "testorama.good" || m.Version != "1.2.3" || m.API != ">=1.0.0 <2.0.0" {
		t.Fatalf("manifest mis-parsed: %+v", m)
	}
	if !m.HasCapability(CapResultsTransform) || !m.HasCapability(CapResultsFormat) || m.HasCapability(CapEventsObserve) {
		t.Fatalf("capabilities: %+v", m.Capabilities)
	}
	if m.DefaultFailPolicy() != FailClosed {
		t.Fatalf("default fail policy = %q, want fail-closed", m.DefaultFailPolicy())
	}
	if got := m.EntrypointPath(); got != filepath.Join(m.Dir(), "good") {
		t.Fatalf("entrypoint path = %q", got)
	}
}

// TestManifestUnknownKeyIsLoud: unknown keys are load failures naming the
// file (spec 09 discipline), never silent drops.
func TestManifestUnknownKeyIsLoud(t *testing.T) {
	dir := writeManifest(t, goodManifest+"\nnot_a_key: true\n")
	_, err := LoadManifest(dir)
	if err == nil || !strings.Contains(err.Error(), ManifestFile) {
		t.Fatalf("unknown key must name the manifest file, got: %v", err)
	}
}

// TestManifestInvalid table-drives every field refusal.
func TestManifestInvalid(t *testing.T) {
	cases := map[string]string{
		"bad id":        strings.Replace(goodManifest, "testorama.good", "Bad_ID!", 1),
		"missing id":    strings.Replace(goodManifest, "id: testorama.good\n", "", 1),
		"bad version":   strings.Replace(goodManifest, "version: 1.2.3", "version: one", 1),
		"missing api":   strings.Replace(goodManifest, `api: ">=1.0.0 <2.0.0"`, "", 1),
		"bad api":       strings.Replace(goodManifest, `api: ">=1.0.0 <2.0.0"`, `api: "later"`, 1),
		"abs entry":     strings.Replace(goodManifest, "entrypoint: ./good", "entrypoint: /bin/good", 1),
		"traversal":     strings.Replace(goodManifest, "entrypoint: ./good", "entrypoint: ../good", 1),
		"missing entry": strings.Replace(goodManifest, "entrypoint: ./good", "", 1),
		"unknown cap":   strings.Replace(goodManifest, "capabilities: [hook:results.transform, provider:results.format]", "capabilities: [telepathy]", 1),
		"dup cap":       strings.Replace(goodManifest, "capabilities: [hook:results.transform, provider:results.format]", "capabilities: [hook:results.transform, hook:results.transform]", 1),
		"bad hook":      strings.Replace(goodManifest, "hook: transform_results", "hook: transform_vibes", 1),
		"bad fail":      strings.Replace(goodManifest, "fail: fail-closed", "fail: fail-sideways", 1),
		"bad scope":     strings.Replace(goodManifest, `scopes: ["defects:write"]`, `scopes: ["two words"]`, 1),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadManifest(writeManifest(t, body)); err == nil {
				t.Fatalf("invalid manifest accepted")
			}
		})
	}
}
