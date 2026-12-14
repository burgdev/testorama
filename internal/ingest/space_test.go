// Push-time space resolution, service level (openspec
// add-push-space-default): the resolution order — explicit segment
// (slug, id, reserved "general") > the pushing identity's single space >
// ungrouped — with the honest multi-space refusal, at PROJECT-MINT time
// only (a re-push never moves an existing project). The identity→space
// lookup itself is the server's injected callback (auth owns it); these
// tests pin the LAW, independent of the auth store.
package ingest

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/orgs"
)

// seedSpace inserts one space row; returns its id.
func seedSpace(t *testing.T, s *Service, id, slug, name string) string {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO spaces (id, org_id, slug, name, created_at) VALUES (?, ?, ?, ?, ?)`),
		id, model.DefaultOrgID, slug, name, int64(1700000000000)); err != nil {
		t.Fatalf("seed space %s: %v", id, err)
	}
	return id
}

// stubMemberships wires a static identity→spaces callback.
func stubMemberships(s *Service, refs ...SpaceRef) {
	s.SpaceMemberships = func(ctx context.Context, org, userID string) ([]SpaceRef, error) {
		return refs, nil
	}
}

// mint runs one minting batch (unknown project) and returns the API
// error, nil on success.
func mint(t *testing.T, s *Service, project, space, pusher string) *APIError {
	t.Helper()
	_, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: project, ExternalRef: "ci#1", Space: space, PusherUserID: pusher,
		Files: []FileInput{{Name: "a-result.json", Content: []byte(`{"uuid":"a","name":"a","status":"passed"}`)}},
	})
	return aerr
}

// projectSpace reads the minted project's space_id ("" = NULL).
func projectSpace(t *testing.T, s *Service, project string) string {
	t.Helper()
	var space sql.NullString
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT space_id FROM projects WHERE id = ?`), project).Scan(&space); err != nil {
		t.Fatalf("read space of %s: %v", project, err)
	}
	return space.String
}

// TestMintSpaceSingleMembership: the pushing identity's EXACTLY ONE
// space is the default (resolution 3).
func TestMintSpaceSingleMembership(t *testing.T) {
	s := newBareService(t)
	id := seedSpace(t, s, "spc_00000000000000000000000001", "payments", "Payments")
	stubMemberships(s, SpaceRef{ID: id, Slug: "payments", Name: "Payments"})

	if aerr := mint(t, s, "pay-api", "", "usr_00000000000000000000000001"); aerr != nil {
		t.Fatalf("single-space mint refused: %d %s", aerr.Status, aerr.Message)
	}
	if got := projectSpace(t, s, "pay-api"); got != id {
		t.Fatalf("minted project space = %q, want %q", got, id)
	}
}

