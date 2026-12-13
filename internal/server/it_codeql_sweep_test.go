package server_test

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
)

// TestUploadJSONHostileUUIDsRefusedAtDoor pins fix-codeql-first-sweep M2 over
// live HTTP: the former Linux 500s (a/b/../../c and NUL byte), vanishing path,
// backslash ids, and Windows drive prefixes all answer HTTP 400 bad-filename
// at the door without writing to storage.
func TestUploadJSONHostileUUIDsRefusedAtDoor(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)

	cases := []struct {
		name string
		body string
	}{
		{"inner_dotdot_former_500", `{"uuid":"a/b/../../c","name":"t","status":"passed"}`},
		{"nul_byte_former_500", `{"uuid":"a\u0000b","name":"t","status":"passed"}`},
		{"vanishing_path", `{"uuid":"a/b/../..","name":"t","status":"passed"}`},
		{"backslash_inner", `{"uuid":"a\\..\\b","name":"t","status":"passed"}`},
		{"backslash_dir", `{"uuid":"dir\\file","name":"t","status":"passed"}`},
		{"backslash_lead", `{"uuid":"..\\..\\escape","name":"t","status":"passed"}`},
		{"slash_lead", `{"uuid":"../../escape","name":"t","status":"passed"}`},
		{"windows_drive", `{"uuid":"C:/Windows/Temp/x","name":"t","status":"passed"}`},
		{"array_inner_dotdot", `[{"uuid":"a/b/../../c","name":"t","status":"passed"}]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/demo/uploads", bytes.NewReader([]byte(tc.body)))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Testrun-Ref", "sweep#"+tc.name)
			resp, parsed := e.do(t, req)
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("%s: HTTP status = %d (body=%v), want 400", tc.name, resp.StatusCode, parsed)
			}
			if parsed["error"] != "bad-filename" {
				t.Errorf("%s: error code = %v, want bad-filename", tc.name, parsed["error"])
			}
		})
	}

	// Clean JSON result still uploads with HTTP 200.
	okReq, err := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/demo/uploads",
		bytes.NewReader([]byte(`{"uuid":"clean-http-1","name":"t","status":"passed"}`)))
	if err != nil {
		t.Fatal(err)
	}
	okReq.Header.Set("Content-Type", "application/json")
	okReq.Header.Set("X-Testrun-Ref", "sweep#clean")
	okResp, okBody := e.do(t, okReq)
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("clean JSON upload = %d (%v), want 200", okResp.StatusCode, okBody)
	}
}

// TestUIShell404EscapesQuotesAndPreservesJSON pins fix-codeql-first-sweep R6:
// reflected path quotes are HTML-escaped inside <code> via html.EscapeString
// while the constant-message JSON payload inside <pre> keeps literal quotes.
func TestUIShell404EscapesQuotesAndPreservesJSON(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.get(t, `/zz-%22quote%22-%3Ctag%3E`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if !strings.Contains(body, `<code>/zz-&#34;quote&#34;-&lt;tag&gt;</code>`) {
		t.Errorf("404 <code> did not html.EscapeString reflected quotes/tags: %s", body)
	}
	if !strings.Contains(body, `"error":"not-found"`) {
		t.Errorf("404 <pre> lost verbatim JSON quotes: %s", body)
	}
}
