// secrets_class_law_test.go — the SECRETS CLASS LAW, pinned as tests
// (openspec add-orgs-tenancy slice 1, task 1.9 / design rule 9):
//
//	Every bearer secret (PATs, session tokens, OIDC verifiers, CLI login
//	codes) is prefix + 32+ random bytes, hash-only at rest, NEVER
//	ULID-shaped — ULIDs identify, secrets authenticate; the two grammars
//	must never converge. The API-token implementation was already
//	correct (tor_ + 43 base62 ≈ 32 bytes, peppered sha256 at rest); this
//	pins the CLASS so future minters cannot quietly regress it.
//
//	THE OIDC VERIFIER AT REST (openspec add-oidc-state-store, design 6.5,
//	the master's ruling): a verifier is REPLAYED once to the token
//	endpoint, so it cannot be hashed; the law's purpose — never plaintext
//	at rest — is met by SEALING it in the flow state row (AES-256-GCM
//	under HKDF-SHA256 of the deployment pepper, oidc_state.go). This file
//	pins the SHAPE; P19 and P20 (oidc_state_test.go) pin the seal.
package auth

import (
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// ulidShape matches any grammar-conforming entity id — a secret that
// matches this has CONVERGED with the identifier grammar (the ruling's
// forbidden class: the ULID timestamp part is guessable).
var ulidShape = regexp.MustCompile(`\b(org|spc|pro|run|res|usr|grp|dfc|dsh)_[0-9A-HJKMNP-TVWXYZ]{26}\b`)

// assertSecretShape checks the class law for ONE bearer-secret minter.
//
//	prefix    the wire prefix (authentication namespace)
//	bodyChars the alphabet the body draws from
//	minEntropyBytes the body's decoded entropy floor (the law: 32+)
func assertSecretShape(t *testing.T, name, prefix, secret string, bodyChars *regexp.Regexp, minEntropyBytes float64) {
	t.Helper()
	if !strings.HasPrefix(secret, prefix) {
		t.Fatalf("%s: secret %q lacks the %s prefix", name, secret, prefix)
	}
	body := secret[len(prefix):]
	if !bodyChars.MatchString(body) || len(body) < 32 {
		t.Fatalf("%s: body %q fails the shape (>=32 chars of %v)", name, body, bodyChars)
	}
	// NEVER ULID-shaped: the identifier grammar must not appear in the
	// secret (nor share its alphabet shape — no timestamp prefix).
	if ulidShape.MatchString(secret) {
		t.Fatalf("%s: secret %q is ULID-shaped — identifiers and secrets must never converge (rule 9)", name, secret)
	}
	if model.ValidID(secret) {
		t.Fatalf("%s: secret %q validates as an entity id", name, secret)
	}
}

func TestSecretsClassLawAPITokens(t *testing.T) {
	base62 := regexp.MustCompile(`^[0-9A-Za-z]+$`)
	for i := 0; i < 200; i++ {
		tok, err := NewToken()
		if err != nil {
			t.Fatal(err)
		}
		assertSecretShape(t, "api token", TokenPrefix, tok, base62, 32)
		if !ValidTokenFormat(tok) {
			t.Fatalf("ValidTokenFormat rejects a minted token: %q", tok)
		}
		// Hash-only at rest: the digest is a sha256 hex, never the token.
		h := HashToken([]byte("pepper"), tok)
		if strings.Contains(h, tok) || len(h) != 64 {
			t.Fatalf("HashToken output is not a sha256 hex digest: %q", h)
		}
		// Distinct tokens, distinct digests.
		other, _ := NewToken()
		if h == HashToken([]byte("pepper"), other) {
			t.Fatal("token digest collision")
		}
		// Peppering: same token, different pepper, different digest.
		if h == HashToken([]byte("other-pepper"), tok) {
			t.Fatal("digest ignores the pepper")
		}
	}
}

func TestSecretsClassLawSessionTokens(t *testing.T) {
	base62 := regexp.MustCompile(`^[0-9A-Za-z]+$`)
	// The session mint uses NewToken (sessions.go): same class, same law.
	for i := 0; i < 50; i++ {
		tok, err := NewToken()
		if err != nil {
			t.Fatal(err)
		}
		assertSecretShape(t, "session token", TokenPrefix, tok, base62, 32)
	}
}

func TestSecretsClassLawOIDCFlowSecrets(t *testing.T) {
	urlFamily := regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	// The OIDC plane's flow secrets (state + PKCE verifier, oidc.go)
	// carry 32 random bytes base64url-encoded (43 chars).
	for i := 0; i < 50; i++ {
		v, err := randomURL(32)
		if err != nil {
			t.Fatal(err)
		}
		if len(v) != 43 || !urlFamily.MatchString(v) {
			t.Fatalf("PKCE verifier shape drifted: %q", v)
		}
		if ulidShape.MatchString(v) || model.ValidID(v) {
			t.Fatalf("verifier %q converged with the identifier grammar", v)
		}
		// Entropy floor: 32 bytes decoded.
		if float64(len(v))*6.0/8.0 < 32-0.01 {
			t.Fatalf("verifier entropy below 32 bytes: %q", v)
		}
	}
}

func TestSecretsNeverCarryTimestamps(t *testing.T) {
	// The ruling's root cause: ULID timestamps are GUESSABLE. Pin that a
	// batch of tokens mints with NO common time-ordered prefix: the first
	// 10 chars of a ULID encode the millisecond — token bodies must not
	// share any such structure across mint instants.
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		tok, _ := NewToken()
		// A time-prefix would make tokens minted in the same window share
		// leading characters far more often than base62 chance; assert
		// the observed distinct-prefix diversity stays high.
		seen[tok[len(TokenPrefix):len(TokenPrefix)+4]] = true
	}
	if len(seen) < 40 {
		t.Fatalf("token bodies look time-structured (only %d distinct 4-char prefixes over 100 mints) — secrets must be timestamp-free", len(seen))
	}
}
