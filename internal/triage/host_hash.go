package triage

// host_hash.go — the host-side key hashing (openspec
// add-async-detector-substrate, §5): producers return READABLE KEYS —
// the seam's answer field is READ AS A KEY from this slice on (≤512B,
// valid UTF-8, the Key-cap law) — and the HOST computes and stores
//
//	hex(sha256(domainTag(type, detector_id, fp_gen) || key))
//
// where the domain tag is producer-namespaced. Gen-0 builtins keep
// the LEGACY tags byte-for-byte (v1\n / v2\n / m1\n — their formulas
// ARE the hashTyped/MessageKey streams, unchanged; their "producer"
// is the formula itself, ''); every async family's tag embeds the
// producer id + generation, so a slug reuse or a generation bump
// yields different hashes FROM THE SAME KEY by construction. No
// producer ever mints a stored hash again.
//
// WHAT THE SANDBOX NEVER SEES (the boundary): requests carry raw text
// fields only; answers are Keys (readable, capped, validated); the
// host's hash function, its tags, and any stored hash cross to no
// producer — no read API, preview, or error message hands hash
// INPUTS across the seam (the hash is opaque; equality is the only
// observable).

import (
	"crypto/sha256"
	"encoding/hex"
	"unicode/utf8"
)

// maxKeyBytes is the Key-cap law's bound (the seam's answer field).
const maxKeyBytes = 512

// asyncDomainTag renders the producer-namespaced domain tag of one
// async family's hash: the tag names the TYPE, the PRODUCER, and the
// GENERATION — same key bytes under another producer or generation
// hash differently by construction ("p1" — disjoint from the builtin
// v1/v2/m1 and the pattern "cp" families).
func asyncDomainTag(fpType, detectorID, fpGen string) []byte {
	return []byte("p1\n" + fpType + "\n" + detectorID + "\n" + fpGen + "\n")
}

// HostHashKey computes the stored hash of one async key under its
// producer-namespaced tag — the ONLY way an async key becomes a
// stored hash (host-side by law).
func HostHashKey(fpType, detectorID, fpGen, key string) string {
	h := sha256.New()
	h.Write(asyncDomainTag(fpType, detectorID, fpGen))
	h.Write([]byte(key))
	return hex.EncodeToString(h.Sum(nil))
}

// ValidProducerKey answers whether a seam answer is a lawful KEY:
// non-empty, ≤512B, valid UTF-8 (the Key-cap law — a producer that
// answers anything else contributes nothing for that fact and the
// store skips it).
func ValidProducerKey(key string) bool {
	return key != "" && len(key) <= maxKeyBytes && utf8.ValidString(key)
}
