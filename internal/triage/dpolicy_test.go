package triage

// dpolicy_test.go — the detection policy gates (openspec
// add-detection-policy): the dialect parse (legacy spellings 1:1, the
// mixed 400), the every-plane chain round-trip (project > space > org
// > instance > boot > default, list-replaces-never-unions), the
// registry-aware validation (the role law, the ConfigSchema law, the
// x-identity generation law), the ordered suggest tier (proposed_by),
// the declared fallback, and the flip equivalence through the policy
// layer (the landed flip test, re-spelled).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// --- the parse gates -----------------------------------------------------------

func TestParseDetectionPolicyDialects(t *testing.T) {
	t.Run("legacy parses 1:1 into the detection structure", func(t *testing.T) {
		p, set, err := ParseFingerprintPolicy([]byte(`{"match_type":"bottom","plugin_types":["plugin:one"]}`))
		if err != nil || !set {
			t.Fatalf("legacy parse: set=%v err=%v", set, err)
		}
		if p.MatchType != "bottom" || p.Primary != "" || len(p.PluginTypes) != 1 || p.Enabled != nil {
			t.Fatalf("legacy fields must keep their spellings and feed the same knobs: %+v", p)
		}
	})
	t.Run("detection dialect parses", func(t *testing.T) {
		p, set, err := ParseFingerprintPolicy([]byte(
			`{"primary":"auto","fallback":"bottom","suggest":["message"],"enabled":["top","bottom","js:g.beta"],"detectors":{"message":{}}}`))
		if err != nil || !set {
			t.Fatalf("detection parse: set=%v err=%v", set, err)
		}
		if p.Primary != FPTypeAuto || p.Fallback != FPTypeBottom || len(p.Suggest) != 1 ||
			len(p.Enabled) != 3 || len(p.Detectors) != 1 {
			t.Fatalf("detection fields: %+v", p)
		}
	})
	t.Run("mixed dialects in one layer refuse", func(t *testing.T) {
		for _, raw := range []string{
			`{"match_type":"top","primary":"bottom"}`,
			`{"case_scoped":true,"primary":"bottom"}`,
			`{"plugin_types":["plugin:one"],"enabled":["plugin:one"]}`,
			`{"signature_anchor":"auto","suggest":[]}`,
		} {
			if _, _, err := ParseFingerprintPolicy([]byte(raw)); err == nil {
				t.Fatalf("mixed layer %s must refuse (one statement, one spelling)", raw)
			}
		}
	})
	t.Run("null detection keys read as absent (the marshal round-trip)", func(t *testing.T) {
		// SetGlobalFingerprintPolicy canonically re-marshals: a legacy
		// policy must survive the write + read round-trip unchanged in
		// meaning ("suggest":null is ABSENT, never the empty opt-out).
		p := FingerprintPolicy{}
		cs := true
		p.CaseScoped = &cs
		raw, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		back, set, err := ParseFingerprintPolicy(raw)
		if err != nil || !set {
			t.Fatalf("round-trip: set=%v err=%v", set, err)
		}
		if back.Suggest != nil || back.Enabled != nil || back.Detectors != nil {
			t.Fatalf("null keys must read back absent: %+v", back)
		}
		if back.CaseScoped == nil || !*back.CaseScoped {
			t.Fatalf("the legacy field must survive: %+v", back)
		}
	})
	t.Run("an explicitly empty suggest list is PRESENT (the opt-out)", func(t *testing.T) {
		p, _, err := ParseFingerprintPolicy([]byte(`{"suggest":[]}`))
		if err != nil {
			t.Fatal(err)
		}
		if p.Suggest == nil {
			t.Fatal("[] must parse present-and-empty (list-replaces: the tier-off opt-out)")
		}
	})
	t.Run("vocabulary gates", func(t *testing.T) {
		for _, raw := range []string{
			`{"primary":"message"}`,                    // the role law's shape half: message is no primary
			`{"primary":"sideways"}`,                   // unknown spelling
			`{"fallback":"auto"}`,                      // a rule, not a type
			`{"fallback":"plugin:one"}`,                // async inherits the primary's availability problem
			`{"fallback":"message"}`,                   // suggest-only by law
			`{"suggest":["top"]}`,                      // the builtin windows are primaries
			`{"enabled":["message"]}`,                  // the suggest backbone is always on, not a list entry
			`{"enabled":["top","top"]}`,                // the active set is a set
			`{"enabled":["nope"]}`,                     // unknown active spelling
			`{"primary":"auto","enabled":["top"]}`,     // the coherence law: auto needs both anchors
			`{"primary":"case_top","enabled":["top"]}`, // the coherence law: the primary's own window
			`{"detectors":{"no good id":{}}}`,          // the id shape
		} {
			if _, _, err := ParseFingerprintPolicy([]byte(raw)); err == nil {
				t.Fatalf("%s must refuse", raw)
			}
		}
		// the active-set vocabulary: the windows ride enabled[] (the
		// owner's ruling — the case windows are OPT-IN entries)
		if p, _, err := ParseFingerprintPolicy([]byte(`{"enabled":["top","case_top"]}`)); err != nil || len(p.Enabled) != 2 {
			t.Fatalf("the window entries must parse: %+v err=%v", p, err)
		}
	})
}

// containsString answers whether the list carries s (test shorthand).
func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// --- the every-plane chain round-trip (the oracle) ------------------------------

// dpolicyEnv is a knobs env with the space/org plane rows and a
// non-default org wired.
type dpolicyEnv struct {
	*knobsEnv
	org, space string
}

