package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
)

// TokenPrefix identifies Testorama API keys on the wire (spec 08).
const TokenPrefix = "tor_"

// tokenChars is the base62 alphabet; tokenLen chars carry ~256 bits
// (tokenLen·log2(62) ≈ 256.4), i.e. the spec's 32 random bytes.
const (
	tokenAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	tokenLen      = 43
)

// NewToken generates a fresh API key: tor_<43 base62 chars> ≈ 32 bytes of
// entropy (spec 08 format). Unbiased sampling via rejection.
func NewToken() (string, error) {
	buf := make([]byte, tokenLen*2)
	out := make([]byte, 0, tokenLen)
	for len(out) < tokenLen {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("auth: token entropy: %w", err)
		}
		for _, b := range buf {
			if b >= 248 { // 4 full 62-blocks; reject the biased tail
				continue
			}
			out = append(out, tokenAlphabet[int(b)%62])
			if len(out) == tokenLen {
				break
			}
		}
	}
	return TokenPrefix + string(out), nil
}

// ValidTokenFormat reports whether tok has the tor_ base62 shape. Cheap
// pre-filter so junk never reaches the hash index.
func ValidTokenFormat(tok string) bool {
	if len(tok) <= len(TokenPrefix)+8 || len(tok) > len(TokenPrefix)+64 {
		return false
	}
	if tok[:len(TokenPrefix)] != TokenPrefix {
		return false
	}
	// Every BYTE of the body must be base62: the string is walked as bytes,
	// never as runes truncated to a byte (a multi-byte rune's low byte read as
	// a digit passed the filter; fix-lint-gosec, R-LG-1, oracle M-G2).
	for i := len(TokenPrefix); i < len(tok); i++ {
		if !isBase62(tok[i]) {
			return false
		}
	}
	return true
}

func isBase62(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

// HashToken derives the at-rest digest: sha256(pepper || token), hex. The
// pepper is a deployment secret (env / config dir), never stored next to
// the hashes' table.
func HashToken(pepper []byte, token string) string {
	h := sha256.New()
	h.Write(pepper)
	h.Write([]byte(token))
	return hex.EncodeToString(h.Sum(nil))
}

// DigestToken hashes a bare token (no pepper) — used for the admin token,
// whose digest is provisioned outside the key table.
func DigestToken(token string) []byte {
	d := sha256.Sum256([]byte(token))
	return d[:]
}

// ConstantTimeEqual compares two digests without leaking matches through
// timing (brute-force hardening, spec 08 failure modes).
func ConstantTimeEqual(a, b []byte) bool {
	return len(a) == len(b) && subtle.ConstantTimeCompare(a, b) == 1
}
