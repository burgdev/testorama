// it_security_fuzz_test.go — the upload/tus header fuzz targets (openspec
// add-security-gates task 5.3): the untrusted header surfaces of the
// upload lanes. sanitizeUploadName reduces a CLIENT-SUPPLIED filename
// (multipart part or zip entry) to a safe relative path — the fuzz law
// is the containment invariant itself (never empty, never absolute, no
// ".." segment). The tus Upload-Metadata header is parsed by the tusd
// protocol layer — the target pins the round-trip (parse → serialize →
// parse is stable) and that no header shape panics the parser our
// wrapper hands client bytes to (crashers here are tusd bugs to report
// upstream, with the input under testdata/fuzz per the spec).
//
// Run time-boxed: just _sec-fuzz; focused:
//
//	just testf FuzzSanitizeUploadName ./internal/server -fuzz FuzzSanitizeUploadName
package server

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/tus/tusd/v2/pkg/handler"
)

// b64 seeds helper (the matrix tests' b64 lives in the external package).
func b64Seed(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// FuzzSanitizeUploadName — the filename reduction law: whatever a client
// names its upload, the result is a safe relative path.
func FuzzSanitizeUploadName(f *testing.F) {
	for _, s := range []string{
		"screenshot.png", "logs/2024/run.log", "..\\..\\windows\\evil.exe",
		"../../etc/passwd", "/abs/path", "a/./b/../c", "...", ".", "..",
		"\x00\x01", strings.Repeat("a/", 128) + "b", "  spaced  .png ",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, name string) {
		out := sanitizeUploadName(name)
		if out == "" {
			t.Fatalf("sanitizeUploadName(%q) is empty (an unnamed upload must default, not vanish)", name)
		}
		if strings.HasPrefix(out, "/") || strings.HasPrefix(out, "\\") {
			t.Fatalf("sanitizeUploadName(%q) = %q (absolute)", name, out)
		}
		for _, seg := range strings.Split(out, "/") {
			if seg == ".." || seg == "." {
				t.Fatalf("sanitizeUploadName(%q) = %q (dot segment survives)", name, out)
			}
		}
	})
}

// FuzzTUSMetadataHeader — the tusd Upload-Metadata parser over hostile
// header values: no panic, and everything it accepts serializes and
// re-parses to the same map (the wrapper re-injects bindings through
// SerializeMetadataHeader at creation — a lossy round-trip would drop
// the tenancy binding or the checksum).
func FuzzTUSMetadataHeader(f *testing.F) {
	for _, s := range []string{
		"filename " + b64Seed([]byte("run.log")),
		"filename " + b64Seed([]byte("a b c.png")) + ",mime " + b64Seed([]byte("image/png")),
		"filename", "filename ", "filename !not-b64!",
		" , , ", "", "a,,b", "key " + strings.Repeat("A", 512),
		"sha256 " + b64Seed([]byte("0123456789abcdef")),
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, header string) {
		meta := handler.ParseMetadataHeader(header)
		ser := handler.SerializeMetadataHeader(meta)
		again := handler.ParseMetadataHeader(ser)
		if len(again) != len(meta) {
			t.Fatalf("Upload-Metadata round-trip changed the map: %q → %q (%d → %d entries)",
				header, ser, len(meta), len(again))
		}
		for k, v := range meta {
			if again[k] != v {
				t.Fatalf("Upload-Metadata round-trip changed %q: %q → %q (serialized %q)",
					k, v, again[k], ser)
			}
		}
	})
}
