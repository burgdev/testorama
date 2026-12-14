// content.go — the storage-layer content codec (add-storage-v2).
//
// steps_json stores zstd frames (a BLOB under SQLite's TEXT affinity;
// BYTEA on Postgres after 00043's ALTER): JSON step trees compress
// 5-10x and are read only on detail fetch / compare digest. The codec
// is MAGIC-PREFIX TRANSPARENT: legacy plain-JSON bytes (rows written
// before this change, or mid-window while the Migrate backfill is
// pending) pass through untouched, so every reader tolerates both
// shapes without a schema flag.
//
// Encoding is deterministic for a given library build (same input,
// same level → same bytes): live-computed body digests over the
// COMPRESSED bytes (internal/triage digestFields) keep their equality
// semantics — identical step trees digest identically.
package db

import (
	"github.com/klauspost/compress/zstd"
)

// zstdMagic is the frame header every valid stream starts with.
var zstdMagic = []byte{0x28, 0xb5, 0x2f, 0xfd}

var (
	zstdEncoder *zstd.Encoder
	zstdDecoder *zstd.Decoder
)

func init() {
	// EncodeAll/DecodeAll on nil-wrapped handles are concurrency-safe
	// and allocation-pooled; single-worker concurrency keeps the codec
	// off the hot path's goroutine churn.
	var err error
	zstdEncoder, err = zstd.NewWriter(nil,
		zstd.WithEncoderConcurrency(1), zstd.WithEncoderLevel(zstd.SpeedDefault))
	if err != nil { // NewWriter only fails on invalid options
		panic("db: zstd encoder: " + err.Error())
	}
	zstdDecoder, err = zstd.NewReader(nil, zstd.WithDecoderConcurrency(1))
	if err != nil { // NewReader only fails on invalid options
		panic("db: zstd decoder: " + err.Error())
	}
}

// CompressContent encodes b as a zstd frame. It never fails the
// caller: on error the original bytes are returned (the transparent
// decode keeps both shapes readable).
func CompressContent(b []byte) []byte {
	if len(b) == 0 || IsCompressedContent(b) {
		return b
	}
	return zstdEncoder.EncodeAll(b, nil)
}

// DecompressContent returns the original bytes of a stored content
// column: zstd frames decode, anything else (legacy JSON) passes
// through. ok=false means the bytes carried the magic prefix but the
// frame was undecodable — callers fall back to the raw bytes.
func DecompressContent(b []byte) (out []byte, ok bool) {
	if !IsCompressedContent(b) {
		return b, true
	}
	dec, err := zstdDecoder.DecodeAll(b, nil)
	if err != nil {
		return b, false
	}
	return dec, true
}

// DecompressContentString is DecompressContent for the string-typed
// readers: legacy JSON and decoded frames both become valid strings,
// undecodable frames keep their raw bytes.
func DecompressContentString(b []byte) string {
	out, _ := DecompressContent(b)
	return string(out)
}

// IsCompressedContent reports whether b starts with the zstd magic.
func IsCompressedContent(b []byte) bool {
	return len(b) >= len(zstdMagic) && string(b[:len(zstdMagic)]) == string(zstdMagic)
}
