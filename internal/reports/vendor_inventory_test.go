package reports

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// P8 (openspec update-vendored-allure-report, design §6): the inventory
// names every embedded library, and the licence gate's third leg checks the
// embedded tree against it — the tree's identity, every row's presence, and
// the copyleft family strings. Each pin's mutants are run IN MEMORY here (a
// copy of the loaded inventory, one fact changed): M9 elkjs's row removed,
// M12 a changed tree, a stale marker, a carrier that is no row, an
// identifier the allowlist does not admit.
func TestVendoredInventoryPins(t *testing.T) {
	t.Parallel()
	inv, err := LoadVendoredLicenceInventory()
	if err != nil {
		t.Fatalf("inventory: %v", err)
	}
	if err := CheckVendoredInventory(inv); err != nil {
		t.Fatalf("the third leg on the change: %v", err)
	}
	byName := func(name string) int {
		for i, l := range inv.Libraries {
			if l.Name == name {
				return i
			}
		}
		return -1
	}
	if i := byName("elkjs"); i < 0 || inv.Libraries[i].Version != "0.9.3" || !strings.Contains(inv.Libraries[i].AdmittedArm, "EPL-2.0") || inv.Libraries[i].AdmittedOn != "2026-12-16" {
		t.Fatalf("elkjs's row must name 0.9.3 under the EPL-2.0 arm with the ruling's date: %+v", inv.Libraries[i])
	}
	for _, name := range []string{"mermaid", "cytoscape", "dagre", "katex", "langium", "chevrotain", "PT Root UI VF (PTRootUIWebVF)", "JetBrains Mono VF (JetBrainsMonoVF)"} {
		if byName(name) < 0 {
			t.Errorf("the inventory lacks the row %q", name)
		}
	}

	// M9: elkjs's row removed — its marker has no row and the copyleft
	// string org.eclipse.elk is named by none.
	m9 := *inv
	m9.Libraries = append([]VendoredLibrary{}, inv.Libraries...)
	i := byName("elkjs")
	m9.Libraries = append(m9.Libraries[:i], m9.Libraries[i+1:]...)
	err = CheckVendoredInventory(&m9)
	if err == nil || !strings.Contains(err.Error(), "org.eclipse.elk") {
		t.Errorf("M9 (elkjs's row removed) must red naming org.eclipse.elk, got %v", err)
	}

	// M12: the tree changed, the inventory untouched — the identity pin.
	m12 := *inv
	m12.Tree = inv.Tree
	m12.Tree.EntrySHA256 = strings.Repeat("0", 64)
	if err := CheckVendoredInventory(&m12); err == nil || !strings.Contains(err.Error(), "entry bundle") {
		t.Errorf("M12 (the entry bundle's bytes changed) must red on the tree identity, got %v", err)
	}
	m12b := *inv
	m12b.Tree = inv.Tree
	m12b.Tree.Files++
	if err := CheckVendoredInventory(&m12b); err == nil || !strings.Contains(err.Error(), "build files") {
		t.Errorf("M12 (a file added to the tree) must red on the tree identity, got %v", err)
	}

	// A stale row: a marker the bytes no longer carry.
	stale := *inv
	stale.Libraries = append([]VendoredLibrary{}, inv.Libraries...)
	j := byName("mermaid")
	stale.Libraries[j].Marker = "mermaid-removed-from-the-bundle-0x"
	if err := CheckVendoredInventory(&stale); err == nil || !strings.Contains(err.Error(), "mermaid") || !strings.Contains(err.Error(), "no longer carried") {
		t.Errorf("a stale marker must red naming the row, got %v", err)
	}

	// A carrier that is not a row (a row present through a carrier only —
	// clsx keeps no marker of its own).
	car := *inv
	car.Libraries = append([]VendoredLibrary{}, inv.Libraries...)
	k := byName("clsx")
	if k < 0 || car.Libraries[k].Presence != PresenceCarrier {
		t.Fatalf("clsx must be a row present through a carrier")
	}
	car.Libraries[k].Carrier = "somewhere@0.0.0"
	if err := CheckVendoredInventory(&car); err == nil || !strings.Contains(err.Error(), "somewhere@0.0.0") {
		t.Errorf("a carrier that is no row must red naming it, got %v", err)
	}

	// An identifier the allowlist does not admit, under no ruling.
	lic := *inv
	lic.Libraries = append([]VendoredLibrary{}, inv.Libraries...)
	lic.Libraries[j].License = "GPL-3.0-only"
	if err := CheckVendoredInventory(&lic); err == nil || !strings.Contains(err.Error(), "GPL-3.0-only") {
		t.Errorf("a GPL identifier without a ruling must red, got %v", err)
	}
	// … and the admitted arm without its ruling's date is no admission.
	arm := *inv
	arm.AdmittedArms = append([]VendoredAdmittedArm{}, inv.AdmittedArms...)
	arm.AdmittedArms[0].RuledOn = ""
	if err := CheckVendoredInventory(&arm); err == nil || !strings.Contains(err.Error(), "elkjs") {
		t.Errorf("the admitted arm without its ruling's date must red for elkjs, got %v", err)
	}
}

