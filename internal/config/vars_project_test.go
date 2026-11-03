// Project-scope template vars tests (openspec add-project-properties):
// project vars CRUD, EffectiveFor resolution (project > global stored >
// deployment-locked — the locked layer still wins), payload layering with
// every origin stated, and atomicity of the batch upsert.
package config

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

func newProjectVarsService(t *testing.T) (*Vars, *db.DB) {
	t.Helper()
	d := newVarsDB(t)
	v := NewVars(d, nil, nil)
	return v, d
}

// TestVarsProjectCRUD: set/list/delete through the project layer, project
// rows never leaking into the global scope.
func TestVarsProjectCRUD(t *testing.T) {
	v, d := newProjectVarsService(t)
	ctx := context.Background()
	seedProjectRow(t, d, "p1")
	seedProjectRow(t, d, "p2")

	if err := v.SetProjectMany(ctx, "p1", []VarEntry{
		{Name: "host", Value: "https://p1.git", Description: "p1 host"},
		{Name: "env", Value: "staging"},
	}, "alice", ""); err != nil {
		t.Fatalf("set: %v", err)
	}
	// second project independent
	if err := v.SetProjectMany(ctx, "p2", []VarEntry{{Name: "host", Value: "https://p2.git"}}, "bob", ""); err != nil {
		t.Fatal(err)
	}
	if got := v.EffectiveFor(ctx, "p1")["host"]; got != "https://p1.git" {
		t.Fatalf("p1 host: %q", got)
	}
	if got := v.EffectiveFor(ctx, "p2")["host"]; got != "https://p2.git" {
		t.Fatalf("p2 host: %q", got)
	}
	// project rows never leak into the global scope
	if _, ok := v.Effective(ctx)["host"]; ok {
		t.Fatal("project var leaked into the global scope")
	}

	// payload layers: project + global + effective
	if err := v.Set(ctx, "host", "https://global.git", "", "admin", ""); err != nil {
		t.Fatal(err)
	}
	if err := v.Set(ctx, "only_global", "x", "", "admin", ""); err != nil {
		t.Fatal(err)
	}
	payload := v.ProjectPayload(ctx, "p1")
	projectLayer := payload["project"].([]VarView)
	globalLayer := payload["global"].([]VarView)
	if len(projectLayer) != 2 || projectLayer[0].Name != "env" {
		t.Fatalf("project layer: %+v", projectLayer)
	}
	if len(globalLayer) != 2 || globalLayer[0].Name != "host" || globalLayer[1].Name != "only_global" {
		t.Fatalf("global layer: %+v", globalLayer)
	}
	eff := map[string]string{}
	for _, e := range payload["effective"].([]VarView) {
		eff[e.Name] = e.Value
	}
	if eff["host"] != "https://p1.git" || eff["only_global"] != "x" {
		t.Fatalf("effective layer: %+v", eff)
	}

	// delete: project row gone, global fallback reappears
	if err := v.DeleteProject(ctx, "p1", "host", "alice", ""); err != nil {
		t.Fatal(err)
	}
	if err := v.DeleteProject(ctx, "p1", "host", "alice", ""); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("delete missing: %v", err)
	}
	if got := v.EffectiveFor(ctx, "p1")["host"]; got != "https://global.git" {
		t.Fatalf("fallback after delete: %q", got)
	}
}

// TestVarsProjectLockedWins: the deployment pin beats project rows too.
func TestVarsProjectLockedWins(t *testing.T) {
	withEnv(t, map[string]string{"TESTORAMA_VAR_HOST": "https://locked.git"}, func(t *testing.T) {
		v, d := newProjectVarsService(t)
		ctx := context.Background()
		seedProjectRow(t, d, "p1")
		if err := v.SetProjectMany(ctx, "p1", []VarEntry{{Name: "host", Value: "https://p1.git"}},
			"alice", ""); !errors.Is(err, ErrVarLocked) {
			t.Fatalf("locked project write: %v", err)
		}
		if got := v.EffectiveFor(ctx, "p1")["host"]; got != "https://locked.git" {
			t.Fatalf("locked render: %q", got)
		}
	})
}

// TestVarsProjectAtomic: a mid-batch failure (invalid name) rolls the whole
// list back — SetMany's contract.
func TestVarsProjectAtomic(t *testing.T) {
	v, d := newProjectVarsService(t)
	ctx := context.Background()
	seedProjectRow(t, d, "p1")
	err := v.SetProjectMany(ctx, "p1", []VarEntry{
		{Name: "ok", Value: "1"},
		{Name: "not a name", Value: "2"},
	}, "alice", "")
	var nameErr *ErrVarName
	if !errors.As(err, &nameErr) {
		t.Fatalf("want ErrVarName, got %v", err)
	}
	stored, serr := v.StoredProject(ctx, "p1")
	if serr != nil {
		t.Fatal(serr)
	}
	if len(stored) != 0 {
		t.Fatalf("partial batch committed: %+v", stored)
	}
}

// seedProjectRow inserts the projects row the FKs need.
func seedProjectRow(t *testing.T, d *db.DB, id string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, id, id); err != nil {
		t.Fatal(err)
	}
}
