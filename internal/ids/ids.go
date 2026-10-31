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
// 80 random bits (32 hex chars). Lexical order approximates event order.
func NewEvent() string {
	var b [16]byte
	ms := uint64(time.Now().UnixMilli())
	binary.BigEndian.PutUint64(b[:8], ms<<16) // top 48 bits hold the timestamp
	if _, err := rand.Read(b[6:]); err != nil {
		panic(fmt.Sprintf("ids: crypto/rand failed: %v", err))
	}
	return hex.EncodeToString(b[:])
}
