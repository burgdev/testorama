package plugin

// token_test.go — the registration/identity primitives (slice 2a):
// mint/verify round-trip, rotation-on-re-register, revocation, shape
// validation, pepper binding.

import (
	"errors"
	"strings"
	"testing"
)

func TestTokenRoundTrip(t *testing.T) {
	r := NewTokenRegistry([]byte("pepper"))
	tok, err := r.Mint("testorama.hello", []string{"results:write", "read:*"})
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	if !strings.HasPrefix(tok, PluginTokenPrefix) {
		t.Fatalf("token %q lacks the %s prefix", tok, PluginTokenPrefix)
	}
	if !ValidPluginTokenFormat(tok) {
		t.Fatalf("minted token fails its own shape check: %q", tok)
	}
	id, err := r.Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if id.ID != "testorama.hello" || len(id.Scopes) != 2 || id.IssuedAt.IsZero() {
		t.Fatalf("identity: %+v", id)
	}
	if id.Scopes[0] != "results:write" || id.Scopes[1] != "read:*" {
		t.Fatalf("scopes: %v", id.Scopes)
	}
}

func TestTokenUniquenessAndShape(t *testing.T) {
	r := NewTokenRegistry(nil)
	seen := map[string]bool{}
	for i := 0; i < 32; i++ {
		tok, err := r.Mint("testorama.p"+strings.Repeat("l", 0)+string(rune('a'+i%26)), nil)
		if err != nil {
			t.Fatalf("Mint %d: %v", i, err)
		}
		if seen[tok] {
			t.Fatalf("token collision at %d", i)
		}
		seen[tok] = true
	}
	for _, bad := range []string{"", "torp_short", "torp_" + strings.Repeat("x", 8), "tor_abc", "torp_" + strings.Repeat("x", 65), "torp_with!symbols"} {
		if ValidPluginTokenFormat(bad) {
			t.Errorf("shape check accepted %q", bad)
		}
	}
	// Multibyte runes whose LOW byte lands in base62 must not slip through
	// the byte-narrowing trap (e.g. U+0130 'İ' → 0x30 '0').
	bad := PluginTokenPrefix + strings.Repeat("İ", 20)
	if len(bad) != len(PluginTokenPrefix)+40 { // sanity: 2 bytes per rune
		t.Fatalf("multibyte probe is %d bytes, want prefix+40", len(bad))
	}
	if ValidPluginTokenFormat(bad) {
		t.Errorf("shape check accepted multibyte token %q", bad)
	}
	if _, err := r.Verify(bad); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("multibyte token verifies: %v", err)
	}
}

func TestTokenRotationOnReRegister(t *testing.T) {
	r := NewTokenRegistry(nil)
	tok1, err := r.Mint("testorama.hello", []string{"results:write"})
	if err != nil {
		t.Fatal(err)
	}
	tok2, err := r.Mint("testorama.hello", []string{"defects:write"})
	if err != nil {
		t.Fatal(err)
	}
	if tok1 == tok2 {
		t.Fatal("re-register returned the same token — no rotation")
	}
	if _, err := r.Verify(tok1); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("old token still verifies: %v", err)
	}
	id, err := r.Verify(tok2)
	if err != nil || id.ID != "testorama.hello" {
		t.Fatalf("new token: %+v %v", id, err)
	}
	if len(id.Scopes) != 1 || id.Scopes[0] != "defects:write" {
		t.Fatalf("scopes after rotation: %v (must be replaced, not merged)", id.Scopes)
	}
	if got := r.Registered(); len(got) != 1 || got[0] != "testorama.hello" {
		t.Fatalf("Registered: %v — one live token per id", got)
	}
}

func TestTokenRevoke(t *testing.T) {
	r := NewTokenRegistry(nil)
	tok, _ := r.Mint("testorama.hello", nil)
	if !r.Revoke("testorama.hello") {
		t.Fatal("Revoke reported nothing to revoke")
	}
	if _, err := r.Verify(tok); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("revoked token verifies: %v", err)
	}
	if r.Revoke("testorama.hello") {
		t.Fatal("double Revoke reported success")
	}
}

func TestTokenWrongPepperRejected(t *testing.T) {
	tok, err := NewTokenRegistry([]byte("pepper-a")).Mint("testorama.hello", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewTokenRegistry([]byte("pepper-b")).Verify(tok); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("token from another pepper verifies: %v", err)
	}
}

func TestTokenMintValidation(t *testing.T) {
	r := NewTokenRegistry(nil)
	if _, err := r.Mint("Not A Valid Id", nil); err == nil {
		t.Fatal("id grammar not enforced")
	}
	for _, bad := range []string{"", "results", "results :write", ":write", "RESULTS:write", "read: ", "a b"} {
		if _, err := r.Mint("testorama.hello", []string{bad}); err == nil {
			t.Errorf("scope %q accepted", bad)
		}
	}
	// God-scopes rejected at MINT (D-S2a.3): `*` is only valid as a whole
	// scope, an action wildcard only in read:*. A minted plugin token is
	// a stronger principal than a per-project key — wildcard resources
	// and resource-wide write-alls never mint.
	for _, god := range []string{"*:*", "*:write", "*:read", "results:*", "read:**"} {
		if _, err := r.Mint("testorama.hello", []string{god}); err == nil {
			t.Errorf("god-scope %q accepted at mint", god)
		}
		if ValidPluginScope(god) {
			t.Errorf("ValidPluginScope(%q) = true, want false", god)
		}
	}
	for _, good := range []string{"*", "read:*", "results:write", "defects:read", "plugin:transform", "x-y_z:9"} {
		if _, err := r.Mint("testorama.hello", []string{good}); err != nil {
			t.Errorf("scope %q rejected: %v", good, err)
		}
	}
}

func TestVerifyJunkNeverPanics(t *testing.T) {
	r := NewTokenRegistry([]byte("pepper"))
	for _, junk := range []string{"", "torp_", strings.Repeat("A", 100), "torp_" + strings.Repeat("0", 43)} {
		if _, err := r.Verify(junk); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("junk %q: want ErrInvalidToken, got %v", junk, err)
		}
	}
}
