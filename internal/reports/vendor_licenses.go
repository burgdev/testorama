package reports

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path"

	"go.yaml.in/yaml/v3"
)

// VendoredLicenceInventory is the checked-in record of the vendored
// Allure Awesome viewer's bytes — `vendor_licenses.yml`, kept OUTSIDE the
// vendored directory (which stays the release's bytes plus VENDORED.md
// alone). THE INVENTORY IS THE SOURCE, NOT THE NOTICE (openspec
// update-vendored-allure-report, design §6): the tree's identity and one
// row per embedded library live here, and VENDORED.md's licence table and
// the notice the binary serves are generated from it.
type VendoredLicenceInventory struct {
	Tree      VendoredTreeRecord `yaml:"tree"`
	Libraries []VendoredLibrary  `yaml:"libraries"`
}

// VendoredTreeRecord is what was vendored and the identity of the tree as
// it sits in the repository — the licence gate's FIRST PIN recomputes the
// identity from the embedded bytes (VendoredTreeIdentity) and compares.
type VendoredTreeRecord struct {
	Package         string               `yaml:"package"`
	Version         string               `yaml:"version"`
	Tarball         string               `yaml:"tarball"`
	DistIntegrity   string               `yaml:"dist_integrity"`
	DistShasum      string               `yaml:"dist_shasum"`
	ReportTarSHA256 string               `yaml:"report_tar_sha256"`
	UpstreamTag     string               `yaml:"upstream_tag"`
	UpstreamCommit  string               `yaml:"upstream_commit"`
	Files           int                  `yaml:"files"`
	Bytes           int64                `yaml:"bytes"`
	EntryBundle     string               `yaml:"entry_bundle"`
	EntrySHA256     string               `yaml:"entry_sha256"`
	NoticeFiles     []VendoredNoticeFile `yaml:"notice_files"`
}

// VendoredNoticeFile is one of the release's own *.LICENSE.txt files (a
// webpack bundler-attributed header, not a licence text), vendored
// byte-equal: its name and its sha256.
type VendoredNoticeFile struct {
	Name   string `yaml:"name"`
	SHA256 string `yaml:"sha256"`
}

// VendoredLibrary is one row of the inventory: a library embedded in the
// vendored build's bytes — name, version, licence identifier, copyright
// line or the statement that none is stated, source (the npm
// package@version and its repository), the release's notice file when it
// ships one, and a presence marker the bundle carries. The rows arrive
// with task 7.1 of update-vendored-allure-report; the shape is fixed here
// so the generator and the gate read one file.
type VendoredLibrary struct {
	Name           string `yaml:"name"`
	Version        string `yaml:"version"`
	License        string `yaml:"license"`
	Copyright      string `yaml:"copyright"`
	Source         string `yaml:"source"`
	NoticeFile     string `yaml:"notice_file,omitempty"`
	PresenceMarker string `yaml:"presence_marker"`
}

// vendoredLicencesFile is the inventory's path, relative to this package.
const vendoredLicencesFile = "vendor_licenses.yml"

// LoadVendoredLicenceInventory reads the checked-in inventory.
func LoadVendoredLicenceInventory() (*VendoredLicenceInventory, error) {
	raw, err := os.ReadFile(vendoredLicencesFile)
	if err != nil {
		return nil, fmt.Errorf("reports: licence inventory: %w", err)
	}
	var inv VendoredLicenceInventory
	if err := yaml.Unmarshal(raw, &inv); err != nil {
		return nil, fmt.Errorf("reports: licence inventory invalid: %w", err)
	}
	if inv.Tree.Files == 0 || inv.Tree.EntrySHA256 == "" || inv.Tree.Version == "" {
		return nil, fmt.Errorf("reports: licence inventory lacks the tree's identity")
	}
	return &inv, nil
}

// CheckVendoredTreeIdentity is the licence gate's FIRST PIN: the embedded
// tree's identity against the inventory's record — the file count, the byte
// total, the entry bundle's name and sha256, and every notice file's
// sha256. A tree of another shape reds until the inventory is re-made.
func CheckVendoredTreeIdentity(inv *VendoredLicenceInventory) error {
	id, err := VendoredTreeIdentity()
	if err != nil {
		return err
	}
	rec := inv.Tree
	switch {
	case id.Files != rec.Files:
		return fmt.Errorf("vendored tree: %d build files, the inventory records %d — re-make the inventory", id.Files, rec.Files)
	case id.Bytes != rec.Bytes:
		return fmt.Errorf("vendored tree: %d bytes, the inventory records %d — re-make the inventory", id.Bytes, rec.Bytes)
	case id.EntryBundle != rec.EntryBundle:
		return fmt.Errorf("vendored tree: entry bundle %s, the inventory records %s — re-make the inventory", id.EntryBundle, rec.EntryBundle)
	case id.EntrySHA256 != rec.EntrySHA256:
		return fmt.Errorf("vendored tree: entry bundle %s sha256 %s, the inventory records %s — re-make the inventory", id.EntryBundle, id.EntrySHA256, rec.EntrySHA256)
	}
	for _, nf := range rec.NoticeFiles {
		raw, err := vendorFS.ReadFile(path.Join(vendorDir, nf.Name))
		if err != nil {
			return fmt.Errorf("vendored tree: notice file %s missing", nf.Name)
		}
		sum := sha256.Sum256(raw)
		if got := hex.EncodeToString(sum[:]); got != nf.SHA256 {
			return fmt.Errorf("vendored tree: notice file %s sha256 %s, the inventory records %s", nf.Name, got, nf.SHA256)
		}
	}
	return nil
}