func newDPolicyEnv(t *testing.T) *dpolicyEnv {
	t.Helper()
	e := &dpolicyEnv{knobsEnv: newKnobsEnv(t), org: "org_policytest", space: "spc_policytest"}
	now := time.Now().UnixMilli()
	ctx := context.Background()
	for _, stmt := range []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO orgs (id, slug, name, created_at) VALUES (?, 'policytest', 'policytest org', ?)`, []any{e.org, now}},
		{`INSERT OR IGNORE INTO spaces (id, org_id, name, created_at) VALUES (?, ?, 'policytest space', ?)`, []any{e.space, e.org, now}},
	} {
		if _, err := e.d.Write.ExecContext(ctx, stmt.q, stmt.as...); err != nil {
			t.Fatalf("seed %q: %v", stmt.q, err)
		}
	}
	return e
}

// groupProject puts a project into the env's space + org (or leaves it
// ungrouped when space="").
func (e *dpolicyEnv) groupProject(t *testing.T, project, space string) {
	t.Helper()
	var spaceArg any
	if space != "" {
		spaceArg = space
	}
	if _, err := e.d.Write.ExecContext(context.Background(),
		`UPDATE projects SET org_id = ?, space_id = ? WHERE id = ?`, e.org, spaceArg, project); err != nil {
		t.Fatalf("group project: %v", err)
	}
}

// setOrgPolicy writes the ORG plane's row.
func (e *dpolicyEnv) setOrgPolicy(t *testing.T, raw string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO org_settings (org_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, 'test')
		 ON CONFLICT(org_id, key) DO UPDATE SET value = excluded.value`,
		e.org, ProjectFingerprintKey, raw, time.Now().UnixMilli()); err != nil {
		t.Fatalf("set org policy: %v", err)
	}
}

// setSpacePolicy writes the SPACE plane's row.
func (e *dpolicyEnv) setSpacePolicy(t *testing.T, raw string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT INTO space_settings (space_id, org_id, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, ?, 'test')
		 ON CONFLICT(space_id, key) DO UPDATE SET value = excluded.value`,
		e.space, e.org, ProjectFingerprintKey, raw, time.Now().UnixMilli()); err != nil {
		t.Fatalf("set space policy: %v", err)
	}
}

func TestDetectionPolicyChainRoundTrip(t *testing.T) {
	ctx := context.Background()

	t.Run("every plane resolves innermost-wins, lists replace, legacy maps 1:1", func(t *testing.T) {
		e := newDPolicyEnv(t)
		e.setGlobalPolicy(t, `{"match_type":"top","signature_anchor":"auto","plugin_types":["plugin:one"]}`)           // instance, legacy dialect
		e.setOrgPolicy(t, `{"primary":"bottom","suggest":["message"],"enabled":["bottom","plugin:one","plugin:two"]}`) // org, detection dialect (coherent: the primary's window is active)
		e.setSpacePolicy(t, `{"suggest":["js:g.beta"]}`)                                                               // space: the suggest list REPLACES
		e.setProjectPolicy(t, "pA", `{"enabled":["plugin:three"]}`)                                                    // project: enabled REPLACES
		// ensure both projects exist BEFORE grouping (the UPDATE needs its row)
		for _, p := range []string{"pA", "pB"} {
			if _, err := e.d.Write.ExecContext(ctx,
				`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES (?, ?, ?)`,
				p, p, time.Now().UnixMilli()); err != nil {
				t.Fatal(err)
			}
		}
		e.groupProject(t, "pA", e.space)
		e.groupProject(t, "pB", "") // ungrouped: no space plane

		cfgA := e.svc.fpCfgFor(ctx, e.d.Read, "pA")
		if cfgA.MatchType != FPTypeBottom {
			t.Fatalf("pA primary = %q, want bottom (org plane; space/project spell none)", cfgA.MatchType)
		}
		if len(cfgA.Suggest) != 1 || cfgA.Suggest[0] != "js:g.beta" {
			t.Fatalf("pA suggest = %v, want [js:g.beta] (the space plane's list REPLACED the org's)", cfgA.Suggest)
		}
		if len(cfgA.PluginTypes) != 1 || cfgA.PluginTypes[0] != "plugin:three" {
			t.Fatalf("pA enabled = %v, want [plugin:three] (the project plane's list REPLACED all outer lists)", cfgA.PluginTypes)
		}

		cfgB := e.svc.fpCfgFor(ctx, e.d.Read, "pB")
		if cfgB.MatchType != FPTypeBottom {
			t.Fatalf("pB primary = %q, want bottom (the org plane)", cfgB.MatchType)
		}
		if len(cfgB.Suggest) != 1 || cfgB.Suggest[0] != FPTypeMessage {
			t.Fatalf("pB suggest = %v, want [message] (the org plane — pB has no space)", cfgB.Suggest)
		}
		if len(cfgB.PluginTypes) != 2 {
			t.Fatalf("pB enabled = %v, want the org plane's two async entries", cfgB.PluginTypes)
		}
		// the active windows resolve from the same list: pB carries the
		// org's [bottom]; pA's project plane spelled enabled WITHOUT
		// windows — the spelled floor holds no windows, and the
		// coherence law re-adds the primary's own window
		if len(cfgB.ActiveTypes) != 1 || cfgB.ActiveTypes[0] != FPTypeBottom {
			t.Fatalf("pB active windows = %v, want [bottom]", cfgB.ActiveTypes)
		}
		active := e.svc.activeSyncTypes(cfgA)
		if !containsString(active, FPTypeBottom) || !containsString(active, FPTypeMessage) || containsString(active, FPTypeCaseTop) {
			t.Fatalf("pA active sync set = %v, want bottom + message (the coherence extension), no case windows", active)
		}

		// the legacy knobs keep their derivation through the chain: the
		// instance plane's plugin_types was superseded, and a
		// case_scoped spelled on the PROJECT plane still derives.
		if _, err := e.d.Write.ExecContext(ctx,
			`DELETE FROM project_settings WHERE project_id = 'pA' AND key = ?`, ProjectFingerprintKey); err != nil {
			t.Fatal(err)
		}
		e.setProjectPolicy(t, "pA", `{"case_scoped":true}`)
		cfgA2 := e.svc.fpCfgFor(ctx, e.d.Read, "pA")
		if got := ResolveMatchType(cfgA2, "", "broken", true); got != FPTypeCaseBottom {
			t.Fatalf("legacy derivation through the chain = %q, want case_bottom (instance auto + project case_scoped)", got)
		}
	})

	t.Run("a corrupt plane skips loudly to the next plane", func(t *testing.T) {
		e := newDPolicyEnv(t)
		e.setGlobalPolicy(t, `{"primary":"bottom"}`)
		e.setOrgPolicy(t, `{"primary":"top","match_type":"bottom"}`) // mixed dialects: corrupt
		e.groupProject(t, "p1", "")
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1','p1',?)`, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
		if cfg.MatchType != FPTypeBottom {
			t.Fatalf("corrupt org row must skip to the instance plane: got primary %q, want bottom", cfg.MatchType)
		}
	})

	t.Run("the anchor view names the plane across the chain", func(t *testing.T) {
		e := newDPolicyEnv(t)
		e.setGlobalPolicy(t, `{"signature_anchor":"auto"}`)
		e.setOrgPolicy(t, `{"signature_anchor":"bottom"}`)
		e.setProjectPolicy(t, "p1", `{"signature_anchor":"top"}`)
		e.groupProject(t, "p1", e.space)
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1','p1',?)`, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		if v := e.svc.SignatureAnchorFor(ctx, "p1", "failed"); v.Plane != "project" || v.Anchor != "top" {
			t.Fatalf("anchor view = %+v, want project/top", v)
		}
		// the project row gone: the org plane answers
		if _, err := e.d.Write.ExecContext(ctx,
			`DELETE FROM project_settings WHERE project_id = 'p1' AND key = ?`, ProjectFingerprintKey); err != nil {
			t.Fatal(err)
		}
		if v := e.svc.SignatureAnchorFor(ctx, "p1", "failed"); v.Plane != "org" || v.Anchor != "bottom" {
			t.Fatalf("anchor view = %+v, want org/bottom", v)
		}
	})

	t.Run("the instance-plane CRUD validates the full stack", func(t *testing.T) {
		e := newDPolicyEnv(t)
		if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "t", FingerprintPolicy{Primary: FPTypeMessage}); err == nil {
			t.Fatal("primary=message must refuse (the role law)")
		}
		if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "t", FingerprintPolicy{Detectors: map[string]json.RawMessage{
			"no-such-detector": json.RawMessage(`{}`)}}); err == nil {
			t.Fatal("an unregistered detector must refuse")
		}
		ok := FingerprintPolicy{Primary: FPTypeAuto, Fallback: FPTypeBottom,
			Suggest: []string{FPTypeMessage}, Enabled: []string{FPTypeTop, FPTypeBottom, "plugin:one"}}
		if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "t", ok); err != nil {
			t.Fatalf("the valid detection policy must write: %v", err)
		}
		// and resolve back through the instance plane
		cfg := e.svc.fpCfgFor(ctx, e.d.Read, "pX")
		if cfg.MatchType != FPTypeAuto || cfg.Fallback != FPTypeBottom ||
			len(cfg.Suggest) != 1 || len(cfg.PluginTypes) != 1 {
			t.Fatalf("instance-plane resolution = %+v", cfg)
		}
	})
}