// TestMintSpaceExplicitSegment: the explicit segment wins — slug, id and
// the reserved "general" (explicit ungrouped) — and a wrong segment
// 400s naming what was sent, minting nothing.
func TestMintSpaceExplicitSegment(t *testing.T) {
	s := newBareService(t)
	a := seedSpace(t, s, "spc_00000000000000000000000001", "payments", "Payments")
	b := seedSpace(t, s, "spc_00000000000000000000000002", "checkout", "Checkout")
	stubMemberships(s, SpaceRef{ID: a, Slug: "payments", Name: "Payments"}) // would default to a

	cases := []struct {
		project, segment, want string
	}{
		{"explicit-slug", "checkout", b},              // slug wins over the default
		{"explicit-id", a, a},                         // the id grammar too
		{"explicit-general", orgs.GeneralSegment, ""}, // reserved = explicit ungrouped
	}
	for _, c := range cases {
		if aerr := mint(t, s, c.project, c.segment, "usr_00000000000000000000000001"); aerr != nil {
			t.Fatalf("%s: refused: %d %s", c.project, aerr.Status, aerr.Message)
		}
		if got := projectSpace(t, s, c.project); got != c.want {
			t.Fatalf("%s: space = %q, want %q", c.project, got, c.want)
		}
	}

	// Unknown/foreign segment: 400 naming what was sent; nothing minted.
	for _, seg := range []string{"no-such-space", "spc_99999999999999999999999999"} {
		aerr := mint(t, s, "refused-proj", seg, "usr_00000000000000000000000001")
		if aerr == nil || aerr.Status != 400 || aerr.Code != "space-not-found" {
			t.Fatalf("segment %q: err = %v, want 400 space-not-found", seg, aerr)
		}
		if !strings.Contains(aerr.Message, seg) {
			t.Fatalf("segment %q: message must name what was sent: %q", seg, aerr.Message)
		}
	}
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM projects WHERE id = ?`), "refused-proj").Scan(&n); err != nil || n != 0 {
		t.Fatalf("a refused segment minted a project anyway: n=%d err=%v", n, err)
	}
}

// TestMintSpaceAmbiguousRefusal: multiple memberships without an
// explicit choice refuse, naming every space — never a silent ungrouped.
func TestMintSpaceAmbiguousRefusal(t *testing.T) {
	s := newBareService(t)
	a := seedSpace(t, s, "spc_00000000000000000000000001", "payments", "Payments")
	b := seedSpace(t, s, "spc_00000000000000000000000000002", "checkout", "Checkout")
	stubMemberships(s,
		SpaceRef{ID: a, Slug: "payments", Name: "Payments"},
		SpaceRef{ID: b, Slug: "checkout", Name: "Checkout"})

	aerr := mint(t, s, "amb-proj", "", "usr_00000000000000000000000001")
	if aerr == nil || aerr.Status != 400 || aerr.Code != "space-ambiguous" {
		t.Fatalf("err = %v, want 400 space-ambiguous", aerr)
	}
	for _, want := range []string{"Payments", "payments", "Checkout", "checkout",
		"a space needs to be defined"} {
		if !strings.Contains(aerr.Message, want) {
			t.Fatalf("refusal must name %q: %q", want, aerr.Message)
		}
	}
	// The explicit choice resolves it.
	if aerr := mint(t, s, "amb-proj", "checkout", "usr_00000000000000000000000001"); aerr != nil {
		t.Fatalf("explicit after refusal: %d %s", aerr.Status, aerr.Message)
	}
	if got := projectSpace(t, s, "amb-proj"); got != b {
		t.Fatalf("explicit after refusal: space = %q, want %q", got, b)
	}
}

// TestMintSpaceNoIdentityUngrouped: no pushing user (volume watcher,
// offline import, anonymous) keeps today's ungrouped default — even
// with the callback wired.
func TestMintSpaceNoIdentityUngrouped(t *testing.T) {
	s := newBareService(t)
	a := seedSpace(t, s, "spc_00000000000000000000000001", "payments", "Payments")
	stubMemberships(s, SpaceRef{ID: a, Slug: "payments", Name: "Payments"})

	if aerr := mint(t, s, "anon-proj", "", ""); aerr != nil {
		t.Fatalf("identity-less mint: %d %s", aerr.Status, aerr.Message)
	}
	if got := projectSpace(t, s, "anon-proj"); got != "" {
		t.Fatalf("identity-less mint: space = %q, want ungrouped", got)
	}
}

// TestMintSpaceMintOnly: the resolution fires at mint only — a re-push
// (new run, same project) with a different space never moves it.
func TestMintSpaceMintOnly(t *testing.T) {
	s := newBareService(t)
	a := seedSpace(t, s, "spc_00000000000000000000000001", "payments", "Payments")
	b := seedSpace(t, s, "spc_00000000000000000000000002", "checkout", "Checkout")
	stubMemberships(s, SpaceRef{ID: a, Slug: "payments", Name: "Payments"})

	if aerr := mint(t, s, "move-proj", "", "usr_00000000000000000000000001"); aerr != nil {
		t.Fatalf("mint: %d %s", aerr.Status, aerr.Message)
	}
	if got := projectSpace(t, s, "move-proj"); got != a {
		t.Fatalf("mint: space = %q, want %q", got, a)
	}
	// Re-push naming another space: accepted (the batch is not the
	// mint), the project stays.
	_, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "move-proj", ExternalRef: "ci#2", Space: b, PusherUserID: "usr_00000000000000000000000001",
		Files: []FileInput{{Name: "b-result.json", Content: []byte(`{"uuid":"b","name":"b","status":"passed"}`)}},
	})
	if aerr != nil {
		t.Fatalf("re-push with other space refused: %d %s", aerr.Status, aerr.Message)
	}
	if got := projectSpace(t, s, "move-proj"); got != a {
		t.Fatalf("re-push MOVED the project: space = %q, still want %q", got, a)
	}
}

// TestMintSpaceCallbackAbsent: no callback wired (embedders, bare
// constructors) never blocks a push — ungrouped, today's behavior.
func TestMintSpaceCallbackAbsent(t *testing.T) {
	s := newBareService(t)
	seedSpace(t, s, "spc_00000000000000000000000001", "payments", "Payments")
	if aerr := mint(t, s, "bare-proj", "", "usr_00000000000000000000000001"); aerr != nil {
		t.Fatalf("callback-absent mint: %d %s", aerr.Status, aerr.Message)
	}
	if got := projectSpace(t, s, "bare-proj"); got != "" {
		t.Fatalf("callback-absent mint: space = %q, want ungrouped", got)
	}
}
