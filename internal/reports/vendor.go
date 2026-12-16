// Package reports implements the embedded report viewer (spec 06): a
// vendored, pinned Allure 3 "Awesome" shell served per testRun, with every
// data file it fetches synthesized on demand from the DB + storage. There is
// no report build step anywhere — reports are a derived view, not an
// artifact.
package reports

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"sort"
	"strings"
)

// VendoredVersion is the Allure Report release vendored under vendor/awesome
// — by the rule (openspec update-vendored-allure-report, design §1): the
// release that ships the @allurereport/web-components version the web app
// depends on (web/package.json; a pin reads both). The bytes are
// @allurereport/plugin-awesome@<version>'s dist/static/report.tar — the
// web-awesome package's dist/multi contents, packed by the plugin's own
// build (since 3.16.1 the viewer is no longer published as
// @allurereport/web-awesome) — extracted flat, whole and unpruned. See
// vendor/awesome/VENDORED.md for the record and the upgrade checklist — the
// fetch contract is re-recorded per release.
const VendoredVersion = "3.34.1"

//go:embed vendor/awesome
var vendorFS embed.FS

//go:embed assets
var assetsFS embed.FS

// vendorDir is the embed root inside vendorFS.
const vendorDir = "vendor/awesome"

// manifestEntry is one key → file pair of the vendored webpack manifest, in
// the manifest's own order (the order the CLI's generateStaticFiles walks it
// in: a ".woff" key is a font preload, "main.css" a stylesheet link,
// "main.js" the bundle's script tag).
type manifestEntry struct {
	Key  string
	File string
}

// ShellAssets resolves the vendored shell's hashed entrypoints (main JS/CSS).
// ShellAssets resolves the vendored shell's entrypoints from the build's
// manifest. main.js is REQUIRED (a manifest without it cannot boot — the
// error is the re-vendor's first red); main.css is OPTIONAL: the release's
// packaging decides whether a stylesheet file exists at all (3.34.1's
// manifest carries none — its CSS is injected at run time by webpack's
// style-loader), so an absent one is served as no link and is never an
// error (design §3).
func ShellAssets() (js, css string, err error) {
	entries, err := readManifest()
	if err != nil {
		return "", "", err
	}
	return shellAssets(entries)
}

var errInvalidManifest = fmt.Errorf("reports: vendored manifest invalid")

// readManifest reads the vendored manifest in its own key order.
func readManifest() ([]manifestEntry, error) {
	raw, err := vendorFS.ReadFile(path.Join(vendorDir, "manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("reports: vendored manifest missing: %w", err)
	}
	entries, err := parseManifest(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errInvalidManifest, err)
	}
	return entries, nil
}

// parseManifest decodes a webpack manifest document — an object of
// key → file name — into its entries in the document's own order.
func parseManifest(raw []byte) ([]manifestEntry, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, errInvalidManifest
	}
	var out []manifestEntry
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var file string
		if err := dec.Decode(&file); err != nil {
			return nil, err
		}
		out = append(out, manifestEntry{Key: keyTok.(string), File: file})
	}
	return out, nil
}

// shellAssets resolves the entrypoints from the manifest's entries.
func shellAssets(entries []manifestEntry) (js, css string, err error) {
	for _, e := range entries {
		switch e.Key {
		case "main.js":
			js = e.File
		case "main.css":
			css = e.File
		}
	}
	if js == "" {
		return "", "", fmt.Errorf("reports: vendored manifest lacks main.js")
	}
	return js, css, nil
}

// TreeIdentity is the vendored build's identity — what VENDORED.md and the
// licence inventory record and what the licence gate's first pin recomputes
// from the embedded tree (design §6): a tree of another file count, byte
// total or entry bundle reds until the inventory is re-made. VENDORED.md, the
// one file of ours in the directory, is not counted.
type TreeIdentity struct {
	Files       int    // build files under vendor/awesome
	Bytes       int64  // their byte total
	EntryBundle string // the manifest's main.js
	EntrySHA256 string // its sha256, hex
}

// VendoredTreeIdentity recomputes the vendored tree's identity from the
// embedded bytes.
func VendoredTreeIdentity() (TreeIdentity, error) {
	entries, err := fs.ReadDir(vendorFS, vendorDir)
	if err != nil {
		return TreeIdentity{}, err
	}
	var id TreeIdentity
	for _, e := range entries {
		if e.IsDir() || e.Name() == "VENDORED.md" {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return TreeIdentity{}, err
		}
		id.Files++
		id.Bytes += info.Size()
	}
	js, _, err := ShellAssets()
	if err != nil {
		return TreeIdentity{}, err
	}
	raw, err := vendorFS.ReadFile(path.Join(vendorDir, js))
	if err != nil {
		return TreeIdentity{}, fmt.Errorf("reports: vendored entry bundle %s missing: %w", js, err)
	}
	sum := sha256.Sum256(raw)
	id.EntryBundle, id.EntrySHA256 = js, hex.EncodeToString(sum[:])
	return id, nil
}

// VendoredFile serves one file from the vendored build by its name relative
// to the shell root (the names are content-hashed by webpack, so a name maps
// to fixed bytes for the vendored version). Third return is false when no
// such file exists.
func VendoredFile(name string) ([]byte, string, bool) {
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, "\\") {
		return nil, "", false
	}
	clean := path.Clean(name)
	if strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return nil, "", false
	}
	raw, err := vendorFS.ReadFile(path.Join(vendorDir, clean))
	if err != nil {
		return nil, "", false
	}
	return raw, contentTypeFor(clean), true
}

// BrandFile serves one injected branding asset (brand.css + the
// self-hosted fonts it references — DESIGN.md's unified type stack).
func BrandFile(name string) ([]byte, string, bool) {
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, "\\") {
		return nil, "", false
	}
	clean := path.Clean(name)
	if strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return nil, "", false
	}
	raw, err := assetsFS.ReadFile(path.Join("assets", clean))
	if err != nil {
		return nil, "", false
	}
	return raw, contentTypeFor(clean), true
}

// AssetNames lists the vendored shell asset file names (sorted) — the golden
// fetch-contract test asserts the recorded shell asset set stays covered by
// the vendored build after a re-vendor.
func AssetNames() ([]string, error) {
	entries, err := fs.ReadDir(vendorFS, vendorDir)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// BrandAssetNames lists the injected branding assets (brand.css plus the
// self-hosted fonts it references), recursive under assets/ — the static
// export (add-offline-report 4c) copies exactly this set next to the
// vendored shell.
func BrandAssetNames() ([]string, error) {
	var out []string
	err := fs.WalkDir(assetsFS, "assets", func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		out = append(out, strings.TrimPrefix(p, "assets/"))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func contentTypeFor(name string) string {
	switch {
	case strings.HasSuffix(name, ".js"):
		return "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".json"):
		return "application/json; charset=utf-8"
	case strings.HasSuffix(name, ".woff"):
		return "font/woff"
	case strings.HasSuffix(name, ".woff2"):
		return "font/woff2"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(name, ".txt"), strings.HasSuffix(name, ".md"):
		return "text/plain; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}

// ImmutableHeaders sets the cache headers for a vendored/brand asset: the
// names are content-hashed and never change under one vendored version, so
// they are immutable for the release's lifetime (spec 06: shell immutable).
func ImmutableHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
}
