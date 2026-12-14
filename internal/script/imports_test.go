package script

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"strings"
	"testing"
)

// The vendored engine: the pinned QuickJS-WASM build (see
// engine/README.md for the reproducible recipe). The embed pins the
// artifact into the test binary; the checksum file pins it into the
// repo — a rebuild that drifts fails HERE (the vendor step's oracle).
//
//go:embed engine/quickjs-ng.wasm
var vendoredWasm []byte

//go:embed engine/quickjs-ng.wasm.sha256
var vendoredWasmChecksum []byte

// stubWASIAllowlist is the spec's stub set: the module's import
// section must be a SUBSET of these (the stub host implements exactly
// the allowed names; anything else fails closed at instantiation).
var stubWASIAllowlist = map[string]bool{
	"wasi_snapshot_preview1.clock_time_get":    true, // the constant clock
	"wasi_snapshot_preview1.random_get":        true, // the fixed-seed random
	"wasi_snapshot_preview1.fd_write":          true, // discarded
	"wasi_snapshot_preview1.proc_exit":         true, // traps
	"wasi_snapshot_preview1.args_get":          true,
	"wasi_snapshot_preview1.args_sizes_get":    true,
	"wasi_snapshot_preview1.environ_get":       true,
	"wasi_snapshot_preview1.environ_sizes_get": true,
	"wasi_snapshot_preview1.fd_close":          true, // EBADF
	"wasi_snapshot_preview1.fd_seek":           true, // ESPIPE/ENOSYS
	"wasi_snapshot_preview1.fd_fdstat_get":     true, // EBADF
	"wasi_snapshot_preview1.fd_prestat_get":    true, // EBADF (no preopens)
	"env.should_interrupt":                     true, // the named host import
}

func TestVendoredWasmChecksumPins(t *testing.T) {
	want := strings.Fields(string(vendoredWasmChecksum))
	if len(want) != 2 || want[1] != "quickjs-ng.wasm" {
		t.Fatalf("checksum file malformed: %q", string(vendoredWasmChecksum))
	}
	sum := sha256.Sum256(vendoredWasm)
	got := hex.EncodeToString(sum[:])
	if got != want[0] {
		t.Fatalf("vendored quickjs-ng.wasm drifted from its pin:\n got  %s\n want %s\n(rebuild with engine/build/build.sh and re-pin, then record the change)",
			got, want[0])
	}
}

// The parse-test contract: the module's EXACT import section parsed
// and asserted — imports ⊆ allowlist, ZERO path_*/sock_*/
// poll_oneoff, env.should_interrupt listed. This validates the
// stub-WASI ruling before any engine work: nothing the sandbox can
// reach opens a path, a socket or polls — no such import exists.
func TestVendoredWasmImportSectionWithinAllowlist(t *testing.T) {
	imports, err := ParseWasmImports(vendoredWasm)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(imports) == 0 {
		t.Fatal("no imports parsed — the vendored engine lost its import section?")
	}

	var sawInterrupt bool
	for _, imp := range imports {
		full := imp.Module + "." + imp.Field
		if !stubWASIAllowlist[full] {
			t.Errorf("import %s (%s) is OUTSIDE the stub-WASI allowlist", full, ImportKindName(imp.Kind))
		}
		switch {
		case strings.HasPrefix(imp.Field, "path_"):
			t.Errorf("forbidden path import: %s", full)
		case strings.HasPrefix(imp.Field, "sock_"):
			t.Errorf("forbidden socket import: %s", full)
		case imp.Field == "poll_oneoff":
			t.Errorf("forbidden poll_oneoff import: %s", full)
		}
		if full == "env.should_interrupt" {
			sawInterrupt = true
			if imp.Kind != 0 {
				t.Errorf("env.should_interrupt must be a func import, got %s", ImportKindName(imp.Kind))
			}
		}
	}
	if !sawInterrupt {
		t.Error("env.should_interrupt is NOT imported — the interrupt design's named host import is gone")
	}
}

// The parser itself: a hand-built module with a table, memory and
// global import, unknown-kind rejection, and drift detection on
// malformed sections.
func TestParseWasmImports(t *testing.T) {
	if _, err := ParseWasmImports(nil); err == nil {
		t.Fatal("nil input must error")
	}
	if _, err := ParseWasmImports([]byte("ELF\x00\x00\x00\x00")); err == nil {
		t.Fatal("non-wasm magic must error")
	}
	bad := append([]byte("\x00asm\x01\x00\x00\x00"), 2, 5, 99) // count 99 in 5 bytes
	if _, err := ParseWasmImports(bad); err == nil {
		t.Fatal("implausible import count must error")
	}

	// One well-formed import section: func (env.should_interrupt),
	// memory (env.memory), global (g.x).
	sec := append([]byte{}, 3) // count
	sec = append(sec, uleb("env")...)
	sec = append(sec, uleb("should_interrupt")...)
	sec = append(sec, 0x00, 0x00) // func, typeidx 0
	sec = append(sec, uleb("env")...)
	sec = append(sec, uleb("memory")...)
	sec = append(sec, 0x02, 0x01, 1, 16) // memory, max present, min 1, max 16
	sec = append(sec, uleb("g")...)
	sec = append(sec, uleb("x")...)
	sec = append(sec, 0x03, 0x7f, 0x01) // global i32 mutable
	imports, err := ParseWasmImports(wasmModule(2, sec))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(imports) != 3 {
		t.Fatalf("want 3 imports, got %d", len(imports))
	}
	if imports[0].Module != "env" || imports[0].Field != "should_interrupt" || imports[0].Kind != 0 {
		t.Fatalf("func import misparsed: %+v", imports[0])
	}
	if imports[1].Kind != 2 || imports[1].Field != "memory" {
		t.Fatalf("memory import misparsed: %+v", imports[1])
	}
	if imports[2].Kind != 3 || imports[2].Field != "x" {
		t.Fatalf("global import misparsed: %+v", imports[2])
	}

	// unknown-kind module: one import with kind 0x09
	secBad := append([]byte{1}, uleb("m")...)
	secBad = append(secBad, uleb("f")...)
	secBad = append(secBad, 0x09)
	if _, err := ParseWasmImports(wasmModule(2, secBad)); err == nil {
		t.Fatal("unknown import kind must error")
	}
}

