// users_email_test.go — the email identity-key law (add-mcp-oidc fix
// round, finding 1): canonical (lowercased) storage at every write
// seam, unique-per-email with the EXISTING account winning a collision,
// fail-closed lookup on duplicate rows (defense in depth under the
// unique index), and the (issuer, sub) binding store that pins an SSO
// subject to one account forever.
package auth

import (
	"errors"
	"github.com/burgdev/testorama/internal/model"

	"context"
	"testing"
)

// TestUserEmailCanonicalStorage: create and update both store the
// trimmed+lowercased form — 'Alice@Corp.com' and 'alice@corp.com' are
// ONE identity key, so an admin's mixed-case entry can never lock SSO
// out of the account.
func TestUserEmailCanonicalStorage(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()

	a, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "alice", Email: "  Alice@Corp.com "})
	if err != nil {
		t.Fatal(err)
	}
	if a.Email != "alice@corp.com" {
		t.Fatalf("create stored %q, want the canonical alice@corp.com", a.Email)
	}
	upd, err := s.UpdateUser(ctx, a.ID, UserUpdate{Email: strPtr("Mixed@Corp.COM")})
	if err != nil {
		t.Fatal(err)
	}
	if upd.Email != "mixed@corp.com" {
		t.Fatalf("update stored %q, want mixed@corp.com", upd.Email)
	}
	// The lookup path lowercases its input and finds the row.
	got, err := s.GetUserByEmail(ctx, "MIXED@corp.com")
	if err != nil || got.ID != a.ID {
		t.Fatalf("case-insensitive lookup = %v %v", got, err)
	}
}

// TestUserEmailUniqueCollision: a second account with the same email
// (any case shape) refuses; the existing account keeps the mapping.
func TestUserEmailUniqueCollision(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "alice", Email: "alice@corp.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "mallory", Email: "ALICE@corp.com"}); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate email = %v, want ErrEmailTaken", err)
	}
	// A different email is fine; an empty email is fine (many accounts
	// legitimately carry none — the unique index is partial).
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "mallory", Email: "mallory@corp.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "service"}); err != nil {
		t.Fatal(err)
	}
	// The UPDATE path collides too.
	a, _ := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "third"})
	if _, err := s.UpdateUser(ctx, a.ID, UserUpdate{Email: strPtr("alice@corp.com")}); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate email on update = %v, want ErrEmailTaken", err)
	}
}

// TestGetUserByEmailFailsClosedOnDuplicates: rows sharing an email
// (inserted here by raw SQL, simulating legacy or corrupted data the
// migration cannot have seen) resolve to NO account — never an
// arbitrary one that could be an admin's.
func TestGetUserByEmailFailsClosedOnDuplicates(t *testing.T) {
	d := testDB(t)
	s := NewUserStore(d)
	ctx := context.Background()
	if _, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "alice", Email: "shared@corp.com"}); err != nil {
		t.Fatal(err)
	}
	admin, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "bob", InstanceAdmin: true})
	if err != nil {
		t.Fatal(err)
	}
	// Raw SQL duplicates the email onto the ADMIN — but the unique
	// index refuses even that (the first line of defense working). The
	// fail-closed lookup below guards the OTHER world: legacy/corrupted
	// rows where the index is absent or was dropped. Simulate it by
	// dropping the index, then duplicating.
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE users SET email = 'shared@corp.com' WHERE id = ?`, admin.ID); err == nil {
		t.Fatal("the unique email index did not refuse a raw-SQL duplicate — the first defense is down")
	}
	if _, err := d.Write.ExecContext(ctx, `DROP INDEX uq_users_email`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE users SET email = 'shared@corp.com' WHERE id = ?`, admin.ID); err != nil {
		t.Fatal(err)
	}
	if u, err := s.GetUserByEmail(ctx, "shared@corp.com"); err == nil {
		t.Fatalf("duplicate-email lookup resolved to %q — it must fail CLOSED", u.Login)
	}
	// A single-owner email still maps normally.
	carol, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "carol", Email: "carol@corp.com"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetUserByEmail(ctx, "carol@corp.com")
	if err != nil || got.ID != carol.ID {
		t.Fatalf("single-owner lookup broke: %v %v", got, err)
	}
}

// TestOIDCIdentityBinding: the first link wins and never moves — a
// second account cannot claim the same (issuer, sub), and re-linking
// the same pair is a no-op. This is the store law behind the
// silent-remap fix (finding 2).
func TestOIDCIdentityBinding(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	// The bootstrap absorber (add-rbac-model): alice must be a PLAIN
	// member — the last-owner guard would otherwise refuse her delete
	// at the cascade leg below (the store law now covers deletes).
	installFirstUser(t, s)
	a, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "alice", Email: "alice@corp.com"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "bob", Email: "bob@corp.com"})
	if err != nil {
		t.Fatal(err)
	}

	// First link binds.
	if err := s.LinkOIDCIdentity(ctx, "https://sso", "sub-1", a.ID, "Alice@Corp.com"); err != nil {
		t.Fatal(err)
	}
	got, err := s.UserByOIDCIdentity(ctx, "https://sso", "sub-1")
	if err != nil || got.ID != a.ID {
		t.Fatalf("binding lookup = %v %v", got, err)
	}
	// The stored email is the canonical claim at link time.
	var stored string
	if err := s.d.Read.QueryRowContext(ctx,
		`SELECT email FROM oidc_identities WHERE issuer = ? AND sub = ?`, "https://sso", "sub-1").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != "alice@corp.com" {
		t.Fatalf("stored link email = %q", stored)
	}

	// Another account cannot take the same subject.
	if err := s.LinkOIDCIdentity(ctx, "https://sso", "sub-1", b.ID, "bob@corp.com"); !errors.Is(err, ErrOIDCIdentityTaken) {
		t.Fatalf("foreign re-link = %v, want ErrOIDCIdentityTaken", err)
	}
	// The same pair re-linked by its owner is a no-op.
	if err := s.LinkOIDCIdentity(ctx, "https://sso", "sub-1", a.ID, "alice@corp.com"); err != nil {
		t.Fatal(err)
	}
	// Unknown subject → ErrNotFound.
	if _, err := s.UserByOIDCIdentity(ctx, "https://sso", "sub-never"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown subject = %v, want ErrNotFound", err)
	}
	// Deleting the user cascades the binding away.
	if _, err := s.DeleteUser(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UserByOIDCIdentity(ctx, "https://sso", "sub-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted user's binding survived: %v", err)
	}
}

func strPtr(s string) *string { return &s }
