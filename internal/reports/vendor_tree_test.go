package reports

import (
	"strings"
	"testing"
)

// P8's first pin (openspec update-vendored-allure-report, design §6): the
// embedded tree's identity — the file count, the byte total, the entry
// bundle's name and sha256, every notice file's sha256 — against the
// inventory's record. The guard that cannot be dodged: a minified bundle
// carries no licence name, so ANY new tree reds here until the inventory is
// re-made. Mutant M12: the entry bundle's bytes changed, or a file added to
// or removed from the tree, the inventory untouched — the recomputed
// identity differs.
func TestVendoredTreeIdentityMatchesInventory(t *testing.T) {
	t.Parallel()
	inv, err := LoadVendoredLicenceInventory()
	if err != nil {
		t.Fatalf("inventory: %v", err)
	}
	if err := CheckVendoredTreeIdentity(inv); err != nil {
		t.Fatalf("the tree identity pin: %v", err)
	}
	id, err := VendoredTreeIdentity()
	if err != nil {
		t.Fatal(err)
	}
	// The record is the record of THIS tree, read both ways: the tree is
	// flat (the tar is extracted flat — AssetNames lists it), VENDORED.md
	// is the one file of ours in it and is not counted.
	names, err := AssetNames()
	if err != nil {
		t.Fatal(err)
	}
	ours := 0
	for _, n := range names {
		if n != "VENDORED.md" {
			ours++
		}
	}
	if ours != id.Files {
		t.Errorf("build files by AssetNames = %d, by the identity = %d", ours, id.Files)
	}
	if inv.Tree.Version != VendoredVersion {
		t.Errorf("the inventory's tree.version %q != VendoredVersion %q", inv.Tree.Version, VendoredVersion)
	}
	// The five notice files are the release's own, vendored byte-equal.
	if len(inv.Tree.NoticeFiles) != 5 {
		t.Errorf("notice files recorded = %d, want the release's five", len(inv.Tree.NoticeFiles))
	}
	// The one copyleft string the 3.34.1 bundles carry is elkjs's namespace
	// (design §6) — the fact the third pin is built on.
	var carry int
	for _, n := range names {
		if !strings.HasSuffix(n, ".js") {
			continue
		}
		raw, _, ok := VendoredFile(n)
		if ok && strings.Contains(string(raw), "org.eclipse.elk") {
			carry++
		}
	}
	if carry == 0 {
		t.Error("no bundle carries org.eclipse.elk: the mermaid feature's elkjs is gone from the tree, or the marker moved — re-read the release")
	}
}
