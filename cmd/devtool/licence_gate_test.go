package main

// licence_gate_test.go — THE PIN of the licence gate's NAME-level exception
// (openspec fix-licence-notice-hardening, design §5 G1; the owner's ruling of
// 2026-12-16 on elkjs). The pnpm leg of `just _sec-licenses` is a Python block
// inside the justfile — the allowlists' one home — and this test reads it AS
// SHIPPED: cut from the justfile text between its two anchor lines and dedented
// as `just` hands it to Python (a uniform re-indentation of the recipe changes
// nothing; an anchor not found reds the pin by name, fail-closed), then run on
// inventories in pnpm's own JSON shape (`pnpm licenses list --json`: an object
// keyed by licence string, each holding its packages with `versions`, a list —
// there is no `version` key). The pin never copies the allowlists: a widened
// ALLOWED or a name-only exception reds here and in the same gate `just security
// licenses` runs.
//
// THE NAMED MUTANTS (design §5): M-G1 elkjs under GPL-3.0-or-later reds naming
// it; M-G2 elkjs under Unknown reds; M-G3 another package under the EPL string
// reds (the string stays closed); the red line names the version (elkjs@0.12.2,
// never @?); the ALLOWED literal is the committed fifteen strings.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// justfile is the repository's, relative to this package's directory (go
// test's working directory).
const justfile = "../../justfile"

// The pnpm leg's anchors: the line `just` runs Python with (the heredoc's
// opening) and the heredoc's closing word, both compared after trimming.
const (
	licenceLegOpen  = `python3 - "$TMPDIR/pnpm-licenses.json" <<'PY'`
	licenceLegClose = "PY"
)

// licenceLeg cuts the pnpm leg's Python block out of the justfile text,
// dedented as `just` hands it to Python (the recipe's indentation — the
// anchor's — stripped from every line).
func licenceLeg(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(justfile)
	if err != nil {
		t.Fatalf("the justfile is gone: %v", err)
	}
	lines := strings.Split(string(raw), "\n")
	start, end := -1, -1
	for i, line := range lines {
		switch trimmed := strings.TrimSpace(line); {
		case start < 0 && trimmed == licenceLegOpen:
			start = i
		case start >= 0 && trimmed == licenceLegClose:
			end = i
		}
		if start >= 0 && end >= 0 {
			break
		}
	}
	if start < 0 {
		t.Fatalf("the pnpm leg's opening anchor %q is not in the justfile — the pin reads the block AS SHIPPED; a moved or renamed anchor reds by name (fail-closed)", licenceLegOpen)
	}
	if end < 0 {
		t.Fatalf("the pnpm leg's closing anchor %q is not in the justfile after its opening one — the pin reads the block AS SHIPPED (fail-closed)", licenceLegClose)
	}
	indent := lines[start][:len(lines[start])-len(strings.TrimLeft(lines[start], " \t"))]
	block := make([]string, 0, end-start-1)
	for _, line := range lines[start+1 : end] {
		block = append(block, strings.TrimPrefix(line, indent))
	}
	return strings.Join(block, "\n") + "\n"
}

// runLicenceLeg runs the block on one inventory file: python3 - <file>, the
// block on stdin, exactly as the recipe hands it over.
func runLicenceLeg(t *testing.T, block, inventory string) (stdout, stderr string, exitErr error) {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skipf("licence gate pin: python3 is not on PATH (%v); the gate itself needs python3 already", err)
	}
	file := filepath.Join(t.TempDir(), "pnpm-licenses.json")
	if err := os.WriteFile(file, []byte(inventory), 0o600); err != nil {
		t.Fatalf("write the inventory: %v", err)
	}
	cmd := exec.Command(py, "-", file) //nolint:gosec // G204: python3 from PATH on a fixed argv; the inventory is this test's own, under t.TempDir()
	cmd.Stdin = strings.NewReader(block)
	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	exitErr = cmd.Run()
	return out.String(), errb.String(), exitErr
}

// pkg is one package of an inventory: its name and its versions, comma-joined
// (pnpm groups a package's installed versions under one entry).
type pkg [2]string

// inventory builds pnpm's shape — each licence string → its packages, every
// package carrying `versions` (a list) and the group's string as `license`.
func inventory(groups map[string][]pkg) string {
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("{")
	for i, lic := range keys {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "%q: [", lic)
		for j, p := range groups[lic] {
			if j > 0 {
				b.WriteString(",")
			}
			versions := strings.Split(p[1], ",")
			for v, ver := range versions {
				versions[v] = fmt.Sprintf("%q", ver)
			}
			fmt.Fprintf(&b, `{"name": %q, "versions": [%s], "paths": [%q], "license": %q, "homepage": "https://example.test"}`,
				p[0], strings.Join(versions, ","), "/web/node_modules/.pnpm/"+p[0]+"@"+versions[0]+"/node_modules/"+p[0], lic)
		}
		b.WriteString("]")
	}
	b.WriteString("}")
	return b.String()
}

const eplString = "EPL-2.0 OR GPL-3.0-or-later"

