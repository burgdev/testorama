package auth

import (
	"testing"
)

func TestParseScopeValid(t *testing.T) {
	cases := map[string]Scope{
		"results:write":       {Resource: "results", Action: "write"},
		"read:*":              {Resource: "read", Action: "*"},
		"*":                   {Resource: "*", Action: "*"},
		"testruns:read":       {Resource: "testruns", Action: "read"},
		" PLUGINS:manage ":    {Resource: "plugins", Action: "manage"},
		"triage_ops:write_v2": {Resource: "triage_ops", Action: "write_v2"},
	}
	for raw, want := range cases {
		got, err := ParseScope(raw)
		if err != nil {
			t.Fatalf("ParseScope(%q): %v", raw, err)
		}
		if got != want {
			t.Fatalf("ParseScope(%q) = %+v, want %+v", raw, got, want)
		}
	}
}

func TestParseScopeInvalid(t *testing.T) {
	for _, raw := range []string{"", ":", "write", ":write", "results:", "results:write:extra",
		"re sults:write", "results:wri te", "RESULTS WRITE", "results:WRITE!", "read"} {
		if _, err := ParseScope(raw); err == nil {
			t.Errorf("ParseScope(%q) accepted, want error", raw)
		}
	}
}

func TestScopeGrants(t *testing.T) {
	cases := []struct {
		held, req string
		want      bool
	}{
		// exact
		{"results:write", "results:write", true},
		{"results:read", "results:write", false},
		// resource wildcard
		{"testruns:*", "testruns:write", true},
		{"testruns:*", "results:write", false},
		// full wildcard
		{"*", "results:write", true},
		{"*", "config:write", true},
		// viewer alias: read:* grants every resource's read action (spec 08
		// role table — viewer = read:*)
		{"read:*", "testruns:read", true},
		{"read:*", "results:read", true},
		{"read:*", "results:write", false},
		{"read:*", "testruns:write", false},
		{"read:read", "testcases:read", true},
		{"read:write", "testcases:read", false},
		// viewer alias never unlocks admin surfaces (spec 08 role table:
		// viewer reads queries/events/reports, not key/config management)
		{"read:*", "keys:read", false},
		{"read:*", "settings:read", false},
		{"read:*", "audit:read", false},
		{"read:*", "config:read", false},
		{"read:*", "filters:read", true},
		{"keys:read", "keys:read", true},
		// action wildcard does not spill onto other resources
		{"results:*", "testruns:read", false},
	}
	for _, tc := range cases {
		held, err := ParseScope(tc.held)
		if err != nil {
			t.Fatal(err)
		}
		req, err := ParseScope(tc.req)
		if err != nil {
			t.Fatal(err)
		}
		if got := held.Grants(req); got != tc.want {
			t.Errorf("%s grants %s = %v, want %v", tc.held, tc.req, got, tc.want)
		}
	}
}

func TestParseScopeSet(t *testing.T) {
	if _, err := ParseScopeSet(nil); err == nil {
		t.Fatal("empty scope set accepted")
	}
	set, err := ParseScopeSet([]string{"read:*", "read:*", "results:write"})
	if err != nil {
		t.Fatal(err)
	}
	if len(set) != 2 {
		t.Fatalf("dedupe failed: %+v", set)
	}
	if _, err := ParseScopeSet([]string{"results:write", "bogus"}); err == nil {
		t.Fatal("invalid scope in set accepted")
	}
}

// TestRoleScopeSets pins the normative role→scope mapping (spec 08 table):
// admin = *; every role covers the read of everything.
func TestRoleScopeSets(t *testing.T) {
	cases := map[string][]string{
		RoleViewer:  {"read:*"},
		RoleTriager: {"read:*", "defects:write", "triage:write", "mutes:write"},
		// "editor" is the KEY-lane name (spec 08 role sugar for API keys —
		// plane 3 unchanged); the project/org ladders say developer.
		"editor":  {"read:*", "defects:write", "triage:write", "mutes:write", "testruns:write", "filters:write", "reruns:write", "dashboards:write"},
		RoleAdmin: {"*"},
	}
	for role, want := range cases {
		got, ok := RoleScopes(role)
		if !ok {
			t.Fatalf("role %q unknown", role)
		}
		set, err := ParseScopeSet(got)
		if err != nil {
			t.Fatalf("role %q: %v", role, err)
		}
		if len(set) != len(want) {
			t.Fatalf("role %q = %v, want %v", role, got, want)
		}
		// Every role can read testRuns; only editor+ can write them; only
		// admin can manage keys/config.
		testRunRead, _ := ParseScope("testruns:read")
		if !set.Grants(testRunRead) {
			t.Fatalf("role %q cannot read testRuns", role)
		}
		testRunWrite, _ := ParseScope("testruns:write")
		keysWrite, _ := ParseScope("keys:write")
		if got := set.Grants(testRunWrite); got != (role == "editor" || role == RoleAdmin) {
			t.Fatalf("role %q testruns:write = %v", role, got)
		}
		if got := set.Grants(keysWrite); got != (role == RoleAdmin) {
			t.Fatalf("role %q keys:write = %v", role, got)
		}
	}
	if _, ok := RoleScopes("superuser"); ok {
		t.Fatal("unknown role accepted")
	}
}