// --- the registry-aware validation + the x-identity law -------------------------

// fakeAsyncDetector is a schema-declaring async detector for the gates:
// its type name rides the js: family, its Detect hashes the message
// under the config's salt (the identity knob) — deterministic, pure.
type fakeAsyncDetector struct {
	id       string
	typeName string
	role     DetectorRole
	schema   string
	sawCfg   *[]json.RawMessage
}

func (f *fakeAsyncDetector) ID() string                   { return f.id }
func (f *fakeAsyncDetector) Placement() DetectorPlacement { return PlacementAsync }
func (f *fakeAsyncDetector) Types() []DetectorType {
	return []DetectorType{{Name: f.typeName, Role: f.role, Confidence: ConfidenceMedium, Strictness: StrictnessMessage}}
}
func (f *fakeAsyncDetector) Needs() []DetectorNeed { return []DetectorNeed{NeedStatus, NeedMessage} }
func (f *fakeAsyncDetector) ConfigSchema() json.RawMessage {
	if f.schema == "" {
		return nil
	}
	return json.RawMessage(f.schema)
}

func (f *fakeAsyncDetector) Detect(_ context.Context, batch []FingerprintRequest, config json.RawMessage) ([]ResultTypedFingerprints, error) {
	if f.sawCfg != nil {
		cfg := make([]byte, len(config))
		copy(cfg, config)
		*f.sawCfg = append(*f.sawCfg, cfg)
	}
	salt := ""
	if len(config) > 0 {
		var c struct {
			Salt string `json:"salt"`
		}
		_ = json.Unmarshal(config, &c)
		salt = c.Salt
	}
	out := make([]ResultTypedFingerprints, 0, len(batch))
	for _, r := range batch {
		h := sha256.New()
		h.Write([]byte("fake\n"))
		h.Write([]byte(salt))
		h.Write([]byte("\n"))
		h.Write([]byte(strings.ToLower(strings.TrimSpace(r.Status))))
		h.Write([]byte("\n"))
		h.Write([]byte(r.Message))
		out = append(out, ResultTypedFingerprints{ResultID: r.ResultID,
			Facts: []TypedFingerprint{{Type: f.typeName, Hash: hex.EncodeToString(h.Sum(nil))}}})
	}
	return out, nil
}

const fakeSchema = `{
  "type": "object",
  "properties": {
    "salt":  {"type": "string", "x-identity": true},
    "limit": {"type": "integer", "minimum": 1, "maximum": 100}
  },
  "additionalProperties": false
}`

