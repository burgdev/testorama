package reports

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// THE NOTICE AND THE THREE PINS (openspec update-vendored-allure-report,
// design §6). The inventory is the source; this file renders the notice the
// binary serves on every viewer mount (and the offline export writes beside
// the shell) and VENDORED.md's licence table from it, and checks the
// embedded tree against it — the licence gate's third leg.

// VendoredNoticeName is the served notice's file name under assets/ (and
// so on every viewer mount, beside brand.css, and in the offline export).
const VendoredNoticeName = "third-party-notices.txt"

// VendoredNoticeURL is the stable relative URL the viewer mount serves the
// notice at, beside brand.css.
const VendoredNoticeURL = "third-party-notices.txt"

// NoticeSources carries what the rendering reads besides the inventory:
// the repository's text per licence identifier (by the inventory's file
// path), the committed variant and carrier files (by the inventory's file
// path), and the release's own notice files (by name, from the vendored
// tree).
type NoticeSources struct {
	Texts       map[string][]byte
	Variants    map[string][]byte
	NoticeFiles map[string][]byte
}

// LoadNoticeSources reads the sources from the repository root
// (`licenses/`, the variant files) and the vendored tree (through
// readVendored — the generator reads the directory, a test the embed).
func LoadNoticeSources(root string, inv *VendoredLicenceInventory, readVendored func(name string) ([]byte, error)) (*NoticeSources, error) {
	src := &NoticeSources{Texts: map[string][]byte{}, Variants: map[string][]byte{}, NoticeFiles: map[string][]byte{}}
	read := func(rel string) ([]byte, error) {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))) //nolint:gosec // G304: a path the checked-in inventory names, read by the generator the developer runs (fix-lint-gosec, R-LG-4)
		if err != nil {
			return nil, fmt.Errorf("notice source %s: %w", rel, err)
		}
		return raw, nil
	}
	for _, t := range inv.LicenseTexts {
		raw, err := read(t.File)
		if err != nil {
			return nil, err
		}
		src.Texts[t.File] = raw
	}
	for _, l := range inv.Libraries {
		if l.VariantFile == "" {
			continue
		}
		if _, ok := src.Variants[l.VariantFile]; ok {
			continue
		}
		raw, err := read(l.VariantFile)
		if err != nil {
			return nil, err
		}
		src.Variants[l.VariantFile] = raw
	}
	for _, nf := range inv.Tree.NoticeFiles {
		raw, err := readVendored(nf.Name)
		if err != nil {
			return nil, fmt.Errorf("the release's notice file %s: %w", nf.Name, err)
		}
		src.NoticeFiles[nf.Name] = raw
	}
	return src, nil
}

// renderLibrary prints one row as the notice states it.
func renderLibrary(l *VendoredLibrary, src *NoticeSources) string {
	var b strings.Builder
	title := l.Name + " " + l.Version
	b.WriteString(title + "\n")
	if l.VersionNote != "" {
		b.WriteString("Version: " + l.VersionNote + "\n")
	}
	b.WriteString("Licence: " + l.License + "\n")
	if l.LicenseNote != "" {
		b.WriteString("Licence note: " + l.LicenseNote + "\n")
	}
	b.WriteString("Copyright: " + l.Copyright + "\n")
	b.WriteString("Source: " + l.Source + "\n")
	if l.AdmittedArm != "" {
		b.WriteString("Admitted arm: " + l.AdmittedArm + " (the ruling of " + l.AdmittedOn + ")\n")
		b.WriteString("Distributed: " + l.Distributed + "\n")
		b.WriteString("Admitted source: " + l.AdmittedSource + "\n")
	}
	switch l.LicenseTextSource {
	case TextPackage:
		own := l.OwnLicenseFile
		if own == "" {
			own = "licence file"
		}
		fmt.Fprintf(&b, "Licence text: the package's own licence file at this version (%s) carries the %s text, printed once under \"Licence texts\" below\n", own, l.LicenseText)
	case TextRepository:
		fmt.Fprintf(&b, "Licence text: this repository's text for %s (the package ships no licence file; its identifier is the one the release's metadata or notice names), printed under \"Licence texts\" below\n", l.LicenseText)
	case TextVariant, TextCarrier:
		raw := src.Variants[l.VariantFile]
		what := "the package's own licence file at this version, which differs from the repository's text for its identifier"
		if l.LicenseTextSource == TextCarrier {
			what = "the carrier's own licence file, which names this library's copyright"
		}
		fmt.Fprintf(&b, "Licence text: %s — %s, verbatim:\n----- %s -----\n%s\n", what, path.Base(l.VariantFile), path.Base(l.VariantFile), strings.TrimRight(string(raw), "\n")+"\n")
	}
	switch l.Presence {
	case PresenceMarker:
		fmt.Fprintf(&b, "Presence: the vendored bytes carry %q (%s)\n", l.Marker, l.Evidence)
	case PresenceCarrier:
		fmt.Fprintf(&b, "Presence: through %s — %s (%s)\n", l.Carrier, l.CarrierEvidence, l.Evidence)
	case PresenceNoticeFile:
		fmt.Fprintf(&b, "Presence: the release's own notice header names it (%s)", l.NoticeFile)
		if l.Evidence != "" {
			fmt.Fprintf(&b, " — %s", l.Evidence)
		}
		b.WriteString("\n")
	}
	if len(l.Via) > 0 {
		b.WriteString("Reached through: " + strings.Join(l.Via, ", ") + "\n")
	}
	if l.NoticeFile != "" {
		fmt.Fprintf(&b, "The release's own notice file %s, verbatim:\n----- %s -----\n%s\n", l.NoticeFile, l.NoticeFile, strings.TrimRight(string(src.NoticeFiles[l.NoticeFile]), "\n")+"\n")
	}
	return b.String()
}

