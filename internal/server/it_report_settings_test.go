// Integration tests for the report-settings route (report-integration
// slice 2): GET default, PUT roundtrip, the bogus-grouper 400 (the DB
// CHECK used to surface as a 500), and the auth scopes — reads ride
// testruns:read (viewer), writes need testruns:write, project isolation
// is a no-leak 404, no token is 401.
package server_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestReportSettingsEndToEndAndAuth(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)

	// warm the project (admin owns writes; viewer keys are read-only)
	if st, _, _ := e.admin(http.MethodPost, "/api/v1/projects/proj/testruns",
		strings.NewReader(`{"external_ref":"warm"}`)); st != http.StatusCreated {
		t.Fatalf("warm testrun: %d", st)
	}

	_, viewer := e.createKey(keyBody("v", []string{"proj"}, []string{"read:*"}, ""))
	_, writer := e.createKey(keyBody("w", []string{"proj"}, []string{"read:*", "testruns:write"}, ""))

	// GET default: viewer (testruns:read) reads the suite default
	st, _, body := e.call(http.MethodGet, "/api/v1/projects/proj/report/settings", viewer, nil, nil)
	if st != 200 {
		t.Fatalf("viewer get: %d %v", st, body)
	}
	if data, _ := body["data"].(map[string]any); data == nil || data["defaultGroupBy"] != "suite" {
		t.Fatalf("default group_by: %v", body)
	}

	// viewer cannot write (no testruns:write) — 403 names the missing scope
	if st, _, _ := e.call(http.MethodPut, "/api/v1/projects/proj/report/settings", viewer,
		strings.NewReader(`{"defaultGroupBy":"behaviors"}`), nil); st != 403 {
		t.Fatalf("viewer write not 403: %d", st)
	}

	// writer PUT roundtrip
	if st, _, body := e.call(http.MethodPut, "/api/v1/projects/proj/report/settings", writer,
		strings.NewReader(`{"defaultGroupBy":"behaviors"}`), nil); st != 200 {
		t.Fatalf("writer put: %d %v", st, body)
	}
	st, _, body = e.call(http.MethodGet, "/api/v1/projects/proj/report/settings", viewer, nil, nil)
	if data, _ := body["data"].(map[string]any); st != 200 || data["defaultGroupBy"] != "behaviors" {
		t.Fatalf("roundtrip read back: %d %v", st, body)
	}

	// bogus grouper is a 400 (caught before the migration CHECK → 500)
	if st, _, body := e.call(http.MethodPut, "/api/v1/projects/proj/report/settings", writer,
		strings.NewReader(`{"defaultGroupBy":"nonsense"}`), nil); st != 400 {
		t.Fatalf("bogus grouper not 400: %d %v", st, body)
	}
	// the rejected write never landed
	st, _, body = e.call(http.MethodGet, "/api/v1/projects/proj/report/settings", viewer, nil, nil)
	if data, _ := body["data"].(map[string]any); data["defaultGroupBy"] != "behaviors" {
		t.Fatalf("rejected write leaked: %v", body)
	}

	// project isolation: writer scoped to proj cannot touch another project —
	// a no-leak 404, never a 403 that reveals it exists
	if st, _, _ := e.call(http.MethodPut, "/api/v1/projects/other/report/settings", writer,
		strings.NewReader(`{"defaultGroupBy":"suite"}`), nil); st != 404 {
		t.Fatalf("scoped write isolation: %d", st)
	}

	// no token → 401
	if st, _, _ := e.call(http.MethodGet, "/api/v1/projects/proj/report/settings", "", nil, nil); st != 401 {
		t.Fatalf("unauthenticated read: %d", st)
	}
}
