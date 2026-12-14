package plugin

// tokenstore_test.go — DB-backed registration-token store round-trips
// (openspec: add-plugin-system, slice 2b): mint/verify/rotate/revoke/list
// against a real SQLite database, pepper binding across store instances
// (the restart-survival property the server relies on), and the narrow
// scope grammar at the mint gate.

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

func newTokenStore(t *testing.T, pepper string) *TokenStore {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return NewTokenStore(d, []byte(pepper))
}

func TestTokenStoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	s := newTokenStore(t, "pepper-a")

	tok, rec, rotated, err := s.Mint(ctx, "testorama.hello", []string{"results:read", "read:*"}, "admin")
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	if rotated {
		t.Fatal("first mint must not report rotation")
	}
	if rec.ID != "testorama.hello" || rec.IssuedBy != "admin" || len(rec.Scopes) != 2 {
		t.Fatalf("record: %+v", rec)
	}
	if !ValidPluginTokenFormat(tok) {
		t.Fatalf("minted token %q lacks the torp_ shape", tok)
	}

	id, err := s.Verify(ctx, tok)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if id.ID != "testorama.hello" || len(id.Scopes) != 2 {
		t.Fatalf("identity: %+v", id)
	}
	if time.Since(id.IssuedAt) > time.Minute {
		t.Fatalf("issued-at not recent: %v", id.IssuedAt)
	}

	// last_used_at is stamped on verify (best-effort, surfaced in List).
	recs, err := s.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(recs) != 1 || recs[0].LastUsedAt.IsZero() {
		t.Fatalf("list after verify: %+v", recs)
	}
	// The digest never leaves the store through any read surface.
	if recs[0].ID != "testorama.hello" || recs[0].Scopes[0] != "results:read" {
		t.Fatalf("list record: %+v", recs[0])
	}
}

func TestTokenStoreRotationKillsOldToken(t *testing.T) {
	ctx := context.Background()
	s := newTokenStore(t, "pepper-a")

	tok1, _, _, err := s.Mint(ctx, "testorama.hello", []string{"results:read"}, "admin")
	if err != nil {
		t.Fatalf("mint 1: %v", err)
	}
	tok2, _, rotated, err := s.Mint(ctx, "testorama.hello", []string{"results:write"}, "admin2")
	if err != nil {
		t.Fatalf("mint 2: %v", err)
	}
	if !rotated {
		t.Fatal("re-register must report rotation")
	}
	if tok1 == tok2 {
		t.Fatal("rotation must mint a fresh token")
	}
	if _, err := s.Verify(ctx, tok1); err == nil {
		t.Fatal("rotated-away token must stop verifying")
	}
	id, err := s.Verify(ctx, tok2)
	if err != nil || id.ID != "testorama.hello" {
		t.Fatalf("new token after rotation: %v %+v", err, id)
	}
	if len(id.Scopes) != 1 || id.Scopes[0] != "results:write" {
		t.Fatalf("rotation must bind the FRESH scopes: %v", id.Scopes)
	}
	// At most one live token per id: exactly one row, one list entry.
	recs, _ := s.List(ctx)
	if len(recs) != 1 || recs[0].IssuedBy != "admin2" {
		t.Fatalf("rotation must replace, not accumulate: %+v", recs)
	}
}

func TestTokenStoreRevoke(t *testing.T) {
	ctx := context.Background()
	s := newTokenStore(t, "pepper-a")
	tok, _, _, err := s.Mint(ctx, "testorama.hello", []string{"read:*"}, "admin")
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	if ok, err := s.Revoke(ctx, "testorama.hello"); err != nil || !ok {
		t.Fatalf("revoke: %v %v", ok, err)
	}
	if _, err := s.Verify(ctx, tok); err == nil {
		t.Fatal("revoked token must fail verification")
	}
	if ok, err := s.Revoke(ctx, "testorama.hello"); err != nil || ok {
		t.Fatalf("double revoke must report absent: %v %v", ok, err)
	}
	if recs, _ := s.List(ctx); len(recs) != 0 {
		t.Fatalf("revoked registration must not list: %+v", recs)
	}
}

// TestTokenStorePepperSurvivesRestart: a fresh store over the SAME
// database and pepper (the server-restart shape) still verifies tokens
// minted before the restart — the footgun the 2a review flagged for
// per-boot random peppers.
func TestTokenStorePepperSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	open := func() (*db.DB, *TokenStore) {
		d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
		if err != nil {
			t.Fatalf("open db: %v", err)
		}
		if err := d.Migrate(ctx); err != nil {
			t.Fatalf("migrate: %v", err)
		}
		return d, NewTokenStore(d, []byte("deployment-pepper"))
	}
	d1, s1 := open()
	tok, _, _, err := s1.Mint(ctx, "testorama.hello", []string{"results:read"}, "admin")
	if err != nil {
		t.Fatalf("mint: %v", err)
	}
	_ = d1.Close()

	d2, s2 := open()
	defer d2.Close()
	if _, err := s2.Verify(ctx, tok); err != nil {
		t.Fatalf("token minted before restart must verify after: %v", err)
	}
	// A DIFFERENT pepper invalidates everything (deployment identity).
	s3 := NewTokenStore(d2, []byte("other-pepper"))
	if _, err := s3.Verify(ctx, tok); err == nil {
		t.Fatal("token minted under another pepper must not verify")
	}
}

func TestTokenStoreMintValidation(t *testing.T) {
	ctx := context.Background()
	s := newTokenStore(t, "pepper-a")
	cases := []struct {
		name   string
		id     string
		scopes []string
	}{
		{"bad id", "Not A Valid ID", []string{"results:read"}},
		{"god scope", "testorama.hello", []string{"results:*"}},
		{"wildcard resource", "testorama.hello", []string{"*:write"}},
		{"all-all", "testorama.hello", []string{"*:*"}},
		{"dup", "testorama.hello", []string{"results:read", "results:read"}},
		{"garbage", "testorama.hello", []string{"read results"}},
	}
	for _, tc := range cases {
		if _, _, _, err := s.Mint(ctx, tc.id, tc.scopes, "admin"); err == nil {
			t.Errorf("%s: mint must reject id=%q scopes=%v", tc.name, tc.id, tc.scopes)
		}
	}
	// Nothing stored on the rejected mints.
	if recs, _ := s.List(ctx); len(recs) != 0 {
		t.Fatalf("rejected mints must not store: %+v", recs)
	}
}

// TestTokenStoreJunkNeverPanics: verification is a shape-gated digest
// lookup — multibyte, empty, and user-key-shaped inputs fail cleanly.
func TestTokenStoreJunkNeverPanics(t *testing.T) {
	ctx := context.Background()
	s := newTokenStore(t, "pepper-a")
	for _, tok := range []string{"", "torp_", "tor_abc", "torp_ÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜÜ", "torp_" + string(make([]byte, 64)), "Bearer x"} {
		if _, err := s.Verify(ctx, tok); err == nil {
			t.Errorf("junk token %q must not verify", tok)
		}
	}
}
