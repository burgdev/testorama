// it_visibility_pat_test.go — the run-5 MED regression
// (server.visibility.standingresolver-kindkey-boundary-drop): a PAT is
// its minter's credential — the KindKey principal must inherit the
// minter's standing row-filter boundary at use time. Pre-fix, a
// standing-filtered user self-minted a PAT in one API call and read
// every row of the project through it.
package server_test

import (
	"net/http"
	"testing"
	"time"
)

// visMintPAT mints a personal access token on the me plane with the
// session token and returns the tor_ credential.
func visMintPAT(t *testing.T, e *authEnv, session string) string {
	t.Helper()
	status, _, body := e.call("POST", "/api/v1/me/tokens", session,
		jsonBody(t, map[string]any{"name": "ci", "scopes": []string{"read:*"}, "projects": []string{"alpha"}}),
		map[string]string{"Content-Type": "application/json"})
	if status != http.StatusOK && status != http.StatusCreated {
		t.Fatalf("mint PAT: %d %v", status, body)
	}
	tok, _ := body["token"].(string)
	if tok == "" {
		t.Fatalf("no PAT token: %v", body)
	}
	return tok
}

func listRunIDs(t *testing.T, e *authEnv, token string) []string {
	t.Helper()
	status, _, body := e.call("GET", "/api/v1/projects/alpha/testruns?limit=50", token, nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list runs: %d %v", status, body)
	}
	var ids []string
	if rows, ok := body["data"].([]any); ok {
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok {
				ids = append(ids, m["id"].(string))
			}
		}
	}
	return ids
}

// TestStandingResolverKindKeyBoundaryIT: the bounded user's SESSION and
// their PAT see the same rows — the PAT never escapes the minter's
// standing filter. An admin-issued key (no user minter) stays
// identity-free; a PAT minted BEFORE its minter gained a filter becomes
// bounded once the filter lands (use-time resolution, not mint-time
// copying).
func TestStandingResolverKindKeyBoundaryIT(t *testing.T) {
	t.Parallel()
	e, bounded, _, _, _ := itVisEnv(t)

	// Baseline: the session sees only the im910 runs.
	sessIDs := listRunIDs(t, e, bounded.token)
	if len(sessIDs) != 2 { // run-im910 + run-im910-live
		t.Fatalf("session baseline: %v", sessIDs)
	}

	pat := visMintPAT(t, e, bounded.token)

	// THE regression: the PAT's list must equal the session's list —
	// pre-fix the KindKey principal resolved to a nil boundary and saw
	// every run (im910 + elara + bare).
	patIDs := listRunIDs(t, e, pat)
	if len(patIDs) != len(sessIDs) {
		t.Fatalf("PAT escaped the minter's standing boundary: session=%v pat=%v", sessIDs, patIDs)
	}
	for i := range patIDs {
		if patIDs[i] != sessIDs[i] {
			t.Fatalf("PAT rows differ from session rows: %v vs %v", patIDs, sessIDs)
		}
	}

	// Control: an ADMIN-ISSUED key (created_by "admin" — no user minter)
	// has no standing boundary by design (D5) and still sees all runs.
	status, _, body := e.call("POST", "/api/v1/admin/keys", adminToken,
		jsonBody(t, map[string]any{"name": "ops", "scopes": []string{"read:*"}, "projects": []string{"alpha"}}),
		map[string]string{"Content-Type": "application/json"})
	if status != http.StatusCreated {
		t.Fatalf("admin key: %d %v", status, body)
	}
	opsTok, _ := body["token"].(string)
	opsIDs := listRunIDs(t, e, opsTok)
	if len(opsIDs) != 4 { // every run: im910, im910-live, elara, bare
		t.Fatalf("admin-issued key must stay identity-free (all runs): %v", opsIDs)
	}
}

// TestStandingResolverPATUseTimeResolutionIT: the boundary resolves the
// minter's LIVE filters — a PAT minted while its minter was unfiltered
// becomes bounded the moment a filter lands on the minter (no
// mint-time copy, no permanent escape).
func TestStandingResolverPATUseTimeResolutionIT(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	itVisRun(t, e, "run-im910", "im910", "finished")
	itVisRun(t, e, "run-elara", "elara", "finished")

	// An UNFILTERED viewer in alpha (no standing predicate yet).
	uid := apiCreateUser(t, e, "dev.late", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "")
	tok := loginAs(t, e, "dev.late", "password-one")
	pat := visMintPAT(t, e, tok)

	// Pre-filter: PAT sees both runs.
	if ids := listRunIDs(t, e, pat); len(ids) != 2 {
		t.Fatalf("pre-filter PAT rows: %v", ids)
	}

	// The filter LANDS on the minter (a user standing predicate).
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "viewer", "label.platform == im910")

	// The standing cache TTL is 15s and this in-process mutation does not
	// evict the shared standing entry — poll until the entry expires so
	// the test asserts the steady state, not the cache window.
	deadline := time.Now().Add(20 * time.Second)
	for {
		if ids := listRunIDs(t, e, pat); len(ids) == 1 {
			break // bounded at use time — the regression assertion
		} else if time.Now().After(deadline) {
			t.Fatalf("PAT never picked up the minter's new filter (still %v)", ids)
		}
		time.Sleep(200 * time.Millisecond)
	}

	// And the session shows the same single row (parity with the PAT).
	if ids := listRunIDs(t, e, tok); len(ids) != 1 {
		t.Fatalf("session rows after filter: %v", ids)
	}
}
