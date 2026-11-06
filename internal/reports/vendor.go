// Package reports implements the embedded report viewer (spec 06): a
// vendored, pinned Allure 3 "Awesome" shell served per testRun, with every
// data file it fetches synthesized on demand from the DB + storage. There is
// no report build step anywhere — reports are a derived view, not an
// artifact.
package reports

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"sort"
	"strings"
)

// VendoredVersion is the pinned @allurereport/web-awesome build vendored
// under vendor/awesome (see vendor/awesome/VENDORED.md for the upgrade
// checklist — the fetch contract is recorded per build).
const VendoredVersion = "3.16.0"

//go:embed vendor/awesome
var vendorFS embed.FS

//go:embed assets
var assetsFS embed.FS

// vendorDir is the embed root inside vendorFS.
const vendorDir = "vendor/awesome"

// manifest mirrors the vendored webpack manifest (asset name → hashed file).
type manifest struct {
	MainJS  string `json:"main.js"`
	MainCSS string `json:"main.css"`
}

// ShellAssets resolves the vendored shell's hashed entrypoints (main JS/CSS).
func ShellAssets() (js, css string, err error) {
	raw, err := vendorFS.ReadFile(path.Join(vendorDir, "manifest.json"))
	if err != nil {
		return "", "", fmt.Errorf("reports: vendored manifest missing: %w", err)
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", "", fmt.Errorf("reports: vendored manifest invalid: %w", err)
	}
	if m.MainJS == "" || m.MainCSS == "" {
		return "", "", fmt.Errorf("reports: vendored manifest lacks main.js/main.css")
	}
	return m.MainJS, m.MainCSS, nil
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
