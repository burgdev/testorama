// plugindetector_ruling_test.go — the two scenarios that were red on
// the read-path gap and are green under design section 10's ONE NAMED
// EXCEPTION (asyncIdentityFor's plugin branch asks the bridge for the
// describe's generation): "Recovery re-drives the park" and "A
// supplement composes with the plugin match". Ordinary tests since the
// ruling (commit f8b84734); the JS branch beside the exception is
// pinned by plugin_identity_jspin_test.go.

package triage

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestPluginParkSweepAttachesThePluginFact — spec "Recovery re-drives
// the park": a plugin that failed batches recovers; the parked results
// attach under the plugin's type on the next sweep (once their facts
// store and a defect claims the shape).
func TestPluginParkSweepAttachesThePluginFact(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary", mode: "crash"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	for i := 1; i <= 2; i++ {
		fx.waitState(t, trDetPlugin, "running", "the plugin to come back")
		e.seedResultFull(t, fmt.Sprintf("rr%d", i), fmt.Sprintf("rrc%d", i), "failed", "boom recover", "at RR.Code (r.ts:1)")
		e.poll(t)
		if e.parkCountOf(t, fmt.Sprintf("rr%d", i)) == 0 {
			t.Fatalf("rr%d parks while the plugin crashes", i)
		}
	}
	// the plugin recovers (a lawful process replaces the crasher)
	e.svc.AttachPluginDetectors(nil)
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	e.seedResultFull(t, "rr3", "rrc3", "failed", "boom recover", "at RR.Code (r.ts:1)")
	e.poll(t)
	// WITH THE RULING the fresh result's queue row speaks the PLUGIN type
	// (the ladder found its stored fact); without it the row is the
	// fallback's and this oracle is red by design.
	sg := e.openSuggestionOf(t, "p1", trDetType)
	if sg == nil {
		t.Fatalf("the recovered plugin's fresh failure mints under the plugin type (the gen-aware read sees p1.g0); open rows: %+v", e.mustOpenRows(t))
	}
	defectID := e.confirmSuggestionIn(t, "p1", trDetType)
	// the parked results' facts do NOT exist yet: their groups FAILED
	// (served, not skipped), so the consumer's retry set holds nothing
	// for them — the SWEEP is the re-asker (design: "on the next sweep")
	for i := 1; i <= 2; i++ {
		if rows := e.asyncRows(t, fmt.Sprintf("rr%d", i)); len(rows) != 0 {
			t.Fatalf("rr%d: a failed group's result waits for the sweep, got %+v", i, rows)
		}
	}
	// past Δ, the sweep re-asks the recovered plugin for each parked
	// result (its own transaction), then reads the fact and attaches
	old := nowFunc
	nowFunc = func() time.Time { return time.Now().Add(parkMinRetryDeltaMs*time.Millisecond + time.Minute) }
	t.Cleanup(func() { nowFunc = old })
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		if rows := e.asyncRows(t, fmt.Sprintf("rr%d", i)); len(rows) != 1 {
			t.Fatalf("rr%d: the sweep's re-ask stores the recovered plugin's fact, got %+v", i, rows)
		}
		if got := e.resultDefect(t, fmt.Sprintf("rr%d", i)); got != defectID {
			t.Fatalf("rr%d attaches under the plugin type on the sweep: got %q want %s", i, got, defectID)
		}
		var outcome string
		var resolved *int64
		if err := e.d.Read.QueryRowContext(ctx, `SELECT outcome, resolved_at FROM result_fp_parks WHERE result_id = ?`, fmt.Sprintf("rr%d", i)).Scan(&outcome, &resolved); err != nil || resolved == nil || outcome != ParkOutcomeAttached {
			t.Fatalf("rr%d's park resolves attached on the sweep: outcome=%q resolved=%v err=%v", i, outcome, resolved, err)
		}
	}
}

// mustOpenRows lists the project's open suggestion rows (a failure message).
func (e *typedEnv) mustOpenRows(t *testing.T) []Suggestion {
	t.Helper()
	items, _, err := e.svc.ListSuggestions(context.Background(), "p1", "open", "", "", 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// TestPluginSupplementComposesWithThePluginMatch — spec "A supplement
// composes with a plugin match": the failure keeps the plugin match
// link and gains a custom-kind link on the custom's target.
func TestPluginSupplementComposesWithThePluginMatch(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	e.setPolicy(t, "p1", pluginPolicy(""))
	// a defect CLAIMED under the plugin type (the ladder's attach target)
	e.seedResultFull(t, "rs0", "rsc0", "failed", "boom compose", "at RS.Code (r.ts:1)")
	e.poll(t)
	hash := e.asyncRows(t, "rs0")[0].hash
	claimed := e.seedDefectClaiming(t, trDetType, hash, "Claimed under the plugin primary")
	supp, err := e.svc.CreateDefect(ctx, "human", "p1", "the supplement holder", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	mode := ModeSupplement
	on := true
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`boom\s+compose`), TargetDefectID: strPtr(supp.ID), Mode: &mode, AutoMerge: &on}); err != nil {
		t.Fatal(err)
	}
	// the same shape as the claimed one (the plugin's Key derives from
	// the message) so the ladder's probe finds the claim
	e.seedResultFull(t, "rs1", "rsc1", "failed", "boom compose", "at RS.Code (r.ts:2)")
	e.poll(t)
	if got := e.resultDefect(t, "rs1"); got != claimed {
		t.Fatalf("the plugin match link lands (the ladder attached under the plugin type): got %q want %s", got, claimed)
	}
	var customLinks int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'rs1' AND defect_id = ? AND link_kind = 'custom'`, supp.ID).Scan(&customLinks); err != nil {
		t.Fatal(err)
	}
	if customLinks != 1 {
		t.Fatalf("the custom-kind link lands beside the plugin match, got %d", customLinks)
	}
}
