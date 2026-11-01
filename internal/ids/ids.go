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
	b[0], b[1], b[2] = byte(s.ms>>40), byte(s.ms>>32), byte(s.ms>>24)
	b[3], b[4], b[5] = byte(s.ms>>16), byte(s.ms>>8), byte(s.ms)
	copy(b[6:12], s.nonce[:])
	binary.BigEndian.PutUint32(b[12:16], s.seq)
	return hex.EncodeToString(b[:])
}