// TestDefaultKeyScopesAreValid keeps the create-default coherent.
func TestDefaultKeyScopesAreValid(t *testing.T) {
	set, err := ParseScopeSet(DefaultKeyScopes)
	if err != nil {
		t.Fatal(err)
	}
	w, _ := ParseScope("results:write")
	r, _ := ParseScope("testruns:read")
	if !set.Grants(w) || !set.Grants(r) {
		t.Fatalf("default key scopes must grant results:write and X:read, got %v", DefaultKeyScopes)
	}
}

func TestResolveRouteTable(t *testing.T) {
	cases := []struct {
		method, path string
		scope        string
		project      string
	}{
		{"POST", "/api/v1/projects/ci/testruns", "results:write", "ci"},
		{"GET", "/api/v1/projects/ci/testruns", "testruns:read", "ci"},
		{"POST", "/api/v1/projects/ci/testruns/L1/results", "results:write", "ci"},
		{"GET", "/api/v1/projects/ci/testruns/L1/results", "results:read", "ci"},
		{"DELETE", "/api/v1/projects/ci/testruns/L1/storage", "testruns:write", "ci"},
		{"POST", "/api/v1/projects/ci/testruns/L1/heartbeat", "results:write", "ci"},
		{"GET", "/api/v1/projects/ci/filters", "filters:read", "ci"},
		{"PUT", "/api/v1/projects/ci/filters/f1", "filters:write", "ci"},
		{"GET", "/api/v1/uploads/b1", "uploads:read", ""},
		{"GET", "/api/v1/events", "events:read", ""},
		{"GET", "/api/v1/query/suggest", "query:read", ""},
		{"POST", "/api/v1/admin/keys", "keys:write", ""},
		{"GET", "/api/v1/admin/keys", "keys:read", ""},
		{"DELETE", "/api/v1/admin/keys/k1", "keys:write", ""},
		{"PUT", "/api/v1/settings", "settings:write", ""},
		{"GET", "/api/v1/admin/audit", "audit:read", ""},
		{"POST", "/api/v1/admin/config/reload", "config:write", ""},
	}
	for _, tc := range cases {
		rt, project, ok := ResolveRoute(tc.method, tc.path)
		if !ok {
			t.Fatalf("%s %s: no route", tc.method, tc.path)
		}
		if got := rt.Scope.Resource + ":" + rt.Scope.Action; got != tc.scope {
			t.Errorf("%s %s scope = %s, want %s", tc.method, tc.path, got, tc.scope)
		}
		if project != tc.project {
			t.Errorf("%s %s project = %q, want %q", tc.method, tc.path, project, tc.project)
		}
	}
	// method drift and unknown paths deny
	if _, _, ok := ResolveRoute("DELETE", "/api/v1/projects/ci/testruns"); ok {
		t.Error("DELETE on testRuns list matched a rule")
	}
	if _, _, ok := ResolveRoute("GET", "/api/v1/admin/secret-things"); ok {
		t.Error("unknown admin path matched a rule")
	}
	// health is public
	rt, _, ok := ResolveRoute("GET", "/api/v1/health")
	if !ok || rt.Kind != KindPublic {
		t.Fatalf("health must be a public route, got ok=%v kind=%v", ok, rt.Kind)
	}
}

func TestFilesRouteScoping(t *testing.T) {
	rt, project := FilesRoute("p/ci/l/L1/attachments/a.png")
	if rt.Kind != KindProject || project != "ci" || rt.Scope.Resource != "files" {
		t.Fatalf("p/ ref must be project-scoped: %+v %q", rt, project)
	}
	rt, project = FilesRoute("blobs/ab/abcdef.zip")
	if rt.Kind != KindCapability || project != "" {
		t.Fatalf("content-addressed ref must be capability: %+v %q", rt, project)
	}
}