// RenderVendoredNotice is the whole notice: the preamble (the vendored
// build's own licence, the admitted arm, the method), one entry per row,
// and every licence text once.
func RenderVendoredNotice(inv *VendoredLicenceInventory, src *NoticeSources) []byte {
	sorted := make([]VendoredLibrary, len(inv.Libraries))
	copy(sorted, inv.Libraries)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Name != sorted[j].Name {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].Version < sorted[j].Version
	})
	var b strings.Builder
	fmt.Fprintf(&b, "Testorama — third-party notices (the vendored Allure Awesome viewer, %s@%s)\n\n", inv.Tree.Package, inv.Tree.Version)
	b.WriteString("GENERATED from internal/reports/vendor_licenses.yml by `go generate ./internal/reports`\n")
	b.WriteString("(internal/reports/genvendor); never hand-written. The binary serves this file on\n")
	fmt.Fprintf(&b, "every viewer mount beside brand.css (%s) and the offline export writes it\n", VendoredNoticeURL)
	b.WriteString("beside the shell.\n\n")
	fmt.Fprintf(&b, "The viewer is Allure Report %s — Apache-2.0, Qameta Software and the allure3\n", inv.Tree.Version)
	fmt.Fprintf(&b, "contributors — vendored whole and unmodified from npm (%s@%s's\ndist/static/report.tar, %s, sha256 %s).\n\n", inv.Tree.Package, inv.Tree.Version, inv.Tree.DistIntegrity[:19]+"…", inv.Tree.ReportTarSHA256)
	b.WriteString("The libraries listed below are embedded in its bytes, each under its own\n")
	b.WriteString("licence, as the inventory records them: name, version, licence identifier,\n")
	b.WriteString("copyright line (or the statement that none is stated), source, presence,\n")
	b.WriteString("and the full licence text — the package's own licence file at the recorded\n")
	b.WriteString("version, else this repository's text for that identifier, named as such; the\n")
	b.WriteString("release's own *.LICENSE.txt headers beside their rows where it ships one.\n")
	b.WriteString("The versions are read from the release tag's lockfile; a library the\n")
	b.WriteString("lockfile lists only through another package's published bundle is a row\n")
	b.WriteString("through its carrier, its own version as the carrier's bytes state it.\n\n")
	for _, l := range sorted {
		if l.AdmittedArm == "" {
			continue
		}
		fmt.Fprintf(&b, "%s %s is the one package admitted under a copyleft arm: %s,\nby the owner's ruling of %s — another release than the web application's own —\ndistributed unmodified; its source: %s.\nThe Eclipse Public License asks for a prominent notice: this file is it.\n\n", l.Name, l.Version, l.AdmittedArm, l.AdmittedOn, l.AdmittedSource)
	}
	fmt.Fprintf(&b, "%d libraries follow; %d packages of the release tag's dependency closure reach\nno viewer bundle (the inventory lists them with their measurement).\n", len(sorted), len(inv.ClosureNotEmbedded))
	b.WriteString("\n================================================================================\nLIBRARIES\n================================================================================\n\n")
	for i := range sorted {
		b.WriteString(renderLibrary(&sorted[i], src))
		if i != len(sorted)-1 {
			b.WriteString("\n")
		}
	}
	b.WriteString("\n================================================================================\nLICENCE TEXTS\n================================================================================\n\n")
	texts := make([]VendoredLicenseText, len(inv.LicenseTexts))
	copy(texts, inv.LicenseTexts)
	sort.Slice(texts, func(i, j int) bool { return texts[i].ID < texts[j].ID })
	used := map[string]bool{}
	for _, l := range sorted {
		used[l.LicenseText] = true
	}
	for _, t := range texts {
		if !used[t.ID] || lVariantOnly(inv, t.ID) {
			continue
		}
		fmt.Fprintf(&b, "----- %s — %s: %s -----\n%s\n\n", t.ID, t.File, t.Source, strings.TrimRight(string(src.Texts[t.File]), "\n"))
	}
	return []byte(strings.TrimRight(b.String(), "\n") + "\n")
}

