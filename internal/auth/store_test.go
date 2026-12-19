package auth

import (
	"fmt"

	"github.com/burgdev/testorama/internal/model"

	"context"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// testDB hands the test its own database: a copy of the template the
// binary migrated once (openspec add-db-template-fixture, design 2 and
// 6), opened through db.Open with no Migrate. The copy is as a fresh
// Migrate leaves a file, the migrations' own rows included; a test's
// rows go into its copy, never into the template.
func testDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// TestKeyLifecycle pins create → authenticate → revoke-immediate and the
// metadata rules (projects/scopes/pin/expiry).
func TestKeyLifecycle(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, []byte("pepper"))
	ctx := context.Background()

	tok, rec, err := s.Create(ctx, NewKey{
		Org:  model.DefaultOrgID,
		Name: "ci", Projects: []string{"ci"}, PinnedVersion: "2024-03-01", CreatedBy: "admin",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if tok == rec.Name { // sanity: token is the secret, not the metadata
		t.Fatal("token echoed as name")
	}
	got := s.Authenticate(tok)
	if got == nil || got.ID != rec.ID {
		t.Fatalf("authenticate failed for fresh key: %+v", got)
	}
	if got.PinnedVersion != "2024-03-01" {
		t.Fatalf("pin = %q", got.PinnedVersion)
	}
	if !got.Grants(parse(t, "results:write")) || !got.Grants(parse(t, "testRuns:read")) {
		t.Fatalf("default scopes missing: %v", got.Scopes)
	}

	// wrong pepper = no key (hash domain separated)
	other := NewKeyStore(d, []byte("other-pepper"))
	if r := other.Authenticate(tok); r != nil {
		t.Fatal("key authenticated under a different pepper")
	}

	// revocation is immediate, in-process
	if ok, err := s.Revoke(ctx, "", rec.ID); err != nil || !ok {
		t.Fatalf("revoke: ok=%v err=%v", ok, err)
	}
	if r := s.Authenticate(tok); r != nil {
		t.Fatal("revoked key still authenticates")
	}
	// idempotent: second revoke reports not-found
	if ok, _ := s.Revoke(ctx, "", rec.ID); ok {
		t.Fatal("double revoke reported success")
	}
}

// TestKeyCreateReturnsTheRowsPrefix pins the store's side of
// fix-key-create-returns-its-prefix: the record Create returns and the
// record Get answers for its id carry ONE prefix, and it EQUALS the
// token's first displayPrefixChars characters — an equality, never a
// prefix-or-containment check (a containment check would pass the whole
// token under the name of the hint). The two reads are compared to each
// other AND to the token: the row keeps the hint whatever the returned
// record carries, and a wrong value given to both is still wrong.
func TestKeyCreateReturnsTheRowsPrefix(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, []byte("pepper"))
	ctx := context.Background()

	tok, rec, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "hint"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := tok[:displayPrefixChars]
	got, err := s.Get(ctx, "", rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Prefix != got.Prefix {
		t.Fatalf("Create's record and Get's record carry two prefixes: Create %s, Get %s",
			prefixShape(rec.Prefix), prefixShape(got.Prefix))
	}
	if rec.Prefix != want || got.Prefix != want {
		t.Fatalf("the prefix must EQUAL the token's first %d characters %q — never more, never another cut: Create %s, Get %s",
			displayPrefixChars, want, prefixShape(rec.Prefix), prefixShape(got.Prefix))
	}
}

// prefixShape describes a prefix on a failure line by its length and its
// first characters — a longer value is never echoed whole (a mutant that
// widens the prefix would otherwise put key material in the log).
func prefixShape(p string) string {
	if len(p) > displayPrefixChars {
		return fmt.Sprintf("%d chars %q…", len(p), p[:displayPrefixChars])
	}
	return fmt.Sprintf("%d chars %q", len(p), p)
}

func TestKeyExpiry(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, nil)
	ctx := context.Background()

	past := time.Now().Add(-time.Hour)
	tok, _, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "old", ExpiresAt: &past}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Authenticate(tok) != nil {
		t.Fatal("expired key authenticates")
	}
	future := time.Now().Add(time.Hour)
	tok2, rec2, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "fresh", ExpiresAt: &future}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Authenticate(tok2) == nil {
		t.Fatal("unexpired key rejected")
	}
	if rec2.ExpiresAt == nil || time.UnixMilli(*rec2.ExpiresAt).Before(time.Now()) {
		t.Fatal("expiry not persisted")
	}
}

func TestKeyCreateRoleAndScopeValidation(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, nil)
	ctx := context.Background()

	if _, _, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "v", Role: "viewer"}, nil); err != nil {
		t.Fatal(err)
	}
	_, rec, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "t", Role: "triager"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !rec.Grants(parse(t, "mutes:write")) {
		t.Fatalf("triager scopes wrong: %v", rec.Scopes)
	}
	if _, _, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "x", Role: "god"}, nil); err == nil {
		t.Fatal("unknown role accepted")
	}
	if _, _, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "x", Scopes: []string{"nope"}}, nil); err == nil {
		t.Fatal("invalid scope accepted")
	}
	// pin validation hook
	validate := func(v string) error { return errBadPin }
	if _, _, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "x", PinnedVersion: "1999-01-01"}, validate); err == nil {
		t.Fatal("invalid pin accepted")
	}
}

func TestKeyLastUsedThrottled(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, nil)
	ctx := context.Background()
	tok, rec, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "u"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.Authenticate(tok)
	waitFor(t, func() bool {
		r, err := s.Get(ctx, "", rec.ID)
		return err == nil && r != nil && r.LastUsedAt != nil
	})
	first, _ := s.Get(ctx, "", rec.ID)
	s.Authenticate(tok) // within the throttle window: no new write
	time.Sleep(50 * time.Millisecond)
	second, _ := s.Get(ctx, "", rec.ID)
	if first.LastUsedAt == nil || second.LastUsedAt == nil || *first.LastUsedAt != *second.LastUsedAt {
		t.Fatal("last_used write not throttled")
	}
}

func TestKeyList(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, nil)
	ctx := context.Background()
	for _, name := range []string{"a", "b"} {
		if _, _, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: name}, nil); err != nil {
			t.Fatal(err)
		}
	}
	keys, err := s.List(ctx, "")
	if err != nil || len(keys) != 2 {
		t.Fatalf("list = %v (err %v)", keys, err)
	}
	for _, k := range keys {
		if k.Prefix == "" || len(k.Prefix) < len(TokenPrefix)+2 {
			t.Fatalf("display prefix missing: %+v", k)
		}
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition never became true")
}

func parse(t *testing.T, s string) Scope {
	t.Helper()
	sc, err := ParseScope(s)
	if err != nil {
		t.Fatal(err)
	}
	return sc
}

type pinErr struct{}

func (pinErr) Error() string { return "bad pin" }

var errBadPin = pinErr{}
