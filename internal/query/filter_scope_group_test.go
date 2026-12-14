package query

// The scope group's write promise (openspec
// fix-filter-group-membership-persist, auth-tenancy "Saved-filter scoping
// and per-viewer favorites"): `groupId` names the access-boundary group of
// the group scope ALONE. A body naming one outside that scope is refused
// 400 before any role is asked: never stored, never discarded. The group
// scope names an existing group (400 without one, 404 an unknown one); an
// unchanged scope and group are kept; leaving the scope clears the stored
// group. The display grouping (the `group` NAME, the Settings surface's
// filter groups) is another axis and rides the owner's content edit.
//
// THE FINDING (the proposal's measure): the Settings editor sent a filter
// group's id through this field on a filter outside the group scope; the
// update answered 200 and cleared it, the create answered 201 without it.
// The pins red on that tip at P1, P2, P4, P5's last leg; P3, P6 and P7
// stand as the tip has them (design 4).
import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// scopeRowT is the stored row's scope columns: everything a refused write
// could have touched.
type scopeRowT struct {
	scope, owner, group, groupID, name string
	updated                            int64
}

// scopeRow reads the stored truth (never the answer's echo of it).
func scopeRow(t *testing.T, s *Service, id string) scopeRowT {
	t.Helper()
	var r scopeRowT
	err := s.db.Read.QueryRow(s.db.Rebind(
		`SELECT scope, owner, group_name, group_id, name, updated_at FROM saved_filters WHERE id = ?`), id).
		Scan(&r.scope, &r.owner, &r.group, &r.groupID, &r.name, &r.updated)
	if err != nil {
		t.Fatalf("read %s: %v", id, err)
	}
	return r
}

func wantScopeErr(t *testing.T, what string, aerr *ingest.APIError, status int, code string) {
	t.Helper()
	if aerr == nil {
		t.Fatalf("%s: want %d %s, got success", what, status, code)
	}
	if aerr.Status != status || (code != "" && aerr.Code != code) {
		t.Fatalf("%s: want %d %s, got %d %s (%s)", what, status, code, aerr.Status, aerr.Code, aerr.Message)
	}
}

