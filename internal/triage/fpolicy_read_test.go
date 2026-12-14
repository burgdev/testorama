package triage

// fpolicy_read_test.go — THE EFFECTIVE DETECTION POLICY READ'S ORACLES
// (openspec add-policy-picker, tasks 3 + 4; design §3.1):
//
//   - (a) EQUIVALENCE: over the plane matrix (every plane set, legacy and
//     detection spellings, an empty enabled, a corrupt org row, a
//     role-law skip) each fields.*.effective equals fpCfgFor's config
//     field for field, and each fields.*.inherited equals fpCfgFor's
//     answer for the same project with its own policy row DELETED — the
//     resolver unchanged, the read proven equal to it in both modes;
//   - (b) PROVENANCE: every source is a plane whose applied layer spells
//     the field (boot and default excepted) and no INNER applied layer
//     spells it (the role-law skips excepted); the spec's provenance
//     scenario pins the exact planes, the two enabled halves answered
//     apart;
//   - (c) HONESTY: the corrupt plane is in ignored with the parse's
//     reason, absent from layers, and the answer is complete;
//   - (d) the vocabulary carries AssertionStrictWarning verbatim, every
//     registered type, the fallback vocabulary and the js family's
//     declared role and confidence;
//   - (e) limits is {16, DetectorMaxTypes, 4096}, the 16 pinned against
//     the validator;
//   - the wire shape: stored (dialects detection | legacy | invalid, the
//     empty layer, absent when no row), layers [] / ignored [] never
//     null, no null value in the computed fields, rewrite null unless
//     legacy;
//   - the boot plane: the loader's explicit knobs and a spelled
//     fingerprint.active answer from boot; the boot mapping moves the
//     answer to the instance row; an inner plane still wins over both.
//
// TestLegacyRewriteRecipe (task 4; FIX ROUND 1 — the minimal rewrite,
// design §3.3 item 1): for every legacy fixture the recipe passes both
// validators; applied as the project layer it resolves to the SAME
// matching type, the SAME async names and the SAME active sync types as
// before; enabled is OMITTED unless it must be spelled (a non-empty
// plugin_types, or a dropped case_scoped that changes which windows store
// facts) and every spelled list is NAMED in pins; an omitted list keeps
// the inheritance (an outer plane's change still reaches the project); a
// layer with only formula knobs — or an empty plugin_types — offers no
// recipe; a recipe the save path refuses is blocked with the server's
// reason (the 16-entry bound, the detector cap). The JS save-time hook is
// part of the recipe's gate, but a valid legacy layer can never name a js
// type (the legacy spelling refuses it at the parse) — pinned as such.
//
// THE FIX ROUND'S OWN PINS (tasks.md task 19):
//   - TestFPProjectLayerRemovedSeam — the seam matches the KEY ARGUMENT
//     (design §3.3 item 9): the project policy read is blanked, a second
//     project_settings read under another key passes through, another
//     table's read carrying the key passes through;
//   - the "one snapshot" subtest — a writer moves the project to another
//     space BETWEEN the two resolver runs and effective and inherited
//     still answer from one snapshot (item 7; the WAL verified);
//   - the "only the policy key's rows" subtest — a recording querier
//     holds the read's whole SQL footprint to the scope read and the
//     policy key's own rows (item 10);
//   - design §10 (the web half's review): item 7 — inside the matrix,
//     every inheritedSource equals the attribution recomputed over the
//     real world with the project row deleted, field for field; item 8 —
//     the boot entry appears iff the deployment's config spells a policy
//     knob, spelling exactly what it spells, outermost first, before and
//     after the boot mapping.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// fpReadCfg is one plane-matrix world: which rows each plane stores (""
// = no row) and whether the project sits in the env's space.
type fpReadCfg struct {
	name    string
	global  string
	org     string
	space   string
	project string
	grouped bool
	// fakes swaps the registry for a suggest-role js type (the role-law
	// skip needs a registry that declares one — the production registry
	// declares every js: type primary).
	fakes bool
	// ignored lists the ignored entries the world SEEDS (a corrupt plane,
	// or the corrupt field of a role-law skip) — the read must list each
	// of them and nothing else (the reason is free text).
	ignored []PolicyIgnoredPlane
}

var fpReadMatrix = []fpReadCfg{
	{name: "nothing stored"},
	{name: "instance legacy only", global: `{"match_type":"top","signature_anchor":"auto","plugin_types":["plugin:one"]}`},
	{name: "every plane, both spellings, lists replace",
		global:  `{"match_type":"top","signature_anchor":"auto","plugin_types":["plugin:one"]}`,
		org:     `{"primary":"bottom","suggest":["message"],"enabled":["bottom","plugin:one","plugin:two"]}`,
		space:   `{"suggest":[]}`,
		project: `{"enabled":["plugin:three"]}`,
		grouped: true},
	{name: "an empty enabled on the project over a spelled org list",
		org: `{"enabled":["top","case_top"],"primary":"case_top"}`, project: `{"enabled":[]}`, grouped: true},
	{name: "a corrupt org row (mixed dialects)", global: `{"primary":"bottom"}`,
		org: `{"primary":"top","match_type":"bottom"}`, project: `{"fallback":"top"}`, grouped: true,
		ignored: []PolicyIgnoredPlane{{Plane: PolicySourceOrg}}},
	{name: "a role-law skip on the space plane (a suggest-role primary)",
		global: `{"primary":"case_top"}`, space: `{"primary":"js:g.beta"}`, project: `{"fallback":"bottom"}`, grouped: true, fakes: true,
		ignored: []PolicyIgnoredPlane{{Plane: PolicySourceSpace, Field: "primary"}}},
	{name: "the legacy plugin_types moves the async half alone",
		org: `{"primary":"bottom","enabled":["bottom","plugin:one"]}`, project: `{"plugin_types":["plugin:two"]}`, grouped: true},
	{name: "the spec's provenance scenario",
		global: `{"enabled":["top","bottom","case_top"]}`, org: `{"plugin_types":["plugin:x"]}`,
		space: `{"primary":"auto"}`, project: `{"fallback":"bottom"}`, grouped: true},
	{name: "the detectors map, replaced by an empty one",
		org: `{"detectors":{"message":{}}}`, project: `{"detectors":{}}`, grouped: true},
	{name: "a corrupt project row", org: `{"primary":"bottom"}`, project: `{"nope":1}`, grouped: true,
		ignored: []PolicyIgnoredPlane{{Plane: PolicySourceProject}}},
	{name: "ungrouped: no space plane", space: `{"primary":"top"}`, project: `{"fallback":"case_bottom"}`},
}

// fpMatrix answers one matrix world by name.
func fpMatrix(name string) fpReadCfg {
	for _, c := range fpReadMatrix {
		if c.name == name {
			return c
		}
	}
	panic("no matrix world named " + name)
}

// seed writes the world's rows and the project (grouped per the world).
func (c fpReadCfg) seed(t *testing.T, e *dpolicyEnv, project string) {
	t.Helper()
	if c.global != "" {
		e.setGlobalPolicy(t, c.global)
	}
	if c.org != "" {
		e.setOrgPolicy(t, c.org)
	}
	if c.space != "" {
		e.setSpacePolicy(t, c.space)
	}
	if project != "" {
		fpPutProject(t, e, project, c.project, c.grouped) // "" = no policy row
	}
	if c.fakes {
		registerFakes(e.svc, &fakeAsyncDetector{id: "beta", typeName: "js:g.beta", role: RoleSuggest})
	}
}

// fpPutProject ensures the project row, groups it into the env's org (the
// env's space when grouped) and upserts its policy row ("" = no row).
func fpPutProject(t *testing.T, e *dpolicyEnv, project, policy string, grouped bool) {
	t.Helper()
	ctx := context.Background()
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES (?, ?, ?)`, project, project, time.Now().UnixMilli()); err != nil {
		t.Fatalf("ensure project %s: %v", project, err)
	}
	if policy != "" {
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, 'test')
			 ON CONFLICT(project_id, key) DO UPDATE SET value = excluded.value`),
			project, ProjectFingerprintKey, policy, time.Now().UnixMilli()); err != nil {
			t.Fatalf("put project policy %s: %v", project, err)
		}
	}
	if grouped {
		e.groupProject(t, project, e.space)
	} else {
		e.groupProject(t, project, "")
	}
}

// fpClearPlanes removes the env's org and space policy rows (a shared
// env's per-fixture reset).
func fpClearPlanes(t *testing.T, e *dpolicyEnv) {
	t.Helper()
	ctx := context.Background()
	for _, q := range []string{
		`DELETE FROM org_settings WHERE org_id = ? AND key = ?`,
		`DELETE FROM space_settings WHERE space_id = ? AND key = ?`,
	} {
		var id string
		if strings.Contains(q, "org_settings") {
			id = e.org
		} else {
			id = e.space
		}
		if _, err := e.d.Write.ExecContext(ctx, q, id, ProjectFingerprintKey); err != nil {
			t.Fatalf("clear plane: %v", err)
		}
	}
}

// fpWantFields is the resolver's cfg, field for field, rendered the way
// the read's contract states the engine's nil readings ("" = top; a nil
// suggest list = [message]; empty active types = [top, bottom]; a nil
// detectors map = {}).
type fpWantFields struct {
	caseScoped bool
	anchor     string
	primary    string
	fallback   string
	suggest    []string
	windows    []string
	async      []string
	detectors  map[string]json.RawMessage
}