// TestLicenceGateLegAdmitsTheNamedLicence runs the leg AS SHIPPED on the real
// shape (green) and on each named mutant (red, naming the package, the version
// and the string — and never a package that is admitted).
func TestLicenceGateLegAdmitsTheNamedLicence(t *testing.T) {
	block := licenceLeg(t)

	green := func(t *testing.T, inv string) {
		t.Helper()
		stdout, stderr, err := runLicenceLeg(t, block, inv)
		if err != nil {
			t.Fatalf("the gate reds an admitted inventory: %v\n%s", err, stderr)
		}
		if !strings.Contains(stdout, "web dependency licenses within the allowlist") {
			t.Errorf("the gate's green line is missing: stdout %q", stdout)
		}
	}
	red := func(t *testing.T, inv, wantLine string, notNamed ...string) {
		t.Helper()
		stdout, stderr, err := runLicenceLeg(t, block, inv)
		if err == nil {
			t.Fatalf("the gate let %q through (stdout %q)", wantLine, stdout)
		}
		if !strings.Contains(stderr, wantLine) {
			t.Errorf("the red line does not name %q:\n%s", wantLine, stderr)
		}
		for _, n := range notNamed {
			if strings.Contains(stderr, n) {
				t.Errorf("the red line names %q, which is admitted:\n%s", n, stderr)
			}
		}
	}

	t.Run("the real shape is green: elkjs under the EPL string, khroma under Unknown, the rest allowlisted", func(t *testing.T) {
		green(t, inventory(map[string][]pkg{
			eplString: {{"elkjs", "0.12.2"}},
			"Unknown": {{"khroma", "2.1.0"}},
			"MIT":     {{"dompurify", "3.5.1"}, {"vue", "3.5.13"}},
		}))
	})

	t.Run("M-G1 elkjs under GPL-3.0-or-later alone reds, naming elkjs@0.12.2 and the string", func(t *testing.T) {
		red(t, inventory(map[string][]pkg{
			"GPL-3.0-or-later": {{"elkjs", "0.12.2"}},
			"Unknown":          {{"khroma", "2.1.0"}},
			"MIT":              {{"dompurify", "3.5.1"}},
		}), "elkjs@0.12.2: GPL-3.0-or-later", "khroma@")
	})

	t.Run("M-G2 elkjs under Unknown reds beside khroma, which Unknown admits", func(t *testing.T) {
		red(t, inventory(map[string][]pkg{
			"Unknown": {{"elkjs", "0.12.2"}, {"khroma", "2.1.0"}},
			"MIT":     {{"dompurify", "3.5.1"}},
		}), "elkjs@0.12.2: Unknown", "khroma@")
	})

	t.Run("M-G3 another package under the EPL string reds — the string stays closed", func(t *testing.T) {
		red(t, inventory(map[string][]pkg{
			eplString: {{"elkjs", "0.12.2"}, {"dompurify", "3.5.1"}},
			"Unknown": {{"khroma", "2.1.0"}},
		}), "dompurify@3.5.1: EPL-2.0 OR GPL-3.0-or-later", "elkjs@")
	})

	t.Run("the khroma exception under another non-allowlisted string reds too", func(t *testing.T) {
		red(t, inventory(map[string][]pkg{
			eplString:          {{"elkjs", "0.12.2"}},
			"Unicode-DFS-2016": {{"khroma", "2.1.0"}},
		}), "khroma@2.1.0: Unicode-DFS-2016", "elkjs@")
	})

	t.Run("khroma declaring MIT is green through ALLOWED, the exception unneeded", func(t *testing.T) {
		green(t, inventory(map[string][]pkg{
			eplString: {{"elkjs", "0.12.2"}},
			"MIT":     {{"khroma", "2.1.0"}, {"dompurify", "3.5.1"}},
		}))
	})

	t.Run("the red line joins the package's versions", func(t *testing.T) {
		red(t, inventory(map[string][]pkg{
			"GPL-3.0-or-later": {{"elkjs", "0.9.3,0.12.2"}},
			"Unknown":          {{"khroma", "2.1.0"}},
		}), "elkjs@0.9.3,0.12.2: GPL-3.0-or-later")
	})
}

// TestLicenceGateAllowlistIsTheCommittedFifteen reads the ALLOWED literal out
// of the leg AS SHIPPED: fifteen strings, neither the EPL string nor pnpm's
// Unknown among them (the exception names its string; the allowlist never
// widens for it).
func TestLicenceGateAllowlistIsTheCommittedFifteen(t *testing.T) {
	block := licenceLeg(t)
	m := regexp.MustCompile(`(?s)ALLOWED\s*=\s*\{(.*?)\}`).FindStringSubmatch(block)
	if m == nil {
		t.Fatalf("the ALLOWED literal is not in the pnpm leg AS SHIPPED:\n%s", block)
	}
	var got []string
	for _, s := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(m[1], -1) {
		got = append(got, s[1])
	}
	want := []string{
		"MIT", "MIT-0", "ISC", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause",
		"BSD", "0BSD", "Unlicense", "CC0-1.0", "BlueOak-1.0.0", "PSF-2.0",
		"OFL-1.1", "MPL-2.0", "(MPL-2.0 OR Apache-2.0)",
	}
	sort.Strings(got)
	sort.Strings(want)
	if len(got) != 15 || strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("ALLOWED is not the committed fifteen:\n got %q\nwant %q", got, want)
	}
	for _, closed := range []string{eplString, "Unknown"} {
		if strings.Contains(m[1], `"`+closed+`"`) {
			t.Errorf("ALLOWED carries %q — the exception names its string; the allowlist stays closed for it", closed)
		}
	}
}
