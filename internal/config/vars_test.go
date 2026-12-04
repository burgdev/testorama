// Template-variable service tests, ported from the PoC's
// tests/test_links.py settings section (locked-wins, vars file, env
// allowlist + secret refusal — openspec add-link-templates task 1.2).
package config

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

func newVarsDB(t *testing.T) *db.DB {
	t.Helper()
	dir := t.TempDir()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(dir, "vars.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func withEnv(t *testing.T, kv map[string]string, fn func(t *testing.T)) {
	t.Helper()
	for k, v := range kv {
		old, had := os.LookupEnv(k)
		_ = os.Setenv(k, v) // a test's own env write (its keys are valid names), restored by the cleanup (fix-lint-gosec, R-LG-2)
		t.Cleanup(func() {
			if had {
				_ = os.Setenv(k, old) // a test's own env write (its keys are valid names), restored by the cleanup (fix-lint-gosec, R-LG-2)
			} else {
				os.Unsetenv(k)
			}
		})
	}
	fn(t)
}

// TestLockedVarsWin: stored value renders until the deployment pins the
// name; then locked wins and API writes refuse (PoC test_locked_vars_win).
func TestLockedVarsWin(t *testing.T) {
	old, had := os.LookupEnv("TESTORAMA_VAR_HOST")
	os.Unsetenv("TESTORAMA_VAR_HOST")
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("TESTORAMA_VAR_HOST", old) // a test's own env write (a valid name), restored by the cleanup (fix-lint-gosec, R-LG-2)
		}
	})
	d := newVarsDB(t)
	v := NewVars(d, nil, nil) // resolves the locked layer with the env UNSET
	ctx := context.Background()
	if err := v.Set(ctx, "other", "x", "", "test", ""); err != nil {
		t.Fatal(err)
	}
	if err := v.Set(ctx, "host", "https://from-db", "", "test", ""); err != nil {
		t.Fatal(err)
	}
	if got := v.Effective(ctx)["host"]; got != "https://from-db" {
		t.Fatalf("stored value before lock: %q", got)
	}
	_ = os.Setenv("TESTORAMA_VAR_HOST", "https://locked") // a test's own env write (a valid name), restored by the cleanup (fix-lint-gosec, R-LG-2)
	v2 := NewVars(d, nil, nil)                            // resolves the locked layer with the env set
	if got := v2.Effective(ctx)["host"]; got != "https://locked" {
		t.Fatalf("locked value must win: %q", got)
	}
	if err := v2.Set(ctx, "host", "nope", "", "test", ""); !errors.Is(err, ErrVarLocked) {
		t.Fatalf("write to locked var: %v", err)
	}
	if err := v2.Delete(ctx, "host", "test", ""); !errors.Is(err, ErrVarLocked) {
		t.Fatalf("delete of locked var: %v", err)
	}
	// Env names lowercase: TESTORAMA_VAR_GITLAB_HOST pins gitlab_host.
	os.Unsetenv("TESTORAMA_VAR_HOST")
	_ = os.Setenv("TESTORAMA_VAR_GITLAB_HOST", "https://gl") // a test's own env write (a valid name), restored by the cleanup (fix-lint-gosec, R-LG-2)
	t.Cleanup(func() { os.Unsetenv("TESTORAMA_VAR_GITLAB_HOST") })
	v3 := NewVars(d, nil, nil)
	if got := v3.Effective(ctx)["gitlab_host"]; got != "https://gl" {
		t.Fatalf("env var name lowercased: %q", got)
	}
}