func fpWant(cfg FingerprintConfig) fpWantFields {
	w := fpWantFields{caseScoped: cfg.CaseScoped, anchor: cfg.SignatureAnchor, primary: cfg.MatchType,
		fallback: cfg.Fallback, suggest: cfg.Suggest, windows: cfg.ActiveTypes, async: cfg.PluginTypes, detectors: cfg.Detectors}
	if w.anchor == "" {
		w.anchor = FPTypeTop
	}
	if w.suggest == nil {
		w.suggest = []string{FPTypeMessage}
	}
	if len(w.windows) == 0 {
		w.windows = []string{FPTypeTop, FPTypeBottom}
	}
	if w.async == nil {
		w.async = []string{}
	}
	if w.detectors == nil {
		w.detectors = map[string]json.RawMessage{}
	}
	return w
}

// fpHalf selects one provenance half of a PolicyFields.
type fpHalf struct {
	name   string
	field  func(PolicyFields, string) PolicyField
	planes []string // the planes the walk may attribute to, outermost first
}

var fpEffectiveHalf = fpHalf{"effective", fpFieldOf, []string{PolicySourceInstance, PolicySourceOrg, PolicySourceSpace, PolicySourceProject}}
var fpInheritedHalf = fpHalf{"inherited", inheritedField, []string{PolicySourceInstance, PolicySourceOrg, PolicySourceSpace}}

// fpKnobNames are the seven knobs' wire names; fpAllKeys adds the two
// enabled halves.
var fpKnobNames = []string{"case_scoped", "signature_anchor", "primary", "fallback", "suggest", "enabled", "detectors"}
var fpAllKeys = append(append([]string{}, fpKnobNames[:5]...), "enabled.windows", "enabled.async", "detectors")

// fpFieldOf answers one knob's EFFECTIVE provenance as a PolicyField.
func fpFieldOf(f PolicyFields, key string) PolicyField {
	switch key {
	case "case_scoped":
		return f.CaseScoped
	case "signature_anchor":
		return f.SignatureAnchor
	case "primary":
		return f.Primary
	case "fallback":
		return f.Fallback
	case "suggest":
		return f.Suggest
	case "enabled":
		return f.Enabled.PolicyField
	case "enabled.windows":
		return f.Enabled.Windows
	case "enabled.async":
		return f.Enabled.Async
	case "detectors":
		return f.Detectors
	}
	panic("no knob named " + key)
}

// inheritedField answers one knob's INHERITED provenance as a PolicyField.
func inheritedField(f PolicyFields, key string) PolicyField {
	switch key {
	case "case_scoped":
		return PolicyField{Effective: f.CaseScoped.Inherited, Source: f.CaseScoped.InheritedSource}
	case "signature_anchor":
		return PolicyField{Effective: f.SignatureAnchor.Inherited, Source: f.SignatureAnchor.InheritedSource}
	case "primary":
		return PolicyField{Effective: f.Primary.Inherited, Source: f.Primary.InheritedSource}
	case "fallback":
		return PolicyField{Effective: f.Fallback.Inherited, Source: f.Fallback.InheritedSource}
	case "suggest":
		return PolicyField{Effective: f.Suggest.Inherited, Source: f.Suggest.InheritedSource}
	case "enabled":
		return PolicyField{Effective: f.Enabled.Inherited, Source: f.Enabled.InheritedSource}
	case "enabled.windows":
		return PolicyField{Effective: f.Enabled.Windows.Inherited, Source: f.Enabled.Windows.InheritedSource}
	case "enabled.async":
		return PolicyField{Effective: f.Enabled.Async.Inherited, Source: f.Enabled.Async.InheritedSource}
	case "detectors":
		return PolicyField{Effective: f.Detectors.Inherited, Source: f.Detectors.InheritedSource}
	}
	panic("no knob named " + key)
}

// fpAssertFields pins one provenance half against the resolver's cfg,
// field for field.
func fpAssertFields(t *testing.T, label string, half fpHalf, f PolicyFields, cfg FingerprintConfig) {
	t.Helper()
	w := fpWant(cfg)
	want := map[string]any{
		"case_scoped": w.caseScoped, "signature_anchor": w.anchor, "primary": w.primary, "fallback": w.fallback,
		"suggest": w.suggest, "enabled": append(append([]string{}, w.windows...), w.async...),
		"enabled.windows": w.windows, "enabled.async": w.async, "detectors": w.detectors,
	}
	for _, key := range fpAllKeys {
		got := half.field(f, key).Effective
		if !reflect.DeepEqual(got, want[key]) {
			t.Errorf("%s %s = %#v, want fpCfgFor's %#v", label, key, got, want[key])
		}
	}
}

// fpSpells reports whether one applied layer spells the knob (either
// spelling): primary ← primary | match_type; enabled ← enabled for the
// whole list and the windows, enabled | plugin_types for the async half.
func fpSpells(layer json.RawMessage, key string) bool {
	p, set, err := ParseFingerprintPolicy(layer)
	if err != nil || !set {
		return false
	}
	switch key {
	case "case_scoped":
		return p.CaseScoped != nil
	case "signature_anchor":
		return p.SignatureAnchor != ""
	case "primary":
		return p.Primary != "" || p.MatchType != ""
	case "fallback":
		return p.Fallback != ""
	case "suggest":
		return p.Suggest != nil
	case "enabled", "enabled.async":
		return p.Enabled != nil || p.PluginTypes != nil
	case "enabled.windows":
		return p.Enabled != nil
	case "detectors":
		return p.Detectors != nil
	}
	return false
}

// fpSkipKey maps a wire knob to the ignored entry's Field spelling for
// the role-law skips (primary, or the legacy match_type).
func fpSkipKey(key string) []string {
	if key == "primary" {
		return []string{"primary", "match_type"}
	}
	return []string{key}
}

// fpCheckAttribution is the generic provenance law over one half, both
// directions:
//
//   - FORWARD: every source names an applied plane whose layer spells the
//     knob (boot and default excepted), and no INNER applied plane spells
//     it — a role-law skip named under ignored excepted;
//   - THE CONVERSE (fix round 1, P1-2): the INNERMOST applied layer that
//     spells the knob — and is not a role-law skip — IS the source. The
//     forward check waves a boot or default source through, so a read that
//     answered default for a knob a project layer spells passed it; the
//     converse fails on exactly that (a dropped attribution).
func fpCheckAttribution(t *testing.T, half fpHalf, eff *EffectiveFingerprintPolicy) {
	t.Helper()
	applied := map[string]PolicyLayer{}
	for _, l := range eff.Layers {
		applied[l.Plane] = l
	}
	skipped := map[string]bool{}
	for _, ig := range eff.Ignored {
		if ig.Field != "" {
			skipped[ig.Plane+"/"+ig.Field] = true
		}
	}
	isSkip := func(plane, key string) bool {
		for _, sk := range fpSkipKey(key) {
			if skipped[plane+"/"+sk] {
				return true
			}
		}
		return false
	}
	for _, key := range fpAllKeys {
		f := half.field(eff.Fields, key)
		if f.Source != PolicySourceBoot && f.Source != PolicySourceDefault {
			layer, ok := applied[f.Source]
			if !ok {
				t.Errorf("%s %s: source %s is not an applied plane (layers = %+v)", half.name, key, f.Source, eff.Layers)
				continue
			}
			if !fpSpells(layer.Layer, key) {
				t.Errorf("%s %s: source %s but its layer %s does not spell the knob", half.name, key, f.Source, layer.Layer)
			}
			for _, inner := range half.planes {
				if fpSourceIndex(inner) <= fpSourceIndex(f.Source) {
					continue
				}
				il, innerApplied := applied[inner]
				if innerApplied && fpSpells(il.Layer, key) && !isSkip(inner, key) {
					t.Errorf("%s %s: source %s but the inner plane %s spells it too (%s)", half.name, key, f.Source, inner, il.Layer)
				}
			}
		}
		// THE CONVERSE: innermost first, the first applied layer that
		// spells the knob and is not a skip must be the source.
		for i := len(half.planes) - 1; i >= 0; i-- {
			plane := half.planes[i]
			il, innerApplied := applied[plane]
			if !innerApplied || !fpSpells(il.Layer, key) || isSkip(plane, key) {
				continue
			}
			if f.Source != plane {
				t.Errorf("%s %s: source %s, but the innermost applied layer that spells the knob is %s (%s) — a dropped attribution",
					half.name, key, f.Source, plane, il.Layer)
			}
			break
		}
	}
	// the whole-list source is the innermost of the two halves
	whole, w, a := half.field(eff.Fields, "enabled"), half.field(eff.Fields, "enabled.windows"), half.field(eff.Fields, "enabled.async")
	inner := w.Source
	if fpSourceIndex(a.Source) > fpSourceIndex(w.Source) {
		inner = a.Source
	}
	if whole.Source != inner {
		t.Errorf("%s enabled.source = %s, want the innermost half's %s", half.name, whole.Source, inner)
	}
}

// fpCheckIgnored pins the read's ignored list against the entries the
// world SEEDED (design §3.3 items 3 and 4): every seeded entry appears,
// no unseeded one does, and each carries the resolver's reason.
func fpCheckIgnored(t *testing.T, c fpReadCfg, got []PolicyIgnoredPlane) {
	t.Helper()
	seen := map[string]int{}
	for _, ig := range got {
		if ig.Reason == "" {
			t.Errorf("ignored entry %s/%s carries no reason", ig.Plane, ig.Field)
		}
		seen[ig.Plane+"/"+ig.Field]++
	}
	for _, want := range c.ignored {
		if seen[want.Plane+"/"+want.Field] == 0 {
			t.Errorf("ignored = %+v, want the seeded entry %s/%s listed", got, want.Plane, want.Field)
		}
		seen[want.Plane+"/"+want.Field]--
	}
	for k, n := range seen {
		if n > 0 {
			t.Errorf("ignored lists %s, which the world did not seed (got %+v)", k, got)
		}
	}
}

