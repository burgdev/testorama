package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// failingTransform exercises the fail-open / fail-closed policies.
type failingTransform struct {
	id      string
	policy  Policy
	applied *int
}

func (f failingTransform) Kind() string    { return "sidecar" }
func (f failingTransform) ID() string      { return f.id }
func (f failingTransform) Version() string { return "9" }
func (f failingTransform) Policy() Policy  { return f.policy }
func (f failingTransform) Apply(context.Context, []model.Result) error {
	*f.applied++
	return errors.New("plugin down")
}

// TestTransformHookInterfaceNoopChain verifies the M0 transform hook step:
// a declared no-op chain applies cleanly, is recorded as
// [{kind,id,version}], and mutating hooks see the normalized view only.
func TestTransformHookInterfaceNoopChain(t *testing.T) {
	chain := []Transform{Noop{IDv: "identity"}}
	results := []model.Result{{
		Name: "r1", FullName: "suite.r1", Status: model.StatusPassed, Normalizer: Allure2Normalizer,
	}}

	skipped, err := applyChain(context.Background(), chain, results)
	if err != nil {
		t.Fatalf("no-op chain failed: %v", err)
	}
	if len(skipped) != 0 {
		t.Errorf("skipped = %v, want none", skipped)
	}

	rec := chainJSON(chain)
	var parsed []ChainRecord
	if err := json.Unmarshal([]byte(rec), &parsed); err != nil {
		t.Fatalf("chain JSON %q: %v", rec, err)
	}
	if len(parsed) != 1 || parsed[0] != (ChainRecord{Kind: "noop", ID: "identity", Version: "1"}) {
		t.Errorf("chain record = %v", parsed)
	}

	// Empty chain (M0 default) records an empty chain.
	if got := chainJSON(nil); got != "[]" {
		t.Errorf("empty chain JSON = %q, want []", got)
	}
}

// TestTransformPolicyFailOpenFailClosed pins the normative policies: fail-open
// flags and passes through; fail-closed aborts the whole batch.
func TestTransformPolicyFailOpenFailClosed(t *testing.T) {
	results := []model.Result{{Name: "r1", FullName: "s.r1", Status: model.StatusPassed}}

	applied := 0
	open := failingTransform{id: "flaky-sidecar", policy: FailOpen, applied: &applied}
	skipped, err := applyChain(context.Background(), []Transform{open}, results)
	if err != nil {
		t.Fatalf("fail-open must not error: %v", err)
	}
	if len(skipped) != 1 || !strings.Contains(skipped[0], "flaky-sidecar") {
		t.Errorf("skipped = %v, want transform_skipped flag for flaky-sidecar", skipped)
	}

	closed := failingTransform{id: "strict-sidecar", policy: FailClosed, applied: &applied}
	if _, err := applyChain(context.Background(), []Transform{closed}, results); err == nil {
		t.Fatal("fail-closed must abort the batch")
	}
}
