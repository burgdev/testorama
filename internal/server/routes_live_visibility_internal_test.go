// routes_live_visibility_internal_test.go — white-box tests (package
// server) for the SSE gate's TTL-bounded boundary re-resolution
// (add-user-management slice 3, review fix): a boundary added
// mid-connection takes effect within the window without a reconnect,
// a tightened/revoked boundary drops the seen cache, and run-keyed
// frames with an EMPTY project id go through the same run-keyed check.
package server

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/live"
	"github.com/burgdev/testorama/internal/query"
)

// newSSEGateEnv builds a minimal Server whose query service resolves the
// boundary from a mutable predicate (the test flips it like an admin
// writing an assignment) for the principal in ctx.
func newSSEGateEnv(t *testing.T) (*Server, *string, context.Context) {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	must := func(q string, args ...any) {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES ('alpha', 'alpha', 1)`)
	for _, r := range []struct{ id, platform, lifecycle string }{
		{"run-im910", "im910", "finished"},
		{"run-elara", "elara", "finished"},
	} {
		must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at)
			VALUES (?, 'alpha', ?, ?, 1000)`, r.id, "ref-"+r.id, r.lifecycle)
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source)
			VALUES (?, 'label.platform', ?, 'file')`, r.id, r.platform)
	}
	pred := new(string) // "" = no boundary
	q := query.NewService(d, query.ExportOptions{})
	q.Standing = func(ctx context.Context, project string) (*query.Visibility, error) {
		if *pred == "" {
			return nil, nil
		}
		return query.NewVisibility([]query.StandingPredicate{
			{Source: "group:g", Predicate: *pred}})
	}
	s := &Server{db: d, q: q}
	pctx := auth.WithPrincipal(ctx, &auth.Principal{Kind: auth.KindUser, ID: "u1"})
	return s, pred, pctx
}

func TestSSEGateTTLReResolution(t *testing.T) {
	oldTTL := sseGateTTL
	sseGateTTL = 40 * time.Millisecond
	t.Cleanup(func() { sseGateTTL = oldTTL })
	s, pred, ctx := newSSEGateEnv(t)

	// Subscribed with NO boundary: everything passes.
	g := s.newSSEGate(ctx, []string{"project.alpha"})
	if g == nil {
		t.Fatal("a user principal's gate must exist even when currently empty")
	}
	if !g.allow(ctx, live.Frame{TestRunID: "run-elara", ProjectID: "alpha"}) {
		t.Fatal("boundary-free session must pass")
	}

	// A boundary is ADDED mid-connection: within the TTL window the gate
	// re-resolves and the invisible run stops passing — no reconnect.
	*pred = "label.platform == im910"
	time.Sleep(2 * sseGateTTL)
	if g.allow(ctx, live.Frame{TestRunID: "run-elara", ProjectID: "alpha"}) {
		t.Fatal("boundary added mid-connection never took effect")
	}
	if !g.allow(ctx, live.Frame{TestRunID: "run-im910", ProjectID: "alpha"}) {
		t.Fatal("visible run denied under the new boundary")
	}

	// Tightening: the boundary narrows to exclude run-im910 — the seen
	// cache (run-im910 = visible) must DROP on re-resolution.
	*pred = "label.platform == elara"
	time.Sleep(2 * sseGateTTL)
	if g.allow(ctx, live.Frame{TestRunID: "run-im910", ProjectID: "alpha"}) {
		t.Fatal("tightened boundary did not drop the cached run")
	}

	// Revocation: no boundary again — everything reopens within the window.
	*pred = ""
	time.Sleep(2 * sseGateTTL)
	if !g.allow(ctx, live.Frame{TestRunID: "run-im910", ProjectID: "alpha"}) {
		t.Fatal("revoked boundary kept gating")
	}
}

func TestSSEGateEmptyProjectFrame(t *testing.T) {
	oldTTL := sseGateTTL
	sseGateTTL = time.Hour // no refresh interference: one resolution
	t.Cleanup(func() { sseGateTTL = oldTTL })
	s, pred, ctx := newSSEGateEnv(t)

	// Run-keyed frame with an EMPTY project id goes through the run-keyed
	// check: invisible under an active boundary, visible when admitted.
	*pred = "label.platform == im910"
	g := s.newSSEGate(ctx, []string{"project.alpha"})
	if g.allow(ctx, live.Frame{TestRunID: "run-elara"}) {
		t.Fatal("empty-project frame about an invisible run passed")
	}
	if !g.allow(ctx, live.Frame{TestRunID: "run-im910"}) {
		t.Fatal("empty-project frame about a visible run denied")
	}
	// An unknown run under a gated session is fail-closed.
	if g.allow(ctx, live.Frame{TestRunID: "run-nope"}) {
		t.Fatal("unknown run passed a gated session")
	}

	// A session with no boundary anywhere keeps passing run-keyed frames
	// (the pre-fix behavior for boundary-free subscribers, preserved).
	*pred = ""
	g2 := s.newSSEGate(ctx, []string{"project.alpha"})
	if !g2.allow(ctx, live.Frame{TestRunID: "run-nope"}) {
		t.Fatal("boundary-free session must pass run-keyed frames")
	}
}