func TestEffectiveFingerprintPolicy(t *testing.T) {
	ctx := context.Background()

	// (a) + (b): one env per matrix world — the values against fpCfgFor in
	// both modes, the attribution law over both halves.
	for _, c := range fpReadMatrix {
		c := c
		t.Run("matrix: "+c.name, func(t *testing.T) {
			e := newDPolicyEnv(t)
			c.seed(t, e, "pX")
			cfg := e.svc.fpCfgFor(ctx, e.d.Read, "pX")
			eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			fpAssertFields(t, "effective", fpEffectiveHalf, eff.Fields, cfg)
			fpCheckAttribution(t, fpEffectiveHalf, eff)
			fpCheckIgnored(t, c, eff.Ignored)
			// the INHERITED oracle: the same resolver on the same world with
			// the project's own policy row deleted
			if _, err := e.d.Write.ExecContext(ctx, `DELETE FROM project_settings WHERE project_id = ? AND key = ?`, "pX", ProjectFingerprintKey); err != nil {
				t.Fatal(err)
			}
			cfgInh := e.svc.fpCfgFor(ctx, e.d.Read, "pX")
			fpAssertFields(t, "inherited", fpInheritedHalf, eff.Fields, cfgInh)
			fpCheckAttribution(t, fpInheritedHalf, eff)
			// ITEM 7's ORACLE (design §10): every inheritedSource is the
			// attribution of the run with the project's row removed, field
			// for field — recomputed here over the REAL world without the
			// row (the pool, no seam), by the same law as source: for
			// enabled the innermost plane that answered either half
			planes, perr := e.svc.fpPolicyPlanes(ctx, e.d.Read, "pX")
			if perr != nil {
				t.Fatal(perr)
			}
			attr := e.svc.fpAttribute(planes)
			for _, key := range fpAllKeys {
				if want := fpSourceOf(attr.src, key); inheritedField(eff.Fields, key).Source != want {
					t.Errorf("inherited %s source = %s, want %s (the attribution of the run without the project row)", key, inheritedField(eff.Fields, key).Source, want)
				}
			}
			if want := fpInnermostSource(attr.src); eff.Fields.Enabled.InheritedSource != want {
				t.Errorf("inherited enabled source = %s, want the innermost half's %s", eff.Fields.Enabled.InheritedSource, want)
			}
		})
	}

	t.Run("the spec's provenance scenario, plane by plane", func(t *testing.T) {
		e := newDPolicyEnv(t)
		fpMatrix("the spec's provenance scenario").seed(t, e, "pX") // instance [top,bottom,case_top]; org legacy plugin_types [plugin:x]; space primary auto; project fallback bottom
		eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		f := eff.Fields
		want := map[string]string{
			"case_scoped": PolicySourceDefault, "signature_anchor": PolicySourceDefault,
			"primary": PolicySourceSpace, "fallback": PolicySourceProject,
			"suggest": PolicySourceDefault, "detectors": PolicySourceDefault,
		}
		for key, src := range want {
			if got := fpFieldOf(f, key).Source; got != src {
				t.Errorf("%s.source = %s, want %s", key, got, src)
			}
		}
		// the two halves stated apart — never one blended
		if f.Enabled.Windows.Source != PolicySourceInstance || f.Enabled.Async.Source != PolicySourceOrg {
			t.Errorf("enabled halves = windows %s / async %s, want instance / org", f.Enabled.Windows.Source, f.Enabled.Async.Source)
		}
		if f.Enabled.Source != PolicySourceOrg {
			t.Errorf("enabled.source = %s, want org (the innermost plane that answered either half)", f.Enabled.Source)
		}
		if !reflect.DeepEqual(f.Enabled.Effective, []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, "plugin:x"}) {
			t.Errorf("enabled.effective = %v, want the instance windows then the org's async names", f.Enabled.Effective)
		}
		// inherited: the fallback's empty derivation from default, the rest as effective
		if f.Fallback.Inherited != "" || f.Fallback.InheritedSource != PolicySourceDefault {
			t.Errorf("fallback inherited = %#v from %s, want \"\" from default (the derivation)", f.Fallback.Inherited, f.Fallback.InheritedSource)
		}
		for _, key := range []string{"primary", "suggest", "case_scoped", "signature_anchor"} {
			if !reflect.DeepEqual(fpFieldOf(f, key).Inherited, fpFieldOf(f, key).Effective) || fpFieldOf(f, key).InheritedSource != fpFieldOf(f, key).Source {
				t.Errorf("%s inherited = %#v from %s, want the effective %#v from %s (the project spells only fallback)", key,
					fpFieldOf(f, key).Inherited, fpFieldOf(f, key).InheritedSource, fpFieldOf(f, key).Effective, fpFieldOf(f, key).Source)
			}
		}
		if !reflect.DeepEqual(f.Enabled.Inherited, f.Enabled.Effective) {
			t.Errorf("enabled inherited = %v, want %v", f.Enabled.Inherited, f.Enabled.Effective)
		}
		// the chain, outermost first, with each layer's spelling
		var planes []string
		for _, l := range eff.Layers {
			planes = append(planes, l.Plane+":"+l.Dialect)
		}
		if got := strings.Join(planes, ","); got != "instance:detection,org:legacy,space:detection,project:detection" {
			t.Errorf("layers = %s", got)
		}
		if len(eff.Ignored) != 0 {
			t.Errorf("ignored = %+v, want none", eff.Ignored)
		}
		if eff.Stored == nil || eff.Stored.Dialect != PolicyDialectDetection || string(eff.Stored.Layer) != `{"fallback":"bottom"}` {
			t.Errorf("stored = %+v, want the project's detection layer", eff.Stored)
		}
		if eff.Rewrite != nil {
			t.Errorf("rewrite = %+v, want nil for a detection layer", eff.Rewrite)
		}
	})

	t.Run("honesty: the corrupt plane is ignored and said, never rendered as not set", func(t *testing.T) {
		e := newDPolicyEnv(t)
		fpMatrix("a corrupt org row (mixed dialects)").seed(t, e, "pX") // global primary bottom; org mixed dialects; project fallback top
		eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatalf("a corrupt plane never fails the read: %v", err)
		}
		if eff.Fields.Primary.Effective != FPTypeBottom || eff.Fields.Primary.Source != PolicySourceInstance {
			t.Errorf("primary = %v from %s, want bottom from instance (the corrupt org row skipped)", eff.Fields.Primary.Effective, eff.Fields.Primary.Source)
		}
		if len(eff.Ignored) != 1 || eff.Ignored[0].Plane != PolicySourceOrg || eff.Ignored[0].Field != "" || !strings.Contains(eff.Ignored[0].Reason, "mixed dialects") {
			t.Errorf("ignored = %+v, want the org row with the parse's reason", eff.Ignored)
		}
		for _, l := range eff.Layers {
			if l.Plane == PolicySourceOrg {
				t.Errorf("layers lists the corrupt org plane: %+v", l)
			}
		}
		for _, key := range fpAllKeys {
			if fpFieldOf(eff.Fields, key).Source == PolicySourceOrg {
				t.Errorf("%s is answered from the corrupt org row", key)
			}
		}
	})

	t.Run("the role-law skip is a corrupt field, named under ignored", func(t *testing.T) {
		e := newDPolicyEnv(t)
		fpMatrix("a role-law skip on the space plane (a suggest-role primary)").seed(t, e, "pX") // global primary case_top; space primary js:g.beta (suggest-role in the fake registry); project fallback bottom
		eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatal(err)
		}
		if eff.Fields.Primary.Effective != FPTypeCaseTop || eff.Fields.Primary.Source != PolicySourceInstance {
			t.Errorf("primary = %v from %s, want case_top from instance (the space's suggest-role primary skipped)", eff.Fields.Primary.Effective, eff.Fields.Primary.Source)
		}
		found := false
		for _, ig := range eff.Ignored {
			if ig.Plane == PolicySourceSpace && ig.Field == "primary" && strings.Contains(ig.Reason, "suggest-role") {
				found = true
			}
		}
		if !found {
			t.Errorf("ignored = %+v, want the space plane's primary field named", eff.Ignored)
		}
		// the space layer stays applied for the knobs it does answer
		applied := false
		for _, l := range eff.Layers {
			if l.Plane == PolicySourceSpace {
				applied = true
			}
		}
		if !applied {
			t.Errorf("layers = %+v, want the space plane applied (only its primary is corrupt)", eff.Layers)
		}
	})

	t.Run("the wire shape: stored dialects, absent when no row, arrays never null, no null value", func(t *testing.T) {
		render := func(eff *EffectiveFingerprintPolicy) (map[string]any, string) {
			t.Helper()
			raw, err := json.Marshal(eff)
			if err != nil {
				t.Fatal(err)
			}
			// the computed fields never render a null (the raw stored layer is verbatim)
			fieldsRaw, _ := json.Marshal(eff.Fields)
			if strings.Contains(string(fieldsRaw), ":null") {
				t.Errorf("the computed fields carry a null: %s", fieldsRaw)
			}
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			return m, string(raw)
		}
		keys := func(m map[string]any) []string {
			out := make([]string, 0, len(m))
			for k := range m {
				out = append(out, k)
			}
			return out
		}

		e := newDPolicyEnv(t)
		fpMatrix("nothing stored").seed(t, e, "pX")
		eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatal(err)
		}
		m, _ := render(eff)
		if _, has := m["stored"]; has {
			t.Errorf("stored must be absent when the project stores no layer: %v", m["stored"])
		}
		if m["rewrite"] != nil || m["plane"] != PolicySourceProject {
			t.Errorf("rewrite = %v, plane = %v; want null and project", m["rewrite"], m["plane"])
		}
		if l, _ := m["layers"].([]any); l == nil || len(l) != 0 {
			t.Errorf("layers = %v, want []", m["layers"])
		}
		if ig, _ := m["ignored"].([]any); ig == nil || len(ig) != 0 {
			t.Errorf("ignored = %v, want []", m["ignored"])
		}
		fields, _ := m["fields"].(map[string]any)
		if n := len(keys(fields)); n != 7 {
			t.Errorf("fields carries %d knobs: %v", n, keys(fields))
		}
		for _, key := range fpKnobNames {
			f, _ := fields[key].(map[string]any)
			for _, want := range []string{"effective", "source", "inherited", "inheritedSource"} {
				if _, ok := f[want]; !ok {
					t.Errorf("fields.%s misses %s: %v", key, want, f)
				}
			}
			if f["source"] != PolicySourceDefault || f["inheritedSource"] != PolicySourceDefault {
				t.Errorf("fields.%s sources = %v/%v, want default/default", key, f["source"], f["inheritedSource"])
			}
		}
		en, _ := fields["enabled"].(map[string]any)
		for _, half := range []string{"windows", "async"} {
			if h, _ := en[half].(map[string]any); h == nil || h["source"] != PolicySourceDefault {
				t.Errorf("enabled.%s = %v, want a provenance from default", half, en[half])
			}
		}
		if !reflect.DeepEqual(eff.Fields.Suggest.Effective, []string{FPTypeMessage}) || !reflect.DeepEqual(eff.Fields.Detectors.Effective, map[string]json.RawMessage{}) ||
			!reflect.DeepEqual(eff.Fields.Enabled.Async.Effective, []string{}) || eff.Fields.SignatureAnchor.Effective != FPTypeTop || eff.Fields.CaseScoped.Effective != false {
			t.Errorf("the defaults: %+v", eff.Fields)
		}
		// an unknown project resolves like the resolver does (the handler 404s first)
		if unk, err := e.svc.EffectiveFingerprintPolicy(ctx, "ghost"); err != nil || unk.Stored != nil || unk.Fields.Primary.Source != PolicySourceDefault {
			t.Errorf("an unknown project: %v %+v", err, unk)
		}

		// the dialects: detection, legacy, invalid (with the parse's text), and the empty layer
		for _, tc := range []struct {
			raw, dialect, errText string
			inLayers              bool
		}{
			{`{"primary":"bottom"}`, PolicyDialectDetection, "", true},
			{`{"match_type":"bottom","plugin_types":["plugin:one"]}`, PolicyDialectLegacy, "", true},
			{`{"primary":"top","match_type":"bottom"}`, PolicyDialectInvalid, "mixed dialects", false},
			{`{"nope":1}`, PolicyDialectInvalid, "unknown fields", false},
			{`{}`, PolicyDialectDetection, "", false},
			{`{"suggest":null}`, PolicyDialectDetection, "", false},
		} {
			fpPutProject(t, e, "pX", tc.raw, true)
			eff, err = e.svc.EffectiveFingerprintPolicy(ctx, "pX")
			if err != nil {
				t.Fatalf("%s: %v", tc.raw, err)
			}
			if eff.Stored == nil || eff.Stored.Dialect != tc.dialect || string(eff.Stored.Layer) != tc.raw {
				t.Errorf("%s: stored = %+v, want dialect %s and the raw layer", tc.raw, eff.Stored, tc.dialect)
			}
			if tc.errText != "" && (eff.Stored.Error == "" || !strings.Contains(eff.Stored.Error, tc.errText)) {
				t.Errorf("%s: stored.error = %q, want the parse's text naming %q", tc.raw, eff.Stored.Error, tc.errText)
			}
			if tc.errText == "" && eff.Stored.Error != "" {
				t.Errorf("%s: stored.error = %q, want none", tc.raw, eff.Stored.Error)
			}
			inLayers := false
			for _, l := range eff.Layers {
				if l.Plane == PolicySourceProject {
					inLayers = true
				}
			}
			if inLayers != tc.inLayers {
				t.Errorf("%s: the project plane in layers = %v, want %v", tc.raw, inLayers, tc.inLayers)
			}
			m, _ = render(eff)
			if s, _ := m["stored"].(map[string]any); s == nil {
				t.Errorf("%s: stored absent on the wire", tc.raw)
			}
			// an invalid project row is ALSO a plane the resolver ignored
			ignored := false
			for _, ig := range eff.Ignored {
				if ig.Plane == PolicySourceProject && ig.Field == "" {
					ignored = true
				}
			}
			if ignored != (tc.dialect == PolicyDialectInvalid) {
				t.Errorf("%s: the project plane ignored = %v, want %v", tc.raw, ignored, tc.dialect == PolicyDialectInvalid)
			}
		}
	})

	t.Run("the boot plane answers what the loader spelled; the boot mapping moves it to the instance row", func(t *testing.T) {
		e := newDPolicyEnv(t)
		fpMatrix("nothing stored").seed(t, e, "pX")
		// the triage.yaml knobs: explicit case_scoped + anchor, a spelled fingerprint.active
		e.svc.cfg.Fingerprint.CaseScoped = true
		e.svc.cfg.FingerprintCaseScopedExplicit = true
		e.svc.cfg.Fingerprint.SignatureAnchor = AnchorBottom
		e.svc.cfg.FingerprintAnchorExplicit = true
		e.svc.cfg.Fingerprint.ActiveTypes = []string{FPTypeTop, FPTypeCaseTop}
		e.svc.cfg.Fingerprint.PluginTypes = []string{"plugin:boot"}
		eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatal(err)
		}
		cfg := e.svc.fpCfgFor(ctx, e.d.Read, "pX")
		fpAssertFields(t, "effective", fpEffectiveHalf, eff.Fields, cfg)
		for key, want := range map[string]PolicyField{
			"case_scoped":      {Effective: true, Source: PolicySourceBoot, Inherited: true, InheritedSource: PolicySourceBoot},
			"signature_anchor": {Effective: AnchorBottom, Source: PolicySourceBoot, Inherited: AnchorBottom, InheritedSource: PolicySourceBoot},
		} {
			if got := fpFieldOf(eff.Fields, key); !reflect.DeepEqual(got, want) {
				t.Errorf("%s = %+v, want %+v (the loader's explicit knobs are the boot plane)", key, got, want)
			}
		}
		if w, a := eff.Fields.Enabled.Windows, eff.Fields.Enabled.Async; w.Source != PolicySourceBoot || a.Source != PolicySourceBoot ||
			!reflect.DeepEqual(w.Effective, []string{FPTypeTop, FPTypeCaseTop}) || !reflect.DeepEqual(a.Effective, []string{"plugin:boot"}) {
			t.Errorf("enabled halves = %+v / %+v, want boot/boot with the spelled active set", w, a)
		}
		// THE BOOT ENTRY (design §10 item 8): the deployment's config is the
		// chain's outermost layer, spelling exactly what it spells — the
		// explicit formula knobs (the mapping's own spelling) and the active
		// set as one list, the config's own order
		if len(eff.Layers) != 1 || eff.Layers[0].Plane != PolicySourceBoot || eff.Layers[0].Dialect != PolicyDialectLegacy ||
			string(eff.Layers[0].Layer) != `{"case_scoped":true,"enabled":["top","case_top","plugin:boot"],"signature_anchor":"bottom"}` {
			t.Errorf("layers = %+v, want the boot entry alone spelling the config's knobs", eff.Layers)
		}
		if eff.Fields.Enabled.Source != PolicySourceBoot {
			t.Errorf("enabled.source = %s, want boot (both halves)", eff.Fields.Enabled.Source)
		}
		// the boot mapping: the explicit knobs land on the instance row once —
		// from then on THAT plane answers (an admin edits the row)
		if err := e.svc.SeedGlobalFingerprintFromConfig(ctx); err != nil {
			t.Fatal(err)
		}
		eff, err = e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatal(err)
		}
		if eff.Fields.CaseScoped.Source != PolicySourceInstance || eff.Fields.SignatureAnchor.Source != PolicySourceInstance || eff.Fields.CaseScoped.Effective != true {
			t.Errorf("after the boot mapping: case_scoped %+v anchor %+v, want both from instance", eff.Fields.CaseScoped, eff.Fields.SignatureAnchor)
		}
		// the spelled active set is NOT part of the mapping: boot keeps answering it
		if eff.Fields.Enabled.Source != PolicySourceBoot {
			t.Errorf("enabled.source after the mapping = %s, want boot", eff.Fields.Enabled.Source)
		}
		// after the mapping the instance row joins the chain INSIDE the boot
		// entry: the config still spells its knobs (the row was seeded from
		// them), so the boot entry stays — outermost first
		if len(eff.Layers) != 2 || eff.Layers[0].Plane != PolicySourceBoot || eff.Layers[1].Plane != PolicySourceInstance {
			t.Fatalf("layers after the mapping = %+v, want [boot, instance]", eff.Layers)
		}
		// the mapped row is the mapping's canonical re-marshal (its unset
		// lists ride as nulls — lawful on the instance plane): the two knobs
		mapped, _, perr := ParseFingerprintPolicy(eff.Layers[1].Layer)
		if perr != nil || mapped.CaseScoped == nil || !*mapped.CaseScoped || mapped.SignatureAnchor != AnchorBottom {
			t.Errorf("the instance entry after the mapping = %s, want the mapped case_scoped + signature_anchor", eff.Layers[1].Layer)
		}
		// an inner plane still wins over both (the formula knobs are the legacy
		// spelling; enabled the detection one — one statement, one spelling)
		e.setOrgPolicy(t, `{"case_scoped":false,"signature_anchor":"top"}`)
		eff, err = e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatal(err)
		}
		if eff.Fields.CaseScoped.Source != PolicySourceOrg || eff.Fields.CaseScoped.Effective != false || eff.Fields.CaseScoped.Inherited != false ||
			eff.Fields.SignatureAnchor.Source != PolicySourceOrg || eff.Fields.Enabled.Source != PolicySourceBoot {
			t.Errorf("org over boot: case_scoped %+v anchor %+v enabled %+v, want the knobs from org and enabled still from boot", eff.Fields.CaseScoped, eff.Fields.SignatureAnchor, eff.Fields.Enabled)
		}
		e.setOrgPolicy(t, `{"enabled":["bottom"]}`)
		eff, err = e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatal(err)
		}
		if eff.Fields.Enabled.Source != PolicySourceOrg || !reflect.DeepEqual(eff.Fields.Enabled.Windows.Effective, []string{FPTypeBottom}) ||
			!reflect.DeepEqual(eff.Fields.Enabled.Async.Effective, []string{}) || eff.Fields.CaseScoped.Source != PolicySourceInstance {
			t.Errorf("org's enabled over boot's: enabled %+v case_scoped.source %s, want enabled from org ([bottom], no async) and the knob back to instance", eff.Fields.Enabled, eff.Fields.CaseScoped.Source)
		}
	})

	t.Run("one snapshot: a writer moves the project between the two runs, effective and inherited still agree", func(t *testing.T) {
		e := newDPolicyEnv(t)
		// THE JOURNAL MODE the read's SQLite consistency rests on (design §3.3
		// item 7): modernc issues a plain deferred begin and never reads the
		// isolation level, so the two runs see one database only through the
		// WAL read snapshot a read transaction holds from its first read.
		var mode string
		if err := e.d.Read.QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&mode); err != nil || !strings.EqualFold(mode, "wal") {
			t.Fatalf("journal_mode = %q (%v): without the WAL the read's two runs hold no snapshot", mode, err)
		}
		// two spaces with two policies; the project sits in the env's space
		e.setSpacePolicy(t, `{"primary":"top"}`)
		const other = "spc_snapshot_other"
		now := time.Now().UnixMilli()
		for _, stmt := range []struct {
			q  string
			as []any
		}{
			{`INSERT INTO spaces (id, org_id, name, created_at) VALUES (?, ?, 'other', ?)`, []any{other, e.org, now}},
			{`INSERT INTO space_settings (space_id, org_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, ?, 'test')`,
				[]any{other, e.org, ProjectFingerprintKey, `{"primary":"bottom"}`, now}},
		} {
			if _, err := e.d.Write.ExecContext(ctx, stmt.q, stmt.as...); err != nil {
				t.Fatalf("seed %q: %v", stmt.q, err)
			}
		}
		fpPutProject(t, e, "pX", "", true) // no project layer: both halves walk the SAME planes
		moved := false
		eff, err := e.svc.fpReadEffective(ctx, "pX", &fpReadSeam{between: func(context.Context) {
			moved = true
			if _, err := e.d.Write.ExecContext(context.Background(), `UPDATE projects SET space_id = ? WHERE id = ?`, other, "pX"); err != nil {
				t.Errorf("the between-runs writer (WAL: the reader's snapshot never blocks it): %v", err)
			}
		}})
		if err != nil {
			t.Fatal(err)
		}
		if !moved {
			t.Fatal("the between-runs hook never ran — the pin proves nothing")
		}
		// both answers from ONE snapshot: the space the project was in when
		// the read began answers the effective AND the inherited half, and
		// the attribution pass (the third read) saw the same snapshot
		if p := eff.Fields.Primary; p.Effective != FPTypeTop || p.Source != PolicySourceSpace || p.Inherited != FPTypeTop || p.InheritedSource != PolicySourceSpace {
			t.Errorf("primary = %+v, want top from space in BOTH halves (one snapshot across the two runs)", p)
		}
		spaceSeen := ""
		for _, l := range eff.Layers {
			if l.Plane == PolicySourceSpace {
				spaceSeen = string(l.Layer)
			}
		}
		if spaceSeen != `{"primary":"top"}` {
			t.Errorf("the attribution pass saw the space layer %s, want the read's own snapshot ({\"primary\":\"top\"})", spaceSeen)
		}
		// the writer landed: a fresh read answers the other space
		after, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil || after.Fields.Primary.Effective != FPTypeBottom || after.Fields.Primary.Source != PolicySourceSpace {
			t.Errorf("a fresh read after the move: primary = %+v (%v), want bottom from the other space", after.Fields.Primary, err)
		}
		// THE CONTROL — the same mutation around two POOL reads (no
		// transaction) splits the answer: the pin has teeth
		first := e.svc.fpCfgFor(ctx, e.d.Read, "pX")
		if _, err := e.d.Write.ExecContext(ctx, `UPDATE projects SET space_id = ? WHERE id = ?`, e.space, "pX"); err != nil {
			t.Fatal(err)
		}
		second := e.svc.fpCfgFor(ctx, e.d.Read, "pX")
		if first.MatchType != FPTypeBottom || second.MatchType != FPTypeTop {
			t.Errorf("control: two pool reads around the move = %q then %q, want bottom then top (the move IS visible without the transaction)", first.MatchType, second.MatchType)
		}
	})

	t.Run("only the policy key's rows: the read's whole SQL footprint", func(t *testing.T) {
		e := newDPolicyEnv(t)
		fpMatrix("every plane, both spellings, lists replace").seed(t, e, "pX")
		rec := &fpRecordingQuerier{}
		if _, err := e.svc.fpReadEffective(ctx, "pX", &fpReadSeam{wrap: func(q fpQuerier) fpQuerier {
			rec.q = q
			return rec
		}}); err != nil {
			t.Fatal(err)
		}
		if rec.q == nil || len(rec.calls) == 0 {
			t.Fatal("the recording querier saw no statement — the read bypasses its querier")
		}
		// every statement is the scope read, the seam's probe, or a policy
		// row of one of the four planes — the instance row by its NAME, a
		// tenant plane by its KEY argument — never another settings key
		const scopeRead = `SELECT org_id, space_id FROM projects WHERE id = ?`
		var scope, policy, probe, other int
		for _, c := range rec.calls {
			switch strings.Join(strings.Fields(c.query), " ") {
			case scopeRead:
				scope++
				continue
			case fpProjectPolicyProbe:
				probe++
			default:
				if !fpArgIs(c.args, GlobalFingerprintSetting) && !fpArgIs(c.args, ProjectFingerprintKey) {
					t.Errorf("a settings read under another key (design §3.3 item 10): %s %v", c.query, c.args)
					other++
					continue
				}
			}
			if !fpFromTable(c.query, "settings") && !fpFromTable(c.query, "org_settings") && !fpFromTable(c.query, "space_settings") && !fpFromTable(c.query, "project_settings") {
				t.Errorf("an unexpected statement in the read: %s %v", c.query, c.args)
				other++
				continue
			}
			policy++
		}
		// three passes (effective, inherited, attribution): the scope read
		// each time; the four planes' rows each time — the inherited pass's
		// project read is the probe
		if scope != 3 || policy != 12 || probe != 1 || other != 0 {
			t.Errorf("footprint: scope %d, policy rows %d (probe %d), other %d — want 3, 12 (1), 0 over %d statements", scope, policy, probe, other, len(rec.calls))
		}
	})

	t.Run("the boot entry appears if and only if the deployment's config spells a policy knob", func(t *testing.T) {
		e := newDPolicyEnv(t)
		fpMatrix("nothing stored").seed(t, e, "pX")
		cfg := &e.svc.cfg
		restore := func() {
			cfg.Fingerprint = FingerprintConfig{}
			cfg.FingerprintCaseScopedExplicit, cfg.FingerprintAnchorExplicit = false, false
		}
		t.Cleanup(restore)
		layers := func() string {
			t.Helper()
			eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
			if err != nil {
				t.Fatal(err)
			}
			var out []string
			for _, l := range eff.Layers {
				out = append(out, l.Plane+":"+l.Dialect+":"+string(l.Layer))
			}
			return strings.Join(out, ",")
		}
		// no knob spelled: the built-in default is the base — no entry, and no field answers from boot
		if got := layers(); got != "" {
			t.Errorf("layers with no triage.yaml knob = %s, want none", got)
		}
		for _, tc := range []struct {
			name string
			set  func()
			want string
		}{
			{name: "an explicit case_scoped alone", set: func() { cfg.Fingerprint.CaseScoped, cfg.FingerprintCaseScopedExplicit = true, true },
				want: `boot:legacy:{"case_scoped":true}`},
			{name: "an explicit signature_anchor alone", set: func() { cfg.Fingerprint.SignatureAnchor, cfg.FingerprintAnchorExplicit = AnchorAuto, true },
				want: `boot:legacy:{"signature_anchor":"auto"}`},
			{name: "a window list alone: the one detection list", set: func() { cfg.Fingerprint.ActiveTypes = []string{FPTypeBottom, FPTypeTop} },
				want: `boot:detection:{"enabled":["bottom","top"]}`}, // the config's own order — the raw contribution
			{name: "a window list with async names: one list", set: func() {
				cfg.Fingerprint.ActiveTypes, cfg.Fingerprint.PluginTypes = []string{FPTypeTop}, []string{"plugin:a"}
			},
				want: `boot:detection:{"enabled":["top","plugin:a"]}`},
			{name: "async names alone: the older spelling that moves the async half alone", set: func() { cfg.Fingerprint.PluginTypes = []string{"plugin:a"} },
				want: `boot:legacy:{"plugin_types":["plugin:a"]}`},
			// (the loader never produces an empty non-nil window list: a
			// blank triage.fingerprint.active leaves the config unset)
		} {
			restore()
			tc.set()
			if got := layers(); got != tc.want {
				t.Errorf("%s: layers = %s, want %s", tc.name, got, tc.want)
			}
			eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
			if err != nil {
				t.Fatal(err)
			}
			// a field answers from boot ONLY when the entry spells it
			boot := ""
			for _, l := range eff.Layers {
				if l.Plane == PolicySourceBoot {
					boot = string(l.Layer)
				}
			}
			for _, key := range fpAllKeys {
				f := fpFieldOf(eff.Fields, key)
				if f.Source == PolicySourceBoot && !fpSpells([]byte(boot), key) {
					t.Errorf("%s: %s answers from boot but the boot entry %s does not spell it", tc.name, key, boot)
				}
				if f.Source != PolicySourceBoot && f.Source != PolicySourceDefault {
					t.Errorf("%s: %s answers from %s with no stored plane — want boot or default", tc.name, key, f.Source)
				}
			}
		}
		// an async-only config leaves the windows to the default, as the resolver's base does
		restore()
		cfg.Fingerprint.PluginTypes = []string{"plugin:a"}
		eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatal(err)
		}
		if w, a := eff.Fields.Enabled.Windows, eff.Fields.Enabled.Async; w.Source != PolicySourceDefault ||
			!reflect.DeepEqual(w.Effective, []string{FPTypeTop, FPTypeBottom}) || a.Source != PolicySourceBoot || !reflect.DeepEqual(a.Effective, []string{"plugin:a"}) {
			t.Errorf("an async-only config: enabled halves = %+v / %+v, want the default windows and boot's async names", w, a)
		}
	})

	t.Run("the vocabulary is the registry's, the limits are the save path's", func(t *testing.T) {
		e := newDPolicyEnv(t)
		eff, err := e.svc.EffectiveFingerprintPolicy(ctx, "pX")
		if err != nil {
			t.Fatal(err)
		}
		v := eff.Vocabulary
		if len(v.Types) != 6 {
			t.Fatalf("vocabulary.types = %+v, want the six registered types", v.Types)
		}
		var strict *DetectorType
		for i := range v.Types {
			if v.Types[i].Name == FPTypeAssertionStrict {
				strict = &v.Types[i]
			}
		}
		if strict == nil || strict.Warning != AssertionStrictWarning {
			t.Errorf("assertion_strict = %+v, want the registry's pinned warning verbatim", strict)
		}
		if AssertionStrictWarning != "Line numbers and literal values split groups: identical messages at different lines or with different values are different defects under assertion_strict." {
			t.Errorf("the pinned warning changed: %q", AssertionStrictWarning)
		}
		if strict == nil || strict.Role != RolePrimary || strict.Confidence != ConfidenceHigh || strict.Strictness != StrictnessAssertion || !reflect.DeepEqual(strict.Refines, []string{FPTypeTop}) {
			t.Errorf("assertion_strict metadata = %+v", strict)
		}
		byName := map[string]DetectorType{}
		for _, ty := range v.Types {
			byName[ty.Name] = ty
		}
		for name, want := range map[string]DetectorType{
			FPTypeTop:     {Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessWindow},
			FPTypeBottom:  {Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessWindow},
			FPTypeCaseTop: {Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessCase, Refines: []string{FPTypeTop}},
			FPTypeMessage: {Role: RoleSuggest, Confidence: ConfidenceMedium, Strictness: StrictnessMessage},
		} {
			if got := byName[name]; got.Role != want.Role || got.Confidence != want.Confidence || got.Strictness != want.Strictness || !reflect.DeepEqual(got.Refines, want.Refines) || got.Warning != "" {
				t.Errorf("%s = %+v, want %+v", name, got, want)
			}
		}
		if !reflect.DeepEqual(v.Fallbacks, []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom}) {
			t.Errorf("fallbacks = %v", v.Fallbacks)
		}
		if v.JSFamily != (PolicyJSFamily{Role: "primary", Confidence: "high"}) {
			t.Errorf("jsFamily = %+v, want the adapter's declared primary/high", v.JSFamily)
		}
		// the limits: the 16-entry bound pinned against the validator, the cap, the KV cap
		if eff.Limits != (PolicyLimits{EnabledMax: 16, AsyncMax: e.svc.cfg.DetectorMaxTypes, ValueBytesMax: 4096}) {
			t.Errorf("limits = %+v", eff.Limits)
		}
		sixteen := make([]string, 0, 16)
		for i := 0; i < 14; i++ {
			sixteen = append(sixteen, "plugin:p"+string(rune('a'+i)))
		}
		sixteen = append(sixteen, FPTypeTop, FPTypeBottom)
		if len(sixteen) != FingerprintPolicyEnabledMax || ValidateFingerprintPolicy(FingerprintPolicy{Enabled: sixteen}) != nil {
			t.Errorf("%d entries must pass the validator at the mirrored bound %d", len(sixteen), FingerprintPolicyEnabledMax)
		}
		if ValidateFingerprintPolicy(FingerprintPolicy{Enabled: append(append([]string{}, sixteen...), FPTypeCaseTop)}) == nil {
			t.Errorf("%d entries must refuse one over the mirrored bound", FingerprintPolicyEnabledMax+1)
		}
	})
}

