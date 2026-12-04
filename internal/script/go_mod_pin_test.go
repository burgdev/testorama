package script

// go_mod_pin_test.go — THE DECISION RECORD'S MODULE PIN (openspec
// add-js-detector-runtime, the spike gate): wazero MISSED the floor and
// never entered the root module — the spike's nested bench module
// carried it (design.md's THE SPIKE RECORD); the armed fallback's
// engine, goja (+ regexp2's MatchTimeout), is what production links.
// An engine entering or leaving the root go.mod is a deliberate decision
// (an engine bump IS a regrouping), never a dependency drift: this pin
// fails the day wazero slips into the root module or the bench module
// loses the arm it exists to measure.

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestWazeroStaysOutOfTheRootModule(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		b, err := os.ReadFile(path) //nolint:gosec // G304: the test's own repository files: go.mod and go.sum of this module, constant relative paths (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// the module directive lines only (`\t<module> <version>`), never comments
	require := func(path string) map[string]bool {
		t.Helper()
		out := map[string]bool{}
		for _, line := range strings.Split(read(path), "\n") {
			m := regexp.MustCompile(`^\s*(github\.com/\S+|golang\.org/\S+|google\.golang\.org/\S+)\s+v`).FindStringSubmatch(line)
			if m != nil {
				out[m[1]] = true
			}
		}
		return out
	}
	root := require("../../go.mod")
	bench := require("bench/go.mod")
	for _, dep := range []string{"github.com/dop251/goja", "github.com/dlclark/regexp2/v2"} {
		if !root[dep] {
			t.Errorf("the root module must link the armed fallback's engine %s (the owner's call on the spike's numbers)", dep)
		}
	}
	if root["github.com/tetratelabs/wazero"] {
		t.Error("wazero entered the root go.mod: it MISSED the floor and stays in the spike's nested bench module — a wasm engine in production is a new decision, not a drift")
	}
	if !bench["github.com/tetratelabs/wazero"] || !bench["github.com/dop251/goja"] {
		t.Error("the spike's nested bench module carries BOTH arms it measured (wazero + goja): `just bench-js` must keep answering the owner's numbers on demand")
	}
}