func TestSavedFilterScopeGroupWrites(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	groupA, groupB := seedScopeGroups(t, s)
	const org, proj = model.DefaultOrgID, "proj"
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatal(err)
	}
	editor := &FilterViewer{Actor: "user:editor", Groups: []string{groupA}}
	maintainer := &FilterViewer{Actor: "user:maint", SharedWrite: true}
	expr := "lifecycle == finished"
	mk := func(t *testing.T, name, scope, groupID string, fv *FilterViewer) *SavedFilter {
		t.Helper()
		f, aerr := s.CreateFilter(ctx, org, proj, name, expr, "", false, "", 0, scope, groupID, fv)
		if aerr != nil {
			t.Fatalf("create %s: %v", name, aerr)
		}
		return f
	}
	put := func(id string, fv *FilterViewer, name, group, scope, groupID *string) (*SavedFilter, *ingest.APIError) {
		return s.UpdateFilter(ctx, org, proj, id, name, nil, nil, nil, group, nil, scope, groupID, fv)
	}

	t.Run("P1 the refusal on update: a named scope group outside the group scope is 400 and the row does not move", func(t *testing.T) {
		// The Settings editor's own wire (a name, an expression and a scope
		// group) on a project filter: refused by a maintainer and in none
		// mode. On the tip: 200 and the id dropped.
		shared := mk(t, "everyone", FilterScopeProject, "", maintainer)
		before := scopeRow(t, s, shared.ID)
		_, aerr := put(shared.ID, maintainer, strPtr("everyone"), nil, nil, strPtr(groupA))
		wantScopeErr(t, "a named scope group on a project filter (maintainer)", aerr, 400, "bad-filter-body")
		if after := scopeRow(t, s, shared.ID); after != before {
			t.Fatalf("a refused write moved the row: %+v -> %+v", before, after)
		}
		_, aerr = put(shared.ID, nil, nil, nil, nil, strPtr(groupA))
		wantScopeErr(t, "a named scope group on a project filter (none mode)", aerr, 400, "bad-filter-body")
		if after := scopeRow(t, s, shared.ID); after != before {
			t.Fatalf("a refused write moved the row: %+v -> %+v", before, after)
		}
		// ...and by a caller with no role at all (the tip: 403 filter-forbidden).
		_, aerr = put(shared.ID, &FilterViewer{Actor: "anonymous"}, nil, nil, nil, strPtr(groupA))
		wantScopeErr(t, "a named scope group on a project filter (an anonymous caller)", aerr, 400, "bad-filter-body")
		if after := scopeRow(t, s, shared.ID); after != before {
			t.Fatalf("a refused write moved the row: %+v -> %+v", before, after)
		}
	})

	t.Run("P2 the developer's road: the same wire on the owner's own filter is 400, never a 403 re-scoping; the group NAME is the owner's edit", func(t *testing.T) {
		// The body is wrong whoever sends it: the developer's 403 named an
		// act (a re-scoping) the owner never attempted.
		own := mk(t, "mine", FilterScopePersonal, "", editor)
		before := scopeRow(t, s, own.ID)
		_, aerr := put(own.ID, editor, strPtr("mine"), nil, nil, strPtr(groupA))
		wantScopeErr(t, "a named scope group on the developer's own filter", aerr, 400, "bad-filter-body")
		if after := scopeRow(t, s, own.ID); after != before {
			t.Fatalf("a refused write moved the row: %+v -> %+v", before, after)
		}
		// The lawful wire beside it: the group NAME is a content edit.
		f, aerr := put(own.ID, editor, nil, strPtr("Regression"), nil, nil)
		if aerr != nil || f == nil || f.Group != "Regression" || f.Scope != FilterScopePersonal || f.FilterGroupID != "" {
			t.Fatalf("the group NAME on the developer's own filter: %v %+v", aerr, f)
		}
		if after := scopeRow(t, s, own.ID); after.group != "Regression" || after.scope != FilterScopePersonal || after.groupID != "" {
			t.Fatalf("the group NAME was not stored alone: %+v", after)
		}
	})

	t.Run("P3 an empty scope group on another scope is no re-scoping", func(t *testing.T) {
		// An empty `groupId` on another scope asks for what is stored: the
		// update runs as any update does, the scope and the group as they
		// were, and nothing else is promised (design S2).
		own := mk(t, "solo-mine", FilterScopePersonal, "", editor)
		shared := mk(t, "solo-shared", FilterScopeProject, "", maintainer)
		beforeOwn, beforeShared := scopeRow(t, s, own.ID), scopeRow(t, s, shared.ID)
		if _, aerr := put(own.ID, editor, nil, nil, nil, strPtr("")); aerr != nil {
			t.Fatalf("an empty scope group on the developer's own filter: %v", aerr)
		}
		if _, aerr := put(shared.ID, maintainer, nil, nil, nil, strPtr("")); aerr != nil {
			t.Fatalf("an empty scope group on a project filter: %v", aerr)
		}
		afterOwn, afterShared := scopeRow(t, s, own.ID), scopeRow(t, s, shared.ID)
		kept := func(what string, before, after scopeRowT) {
			t.Helper()
			if after.scope != before.scope || after.owner != before.owner || after.group != before.group || after.groupID != before.groupID {
				t.Fatalf("an empty scope group re-scoped %s: %+v -> %+v", what, before, after)
			}
		}
		kept("the developer's filter", beforeOwn, afterOwn)
		kept("the project filter", beforeShared, afterShared)
	})

	t.Run("P4 the refusal on create: the create path shares the promise, writes no row, and refuses before any role is asked", func(t *testing.T) {
		n := len(s.listFiltersSync(ctx, org, proj, nil))
		for _, sc := range []string{"", FilterScopePersonal, FilterScopeProject} {
			_, aerr := s.CreateFilter(ctx, org, proj, "posted", expr, "", false, "", 0, sc, groupA, maintainer)
			wantScopeErr(t, "create naming a scope group outside the group scope ("+sc+")", aerr, 400, "bad-filter-body")
		}
		// No role to ask (none mode).
		_, aerr := s.CreateFilter(ctx, org, proj, "posted", expr, "", false, "", 0, "", groupA, nil)
		wantScopeErr(t, "create naming a scope group, none mode", aerr, 400, "bad-filter-body")
		// ...and by a caller with no role at all, on the default and on the project
		// scope (the tip: 201 as the caller's own personal filter; 403).
		anonymous := &FilterViewer{Actor: "anonymous"}
		_, aerr = s.CreateFilter(ctx, org, proj, "posted", expr, "", false, "", 0, "", groupA, anonymous)
		wantScopeErr(t, "create naming a scope group, an anonymous caller", aerr, 400, "bad-filter-body")
		_, aerr = s.CreateFilter(ctx, org, proj, "posted", expr, "", false, "", 0, FilterScopeProject, groupA, anonymous)
		wantScopeErr(t, "create naming the project scope and a scope group, an anonymous caller", aerr, 400, "bad-filter-body")
		// ...and by an editor naming the project scope: the body's refusal, never the role
		// check's 403 (on the tip: 403). The role check itself stands where no group is named.
		_, aerr = s.CreateFilter(ctx, org, proj, "posted", expr, "", false, "", 0, FilterScopeProject, groupA, editor)
		wantScopeErr(t, "create naming the project scope and a scope group, by an editor", aerr, 400, "bad-filter-body")
		_, aerr = s.CreateFilter(ctx, org, proj, "posted", expr, "", false, "", 0, FilterScopeProject, "", editor)
		wantScopeErr(t, "create naming the project scope alone, by an editor (the role check)", aerr, 403, "filter-scope-forbidden")
		if got := len(s.listFiltersSync(ctx, org, proj, nil)); got != n {
			t.Fatalf("a refused create wrote a row: %d -> %d", n, got)
		}
	})

	t.Run("P5 leaving the group scope clears the stored group; naming one on the way out is 400", func(t *testing.T) {
		crew := mk(t, "crew", FilterScopeGroup, groupA, maintainer)
		if f, aerr := put(crew.ID, maintainer, nil, nil, strPtr(FilterScopePersonal), nil); aerr != nil ||
			f.Scope != FilterScopePersonal || f.Owner != maintainer.Actor || f.FilterGroupID != "" {
			t.Fatalf("group -> personal: %v %+v", aerr, f)
		}
		crew2 := mk(t, "crew2", FilterScopeGroup, groupB, maintainer)
		if f, aerr := put(crew2.ID, maintainer, nil, nil, strPtr(FilterScopeProject), nil); aerr != nil ||
			f.Scope != FilterScopeProject || f.FilterGroupID != "" {
			t.Fatalf("group -> project: %v %+v", aerr, f)
		}
		// On the tip: 200 and the named group dropped.
		crew3 := mk(t, "crew3", FilterScopeGroup, groupA, maintainer)
		before := scopeRow(t, s, crew3.ID)
		_, aerr := put(crew3.ID, maintainer, nil, nil, strPtr(FilterScopeProject), strPtr(groupA))
		wantScopeErr(t, "leaving the group scope while naming a group", aerr, 400, "bad-filter-body")
		if after := scopeRow(t, s, crew3.ID); after != before {
			t.Fatalf("a refused write moved the row: %+v -> %+v", before, after)
		}
	})

	t.Run("P6 entering the group scope names an existing group", func(t *testing.T) {
		solo := mk(t, "solo", FilterScopePersonal, "", maintainer)
		_, aerr := put(solo.ID, maintainer, nil, nil, strPtr(FilterScopeGroup), nil)
		wantScopeErr(t, "entering the group scope without a group", aerr, 400, "bad-filter-body")
		_, aerr = put(solo.ID, maintainer, nil, nil, strPtr(FilterScopeGroup), strPtr("nope"))
		wantScopeErr(t, "entering the group scope naming no existing group", aerr, 404, "group-not-found")
		if f, aerr := put(solo.ID, maintainer, nil, nil, strPtr(FilterScopeGroup), strPtr(groupA)); aerr != nil ||
			f.Scope != FilterScopeGroup || f.FilterGroupID != groupA {
			t.Fatalf("entering the group scope with an existing group: %v %+v", aerr, f)
		}
	})

	t.Run("P7 the keep: an update naming the filter's own scope and group again keeps them", func(t *testing.T) {
		solo := mk(t, "kept", FilterScopeGroup, groupA, maintainer)
		for _, b := range []struct {
			what             string
			name, scope, gid *string
		}{{"the name alone", strPtr("kept renamed"), nil, nil},
			{"the scope alone", nil, strPtr(FilterScopeGroup), nil},
			{"the scope and its group", nil, strPtr(FilterScopeGroup), strPtr(groupA)},
			{"the group alone", nil, nil, strPtr(groupA)}} {
			f, aerr := put(solo.ID, maintainer, b.name, nil, b.scope, b.gid)
			if aerr != nil || f.Scope != FilterScopeGroup || f.FilterGroupID != groupA {
				t.Fatalf("keep (%s): %v %+v", b.what, aerr, f)
			}
		}
	})
}

