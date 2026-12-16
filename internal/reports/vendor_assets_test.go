package reports

import (
	"strings"
	"testing"
)

// P2 (openspec update-vendored-allure-report): ShellAssets requires main.js
// and treats main.css as optional — served when the manifest carries one,
// never an error when it does not. The tip's own shape (both demanded) is
// the mutant M2: the 3.34.1 tree, whose manifest carries no main.css (its
// CSS is injected at run time by the style-loader), fails to boot under it —
// the first red of the re-vendor.
func TestShellAssetsMainJSRequiredCSSOptional(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, manifest, js, css, err string
	}{
		{"the 3.34.1 shape: main.js alone", `{"main.js":"app-1.js","7101-js":"7101-x.js"}`, "app-1.js", "", ""},
		{"a build with a stylesheet", `{"main.js":"app-1.js","main.css":"styles-1.css"}`, "app-1.js", "styles-1.css", ""},
		{"no main.js", `{"main.css":"styles-1.css"}`, "", "", "lacks main.js"},
		{"empty manifest", `{}`, "", "", "lacks main.js"},
		{"not an object", `[]`, "", "", "invalid"},
		{"a value that is not a file name", `{"main.js":7}`, "", "", "invalid"},
	} {
		entries, err := parseManifest([]byte(tc.manifest))
		if tc.err == "invalid" {
			if err == nil {
				t.Errorf("%s: an invalid manifest parsed", tc.name)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: parse: %v", tc.name, err)
			continue
		}
		js, css, err := shellAssets(entries)
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%s: err = %v, want one naming %q", tc.name, err, tc.err)
			}
			continue
		}
		if err != nil || js != tc.js || css != tc.css {
			t.Errorf("%s: ShellAssets = %q, %q, %v; want %q, %q, nil", tc.name, js, css, err, tc.js, tc.css)
		}
	}

	// The vendored tree itself: main.js resolves, and the 3.34.1 manifest
	// carries no main.css — its absence is no error (M2 reds here).
	js, css, err := ShellAssets()
	if err != nil {
		t.Fatalf("ShellAssets on the vendored 3.34.1 tree: %v (a manifest without main.css must not be an error)", err)
	}
	if !strings.HasPrefix(js, "app-") || !strings.HasSuffix(js, ".js") {
		t.Errorf("main.js = %q, want the manifest's hashed app bundle", js)
	}
	if css != "" {
		t.Errorf("main.css = %q, want none: the 3.34.1 manifest carries no stylesheet file", css)
	}
	if _, _, ok := VendoredFile(js); !ok {
		t.Errorf("the manifest's main.js %s is not in the vendored tree", js)
	}
}