func uleb(s string) []byte {
	var out []byte
	n := len(s)
	for {
		b := byte(n & 0x7f)
		n >>= 7
		if n != 0 {
			b |= 0x80
		}
		out = append(out, b)
		if n == 0 {
			break
		}
	}
	return append(out, s...)
}

// ulebSize encodes a plain ULEB128 integer (section sizes).
func ulebSize(n int) []byte {
	var out []byte
	for {
		b := byte(n & 0x7f)
		n >>= 7
		if n != 0 {
			b |= 0x80
		}
		out = append(out, b)
		if n == 0 {
			break
		}
	}
	return out
}

// wasmModule assembles magic+version+one section (id, payload).
func wasmModule(id byte, sec []byte) []byte {
	mod := []byte{0x00, 'a', 's', 'm', 1, 0, 0, 0}
	mod = append(mod, id)
	mod = append(mod, ulebSize(len(sec))...)
	return append(mod, sec...)
}

// The parse must consume the whole section — padding drift errors.
func TestParseWasmImportsDrift(t *testing.T) {
	sec := append([]byte{1}, uleb("env")...)
	sec = append(sec, uleb("should_interrupt")...)
	sec = append(sec, 0x00, 0x00, 0x42) // one trailing garbage byte
	if _, err := ParseWasmImports(wasmModule(2, sec)); err == nil {
		t.Fatal("trailing bytes in the import section must error")
	}
	// sanity: the same section without the drift parses
	clean := append([]byte{}, sec[:len(sec)-1]...)
	if _, err := ParseWasmImports(wasmModule(2, clean)); err != nil {
		t.Fatalf("clean module must parse: %v", err)
	}
}

// TestParseWasmImportsRefusesOverrunSizes pins the two overrun guards of
// ParseWasmImports and readName, each compared in uint64 BEFORE the conversion
// to int (fix-lint-gosec, R-LG-1, oracle M-G2): a section size or a name
// length above MaxInt64 would convert negative, and on a 32-bit int a size
// above 2^32 would convert to its low word and slip past an int comparison.
// The uint64 comparison refuses every such value. GREEN at HEAD as well on
// this 64-bit host (the old `end < pos` clause caught the negative wrap), so
// the crafted input does not pass before: the mutant that drops a guard is
// the oracle (the slice then panics).
func TestParseWasmImportsRefusesOverrunSizes(t *testing.T) {
	// ulebAboveMaxInt64 is the ULEB128 encoding of 1<<63 (ten bytes).
	ulebAboveMaxInt64 := []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}
	head := []byte("\x00asm\x01\x00\x00\x00")

	// (a) a section size above MaxInt64, on the top-level walk
	mod := append(append([]byte{}, head...), 2)
	mod = append(mod, ulebAboveMaxInt64...)
	if _, err := ParseWasmImports(mod); err == nil || !strings.Contains(err.Error(), "overruns the binary") {
		t.Fatalf("a section size above MaxInt64 must be refused as an overrun, got %v", err)
	}
	// (b) a section size one past the binary's end
	mod = append(append([]byte{}, head...), 2, 3, 0x01)
	if _, err := ParseWasmImports(mod); err == nil || !strings.Contains(err.Error(), "overruns the binary") {
		t.Fatalf("a section size past the binary must be refused as an overrun, got %v", err)
	}
	// (c) a name length above MaxInt64, inside an import section (count 1)
	sec := append([]byte{1}, ulebAboveMaxInt64...)
	if _, err := ParseWasmImports(wasmModule(2, sec)); err == nil || !strings.Contains(err.Error(), "overruns the section") {
		t.Fatalf("a name length above MaxInt64 must be refused as an overrun, got %v", err)
	}
	// (d) a name length one past the section's end: length 5, two bytes present
	sec = append([]byte{1}, 5, 'e', 'n')
	if _, err := ParseWasmImports(wasmModule(2, sec)); err == nil || !strings.Contains(err.Error(), "overruns the section") {
		t.Fatalf("a name length past the section must be refused as an overrun, got %v", err)
	}
}
