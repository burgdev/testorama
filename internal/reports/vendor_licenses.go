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
// update-vendored-allure-report, design §6): the tree's identity, the
// licence allowlist with its one owner-admitted arm, the copyleft families,
// one text per licence identifier and one row per embedded library live
// here, and VENDORED.md's licence table and the notice the binary serves
// (assets/third-party-notices.txt, `go generate ./internal/reports`) are
// generated from it.
type VendoredLicenceInventory struct {
	Tree               VendoredTreeRecord       `yaml:"tree"`
	AllowedLicences    []string                 `yaml:"allowed_licenses"`
	AdmittedArms       []VendoredAdmittedArm    `yaml:"admitted_arms"`
	CopyleftFamilies   []VendoredCopyleftFamily `yaml:"copyleft_families"`
	LicenseTexts       []VendoredLicenseText    `yaml:"license_texts"`
	Libraries          []VendoredLibrary        `yaml:"libraries"`
	ClosureNotEmbedded []VendoredNotEmbedded    `yaml:"closure_not_embedded"`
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

// VendoredAdmittedArm is the one dual-licensed package the owner admitted
// under one arm, with the ruling's date (the security spec's name-level
// admission).
type VendoredAdmittedArm struct {
	Package string `yaml:"package"`
	Arm     string `yaml:"arm"`
	RuledOn string `yaml:"ruled_on"`
	Note    string `yaml:"note"`
}

// VendoredCopyleftFamily is a copyleft family the third pin searches the
// vendored bytes for: a string, and the token a row must carry in its
// licence, licence note or admitted arm to name the family.
type VendoredCopyleftFamily struct {
	Family  string `yaml:"family"`
	String  string `yaml:"string"`
	NamedBy string `yaml:"named_by"`
}

// VendoredLicenseText is the repository's text for one licence identifier
// (the holder-free licence text proper; each row prints its own copyright
// line above it) and where it was taken from.
type VendoredLicenseText struct {
	ID     string `yaml:"id"`
	File   string `yaml:"file"`
	Source string `yaml:"source"`
}

// VendoredNotEmbedded is a package of the release tag's dependency closure
// whose code reaches no viewer bundle — recorded with the measurement, not
// a row.
type VendoredNotEmbedded struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	License string `yaml:"license"`
	Reason  string `yaml:"reason"`
}

// VendoredLibrary is one row of the inventory: a library embedded in the
// vendored build's bytes — name, version, licence identifier, licence note,
// copyright line or the statement that none is stated, source, the licence
// text's identifier and where the text comes from (the package's own file at
// the recorded version, a variant of it committed beside the inventory, the
// carrier's own file, or the repository's text), the release's notice file
// when it ships one, and the presence: a marker the bytes carry, a carrier
// whose published code carries the library, or the release's own notice
// file. An owner-admitted arm carries its ruling's date, the statement that
// the package is distributed unmodified and where its source lives.
type VendoredLibrary struct {
	Name                 string   `yaml:"name"`
	Version              string   `yaml:"version"`
	License              string   `yaml:"license"`
	LicenseNote          string   `yaml:"license_note,omitempty"`
	Copyright            string   `yaml:"copyright"`
	Source               string   `yaml:"source"`
	LicenseText          string   `yaml:"license_text"`
	LicenseTextSource    string   `yaml:"license_text_source"`
	OwnLicenseFile       string   `yaml:"own_license_file,omitempty"`
	OwnLicenseFileSHA256 string   `yaml:"own_license_file_sha256,omitempty"`
	VariantFile          string   `yaml:"variant_file,omitempty"`
	NoticeFile           string   `yaml:"notice_file,omitempty"`
	NoticeLine           string   `yaml:"notice_line,omitempty"`
	Presence             string   `yaml:"presence"`
	Marker               string   `yaml:"marker,omitempty"`
	Carrier              string   `yaml:"carrier,omitempty"`
	CarrierEvidence      string   `yaml:"carrier_evidence,omitempty"`
	Via                  []string `yaml:"via"`
	Evidence             string   `yaml:"evidence"`
	VersionNote          string   `yaml:"version_note,omitempty"`
	EmbeddedSHA256       string   `yaml:"embedded_sha256,omitempty"`
	AdmittedArm          string   `yaml:"admitted_arm,omitempty"`
	AdmittedOn           string   `yaml:"admitted_on,omitempty"`
	Distributed          string   `yaml:"distributed,omitempty"`
	AdmittedSource       string   `yaml:"admitted_source,omitempty"`
}

// The presence kinds.
const (
	PresenceMarker     = "marker"
	PresenceCarrier    = "carrier"
	PresenceNoticeFile = "notice-file"
)

// The licence-text sources.
const (
	TextPackage    = "package"
	TextVariant    = "variant"
	TextRepository = "repository"
	TextCarrier    = "carrier"
)

// The generator: `go generate ./internal/reports` rewrites the served notice
// (assets/third-party-notices.txt) and VENDORED.md's licence table from this
// inventory — never edit either by hand.
//go:generate go run ./genvendor -root ../..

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
	if err := validateInventory(&inv); err != nil {
		return nil, err
	}
	return &inv, nil
}

// validateInventory checks the inventory's own shape: every row complete
// enough for the notice and the gate to read it.
func validateInventory(inv *VendoredLicenceInventory) error {
	if len(inv.Libraries) == 0 {
		return fmt.Errorf("reports: licence inventory carries no library rows")
	}
	texts := map[string]bool{}
	for _, t := range inv.LicenseTexts {
		texts[t.ID] = true
	}
	seen := map[string]bool{}
	for _, l := range inv.Libraries {
		id := l.Name + "@" + l.Version
		if l.Name == "" || l.Version == "" || l.License == "" || l.Copyright == "" || l.Source == "" || l.Evidence == "" {
			return fmt.Errorf("reports: licence inventory row %s lacks a required field", id)
		}
		if seen[id] {
			return fmt.Errorf("reports: licence inventory carries the row %s twice", id)
		}
		seen[id] = true
		if !texts[l.LicenseText] {
			return fmt.Errorf("reports: licence inventory row %s names the licence text %q, which license_texts does not record", id, l.LicenseText)
		}
		switch l.LicenseTextSource {
		case TextPackage, TextRepository:
		case TextVariant, TextCarrier:
			if l.VariantFile == "" {
				return fmt.Errorf("reports: licence inventory row %s takes its text from a file but names none", id)
			}
		default:
			return fmt.Errorf("reports: licence inventory row %s has an unknown licence-text source %q", id, l.LicenseTextSource)
		}
		switch l.Presence {
		case PresenceMarker:
			if l.Marker == "" {
				return fmt.Errorf("reports: licence inventory row %s is present by marker but names none", id)
			}
		case PresenceCarrier:
			if l.Carrier == "" {
				return fmt.Errorf("reports: licence inventory row %s is present through a carrier but names none", id)
			}
		case PresenceNoticeFile:
			if l.NoticeFile == "" || l.NoticeLine == "" {
				return fmt.Errorf("reports: licence inventory row %s is present through a notice file but names no file or line", id)
			}
		default:
			return fmt.Errorf("reports: licence inventory row %s has an unknown presence kind %q", id, l.Presence)
		}
	}
	return nil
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
