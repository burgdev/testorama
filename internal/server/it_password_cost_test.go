package server_test

import (
	"context"
	"net/http"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// P1 of fix-server-battery-bound (R-B1): the server package's test
// binary hashes login passwords at bcrypt's floor. TestMain lowers the
// cost once (auth.SetPasswordCostForTest); this IT creates a user
// through the API and reads the stored digest's cost, so a TestMain that
// stops lowering it (or a hasher that stops reading the setting) reds
// here. What the cost IS in production is pinned where it lives, in
// internal/auth (the law: a minted digest >= 12, the timing dummy == 12).
func TestServerTestBinaryHashesAtTheFloorCost(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	status, _, body := e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "floor.cost", "password": "password-one",
			"display_name": "Floor Cost"}), nil)
	if status != http.StatusCreated {
		t.Fatalf("create user: %d %v", status, body)
	}
	var stored string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT password_hash FROM users WHERE login = ?`), "floor.cost").Scan(&stored); err != nil {
		t.Fatalf("read the stored digest: %v", err)
	}
	cost, err := bcrypt.Cost([]byte(stored))
	if err != nil {
		t.Fatalf("stored digest is not bcrypt: %v", err)
	}
	if cost != bcrypt.MinCost {
		t.Fatalf("stored digest cost = %d, want bcrypt.MinCost (%d): the server test binary must hash at the floor (TestMain's auth.SetPasswordCostForTest)", cost, bcrypt.MinCost)
	}
}
