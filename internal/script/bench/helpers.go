package main

// helpers.go — the bench's small utilities: locating the vendored
// engine and the reference script, the 64KB padded script (the code
// cap the purity comparison measures against), and the report's
// provenance helpers.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
)

// findWasm locates the vendored engine by walking up from the
// working directory.
func findWasm() (string, error) {
	for dir, err := os.Getwd(); err == nil; dir = filepath.Dir(dir) {
		p := filepath.Join(dir, "internal", "script", "engine", "quickjs-ng.wasm")
		if _, serr := os.Stat(p); serr == nil {
			return p, nil
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	return "", fmt.Errorf("vendored engine not found: walk up from %s for internal/script/engine/quickjs-ng.wasm", mustCwd())
}

// padScript pads the reference script to the target size with
// deterministic, EXECUTED top-level code (var decls carrying regex
// literals, object literals and function expressions — real parse +
// compile + setup cost per eval, not comment filler).
func padScript(ref string, target int) string {
	if len(ref) >= target {
		return ref
	}
	var b strings.Builder
	b.WriteString(ref)
	b.WriteString("\n\n// -- deterministic padding to the 64KB code cap (the comparison's\n//    controlled variable: the same workload, the cap's size) --\n")
	i := 0
	for b.Len() < target-220 {
		fmt.Fprintf(&b,
			"var pad%d = { name: 'shape-%d', re%d: /(?:node_modules|site-packages)[\\\\/][a-z@][a-z0-9@/._-]*[\\\\/]%d+\\\\.[0-9]+\\\\.[0-9]+/gi, parts: ['a%d','b%d','c%d'], fold: function (x) { return String(x).replace(/[\\d:]+/g, '').toLowerCase(); }, weight: %d };\n",
			i, i, i, i, i, i, i, 1+i%7)
		i++
	}
	s := b.String()
	if len(s) > target { // trim the last line if it overshot
		cut := strings.LastIndex(s, "\n")
		s = s[:cut]
	}
	return s
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// wazeroVersion reads the resolved wazero version from the module
// build info (the spike module pins it; the master's landing pins it
// in the main go.mod).
func wazeroVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range bi.Deps {
			if dep.Path == "github.com/tetratelabs/wazero" {
				return dep.Version
			}
		}
	}
	return "unknown"
}