// registerFakes swaps the service's registry to include the fakes
// (the compile-time registry is fixed; tests own their service
// outright).
func registerFakes(svc *Service, f ...Detector) {
	svc.detectors = NewDetectorRegistry(append([]Detector{
		NewFingerprintDetector(svc.cfg.Fingerprint), NewMessageDetector(svc.cfg.Fingerprint)}, f...)...)
}

func TestValidateDetectionPolicyRoleAndSchema(t *testing.T) {
	e := newDPolicyEnv(t)
	registerFakes(e.svc, &fakeAsyncDetector{id: "beta", typeName: "js:g.beta", role: RoleSuggest, schema: fakeSchema},
		&fakeAsyncDetector{id: "gamma", typeName: "js:g.gamma", role: RolePrimary})

	t.Run("the role law", func(t *testing.T) {
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Primary: "js:g.beta"}); err == nil {
			t.Fatal("a suggest-role type can never be a primary")
		}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Primary: "js:g.gamma"}); err != nil {
			t.Fatalf("a primary-role async type is a valid primary: %v", err)
		}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Suggest: []string{"js:g.gamma"}}); err == nil {
			t.Fatal("a primary-role type can never ride the suggest list")
		}
	})
	t.Run("the ConfigSchema law", func(t *testing.T) {
		good := map[string]json.RawMessage{"beta": json.RawMessage(`{"salt":"s1","limit":10}`)}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: good}); err != nil {
			t.Fatalf("schema-valid config must pass: %v", err)
		}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{
			"beta": json.RawMessage(`{"salt":1}`)}}); err == nil {
			t.Fatal("a schema-invalid config must refuse")
		}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{
			"beta": json.RawMessage(`{"limit":1000}`)}}); err == nil {
			t.Fatal("the maximum bound must refuse")
		}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{
			"beta": json.RawMessage(`{"extra":true}`)}}); err == nil {
			t.Fatal("additionalProperties: false must refuse the extra knob")
		}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{
			"message": json.RawMessage(`{"x":1}`)}}); err == nil {
			t.Fatal("a nil-schema detector accepts only null/{}")
		}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{
			"message": json.RawMessage(`{}`)}}); err != nil {
			t.Fatalf("the empty object reads as the defaults: %v", err)
		}
		if err := e.svc.ValidateDetectionPolicy(FingerprintPolicy{Detectors: map[string]json.RawMessage{
			"ghost": json.RawMessage(`{}`)}}); err == nil {
			t.Fatal("an unregistered detector must refuse")
		}
	})
}

func TestIdentityKnobsAndGenerationBump(t *testing.T) {
	e := newDPolicyEnv(t)
	registerFakes(e.svc, &fakeAsyncDetector{id: "beta", typeName: "js:g.beta", role: RoleSuggest, schema: fakeSchema})
	ctx := context.Background()

	t.Run("the walker collects annotated paths (nested included)", func(t *testing.T) {
		knobs := IdentityKnobs(json.RawMessage(`{
			"properties": {
				"salt": {"type": "string", "x-identity": true},
				"tune": {"type": "integer"},
				"nest": {"type": "object", "properties": {"deep": {"type": "string", "x-identity": true}}}
			}}`))
		want := map[string]bool{"salt": true, "nest.deep": true}
		if len(knobs) != len(want) {
			t.Fatalf("knobs = %v, want %v", knobs, want)
		}
		for _, k := range knobs {
			if !want[k] {
				t.Fatalf("unexpected knob %q", k)
			}
		}
		if IdentityKnobs(json.RawMessage(fakeSchema)) == nil || len(IdentityKnobs(json.RawMessage(fakeSchema))) != 1 {
			t.Fatal("the fake schema carries exactly one annotated knob (salt)")
		}
	})
	t.Run("an identity knob change bumps the generation; a tune does not", func(t *testing.T) {
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1','p1',?)`, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		oldCfg := json.RawMessage(`{"salt":"a","limit":5}`)
		newSalt := json.RawMessage(`{"salt":"b","limit":5}`)
		newTune := json.RawMessage(`{"salt":"b","limit":9}`) // the SAME salt: a pure tune
		bumped, err := e.svc.BumpGenerationOnIdentityChange(ctx, "p1", "beta", oldCfg, newSalt)
		if err != nil || !bumped {
			t.Fatalf("salt change must bump: bumped=%v err=%v", bumped, err)
		}
		bumped, err = e.svc.BumpGenerationOnIdentityChange(ctx, "p1", "beta", newSalt, newTune)
		if err != nil || bumped {
			t.Fatalf("limit change must NOT bump (it tunes, never re-keys): bumped=%v err=%v", bumped, err)
		}
		gens, err := e.svc.GenerationSnapshot(ctx, "p1")
		if err != nil || gens["beta"] != 1 {
			t.Fatalf("generation snapshot = %v err=%v, want beta:1", gens, err)
		}
		// a second identity change bumps again
		if _, err := e.svc.BumpGenerationOnIdentityChange(ctx, "p1", "beta", newSalt, json.RawMessage(`{"salt":"c"}`)); err != nil {
			t.Fatal(err)
		}
		if gens, _ := e.svc.GenerationSnapshot(ctx, "p1"); gens["beta"] != 2 {
			t.Fatalf("generation must be 2 after the second bump, got %v", gens)
		}
	})
}

// --- the matcher wiring (task 3) ------------------------------------------------

// betaHook is a plugin hook providing the plugin:beta suggest type:
// a deterministic message-derived identity (a coarser grouping than
// the message tier's own — a second human-merge signal).
type betaHook struct{}

func (betaHook) ID() string      { return "hbeta" }
func (betaHook) Types() []string { return []string{"plugin:beta"} }

