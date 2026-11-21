// The autolink resolver (openspec fix-case-view task 3b): the batch,
// project-scoped suffix-resolution endpoint backing the markdown
// ULID-autolink chips. GET /api/v1/projects/{p}/resolve?refs=RUN-AAA,…
// answers per token: a UNIQUE entity id, an AMBIGUOUS count, or nothing
// (unresolved). The set is RUN|DFC|SUG|CASE over runs/defects/
// suggestions/cases; hidden entities never resolve (the no-leak law);
// the read rides testcases:read like the case plane it serves.
package server_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestCaseRefResolveIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	// two runs, one defect, one case, one suggestion-carrying defect row
	reqUpload(t, e, "acme", "run-a", "Alpha", "hist-alpha", "passed", nil, nil)
	reqUpload(t, e, "acme", "run-b", "Beta", "hist-beta", "failed", nil, nil)

	status, runs := reqGet(t, e, "/api/v1/projects/acme/testruns?limit=10")
	if status != 200 {
		t.Fatalf("runs: %d %v", status, runs)
	}
	var runA, runB string
	for _, r := range runs["data"].([]any) {
		m := r.(map[string]any)
		switch m["externalRef"] {
		case "run-a":
			runA = m["id"].(string)
		case "run-b":
			runB = m["id"].(string)
		}
	}
	if runA == "" || runB == "" {
		t.Fatalf("seeded runs not found: %v %v", runA, runB)
	}
	status, cases := reqGet(t, e, "/api/v1/projects/acme/testcases?limit=10")
	if status != 200 {
		t.Fatalf("cases: %d", status)
	}
	caseID := cases["data"].([]any)[0].(map[string]any)["id"].(string)

	// a defect with a known suffix: create then read its id back
	status, def := reqDo(e, http.MethodPost, "/api/v1/projects/acme/defects", map[string]any{"title": "boom"})
	if status != 201 && status != 200 {
		t.Fatalf("defect create: %d %v", status, def)
	}
	defID := def["data"].(map[string]any)["id"].(string)

	suffix := func(id string) string { return id[len(id)-7:] }

	t.Run("unique tokens resolve with the full id", func(t *testing.T) {
		tokenA := "RUN-" + suffix(runA)
		url := "/api/v1/projects/acme/resolve?refs=" + tokenA + ",DFC-" + suffix(defID)
		status, res := reqGet(t, e, url)
		if status != 200 {
			t.Fatalf("resolve: %d %v", status, res)
		}
		refs := res["data"].(map[string]any)["refs"].(map[string]any)
		if got := refs[tokenA].(map[string]any)["id"]; got != runA {
			t.Fatalf("RUN token: %v want %v", got, runA)
		}
		if got := refs["DFC-"+suffix(defID)].(map[string]any)["id"]; got != defID {
			t.Fatalf("DFC token: %v want %v", got, defID)
		}
	})

	t.Run("CASE tokens resolve (c-hash24 tails)", func(t *testing.T) {
		token := "CASE-" + suffix(caseID)
		status, res := reqGet(t, e, "/api/v1/projects/acme/resolve?refs="+token)
		if status != 200 {
			t.Fatalf("resolve: %d", status)
		}
		refs := res["data"].(map[string]any)["refs"].(map[string]any)
		if got := refs[token].(map[string]any)["id"]; got != caseID {
			t.Fatalf("CASE token: %v want %v", got, caseID)
		}
	})

	t.Run("case-insensitive tokens (the badge uppercases)", func(t *testing.T) {
		token := "run-" + lower(suffix(runA))
		status, res := reqGet(t, e, "/api/v1/projects/acme/resolve?refs="+token)
		if status != 200 {
			t.Fatalf("resolve: %d", status)
		}
		refs := res["data"].(map[string]any)["refs"].(map[string]any)
		if got := refs[toUpper(token)].(map[string]any)["id"]; got != runA {
			t.Fatalf("lowercase token: %v", got)
		}
	})

	t.Run("unknown tokens answer nothing", func(t *testing.T) {
		status, res := reqGet(t, e, "/api/v1/projects/acme/resolve?refs=RUN-ZZZZZZZ")
		if status != 200 {
			t.Fatalf("resolve: %d", status)
		}
		refs := res["data"].(map[string]any)["refs"].(map[string]any)
		if len(refs) != 0 {
			t.Fatalf("unresolved token leaked: %v", refs)
		}
		// LNK is not in the set (no route named) — the batch refuses
		if status, _ := reqGet(t, e, "/api/v1/projects/acme/resolve?refs=LNK-AAAAAAA"); status != 400 {
			t.Fatalf("out-of-set prefix: %d", status)
		}
	})

	t.Run("malformed refs are rejected", func(t *testing.T) {
		if status, _ := reqGet(t, e, "/api/v1/projects/acme/resolve?refs=not-a-token"); status != 400 {
			t.Fatalf("junk token: %d", status)
		}
		// the cap: more than 50 tokens in one batch refuses
		big := ""
		for i := 0; i < 51; i++ {
			if i > 0 {
				big += ","
			}
			big += fmt.Sprintf("RUN-%07d", i)
		}
		if status, _ := reqGet(t, e, "/api/v1/projects/acme/resolve?refs="+big); status != 400 {
			t.Fatalf("over-cap batch: %d", status)
		}
	})

	t.Run("project scoped: another project's entities never resolve", func(t *testing.T) {
		reqUpload(t, e, "other", "run-x", "X", "hist-x", "passed", nil, nil)
		status, ores := reqGet(t, e, "/api/v1/projects/other/testruns?limit=5")
		if status != 200 {
			t.Fatalf("other runs: %d", status)
		}
		otherRun := ores["data"].([]any)[0].(map[string]any)["id"].(string)
		// acme cannot resolve other's run
		status, res := reqGet(t, e, "/api/v1/projects/acme/resolve?refs=RUN-"+suffix(otherRun))
		if status != 200 {
			t.Fatalf("resolve: %d", status)
		}
		refs := res["data"].(map[string]any)["refs"].(map[string]any)
		if len(refs) != 0 {
			t.Fatalf("cross-project leak: %v", refs)
		}
	})

	// AMBIGUITY: a second run sharing runA's 7-char tail answers count=2,
	// id="" — the chip renders ambiguous, never a wrong link
	t.Run("ambiguous suffixes answer the count, no id", func(t *testing.T) {
		twin := "run_01M7XG2H46V3W4RHHX8R" + runA[len(runA)-7:]
		if twin == runA {
			t.Fatal("twin id must differ from runA")
		}
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
			`INSERT INTO testruns (id, org_id, project_id, external_ref, title, lifecycle, created_at, started_at, ended_at)
			 VALUES (?, 'org_00000000000000000000000001', 'acme', 'twin', 'Twin run', 'finished', ?, ?, ?)`),
			twin, time.Now().UnixMilli(), time.Now().UnixMilli(), time.Now().UnixMilli()); err != nil {
			t.Fatalf("seed twin run: %v", err)
		}
		token := "RUN-" + toUpper(runA[len(runA)-7:])
		status, res := reqGet(t, e, "/api/v1/projects/acme/resolve?refs="+token)
		if status != 200 {
			t.Fatalf("resolve: %d", status)
		}
		refs := res["data"].(map[string]any)["refs"].(map[string]any)
		got := refs[token].(map[string]any)
		if got["id"] != "" || got["count"].(float64) != 2 {
			t.Fatalf("ambiguous token: %v", got)
		}
	})
}

func lower(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

func toUpper(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'a' && b[i] <= 'z' {
			b[i] -= 'a' - 'A'
		}
	}
	return string(b)
}
