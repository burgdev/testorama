package auth

// declared_test.go — the store half of the declared-projects pins
// (add-projects-as-config design §8; the repository pair's store pins —
// P2 and P3 of add-projects-config-repo-key design §8 — at the end): P3 (undeclared rows untouched),
// P6 (the application is idempotent and convergent; a lost create race
// reads PRESENT and EQUAL) and P7's store half (each refusal names the
// entry and NOTHING is written — the first, valid entry stays
// uncreated). The audit/outbox/status halves of P3 and P7 are the
// server's (internal/server it_declared_test.go). The NAMED MUTANTS:
//
//   - M3a undeclared rows deleted or reset → TestApplyDeclaredUntouched
//   - M3b a row written for an unchanged declaration → the same test's
//     outcome read (a rewrite cannot answer "unchanged")
//   - M6a the loser's unique violation read as a refusal →
//     TestApplyDeclaredCreateRace (the barrier scripts the winner's row;
//     the violation, the savepoint rollback and the re-read run for real)
//   - M6b the application not idempotent → TestApplyDeclaredIdempotent
//   - M7a an earlier entry persisted → TestApplyDeclaredRefusals
//   - M7b a foreign id taken over → the same test's A1 case

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/repo"
)

// declaredAt reads one declared project's row fields back.
func declaredAt(t *testing.T, s *UserStore, id string) (name, description string, spaceID any) {
	t.Helper()
	row := s.d.Read.QueryRowContext(context.Background(), s.d.Rebind(
		`SELECT name, description, space_id FROM projects WHERE id = ?`), id)
	var sp any
	if err := row.Scan(&name, &description, &sp); err != nil {
		t.Fatalf("read %s: %v", id, err)
	}
	return name, description, sp
}

// declaredCount counts the projects rows (the nothing-written read).
func declaredCount(t *testing.T, s *UserStore) int {
	t.Helper()
	var n int
	if err := s.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM projects`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// seedDeclaredSpace inserts a space row (org-stamped).
func seedDeclaredSpace(t *testing.T, s *UserStore, id, slug string) {
	t.Helper()
	_, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
		`INSERT INTO spaces (id, org_id, slug, name, description, position, created_at)
		 VALUES (?, ?, ?, ?, '', 0, ?)`),
		id, model.DefaultOrgID, slug, slug, time.Now().UnixMilli())
	if err != nil && !isUniqueViolation(err) {
		t.Fatal(err)
	}
}

// seedForeignOrg inserts the second tenant (the FK target for
// cross-org seeds).
func seedForeignOrg(t *testing.T, s *UserStore, id string) {
	t.Helper()
	if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, ?)`),
		id, "tenant-"+id[len(id)-4:], "Tenant Two", time.Now().UnixMilli()); err != nil && !isUniqueViolation(err) {
		t.Fatal(err)
	}
}

// seedForeignProject inserts a project row of ANOTHER org.
func seedForeignProject(t *testing.T, s *UserStore, id, org string) {
	t.Helper()
	seedForeignOrg(t, s, org)
	_, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
		`INSERT INTO projects (id, org_id, slug, name, description, created_at) VALUES (?, ?, ?, ?, '', ?)`),
		id, org, id, id, time.Now().UnixMilli())
	if err != nil {
		t.Fatal(err)
	}
}

