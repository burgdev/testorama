package reports_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/reports"
)

// P1 (openspec update-vendored-allure-report): VendoredVersion equals the
// web app's @allurereport/web-components version (web/package.json, which
// this pin reads — the rule: the vendored report is the release that ships
// that version), and VENDORED.md, the recorded fetch contract and the
// shell's allureVersion name the same string. Mutant M1: VendoredVersion
// bumped, the golden fixture left behind — two strings disagree.
func TestVendoredVersionIsTheAppsComponentsVersion(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", "web", "package.json")) //nolint:gosec // G304: the test's own repository: web/package.json read by its constant path (the pin's subject)
	if err != nil {
		t.Fatalf("web/package.json: %v", err)
	}
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatal(err)
	}
	components := pkg.Dependencies["@allurereport/web-components"]
	if components == "" {
		t.Fatal("web/package.json does not depend on @allurereport/web-components")
	}
	if components != reports.VendoredVersion {
		t.Errorf("VendoredVersion = %q, the app's @allurereport/web-components = %q — a re-vendor moves the two together", reports.VendoredVersion, components)
	}

	// The three echoes.
	md, err := os.ReadFile(filepath.Join("..", "reports", "vendor", "awesome", "VENDORED.md")) //nolint:gosec // G304: the test's own repository: VENDORED.md read by its constant path
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), reports.VendoredVersion) {
		t.Errorf("VENDORED.md does not name the vendored version %s", reports.VendoredVersion)
	}
	golden, err := os.ReadFile(filepath.Join("..", "reports", "testdata", "golden-fetch-paths.json")) //nolint:gosec // G304: the test's own repository: the golden fetch contract read by its constant path
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		VendoredVersion string `json:"vendored_version"`
	}
	if err := json.Unmarshal(golden, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.VendoredVersion != reports.VendoredVersion {
		t.Errorf("golden-fetch-paths.json's vendored_version = %q, VendoredVersion = %q", fixture.VendoredVersion, reports.VendoredVersion)
	}
	page := string(reports.ShellHTML(reports.ShellOptions{ReportName: "pin", ReportUUID: "run-1"}))
	m := regexp.MustCompile(`"allureVersion":"([^"]+)"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("the shell carries no allureVersion:\n%s", page)
	}
	if m[1] != reports.VendoredVersion {
		t.Errorf("the shell's allureVersion = %q, VendoredVersion = %q", m[1], reports.VendoredVersion)
	}
}
