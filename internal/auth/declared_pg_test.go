package auth

// declared_pg_test.go — the declared application's POSTGRES leg
// (add-projects-as-config, the fix round): the store's whole-law pins
// run on Postgres through the house's embedded container (startPG, the
// oidc_state_pg_test.go shape), because the fix round's D1 was
// Postgres's OWN failure — a `? IS NULL` bind pgx v5 cannot type
// (SQLSTATE 42P18) — and SQLite typed it freely, which is why the
// SQLite pins alone never saw it. The leg covers every shape the
// application has: the creates (ungrouped, by slug, by spc_ id,
// general), the update and the ungroup move, the idempotent re-run,
// the lost create race through the savepoint, the A1/A3/A4/A5
// refusals (nothing written, the first valid entry uncreated) and the
// untouched rows. Skipped only without docker (CI's pg-skip-guard
// keeps that skip from being silent); in a lane with Docker the leg
// RUNS.

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/repo"
)

func TestApplyDeclaredProjectsPostgres(t *testing.T) {
	d := startPG(t)
	if d.Dialect != db.DialectPostgres {
		t.Fatalf("dialect = %q, want postgres", d.Dialect)
	}
	s := NewUserStore(d)
	ctx := context.Background()
	// The space ids are minted (the secrets scan's ruling: no
	// key-shaped fixture literal).
	paySpace := model.NewID(model.PrefixSpace)
	shopSpace := model.NewID(model.PrefixSpace)
	seedDeclaredSpace(t, s, paySpace, "payments")
	seedDeclaredSpace(t, s, shopSpace, "shop")

	// 1. The creates (the P1 store half): ungrouped, by slug, by spc_
	// id, and the reserved general — every one of these reads its slug
	// blocker through refuseSlugTaken, the statement D1 broke.
	decls := []DeclaredProject{
		{ID: "pg-ungrouped", Name: "Ungrouped", Line: 2, Index: 1},
		{ID: "pg-by-slug", Name: "By Slug", Description: "resolved by slug", Space: "payments", Line: 4, Index: 2},
		{ID: "pg-by-id", Name: "By Id", Space: paySpace, Line: 6, Index: 3},
		{ID: "pg-general", Name: "Explicit General", Space: "general", Line: 8, Index: 4},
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
	_, _, sp := declaredAt(t, s, "pg-ungrouped")
	if sp != nil {
		t.Fatalf("pg-ungrouped landed in %v, want NULL", sp)
	}
	_, _, sp = declaredAt(t, s, "pg-general")
	if sp != nil {
		t.Fatalf("pg-general landed in %v, want NULL", sp)
	}
	_, _, sp = declaredAt(t, s, "pg-by-slug")
	if sp != paySpace {
		t.Fatalf("pg-by-slug landed in %v, want %s", sp, paySpace)
	}
	_, _, sp = declaredAt(t, s, "pg-by-id")
	if sp != paySpace {
		t.Fatalf("pg-by-id landed in %v, want %s", sp, paySpace)
	}
	var kind string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT kind FROM projects WHERE id = 'pg-by-slug'`)).Scan(&kind); err != nil || kind != "real" {
		t.Fatalf("kind = %q (%v), want real", kind, err)
	}

	// 2. The update and the moves: rename + describe (the grouped one
	// moves to shop through the assign core), then the ungroup move
	// (the unassign core) — the restamp and the cache drop are the
	// cores' (the D1 read ran on the move's road too).
	decls = []DeclaredProject{
		{ID: "pg-ungrouped", Name: "Ungrouped Two", Description: "now described"},
		{ID: "pg-by-slug", Name: "By Slug", Description: "resolved by slug", Space: "shop"},
	}
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply 2: err=%v refusal=%v", err, refusal)
	}
	if changes[0].Outcome != DeclaredUpdated || changes[0].NameBefore != "Ungrouped" || changes[0].NameAfter != "Ungrouped Two" {
		t.Fatalf("update change = %+v", changes[0])
	}
	if !changes[1].Moved || changes[1].Unassign || changes[1].SpaceBefore != paySpace || changes[1].SpaceAfter != shopSpace {
		t.Fatalf("the shop move = %+v, want %s → %s", changes[1], paySpace, shopSpace)
	}
	if name, description, _ := declaredAt(t, s, "pg-ungrouped"); name != "Ungrouped Two" || description != "now described" {
		t.Fatalf("row after update: %q %q", name, description)
	}
	decls = []DeclaredProject{{ID: "pg-by-slug", Name: "By Slug", Description: "resolved by slug"}}
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", decls)
	if err != nil || refusal != nil {
		t.Fatalf("apply 3 (the ungroup): err=%v refusal=%v", err, refusal)
	}
	if !changes[0].Moved || !changes[0].Unassign {
		t.Fatalf("ungroup change = %+v, want a moved unassign", changes[0])
	}
	if _, _, sp := declaredAt(t, s, "pg-by-slug"); sp != nil {
		t.Fatalf("pg-by-slug after the ungroup sits in %v, want NULL", sp)
	}

	// 3. Idempotent: the same declarations, either order, write nothing
	// the second time (P6).
	rev := []DeclaredProject{
		{ID: "pg-general", Name: "Explicit General", Space: "general"},
		{ID: "pg-by-id", Name: "By Id", Space: paySpace},
		{ID: "pg-by-slug", Name: "By Slug", Description: "resolved by slug"},
		{ID: "pg-ungrouped", Name: "Ungrouped Two", Description: "now described"},
	}
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", rev)
	if err != nil || refusal != nil {
		t.Fatalf("apply 4 (idempotent): err=%v refusal=%v", err, refusal)
	}
	for _, ch := range changes {
		if ch.Outcome != DeclaredUnchanged {
			t.Fatalf("second application changed %q (outcome %s) — not idempotent on Postgres", ch.ID, ch.Outcome)
		}
	}

	// 4. The lost create race (P6): the barrier scripts the winner's
	// row between the loser's absent read and its INSERT — the unique
	// violation, the savepoint rollback and the re-read run for real on
	// Postgres. The barrier's INSERT rebinds (a bare `?` is a syntax
	// error under pgx — the oidc_state_pg_test.go leg exists for the
	// same reason).
	prev := declaredCreateBarrier
	defer func() { declaredCreateBarrier = prev }()
	declaredCreateBarrier = func(tx *sql.Tx, id string) {
		if id != "pg-shared" {
			return
		}
		if _, err := tx.ExecContext(ctx, s.d.Rebind(
			`INSERT INTO projects (id, org_id, slug, space_id, name, description, created_at) VALUES (?, ?, ?, NULL, ?, ?, ?)`),
			id, model.DefaultOrgID, id, "Shared", "the same declaration both nodes carry", time.Now().UnixMilli()); err != nil {
			t.Fatalf("the barrier's seed failed: %v", err)
		}
	}
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", []DeclaredProject{{ID: "pg-shared", Name: "Shared", Description: "the same declaration both nodes carry"}})
	if err != nil {
		t.Fatalf("the loser answered an error: %v", err)
	}
	if refusal != nil {
		t.Fatalf("the loser answered a refusal: %v", refusal)
	}
	if len(changes) != 1 || changes[0].Outcome != DeclaredUnchanged {
		t.Fatalf("the loser's change = %+v, want present and equal (unchanged)", changes)
	}
	if name, description, _ := declaredAt(t, s, "pg-shared"); name != "Shared" || description != "the same declaration both nodes carry" {
		t.Fatalf("row after the race: %q %q", name, description)
	}

	// 5. The refusals (P7's store half): A1, A3, A4, A5 each refuse the
	// WHOLE application on Postgres — nothing written, the first valid
	// entry uncreated, the answer naming line, ordinal and id.
	const orgTwo = "org_pgfixroundtenant0000000002" // 30 bytes: the orgs id column's varchar(30)
	const validFirst = "pg-valid-first"
	refusalCases := []struct {
		name    string
		seed    func(t *testing.T, s *UserStore)
		decls   []DeclaredProject
		wantSub []string
	}{
		{
			name: "A1 foreign org",
			seed: func(t *testing.T, s *UserStore) {
				seedForeignProject(t, s, "pg-foreign-id", orgTwo)
			},
			decls: []DeclaredProject{
				{ID: validFirst, Name: "Valid First", Line: 2, Index: 1},
				{ID: "pg-foreign-id", Name: "Foreign", Line: 4, Index: 2},
			},
			wantSub: []string{"config: projects.yaml", "line 4", "projects[2]", `id "pg-foreign-id" belongs to another organization`},
		},
		{
			name: "A3 name carried",
			seed: func(t *testing.T, s *UserStore) {
				seedProject(t, s, "pg-carrier")
				if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
					`UPDATE projects SET name = 'Carried Name' WHERE id = 'pg-carrier'`)); err != nil {
					t.Fatal(err)
				}
			},
			decls: []DeclaredProject{
				{ID: validFirst, Name: "Valid First", Line: 2, Index: 1},
				{ID: "pg-taker", Name: "Carried Name", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", `projects[2] (id "pg-taker")`, `name "Carried Name" is carried by project "pg-carrier"`},
		},
		{
			name: "A4 slug taken by a virtual project",
			seed: func(t *testing.T, s *UserStore) {
				if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
					`INSERT INTO projects (id, org_id, slug, kind, name, description, created_at) VALUES (?, ?, ?, 'virtual', ?, '', ?)`),
					"pro_pg_fixround_virtual_000000001", model.DefaultOrgID, "pg-collide", "Collide VP", time.Now().UnixMilli()); err != nil {
					t.Fatal(err)
				}
			},
			decls: []DeclaredProject{
				{ID: validFirst, Name: "Valid First", Line: 2, Index: 1},
				{ID: "pg-collide", Name: "Collide", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", `projects[2] (id "pg-collide")`, `id "pg-collide" is taken by the virtual project "Collide VP"`},
		},
		{
			name: "A5 space missing",
			seed: func(t *testing.T, s *UserStore) {},
			decls: []DeclaredProject{
				{ID: validFirst, Name: "Valid First", Line: 2, Index: 1},
				{ID: "pg-spaced", Name: "Spaced", Space: "ghost", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", `projects[2] (id "pg-spaced")`, `space "ghost" does not exist in this org`},
		},
		{
			// The CREATE-path read is the one D1 broke first: an absent
			// id whose declaration is ungrouped read its slug blocker
			// through `? IS NULL` — the exact statement the cure split.
			name: "A4 on the create path, ungrouped target",
			seed: func(t *testing.T, s *UserStore) {
				if _, err := s.d.Write.ExecContext(context.Background(), s.d.Rebind(
					`INSERT INTO projects (id, org_id, slug, kind, name, description, created_at) VALUES (?, ?, ?, 'virtual', ?, '', ?)`),
					"pro_pg_fixround_virtual2_00000002", model.DefaultOrgID, "pg-create-collide", "Create Collide VP", time.Now().UnixMilli()); err != nil {
					t.Fatal(err)
				}
			},
			decls: []DeclaredProject{
				{ID: validFirst, Name: "Valid First", Line: 2, Index: 1},
				{ID: "pg-create-collide", Name: "Create Collide", Line: 4, Index: 2},
			},
			wantSub: []string{"line 4", `projects[2] (id "pg-create-collide")`, `is taken by the virtual project "Create Collide VP"`},
		},
	}
	for _, tc := range refusalCases {
		t.Run(tc.name, func(t *testing.T) {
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
				t.Fatalf("projects rows %d → %d: the refusal wrote rows", before, got)
			}
		})
	}

	// 6. Untouched rows (P3's store half): a hand-made row keeps its
	// fields through an application on Postgres.
	seedProject(t, s, "pg-hand-made")
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`UPDATE projects SET name = ?, description = ?, space_id = ? WHERE id = ?`),
		"Hand Made", "created by the admin API", paySpace, "pg-hand-made"); err != nil {
		t.Fatal(err)
	}
	if _, refusal, err := s.ApplyDeclaredProjects(ctx, "", []DeclaredProject{{ID: "pg-declared-one", Name: "Declared One"}}); err != nil || refusal != nil {
		t.Fatalf("apply: err=%v refusal=%v", err, refusal)
	}
	if name, description, sp := declaredAt(t, s, "pg-hand-made"); name != "Hand Made" || description != "created by the admin API" || sp != paySpace {
		t.Fatalf("undeclared row mutated: %q %q %v", name, description, sp)
	}

	// 7. The repository pair (add-projects-config-repo-key, P3's store
	// half): the write runs the generated SetProjectRepo through the
	// txRebindDB adapter — the rebind is the point on this leg (a bare
	// `?` is a syntax error under pgx, as the barrier's INSERT above
	// recalls). A created row is born with its pair; a present row with
	// a DIFFERING hand-set pair (the route's own statement on the pool)
	// gets the declared pair; the same declarations again write nothing.
	seedProject(t, s, "pg-hand-set")
	setRepoByRoute(t, s, "pg-hand-set", "https://git.example.com/team/old", "gitlab")
	born := declaredPair(t, "https://git.example.com/team/pg-born", "gitlab")
	fresh := declaredPair(t, "https://github.com/team/pg-hand-set", "github")
	pairDecls := []DeclaredProject{
		{ID: "pg-born-with", Name: "Born With", Repo: born},
		{ID: "pg-hand-set", Name: "pg-hand-set", Repo: fresh},
	}
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", pairDecls)
	if err != nil || refusal != nil {
		t.Fatalf("apply 7 (the pair): err=%v refusal=%v", err, refusal)
	}
	if len(changes) != 2 || changes[0].Outcome != DeclaredCreated || changes[0].RepoSet || !sameRepoPair(changes[0].RepoAfter, born) {
		t.Fatalf("the created pair's change = %+v, want created with the pair after", changes)
	}
	if c := changes[1]; c.Outcome != DeclaredUpdated || !c.RepoSet || c.RepoBefore == nil || c.RepoBefore.URL != "https://git.example.com/team/old" || !sameRepoPair(c.RepoAfter, fresh) {
		t.Fatalf("the differing pair's change = %+v, want updated + set, old → %v", c, fresh)
	}
	for id, want := range map[string]*repo.RepoRef{"pg-born-with": born, "pg-hand-set": fresh} {
		if url, provider := declaredRepoAt(t, s, id); url != want.URL || provider != want.Provider {
			t.Fatalf("%s's row carries (%q, %q) on Postgres, want the declared pair (%q, %q)", id, url, provider, want.URL, want.Provider)
		}
	}
	changes, refusal, err = s.ApplyDeclaredProjects(ctx, "", pairDecls)
	if err != nil || refusal != nil {
		t.Fatalf("apply 8 (the pair, idempotent): err=%v refusal=%v", err, refusal)
	}
	for i, c := range changes {
		if c.Outcome != DeclaredUnchanged || c.RepoSet {
			t.Fatalf("the pair's second application on Postgres: change %d = %+v, want unchanged (M3c)", i, c)
		}
	}
}
