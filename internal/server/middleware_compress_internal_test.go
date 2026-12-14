package server

import (
	"bytes"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

// The scale audit (openspec scale-audit-generator, evidence F7) caught a
// silent mid-stream truncation: a chunked identity body whose reader
// emits a small first write then crosses the compression threshold made
// compressWriter.Write return the COMBINED buffer's byte count — n >
// len(p) — which stdlib io.Copy treats as errInvalidWrite ("invalid
// write result"), aborting the copy after the crossing chunk. Real
// shape: the API-plane attachment stream (video/mp4 is never
// compressible → identity lane; the decompress-on-get reader emits a
// 16-byte gzip header chunk first, then 32 KiB chunks) delivered 32,784
// of 82,130,847 bytes and error-logged "invalid write result".
//
// The law under test: an io.Writer wrapped around buffering must return
// len(p) on success for the WRITE IT WAS GIVEN — never the buffered
// total.
func TestCompressWriterChunkedIdentityCopyDeliversFullBody(t *testing.T) {
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "video/mp4") // identity lane: never compressible
	cw := &compressWriter{w: rec, forceIdentity: true}

	head := strings.Repeat("m", 16)             // the reader's small first chunk
	body := bytes.Repeat([]byte{0xA5}, 64*1024) // the crossing chunk
	src := io.MultiReader(strings.NewReader(head), bytes.NewReader(body))

	n, err := io.Copy(cw, src)
	if err != nil {
		t.Fatalf("io.Copy through compressWriter failed: %v (the pre-fix bug: invalid write result)", err)
	}
	if want := int64(len(head) + len(body)); n != want {
		t.Fatalf("io.Copy reported %d bytes, want %d", n, want)
	}
	cw.close()
	if got := rec.Body.Len(); got != len(head)+len(body) {
		t.Fatalf("delivered body = %d bytes, want %d (silent truncation)", got, len(head)+len(body))
	}
}

// The gzip lane has the same law: the threshold-crossing write must
// report len(p), not the combined buffer length.
func TestCompressWriterChunkedGzipCopyDeliversFullBody(t *testing.T) {
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "application/json")
	cw := &compressWriter{w: rec} // gzip-accepting client

	head := strings.Repeat("j", 16)
	body := bytes.Repeat([]byte{0x7B}, 64*1024)
	src := io.MultiReader(strings.NewReader(head), bytes.NewReader(body))

	n, err := io.Copy(cw, src)
	if err != nil {
		t.Fatalf("io.Copy through compressWriter (gzip lane) failed: %v", err)
	}
	if want := int64(len(head) + len(body)); n != want {
		t.Fatalf("io.Copy reported %d bytes, want %d", n, want)
	}
	cw.close()
	if got := rec.Body.Len(); got == 0 || got >= len(head)+len(body) {
		t.Fatalf("gzip body = %d bytes (want a compressed, non-empty, smaller body)", got)
	}
}
