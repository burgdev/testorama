package triage

// matcher_knobs_test.go — the fingerprint knob planes driven through
// the consumer's own poll (openspec add-triage-fingerprint-scope):
// case_scoped off by default (the same failure shape across cases is
// ONE defect), the per-project/global plane resolution, and the
// signature_anchor windows (top/bottom/auto) as the matching key.

import (
	"context"
	"testing"
	"time"
)

// knobsEnv: a consumer env with per-project seeding (the fixture's p1
// hardcoding retired for these tests) and direct settings-plane writes.
type knobsEnv struct {
	consumerEnv
	consumer *Consumer
}

func newKnobsEnv(t *testing.T) *knobsEnv {
	t.Helper()
	e := newConsumerEnv(t)
	return &knobsEnv{consumerEnv: *e, consumer: NewConsumer(e.d, e.svc, e.settings)}
}

// seedResultProj inserts one failed/broken result under a chosen project.
func (e *knobsEnv) seedResultProj(t *testing.T, project, run, resultID, caseID, status, message, trace string) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	stmts := []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES (?, ?, ?)`, []any{project, project, now}},
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES (?, ?, ?)`, []any{run, project, now}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES (?, ?, ?, 'history-id', ?, ?, ?)`, []any{caseID, project, "sk-" + caseID, "Case." + caseID, caseID, now}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (abs(random()), ?, ?, ?, ?, 'r.json', 1, ?, ?, ?, ?, ?)`,
			[]any{resultID, run, project, caseID, status, "sk-" + caseID, message, trace, now}},
		{`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		  VALUES (?, 'result.ingested', ?, ?, 'system', ?, ?)`,
			[]any{"e" + resultID, project, run, `{"resultId":"` + resultID + `","caseId":"` + caseID + `","status":"` + status + `"}`, now}},
	}
	for _, s := range stmts {
		if _, err := e.d.Write.ExecContext(ctx, s.q, s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
}

func (e *knobsEnv) poll(t *testing.T) {
	t.Helper()
	e.consumer.initCursor(context.Background())
	if err := e.consumer.pollOnce(context.Background()); err != nil {
		t.Fatalf("pollOnce: %v", err)
	}
}

// setProjectPolicy writes the project-plane override row (the project
// row is ensured first — project_settings carries its FK).
func (e *knobsEnv) setProjectPolicy(t *testing.T, project, json string) {
	t.Helper()
	now := time.Now().UnixMilli()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES (?, ?, ?)`, project, project, now); err != nil {
		t.Fatalf("ensure project: %v", err)
	}
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, 'test')`,
		project, ProjectFingerprintKey, json, now); err != nil {
		t.Fatalf("set project policy: %v", err)
	}
}

