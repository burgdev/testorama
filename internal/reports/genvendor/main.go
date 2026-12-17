// Command genvendor regenerates the vendored tree's notice and VENDORED.md's
// licence table from the inventory (openspec update-vendored-allure-report,
// tasks 7.2 and 1.3): `go generate ./internal/reports` runs it.
//
// It reads internal/reports/vendor_licenses.yml (THE INVENTORY IS THE
// SOURCE, NOT THE NOTICE), the repository's licence texts under licenses/
// and the committed variant files the inventory names, and the release's own
// *.LICENSE.txt from the vendored directory; it writes
// internal/reports/assets/third-party-notices.txt (embedded and served by
// the binary on every viewer mount, written by the offline export) and
// replaces the delimited licence-table block of vendor/awesome/VENDORED.md.
// Nothing is typed: the two outputs are pure functions of the inputs, and
// TestVendoredNoticeIsGenerated reds when they drift.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/burgdev/testorama/internal/reports"
)

func main() {
	root := flag.String("root", "..", "the repository root (licenses/ and the variant files resolve under it)")
	flag.Parse()
	if err := run(*root); err != nil {
		fmt.Fprintln(os.Stderr, "genvendor:", err)
		os.Exit(1)
	}
}

func run(root string) error {
	inv, err := reports.LoadVendoredLicenceInventory()
	if err != nil {
		return err
	}
	// The release's notice files, read from the vendored directory beside
	// this package (the working directory of `go generate`).
	src, err := reports.LoadNoticeSources(root, inv, func(name string) ([]byte, error) {
		return os.ReadFile(filepath.Join("vendor", "awesome", filepath.FromSlash(name))) //nolint:gosec // G304: a notice file the checked-in inventory names, read by the generator the developer runs (fix-lint-gosec, R-LG-4)
	})
	if err != nil {
		return err
	}
	notice := reports.RenderVendoredNotice(inv, src)
	noticePath := filepath.Join("assets", reports.VendoredNoticeName)
	if err := writeFileIfChanged(noticePath, notice); err != nil {
		return err
	}
	// VENDORED.md's delimited block.
	mdPath := filepath.Join("vendor", "awesome", "VENDORED.md")
	md, err := os.ReadFile(mdPath) //nolint:gosec // G304: the vendored directory's one file of ours, read by the generator (fix-lint-gosec, R-LG-4)
	if err != nil {
		return err
	}
	const begin, end = "<!-- licence-table:begin -->\n", "<!-- licence-table:end -->"
	i, j := bytes.Index(md, []byte(begin)), bytes.Index(md, []byte(end))
	if i < 0 || j < 0 || j < i {
		return fmt.Errorf("VENDORED.md lacks the licence-table block delimiters %q … %q", begin, end)
	}
	block := append([]byte(begin), append([]byte(reports.RenderLicenceTable(inv)), []byte(end)...)...)
	// The end delimiter closes the block; the newline after it stays the file's.
	out := append([]byte{}, md[:i]...)
	out = append(out, block...)
	out = append(out, md[j+len(end):]...)
	if err := writeFileIfChanged(mdPath, out); err != nil {
		return err
	}
	fmt.Printf("genvendor: %s (%d bytes, %d libraries) and VENDORED.md's licence table are up to date with internal/reports/vendor_licenses.yml\n", noticePath, len(notice), len(inv.Libraries))
	return nil
}

// writeFileIfChanged writes only when the bytes differ (a regenerate on a
// current tree touches nothing — the mtimes of embedded assets stay).
func writeFileIfChanged(name string, data []byte) error {
	cur, err := os.ReadFile(name) //nolint:gosec // G304: a constant output path of this generator (fix-lint-gosec, R-LG-4)
	if err == nil && bytes.Equal(cur, data) {
		return nil
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil { //nolint:gosec // G301: the package's own assets directory inside the repository (fix-lint-gosec, R-LG-3)
		return err
	}
	return os.WriteFile(name, data, 0o644) //nolint:gosec // G306: a generated text file in the repository, read by the embed and by readers (fix-lint-gosec, R-LG-5)
}
