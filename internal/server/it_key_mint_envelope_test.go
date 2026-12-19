// The mint answer's envelope (openspec fix-alpha3-key-and-error-contract,
// item 6 — pins P1 to P4): both mint routes answer the new key's record
// under `data` with the plaintext token beside it as `data.token`, the
// top-level `token` carrying the same value for older clients (deprecated
// in the artifact, a dated removal); the token is shown exactly once —
// the list, the read, the token list and the audit rows carry no key
// named `token` at any depth; the OpenAPI artifact documents both fields
// and its two committed copies are byte-identical.
package server_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/server"
)

// mintedAnswer reads a 201 mint answer: the record under `data`, the
// token under it and the top-level one.
func mintedAnswer(t *testing.T, status int, body map[string]any) (data map[string]any, id, under, top string) {
	t.Helper()
	if status != http.StatusCreated {
		t.Fatalf("mint = %d: %v", status, body)
	}
	data, _ = body["data"].(map[string]any)
	if data == nil {
		t.Fatalf("mint answer carries no data object: %v", body)
	}
	under, _ = data["token"].(string)
	top, _ = body["token"].(string)
	id, _ = data["id"].(string)
	return data, id, under, top
}

// torPrefix is the plaintext key's shape.
var torPrefix = regexp.MustCompile(`^tor_[A-Za-z0-9]+$`)

// tokenKeys walks a decoded JSON document (maps, slices, and strings
// that hold JSON of their own — an audit row's `after` is a JSON
// string) and returns the paths of every key named "token", at any
// depth. The mint answer is the ONE place a token exists; any other
// answer must walk to none.
func tokenKeys(doc any) []string {
	var paths []string
	var walk func(v any, path string)
	walk = func(v any, path string) {
		switch x := v.(type) {
		case map[string]any:
			for k, val := range x {
				p := path + "." + k
				if k == "token" {
					paths = append(paths, p)
				}
				walk(val, p)
			}
		case []any:
			for i, val := range x {
				walk(val, path+"["+itoaIdx(i)+"]")
			}
		case string:
			trimmed := strings.TrimSpace(x)
			if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
				var inner any
				if json.Unmarshal([]byte(trimmed), &inner) == nil {
					walk(inner, path+"(json)")
				}
			}
		}
	}
	walk(doc, "$")
	return paths
}

