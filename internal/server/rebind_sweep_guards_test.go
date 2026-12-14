package server_test

// rebind_sweep_guards_test.go — the rebind sweep reader's two guards,
// pinned on synthetic packages (fix-micro-2026-12-05-tools, R4; the item
// fix-server-red-set task 5 routed: "the reader's two unpinned guards
// (F1's shadowing clause, F3's unexported-receiver condition) want a
// synthetic-source test"). The walk is rebindSweepWalk, run over a temp
// directory as it runs over a package's; each guard is read in its own
// source, and each test names the mutant that reds it. Not an IT: no
// database, no server; the sources are parsed, never built.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rebindSweepSynthetic writes src as the one non-test file of a temp
// package and walks it as the sweep walks a real one.
func rebindSweepSynthetic(t *testing.T, name, src string) *rebindSweepReport {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "synthetic.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, err := rebindSweepWalk(rebindSweepPkg{dir: dir, label: "synthetic/" + name})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.skipped) > 0 {
		t.Fatalf("the walk skipped sites of its own fixture: %v", rep.skipped)
	}
	return rep
}

// TestRebindSweepShadowedConstStaysDirty pins F1's shadowing clause: an
// identifier that names a file-level const is the const's text UNLESS a
// parameter or a local of the enclosing function binds the same name —
// then the identifier is that binding, and the site is judged dynamic
// even when the const carries no placeholder. The const read unshadowed
// is the control: it reads clean, so the dirty verdict is the
// shadowing's, not a walk that judges everything dirty. THE NAMED
// MUTANT (M7): the `!fn.shadows(id.Name)` clause dropped from
// rebindSweepFoldQuery — the shadowed site folds as the const, reads
// clean, and this reds.
func TestRebindSweepShadowedConstStaysDirty(t *testing.T) {
	t.Parallel()
	rep := rebindSweepSynthetic(t, "shadowed-const", `package synthetic

import "context"

const probe = "SELECT 1 FROM t WHERE id = 7"

func plain(ctx context.Context, q string) error {
	_, err := tx(ctx).QueryContext(ctx, probe)
	return err
}

func shadowed(ctx context.Context, probe string) error {
	_, err := tx(ctx).QueryContext(ctx, probe)
	return err
}
`)
	if rep.sites != 2 || rep.registered != 2 {
		t.Fatalf("sites = %d, registered = %d; want 2 and 2 (one site per function)", rep.sites, rep.registered)
	}
	if rep.pinSites["plain"] != 1 || rep.pinDirty["plain"] {
		t.Errorf("the control: the unshadowed const read clean=%d dirty=%v; want 1 and false (the const carries no placeholder)", rep.pinSites["plain"], rep.pinDirty["plain"])
	}
	v, ok := violationIn(rep, "shadowed")
	if !ok {
		t.Fatalf("the shadowed parameter was judged as the const (clean): violations %v; want the site dirty — a parameter of the const's name is that parameter, never the const", rep.violations)
	}
	if !strings.Contains(v, "is dynamic") || !strings.Contains(v, "synthetic/shadowed-const/synthetic.go:13 ") {
		t.Errorf("the violation reads %q; want the dynamic arm at the shadowed site's line 13", v)
	}
	if rep.pinSites["shadowed"] != 0 || !rep.pinDirty["shadowed"] {
		t.Errorf("the shadowed function read clean=%d dirty=%v; want 0 and true", rep.pinSites["shadowed"], rep.pinDirty["shadowed"])
	}
}

// TestRebindSweepExportedForwarderStaysDirty pins F3's unexported-receiver
// condition: a pass-through forwarder (a method handing its own query
// parameter to the same-named exec method) is clean only on an
// UNEXPORTED receiver type; on an exported type the same shape stays
// dirty, since another package may hold it. The unexported twin is the
// control: it reads as a pass-through, counted. THE NAMED MUTANT (M8):
// rebindSweepRecvUnexported(fd) replaced by true — the exported
// forwarder reads as a pass-through too, and this reds.
func TestRebindSweepExportedForwarderStaysDirty(t *testing.T) {
	t.Parallel()
	rep := rebindSweepSynthetic(t, "exported-forwarder", `package synthetic

import (
	"context"
	"database/sql"
)

type DBTX struct{ inner *sql.DB }

func (x DBTX) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return x.inner.QueryRowContext(ctx, query, args...)
}

type dbtx struct{ inner *sql.DB }

func (x dbtx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return x.inner.QueryRowContext(ctx, query, args...)
}
`)
	if rep.sites != 2 || rep.registered != 2 {
		t.Fatalf("sites = %d, registered = %d; want 2 and 2 (one site per forwarder)", rep.sites, rep.registered)
	}
	if rep.passThroughSites != 1 {
		t.Errorf("pass-through forwarder sites = %d; want exactly 1 (the unexported twin alone)", rep.passThroughSites)
	}
	if len(rep.violations) != 1 {
		t.Fatalf("violations = %d (%v); want exactly 1: the exported receiver's forwarder stays dirty", len(rep.violations), rep.violations)
	}
	v := rep.violations[0]
	if !strings.Contains(v, "synthetic/exported-forwarder/synthetic.go:11 ") || !strings.Contains(v, "(QueryRowContext)") || !strings.Contains(v, "is dynamic") {
		t.Errorf("the violation reads %q; want the exported forwarder's own site (line 11, the DBTX receiver) on the dynamic arm", v)
	}
}

// violationIn returns the first violation whose parenthesised function
// is fn.
func violationIn(rep *rebindSweepReport, fn string) (string, bool) {
	for _, v := range rep.violations {
		if strings.Contains(v, "("+fn+"):") {
			return v, true
		}
	}
	return "", false
}
