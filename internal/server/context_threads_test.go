package server

// The context class's tests (openspec fix-lint-context, task 1, design 7):
// the export job's DETACH observed where its writer runs (M-C2 the values
// kept, M-C3 the cancellation dropped), and the THREADS that reach a
// query (M-C4: a cancelled context stops the work). Each leg is red under
// its named mutant: the request's live context in place of the detached
// one, a bare context in place of the detached one, a bare context in
// place of the threaded one.

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/plugin"
)

// TestExportJobRunsDetachedFromRequest pins exportOrStreamCSV's async
// branch (routes_query.go): the export job must outlive the request, so
// its writer runs on the request's context WITHOUT its cancellation.
// M-C2: the writer's context carries the requester's principal (the
// standing-filter boundary reads it; the run-3 regression). M-C3: the
// request's cancel, landed AFTER the 202 and BEFORE the writer runs,
// does not reach the writer. Mutants: `jobCtx := r.Context()` turns the
// M-C3 leg red (context canceled); `jobCtx := context.Background()`
// turns the M-C2 leg red (no principal).
func TestExportJobRunsDetachedFromRequest(t *testing.T) {
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.ExportCapRows = 1 })
	p := &auth.Principal{Kind: auth.KindKey, ID: "key-export", Name: "exporter", OrgID: "org-export"}
	reqCtx, cancelReq := context.WithCancel(context.Background())
	reqCtx = auth.WithOrg(auth.WithPrincipal(reqCtx, p), "org-export")
	r := httptest.NewRequest(http.MethodGet, "/api/v1/projects/p/testruns?format=csv", nil).WithContext(reqCtx)
	w := httptest.NewRecorder()

	// The writer blocks until the test has cancelled the request: the
	// order (response, cancel, THEN the writer reads its context) is
	// forced, never raced.
	type writerView struct {
		principal *auth.Principal
		org       string
		err       error
	}
	release := make(chan struct{})
	seen := make(chan writerView, 1)
	write := func(ctx context.Context, _ io.Writer) (int, *ingest.APIError) {
		<-release
		seen <- writerView{auth.PrincipalFromContext(ctx), auth.OrgFromContext(ctx), ctx.Err()}
		return 1, nil
	}
	count := func(context.Context) (int64, *ingest.APIError) { return 2, nil } // over the cap of 1: the async branch

	e.srv.exportOrStreamCSV(w, r, "testruns.csv", write, count)
	if w.Code != http.StatusAccepted {
		t.Fatalf("over the cap: want 202 (the async job), got %d %s", w.Code, w.Body.String())
	}
	// The response is written; the client goes away; the job's writer
	// runs only now.
	cancelReq()
	close(release)
	// Bounded: a job runner that never starts the writer fails here
	// instead of hanging until the recipe's timeout.
	var got writerView
	select {
	case got = <-seen:
	case <-time.After(30 * time.Second):
		t.Fatal("the export job's writer never ran")
	}
	if got.principal == nil || got.principal.ID != "key-export" {
		t.Fatalf("M-C2: the export job's writer must run under the requester's principal, got %+v", got.principal)
	}
	if got.org != "org-export" {
		t.Fatalf("M-C2: the export job's writer must run under the requester's org, got %q", got.org)
	}
	if got.err != nil {
		t.Fatalf("M-C3: the request's cancel must not reach the export job's writer, got %v", got.err)
	}
}

// TestBuildPluginViewsReadsOnRequestContext pins the thread of
// buildPluginViews (routes_plugin.go): the registrations' read takes the
// request's context (M-C4), so a cancelled context stops it before the
// query runs, where a bare context would have read on. Mutant:
// `tokens.List(context.Background())` turns the first leg red (no error).
func TestBuildPluginViewsReadsOnRequestContext(t *testing.T) {
	e := bootSweepEnv(t, nil)
	rt := &pluginRuntime{host: plugin.NewHost(plugin.Options{}, nil, nil)}
	tokens := plugin.NewTokenStore(e.dbh, []byte("context-threads-pepper"))
	s := &Server{}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.buildPluginViews(cancelled, rt, tokens); !errors.Is(err, context.Canceled) {
		t.Fatalf("M-C4: a cancelled request context must stop the registrations' read, got err=%v", err)
	}
	// The live context reads the (empty) registrations: the thread
	// carries, it does not refuse.
	views, err := s.buildPluginViews(context.Background(), rt, tokens)
	if err != nil || len(views) != 0 {
		t.Fatalf("live context: want no views and no error, got %d views, err=%v", len(views), err)
	}
}

