// openspec fix-pattern-update-order, pin I1: the pattern editor's save
// through the real verb (PATCH /api/v1/projects/{p}/custom-patterns/{id})
// with the server's real audit writer. The save writes the edited row
// BEFORE its narrowing re-matches, so the occurrence it splits off
// stays split and the audit rows it writes name only claims that stay
// released.
package server_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// i1Claims reads the defect's registry claims as "fpType|fingerprint".
func (e *triageEnv) i1Claims(t *testing.T, defectID string) map[string]bool {
	t.Helper()
	rows, err := e.dbh.Read.Query(e.dbh.Rebind(
		`SELECT fp_type, fingerprint FROM defect_fingerprint_aliases WHERE defect_id = ?`), defectID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var ty, fp string
		if err := rows.Scan(&ty, &fp); err != nil {
			t.Fatal(err)
		}
		out[ty+"|"+fp] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// i1Patch is the editor's save as ONE plain request: it never touches
// t, so it may run off the test goroutine and answer into a channel
// (the time bound needs that; FailNow is the test goroutine's alone).
func (e *triageEnv) i1Patch(url string, body map[string]any) (int, map[string]any, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequest(http.MethodPatch, e.ts.URL+url, strings.NewReader(string(raw)))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	var out map[string]any
	_ = json.Unmarshal(buf, &out)
	return resp.StatusCode, out, nil
}

func TestPatternUpdateOrderEditorSave(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// D: confirmed from shape A, then a wildcard-trace replace custom
	// (the override verb's) targeting it; shape B rides the wildcard.
	defectID, _ := e.s0SeedDefect(t, "58000000-0000-0000-0000-00000000000a", "hist-puo-a",
		"ShopTests.puo a", msgDeclined, traceDeclined(2), nil)
	if code, body := e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{"message": `(?i)expected\s+ok\s+got\s+card_declined`}); code != 200 {
		t.Fatalf("the wildcard override: %d %v", code, body)
	}
	if code, up := e.upload(t, s0Result("58000000-0000-0000-0000-00000000000b", "hist-puo-b",
		"ShopTests.puo b", msgDeclined,
		"AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at Totally.Else (else.spec.ts:9)", nil)); code != 200 {
		t.Fatalf("shape B upload: %d %v", code, up)
	}
	e.s0WaitOcc(t, defectID, 2)
	var customID string
	if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
		`SELECT id FROM custom_patterns WHERE target_defect_id = ? AND active = 1`), defectID).Scan(&customID); err != nil {
		t.Fatalf("the wildcard custom: %v", err)
	}
	before := e.i1Claims(t, defectID)

	// THE SAVE: the editor narrows the trace to shape A only, bounded in
	// time (the deadlock family hung inside the Tx; a bound is the point).
	type answer struct {
		code int
		body map[string]any
		err  error
	}
	done := make(chan answer, 1)
	start := time.Now()
	go func() {
		code, body, err := e.i1Patch("/api/v1/projects/proj/custom-patterns/"+customID,
			map[string]any{"traceRe": `shop\.spec\.ts:2`, "confirmBreadth": true})
		done <- answer{code: code, body: body, err: err}
	}()
	select {
	case a := <-done:
		if a.err != nil {
			t.Fatalf("the editor's save: %v", a.err)
		}
		if a.code != http.StatusOK {
			t.Fatalf("the editor's save: %d %v", a.code, a.body)
		}
		t.Logf("the editor's save answered 200 in %s", time.Since(start).Round(time.Millisecond))
	case <-time.After(20 * time.Second):
		t.Fatal("the editor's save did not answer within 20s (the write pool is awaited twice?)")
	}

	// the split stays split: the defect READS one occurrence
	e.s0WaitOcc(t, defectID, 1)
	after := e.i1Claims(t, defectID)
	gone := map[string]bool{}
	for k := range before {
		if !after[k] {
			gone[k] = true
		}
	}
	if len(gone) == 0 {
		t.Fatalf("shape B's claims are back in the registry: before=%v after=%v", before, after)
	}

	// the audit rows (the real writer): at least one release row, each
	// naming a claim the defect's claims list no longer carries.
	var named []map[string]any
	eventually(t, "the release audit rows are written", func() bool {
		rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(
			`SELECT old_value FROM audit_log WHERE action = 'defect.fingerprint_claim.release' AND target = ?`), "defect:"+defectID)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		named = nil
		for rows.Next() {
			var raw string
			if err := rows.Scan(&raw); err != nil {
				t.Fatal(err)
			}
			var m map[string]any
			if err := json.Unmarshal([]byte(raw), &m); err != nil {
				t.Fatalf("a release row's old_value %q: %v", raw, err)
			}
			named = append(named, m)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return len(named) > 0
	})
	for _, m := range named {
		ty, _ := m["fpType"].(string)
		fp, _ := m["fingerprint"].(string)
		if after[ty+"|"+fp] {
			t.Fatalf("a release row names a claim the defect still carries: %s|%s", ty, fp)
		}
		if !before[ty+"|"+fp] {
			t.Fatalf("a release row names a claim the defect never held: %s|%s", ty, fp)
		}
	}
	t.Logf("the save wrote %d release rows, each naming a claim the defect no longer carries; absent after the save: %d", len(named), len(gone))
}