// TestApplyDeclaredCreatesAndUpdate pins the create-or-update law
// (design §3, the P1 store half): an absent id creates (kind real, slug
// = id, the declared fields), a differing row updates, an equal row
// reads unchanged — and "general" and an absent space are both
// ungrouped.
func TestApplyDeclaredCreatesAndUpdate(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	seedDeclaredSpace(t, s, "spc_01HZX9R4PQ8W2N5M7K3VJYXTDC", "payments")

	decls := []DeclaredProject{
		{ID: "ungrouped", Name: "Ungrouped", Line: 2, Index: 1},
		{ID: "by-slug", Name: "By Slug", Description: "resolved by slug", Space: "payments", Line: 4, Index: 2},
		{ID: "by-id", Name: "By Id", Space: "spc_01HZX9R4PQ8W2N5M7K3VJYXTDC", Line: 6, Index: 3},
		{ID: "explicit-general", Name: "Explicit General", Space: "general", Line: 8, Index: 4},
	}
	changes, refusal, err := s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply: err=%v refusal=%v", err, refusal)
	}
	for i, ch := range changes {
		if ch.Outcome != DeclaredCreated {
			t.Fatalf("change %d outcome = %s, want created", i, ch.Outcome)
		}
	}
	_, _, sp := declaredAt(t, s, "ungrouped")
	if sp != nil {
		t.Fatalf("ungrouped landed in %v, want NULL", sp)
	}
	_, _, sp = declaredAt(t, s, "explicit-general")
	if sp != nil {
		t.Fatalf("general landed in %v, want NULL", sp)
	}
	_, _, sp = declaredAt(t, s, "by-slug")
	if sp != "spc_01HZX9R4PQ8W2N5M7K3VJYXTDC" {
		t.Fatalf("by-slug landed in %v, want the payments space", sp)
	}
	_, _, sp = declaredAt(t, s, "by-id")
	if sp != "spc_01HZX9R4PQ8W2N5M7K3VJYXTDC" {
		t.Fatalf("by-id landed in %v, want the payments space", sp)
	}
	var kind string
	if err := s.d.Read.QueryRowContext(ctx, `SELECT kind FROM projects WHERE id = 'by-slug'`).Scan(&kind); err != nil || kind != "real" {
		t.Fatalf("kind = %q (%v), want real", kind, err)
	}

	// The update: a renamed, re-described, moved declaration.
	decls = []DeclaredProject{
		{ID: "ungrouped", Name: "Ungrouped Two", Description: "now described"},
		{ID: "by-slug", Name: "By Slug", Description: "resolved by slug", Space: "payments"},
	}
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply 2: err=%v refusal=%v", err, refusal)
	}
	if changes[0].Outcome != DeclaredUpdated || changes[0].NameBefore != "Ungrouped" || changes[0].NameAfter != "Ungrouped Two" {
		t.Fatalf("update change = %+v", changes[0])
	}
	if changes[1].Outcome != DeclaredUnchanged {
		t.Fatalf("equal declaration outcome = %s, want unchanged", changes[1].Outcome)
	}
	name, description, _ := declaredAt(t, s, "ungrouped")
	if name != "Ungrouped Two" || description != "now described" {
		t.Fatalf("row after update: %q %q", name, description)
	}

	// The ungroup move: the declaration drops the space (whole-law).
	decls = []DeclaredProject{{ID: "by-slug", Name: "By Slug", Description: "resolved by slug"}}
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply 3: err=%v refusal=%v", err, refusal)
	}
	if changes[0].Outcome != DeclaredUpdated || !changes[0].Moved || !changes[0].Unassign {
		t.Fatalf("ungroup change = %+v, want a moved unassign", changes[0])
	}
	if changes[0].SpaceBefore != "spc_01HZX9R4PQ8W2N5M7K3VJYXTDC" || changes[0].SpaceAfter != "" {
		t.Fatalf("ungroup spaces = %q → %q", changes[0].SpaceBefore, changes[0].SpaceAfter)
	}
	if _, _, sp = declaredAt(t, s, "by-slug"); sp != nil {
		t.Fatalf("by-slug after ungroup sits in %v, want NULL", sp)
	}
}

// TestApplyDeclaredUntouched is PIN P3's store half (design §8): an
// undeclared row keeps its name, description and space through an
// application — never deleted, never reset. Red under M3a; the outcome
// read reds M3b (a row written for an unchanged declaration cannot
// answer "unchanged").
func TestApplyDeclaredUntouched(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	// The space id is minted through the id constructor (the secrets
	// scan's ruling: no key-shaped literal in the fixtures, allowlisted
	// or not).
	paySpace := model.NewID(model.PrefixSpace)
	seedDeclaredSpace(t, s, paySpace, "payments")
	seedProject(t, s, "hand-made")
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`UPDATE projects SET name = ?, description = ?, space_id = ? WHERE id = ?`),
		"Hand Made", "created by the admin API", paySpace, "hand-made"); err != nil {
		t.Fatal(err)
	}

	decls := []DeclaredProject{{ID: "declared-one", Name: "Declared One"}}
	if _, refusal, err := s.ApplyDeclaredProjects(ctx, "", decls); err != nil || refusal != nil {
		t.Fatalf("apply: err=%v refusal=%v", err, refusal)
	}
	name, description, sp := declaredAt(t, s, "hand-made")
	if name != "Hand Made" || description != "created by the admin API" || sp != paySpace {
		t.Fatalf("undeclared row mutated: %q %q %v", name, description, sp)
	}
	if got := declaredCount(t, s); got != 2 {
		t.Fatalf("projects rows = %d, want 2 (the undeclared row was deleted)", got)
	}
}

