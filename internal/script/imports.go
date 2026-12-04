// Package script hosts the JS detector engine surface: the vendored
// QuickJS-WASM module, its import-section contract, and (with the
// runtime tasks) the stub-WASI host and the purity API.
//
// This file is the import-section parser — pure stdlib, no WASM
// runtime needed. The vendored module's imports are asserted against
// the stub-WASI allowlist (the parse-test contract of the change:
// imports ⊆ allowlist, zero path_*/sock_*/poll_oneoff, the named
// env.should_interrupt listed) BEFORE any engine work runs.
package script

import (
	"encoding/binary"
	"errors"
	"fmt"
	"unicode/utf8"
)

// WasmImport is one entry of a WASM module's import section.
type WasmImport struct {
	Module string
	Field  string
	Kind   byte // 0 func, 1 table, 2 memory, 3 global, 4 tag
}

// ImportKindName renders the kind byte for diagnostics.
func ImportKindName(kind byte) string {
	switch kind {
	case 0:
		return "func"
	case 1:
		return "table"
	case 2:
		return "memory"
	case 3:
		return "global"
	case 4:
		return "tag"
	default:
		return fmt.Sprintf("kind-%d", kind)
	}
}

// ParseWasmImports returns the import section of a WASM binary. It
// walks the section headers and decodes section 2 only; a malformed
// input errors out with the offset, never panics.
func ParseWasmImports(data []byte) ([]WasmImport, error) {
	if len(data) < 8 {
		return nil, errors.New("script: truncated wasm header")
	}
	if string(data[0:4]) != "\x00asm" {
		return nil, errors.New("script: bad wasm magic")
	}
	if binary.LittleEndian.Uint32(data[4:8]) != 1 {
		return nil, errors.New("script: unsupported wasm version")
	}
	pos := 8
	var imports []WasmImport
	for pos < len(data) {
		if pos >= len(data) {
			return nil, fmt.Errorf("script: section header at %d out of range", pos)
		}
		id := data[pos]
		pos++
		size, n, err := readULEB(data, pos)
		if err != nil {
			return nil, fmt.Errorf("script: section %d size: %w", id, err)
		}
		pos += n
		// The overrun check in uint64, before the conversion: a size above
		// MaxInt64 would convert negative (fix-lint-gosec, R-LG-1, oracle M-G2:
		// TestParseWasmImportsRefusesOverrunSizes).
		if size > uint64(len(data)-pos) { //nolint:gosec // G115: len(data)-pos is non-negative (pos is at most len(data) once the ULEB read returned), so the int fits uint64 (fix-lint-gosec, R-LG-1)
			return nil, fmt.Errorf("script: section %d (size %d) overruns the binary at %d", id, size, pos)
		}
		end := pos + int(size) //nolint:gosec // G115: size is bounded by the guard on the line above (at most len(data)-pos), so it fits int (fix-lint-gosec, R-LG-1)
		if id == 2 {           // import section
			imports, err = parseImportSection(data[pos:end])
			if err != nil {
				return nil, err
			}
		}
		pos = end
	}
	return imports, nil
}

func parseImportSection(sec []byte) ([]WasmImport, error) {
	pos := 0
	count, n, err := readULEB(sec, pos)
	if err != nil {
		return nil, fmt.Errorf("script: import vector count: %w", err)
	}
	pos += n
	if count > uint64(len(sec)) { // each import is at least 5 bytes; cheap sanity
		return nil, fmt.Errorf("script: implausible import count %d", count)
	}
	imports := make([]WasmImport, 0, count)
	for i := uint64(0); i < count; i++ {
		mod, n, err := readName(sec, pos)
		if err != nil {
			return nil, fmt.Errorf("script: import %d module name: %w", i, err)
		}
		pos += n
		field, n, err := readName(sec, pos)
		if err != nil {
			return nil, fmt.Errorf("script: import %d field name: %w", i, err)
		}
		pos += n
		if pos >= len(sec) {
			return nil, fmt.Errorf("script: import %d kind byte missing", i)
		}
		kind := sec[pos]
		pos++
		switch kind {
		case 0: // func: type index
			if _, n, err = readULEB(sec, pos); err != nil {
				return nil, fmt.Errorf("script: import %d type index: %w", i, err)
			}
			pos += n
		case 1: // table: reftype + limits
			pos++ // reference type byte
			n, err = skipLimits(sec, pos)
			if err != nil {
				return nil, fmt.Errorf("script: import %d table limits: %w", i, err)
			}
			pos += n
		case 2: // memory: limits
			n, err = skipLimits(sec, pos)
			if err != nil {
				return nil, fmt.Errorf("script: import %d memory limits: %w", i, err)
			}
			pos += n
		case 3: // global: value type + mutability
			pos += 2
		case 4: // tag: attribute + type index
			if _, n, err = readULEB(sec, pos); err != nil {
				return nil, fmt.Errorf("script: import %d tag attribute: %w", i, err)
			}
			pos += n
			if _, n, err = readULEB(sec, pos); err != nil {
				return nil, fmt.Errorf("script: import %d tag type index: %w", i, err)
			}
			pos += n
		default:
			return nil, fmt.Errorf("script: import %d has unknown kind %d", i, kind)
		}
		imports = append(imports, WasmImport{Module: mod, Field: field, Kind: kind})
	}
	if pos != len(sec) {
		return nil, fmt.Errorf("script: import section parse drifted: %d bytes of %d", pos, len(sec))
	}
	return imports, nil
}

// skipLimits skips a limits entry (flags + min [+ max]) and returns
// the bytes consumed.
func skipLimits(b []byte, pos int) (int, error) {
	start := pos
	if pos >= len(b) {
		return 0, errors.New("script: limits flags missing")
	}
	flags := b[pos]
	pos++
	_, n, err := readULEB(b, pos)
	if err != nil {
		return 0, fmt.Errorf("script: limits min: %w", err)
	}
	pos += n
	if flags&0x01 != 0 { // max present
		_, n, err = readULEB(b, pos)
		if err != nil {
			return 0, fmt.Errorf("script: limits max: %w", err)
		}
		pos += n
	}
	return pos - start, nil
}

func readName(b []byte, pos int) (string, int, error) {
	l, n, err := readULEB(b, pos)
	if err != nil {
		return "", 0, fmt.Errorf("script: name length: %w", err)
	}
	start := pos + n
	// The same guard, in uint64 (fix-lint-gosec, R-LG-1).
	if l > uint64(len(b)-start) { //nolint:gosec // G115: len(b)-start is non-negative (start is pos plus the ULEB length, at most len(b)), so the int fits uint64 (fix-lint-gosec, R-LG-1)
		return "", 0, fmt.Errorf("script: name of length %d overruns the section at %d", l, start)
	}
	end := start + int(l) //nolint:gosec // G115: l is bounded by the guard on the line above (at most len(b)-start), so it fits int (fix-lint-gosec, R-LG-1)
	s := string(b[start:end])
	if !utf8.ValidString(s) {
		return "", 0, errors.New("script: import name is not valid UTF-8")
	}
	return s, end - pos, nil
}

func readULEB(b []byte, pos int) (uint64, int, error) {
	var v uint64
	var shift uint
	start := pos
	for {
		if pos >= len(b) {
			return 0, 0, errors.New("script: truncated ULEB128")
		}
		if shift >= 64 {
			return 0, 0, errors.New("script: ULEB128 overflow")
		}
		c := b[pos]
		pos++
		v |= uint64(c&0x7f) << shift
		if c&0x80 == 0 {
			return v, pos - start, nil
		}
		shift += 7
	}
}
