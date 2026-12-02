package server_test

// it_milestone_field_drift_test.go — the milestone field-drift pin
// (add-test-strategy B3): the 2026-11-09 dated version exists because
// 32629a6 added the testRun-detail "milestone" field to the wire
// WITHOUT a version cut and the fixture gate reded (spec 10). The
// product side landed (version cut + goldens); this test pins the CUT
// ITSELF, which the fixture gate alone cannot:
//
//   - the registry entry (a dated version can be silently dropped from
//     Default() — the gate then just stops replaying that version, its
//     golden orphaned, and nothing reds);
//   - the changelog entry documenting the milestone block (the version
//     cut's whole point is documenting the drift);
//   - BOTH wire legs of the field in EVERY supported version's golden:
//     the explicit null (unassigned — the combobox's degraded-state
//     distinction) and the assigned block's shape ({id, name, source}
//     — a rename of any key inside the block is drift the scenario
//     read must catch, which it now does via the milestone-create /
//     milestone-assign / testRun-detail-assigned steps).
//
// If this test reds because the field legitimately changed shape: that
// is a NEW drift — regenerate the goldens with -update-golden under
// review (in alpha a breaking change lands in every version; from the
// first customer, cut a dated version), and update the
// registry-assertions here to the new documentation.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/apiversion"
)

// milestoneCutCode is the dated version the milestone field's addition
// was cut into (apiversion.go's Default registry documents it).
const milestoneCutCode = "2026-11-09"

func TestMilestoneFieldCutPinned(t *testing.T) {
	t.Parallel()
	reg := apiversion.Default()

	// The cut exists and is supported.
	cut, ok := reg.Get(milestoneCutCode)
	if !ok {
		t.Fatalf("the %s dated version (the milestone field's cut) is no longer in the production registry — removing it un-documents the field's drift; if the removal is deliberate, spec 10 demands the story lands with the change", milestoneCutCode)
	}
	// The cut documents the milestone block (its changelog names the
	// field and the endpoint — the drift note for version consumers).
	doc := strings.ToLower(strings.Join(changelogText(cut.Changelog), " "))
	if !strings.Contains(doc, "milestone") || !strings.Contains(doc, "testruns/{testrun}") {
		t.Errorf("the %s changelog no longer documents the testRun-detail milestone block: %q", milestoneCutCode, doc)
	}

	// Every supported version's golden pins BOTH wire legs.
	for _, code := range reg.Codes() {
		path := gateGoldenPath(code)
		raw, err := os.ReadFile(path) //nolint:gosec // G304: the test's own golden file: gateGoldenPath's constant testdata path per supported version (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Errorf("version %s: golden missing (%s): %v — the fixture gate needs it; regenerate with -update-golden", code, path, err)
			continue
		}
		var doc struct {
			Steps map[string]struct {
				Status int             `json:"status"`
				Body   json.RawMessage `json:"body"`
			} `json:"steps"`
		}
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Errorf("version %s: golden does not parse: %v", code, err)
			continue
		}
		// Leg 1: the unassigned explicit null (testRun-detail step).
		det, ok := doc.Steps["testRun-detail"]
		if !ok {
			t.Errorf("version %s: golden has no testRun-detail step", code)
			continue
		}
		if !fieldPresent(t, det.Body, "milestone") {
			t.Errorf("version %s: testRun-detail golden does not carry the milestone field (the explicit null leg) — the field may only leave the wire under review: in alpha a breaking change lands in every version and the goldens regenerate; from the first customer, via a new dated version", code)
		}
		// Leg 2: the assigned block's shape.
		assigned, ok := doc.Steps["testRun-detail-assigned"]
		if !ok {
			t.Errorf("version %s: golden has no testRun-detail-assigned step — the assigned shape is unpinned; the gate scenario must create+assign a milestone before the second detail read", code)
			continue
		}
		blk, _, _ := findKey(assigned.Body, "milestone")
		if blk == nil {
			t.Errorf("version %s: testRun-detail-assigned golden carries no milestone block", code)
			continue
		}
		var block struct {
			Name   string `json:"name"`
			Source string `json:"source"`
		}
		if err := json.Unmarshal(blk, &block); err != nil {
			t.Errorf("version %s: milestone block does not unmarshal into {name, source}: %v", code, err)
			continue
		}
		if block.Name != wantGateMilestoneName || block.Source != "manual" {
			t.Errorf("version %s: assigned milestone block = {name: %q, source: %q}, want {name: %q, source: \"manual\"} — shape drift inside the block is a breaking change: in alpha it lands in every version with the goldens regenerated under review; from the first customer, it needs a new dated version", code, block.Name, block.Source, wantGateMilestoneName)
		}
	}
}

// wantGateMilestoneName is the milestone the gate scenario creates
// (it_version_test.go's milestone-create step). Duplicated here on
// purpose: this test pins the SCENARIO's fixture, so a rename of the
// scenario's milestone name must consciously update this pin too.
const wantGateMilestoneName = "gate-ms"

// changelogText renders a changelog's entries for substring checks.
func changelogText(cs []apiversion.Change) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.Kind+" "+c.Description)
	}
	return out
}

// fieldPresent reports whether the top-level data object of a gate
// response body carries the named field.
func fieldPresent(t *testing.T, raw json.RawMessage, field string) bool {
	t.Helper()
	var env struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("golden body does not unmarshal: %v", err)
	}
	if env.Data == nil {
		t.Fatalf("golden body has no data envelope")
	}
	_, ok := env.Data[field]
	return ok
}

// findKey locates `key` inside the data envelope's object and returns
// its raw value.
func findKey(raw json.RawMessage, key string) (json.RawMessage, string, bool) {
	var env struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil || env.Data == nil {
		return nil, "", false
	}
	v, ok := env.Data[key]
	return v, key, ok
}