func itoaIdx(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

func assertNoTokenKey(t *testing.T, where string, docs map[string]map[string]any) {
	t.Helper()
	for name, doc := range docs {
		if paths := tokenKeys(doc); len(paths) > 0 {
			t.Fatalf("the token is shown once: the %s answer %s carries a key named token at %v", where, name, paths)
		}
	}
}

// TestKeyMintEnvelope — P1 and P2 for the admin mint: both fields, one
// value; `data` without `token` equals the record the read answers on
// every field, `prefix` included (the record `Create` returns carries the
// prefix the row carries — fix-key-create-returns-its-prefix); the list,
// the read and the audit rows carry no token; the value is the
// working plaintext.
func TestKeyMintEnvelope(t *testing.T) {
	e := newAuthEnv(t, nil)
	status, _, body := e.admin("POST", "/api/v1/admin/keys",
		strings.NewReader(keyBody("ci-key", []string{"ci"}, []string{"results:write", "read:*"}, "")))
	data, id, under, top := mintedAnswer(t, status, body)
	if id == "" {
		t.Fatalf("mint answer carries no data.id: %v", body)
	}
	// P1: both fields, the same non-empty tor_ value
	if !torPrefix.MatchString(under) || !torPrefix.MatchString(top) {
		t.Fatalf("P1: data.token %q / token %q are not tor_ plaintext", under, top)
	}
	if under != top {
		t.Fatalf("P1: data.token %q != the top-level token %q", under, top)
	}
	// P1: data without token equals the record the read answers — every
	// field, `prefix` included: the record Create returns carries the prefix
	// the row carries (the token's first characters, computed once and given
	// to both), so the mint's answer and the read are one record.
	delete(data, "token")
	gstatus, _, got := e.admin("GET", "/api/v1/admin/keys/"+id, nil)
	if gstatus != http.StatusOK {
		t.Fatalf("read the minted key = %d: %v", gstatus, got)
	}
	read, _ := got["data"].(map[string]any)
	if read == nil {
		t.Fatalf("the read carries no data record: %v", got)
	}
	if !reflect.DeepEqual(read, data) {
		t.Fatalf("P1: data without token is not the read's record:\n  mint: %v\n  read: %v", data, read)
	}
	// P2: shown once — the list, the read and the audit rows
	_, _, list := e.admin("GET", "/api/v1/admin/keys", nil)
	_, _, audit := e.admin("GET", "/api/v1/admin/audit?limit=50", nil)
	actions := map[string]bool{}
	if rows, _ := audit["data"].([]any); rows != nil {
		for _, r := range rows {
			if m, _ := r.(map[string]any); m != nil {
				actions[m["action"].(string)] = true
			}
		}
	}
	if !actions["key.create"] {
		t.Fatalf("the audit stream carries no key.create row to read: %v", audit)
	}
	assertNoTokenKey(t, "admin mint's", map[string]map[string]any{"list": list, "read": got, "audit": audit})
	// the value under data is the working plaintext
	if status, _, _ := e.call("GET", "/api/v1/projects/ci/testruns", under, nil, nil); status != http.StatusOK {
		t.Fatalf("data.token does not authenticate: %d", status)
	}
}

// TestPATMintEnvelope — P3 (the PAT mint answers the same shape), P1b (its
// record carries the token's own first characters as the prefix — the me
// plane rides the same Create) and P2 for the me plane: the token list and
// the audit rows carry no token.
func TestPATMintEnvelope(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	uid := apiCreateUser(t, e, "pat.user", "password-one", false)
	apiSetRole(t, e, "/api/v1/admin/users/"+uid+"/roles/alpha", "developer", "")
	tok := loginAs(t, e, "pat.user", "password-one")

	status, _, body := e.call("POST", "/api/v1/me/tokens", tok,
		jsonBody(t, map[string]any{"name": "cli"}), nil)
	data, id, under, top := mintedAnswer(t, status, body)
	if id == "" || data["created_by"] != "user:"+uid {
		t.Fatalf("PAT mint answer: %v", body)
	}
	if !torPrefix.MatchString(under) || under != top {
		t.Fatalf("P3: data.token %q / token %q — the PAT mint must answer the admin envelope's shape", under, top)
	}
	// P1b: the record's prefix is the token's own first six characters — an
	// equality, so an empty prefix, another cut or a longer value (the
	// whole token under the name of the hint) each fail here.
	if p, _ := data["prefix"].(string); p != under[:6] {
		t.Fatalf("P1b: data.prefix %q is not the token's own first six characters %q", p, under[:6])
	}
	_, _, list := e.call("GET", "/api/v1/me/tokens", tok, nil, nil)
	_, _, audit := e.admin("GET", "/api/v1/admin/audit?limit=50", nil)
	actions := map[string]bool{}
	if rows, _ := audit["data"].([]any); rows != nil {
		for _, r := range rows {
			if m, _ := r.(map[string]any); m != nil {
				actions[m["action"].(string)] = true
			}
		}
	}
	if !actions["pat.mint"] {
		t.Fatalf("the audit stream carries no pat.mint row to read: %v", audit)
	}
	assertNoTokenKey(t, "PAT mint's", map[string]map[string]any{"list": list, "audit": audit})
	if status, _, _ := e.call("GET", "/api/v1/projects/alpha/testruns", under, nil, nil); status != http.StatusOK {
		t.Fatalf("data.token does not authenticate the PAT: %d", status)
	}
}

// TestKeyCreatedArtifactDocumentsBothFields — P4: the generated artifact
// documents `data` as KeyView plus a required `token`, the top-level
// `token` deprecated with the removal date, both routes' descriptions
// naming data.token; the two committed copies are byte-identical.
func TestKeyCreatedArtifactDocumentsBothFields(t *testing.T) {
	t.Parallel()
	doc, err := server.OpenAPIv1()
	if err != nil {
		t.Fatalf("render openapi: %v", err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Description string `json:"description"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]struct {
				Description string                     `json:"description"`
				Properties  map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(doc, &spec); err != nil {
		t.Fatal(err)
	}
	created, ok := spec.Components.Schemas["KeyCreated"]
	if !ok {
		t.Fatal("KeyCreated missing from the artifact")
	}
	// data: allOf [KeyView, an object with a required token]
	var data struct {
		AllOf []struct {
			Ref        string   `json:"$ref"`
			Required   []string `json:"required"`
			Properties map[string]struct {
				Type string `json:"type"`
			} `json:"properties"`
		} `json:"allOf"`
	}
	if err := json.Unmarshal(created.Properties["data"], &data); err != nil || len(data.AllOf) != 2 {
		t.Fatalf("KeyCreated.data is not allOf [KeyView, {token}]: %s", created.Properties["data"])
	}
	if data.AllOf[0].Ref != "#/components/schemas/KeyView" {
		t.Fatalf("KeyCreated.data.allOf[0] = %s, want KeyView", data.AllOf[0].Ref)
	}
	if len(data.AllOf[1].Required) != 1 || data.AllOf[1].Required[0] != "token" || data.AllOf[1].Properties["token"].Type != "string" {
		t.Fatalf("KeyCreated.data.allOf[1] must require a string token: %s", created.Properties["data"])
	}
	// the top-level token: deprecated, the date in its description
	var top struct {
		Deprecated  bool   `json:"deprecated"`
		Description string `json:"description"`
		Type        string `json:"type"`
	}
	if err := json.Unmarshal(created.Properties["token"], &top); err != nil {
		t.Fatal(err)
	}
	if !top.Deprecated || top.Type != "string" || !strings.Contains(top.Description, "2027-02-15") || !strings.Contains(top.Description, "data.token") {
		t.Fatalf("KeyCreated.token must be a deprecated string naming data.token and 2027-02-15: %+v", top)
	}
	// both routes' descriptions name data.token
	for _, path := range []string{"/api/v1/admin/keys", "/api/v1/me/tokens"} {
		op, ok := spec.Paths[path]["post"]
		if !ok || !strings.Contains(op.Description, "data.token") {
			t.Fatalf("POST %s's description does not name data.token: %+v", path, op)
		}
	}
	// the two committed copies are byte-identical
	artifact, err := os.ReadFile(filepath.Join("..", "..", "api", "openapi-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	dated, err := os.ReadFile(filepath.Join("..", "..", "docs-site", "static", "openapi-specs", "2026-11-09.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(artifact) != string(dated) {
		t.Fatal("api/openapi-v1.json and docs-site/static/openapi-specs/2026-11-09.json differ: recut them together")
	}
}
