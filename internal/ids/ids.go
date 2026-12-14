// Package ids generates compact, URL-safe, lexically sortable identifiers.
//
// Entity ids are 16 random bytes (32 hex chars). Event ids are time-ordered
// (millisecond prefix + random suffix) so outbox consumers can replay in
// insert order even after a rebuild.
package ids

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"
)

// New returns a new random entity id (32 hex chars).
func New() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("ids: crypto/rand failed: %v", err))
	}
	return hex.EncodeToString(b[:])
}

// Entity id prefixes (the URL grammar): a prefixed id names its entity
// kind at a glance in URLs, logs, and audit rows. Legacy unprefixed ids
// from before a kind adopted its prefix stay valid forever (both forms
// are opaque strings to every reader; nothing parses the prefix).
const (
	// PrefixDashboard prefixes dashboard ids (dsh_<32 hex>) — the
	// dashboards section's URLs read /dashboards/dsh_… instead of a raw
	// hex blob.
	PrefixDashboard = "dsh_"
)

// NewWithPrefix returns a new random entity id carrying the entity-kind
// prefix (prefix + 32 hex chars). See the Prefix* constants.
func NewWithPrefix(prefix string) string {
	return prefix + New()
}

// NewEvent returns a time-ordered id: 48-bit unix-millisecond prefix plus
// 80 random bits (32 hex chars). Lexical order approximates event order —
// but two events minted in the same millisecond order randomly (the 80
// random bits are a coin flip). Transactions that emit several events use
// an EventSequencer instead, which makes their ids monotonic within the
// transaction.
func NewEvent() string {
	var b [16]byte
	ms := uint64(time.Now().UnixMilli())
	binary.BigEndian.PutUint64(b[:8], ms<<16) // top 48 bits hold the timestamp
	if _, err := rand.Read(b[6:]); err != nil {
		panic(fmt.Sprintf("ids: crypto/rand failed: %v", err))
	}
	return hex.EncodeToString(b[:])
}

// EventSequencer mints event ids for ONE transaction. Same format and
// length as NewEvent (48-bit unix-ms prefix + 80 bits, 32 hex chars), but
// the suffix is a per-sequencer random nonce (48 bits) plus a strictly
// increasing sequence number (32 bits) instead of pure randomness:
//
//	ids minted by one transaction are lexically monotonic in mint order,
//	so outbox consumers replaying by id see exactly the order the
//	transaction emitted — deterministic, not a same-millisecond coin flip.
//
// Cross-transaction ordering keeps NewEvent's semantics: the ms prefix
// leads, and the nonce keeps same-millisecond transactions distinct
// (collision odds per same-ms event pair ≈ 2^-48, vanishing vs. the
// PK-violation retry it would cause). The ms prefix is clamped against
// backward clock steps so monotonicity survives small NTP adjustments.
type EventSequencer struct {
	nonce [6]byte
	ms    uint64
	seq   uint32
}

// NewEventSequencer starts a fresh sequencer (one per transaction).
func NewEventSequencer() *EventSequencer {
	s := &EventSequencer{ms: uint64(time.Now().UnixMilli())}
	if _, err := rand.Read(s.nonce[:]); err != nil {
		panic(fmt.Sprintf("ids: crypto/rand failed: %v", err))
	}
	return s
}

// Next mints the next id of the sequence (strictly increasing lexically).
func (s *EventSequencer) Next() string {
	if ms := uint64(time.Now().UnixMilli()); ms > s.ms {
		s.ms = ms
	} // clock stepped back: keep the last ms — order beats freshness
	s.seq++
	var b [16]byte
	b[0], b[1], b[2] = byte(s.ms>>40), byte(s.ms>>32), byte(s.ms>>24) //nolint:gosec // G115: each shift selects one byte of the 48-bit millisecond stamp (bits 40 to 47, 32 to 39, 24 to 31); the truncation is the encoding (fix-lint-gosec, R-LG-1)
	b[3], b[4], b[5] = byte(s.ms>>16), byte(s.ms>>8), byte(s.ms)      //nolint:gosec // G115: each shift selects one byte of the 48-bit millisecond stamp (bits 16 to 23, 8 to 15, 0 to 7); the truncation is the encoding (fix-lint-gosec, R-LG-1)
	copy(b[6:12], s.nonce[:])
	binary.BigEndian.PutUint32(b[12:16], s.seq)
	return hex.EncodeToString(b[:])
}