// lVariantOnly reports whether every row under the identifier takes its text
// from a committed file (then the repository's text is not printed).
func lVariantOnly(inv *VendoredLicenceInventory, id string) bool {
	any := false
	for _, l := range inv.Libraries {
		if l.LicenseText != id {
			continue
		}
		any = true
		if l.LicenseTextSource == TextPackage || l.LicenseTextSource == TextRepository {
			return false
		}
	}
	return !any
}

// RenderLicenceTable is VENDORED.md's licence table: one line per row.
func RenderLicenceTable(inv *VendoredLicenceInventory) string {
	sorted := make([]VendoredLibrary, len(inv.Libraries))
	copy(sorted, inv.Libraries)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Name != sorted[j].Name {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].Version < sorted[j].Version
	})
	var b strings.Builder
	fmt.Fprintf(&b, "Generated by `go generate ./internal/reports` (internal/reports/genvendor) from\n`internal/reports/vendor_licenses.yml` — %d libraries embedded in the vendored\nbytes, one row each; never typed here. The served notice\n(`assets/%s`) carries each row's full licence text.\n\n", len(sorted), VendoredNoticeName)
	b.WriteString("| library | version | licence | copyright | source | presence |\n|---|---|---|---|---|---|\n")
	for _, l := range sorted {
		cell := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ") }
		lic := l.License
		if l.AdmittedArm != "" {
			lic += " — admitted under this arm by the owner's ruling of " + l.AdmittedOn + ", distributed unmodified"
		} else if l.LicenseNote != "" {
			lic += " — " + l.LicenseNote
		}
		presence := "marker `" + l.Marker + "`"
		switch l.Presence {
		case PresenceCarrier:
			presence = "through `" + l.Carrier + "`"
		case PresenceNoticeFile:
			presence = "the release's notice header (`" + l.NoticeFile + "`)"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", cell(l.Name), cell(l.Version), cell(lic), cell(l.Copyright), cell(l.Source), cell(presence))
	}
	b.WriteString("\nThe rest of the release tag's dependency closure — " + fmt.Sprint(len(inv.ClosureNotEmbedded)) + " packages whose code\nreaches no viewer bundle (declarations, build and command-line tooling, Node\nlibraries, tree-shaken modules) — is recorded in the inventory with each\npackage's measurement.\n")
	return b.String()
}

// vendoredBlob concatenates every build file of the vendored tree (all but
// VENDORED.md): the bytes the presence and copyleft pins search.
func vendoredBlob() ([]byte, error) {
	var out bytes.Buffer
	err := fs.WalkDir(vendorFS, vendorDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() == "VENDORED.md" {
			return nil
		}
		raw, err := vendorFS.ReadFile(p)
		if err != nil {
			return err
		}
		out.Write(raw)
		out.WriteByte('\n')
		return nil
	})
	return out.Bytes(), err
}