// gateProbeKey is the test-only key of a value placed on the context
// handed to the viewer gate, to prove the derived context is built on the
// one the gate was GIVEN (a type declaration, not a global).
type gateProbeKey struct{}

// TestViewerProjectGateDerivesFromGivenContext pins the viewer gate's
// thread (routes_reports.go, fix-lint-context): viewerProjectGate takes
// the request's context and returns the one the tree rides below it,
// derived from the context it was GIVEN: the principal IN CONTEXT and the
// org stamped (the values the tree read before the thread, unchanged),
// and the caller's cancellation reaching it (a client that went away
// stops the reads below the gate). The principal and org legs pin the
// gate's OWN stamping: the gate puts both there itself (va.principal,
// viewerOrgGate), so they hold under any derivation and prove nothing
// about it. The derivation is pinned by the other two legs: a value
// placed on the given context (the probe) must come back, and the
// caller's cancellation must reach the result. The cancellation leg
// hands the gate a dead ctx beside a LIVE request on purpose: the org
// gate's own read runs on the request and refuses 503 under a dead
// request before any derivation, so the derivation is pinned on its own.
// Mutant: the gate deriving from context.Background() (or from the
// request beside its argument) turns the cancellation leg red (no error)
// and the probe-value leg red (the given context's value dropped); the
// principal and org legs stay green under it.
func TestViewerProjectGateDerivesFromGivenContext(t *testing.T) {
	e := bootSweepEnv(t, nil)
	scopes, err := auth.ParseScopeSet([]string{"testruns:read"})
	if err != nil {
		t.Fatal(err)
	}
	p := &auth.Principal{Kind: auth.KindKey, ID: "key-viewer", Name: "viewer", OrgID: "org-viewer", Scopes: scopes}
	va := &viewerAuthState{principal: p, keyLane: true}

	live := httptest.NewRequest(http.MethodGet, "/testruns/run-x/report/", nil)
	got, ok := e.srv.viewerProjectGate(context.WithValue(live.Context(), gateProbeKey{}, "carried"), httptest.NewRecorder(), live, va, "project-unknown")
	if !ok {
		t.Fatal("live context: the gate must pass (the key holds testruns:read)")
	}
	if q := auth.PrincipalFromContext(got); q == nil || q.ID != "key-viewer" {
		t.Fatalf("the derived context must carry the principal, got %+v", q)
	}
	if org := auth.OrgFromContext(got); org != "org-viewer" {
		t.Fatalf("the derived context must carry the org stamp, got %q", org)
	}
	if v, _ := got.Value(gateProbeKey{}).(string); v != "carried" {
		t.Fatalf("the derived context must keep the values of the context it was GIVEN, got %q", v)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	got, ok = e.srv.viewerProjectGate(cancelled, httptest.NewRecorder(), live, va, "project-unknown")
	if !ok {
		t.Fatal("a dead ctx beside a live request: the gate's own reads run on the request and pass")
	}
	if !errors.Is(got.Err(), context.Canceled) {
		t.Fatalf("the caller's cancellation must reach the context the tree rides below the gate, got err=%v", got.Err())
	}
}

// TestCleanupContextDetachesFromParent pins the detach's cleanup form
// (fix-lint-context R-LC-2, design 3.2's no-seam helper) that stopRuntime
// and the notify plane's old-generation drain take: M-C2 the parent's
// value is kept; M-C3 the parent's cancel, already landed (stopRuntime's
// watchCtx is always dead when it runs), does not reach the cleanup; the
// parent's deadline is dropped and the budget's is the one it carries.
func TestCleanupContextDetachesFromParent(t *testing.T) {
	type probeKey struct{}
	parent, cancelParent := context.WithTimeout(context.WithValue(context.Background(), probeKey{}, "kept"), time.Millisecond)
	cancelParent()
	const budget = time.Hour
	before := time.Now()
	ctx, cancel := cleanupContext(parent, budget)
	defer cancel()
	if got, _ := ctx.Value(probeKey{}).(string); got != "kept" {
		t.Fatalf("M-C2: the cleanup context must keep the parent's values, got %q", got)
	}
	if err := ctx.Err(); err != nil {
		t.Fatalf("M-C3: a dead parent must not reach the cleanup, got %v", err)
	}
	if dl, ok := ctx.Deadline(); !ok || dl.Before(before.Add(budget-time.Minute)) {
		t.Fatalf("the cleanup runs on its own budget, never the parent's deadline: got %v (ok=%v)", dl, ok)
	}
	cancel()
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatalf("the cleanup's own cancel must end it, got %v", ctx.Err())
	}
}