func (betaHook) Fingerprints(_ context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	out := make([]ResultTypedFingerprints, 0, len(batch))
	for _, r := range batch {
		h := sha256.New()
		h.Write([]byte("beta\n"))
		h.Write([]byte(strings.ToLower(strings.TrimSpace(r.Status))))
		h.Write([]byte("\n"))
		h.Write([]byte(r.Message))
		out = append(out, ResultTypedFingerprints{ResultID: r.ResultID,
			Facts: []TypedFingerprint{{Type: "plugin:beta", Hash: hex.EncodeToString(h.Sum(nil))}}})
	}
	return out, nil
}

func TestOrderedSuggestRecordsProposer(t *testing.T) {
	ctx := context.Background()

	newEnv := func(t *testing.T) *typedEnv {
		e := newTypedEnv(t)
		e.svc.AttachFingerprintHooks([]FingerprintHook{betaHook{}})
		return e
	}
	msg := "expected ok got card_declined"
	traceA := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)"
	traceB := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.regression (other.spec.ts:9)"

	t.Run("the default list proposes as the message tier (proposed_by rides)", func(t *testing.T) {
		e := newEnv(t)
		e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		if sg == nil {
			t.Fatal("first failure must open a suggestion")
		}
		out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		e.seedResultFull(t, "r2", "c2", "failed", msg, traceB) // same message, other trace
		e.poll(t)
		row := e.openFingerprintSuggestion(t)
		if row == nil {
			t.Fatal("the miss must mint its own suggestion")
		}
		if row.DefectID != out.DefectID || row.ProposedBy != FPTypeMessage || row.Confidence != ConfidenceMedium {
			t.Fatalf("default tier: defect=%q proposedBy=%q confidence=%q, want %q/message/medium",
				row.DefectID, row.ProposedBy, row.Confidence, out.DefectID)
		}
	})
	t.Run("the ordered list: the first hit records proposed_by", func(t *testing.T) {
		e := newEnv(t)
		e.setPolicy(t, "p1", `{"enabled":["plugin:beta"],"suggest":["plugin:beta","message"]}`)
		e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		e.seedResultFull(t, "r2", "c2", "failed", msg, traceB)
		e.poll(t)
		row := e.openFingerprintSuggestion(t)
		if row.DefectID != out.DefectID || row.ProposedBy != "plugin:beta" {
			t.Fatalf("plugin:beta must propose first: defect=%q proposedBy=%q, want %q/plugin:beta",
				row.DefectID, row.ProposedBy, out.DefectID)
		}
		// the order flipped: the message tier proposes first
		e.setPolicy(t, "p1", `{"enabled":["plugin:beta"],"suggest":["message","plugin:beta"]}`)
		e.seedResultFull(t, "r3", "c3", "failed", msg, traceA+"\n    at Deep.root (r.ts:1)")
		e.poll(t)
		row3 := e.openFingerprintSuggestion(t)
		if row3.ProposedBy != FPTypeMessage {
			t.Fatalf("flipped order must propose via message, got %q", row3.ProposedBy)
		}
	})
	t.Run("an explicitly empty suggest list turns the tier off", func(t *testing.T) {
		e := newEnv(t)
		e.setPolicy(t, "p1", `{"enabled":["plugin:beta"],"suggest":[]}`)
		e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		if _, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", ""); err != nil {
			t.Fatal(err)
		}
		e.seedResultFull(t, "r2", "c2", "failed", msg, traceB)
		e.poll(t)
		row := e.openFingerprintSuggestion(t)
		if row == nil {
			t.Fatal("the miss still mints its row")
		}
		if row.DefectID != "" || row.Confidence != "" || row.ProposedBy != "" {
			t.Fatalf("the opt-out must leave the row unmarked: %+v", row)
		}
	})
}

// TestDeclaredFallbackUnderAsyncPrimary — the park-rule counterpart:
// while the async primary's producer is unavailable, matching falls to
// the DECLARED builtin fallback (a named type), not the hardcoded
// legacy derivation — and with none declared the derivation holds
// (today's law, byte-identical).
func TestDeclaredFallbackUnderAsyncPrimary(t *testing.T) {
	ctx := context.Background()
	conquestMsg := "GET https://api.conquest.example/v2/payments/declined returned 402"
	nsTrace := func(test string) string {
		return "at Fixture." + test + " (conquest_spec.ts:11)\n" +
			"at ShopTests." + test + " (shop.spec.ts:42)\n" +
			"at raise chain.gateway (gw.go:3)\n" +
			"at raise chain.payments (pay.go:88)\n" +
			"at raise chain.retry (retry.go:12)"
	}

	t.Run("the declared fallback keeps matching alive under the async primary", func(t *testing.T) {
		e := newTypedEnv(t)
		// no hook attached: plugin:missing is well-formed async with no
		// producer — the primary is unavailable by construction
		e.setPolicy(t, "p1", `{"primary":"bottom"}`)
		e.seedResultFull(t, "r1", "c1", "failed", conquestMsg, nsTrace("testA"))
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		e.setPolicy(t, "p1", `{"primary":"plugin:missing","fallback":"bottom"}`)
		e.seedResultFull(t, "r2", "c2", "failed", conquestMsg, nsTrace("testB")) // shares the raise chain, differs on top
		e.poll(t)
		if got := e.resultDefect(t, "r2"); got != out.DefectID {
			t.Fatalf("the declared bottom fallback must attach the variant to %s, got %q", out.DefectID, got)
		}
		// and the minted miss rows speak the fallback type
		if row := e.openFingerprintSuggestion(t); row != nil && row.FpType != FPTypeBottom {
			t.Fatalf("the miss row must key under the declared fallback type, got %q", row.FpType)
		}
	})
	t.Run("no declared fallback: the legacy derivation holds (today's law)", func(t *testing.T) {
		e := newTypedEnv(t)
		e.setPolicy(t, "p1", `{"primary":"bottom"}`)
		e.seedResultFull(t, "r1", "c1", "failed", conquestMsg, nsTrace("testA"))
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		if _, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", ""); err != nil {
			t.Fatal(err)
		}
		// primary async, no fallback: the derivation resolves top (the
		// default anchor) — the per-test variant does NOT attach
		e.setPolicy(t, "p1", `{"primary":"plugin:missing"}`)
		e.seedResultFull(t, "r2", "c2", "failed", conquestMsg, nsTrace("testB"))
		e.poll(t)
		if got := e.resultDefect(t, "r2"); got != "" {
			t.Fatalf("the derivation fallback must stay top (no attach), got %q", got)
		}
	})
}