// CheckVendoredInventory is the licence gate's THIRD LEG over the
// Go-embedded tree: the tree's identity (the first pin), every row's
// presence (the second — a marker the bytes no longer carry, a carrier that
// is no row, a notice line no notice file names), the copyleft family
// strings against the rows (the third), and the licence identifiers against
// the allowlist with its one owner-admitted arm. A re-vendor that changes
// the tree reds here until the inventory is re-made.
func CheckVendoredInventory(inv *VendoredLicenceInventory) error {
	if err := CheckVendoredTreeIdentity(inv); err != nil {
		return err
	}
	blob, err := vendoredBlob()
	if err != nil {
		return err
	}
	rows := map[string]*VendoredLibrary{}
	for i := range inv.Libraries {
		rows[inv.Libraries[i].Name+"@"+inv.Libraries[i].Version] = &inv.Libraries[i]
	}
	// THE SECOND PIN: every row's presence.
	for i := range inv.Libraries {
		l := &inv.Libraries[i]
		if err := checkPresence(l, rows, inv, blob, map[string]bool{}); err != nil {
			return err
		}
	}
	// THE THIRD PIN: a copyleft family string the bytes carry must be named.
	for _, fam := range inv.CopyleftFamilies {
		if !bytes.Contains(blob, []byte(fam.String)) {
			continue
		}
		named := false
		for _, l := range inv.Libraries {
			for _, field := range []string{l.License, l.LicenseNote, l.AdmittedArm} {
				if field != "" && strings.Contains(strings.ToUpper(field), strings.ToUpper(fam.NamedBy)) {
					named = true
				}
			}
		}
		if !named {
			return fmt.Errorf("vendored inventory: the bytes carry the %s string %q and no row names the family (no licence, licence note or admitted arm carries %q) — a library without a row; re-make the inventory", fam.Family, fam.String, fam.NamedBy)
		}
	}
	// The identifiers: permissive only, beside the one owner-admitted arm.
	allowed := map[string]bool{}
	for _, a := range inv.AllowedLicences {
		allowed[a] = true
	}
	admitted := map[string]bool{}
	for _, a := range inv.AdmittedArms {
		admitted[a.Package] = a.RuledOn != ""
	}
	for _, l := range inv.Libraries {
		if allowed[l.License] {
			continue
		}
		if admitted[l.Name] && l.AdmittedArm != "" && l.AdmittedOn != "" && l.Distributed != "" && strings.Contains(strings.ToLower(l.Distributed), "unmodified") {
			continue
		}
		return fmt.Errorf("vendored inventory: %s@%s carries the licence %q, which the allowlist does not admit and no owner ruling admits under an arm", l.Name, l.Version, l.License)
	}
	return nil
}

// checkPresence verifies one row's presence, following a carrier chain to a
// marker or to the first-party build itself.
func checkPresence(l *VendoredLibrary, rows map[string]*VendoredLibrary, inv *VendoredLicenceInventory, blob []byte, visiting map[string]bool) error {
	switch l.Presence {
	case PresenceMarker:
		if !bytes.Contains(blob, []byte(l.Marker)) {
			return fmt.Errorf("vendored inventory: %s@%s's marker %q is no longer carried by the vendored bytes — a stale row; re-make the inventory", l.Name, l.Version, l.Marker)
		}
		return nil
	case PresenceNoticeFile:
		raw, err := vendorFS.ReadFile(path.Join(vendorDir, l.NoticeFile))
		if err != nil {
			return fmt.Errorf("vendored inventory: %s@%s is present through the notice file %s, which the tree does not carry", l.Name, l.Version, l.NoticeFile)
		}
		if !bytes.Contains(raw, []byte(l.NoticeLine)) {
			return fmt.Errorf("vendored inventory: the notice file %s no longer names %s@%s (%q)", l.NoticeFile, l.Name, l.Version, l.NoticeLine)
		}
		return nil
	case PresenceCarrier:
		// name@version — a scoped name carries its own @ first: the separator is the LAST one.
		i := strings.LastIndex(l.Carrier, "@")
		if i < 0 {
			return fmt.Errorf("vendored inventory: %s@%s names the carrier %q without a version", l.Name, l.Version, l.Carrier)
		}
		cname, cver := l.Carrier[:i], l.Carrier[i+1:]
		if strings.HasPrefix(cname, "@allurereport/") && cver == inv.Tree.Version {
			return nil // the vendored build is that first-party package's own: anchored
		}
		id := cname + "@" + cver
		if visiting[id] {
			return nil
		}
		c, ok := rows[id]
		if !ok {
			return fmt.Errorf("vendored inventory: %s@%s is present through the carrier %s, which is not a row of the inventory", l.Name, l.Version, l.Carrier)
		}
		visiting[id] = true
		defer delete(visiting, id)
		return checkPresence(c, rows, inv, blob, visiting)
	}
	return fmt.Errorf("vendored inventory: %s@%s has an unknown presence kind %q", l.Name, l.Version, l.Presence)
}