// TestStrandedGroupScopedFilterBackstop pins G2 (openspec
// fix-product-follow-ups-batch-3, item 5A): a pre-existing scope='group' row
// whose group_id is absent from groups never surfaces in ListFilters and
// answers 404 on GetFilter/UpdateFilter/DeleteFilter for every viewer
// (member, maintainer, admin, and none-mode nil viewer).
func TestStrandedGroupScopedFilterBackstop(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	groupA, _ := seedScopeGroups(t, s)
	const org, proj = model.DefaultOrgID, "proj"
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatal(err)
	}
	maintainer := &FilterViewer{Actor: "user:maint", SharedWrite: true}
	validGrp, aerr := s.CreateFilter(ctx, org, proj, "Valid Group", "lifecycle == finished", "", false, "", 0, FilterScopeGroup, groupA, maintainer)
	if aerr != nil {
		t.Fatalf("create valid group filter: %v", aerr)
	}
	validProj, aerr := s.CreateFilter(ctx, org, proj, "Valid Project", "lifecycle == finished", "", false, "", 0, FilterScopeProject, "", maintainer)
	if aerr != nil {
		t.Fatalf("create valid project filter: %v", aerr)
	}
	const orphanID = "flt_stranded_orphan"
	const missingGroupID = "grp_missing_orphan"
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO saved_filters (id, org_id, project_id, name, filter, scope, owner, group_id, created_at, updated_at)
		 VALUES (?, ?, ?, 'Stranded Group', 'lifecycle == finished', 'group', '', ?, 1, 1)`),
		orphanID, org, proj, missingGroupID); err != nil {
		t.Fatalf("insert stranded filter: %v", err)
	}

	viewers := []struct {
		name string
		fv   *FilterViewer
	}{
		{"member", &FilterViewer{Actor: "user:member", Groups: []string{missingGroupID, groupA}}},
		{"maintainer", maintainer},
		{"admin", &FilterViewer{Actor: "admin", Admin: true, SharedWrite: true}},
		{"none-mode", nil},
	}
	for _, tc := range viewers {
		t.Run(tc.name, func(t *testing.T) {
			list, lerr := s.ListFilters(ctx, org, proj, tc.fv)
			if lerr != nil {
				t.Fatalf("ListFilters: %v", lerr)
			}
			var sawOrphan, sawValidGrp, sawValidProj bool
			for _, f := range list {
				switch f.ID {
				case orphanID:
					sawOrphan = true
				case validGrp.ID:
					sawValidGrp = true
				case validProj.ID:
					sawValidProj = true
				}
			}
			if sawOrphan {
				t.Fatalf("ListFilters leaked stranded group filter %s to %s", orphanID, tc.name)
			}
			if !sawValidGrp || !sawValidProj {
				t.Fatalf("ListFilters dropped valid filters (validGrp=%v validProj=%v)", sawValidGrp, sawValidProj)
			}
			if _, gerr := s.GetFilter(ctx, org, proj, orphanID, tc.fv); gerr == nil || gerr.Status != 404 {
				t.Fatalf("GetFilter stranded: want 404, got %v", gerr)
			}
			if _, uerr := s.UpdateFilter(ctx, org, proj, orphanID, strPtr("Renamed"), nil, nil, nil, nil, nil, nil, nil, tc.fv); uerr == nil || uerr.Status != 404 {
				t.Fatalf("UpdateFilter stranded: want 404, got %v", uerr)
			}
			if derr := s.DeleteFilter(ctx, org, proj, orphanID, tc.fv); derr == nil || derr.Status != 404 {
				t.Fatalf("DeleteFilter stranded: want 404, got %v", derr)
			}
		})
	}
}