// --- fix round 1: the read's own pins ------------------------------------------------

// fpRecordedCall is one statement the recording querier saw.
type fpRecordedCall struct {
	query string
	args  []any
}

// fpRecordingQuerier makes the read's querier seam visible (design §3.3
// item 10): every statement the read issues, with its arguments.
type fpRecordingQuerier struct {
	q     fpQuerier
	calls []fpRecordedCall
}

func (r *fpRecordingQuerier) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	r.calls = append(r.calls, fpRecordedCall{query: query, args: args})
	return r.q.QueryRowContext(ctx, query, args...)
}

// fpArgIs reports whether key is among a statement's arguments.
func fpArgIs(args []any, key string) bool {
	for _, a := range args {
		if s, ok := a.(string); ok && s == key {
			return true
		}
	}
	return false
}

// TestFPProjectLayerRemovedSeam — THE SEAM MATCHES THE KEY ARGUMENT
// (design §3.3 item 9; fix round 1 P2-5): fpProjectLayerRemoved blanks the
// resolver's project policy read and NOTHING else. The substring matcher
// it replaces blanked every statement containing "FROM project_settings"
// — a second project_settings read inside fpCfgFor, under another key or
// under a literal, would have read as "not set" silently. Each arm is
// pinned against real rows through the read pool.
func TestFPProjectLayerRemovedSeam(t *testing.T) {
	ctx := context.Background()
	e := newDPolicyEnv(t)
	fpPutProject(t, e, "pX", `{"fallback":"bottom"}`, true)
	e.setSpacePolicy(t, `{"primary":"top"}`)
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES (?, 'resolution_policy', '{"mode":"x"}', 1, 'test')`, "pX"); err != nil {
		t.Fatalf("seed a second project_settings key: %v", err)
	}
	const policyRead = `SELECT value FROM project_settings WHERE project_id = ? AND key = ?`
	seam := fpProjectLayerRemoved{q: e.d.Read}
	read := func(query string, args ...any) (string, error) {
		var raw []byte
		err := seam.QueryRowContext(ctx, query, args...).Scan(&raw)
		return string(raw), err
	}

	// THE RESOLVER'S OWN STATEMENT under the policy key: blanked (the row reads as absent)
	if raw, err := read(policyRead, "pX", ProjectFingerprintKey); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("the project policy read through the seam = %q %v, want sql.ErrNoRows", raw, err)
	}
	// the matcher's unit: the statement names project_settings AND carries the key
	if !fpIsProjectPolicyRead(policyRead, []any{"pX", ProjectFingerprintKey}) {
		t.Errorf("fpIsProjectPolicyRead must match the resolver's statement under the policy key")
	}
	// THE SAME STATEMENT UNDER ANOTHER KEY: passes through (the row IS there)
	if raw, err := read(policyRead, "pX", "resolution_policy"); err != nil || raw != `{"mode":"x"}` {
		t.Errorf("a second project_settings read under another key must pass through the seam: %q %v", raw, err)
	}
	// the key INSIDE THE TEXT, not among the arguments: passes through — the seam decides on data
	if raw, err := read(`SELECT value FROM project_settings WHERE project_id = ? AND key = 'fingerprint_policy'`, "pX"); err != nil || raw != `{"fallback":"bottom"}` {
		t.Errorf("a literal-keyed project_settings read must pass through the seam (the key is text, not an argument): %q %v", raw, err)
	}
	// ANOTHER TABLE's read carrying the key: passes through
	if raw, err := read(`SELECT value FROM space_settings WHERE space_id = ? AND key = ?`, e.space, ProjectFingerprintKey); err != nil || raw != `{"primary":"top"}` {
		t.Errorf("another table's read carrying the key must pass through the seam: %q %v", raw, err)
	}
	// the scope read: passes through
	var org, space string
	if err := seam.QueryRowContext(ctx, `SELECT org_id, space_id FROM projects WHERE id = ?`, "pX").Scan(&org, &space); err != nil || org != e.org || space != e.space {
		t.Errorf("the scope read must pass through the seam: %q %q %v", org, space, err)
	}
	// the rebound spelling ($n placeholders) matches by words and arguments
	if raw, err := read(`SELECT value FROM project_settings WHERE project_id = $1 AND key = $2`, "pX", ProjectFingerprintKey); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("the rebound statement under the policy key = %q %v, want sql.ErrNoRows", raw, err)
	}
	// all-keys and by-name shapes are NOT the policy read (no key argument): the oracle catches them
	for _, c := range []struct {
		query string
		args  []any
	}{
		{`SELECT key, value FROM project_settings WHERE project_id = ?`, []any{"pX"}},
		{fpProjectPolicyProbe, nil},
		{`SELECT value FROM org_settings WHERE org_id = ? AND key = ?`, []any{e.org, "ui.theme"}},
		{`SELECT value FROM project_settings_bak WHERE project_id = ? AND key = ?`, []any{"pX", ProjectFingerprintKey}},
	} {
		if fpIsProjectPolicyRead(c.query, c.args) {
			t.Errorf("fpIsProjectPolicyRead(%q, %v) = true, want false", c.query, c.args)
		}
	}
	// the probe itself answers no row on the real pool
	if raw, err := read(fpProjectPolicyProbe); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("the probe = %q %v, want sql.ErrNoRows", raw, err)
	}
}

// --- task 4: the rewrite recipe -------------------------------------------------------

// TestLegacyRewriteRecipe — for every legacy fixture the recipe passes
// both validators; applied as the project layer it resolves to the same
// matching type and the same async names as before and its active sync
// types are a superset of today's; a layer with only formula knobs offers
// no recipe; a recipe the save path refuses is blocked with the server's
// reason.
func TestLegacyRewriteRecipe(t *testing.T) {
	ctx := context.Background()

	// one env, one project per fixture: the plane rows are reset per fixture
	e := newDPolicyEnv(t)
	n := 0
	recipeOf := func(t *testing.T, org, space, legacy string) (string, *EffectiveFingerprintPolicy, FingerprintConfig, []string) {
		t.Helper()
		n++
		project := fmt.Sprintf("pr%d", n)
		fpClearPlanes(t, e)
		if org != "" {
			e.setOrgPolicy(t, org)
		}
		if space != "" {
			e.setSpacePolicy(t, space)
		}
		fpPutProject(t, e, project, legacy, true)
		before := e.svc.fpCfgFor(ctx, e.d.Read, project)
		today := e.svc.activeSyncTypes(before)
		eff, err := e.svc.EffectiveFingerprintPolicy(ctx, project)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		return project, eff, before, today
	}
	rawLayer := func(r *PolicyRewrite) json.RawMessage {
		raw, _ := json.Marshal(r.Layer)
		return raw
	}

	t.Run("offered: every legacy fixture passes both validators and preserves today's behavior — the minimal rewrite", func(t *testing.T) {
		for _, tc := range []struct {
			name, org, space, legacy string
			wantPrimary              string
			wantEnabled              []string // nil = OMITTED: the project keeps inheriting its active types
			wantDrops                int
			wantPin                  *PolicyRewritePin // set iff the list is spelled (the pin is named)
			// added lists the ONLY windows a recipe may make seed beyond
			// today's: the derivation's own under the inherited case_scoped
			// once the legacy knob is dropped (empty = today's facts exactly)
			added []string
		}{
			{name: "a non-empty plugin_types spells the list: the resolved windows and the project's async names, pinned",
				org:         `{"enabled":["top","bottom","case_top"],"primary":"case_top"}`,
				legacy:      `{"match_type":"bottom","plugin_types":["plugin:one"],"case_scoped":true,"signature_anchor":"auto"}`,
				wantPrimary: FPTypeBottom, wantEnabled: []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, "plugin:one"}, wantDrops: 2,
				wantPin: &PolicyRewritePin{Field: "enabled", Before: []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop},
					After: []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, "plugin:one"}, BeforeSource: PolicySourceOrg}},
			{name: "auto with two async names and no outer plane",
				legacy:      `{"match_type":"auto","plugin_types":["plugin:a","plugin:b"]}`,
				wantPrimary: FPTypeAuto, wantEnabled: []string{FPTypeTop, FPTypeBottom, "plugin:a", "plugin:b"}, wantDrops: 0,
				wantPin: &PolicyRewritePin{Field: "enabled", Before: []string{FPTypeTop, FPTypeBottom},
					After: []string{FPTypeTop, FPTypeBottom, "plugin:a", "plugin:b"}, BeforeSource: PolicySourceDefault}},
			{name: "a match_type alone keeps the inherited active types: no list",
				org: `{"enabled":["top","plugin:outer"]}`,
				// the outer list carries an async name the project inherits
				// today — and still will; the primary's own window is NOT in
				// the outer list: today the coherence law seeds it, and
				// after the rewrite it still does (the list is not spelled,
				// so the same-layer coherence law never asks for it)
				legacy:      `{"match_type":"case_top"}`,
				wantPrimary: FPTypeCaseTop, wantEnabled: nil, wantDrops: 0},
			{name: "a case window primary brings its own window through the coherence law: no list",
				legacy:      `{"match_type":"case_top"}`,
				wantPrimary: FPTypeCaseTop, wantEnabled: nil, wantDrops: 0},
			{name: "a space fallback's window seeds through the coherence law: no list",
				space:       `{"fallback":"bottom"}`,
				legacy:      `{"match_type":"case_bottom"}`,
				wantPrimary: FPTypeCaseBottom, wantEnabled: nil, wantDrops: 0},
			{name: "a legacy anchor only beside a match_type: dropped, no list",
				legacy:      `{"match_type":"top","signature_anchor":"bottom"}`,
				wantPrimary: FPTypeTop, wantEnabled: nil, wantDrops: 1},
			{name: "a case_scoped the derivation feeds: the windows it seeds today are pinned, and the pin is named",
				legacy:      `{"match_type":"auto","case_scoped":true}`,
				wantPrimary: FPTypeAuto, wantEnabled: []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom}, wantDrops: 1,
				wantPin: &PolicyRewritePin{Field: "enabled", Before: []string{FPTypeTop, FPTypeBottom},
					After: []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom}, BeforeSource: PolicySourceDefault}},
			{name: "a case_scoped over an outer window list: the window the drop would lose joins the resolved ones",
				org:         `{"enabled":["case_top"],"primary":"case_top"}`,
				legacy:      `{"match_type":"auto","case_scoped":true}`,
				wantPrimary: FPTypeAuto, wantEnabled: []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom}, wantDrops: 1,
				wantPin: &PolicyRewritePin{Field: "enabled", Before: []string{FPTypeCaseTop},
					After: []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom}, BeforeSource: PolicySourceOrg},
				// today the case-scoped derivation seeds the case windows over
				// the org's [case_top]; the pin keeps them, and the unscoped
				// derivation (the dropped knob) adds top and bottom — the
				// coherence law asks for the same two under auto anyway
				added: []string{FPTypeTop, FPTypeBottom}},
			{name: "a case_scoped the derivation does not feed (a concrete primary): dropped, no list",
				legacy:      `{"match_type":"bottom","case_scoped":true}`,
				wantPrimary: FPTypeBottom, wantEnabled: nil, wantDrops: 1},
			{name: "a case_scoped spelling the inherited value: nothing changes, no list",
				legacy:      `{"match_type":"auto","case_scoped":false}`,
				wantPrimary: FPTypeAuto, wantEnabled: nil, wantDrops: 1},
		} {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				project, eff, before, today := recipeOf(t, tc.org, tc.space, tc.legacy)
				if eff.Stored == nil || eff.Stored.Dialect != PolicyDialectLegacy {
					t.Fatalf("stored = %+v, want the legacy dialect", eff.Stored)
				}
				r := eff.Rewrite
				if r == nil || r.Blocked != "" || r.Layer == nil {
					t.Fatalf("rewrite = %+v, want an offered recipe", r)
				}
				// THE SHAPE: primary when the legacy layer spelled one; enabled ONLY when it must be spelled; nothing else
				wantKeys := 0
				if tc.wantPrimary != "" {
					wantKeys++
				}
				if tc.wantEnabled != nil {
					wantKeys++
				}
				if len(r.Layer) != wantKeys {
					t.Errorf("the recipe spells %d keys %v, want %d (the minimal rewrite)", len(r.Layer), r.Layer, wantKeys)
				}
				if p, _ := r.Layer["primary"].(string); p != tc.wantPrimary {
					t.Errorf("recipe primary = %q, want %q", p, tc.wantPrimary)
				}
				en, spelled := r.Layer["enabled"].([]string)
				if spelled != (tc.wantEnabled != nil) {
					t.Fatalf("the recipe's enabled is spelled = %v (%v), want %v", spelled, r.Layer, tc.wantEnabled != nil)
				}
				if spelled && !reflect.DeepEqual(en, tc.wantEnabled) {
					t.Errorf("recipe enabled = %v, want %v", en, tc.wantEnabled)
				}
				if len(r.Drops) != tc.wantDrops {
					t.Errorf("drops = %+v, want %d", r.Drops, tc.wantDrops)
				}
				// THE PIN IS NAMED iff the list is spelled (design §3.3 item 1)
				if tc.wantPin == nil && len(r.Pins) != 0 {
					t.Errorf("pins = %+v, want none for an omitted list", r.Pins)
				}
				if tc.wantPin != nil && (len(r.Pins) != 1 || !reflect.DeepEqual(r.Pins[0], *tc.wantPin)) {
					t.Errorf("pins = %+v, want %+v (the inherited list before, the written list after, the plane that answered before)", r.Pins, *tc.wantPin)
				}
				if tc.wantPin != nil && !reflect.DeepEqual(r.Pins[0].After, en) {
					t.Errorf("the pin's after %v must be the list the layer writes %v", r.Pins[0].After, en)
				}
				// BOTH VALIDATORS + the wire shape (no null-valued key; drops and pins are
				// always arrays — empty when nothing applies)
				raw := rawLayer(r)
				if strings.Contains(string(raw), "null") {
					t.Errorf("the recipe carries a null: %s", raw)
				}
				if whole, _ := json.Marshal(r); strings.Contains(string(whole), "null") || !strings.Contains(string(whole), `"drops":[`) || !strings.Contains(string(whole), `"pins":[`) {
					t.Errorf("the recipe on the wire = %s, want drops and pins as arrays and no null", whole)
				}
				p, set, err := ParseFingerprintPolicy(raw)
				if err != nil || !set {
					t.Fatalf("the recipe must parse as a detection layer: set=%v err=%v (%s)", set, err, raw)
				}
				if err := ValidateFingerprintPolicy(p); err != nil {
					t.Errorf("the recipe must pass ValidateFingerprintPolicy: %v", err)
				}
				if err := e.svc.CheckJSPolicy(ctx, PolicyVantage{Plane: PolicyPlaneProject, Org: e.org, Project: project}, p); err != nil {
					t.Errorf("the recipe must pass the JS save-time hook: %v", err)
				}
				// APPLIED as the project layer: TODAY'S BEHAVIOUR — the same
				// matching type, the same async names, and every active sync type
				// kept (a stored fact family never stops storing: no over-split)
				fpPutProject(t, e, project, string(raw), true)
				after := e.svc.fpCfgFor(ctx, e.d.Read, project)
				if after.MatchType != before.MatchType {
					t.Errorf("matching type after the rewrite = %q, want today's %q", after.MatchType, before.MatchType)
				}
				if !sameList(after.PluginTypes, before.PluginTypes) {
					t.Errorf("async names after the rewrite = %v, want today's %v", after.PluginTypes, before.PluginTypes)
				}
				tomorrow := e.svc.activeSyncTypes(after)
				// every type whose facts store today still stores after (never
				// an over-split); the only additions a recipe may cause are the
				// derivation's windows under the inherited case_scoped once the
				// legacy knob is dropped — and only a recipe that drops it
				if len(tc.added) > 0 && !strings.Contains(tc.legacy, "case_scoped") {
					t.Errorf("the fixture adds %v without a dropped case_scoped — a rewrite may add nothing else", tc.added)
				}
				missing, extra := listDiff(today, tomorrow), listDiff(tomorrow, today)
				if len(missing) > 0 || !sameSet(extra, tc.added) {
					t.Errorf("active sync types after the rewrite = %v, want today's %v plus at most the dropped knob's derivation windows %v (missing %v, extra %v)",
						tomorrow, today, tc.added, missing, extra)
				}
				// THE INHERITANCE STRUCTURE: an omitted list keeps the resolved
				// windows AND the inheritance itself — an outer plane's change
				// still reaches the project
				if !spelled {
					if !sameList(after.ActiveTypes, before.ActiveTypes) {
						t.Errorf("windows after the rewrite = %v, want today's %v (an omitted list inherits)", after.ActiveTypes, before.ActiveTypes)
					}
					e.setOrgPolicy(t, `{"enabled":["bottom","plugin:new"]}`)
					follow := e.svc.fpCfgFor(ctx, e.d.Read, project)
					if !sameList(follow.ActiveTypes, []string{FPTypeBottom}) || !sameList(follow.PluginTypes, []string{"plugin:new"}) {
						t.Errorf("after the rewrite the project must still inherit its active types: the outer change gave windows %v async %v, want [bottom] [plugin:new]",
							follow.ActiveTypes, follow.PluginTypes)
					}
				}
				// the stored layer now reads as detection with no recipe left to offer
				eff2, err := e.svc.EffectiveFingerprintPolicy(ctx, project)
				if err != nil || eff2.Stored.Dialect != PolicyDialectDetection || eff2.Rewrite != nil {
					t.Errorf("after the rewrite: stored %+v rewrite %+v (%v)", eff2.Stored, eff2.Rewrite, err)
				}
			})
		}
	})

	t.Run("the drops name each formula knob: today's value, the value and plane answering after", func(t *testing.T) {
		e.setGlobalPolicy(t, `{"signature_anchor":"auto"}`)
		defer func() { // the instance row is this subtest's alone
			if _, err := e.d.Write.ExecContext(ctx, `DELETE FROM settings WHERE name = ?`, GlobalFingerprintSetting); err != nil {
				t.Fatal(err)
			}
		}()
		_, eff, _, _ := recipeOf(t, `{"case_scoped":false}`, "", `{"match_type":"bottom","plugin_types":["plugin:one"],"case_scoped":true,"signature_anchor":"bottom"}`)
		r := eff.Rewrite
		if r == nil || len(r.Drops) != 2 {
			t.Fatalf("drops = %+v, want case_scoped and signature_anchor", r)
		}
		want := []PolicyRewriteDrop{
			{Field: "case_scoped", Before: true, After: false, AfterSource: PolicySourceOrg},
			{Field: "signature_anchor", Before: AnchorBottom, After: AnchorAuto, AfterSource: PolicySourceInstance},
		}
		if !reflect.DeepEqual(r.Drops, want) {
			t.Errorf("drops = %+v, want %+v", r.Drops, want)
		}
		// the knobs the legacy layer does not spell are not "dropped"
		_, eff, _, _ = recipeOf(t, "", "", `{"match_type":"top"}`)
		if eff.Rewrite == nil || eff.Rewrite.Blocked != "" || len(eff.Rewrite.Drops) != 0 {
			t.Errorf("drops = %+v, want none for a layer that spells no formula knob", eff.Rewrite)
		}
	})

	t.Run("no recipe: only formula knobs map nothing; an empty plugin_types sets nothing; other spellings offer none", func(t *testing.T) {
		for _, legacy := range []string{`{"case_scoped":true}`, `{"signature_anchor":"auto"}`, `{"case_scoped":false,"signature_anchor":"top"}`} {
			_, eff, _, _ := recipeOf(t, "", "", legacy)
			if eff.Rewrite != nil {
				t.Errorf("%s: rewrite = %+v, want nil (nothing maps)", legacy, eff.Rewrite)
			}
		}
		// an EMPTY legacy plugin_types parses as unset (p.set() is false for it):
		// the resolver applies nothing today, so there is nothing to rewrite —
		// "Stop overriding" remains the way out, and the row reads legacy
		_, eff, _, _ := recipeOf(t, `{"enabled":["top","bottom","plugin:outer"]}`, "", `{"plugin_types":[]}`)
		if eff.Rewrite != nil {
			t.Errorf(`{"plugin_types":[]}: rewrite = %+v, want nil (the layer sets nothing the resolver applies)`, eff.Rewrite)
		}
		if eff.Stored == nil || eff.Stored.Dialect != PolicyDialectLegacy {
			t.Errorf(`{"plugin_types":[]}: stored = %+v, want the legacy dialect`, eff.Stored)
		}
		for _, plane := range eff.Layers {
			if plane.Plane == PolicySourceProject {
				t.Errorf(`{"plugin_types":[]}: layers lists the project plane %+v, want it unapplied (it sets nothing)`, plane)
			}
		}
		if !sameList(eff.Fields.Enabled.Effective.([]string), []string{FPTypeTop, FPTypeBottom, "plugin:outer"}) {
			t.Errorf(`{"plugin_types":[]}: enabled.effective = %v, want the org's list (the empty legacy list replaces nothing)`, eff.Fields.Enabled.Effective)
		}
		for _, raw := range []string{`{"primary":"bottom"}`, `{"enabled":[]}`, `{"primary":"top","match_type":"bottom"}`, `{"nope":1}`, `{"plugin_types":["js:p.mine"]}`} {
			_, eff, _, _ := recipeOf(t, "", "", raw)
			if eff.Rewrite != nil {
				t.Errorf("%s: rewrite = %+v, want nil for a non-legacy or invalid layer", raw, eff.Rewrite)
			}
			if raw == `{"plugin_types":["js:p.mine"]}` && (eff.Stored == nil || eff.Stored.Dialect != PolicyDialectInvalid || !strings.Contains(eff.Stored.Error, "plugin: type")) {
				t.Errorf("%s: the legacy spelling never names a js type — stored = %+v, want the invalid dialect with the parse's text", raw, eff.Stored)
			}
		}
	})

	t.Run("blocked with the server's reason: the 16-entry bound, the detector cap; pins stay an empty array", func(t *testing.T) {
		nine := make([]string, 0, 9)
		fifteen := make([]string, 0, 15)
		for i := 0; i < 15; i++ {
			s := "plugin:p" + string(rune('a'+i))
			fifteen = append(fifteen, s)
			if i < 9 {
				nine = append(nine, s)
			}
		}
		nineRaw, _ := json.Marshal(map[string]any{"plugin_types": nine})
		_, eff, _, _ := recipeOf(t, "", "", string(nineRaw))
		if r := eff.Rewrite; r == nil || r.Blocked == "" || r.Layer != nil || !strings.Contains(r.Blocked, fmt.Sprintf("at most triage.detector_max_types=%d", e.svc.cfg.DetectorMaxTypes)) {
			t.Errorf("nine async entries over the cap %d: rewrite = %+v, want blocked naming the cap", e.svc.cfg.DetectorMaxTypes, r)
		} else if raw, _ := json.Marshal(r); strings.Contains(string(raw), "null") || !strings.Contains(string(raw), `"drops":[]`) || !strings.Contains(string(raw), `"pins":[]`) {
			t.Errorf("a blocked recipe on the wire = %s, want blocked + drops [] + pins [] and no null", raw)
		}
		fifteenRaw, _ := json.Marshal(map[string]any{"match_type": "case_top", "plugin_types": fifteen})
		_, eff, _, _ = recipeOf(t, "", "", string(fifteenRaw))
		if r := eff.Rewrite; r == nil || r.Blocked == "" || r.Layer != nil || !strings.Contains(r.Blocked, "at most 16") || len(r.Pins) != 0 {
			t.Errorf("eighteen enabled entries: rewrite = %+v, want blocked naming the 16-entry bound, no pin", r)
		}
	})
}

// listDiff answers the entries of a that b lacks.
func listDiff(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !containsString(b, x) {
			out = append(out, x)
		}
	}
	return out
}

// sameSet compares two lists as sets (order-insensitive, nil = empty).
func sameSet(a, b []string) bool {
	return len(listDiff(a, b)) == 0 && len(listDiff(b, a)) == 0
}

// sameList compares two string lists element for element, a nil and an
// empty list being the same statement.
func sameList(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] { //nolint:gosec // G602: len(a) != len(b) returned above, so i < len(a) == len(b) keeps both indexes in range (fix-lint-gosec, R-LG-8)
			return false
		}
	}
	return true
}