// TestApplyDeclaredIdempotent is PIN P6's second-application half
// (design §4: the same declarations applied twice write nothing the
// second time). Red under M6b.
func TestApplyDeclaredIdempotent(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	seedDeclaredSpace(t, s, "spc_01HZX9R4PQ8W2N5M7K3VJYXTDC", "payments")
	decls := []DeclaredProject{
		{ID: "alpha", Name: "Alpha", Description: "the first"},
		{ID: "beta", Name: "Beta", Space: "payments"},
	}
	if _, refusal, err := s.ApplyDeclaredProjects(ctx, "", decls); err != nil || refusal != nil {
		t.Fatalf("apply 1: err=%v refusal=%v", err, refusal)
	}
	// Either order: the reversed list applies to the same rows.
	rev := []DeclaredProject{decls[1], decls[0]}
	changes, refusal, err := s.ApplyDeclaredProjects(ctx, "", rev)
	if err != nil || refusal != nil {
		t.Fatalf("apply 2: err=%v refusal=%v", err, refusal)
	}
	for _, ch := range changes {
		if ch.Outcome != DeclaredUnchanged {
			t.Fatalf("second application changed %q (outcome %s, change %+v) — not idempotent", ch.ID, ch.Outcome, ch)
		}
	}
}

// TestApplyDeclaredCreateRace is PIN P6's create-race half (design §4:
// a lost create race reads PRESENT and EQUAL, never a refusal). The
// barrier scripts the winner's row onto the application's own
// transaction between the absent read and the INSERT, so the unique
// violation, the savepoint rollback and the re-read run for real. Red
// under M6a (the violation read as a refusal or an error).
func TestApplyDeclaredCreateRace(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	prev := declaredCreateBarrier
	defer func() { declaredCreateBarrier = prev }()
	declaredCreateBarrier = func(tx *sql.Tx, id string) {
		if id != "shared" {
			return
		}
		// The winner's row lands between the loser's absent read and its
		// INSERT — the same declaration, the same values (two nodes, one
		// file).
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO projects (id, org_id, slug, space_id, name, description, created_at) VALUES (?, 'org_00000000000000000000000001', ?, NULL, ?, ?, ?)`,
			id, id, "Shared", "the same declaration both nodes carry", time.Now().UnixMilli()); err != nil {
			t.Fatalf("the barrier's seed failed: %v", err)
		}
	}

	decls := []DeclaredProject{{ID: "shared", Name: "Shared", Description: "the same declaration both nodes carry"}}
	changes, refusal, err := s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil {
		t.Fatalf("the loser answered an error: %v", err)
	}
	if refusal != nil {
		t.Fatalf("the loser answered a refusal: %v", refusal)
	}
	if len(changes) != 1 || changes[0].Outcome != DeclaredUnchanged {
		t.Fatalf("the loser's change = %+v, want present and equal (unchanged)", changes)
	}
	name, description, _ := declaredAt(t, s, "shared")
	if name != "Shared" || description != "the same declaration both nodes carry" {
		t.Fatalf("row after the race: %q %q", name, description)
	}
}

// TestApplyDeclaredRefusals is PIN P7's store half (design §3): A1, A2,
// A3, A4 and A5 each refuse the WHOLE application — nothing written,
// the FIRST (valid) entry uncreated — naming file, line, ordinal and
// id. Red under M7a (an earlier entry persisted) and M7b (a foreign id
// taken over).
func TestApplyDeclaredRefusals(t *testing.T) {
	const (
		orgTwo   = "org_00000000000000000000000002"
		paySpace = "spc_01HZX9R4PQ8W2N5M7K3VJYXTDC"
	)
	cases := []struct {
		name    string
		seed    func(t *testing.T, s *UserStore)
		decls   []DeclaredProject
		wantSub []string
	}{
		{
			name: "A1 foreign org",
			seed: func(t *testing.T, s *UserStore) {
				seedForeignProject(t, s, "foreign-id", orgTwo)
			},
			decls: []DeclaredProject{
				{ID: "valid-first", Name: "Valid First", Line: 2, Index: 1},
				{ID: "foreign-id", Name: "Foreign", Line: 4, Index: 2},
			},
			wantSub: []string{"config: projects.yaml", "line 4", "projects[2]", `id "foreign-id"`, `id "foreign-id" belongs to another organization`},
		},
		{
			name: "A2 virtual row",
			seed: func(t *testing.T, s *UserStore) {
				if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
					`INSERT INTO projects (id, org_id, slug, kind, name, description, created_at) VALUES (?, ?, ?, 'virtual', ?, '', ?)`),
					"pro_01HZX9R4PQ8W2N5M7K3VJYXTDC", model.DefaultOrgID, "virt", "Virt", time.Now().UnixMilli()); err != nil {
					t.Fatal(err)
				}
			},
			decls: []DeclaredProject{
				{ID: "valid-first", Name: "Valid First", Line: 2, Index: 1},
				{ID: "pro_01HZX9R4PQ8W2N5M7K3VJYXTDC", Name: "Virt", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", "projects[2]", "is a virtual project"},
		},
		{
			name: "A3 name carried",
			seed: func(t *testing.T, s *UserStore) {
				seedProject(t, s, "carrier")
				if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
					`UPDATE projects SET name = 'Carried Name' WHERE id = 'carrier'`)); err != nil {
					t.Fatal(err)
				}
			},
			decls: []DeclaredProject{
				{ID: "valid-first", Name: "Valid First", Line: 2, Index: 1},
				{ID: "taker", Name: "Carried Name", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", `projects[2] (id "taker")`, `name "Carried Name" is carried by project "carrier"`},
		},
		{
			name: "A4 slug taken by a virtual project",
			seed: func(t *testing.T, s *UserStore) {
				if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
					`INSERT INTO projects (id, org_id, slug, kind, name, description, created_at) VALUES (?, ?, ?, 'virtual', ?, '', ?)`),
					"pro_01HZX9R4PQ8W2N5M7K3VJYXTDC", model.DefaultOrgID, "collide", "Collide VP", time.Now().UnixMilli()); err != nil {
					t.Fatal(err)
				}
			},
			decls: []DeclaredProject{
				{ID: "valid-first", Name: "Valid First", Line: 2, Index: 1},
				{ID: "collide", Name: "Collide", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", `projects[2] (id "collide")`, `id "collide" is taken by the virtual project "Collide VP"`},
		},
		{
			name: "A5 space missing",
			seed: func(t *testing.T, s *UserStore) {},
			decls: []DeclaredProject{
				{ID: "valid-first", Name: "Valid First", Line: 2, Index: 1},
				{ID: "spaced", Name: "Spaced", Space: "ghost", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", `projects[2] (id "spaced")`, `space "ghost" does not exist in this org`, "POST /api/v1/admin/spaces"},
		},
		{
			name: "A5 space of another org is the same refusal",
			seed: func(t *testing.T, s *UserStore) {
				seedForeignOrg(t, s, orgTwo)
				if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
					`INSERT INTO spaces (id, org_id, slug, name, description, position, created_at) VALUES (?, ?, ?, ?, '', 0, ?)`),
					paySpace, orgTwo, "payments", "payments", time.Now().UnixMilli()); err != nil {
					t.Fatal(err)
				}
			},
			decls: []DeclaredProject{
				{ID: "valid-first", Name: "Valid First", Line: 2, Index: 1},
				{ID: "spaced", Name: "Spaced", Space: "payments", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", `space "payments" does not exist in this org`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewUserStore(testDB(t))
			ctx := context.Background()
			tc.seed(t, s)
			before := declaredCount(t, s)

			changes, refusal, err := s.ApplyDeclaredProjects(ctx, "", tc.decls)
			if err != nil {
				t.Fatalf("apply answered a store error: %v", err)
			}
			if refusal == nil {
				t.Fatalf("the application was accepted, want a refusal (changes %+v)", changes)
			}
			for _, sub := range tc.wantSub {
				if !strings.Contains(refusal.Error(), sub) {
					t.Fatalf("refusal %q misses %q", refusal.Error(), sub)
				}
			}
			if got := declaredCount(t, s); got != before {
				t.Fatalf("projects rows %d → %d: the refusal wrote rows (M7a)", before, got)
			}
		})
	}
}

// TestApplyDeclaredCreateRaceLossNotFatal guards the M6a wording: a
// refusal shaped answer (errors.Is / *DeclaredRefusal) never escapes the
// race path — the store either applies or errors, never a
// DECLARATION-refusal for a row that simply exists already.
func TestApplyDeclaredRefusalErrorShape(t *testing.T) {
	var r *DeclaredRefusal
	if r.Error() != "<nil>" {
		t.Fatalf("nil refusal Error() = %q", r.Error())
	}
	r = &DeclaredRefusal{Line: 4, Index: 2, ID: "foreign-id", Code: "A1", Message: "boom"}
	if !strings.HasPrefix(r.Error(), "config: projects.yaml: line 4: projects[2] (id \"foreign-id\"):") {
		t.Fatalf("refusal shape = %q", r.Error())
	}
	if !errors.Is(fmt.Errorf("wrap: %w", r), r) {
		t.Fatal("the refusal does not wrap as an error")
	}
}

// TestApplyDeclaredMoveDropsGrantCache pins P2's grant-cache half
// (design §8, M2d): a space-granted principal's reach rides the
// principal cache (PrincipalFor, cache-first), and a DECLARED move out
// of the space must drop it exactly as the route's own move does — the
// principal re-resolves and the space grant no longer covers the moved
// project. Red under M2d: the application skipped invalidateAll, so the
// cached principal still carries the moved project's write scopes.
func TestApplyDeclaredMoveDropsGrantCache(t *testing.T) {
	s := NewUserStore(testDB(t))
	installFirstUser(t, s)
	ctx := context.Background()
	// The space id is minted (the secrets scan's ruling: no key-shaped
	// fixture literal).
	paySpace := model.NewID(model.PrefixSpace)
	seedProject(t, s, "pay-api")
	seedDeclaredSpace(t, s, paySpace, "payments")
	assignSeed(t, s, "pay-api", paySpace)
	u, err := s.CreateUser(ctx, NewUser{Org: model.DefaultOrgID, Login: "dev.one", DisplayName: "Dev One"})
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.CreateGroup(ctx, model.DefaultOrgID, "payments", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddMember(ctx, g.ID, u.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.SetGroupSpaceRole(ctx, model.DefaultOrgID, g.ID, paySpace, RoleDeveloper, "", "admin"); err != nil {
		t.Fatal(err)
	}

	// The principal resolves (cache-first) and carries the space fill's
	// write scopes.
	p, err := s.PrincipalFor(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !p.GrantsIn("pay-api", Scope{"defects", "write"}) {
		t.Fatal("the space grant did not fill the member project before the move")
	}

	// The DECLARED move: the declaration ungroups pay-api (the name
	// declared as it stands — the move is the only difference).
	decls := []DeclaredProject{{ID: "pay-api", Name: "pay-api"}}
	changes, refusal, err := s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply: err=%v refusal=%v", err, refusal)
	}
	if len(changes) != 1 || !changes[0].Moved || !changes[0].Unassign {
		t.Fatalf("the declared move = %+v, want an unassign move", changes)
	}
	if _, _, sp := declaredAt(t, s, "pay-api"); sp != nil {
		t.Fatalf("pay-api space = %v, want NULL after the ungroup", sp)
	}

	// The principal re-resolves: the space grant is gone. The org
	// viewer default still reaches the ungrouped project read-only —
	// never the write scopes the space fill delivered.
	p, err = s.PrincipalFor(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p.GrantsIn("pay-api", Scope{"defects", "write"}) {
		t.Fatal("the space-granted principal still reaches the moved project (M2d: the grant cache kept)")
	}
}

// --- the repository pair (add-projects-config-repo-key, design §8) -------------

// declaredPair parses one fixture pair the way the loader does (the
// repository law's normalized answer).
func declaredPair(t *testing.T, raw, provider string) *repo.RepoRef {
	t.Helper()
	ref, refusal := repo.ParseRepoAddress(raw, provider)
	if refusal != nil {
		t.Fatalf("the fixture pair %q / %q is refused: %v", raw, provider, refusal)
	}
	return &ref
}

// setRepoByRoute writes a pair the way the repository route does — the
// generated SetProjectRepo on the pool — so a hand-made baseline is the
// route's own write, not a statement of the test's.
func setRepoByRoute(t *testing.T, s *UserStore, id, raw, provider string) {
	t.Helper()
	ref := declaredPair(t, raw, provider)
	if err := dbqueries.NewRebind(s.d.Write, s.d.Rebind).SetProjectRepo(context.Background(), ref.URL, ref.Provider, id, model.DefaultOrgID); err != nil {
		t.Fatalf("set %s's repository by the route's statement: %v", id, err)
	}
}

// declaredRepoAt reads one project row's repository pair back.
func declaredRepoAt(t *testing.T, s *UserStore, id string) (string, string) {
	t.Helper()
	var url, provider string
	if err := s.d.Read.QueryRowContext(context.Background(), s.d.Rebind(
		`SELECT repo_url, repo_provider FROM projects WHERE id = ?`), id).Scan(&url, &provider); err != nil {
		t.Fatalf("read %s's repository: %v", id, err)
	}
	return url, provider
}

// TestApplyDeclaredRepoSet is PIN P3's store half (add-projects-config-
// repo-key design §3): a present row with no repository and one with a
// DIFFERING hand-set pair each get the declared pair; a created row is
// born with its pair; the change carries the pair before and after and
// the flag that the pair was set; the same declarations again write
// nothing. Red under M3c (a row for an unchanged pair: the second
// application answers anything but unchanged), M3d (the created row
// without the pair) and the write's own absence (the rows keep their
// old pairs).
func TestApplyDeclaredRepoSet(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	seedProject(t, s, "had-none")
	seedProject(t, s, "hand-set")
	setRepoByRoute(t, s, "hand-set", "https://git.example.com/team/old", "gitlab")
	oldPair := declaredPair(t, "https://git.example.com/team/old", "gitlab")
	newNone := declaredPair(t, "https://Git.Example.com/team/had-none.git/", "gitlab")
	newHand := declaredPair(t, "https://github.com/team/hand-set", "github")
	born := declaredPair(t, "https://git.example.com/team/born", "gitlab")

	decls := []DeclaredProject{
		// The name as it stands: the pair is the entry's ONLY change.
		{ID: "had-none", Name: "had-none", Repo: newNone},
		{ID: "hand-set", Name: "hand-set", Repo: newHand},
		{ID: "born-with", Name: "Born With", Repo: born},
	}
	changes, refusal, err := s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply: err=%v refusal=%v", err, refusal)
	}
	if len(changes) != 3 {
		t.Fatalf("%d changes, want 3", len(changes))
	}
	// had-none: the pair alone makes the entry updated, set, none → the
	// declared pair.
	if c := changes[0]; c.Outcome != DeclaredUpdated || !c.RepoSet || c.RepoBefore != nil || !sameRepoPair(c.RepoAfter, newNone) {
		t.Fatalf("had-none change = %+v, want updated + set, none → %v", c, newNone)
	}
	// hand-set: the differing hand-made pair is written over.
	if c := changes[1]; c.Outcome != DeclaredUpdated || !c.RepoSet || !sameRepoPair(c.RepoBefore, oldPair) || !sameRepoPair(c.RepoAfter, newHand) {
		t.Fatalf("hand-set change = %+v, want updated + set, %v → %v", c, oldPair, newHand)
	}
	// born-with: a created row carries its pair; the flag stays false (a
	// born-with value rides the create row — M3d reds on the row).
	if c := changes[2]; c.Outcome != DeclaredCreated || c.RepoSet || c.RepoBefore != nil || !sameRepoPair(c.RepoAfter, born) {
		t.Fatalf("born-with change = %+v, want created, the pair after, not set", c)
	}
	for id, want := range map[string]*repo.RepoRef{"had-none": newNone, "hand-set": newHand, "born-with": born} {
		if url, provider := declaredRepoAt(t, s, id); url != want.URL || provider != want.Provider {
			t.Fatalf("%s's row carries (%q, %q), want the declared pair (%q, %q)", id, url, provider, want.URL, want.Provider)
		}
	}

	// The same declarations again: nothing written, no pair set (M3c).
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply 2: err=%v refusal=%v", err, refusal)
	}
	for i, c := range changes {
		if c.Outcome != DeclaredUnchanged || c.RepoSet {
			t.Fatalf("second application: change %d = %+v, want unchanged and no pair set (M3c)", i, c)
		}
		if !sameRepoPair(c.RepoBefore, c.RepoAfter) {
			t.Fatalf("second application: change %d reads the pair %v → %v, want the same pair both sides", i, c.RepoBefore, c.RepoAfter)
		}
	}
}

// TestApplyDeclaredRepoNoClaim is PIN P2's store half (design §3): an
// entry WITHOUT `repo` makes no claim — the stored repositories stand
// (set by hand through the route's own statement), a created row has
// none, and no change sets a pair. Red under M2 (the absent key read as
// an empty pair: the stored repository cleared).
func TestApplyDeclaredRepoNoClaim(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	seedProject(t, s, "hand-one")
	seedProject(t, s, "hand-two")
	setRepoByRoute(t, s, "hand-one", "https://git.example.com/team/one", "gitlab")
	setRepoByRoute(t, s, "hand-two", "https://github.com/team/two", "github")
	one := declaredPair(t, "https://git.example.com/team/one", "gitlab")
	two := declaredPair(t, "https://github.com/team/two", "github")

	decls := []DeclaredProject{
		{ID: "hand-one", Name: "hand-one"},                               // no repo, nothing else differs
		{ID: "hand-two", Name: "hand-two", Description: "described now"}, // another field changes; no claim on the pair
		{ID: "fresh", Name: "Fresh"},                                     // created without a pair
	}
	changes, refusal, err := s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply: err=%v refusal=%v", err, refusal)
	}
	if len(changes) != 3 {
		t.Fatalf("%d changes, want 3", len(changes))
	}
	if c := changes[0]; c.Outcome != DeclaredUnchanged || c.RepoSet || !sameRepoPair(c.RepoBefore, one) || !sameRepoPair(c.RepoAfter, one) {
		t.Fatalf("hand-one change = %+v, want unchanged, the stored pair both sides, nothing set", c)
	}
	if c := changes[1]; c.Outcome != DeclaredUpdated || c.RepoSet || !sameRepoPair(c.RepoBefore, two) || !sameRepoPair(c.RepoAfter, two) {
		t.Fatalf("hand-two change = %+v, want updated by the description alone, the stored pair both sides", c)
	}
	if c := changes[2]; c.Outcome != DeclaredCreated || c.RepoSet || c.RepoBefore != nil || c.RepoAfter != nil {
		t.Fatalf("fresh change = %+v, want created with no pair", c)
	}
	for id, want := range map[string]*repo.RepoRef{"hand-one": one, "hand-two": two, "fresh": nil} {
		url, provider := declaredRepoAt(t, s, id)
		if want == nil {
			if url != "" || provider != "" {
				t.Fatalf("the created row carries a repository (%q, %q), want none", url, provider)
			}
			continue
		}
		if url != want.URL || provider != want.Provider {
			t.Fatalf("%s's stored repository = (%q, %q), want the hand-made pair (%q, %q) standing (M2: the absent key cleared it)", id, url, provider, want.URL, want.Provider)
		}
	}
}

// TestApplyDeclaredCreateRaceWithPair extends PIN P6's create-race half
// to the pair: the loser's INSERT collides with a winner's row born
// WITH the declared pair — the re-read answers PRESENT and the pair
// EQUAL (unchanged, nothing written), never a refusal and never a
// rewrite.
func TestApplyDeclaredCreateRaceWithPair(t *testing.T) {
	s := NewUserStore(testDB(t))
	ctx := context.Background()
	born := declaredPair(t, "https://git.example.com/team/shared", "gitlab")
	prev := declaredCreateBarrier
	defer func() { declaredCreateBarrier = prev }()
	declaredCreateBarrier = func(tx *sql.Tx, id string) {
		if id != "shared-pair" {
			return
		}
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`INSERT INTO projects (id, org_id, slug, space_id, name, description, repo_url, repo_provider, created_at) VALUES (?, ?, ?, NULL, ?, ?, ?, ?, ?)`),
			id, model.DefaultOrgID, id, "Shared", "the same declaration both nodes carry", born.URL, born.Provider, time.Now().UnixMilli()); err != nil {
			t.Fatalf("the barrier's seed failed: %v", err)
		}
	}
	changes, refusal, err := s.ApplyDeclaredProjects(ctx, "", []DeclaredProject{{ID: "shared-pair", Name: "Shared", Description: "the same declaration both nodes carry", Repo: born}})
	if err != nil {
		t.Fatalf("the loser answered an error: %v", err)
	}
	if refusal != nil {
		t.Fatalf("the loser answered a refusal: %v", refusal)
	}
	if len(changes) != 1 || changes[0].Outcome != DeclaredUnchanged || changes[0].RepoSet {
		t.Fatalf("the loser's change = %+v, want present and equal (unchanged, the pair not set)", changes)
	}
	if url, provider := declaredRepoAt(t, s, "shared-pair"); url != born.URL || provider != born.Provider {
		t.Fatalf("the winner's pair after the race = (%q, %q), want %v", url, provider, born)
	}
}