// TestVarsFile: TESTORAMA_VARS_FILE (JSON with {"vars": …} wrapper, YAML
// plain) pins locked values the payload reports locked (PoC
// test_vars_file).
func TestVarsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vars.json")
	if err := os.WriteFile(path, []byte(`{"vars": {"project": "tools/testorama"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	withEnv(t, map[string]string{"TESTORAMA_VARS_FILE": path}, func(t *testing.T) {
		d := newVarsDB(t)
		v := NewVars(d, nil, nil)
		ctx := context.Background()
		if got := v.Effective(ctx)["project"]; got != "tools/testorama" {
			t.Fatalf("vars file value: %q", got)
		}
		p := v.Payload(ctx)
		want := []VarView{{Name: "project", Value: "tools/testorama", Locked: true}}
		if !reflect.DeepEqual(p.Vars, want) {
			t.Fatalf("payload vars = %+v, want %+v", p.Vars, want)
		}
	})

	yml := filepath.Join(dir, "vars.yaml")
	if err := os.WriteFile(yml, []byte("flat: yes\nskipped-bad-name!!: no\nnullval:\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	withEnv(t, map[string]string{"TESTORAMA_VARS_FILE": yml}, func(t *testing.T) {
		v := NewVars(newVarsDB(t), nil, nil)
		ctx := context.Background()
		if got := v.Effective(ctx)["flat"]; got != "yes" {
			t.Fatalf("yaml flat value: %q", got)
		}
		if _, bad := v.Effective(ctx)["skipped-bad-name!!"]; bad {
			t.Fatal("invalid name must be skipped")
		}
		if got := v.Effective(ctx)["nullval"]; got != "" {
			t.Fatalf("null value should be empty: %q", got)
		}
	})

	// A broken file is visible, not fatal: payload carries the error,
	// editable vars still work.
	bad := filepath.Join(dir, "broken.json")
	_ = os.WriteFile(bad, []byte("{nope"), 0o600)
	withEnv(t, map[string]string{"TESTORAMA_VARS_FILE": bad}, func(t *testing.T) {
		d := newVarsDB(t)
		v := NewVars(d, nil, nil)
		if err := v.Set(context.Background(), "edit", "ok", "", "t", ""); err != nil {
			t.Fatal(err)
		}
		p := v.Payload(context.Background())
		if p.VarsFileError == "" {
			t.Fatal("broken vars file must surface in the payload")
		}
		if len(p.Vars) != 1 || p.Vars[0].Name != "edit" {
			t.Fatalf("editable vars must survive: %+v", p.Vars)
		}
	})
}

// TestVarsCRUD: editable set/delete round-trips with descriptions; the
// payload reports origins; delete of an absent name reports not-exist.
func TestVarsCRUD(t *testing.T) {
	d := newVarsDB(t)
	v := NewVars(d, nil, nil)
	ctx := context.Background()
	if err := v.Set(ctx, "gitlab_host", "https://git", "where we host", "t", ""); err != nil {
		t.Fatal(err)
	}
	var en *ErrVarName
	if err := v.Set(ctx, "bad name!", "x", "", "t", ""); !errors.As(err, &en) {
		t.Fatalf("invalid name rejected with: %v", err)
	}
	if err := v.Set(ctx, "gitlab_host", "https://git2", "updated", "t", ""); err != nil {
		t.Fatal(err)
	}
	p := v.Payload(ctx)
	if len(p.Vars) != 1 || p.Vars[0].Value != "https://git2" || p.Vars[0].Description != "updated" || p.Vars[0].Locked {
		t.Fatalf("payload: %+v", p.Vars)
	}
	if err := v.Delete(ctx, "gitlab_host", "t", ""); err != nil {
		t.Fatal(err)
	}
	if err := v.Delete(ctx, "gitlab_host", "t", ""); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("absent delete: %v", err)
	}
	if got := v.Effective(ctx)["gitlab_host"]; got != "" {
		t.Fatalf("deleted value gone: %q", got)
	}
}

// TestEnvAllowlist: TESTORAMA_TEMPLATE_ENV gates {env.*}; secret-shaped
// names are refused regardless; missing names simply absent (PoC
// test_env_allowlist).
func TestEnvAllowlist(t *testing.T) {
	withEnv(t, map[string]string{
		"GITLAB_HOST":            "https://git.example",
		"GITLAB_TOKEN":           "secret",
		"MY_PRIVATE_KEY_PATH":    "/x",
		"TESTORAMA_TEMPLATE_ENV": "GITLAB_HOST,GITLAB_TOKEN,MISSING,MY_PRIVATE_KEY_PATH_PATH,api_key_lower",
	}, func(t *testing.T) {
		_ = os.Setenv("api_key_lower", "x") // lowercase api_key also secret-shaped // a test's own env write (a valid name), restored by the cleanup (fix-lint-gosec, R-LG-2)
		t.Cleanup(func() { os.Unsetenv("api_key_lower") })
		v := NewVars(newVarsDB(t), nil, nil)
		got := v.EnvVars()
		if !reflect.DeepEqual(got, map[string]string{"GITLAB_HOST": "https://git.example"}) {
			t.Fatalf("env vars = %v", got)
		}
	})
}

// TestSetManyAtomic: the batch write is one transaction — a mid-list
// failure (invalid name, locked name) leaves the earlier entries
// unwritten, and audit fires only for committed rows.
func TestSetManyAtomic(t *testing.T) {
	old, had := os.LookupEnv("TESTORAMA_VAR_PINNED")
	os.Unsetenv("TESTORAMA_VAR_PINNED")
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("TESTORAMA_VAR_PINNED", old) // a test's own env write (a valid name), restored by the cleanup (fix-lint-gosec, R-LG-2)
		} else {
			os.Unsetenv("TESTORAMA_VAR_PINNED")
		}
	})
	d := newVarsDB(t)
	var audited []string
	v := NewVars(d, nil, func(actor, action, target, ip string, before, after any) {
		audited = append(audited, target)
	})
	ctx := context.Background()

	// Second entry invalid: nothing lands, nothing audited.
	var nameErr *ErrVarName
	err := v.SetMany(ctx, []VarEntry{
		{Name: "first", Value: "1"},
		{Name: "bad name!", Value: "2"},
	}, "t", "")
	if !errors.As(err, &nameErr) {
		t.Fatalf("invalid name: %v", err)
	}
	if got := v.Effective(ctx)["first"]; got != "" {
		t.Fatalf("rejected batch half-applied: %q", got)
	}
	if len(audited) != 0 {
		t.Fatalf("rolled-back batch must not audit: %v", audited)
	}

	// Same for a locked name mid-list.
	_ = os.Setenv("TESTORAMA_VAR_PINNED", "locked") // a test's own env write (a valid name), restored by the cleanup (fix-lint-gosec, R-LG-2)
	v = NewVars(d, nil, nil)
	err = v.SetMany(ctx, []VarEntry{
		{Name: "second", Value: "1"},
		{Name: "pinned", Value: "nope"},
	}, "t", "")
	if !errors.Is(err, ErrVarLocked) {
		t.Fatalf("locked name: %v", err)
	}
	if got := v.Effective(ctx)["second"]; got != "" {
		t.Fatalf("locked rejection half-applied: %q", got)
	}

	// A clean batch commits together.
	if err := v.SetMany(ctx, []VarEntry{
		{Name: "first", Value: "1"}, {Name: "second", Value: "2", Description: "d"},
	}, "t", ""); err != nil {
		t.Fatal(err)
	}
	if got := v.Effective(ctx); got["first"] != "1" || got["second"] != "2" {
		t.Fatalf("clean batch: %v", got)
	}
}

// TestVarJSONShape: the payload's wire shape matches the proposal
// ({name, value, locked, description} + env list).
func TestVarJSONShape(t *testing.T) {
	d := newVarsDB(t)
	v := NewVars(d, nil, nil)
	ctx := context.Background()
	_ = v.Set(ctx, "host", "https://git", "desc", "t", "")
	_ = v.Set(ctx, "alone", "", "", "t", "")
	raw, err := json.Marshal(v.Payload(ctx))
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{`"locked":false`, `"description":"desc"`, `"value":"https://git"`, `"env":[]`} {
		if !strings.Contains(s, want) {
			t.Errorf("payload JSON missing %s: %s", want, s)
		}
	}
}