// TestPolicyFlipEquivalence — the landed flip test (typed_fingerprints
// _test.go's TestMatchTypeFlipMatchesWithoutBackfill), re-spelled
// through the DETECTION dialect: a primary flip changes MATCHING only;
// storage is untouched; the same shape's next failure attaches through
// the flipped type's claim; and the dialects interoperate (a flip back
// through the legacy spelling).
func TestPolicyFlipEquivalence(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()

	msg := "boom policy flip"
	trace := "at Flip.Code.first (f.ts:1)\nat Flip.Code.second (f.ts:2)\nat Flip.Code.third (f.ts:3)\nat Flip.Code.root (f.ts:4)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	before := e.factsOf(t, "r1")
	if before[FPTypeTop] == before[FPTypeBottom] {
		t.Fatal("the fixture must differ across anchors")
	}

	// THE FLIP through the detection dialect: primary top -> bottom.
	e.setPolicy(t, "p1", `{"primary":"bottom"}`)

	// storage untouched: the earlier facts are byte-identical
	if after := e.factsOf(t, "r1"); !mapEq(after, before) {
		t.Fatalf("the flip must not rewrite stored facts: %v -> %v", before, after)
	}

	// matching moved: the same shape's next failure attaches to the SAME
	// defect through the bottom-type claim — no backfill, no over-split.
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.resultDefect(t, "r2"); got != out.DefectID {
		t.Fatalf("post-flip attach = %s, want %s (the every-type claim answers under bottom)", got, out.DefectID)
	}
	if rows := e.openFingerprintSuggestion(t); rows != nil {
		t.Fatalf("the flip must not re-mint a suggestion for a claimed shape, got %s", rows.ID)
	}

	// and the flip BACK through the legacy spelling: the dialects are one
	// field, the claims answer under top again
	e.setPolicy(t, "p1", `{"match_type":"top"}`)
	e.seedResultFull(t, "r3", "c3", "failed", msg, trace)
	e.poll(t)
	if got := e.resultDefect(t, "r3"); got != out.DefectID {
		t.Fatalf("legacy flip-back attach = %s, want %s", got, out.DefectID)
	}
}

// activeFloorOf answers one project's ACTIVE sync set under the
// service's resolved policy — the owner's active-set ruling made the
// landed five-type expectations DYNAMIC (the default floor is [top,
// bottom] + the message backbone; the case windows only where opted
// in, the selector's own windows by the coherence law).
func activeFloorOf(t *testing.T, svc *Service, project string) []string {
	t.Helper()
	return svc.activeSyncTypes(svc.fpCfgFor(context.Background(), svc.db.Read, project))
}

// --- the active-set ruling (the owner, 2026-11-21, verbatim) --------------------
//
// "All 4 should be available, but per default only top and bottom
// should be active. If someone wants he can change that (as deploy
// config, or in the global/space/project config. But we dont need
// all fours if not needed usually."

func TestActiveSetDefaultAndOptIn(t *testing.T) {
	msg := "expected 'OK' got 'DECLINED'"
	trace := "at ShopTests.checkout (shop.spec.ts:42)"

	t.Run("the default active set seeds top+bottom+message, not the case windows", func(t *testing.T) {
		e := newTypedEnv(t)
		e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
		e.poll(t)
		facts := e.factsOf(t, "r1")
		for _, ty := range []string{FPTypeTop, FPTypeBottom, FPTypeMessage} {
			if facts[ty] == "" {
				t.Fatalf("the default active set must seed %s, got %v", ty, facts)
			}
		}
		for _, ty := range []string{FPTypeCaseTop, FPTypeCaseBottom} {
			if facts[ty] != "" {
				t.Fatalf("the case windows are OPT-IN — %s must not seed by default (the storage win)", ty)
			}
		}
	})

	t.Run("enabling the case windows opts their facts in (the flip (d): without touching the active ones)", func(t *testing.T) {
		e := newTypedEnv(t)
		e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
		e.poll(t)
		before := e.factsOf(t, "r1")
		// the flip: opt the case windows in on the project plane
		e.setPolicy(t, "p1", `{"enabled":["top","bottom","case_top","case_bottom"]}`)
		e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
		e.poll(t)
		after2 := e.factsOf(t, "r2")
		if after2[FPTypeCaseTop] == "" || after2[FPTypeCaseBottom] == "" {
			t.Fatalf("the opted-in case windows must seed, got %v", after2)
		}
		// the EARLIER result keeps its stored facts verbatim (frozen) —
		// the seed job heals the history, storage never rewrites
		if !mapEq(e.factsOf(t, "r1"), before) {
			t.Fatal("the opt-in must not rewrite the earlier result's stored facts")
		}
	})

	t.Run("the boot/deploy plane carries the default (the env spelling)", func(t *testing.T) {
		t.Setenv("TESTORAMA_TRIAGE_FP_ACTIVE", "top,bottom,case_top")
		s, err := LoadSettings("")
		if err != nil {
			t.Fatal(err)
		}
		if len(s.Fingerprint.ActiveTypes) != 3 || s.Fingerprint.ActiveTypes[2] != FPTypeCaseTop {
			t.Fatalf("the deploy active set = %v, want [top bottom case_top]", s.Fingerprint.ActiveTypes)
		}
		t.Setenv("TESTORAMA_TRIAGE_FP_ACTIVE", "message")
		if _, err := LoadSettings(""); err == nil {
			t.Fatal("message is always-on, not a deploy knob — the load must refuse")
		}
		t.Setenv("TESTORAMA_TRIAGE_FP_ACTIVE", "top,top")
		if _, err := LoadSettings(""); err == nil {
			t.Fatal("a duplicated deploy entry must refuse")
		}
	})

	t.Run("the async primary outside the enabled list falls back (no silent over-split)", func(t *testing.T) {
		e := newTypedEnv(t)
		// selected but never gated on: no facts could exist — matching
		// under it would over-split, so the selection reads as
		// unavailable and the derivation answers
		e.setPolicy(t, "p1", `{"primary":"plugin:never-gated"}`)
		e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		if sg == nil || sg.FpType != FPTypeTop {
			t.Fatalf("the ungated async primary must fall back to the derivation (top), got %+v", sg)
		}
	})
}