// TestVendoredNoticeIsGenerated: the committed notice (assets/) and
// VENDORED.md's licence table are what the generator renders from the
// inventory, the licence texts and the variant files — an edit to any of
// them without `go generate ./internal/reports` reds here.
func TestVendoredNoticeIsGenerated(t *testing.T) {
	t.Parallel()
	inv, err := LoadVendoredLicenceInventory()
	if err != nil {
		t.Fatalf("inventory: %v", err)
	}
	src, err := LoadNoticeSources(filepath.Join("..", ".."), inv, func(name string) ([]byte, error) {
		raw, _, ok := VendoredFile(name)
		if !ok {
			return nil, fmt.Errorf("the vendored tree does not carry %s", name)
		}
		return raw, nil
	})
	if err != nil {
		t.Fatalf("notice sources: %v", err)
	}
	want := RenderVendoredNotice(inv, src)
	got, ct, ok := BrandFile(VendoredNoticeName)
	if !ok {
		t.Fatalf("the served notice %s is not among the embedded assets (run go generate ./internal/reports)", VendoredNoticeName)
	}
	if ct != "text/plain; charset=utf-8" {
		t.Errorf("the served notice's content type = %q, want text/plain", ct)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("the committed %s differs from what the generator renders from the inventory (run go generate ./internal/reports): %d bytes committed, %d rendered", VendoredNoticeName, len(got), len(want))
	}
	names, err := BrandAssetNames()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, n := range names {
		if n == VendoredNoticeName {
			found = true
		}
	}
	if !found {
		t.Errorf("the offline export's BrandAssetNames does not list %s", VendoredNoticeName)
	}

	// VENDORED.md's delimited block.
	md, err := os.ReadFile(filepath.Join("vendor", "awesome", "VENDORED.md")) //nolint:gosec // G304: the test's own repository file read by its constant path (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	const begin, end = "<!-- licence-table:begin -->\n", "<!-- licence-table:end -->"
	i, j := bytes.Index(md, []byte(begin)), bytes.Index(md, []byte(end))
	if i < 0 || j < 0 || j < i {
		t.Fatalf("VENDORED.md lacks the licence-table block delimiters")
	}
	if got, wantBlock := string(md[i+len(begin):j]), RenderLicenceTable(inv); got != wantBlock {
		t.Errorf("VENDORED.md's licence table differs from what the generator renders (run go generate ./internal/reports): committed %d bytes, rendered %d", len(got), len(wantBlock))
	}

	// What the notice names (the served-notice pin reads the same strings
	// over HTTP; here they are read once, at the source).
	text := string(want)
	for _, s := range []string{
		"elkjs 0.9.3", "EPL-2.0", "unmodified", "https://github.com/kieler/elkjs",
		"# Eclipse Public License - v 2.0",
		"mermaid 12.2.0", "Copyright (c) 2014 - 2022 Knut Sveidqvist",
		"cytoscape 3.34.3", "The Cytoscape Consortium",
		"dagre not stated by the carrier's bytes", "Original dagre copyright: Copyright (c) 2012-2014 Chris Pettitt",
		"katex 0.18.10", "Khan Academy",
		"langium 4.4.0", "TypeFox",
	} {
		if !strings.Contains(text, s) {
			t.Errorf("the notice does not name %q", s)
		}
	}
}