// setGlobalPolicy writes the global-plane settings row.
func (e *knobsEnv) setGlobalPolicy(t *testing.T, json string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, 'test')`,
		GlobalFingerprintSetting, json, time.Now().UnixMilli()); err != nil {
		t.Fatalf("set global policy: %v", err)
	}
}

// confirmFirst seeds one failure, polls, confirms the suggestion, and
// answers the created defect.
func (e *knobsEnv) confirmFirst(t *testing.T, project, run, resultID, caseID, status, message, trace string) *Defect {
	t.Helper()
	e.seedResultProj(t, project, run, resultID, caseID, status, message, trace)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(context.Background(), project, "open", "fingerprint", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("want 1 open suggestion, got %d", len(items))
	}
	out, err := e.svc.ConfirmSuggestion(context.Background(), "user:t", project, items[0].ID, "", "", "")
	if err != nil {
		t.Fatalf("confirm: %v", err)
	}
	return out.Defect
}

// occurrenceDefect answers the defect a result is stamped to ("" = none).
func (e *knobsEnv) occurrenceDefect(t *testing.T, resultID string) string {
	t.Helper()
	var d string
	_ = e.d.Read.QueryRowContext(context.Background(),
		`SELECT COALESCE(defect_id,'') FROM test_results WHERE id = ?`, resultID).Scan(&d)
	return d
}

// TestUnscopedDefaultOneDefectAcrossCases pins ruling 1's default: the
// stable key is OUT of the hash — the same failure shape in a second
// case attaches to the existing defect (no fresh suggestion). With the
// project plane pinning case_scoped=true, the same second-case failure
// opens a NEW suggestion instead (the historical per-case split).
func TestUnscopedDefaultOneDefectAcrossCases(t *testing.T) {
	msg := "expected 'OK' got 'CARD_DECLINED'"
	trace := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)"

	t.Run("default attaches across cases", func(t *testing.T) {
		e := newKnobsEnv(t)
		d := e.confirmFirst(t, "p1", "l1", "r1", "c1", "failed", msg, trace)
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "failed", msg, trace)
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != d.ID {
			t.Fatalf("second case's failure stamped %q, want the same defect %q (the stable key must not enter the hash)", got, d.ID)
		}
	})

	t.Run("case_scoped project override splits per case", func(t *testing.T) {
		e := newKnobsEnv(t)
		e.setProjectPolicy(t, "p1", `{"case_scoped":true}`)
		d := e.confirmFirst(t, "p1", "l1", "r1", "c1", "failed", msg, trace)
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "failed", msg, trace)
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != "" {
			t.Fatalf("second case's failure attached to %q under case_scoped=true, want a fresh suggestion (the historical per-case law)", got)
		}
		if got := e.occurrenceDefect(t, "r1"); got != d.ID {
			t.Fatalf("first case's stamp moved: %q, want %q", got, d.ID)
		}
		items, _, err := e.svc.ListSuggestions(context.Background(), "p1", "open", "fingerprint", "", 10, 0)
		if err != nil || len(items) != 1 {
			t.Fatalf("want 1 open suggestion for the second case, got %d (err %v)", len(items), err)
		}
	})
}

// TestFingerprintPlanePrecedence: project > global row > boot defaults —
// a global case_scoped=true is overridden by the project's false, and a
// corrupt global row falls back loudly to the next plane (never a 500).
func TestFingerprintPlanePrecedence(t *testing.T) {
	msg := "expected 'OK' got 'DECLINED'"
	trace := "at ShopTests.checkout (shop.spec.ts:42)"

	t.Run("project overrides global", func(t *testing.T) {
		e := newKnobsEnv(t)
		e.setGlobalPolicy(t, `{"case_scoped":true}`)
		e.setProjectPolicy(t, "p1", `{"case_scoped":false}`)
		d := e.confirmFirst(t, "p1", "l1", "r1", "c1", "failed", msg, trace)
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "failed", msg, trace)
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != d.ID {
			t.Fatalf("project override lost: second case stamped %q, want %q", got, d.ID)
		}
	})

	t.Run("global applies without a project row", func(t *testing.T) {
		e := newKnobsEnv(t)
		e.setGlobalPolicy(t, `{"case_scoped":true}`)
		e.confirmFirst(t, "p1", "l1", "r1", "c1", "failed", msg, trace)
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "failed", msg, trace)
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != "" {
			t.Fatalf("global case_scoped lost: second case attached to %q, want a fresh suggestion", got)
		}
	})

	t.Run("corrupt global row falls back to the next plane", func(t *testing.T) {
		e := newKnobsEnv(t)
		e.setGlobalPolicy(t, `{"case_scoped":`+"\"junk\""+`}`) // wrong type: parse error, loud skip
		d := e.confirmFirst(t, "p1", "l1", "r1", "c1", "failed", msg, trace)
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "failed", msg, trace)
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != d.ID {
			t.Fatalf("corrupt global row broke matching: second case stamped %q, want the default unscoped attach to %q", got, d.ID)
		}
	})
}

// TestAnchorMatchingKey pins ruling 3 as the MATCHING key: under
// signature_anchor=bottom, per-test variants sharing one raise chain
// and one namespace message attach to the same defect (the top-anchored
// default would tier-3 suggest instead); the conquest-vs-orthanc pair
// stays two defects under bottom too (ruling 2 — the message line
// splits the namespaces); auto anchors broken on the raise chain while
// failed variants stay per-test.
func TestAnchorMatchingKey(t *testing.T) {
	conquestMsg := "GET https://api.conquest.example/v2/payments/declined returned 402"
	nsTrace := func(test string) string {
		return "at Fixture." + test + " (conquest_spec.ts:11)\n" +
			"at ShopTests." + test + " (shop.spec.ts:42)\n" +
			"at raise chain.gateway (gw.go:3)\n" +
			"at raise chain.payments (pay.go:88)\n" +
			"at raise chain.retry (retry.go:12)"
	}

	t.Run("bottom collapses per-test variants of one namespace", func(t *testing.T) {
		e := newKnobsEnv(t)
		e.setProjectPolicy(t, "p1", `{"signature_anchor":"bottom"}`)
		d := e.confirmFirst(t, "p1", "l1", "r1", "c1", "failed", conquestMsg, nsTrace("testA"))
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "failed", conquestMsg, nsTrace("testB"))
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != d.ID {
			t.Fatalf("bottom anchor did not collapse the variants: second stamped %q, want %q", got, d.ID)
		}
	})

	t.Run("default top keeps the variants split", func(t *testing.T) {
		e := newKnobsEnv(t)
		e.confirmFirst(t, "p1", "l1", "r1", "c1", "failed", conquestMsg, nsTrace("testA"))
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "failed", conquestMsg, nsTrace("testB"))
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != "" {
			t.Fatalf("top default attached across entry frames: %q, want a fresh suggestion", got)
		}
	})

	t.Run("conquest vs orthanc stay two defects under bottom", func(t *testing.T) {
		e := newKnobsEnv(t)
		e.setProjectPolicy(t, "p1", `{"signature_anchor":"bottom"}`)
		orthancMsg := "GET https://api.orthanc.example/v1/charges/failed returned 402"
		orthancTrace := "at Fixture.o1 (orthanc_spec.ts:7)\n" +
			"at ShopTests.o1 (shop.spec.ts:88)\n" +
			"at raise chain.gateway (gw.go:3)\n" +
			"at raise chain.payments (pay.go:88)\n" +
			"at raise chain.retry (retry.go:12)"
		e.confirmFirst(t, "p1", "l1", "r1", "c1", "failed", conquestMsg, nsTrace("testA"))
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "failed", orthancMsg, orthancTrace)
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != "" {
			t.Fatalf("bottom anchor merged the two paths into %q — they are two defects (ruling 2)", got)
		}
	})

	t.Run("auto: broken collapses, failed stays per-test", func(t *testing.T) {
		e := newKnobsEnv(t)
		e.setProjectPolicy(t, "p1", `{"signature_anchor":"auto"}`)
		d := e.confirmFirst(t, "p1", "l1", "r1", "c1", "broken", conquestMsg, nsTrace("testA"))
		e.seedResultProj(t, "p1", "l1", "r2", "c2", "broken", conquestMsg, nsTrace("testB"))
		e.poll(t)
		if got := e.occurrenceDefect(t, "r2"); got != d.ID {
			t.Fatalf("auto/broken did not key on the raise chain: second stamped %q, want %q", got, d.ID)
		}
		e.seedResultProj(t, "p1", "l1", "r3", "c3", "failed", conquestMsg, nsTrace("testA"))
		e.poll(t)
		if got := e.occurrenceDefect(t, "r3"); got != "" {
			t.Fatalf("auto/failed keyed on the raise chain (%q) — failed variants stay per-test (top)", got)
		}
	})
}