// --- the fix round's gates (the sonnet review) ---------------------------------

// TestIdentityKnobCompositeValues — MUST-FIX 1: an ARRAY or OBJECT
// identity knob must compare without the == panic (the reviewer
// reproduced the process kill: {exclude:{type:array,x-identity:true}}
// + [a]→[b]); the change IS detected, and an unchanged value is not.
func TestIdentityKnobCompositeValues(t *testing.T) {
	arraySchema := json.RawMessage(`{
		"properties": {"exclude": {"type": "array", "items": {"type": "string"}, "x-identity": true}}
	}`)
	objectSchema := json.RawMessage(`{
		"properties": {"weights": {"type": "object", "x-identity": true,
			"additionalProperties": {"type": "number"}}}
	}`)
	t.Run("array knob: change detected, no panic", func(t *testing.T) {
		if !IdentityKnobChanged(arraySchema,
			json.RawMessage(`{"exclude":["a"]}`), json.RawMessage(`{"exclude":["b"]}`)) {
			t.Fatal("the array knob change must be detected")
		}
		if IdentityKnobChanged(arraySchema,
			json.RawMessage(`{"exclude":["a","x"]}`), json.RawMessage(`{"exclude":["a","x"]}`)) {
			t.Fatal("an unchanged array knob must not read as changed")
		}
	})
	t.Run("object knob: change detected, no panic", func(t *testing.T) {
		if !IdentityKnobChanged(objectSchema,
			json.RawMessage(`{"weights":{"a":1}}`), json.RawMessage(`{"weights":{"a":2}}`)) {
			t.Fatal("the object knob change must be detected")
		}
		if IdentityKnobChanged(objectSchema,
			json.RawMessage(`{"weights":{"a":1,"b":2}}`), json.RawMessage(`{"weights":{"b":2,"a":1}}`)) {
			// key ORDER is not a change (canonical bytes compare)
			t.Fatal("key order alone must not read as a change")
		}
	})
	t.Run("nil to array and back", func(t *testing.T) {
		if !IdentityKnobChanged(arraySchema, nil, json.RawMessage(`{"exclude":["a"]}`)) {
			t.Fatal("absent -> array is a change")
		}
		if !IdentityKnobChanged(arraySchema, json.RawMessage(`{"exclude":["a"]}`), nil) {
			t.Fatal("array -> absent is a change")
		}
	})
}

// TestGenerationBumpIdempotent — MUST-FIX 3: one knob change bumps
// exactly once however often discovery re-delivers it (a plane
// movement elsewhere or a restart before the seed unit completes).
func TestGenerationBumpIdempotent(t *testing.T) {
	e := newDPolicyEnv(t)
	registerFakes(e.svc, &fakeAsyncDetector{id: "beta", typeName: "js:g.beta", role: RoleSuggest, schema: fakeSchema})
	ctx := context.Background()
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1','p1',?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	old := json.RawMessage(`{"salt":"a"}`)
	next := json.RawMessage(`{"salt":"b"}`)
	// the same (old, new) delivery three times: ONE bump
	for i := 0; i < 3; i++ {
		if _, err := e.svc.BumpGenerationOnIdentityChange(ctx, "p1", "beta", old, next); err != nil {
			t.Fatal(err)
		}
	}
	gens, err := e.svc.GenerationSnapshot(ctx, "p1")
	if err != nil || gens["beta"] != 1 {
		t.Fatalf("re-delivered change must bump exactly once, got %v err=%v", gens, err)
	}
	// and a SECOND real change bumps again
	if _, err := e.svc.BumpGenerationOnIdentityChange(ctx, "p1", "beta", next, json.RawMessage(`{"salt":"c"}`)); err != nil {
		t.Fatal(err)
	}
	if gens, _ = e.svc.GenerationSnapshot(ctx, "p1"); gens["beta"] != 2 {
		t.Fatalf("a second real change must bump, got %v", gens)
	}
}

// TestGenerationSnapshotUnderscoreProject — SHOULD-FIX 5: project ids
// carry '_' and SQL LIKE treats it as a wildcard — the snapshot must
// answer only the named project's markers (prefix bounds).
func TestGenerationSnapshotUnderscoreProject(t *testing.T) {
	e := newDPolicyEnv(t)
	ctx := context.Background()
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('pro_abc','x',?),('pro_Xbc','y',?)`,
		time.Now().UnixMilli(), time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	for _, proj := range []string{"pro_abc", "pro_Xbc"} {
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, 't')
			 ON CONFLICT(name) DO UPDATE SET value = excluded.value`),
			detectionGenPrefix+proj+":beta", `{"gen":7,"configHash":"h"}`, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	got, err := e.svc.GenerationSnapshot(ctx, "pro_abc")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["beta"] != 7 {
		t.Fatalf("the snapshot must answer exactly pro_abc's marker, got %v (the LIKE wildcard leak)", got)
	}
}

