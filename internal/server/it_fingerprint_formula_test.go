// Integration test for the fingerprint formula stamp's boot wiring
// (openspec add-triage-fingerprint-scope, fix round MUST-3): a FRESH
// server boot stamps the triage.fingerprint.formula=v2 marker, so a new
// install never emits the upgrade WARN. The upgraded shape (defects
// exist, marker absent → every-boot WARN naming the recompute command;
// never silently stamped) is unit-pinned in internal/triage
// (TestFingerprintFormulaStampLaw).
package server_test

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/triage"
)

func TestFingerprintFormulaStampAtBoot(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	var v string
	err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT value FROM settings WHERE name = ?`, triage.FingerprintFormulaSetting).Scan(&v)
	if err != nil {
		t.Fatalf("a fresh boot must stamp the formula marker: %v", err)
	}
	if v != triage.FingerprintFormulaV2 {
		t.Fatalf("boot-stamped marker = %q, want %q", v, triage.FingerprintFormulaV2)
	}
}
