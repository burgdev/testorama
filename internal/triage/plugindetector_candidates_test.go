package triage

// plugindetector_candidates_test.go — the candidates read's KEPT
// DESCRIBE (continuation round T2-2: zone T's half of the ruling at
// f6752887, design 2.1 THE LAST VALID DESCRIBE IS KEPT FOR DISPLAY; the
// spec's scenario "A disabled plugin keeps its described name"). The
// host's snapshot keeps a detector's display fields (its name and
// description, per type its confidence, strictness and warning) in Desc
// while Described is false and the plugin is down, restarting, disabled
// or stopped, and clears them only when the plugin is removed or its
// manifest changes; the candidates builder reads them there. The
// generation stays live-only: a kept copy is text for a reader, never a
// formula. Before this round the builder gated every display field on
// Described, so a disabled plugin's row read an empty name, an empty
// description and the until-described confidence (medium).
//
// THE CONFLICT LOSER IS LISTED (triage lane T3, task 7's paragraph; design
// 2.1's table row "loser of a type-ownership conflict | conflict | the
// owner's | the owner's" is the law): the candidates read lists EVERY
// declaration of a type — the owner's row AND each loser's own row in
// state conflict — because the editor's row model (web
// detectionPolicy.ts pluginRowsOf) composes a type's ONE row from the
// entries the read carries: the owner first, then the losers, whose
// plugin ids become the row's alsoDeclaredBy (the ownership note) and
// conflictsWith (the conflict note). Before this round the builder
// skipped a non-owner's declaration, so a type two plugins declare read
// as one entry and the Conflict chip and the ownership note could never
// render. THE WIRE STAYS AT THE FOURTEEN FIELDS the client declares
// (web/src/api/types.ts; the master's ruling R-1: the client composes
// both lists from the rows, so the read carries no cross-reference list
// of its own) and every oracle below is a ROW oracle: the loser's own
// row in state conflict, with the display fields of ITS OWN describe and
// the honest note, is what makes the editor render.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/plugin"
)

// candidateOf answers the one candidates row listing the type (fatal
// when the read lists none).
func candidateOf(t *testing.T, e *typedEnv, fpType string) PluginCandidate {
	t.Helper()
	for _, c := range e.svc.PluginCandidates() {
		if c.Type == fpType {
			return c
		}
	}
	t.Fatalf("the candidates read must list %s", fpType)
	return PluginCandidate{}
}

