package server_test

import (
	"encoding/binary"
	"hash/crc32"
	"math"
	"net/http"
	"testing"
)

// le is a little-endian zip record under construction.
type le []byte

func (b *le) u16(v uint16) { *b = binary.LittleEndian.AppendUint16(*b, v) }
func (b *le) u32(v uint32) { *b = binary.LittleEndian.AppendUint32(*b, v) }

// u16len and u32len append a record field's WIDTH: the length of this
// fixture's own name, extra record and archive, each a handful of bytes
// against the field's range.
func (b *le) u16len(n int) { b.u16(uint16(n)) } //nolint:gosec // G115: this fixture's own string length, a few bytes against 64 KiB (fix-lint-gosec, R-LG-1)
func (b *le) u32len(n int) { b.u32(uint32(n)) } //nolint:gosec // G115: this fixture's own archive size, a few hundred bytes against 4 GiB (fix-lint-gosec, R-LG-1)
func (b *le) u64(v uint64) { *b = binary.LittleEndian.AppendUint64(*b, v) }
func (b *le) raw(p []byte) { *b = append(*b, p...) }

// claimedSizeZip builds a one-entry STORED archive whose headers
// CLAIM an uncompressed size of claimed bytes for content, through a
// zip64 extended information record (the 0xFFFFFFFF sizes of both
// headers are read from it; the compressed size there is honest). The
// per-file cap reads the CLAIM before a byte is decompressed, so this
// is the shape that reaches it.
func claimedSizeZip(name string, content []byte, claimed uint64) []byte {
	var extra le
	extra.u16(0x0001)               // zip64 extended information
	extra.u16(16)                   // 8 bytes + 8 bytes
	extra.u64(claimed)              // uncompressed size: the claim
	extra.u64(uint64(len(content))) // compressed size: honest
	crc := crc32.ChecksumIEEE(content)

	var z le
	// Local file header.
	z.u32(0x04034b50)
	z.u16(45) // version needed: 4.5, the zip64 reader
	z.u16(0)  // flags
	z.u16(0)  // method: stored
	z.u16(0)  // mod time
	z.u16(0)  // mod date
	z.u32(crc)
	z.u32(math.MaxUint32) // sizes: maxed out, read from the extra record
	z.u32(math.MaxUint32)
	z.u16len(len(name))
	z.u16len(len(extra))
	z.raw([]byte(name))
	z.raw(extra)
	z.raw(content)
	offset := len(z)

	// Central directory header.
	var cd le
	cd.u32(0x02014b50)
	cd.u16(45) // made by
	cd.u16(45) // needed
	cd.u16(0)  // flags
	cd.u16(0)  // method
	cd.u16(0)  // mod time
	cd.u16(0)  // mod date
	cd.u32(crc)
	cd.u32(math.MaxUint32) // sizes: maxed out, read from the extra record
	cd.u32(math.MaxUint32)
	cd.u16len(len(name))
	cd.u16len(len(extra))
	cd.u16(0) // comment
	cd.u16(0) // disk start
	cd.u16(0) // internal attrs
	cd.u32(0) // external attrs
	cd.u32(0) // local header offset
	cd.raw([]byte(name))
	cd.raw(extra)
	z.raw(cd)

	// End of central directory.
	z.u32(0x06054b50)
	z.u16(0) // disk
	z.u16(0) // the central directory's disk
	z.u16(1) // entries on this disk
	z.u16(1) // entries
	z.u32len(len(cd))
	z.u32len(offset)
	z.u16(0)
	return z
}

// TestZipClaimedSizeAboveMaxInt64Refused (fix-lint-gosec, oracle M-G2):
// a zip entry CLAIMING an uncompressed size above math.MaxInt64 is
// refused by the per-file cap (413 file-too-large): the cap compares
// the claim in uint64. Before the fix the claim converted negative
// through int64 and passed the cap, and the entry then fell to the
// reader's unexpected EOF (400 bad-zip) instead of the cap's refusal.
func TestZipClaimedSizeAboveMaxInt64Refused(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	archive := claimedSizeZip("a.bin", []byte("hello"), 1<<63)
	resp, body := e.postZip(t, "/api/v1/projects/caps/uploads", archive,
		map[string]string{"X-Testrun-Ref": "cap#5"})
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("claimed-size zip = %d, want 413: %v", resp.StatusCode, body)
	}
	if body["error"] != "file-too-large" {
		t.Fatalf("error code = %v, want file-too-large", body["error"])
	}
}

// TestZipClaimedSizeMaxInt64Refused: the largest claim a signed int64
// could hold is still a claim above any per-file cap, refused the same
// way (the comparison has no sign to flip).
func TestZipClaimedSizeMaxInt64Refused(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	archive := claimedSizeZip("a.bin", []byte("hello"), math.MaxInt64)
	resp, body := e.postZip(t, "/api/v1/projects/caps/uploads", archive,
		map[string]string{"X-Testrun-Ref": "cap#6"})
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("max-int64 claim zip = %d, want 413: %v", resp.StatusCode, body)
	}
	if body["error"] != "file-too-large" {
		t.Fatalf("error code = %v, want file-too-large", body["error"])
	}
}
