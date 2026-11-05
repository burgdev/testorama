// Reverse drift check (spec 10): openapi_test.go proves table → mux (every
// documented route is really mounted, via HTTP probes); this file proves
// the other direction, mux → table — every route the mux actually mounts
// under /api/v1 must appear in the apiRoutes table behind
// server.OpenAPIRoutes(), so a new route cannot silently ship without an
// OpenAPI entry (and therefore without the golden artifact regenerating).
//
// http.ServeMux exposes no enumeration API, so the routing tree is walked
// read-only through reflection. The walk is loud, never silent: if the
// stdlib's internal shape changes, this fails with a clear message instead
// of quietly passing. Field access uses only read operations (String,
// MapKeys, Index, Elem), which reflect permits on unexported fields.
package server

import (
	"log/slog"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// undocumentedAPIPrefixes lists mounted /api/v1 subtrees that are
// deliberately absent from the public OpenAPI table. It must stay empty:
// anything here is a conscious, reviewed decision to run an undocumented
// API plane (add an entry only with a comment saying why).
//
// add-storage-analytics-retention (TEMPORARY, orchestrator-gated): the
// usage API + the pin rung ship as code (handlers, auth specs, tests)
// while a PARALLEL LANE owns api/openapi-v1.json — this change must not
// regenerate the golden. The follow-up pass moves these into apiRoutes
// (server/openapi.go) + regenerates the artifact with `just openapi` and
// DELETES these entries (adding them to the OpenAPI table first, so the
// golden regen and the prefix removal land together).
var undocumentedAPIPrefixes = []string{
	"/api/v1/admin/usage",                                 // GET — storage usage analytics (A8)
	"/api/v1/projects/{project}/testruns/{testRun}/pin",   // POST — retention pin rung
	"/api/v1/projects/{project}/testruns/{testRun}/unpin", // POST — retention pin rung
}

// muxPattern collects every pattern registered on mux by walking the
// ServeMux routing tree (host level → method level → path segments).
func muxPatterns(t *testing.T, mux *http.ServeMux) []string {
	t.Helper()
	var patterns []string

	var walk func(node reflect.Value)
	walk = func(node reflect.Value) {
		if !node.IsValid() || node.Kind() != reflect.Struct {
			return
		}
		// Leaf: pattern is *pattern with a str field ("METHOD /path").
		if p := node.FieldByName("pattern"); p.IsValid() && p.Kind() == reflect.Ptr && !p.IsNil() {
			if s := p.Elem().FieldByName("str"); s.IsValid() && s.Kind() == reflect.String {
				patterns = append(patterns, s.String())
			}
		}
		// Interior: children is a mapping[string]*routingNode held either
		// as a slice of entries (few pairs) or a map (many).
		if ch := node.FieldByName("children"); ch.IsValid() && ch.Kind() == reflect.Struct {
			if m := ch.FieldByName("m"); m.IsValid() && m.Kind() == reflect.Map {
				for _, k := range m.MapKeys() {
					walk(m.MapIndex(k).Elem())
				}
			}
			if s := ch.FieldByName("s"); s.IsValid() && s.Kind() == reflect.Slice {
				for i := 0; i < s.Len(); i++ {
					if e := s.Index(i); e.Kind() == reflect.Struct && e.NumField() == 2 {
						walk(e.Field(1).Elem()) // entry.value
					}
				}
			}
		}
		for _, name := range []string{"multiChild", "emptyChild"} {
			if c := node.FieldByName(name); c.IsValid() && c.Kind() == reflect.Ptr && !c.IsNil() {
				walk(c.Elem())
			}
		}
	}

	tree := reflect.ValueOf(mux).Elem().FieldByName("tree")
	if !tree.IsValid() || tree.Kind() != reflect.Struct {
		t.Fatal("ServeMux routing tree not found — net/http internals changed; update muxPatterns in routes_mux_drift_test.go")
	}
	walk(tree)
	if len(patterns) == 0 {
		t.Fatal("routing-tree walk collected zero patterns — net/http internals changed; update muxPatterns in routes_mux_drift_test.go")
	}
	sort.Strings(patterns)
	return patterns
}

// TestMountedAPIRoutesAreDocumented: every mounted /api/v1 route must be
// in the OpenAPI table. This is the drift direction CI cannot see from the
// artifact alone — the emitter only renders what the table lists, so an
// undocumented route would otherwise ship invisibly.
func TestMountedAPIRoutesAreDocumented(t *testing.T) {
	// Bare deps suffice: routes() only registers handler closures, it never
	// invokes them — and it is exactly the production registration path.
	s := &Server{log: slog.Default(), mux: http.NewServeMux()}
	s.routes()

	table := map[string]bool{}
	for _, rt := range OpenAPIRoutes() {
		table[rt.Method+" "+rt.Path] = true
	}

	mounted := 0
	for _, p := range muxPatterns(t, s.mux) {
		path := p
		if i := strings.IndexByte(p, ' '); i >= 0 {
			path = p[i+1:]
		}
		if !strings.HasPrefix(path, "/api/v1") {
			continue // /files read path etc. — not the versioned API plane
		}
		mounted++
		if table[p] {
			continue
		}
		if slicesContains(undocumentedAPIPrefixes, path) {
			continue
		}
		t.Errorf("mounted route %q is missing from the OpenAPI route table — document it in apiRoutes (and regenerate api/openapi-v1.json), mount it outside /api/v1, or record it in undocumentedAPIPrefixes with a justification", p)
	}
	if mounted == 0 {
		t.Fatal("no /api/v1 routes found mounted — the walk is broken")
	}
}

func slicesContains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}