// TestPluginCandidatesDisabledKeepsTheDescribedName — the spec's
// scenario against the REAL host and double: a running plugin's type
// carries its described name, description, confidence and strictness
// with the live generation; the operator disables it (the admin API's
// very call, Host.DisablePlugin) and the row KEEPS every display field
// with state reading disabled, the generation alone leaving the row (the
// describe's formula half belongs to the process that answered it); the
// re-enable brings the type back to running with the live describe.
func TestPluginCandidatesDisabledKeepsTheDescribedName(t *testing.T) {
	e := newTypedEnv(t)
	fx := startPlugins(t, e.svc, false, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the plugin to run")
	const name, desc = "Testplugin failing-file", "One defect per failing file (the test double)."
	if c := candidateOf(t, e, trDetType); c.State != "running" || c.Name != name || c.Description != desc ||
		c.Confidence != ConfidenceHigh || c.Strictness != StrictnessWindow || c.Generation != "1" || c.Reason != "" {
		t.Fatalf("the running plugin's type carries its live describe: %+v", c)
	}
	// the operator disables the plugin: the process dies, the state is disabled
	if err := fx.host.DisablePlugin(trDetPlugin, "the operator's switch"); err != nil {
		t.Fatal(err)
	}
	fx.waitState(t, trDetPlugin, plugin.StateDisabled, "the disable")
	c := candidateOf(t, e, trDetType)
	if c.State != "disabled" || c.Reason == "" {
		t.Fatalf("a disabled plugin's type reads state disabled with its honest note: %+v", c)
	}
	if c.Name != name || c.Description != desc || c.Confidence != ConfidenceHigh || c.Strictness != StrictnessWindow {
		t.Fatalf("a disabled plugin keeps the described name, description, confidence and strictness (design 2.1: the last valid describe is kept for display): %+v", c)
	}
	if c.Generation != "" {
		t.Fatalf("the generation is live-only (a kept copy is text for a reader, never a formula): %+v", c)
	}
	// re-enabled: running again, the live describe back with its generation
	if err := fx.host.EnablePlugin(trDetPlugin); err != nil {
		t.Fatal(err)
	}
	fx.waitState(t, trDetPlugin, plugin.StateRunning, "the re-enable")
	if c := candidateOf(t, e, trDetType); c.State != "running" || c.Name != name || c.Description != desc ||
		c.Confidence != ConfidenceHigh || c.Generation != "1" || c.Reason != "" {
		t.Fatalf("the re-enabled plugin's type carries the live describe again: %+v", c)
	}
}

// TestPluginCandidatesNeverDescribedAndRemovedRows — the ruling's other
// two rows: a detector NEVER described has no display name whatever the
// plugin's state (the editor shows the type name alone; confidence reads
// the until-described medium), and a plugin whose manifest left the
// plugin directory has NO row once the host reloads over the remaining
// manifests.
func TestPluginCandidatesNeverDescribedAndRemovedRows(t *testing.T) {
	e := newTypedEnv(t)
	// LOADED, never started: owned, never described
	loadPlugins(t, e.svc, triagePlugin{id: trDetPlugin, slug: "failing-file", role: "primary"})
	if c := candidateOf(t, e, trDetType); c.State != "starting" || c.Name != "" || c.Description != "" || c.Generation != "" ||
		c.Confidence != ConfidenceMedium || c.Strictness != StrictnessWindow || c.Role != "primary" {
		t.Fatalf("a never-described type carries no display name (the type name alone) and the until-described confidence: %+v", c)
	}
	// REMOVED: the manifest leaves the plugin directory; the host reloads
	// over the remaining manifests (here another plugin alone)
	loadPlugins(t, e.svc, triagePlugin{id: "testorama.other", slug: "other-file", role: "primary"})
	for _, c := range e.svc.PluginCandidates() {
		if c.Type == trDetType {
			t.Fatalf("a removed plugin's row is absent (the client renders the stored name unregistered): %+v", c)
		}
	}
	if c := candidateOf(t, e, "plugin:other-file"); c.PluginID != "testorama.other" || c.State != "starting" || c.Name != "" {
		t.Fatalf("the remaining plugin's type lists: %+v", c)
	}
}

// TestPluginCandidatesKeptFieldsMapPerType — the per-type mapping over a
// hand-built snapshot (the rows the lawful double cannot reach: a
// non-empty warning, a strictness other than the window label, a
// restarting plugin): the kept display fields land on the OWNING type's
// row, the generation stays live-only, and a live describe reads exactly
// as before the kept-copy read existed.
func TestPluginCandidatesKeptFieldsMapPerType(t *testing.T) {
	e := newTypedEnv(t)
	kept := plugin.DetectorRegistration{PluginID: "acme.one", DetectorID: "failing-file", ProducerID: "acme.one/failing-file",
		ConfigKey: plugin.DetectorConfigKey("acme.one", "failing-file"), State: plugin.StateRestarting, KeyOwner: true,
		// the kept copy: display fields only, no generation (displayDescribe)
		Desc: plugin.DetectorDescriptor{ID: "failing-file", Name: "Failing file", Description: "One defect per failing file.", Types: []plugin.DetectorTypeDescriptor{
			{Name: "plugin:failing-file", Confidence: "high", Strictness: "assertion", Warning: "merges groups with the same file"},
		}},
		Types: []plugin.DetectorTypeRegistration{{Name: "plugin:failing-file", Role: "primary", Owner: true, State: plugin.DetectorStateDown}}}
	live := plugin.DetectorRegistration{PluginID: "acme.two", DetectorID: "live", ProducerID: "acme.two/live",
		ConfigKey: plugin.DetectorConfigKey("acme.two", "live"), State: plugin.StateRunning, KeyOwner: true, Described: true,
		Desc: plugin.DetectorDescriptor{ID: "live", Name: "Live", Description: "Described now.", Generation: "7", Types: []plugin.DetectorTypeDescriptor{
			{Name: "plugin:live", Role: "primary", Confidence: "medium", Strictness: "message", Warning: "w"},
		}},
		Types: []plugin.DetectorTypeRegistration{{Name: "plugin:live", Role: "primary", Owner: true, State: plugin.DetectorStateRunning}}}
	e.svc.AttachPluginDetectors(&fakePluginHost{snap: &plugin.DetectorSnapshot{Detectors: []plugin.DetectorRegistration{kept, live}}})
	if c := candidateOf(t, e, "plugin:failing-file"); c.Name != "Failing file" || c.Description != "One defect per failing file." ||
		c.Confidence != "high" || c.Strictness != "assertion" || c.Warning != "merges groups with the same file" ||
		c.Generation != "" || c.State != "down" || c.Role != "primary" || c.ConfigKey != kept.ConfigKey {
		t.Fatalf("the restarting plugin's kept display fields land on its type's row, the generation stays live-only: %+v", c)
	}
	if c := candidateOf(t, e, "plugin:live"); c.Name != "Live" || c.Description != "Described now." || c.Confidence != "medium" ||
		c.Strictness != "message" || c.Warning != "w" || c.Generation != "7" || c.State != "running" {
		t.Fatalf("a live describe is unchanged by the kept-copy read: %+v", c)
	}
}

// --- the conflict loser is listed (design 2.1's table; task 7) ---------------------

// pluginCandidateWireFields is the exact field set of one candidates row,
// the client's declaration order (web/src/api/types.ts
// PluginPolicyCandidate): the wire carries these fourteen and no other
// (R-1: the client composes the ownership lists from the rows).
var pluginCandidateWireFields = []string{
	"type", "pluginId", "detectorId", "name", "description", "role", "confidence", "strictness",
	"warning", "generation", "state", "configKey", "nameable", "reason",
}

// candidatesOf answers every candidates row listing the type, in the
// read's order (the owner's first when several plugins declare it).
func candidatesOf(t *testing.T, e *typedEnv, fpType string) []PluginCandidate {
	t.Helper()
	var out []PluginCandidate
	for _, c := range e.svc.PluginCandidates() {
		if c.Type == fpType {
			out = append(out, c)
		}
	}
	return out
}

// candidateJSON marshals one row: the wire's exact spelling.
func candidateJSON(t *testing.T, c PluginCandidate) string {
	t.Helper()
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// requireWireFields fails unless the row's JSON carries exactly the
// client's fourteen fields, in their declaration order — never a
// cross-reference list, never a missing field.
func requireWireFields(t *testing.T, c PluginCandidate, what string) string {
	t.Helper()
	raw := candidateJSON(t, c)
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("%s: the row is not a JSON object: %v", what, err)
	}
	if len(m) != len(pluginCandidateWireFields) {
		t.Fatalf("%s: the row carries exactly the client's %d fields, got %d: %s", what, len(pluginCandidateWireFields), len(m), raw)
	}
	for i, f := range pluginCandidateWireFields {
		if _, has := m[f]; !has {
			t.Fatalf("%s: the row lacks the client's field %q: %s", what, f, raw)
		}
		// the declaration order: each field's key opens right after the previous one
		if got := strings.Index(raw, `"`+f+`":`); got < 0 || (i > 0 && got < strings.Index(raw, `"`+pluginCandidateWireFields[i-1]+`":`)) {
			t.Fatalf("%s: the field %q is out of the client's declaration order: %s", what, f, raw)
		}
	}
	return raw
}

// waitRunning waits for every named plugin to run under the fixture.
func waitRunning(t *testing.T, fx *pluginFixture, ids ...string) {
	t.Helper()
	for _, id := range ids {
		fx.waitState(t, id, plugin.StateRunning, id+" to run")
	}
}

// TestPluginCandidatesConflictLoserIsListed — design 2.1's table row
// "loser of a type-ownership conflict | conflict | the owner's | the
// owner's" against the REAL host and double: two loaded plugins declare
// one type and the read lists BOTH declarations. The owner's row comes
// first and runs; the loser's OWN row reads state conflict with its own
// plugin id, detector id and derived key, the display fields of its own
// describe, and the honest note. Each row carries exactly the client's
// fourteen fields (no cross-reference list: R-1 — the client composes
// the ownership and conflict lists from these two rows), and a type
// with ONE declarer keeps its byte-identical previous shape.
func TestPluginCandidatesConflictLoserIsListed(t *testing.T) {
	e := newTypedEnv(t)
	const ownerID, loserID = "testorama.aaa", "testorama.bbb"
	fx := startPlugins(t, e.svc, false,
		triagePlugin{id: ownerID, slug: "failing-file", role: "primary"},
		triagePlugin{id: loserID, slug: "failing-file", role: "primary"})
	waitRunning(t, fx, ownerID, loserID)
	rows := candidatesOf(t, e, trDetType)
	if len(rows) != 2 {
		t.Fatalf("a type two plugins declare lists TWO rows (the owner's and the conflict loser's), got %+v", rows)
	}
	owner, loser := rows[0], rows[1]
	if owner.PluginID != ownerID || owner.DetectorID != "failing-file" || owner.State != "running" || owner.Reason != "" ||
		owner.ConfigKey != plugin.DetectorConfigKey(ownerID, "failing-file") {
		t.Fatalf("the owner's row comes first and runs: %+v", owner)
	}
	requireWireFields(t, owner, "the owner's row")
	if loser.PluginID != loserID || loser.DetectorID != "failing-file" || loser.State != "conflict" || loser.Reason == "" ||
		loser.ConfigKey != plugin.DetectorConfigKey(loserID, "failing-file") || loser.Role != "primary" || !loser.Nameable {
		t.Fatalf("the loser's own row: its plugin id, detector id and derived key, state conflict with the honest note: %+v", loser)
	}
	if !strings.Contains(loser.Reason, "another loaded plugin owns") {
		t.Fatalf("the loser's note says another loaded plugin owns the type: %q", loser.Reason)
	}
	if loser.Name != "Testplugin failing-file" || loser.Description != "One defect per failing file (the test double)." ||
		loser.Confidence != ConfidenceHigh || loser.Strictness != StrictnessWindow {
		t.Fatalf("the loser's row keeps the display fields of its own describe: %+v", loser)
	}
	requireWireFields(t, loser, "the loser's row")
	// nothing else: the read lists the type's two declarations and no other
	if all := e.svc.PluginCandidates(); len(all) != 2 {
		t.Fatalf("the read lists exactly the type's two declarations, got %+v", all)
	}

	// THE SINGLE DECLARER keeps its byte-identical previous shape: the
	// client's fourteen fields, in order, nothing else (the literal the
	// server's "exactly the client's fields" pin is written against)
	e2 := newTypedEnv(t)
	fx2 := startPlugins(t, e2.svc, false, triagePlugin{id: loserID, slug: "failing-file", role: "primary"})
	waitRunning(t, fx2, loserID)
	one := candidateOf(t, e2, trDetType)
	raw := requireWireFields(t, one, "the single declarer's row")
	want := `{"type":"` + trDetType + `","pluginId":"` + loserID + `","detectorId":"failing-file","name":"Testplugin failing-file",` +
		`"description":"One defect per failing file (the test double).","role":"primary","confidence":"high","strictness":"window","warning":"",` +
		`"generation":"1","state":"running","configKey":"` + plugin.DetectorConfigKey(loserID, "failing-file") + `","nameable":true,"reason":""}`
	if raw != want {
		t.Fatalf("a type with one declarer keeps its exact previous wire shape:\n got %s\nwant %s", raw, want)
	}
}

// TestPluginCandidatesThreeDeclarersListThreeRowsByteOrder — three loaded
// plugins declare one type: the read lists THREE rows, the owner's first
// and the losers after it in BYTE order (the snapshot's plugin id order,
// which is the host's own ownership order: the id that sorts first owns
// the type, design 2.2), each loser in state conflict with its own
// plugin id and derived key and the honest note.
func TestPluginCandidatesThreeDeclarersListThreeRowsByteOrder(t *testing.T) {
	e := newTypedEnv(t)
	fx := startPlugins(t, e.svc, false,
		triagePlugin{id: "testorama.ccc", slug: "failing-file", role: "primary"},
		triagePlugin{id: "testorama.aaa", slug: "failing-file", role: "primary"},
		triagePlugin{id: "testorama.bbb-1", slug: "failing-file", role: "primary"})
	waitRunning(t, fx, "testorama.aaa", "testorama.bbb-1", "testorama.ccc")
	rows := candidatesOf(t, e, trDetType)
	if len(rows) != 3 {
		t.Fatalf("three declarers list three rows, got %+v", rows)
	}
	var order []string
	for _, c := range rows {
		order = append(order, c.PluginID)
	}
	// byte order: "testorama.bbb-1" < "testorama.ccc" (and the owner first)
	if got := strings.Join(order, ","); got != "testorama.aaa,testorama.bbb-1,testorama.ccc" {
		t.Fatalf("the owner's row comes first and the losers follow in byte order, got %s", got)
	}
	owner := rows[0]
	if owner.State != "running" || owner.Reason != "" || owner.ConfigKey != plugin.DetectorConfigKey("testorama.aaa", "failing-file") {
		t.Fatalf("the id-sorted first plugin owns the type: %+v", owner)
	}
	requireWireFields(t, owner, "the owner's row")
	for _, c := range rows[1:] {
		if c.State != "conflict" || c.Reason == "" || c.ConfigKey != plugin.DetectorConfigKey(c.PluginID, "failing-file") ||
			c.Name != "Testplugin failing-file" || c.Confidence != ConfidenceHigh {
			t.Fatalf("a loser reads conflict, with its own derived key, the display fields of its own describe and the honest note: %+v", c)
		}
		requireWireFields(t, c, "the loser "+c.PluginID+"'s row")
	}
}

// TestPluginCandidatesOwnerRemovedFormerLoserOwns — the owner's manifest
// leaves the plugin directory and the host reloads over the remaining
// manifests (design 2.2: the sort is recomputed, the former loser owns
// the type): under the new host the former loser's row is the type's
// ONLY row, running, no longer conflict, carrying the client's fourteen
// fields; the removed owner has no row at all.
func TestPluginCandidatesOwnerRemovedFormerLoserOwns(t *testing.T) {
	e := newTypedEnv(t)
	const ownerID, loserID = "testorama.aaa", "testorama.bbb"
	fx := startPlugins(t, e.svc, false,
		triagePlugin{id: ownerID, slug: "failing-file", role: "primary"},
		triagePlugin{id: loserID, slug: "failing-file", role: "primary"})
	waitRunning(t, fx, ownerID, loserID)
	if rows := candidatesOf(t, e, trDetType); len(rows) != 2 {
		t.Fatalf("before the reload the type lists two rows, got %+v", rows)
	}

	// THE RELOAD: the previous generation is stopped, the server builds a
	// NEW host over the remaining manifests and attaches it (the server's
	// call at every reload)
	fx.host.Stop(context.Background())
	fx2 := startPlugins(t, e.svc, false, triagePlugin{id: loserID, slug: "failing-file", role: "primary"})
	waitRunning(t, fx2, loserID)
	rows := candidatesOf(t, e, trDetType)
	if len(rows) != 1 || rows[0].PluginID != loserID || rows[0].State != "running" || rows[0].Reason != "" ||
		rows[0].ConfigKey != plugin.DetectorConfigKey(loserID, "failing-file") {
		t.Fatalf("after the reload the former loser owns the type: its row is the type's only one, running, no longer conflict: %+v", rows)
	}
	requireWireFields(t, rows[0], "the former loser's row after the reload")
	for _, c := range e.svc.PluginCandidates() {
		if c.PluginID == ownerID {
			t.Fatalf("the removed owner has no row: %+v", c)
		}
	}
}

// TestPluginCandidatesOwnerChangedByAdditionFormerOwnerReadsConflict —
// design 2.2's RULING that ADDING a plugin can move ownership too: a
// newly loaded plugin whose id sorts first takes the type at that load
// and the former owner reads conflict. Observed through the read: the
// new plugin's row owns the type (running, first) and the former owner's
// row reads conflict, second, with its own derived key and the note.
func TestPluginCandidatesOwnerChangedByAdditionFormerOwnerReadsConflict(t *testing.T) {
	e := newTypedEnv(t)
	const newID, oldID = "testorama.aaa", "testorama.bbb"
	fx := startPlugins(t, e.svc, false, triagePlugin{id: oldID, slug: "failing-file", role: "primary"})
	waitRunning(t, fx, oldID)
	if rows := candidatesOf(t, e, trDetType); len(rows) != 1 || rows[0].State != "running" {
		t.Fatalf("alone, the first plugin owns the type: %+v", rows)
	}

	// THE RELOAD with a plugin that sorts first newly in the directory
	fx.host.Stop(context.Background())
	fx2 := startPlugins(t, e.svc, false,
		triagePlugin{id: newID, slug: "failing-file", role: "primary"},
		triagePlugin{id: oldID, slug: "failing-file", role: "primary"})
	waitRunning(t, fx2, newID, oldID)
	rows := candidatesOf(t, e, trDetType)
	if len(rows) != 2 {
		t.Fatalf("the type lists the new owner's row and the former owner's: %+v", rows)
	}
	if rows[0].PluginID != newID || rows[0].State != "running" || rows[0].Reason != "" {
		t.Fatalf("the newly loaded plugin owns the type, its row first: %+v", rows[0])
	}
	if rows[1].PluginID != oldID || rows[1].State != "conflict" || rows[1].Reason == "" ||
		rows[1].ConfigKey != plugin.DetectorConfigKey(oldID, "failing-file") {
		t.Fatalf("the former owner reads conflict, its row second, with its own derived key and the note: %+v", rows[1])
	}
}

// TestPluginCandidatesLoserRowsCarryTheirOwnDescribeAndTheKeyCollision —
// the rows the lawful double cannot reach, over a hand-built snapshot:
// (a) each loser's row carries the display fields of ITS OWN describe
// (distinct names), whatever the snapshot's order (a hand-built snapshot
// is not the host's: the real host orders by plugin id — the oracle
// above); (b) the key collision of design 2.2 (the web's "a conflict
// entry that is a type's only entry"): a detector that owns its type but
// lost its derived key reads conflict — its row is its type's only one,
// with its own key and the honest note — while the key's holder runs.
func TestPluginCandidatesLoserRowsCarryTheirOwnDescribeAndTheKeyCollision(t *testing.T) {
	e := newTypedEnv(t)
	reg := func(id, det, typ string, owner, keyOwner bool, state plugin.DetectorTypeState, name string) plugin.DetectorRegistration {
		return plugin.DetectorRegistration{PluginID: id, DetectorID: det, ProducerID: id + "/" + det,
			ConfigKey: plugin.DetectorConfigKey(id, det), State: plugin.StateRunning, KeyOwner: keyOwner, Described: true,
			Desc: plugin.DetectorDescriptor{ID: det, Name: name, Description: "Described by " + id + ".", Generation: "1", Types: []plugin.DetectorTypeDescriptor{
				{Name: typ, Role: "primary", Confidence: "high", Strictness: "window", Warning: ""},
			}},
			Types: []plugin.DetectorTypeRegistration{{Name: typ, Role: "primary", Owner: owner, State: state}}}
	}
	const shared = "plugin:failing-file"
	// (a) NOT in id order: the owner sits between two losers
	zzz := reg("acme.zzz", "failing-file", shared, false, true, plugin.DetectorStateConflict, "Zeta file")
	aaa := reg("acme.aaa", "failing-file", shared, true, true, plugin.DetectorStateRunning, "Alpha file")
	mmm := reg("acme.mmm", "failing-file", shared, false, true, plugin.DetectorStateConflict, "Mike file")
	e.svc.AttachPluginDetectors(&fakePluginHost{snap: &plugin.DetectorSnapshot{Detectors: []plugin.DetectorRegistration{zzz, aaa, mmm}}})
	rows := candidatesOf(t, e, shared)
	if len(rows) != 3 || rows[0].PluginID != "acme.zzz" || rows[1].PluginID != "acme.aaa" || rows[2].PluginID != "acme.mmm" {
		t.Fatalf("every declaration lists, in snapshot order: %+v", rows)
	}
	owner := rows[1]
	if owner.State != "running" || owner.Name != "Alpha file" || owner.Reason != "" {
		t.Fatalf("the owner's row runs and reads by its own describe: %+v", owner)
	}
	for _, c := range []PluginCandidate{rows[0], rows[2]} {
		if c.State != "conflict" || c.Reason == "" {
			t.Fatalf("a loser reads conflict with the honest note: %+v", c)
		}
		requireWireFields(t, c, "the loser "+c.PluginID+"'s row")
	}
	if rows[0].Name != "Zeta file" || rows[0].Description != "Described by acme.zzz." || rows[2].Name != "Mike file" ||
		rows[2].Description != "Described by acme.mmm." || rows[0].Confidence != ConfidenceHigh || rows[0].Generation != "1" ||
		rows[0].ConfigKey != plugin.DetectorConfigKey("acme.zzz", "failing-file") {
		t.Fatalf("each loser's row carries the display fields of ITS OWN describe: %+v %+v", rows[0], rows[2])
	}

	// (b) THE KEY COLLISION: acme.collide owns its type but another
	// detector derives its key (the 64-bit safety net)
	collide := reg("acme.collide", "x", "plugin:colliding", true, false, plugin.DetectorStateConflict, "Collide")
	collide.ConfigKey = "p-0123456789abcdef"
	holder := reg("acme.holder", "y", "plugin:held", true, true, plugin.DetectorStateRunning, "Holder")
	holder.ConfigKey = collide.ConfigKey
	e.svc.AttachPluginDetectors(&fakePluginHost{snap: &plugin.DetectorSnapshot{Detectors: []plugin.DetectorRegistration{collide, holder}}})
	if rows := candidatesOf(t, e, "plugin:colliding"); len(rows) != 1 || rows[0].State != "conflict" || rows[0].Reason == "" ||
		rows[0].PluginID != "acme.collide" || rows[0].ConfigKey != "p-0123456789abcdef" || rows[0].Name != "Collide" {
		t.Fatalf("a type's only entry that lost its key is its own row in the conflict state, with its own key and the note: %+v", rows)
	}
	requireWireFields(t, candidateOf(t, e, "plugin:colliding"), "the key-collision loser's row")
	if h := candidateOf(t, e, "plugin:held"); h.State != "running" || h.PluginID != "acme.holder" || h.Reason != "" {
		t.Fatalf("the key's holder runs: %+v", h)
	}
}
