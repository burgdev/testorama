// auth.specs ↔ mux parity (spec 08 drift direction): routes_mux_drift_test
// proves mux → OpenAPI table; this file proves mux ↔ auth route table in
// BOTH directions. The middleware resolves routes from the hand-maintained
// specs table BEFORE the mux answers — a route mounted on the mux but
// missing from specs is silently UNREACHABLE (middleware 404), and a spec
// entry not mounted is a dead enforcement rule. Both drift silently unless
// a test fails loudly. Wildcard names ({id} vs {fid}) are normalized to {}
// so the comparison is structural, not cosmetic.
package server

import (
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
)

// normalizePattern collapses a mux pattern's path wildcards ({name},
// {name...}) to {} so auth.APIRouteSpecs entries compare structurally.
func normalizePattern(method, path string) string {
	segs := strings.Split(strings.Trim(path, "/"), "/")
	for i, s := range segs {
		if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") && len(s) > 2 {
			segs[i] = "{}"
		}
	}
	return method + " /" + strings.Join(segs, "/")
}

func TestAuthSpecsMatchMountedMux(t *testing.T) {
	// Bare deps suffice: routes() only registers handler closures, it never
	// invokes them — and it is exactly the production registration path.
	s := &Server{log: slog.Default(), mux: http.NewServeMux()}
	s.routes()

	specs := map[string]bool{}
	for _, p := range auth.APIRouteSpecs() {
		if specs[p] {
			t.Errorf("duplicate auth route spec %q", p)
		}
		specs[p] = true
	}
	if len(specs) == 0 {
		t.Fatal("auth.APIRouteSpecs() returned zero entries — the export is broken")
	}

	mounted := map[string]bool{}
	for _, p := range muxPatterns(t, s.mux) {
		i := strings.IndexByte(p, ' ')
		if i < 0 {
			continue
		}
		method, path := p[:i], p[i+1:]
		if !strings.HasPrefix(path, "/api/v1") {
			continue // /files read path etc. — not the versioned API plane
		}
		mounted[normalizePattern(method, path)] = true
	}
	if len(mounted) == 0 {
		t.Fatal("no /api/v1 routes found mounted — the walk is broken")
	}

	// mux → specs: a mounted-but-unlisted route is unreachable (the
	// middleware 404s it before the mux answers).
	for m := range mounted {
		if !specs[m] {
			t.Errorf("mux route %q is missing from the auth route table (auth buildSpecs) — the middleware denies it before the mux answers, so the route is unreachable; add it to the table", m)
		}
	}
	// specs → mux: an unmounted spec entry is a dead enforcement rule.
	for sp := range specs {
		if !mounted[sp] {
			t.Errorf("auth route spec %q is not mounted on the mux — dead enforcement entry; mount the route or drop the spec", sp)
		}
	}
}