// TestDetectorConfigSanitizedAtResolve — MUST-FIX 4: a detectors{}
// entry that a shape-only KV plane accepted (unregistered id, or a
// schema-failing value) drops at RESOLUTION with the warn posture —
// it never reaches a detector's Detect inline.
func TestDetectorConfigSanitizedAtResolve(t *testing.T) {
	e := newDPolicyEnv(t)
	registerFakes(e.svc, &fakeAsyncDetector{id: "beta", typeName: "js:g.beta", role: RoleSuggest, schema: fakeSchema})
	ctx := context.Background()
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1','p1',?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	// the project plane carries one GOOD and two BAD entries (written
	// raw — the orgs/liberal-seam posture a shape-only plane allows)
	e.setProjectPolicy(t, "p1", `{"detectors":{
		"beta":{"salt":"ok","limit":5},
		"ghost":{"x":1},
		"fingerprint":{"not":"a real knob"}
	}}`)
	cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	if len(cfg.Detectors) != 1 || string(cfg.Detectors["beta"]) == "" {
		t.Fatalf("the sanitize must keep exactly the schema-valid entry, got %v", cfg.Detectors)
	}
	// a wholly-bad map answers nil (the corrupt statement inherits)
	if _, err := e.d.Write.ExecContext(ctx,
		`DELETE FROM project_settings WHERE project_id = 'p1' AND key = ?`, ProjectFingerprintKey); err != nil {
		t.Fatal(err)
	}
	e.setProjectPolicy(t, "p1", `{"detectors":{"ghost":{"x":1}}}`)
	cfg = e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	if cfg.Detectors != nil {
		t.Fatalf("a wholly-bad detectors map must read as absent, got %v", cfg.Detectors)
	}
	// CROSS-PLANE EDGE (the fix round's completion of MUST-FIX 4): a
	// wholly-bad INNER map must not clobber the OUTER plane's good map
	// — the corrupt row's whole statement is untrusted, so the field
	// reads as ABSENT and the org plane's config survives (absent =
	// inherit, the partial-layer law).
	e.setOrgPolicy(t, `{"detectors":{"beta":{"salt":"org","limit":5}}}`)
	e.groupProject(t, "p1", e.space)
	cfg = e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	if len(cfg.Detectors) != 1 || !strings.Contains(string(cfg.Detectors["beta"]), "org") {
		t.Fatalf("the org plane's good map must apply, got %v", cfg.Detectors)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`DELETE FROM project_settings WHERE project_id = 'p1' AND key = ?`, ProjectFingerprintKey); err != nil {
		t.Fatal(err)
	}
	e.setProjectPolicy(t, "p1", `{"detectors":{"ghost":{"x":1}}}`)
	cfg = e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	if len(cfg.Detectors) != 1 || !strings.Contains(string(cfg.Detectors["beta"]), "org") {
		t.Fatalf("a wholly-bad inner map must inherit the org map, got %v", cfg.Detectors)
	}
	// a PARTIALLY-bad inner map still REPLACES (its good entry wins,
	// the bad entry drops): the inner plane's own statement stands for
	// what survives it.
	if _, err := e.d.Write.ExecContext(ctx,
		`DELETE FROM project_settings WHERE project_id = 'p1' AND key = ?`, ProjectFingerprintKey); err != nil {
		t.Fatal(err)
	}
	e.setProjectPolicy(t, "p1", `{"detectors":{"beta":{"salt":"proj","limit":5},"ghost":{}}}`)
	cfg = e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	if len(cfg.Detectors) != 1 || !strings.Contains(string(cfg.Detectors["beta"]), "proj") {
		t.Fatalf("the partially-bad inner map must replace with its good entry, got %v", cfg.Detectors)
	}
}

// TestFallbackWindowJoinsActiveSet — SHOULD-FIX 3: a declared
// fallback outside the spelled active set still seeds its facts (a
// dead fallback would be a silent over-split under unavailability).
func TestFallbackWindowJoinsActiveSet(t *testing.T) {
	e := newDPolicyEnv(t)
	e.setProjectPolicy(t, "p1", `{"enabled":["top"],"fallback":"bottom","primary":"plugin:x"}`)
	cfg := e.svc.fpCfgFor(context.Background(), e.d.Read, "p1")
	active := e.svc.activeSyncTypes(cfg)
	if !containsString(active, FPTypeBottom) {
		t.Fatalf("the declared fallback's window must seed: active=%v", active)
	}
	if containsString(active, FPTypeCaseTop) || containsString(active, FPTypeCaseBottom) {
		t.Fatalf("the unopted case windows must stay off: %v", active)
	}
}

// TestLegacyPluginTypesReplacesAsyncOnly — SHOULD-FIX 2: cross-layer
// interop — a LEGACY plugin_types on the inner plane replaces the
// outer detection dialect's ASYNC list while the spelled WINDOWS
// inherit (one list per dialect-half, list-replaces on both).
func TestLegacyPluginTypesReplacesAsyncOnly(t *testing.T) {
	e := newDPolicyEnv(t)
	e.setOrgPolicy(t, `{"primary":"bottom","enabled":["bottom","plugin:one"]}`)
	e.setProjectPolicy(t, "p1", `{"plugin_types":["plugin:two"]}`) // legacy dialect, inner plane
	e.groupProject(t, "p1", e.space)
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1','p1',?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	cfg := e.svc.fpCfgFor(context.Background(), e.d.Read, "p1")
	if len(cfg.PluginTypes) != 1 || cfg.PluginTypes[0] != "plugin:two" {
		t.Fatalf("the legacy plugin_types must REPLACE the outer async list, got %v", cfg.PluginTypes)
	}
	if len(cfg.ActiveTypes) != 1 || cfg.ActiveTypes[0] != FPTypeBottom {
		t.Fatalf("the outer plane's spelled windows must inherit, got %v", cfg.ActiveTypes)
	}
	if cfg.MatchType != FPTypeBottom {
		t.Fatalf("the outer primary must inherit, got %q", cfg.MatchType)
	}
}
