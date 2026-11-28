package triage

// detector_config.go — the per-detector settings surface (openspec
// add-detection-policy, task 2): the registry-aware half of the policy
// validation. The shape checks (dialects, vocabularies, key forms)
// live in fpolicy.go's parse and are mirrored on the query plane's KV
// write; THIS file answers what only the registry can:
//
//   - THE ROLE LAW (the registry's Types answer): a primary the
//     registry knows as a suggest-role type is refused on validated
//     writes (and skipped-with-warn at resolution, fpCfgFor) — the
//     message identity proposes, it never attaches; a suggest entry
//     the registry knows as a primary-role type is refused for the
//     same reason read backwards (the four windows are attach tiers,
//     they do not belong in a suggestion list).
//   - THE CONFIG SCHEMA LAW: a detectors{} entry must name a REGISTERED
//     detector and its value must satisfy the detector's ConfigSchema
//     (JSON Schema, draft 2020-12; nil schema = the detector declares
//     no surface — only null/{} accepted). The values ride the policy
//     planes and reach Detect INLINE per batch (stateless).
//   - THE X-IDENTITY LAW (the recompute precedent): a knob whose
//     schema is annotated "x-identity": true is IDENTITY-AFFECTING —
//     changing it changes what the detector's hashes MEAN, so the
//     stored facts speak the old identity while new failures hash the
//     new one (the flip law, per-detector). The write path bumps the
//     detector's generation marker (the marker row names the
//     obligation; the bounded seed job re-derives under the new
//     config; the full per-fact fp_gen re-key is the plugin/JS slices'
//     machinery — the umbrella's fix 3).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/plugin"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// ValidateDetectionPolicy runs the registry-aware checks over one
// stored layer's parsed policy (the validated write path — the
// instance-plane write today; the read path skips corrupt fields with
// the fpPlaneWarn posture instead). Shape bounds have already passed
// (ValidateFingerprintPolicy); this answers the role law and the
// ConfigSchema law.
func (s *Service) ValidateDetectionPolicy(p FingerprintPolicy) error {
	for _, sel := range []string{p.Primary, p.MatchType} {
		if sel == "" {
			continue
		}
		if s.detectors.TypeRole(sel) == RoleSuggest {
			return fmt.Errorf("%s %q names a suggest-role type — a primary must be attach-eligible (the role law)",
				policyFieldFor(sel, p), sel)
		}
	}
	for _, st := range p.Suggest {
		if role := s.detectors.TypeRole(st); role == RolePrimary {
			return fmt.Errorf("suggest entry %q names a primary-role (attach-eligible) type — the suggest list is routing hints only", st)
		}
	}
	return s.validateDetectorConfigs(p.Detectors)
}

// policyFieldFor names which spelling a selector rode (the honest
// error names the field the caller actually wrote).
func policyFieldFor(sel string, p FingerprintPolicy) string {
	if p.Primary == sel {
		return "primary"
	}
	return "match_type"
}

// validateDetectorConfigs checks the detectors map against the
// registry: every key must name a registered detector; the value must
// satisfy its ConfigSchema (nil schema accepts only null / {}). The
// first failing entry names the error (the write path's honest 400).
func (s *Service) validateDetectorConfigs(detectors map[string]json.RawMessage) error {
	if len(detectors) == 0 {
		return nil
	}
	keys := make([]string, 0, len(detectors))
	for id := range detectors {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	for _, id := range keys {
		if err := s.checkDetectorConfig(id, detectors[id]); err != nil {
			return err
		}
	}
	return nil
}

// checkDetectorConfig validates ONE detectors{} entry: the id must
// name a registered detector, the value must satisfy its ConfigSchema
// (nil schema accepts only null / {}). The shared engine of the write
// path's 400 and the resolver's sanitize (fix round MUST-FIX 4: the
// project/space/org KV planes validate shape only — the registry's
// answer happens HERE at read time so a bad entry never reaches
// Detect inline).
//
// THE DERIVED KEY (add-detector-plugin-protocol, design 2.2): a plugin
// detector's config lives under `p-` + 16 hex — a one-way label no
// detector id matches. The key resolves through the describe snapshot's
// table: a DESCRIBED detector's value validates against its described
// configSchema (an invalid config is a 400 at save); a detector whose
// describe has not answered (no schema known) accepts the value by
// grammar alone — the grouping step re-validates once known (design
// 2.2's config-invalid path); a key with NO snapshot entry (its plugin
// removed) validates by grammar alone and stays INERT (kept, never sent
// anywhere), like a removed type's name.
func (s *Service) checkDetectorConfig(id string, raw json.RawMessage) error {
	d, ok := s.detectors.Detector(id)
	if !ok {
		if reg, resolved := s.pluginDetectorByKey(id); resolved {
			return s.checkPluginDetectorConfig(reg, raw)
		}
		if isPluginConfigKey(id) {
			return checkInertPluginConfig(raw)
		}
		return fmt.Errorf("detectors entry %q names no registered detector (registered: %s)",
			id, s.detectors.registeredDetectorIDs())
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil // absent config: the detector's defaults
	}
	schema := d.ConfigSchema()
	if len(schema) == 0 {
		// a nil-schema detector declares no configurable surface:
		// only the null/{} absence is accepted
		var obj map[string]any
		if err := json.Unmarshal(raw, &obj); err != nil || len(obj) != 0 {
			return fmt.Errorf("detector %q declares no config schema — detectors.%s accepts only null or {}", id, id)
		}
		return nil
	}
	if err := s.validateAgainstSchema(d.ID(), schema, raw); err != nil {
		return fmt.Errorf("detectors.%s: %v", id, err)
	}
	return nil
}

// pluginConfigKeyRe pins the derived policy key's shape (design 2.2):
// p- plus 16 lowercase hex characters — inside the detectors{} grammar
// ([a-z0-9-], max 64), so fpolicy.go's shape check accepts it unedited.
var pluginConfigKeyRe = regexp.MustCompile(`^p-[0-9a-f]{16}$`)

// isPluginConfigKey answers whether a detectors{} key speaks the plugin
// detectors' derived-key namespace.
func isPluginConfigKey(id string) bool { return pluginConfigKeyRe.MatchString(id) }

// pluginDetectorByKey resolves a derived key back to its detector
// through the CURRENT describe snapshot's table (the host's own
// DetectorConfigKey derivation; a colliding loser is not resolvable).
func (s *Service) pluginDetectorByKey(key string) (plugin.DetectorRegistration, bool) {
	snap := s.pluginSnapshotFresh()
	if snap == nil {
		return plugin.DetectorRegistration{}, false
	}
	return snap.ByConfigKey(key)
}

// checkPluginDetectorConfig validates one plugin detector's config
// against the schema the HOST compiled (design section 10, ONE COMPILE:
// the describe's own hermetic, bounded compile, reused, never a second
// one): a described schema validates (the 400 names the violation); a
// described detector with NO schema accepts only null / {} (the builtin
// rule, the wire sends {}); an undescribed detector accepts by grammar
// alone. A described schema with no compiled value at hand cannot be
// validated here and is refused honestly (the second compile is gone).
// THE VERDICT CACHE: keyed by (producer, generation, config hash), so
// the save path and the per-group gate validate a config once.
func (s *Service) checkPluginDetectorConfig(reg plugin.DetectorRegistration, raw json.RawMessage) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil // absent config: the detector's defaults
	}
	if !reg.Described {
		return checkInertPluginConfig(raw)
	}
	schema := reg.Desc.ConfigSchema
	if len(schema) == 0 || string(schema) == "null" {
		var obj map[string]any
		if err := json.Unmarshal(raw, &obj); err != nil || len(obj) != 0 {
			return fmt.Errorf("plugin detector %s declares no config schema: detectors.%s accepts only null or {}", reg.ProducerID, reg.ConfigKey)
		}
		return nil
	}
	typ := reg.ProducerID
	for _, t := range reg.Desc.Types {
		typ = t.Name
		break
	}
	if err := s.pluginConfigVerdict(reg, raw); err != nil {
		if errors.Is(err, errPluginConfigValidationTimeout) {
			// THE BOUND's refusal stands ALONE in the 400 (no key or
			// producer prefix): it is the sentence an operator reads
			return fmt.Errorf("The config for %s %w. Simplify it or ask the plugin author to.", typ, err)
		}
		return fmt.Errorf("detectors.%s (plugin detector %s): %v", reg.ConfigKey, reg.ProducerID, err)
	}
	return nil
}

// pluginVerdictKey / the cache bound. The verdict of one config under
// one (producer, generation): an operator's distinct bad values are
// few; the map is cleared when it would grow past the bound.
type pluginVerdictKey struct{ producer, generation, cfgHash string }

const pluginVerdictCacheMax = 1024

// pluginConfigVerdict answers the cached verdict of one config against
// the detector's HOST-compiled schema, computing it (under the
// validation-time bound) on the first sight.
func (s *Service) pluginConfigVerdict(reg plugin.DetectorRegistration, raw json.RawMessage) error {
	key := pluginVerdictKey{producer: reg.ProducerID, generation: reg.Desc.Generation, cfgHash: canonicalConfigHash(raw)}
	s.pluginMu.Lock()
	if v, ok := s.pluginVerdicts[key]; ok {
		s.pluginMu.Unlock()
		return v
	}
	s.pluginMu.Unlock()
	var err error
	if reg.Compiled == nil {
		err = fmt.Errorf("config schema unavailable, the host compiled none for this describe; non-empty config refused (see the server log)")
	} else {
		err = validateCompiledBounded(reg.Compiled, raw)
	}
	s.pluginMu.Lock()
	if s.pluginVerdicts == nil || len(s.pluginVerdicts) >= pluginVerdictCacheMax {
		s.pluginVerdicts = map[pluginVerdictKey]error{}
	}
	s.pluginVerdicts[key] = err
	s.pluginMu.Unlock()
	return err
}

// checkInertPluginConfig is the grammar-alone law: the value must be
// valid JSON (an object, the shape the wire carries); nothing else is
// known about it, so nothing else is refused.
func checkInertPluginConfig(raw json.RawMessage) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return fmt.Errorf("plugin detector config is not a JSON object: %v", err)
	}
	return nil
}

// sanitizedDetectorConfigs answers the entries of one plane's
// detectors map that pass the registry's validation — the bad ones
// drop with a rate-limited warn (the fpPlaneWarn posture: matching
// never 500s on a bad row; the schema-breaking entry a shape-only KV
// plane accepted never reaches a detector's Detect inline — fix
// round MUST-FIX 4). A wholly-bad map answers nil (inherit the next
// plane: the corrupt row's whole statement is untrusted).
func (s *Service) sanitizedDetectorConfigs(plane string, detectors map[string]json.RawMessage) map[string]json.RawMessage {
	if len(detectors) == 0 {
		return detectors
	}
	out := make(map[string]json.RawMessage, len(detectors))
	for id, raw := range detectors {
		if isPluginConfigKey(id) {
			// THE EXEMPTION (add-detector-plugin-protocol, design 2.2's
			// RULING): a derived key (p- plus 16 hex) is checked for
			// GRAMMAR ONLY here, never against its described schema. THE
			// INVARIANT: the wire is reachable only through
			// pluginDetectGroup (plugindetector.go), whose config gate
			// validates every config before any call, from the consumer,
			// the seed and the park re-ask alike, so no invalid config can
			// be sent; the save path (checkDetectorConfig) still refuses
			// one with a 400. Sanitizing a schema-failing plugin value here
			// would drop it silently and leave the detector running on its
			// defaults while the policy read still shows the stored value;
			// kept, the gate refuses the group instead (error, detail
			// config-invalid, nothing sent) and the results park where an
			// operator sees why.
			if err := checkInertPluginConfig(raw); err != nil {
				s.fpPlaneWarn(plane, "detection policy: detectors entry ignored (not a JSON object)",
					"detector", id, "err", err.Error())
				continue
			}
			out[id] = raw
			continue
		}
		if err := s.checkDetectorConfig(id, raw); err != nil {
			s.fpPlaneWarn(plane, "detection policy: detectors entry ignored (unregistered or schema-failing)",
				"detector", id, "err", err.Error())
			continue
		}
		out[id] = raw
	}
	if len(out) == 0 {
		return nil // a wholly-bad map reads as absent: the next plane inherits
	}
	return out
}

// registeredDetectorIDs renders the registry's ids for error messages.
func (s *DetectorRegistry) registeredDetectorIDs() string {
	ids := make([]string, 0)
	for _, d := range s.Detectors() {
		ids = append(ids, d.ID())
	}
	return strings.Join(ids, " | ")
}

// schemaCache holds one detector's compiled ConfigSchema (compile once
// per detector — the registry set is fixed at boot; the plugin/JS
// slices' dynamic registrations invalidate on Register).
type schemaCache struct {
	mu    sync.Mutex
	entry map[string]*jsonschema.Schema
}

// compiledSchema answers the detector's ConfigSchema compiled (once);
// nil when the detector declares no schema. A compile failure of a
// REGISTERED detector's schema is the detector's own bug: validation
// degrades to refusing every non-empty config for it (never a panic —
// a bad schema must not take down writes).
// compiledSchema answers the BUILTIN detector's ConfigSchema compiled
// (once); nil when the detector declares no schema. A compile failure of
// a registered builtin's schema is the detector's own bug: validation
// degrades to refusing every non-empty config for it (never a panic — a
// bad schema must not take down writes). The builtins' schemas are the
// host's own text; a PLUGIN detector's schema is never compiled here
// (design section 10, ONE COMPILE: the host's compile is reused through
// the snapshot's Compiled, checkPluginDetectorConfig).
func (s *Service) compiledSchema(detectorID string, schema json.RawMessage) *jsonschema.Schema {
	if len(schema) == 0 {
		return nil
	}
	s.schemaMu.Lock()
	defer s.schemaMu.Unlock()
	if s.schemas == nil {
		s.schemas = map[string]*jsonschema.Schema{}
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema))
	if err != nil {
		s.schemas[detectorID] = nil // poison marker: refuse below
		return nil
	}
	c := jsonschema.NewCompiler()
	url := "urn:testorama:detector:" + detectorID + ":schema"
	if err := c.AddResource(url, doc); err != nil {
		s.schemas[detectorID] = nil
		return nil
	}
	compiled, err := c.Compile(url)
	if err != nil {
		s.log.Warn("detection policy: detector config schema failed to compile — non-empty configs are refused until it is fixed",
			"detector", detectorID, "err", err.Error())
		s.schemas[detectorID] = nil
		return nil
	}
	s.schemas[detectorID] = compiled
	return compiled
}

// validateAgainstSchema checks one config value against one detector's
// compiled ConfigSchema.
func (s *Service) validateAgainstSchema(detectorID string, schema json.RawMessage, raw json.RawMessage) error {
	compiled := s.compiledSchema(detectorID, schema)
	if compiled == nil {
		// the schema failed to compile (or the detector is
		// poison-marked): the honest refusal, never a silent pass
		return fmt.Errorf("config schema unavailable — non-empty config refused (see the server log)")
	}
	return s.validateInstance(compiled, raw)
}

// validateInstance checks one config value against one compiled schema.
func (s *Service) validateInstance(compiled *jsonschema.Schema, raw json.RawMessage) error {
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("not valid JSON: %v", err)
	}
	if err := compiled.Validate(inst); err != nil {
		return fmt.Errorf("config does not satisfy the detector's schema: %v", err)
	}
	return nil
}

// --- the x-identity law ---------------------------------------------------------

// IdentityKnobs walks a ConfigSchema and answers the identity-affecting
// knob paths — every property annotated "x-identity": true (recursively
// through properties / additionalProperties / items, so a nested knob
// reports its dotted path). The annotation is the knob-change-equals-
// recompute contract: the settings UI renders it as "changing this
// regroups defects", and the write path treats a changed annotated
// knob as a generation flip (the recompute precedent).
func IdentityKnobs(schema json.RawMessage) []string {
	if len(schema) == 0 {
		return nil
	}
	var doc any
	if err := json.Unmarshal(schema, &doc); err != nil {
		return nil
	}
	var out []string
	var walk func(node any, prefix string)
	walk = func(node any, prefix string) {
		obj, ok := node.(map[string]any)
		if !ok {
			return
		}
		if id, ok := obj["x-identity"].(bool); ok && id && prefix != "" {
			out = append(out, prefix)
		}
		if props, ok := obj["properties"].(map[string]any); ok {
			keys := make([]string, 0, len(props))
			for k := range props {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				p := k
				if prefix != "" {
					p = prefix + "." + k
				}
				walk(props[k], p)
			}
		}
		if ap, ok := obj["additionalProperties"].(map[string]any); ok {
			walk(ap, prefix+".*")
		}
		if items, ok := obj["items"].(map[string]any); ok {
			walk(items, prefix+".*")
		}
	}
	walk(doc, "")
	return out
}

// identityKnobSet answers the schema's annotated paths as a set.
func identityKnobSet(schema json.RawMessage) map[string]bool {
	knobs := IdentityKnobs(schema)
	if len(knobs) == 0 {
		return nil
	}
	out := make(map[string]bool, len(knobs))
	for _, k := range knobs {
		out[k] = true
	}
	return out
}

// IdentityKnobChanged answers whether old and new configs DIFFER on an
// identity-affecting knob of the given schema (both may be nil/empty —
// absent reads as the detector's defaults). Non-annotated knobs may
// differ freely (they tune, they never re-key).
func IdentityKnobChanged(schema json.RawMessage, oldCfg, newCfg json.RawMessage) bool {
	knobs := identityKnobSet(schema)
	if len(knobs) == 0 {
		return false
	}
	return diffOnPaths(knobs, oldCfg, newCfg)
}

// diffOnPaths answers whether two config objects differ on any of the
// given dotted paths ("*" matches any map key / array index — the
// walker's additionalProperties/items spelling).
func diffOnPaths(paths map[string]bool, oldRaw, newRaw json.RawMessage) bool {
	var oldV, newV any
	_ = json.Unmarshal(oldRaw, &oldV)
	_ = json.Unmarshal(newRaw, &newV)
	for p := range paths {
		if !pathValuesEqual(pathValue(oldV, p), pathValue(newV, p)) {
			return true
		}
	}
	return false
}

// pathValuesEqual compares two walked knob values WITHOUT the ==
// panic: an interface holding an uncomparable array or map panics on
// !=, and the consumer sweep is this comparison's caller — a schema
// annotating an array or object knob (fix round MUST-FIX 1: the
// reviewer reproduced {exclude:{type:array,x-identity:true}} +
// [a]→[b] killing the process) must never take the process down.
// Values compare by canonical JSON bytes (encoding/json sorts map
// keys, so the bytes are deterministic), falling back to
// reflect.DeepEqual when marshaling cannot serve.
func pathValuesEqual(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil // nils compare directly (both scalars)
	}
	ab, aerr := json.Marshal(a)
	bb, berr := json.Marshal(b)
	if aerr != nil || berr != nil {
		return reflect.DeepEqual(a, b)
	}
	return bytes.Equal(ab, bb)
}

// pathValue answers the node at one dotted path (nil when absent;
// "*" matches any child). Values compare through pathValuesEqual
// (canonical bytes — arrays and objects are legal knob values and
// never panic); the "*" branch answers a presence fingerprint
// (children of maps/arrays never equal across shapes on the leaf
// walks).
func pathValue(node any, path string) any {
	cur := node
	for _, seg := range strings.Split(path, ".") {
		if cur == nil {
			return nil
		}
		if seg == "*" {
			// any-child: answer a presence fingerprint (children of
			// maps/arrays never equal across shapes on the leaf walks)
			switch v := cur.(type) {
			case map[string]any:
				return fmt.Sprintf("map:%d", len(v))
			case []any:
				return fmt.Sprintf("arr:%d", len(v))
			default:
				return v
			}
		}
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = obj[seg]
	}
	return cur
}

// --- the generation markers ----------------------------------------------------

// The generation marker row: settings name
// triage.detection.gen:<project>:<detector> -> {"gen":N,"configHash":"…"}.
// Bumped when a policy write CHANGES an x-identity-annotated knob of
// the detector's config (the recompute precedent: the marker's
// existence is the obligation, the seed job and the admin recompute
// complete it). The marker is per PROJECT even for space/org/instance
// plane writes — facts and defects live per project, so the identity
// flip's effect is per project (the resolution fans the plane out).
const detectionGenPrefix = "triage.detection.gen:"

type detectionGenMarker struct {
	Generation int64  `json:"gen"`
	ConfigHash string `json:"configHash"`
}

// detectorConfigHash answers the stable hash of one detector's config
// ("" for absent — the defaults).
func detectorConfigHash(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	sum := sha256.Sum256(normalizeJSON(raw))
	return hex.EncodeToString(sum[:])
}

// normalizeJSON re-marshals through the any round-trip so key order
// and whitespace never fake a config change.
func normalizeJSON(raw json.RawMessage) []byte {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return raw
	}
	out, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return out
}

// readGenMarker loads the project+detector generation marker (zero
// marker when absent).
func (s *Service) readGenMarker(ctx context.Context, project, detectorID string) detectionGenMarker {
	return s.readGenMarkerTx(ctx, s.db.Read, s.db.Rebind, project, detectorID)
}

// readGenMarkerTx is the marker read through the CALLER's querier — the
// match paths resolve inside their own transaction, so the identity a
// fact is read, parked or stored under shares that snapshot (a JS row's
// composite tag carries this marker beside the active generation's code
// hash; both must come from one read view).
func (s *Service) readGenMarkerTx(ctx context.Context, q fpQuerier, rebind func(string) string, project, detectorID string) detectionGenMarker {
	var raw string
	err := q.QueryRowContext(ctx, rebind(
		`SELECT value FROM settings WHERE name = ?`),
		detectionGenPrefix+project+":"+detectorID).Scan(&raw)
	if err != nil {
		return detectionGenMarker{}
	}
	var m detectionGenMarker
	_ = json.Unmarshal([]byte(raw), &m)
	return m
}

// BumpGenerationOnIdentityChange is the write path's x-identity law
// (the recompute precedent): when the project's RESOLVED config for
// one detector changed on an annotated knob, the generation marker
// bumps and the obligation is logged (the admin recompute completes
// the flip for stored rows; the bounded seed job re-derives the
// window's facts). Called by the policy write paths with the OLD
// resolved config captured before the write.
//
// A PLUGIN DETECTOR NEVER COMES HERE (design 2.2's configSchema bullet
// and design section 9, the docs lane's find): a plugin's generation is
// the plugin's alone — a project's config change on a plugin detector
// re-seeds and never bumps (seed_job.go's bumpGenerationFromMarker
// returns before the bump for a plugin-bridge type). This function
// resolves no plugin schema, and a derived key (`p-` + 16 hex) matches
// no registered detector, so it answers (false, nil) for one: the
// function's former plugin branch was dead for plugin types, and had it
// been reached it would have keyed the marker by the derived key while
// the plugin identity reads the marker keyed by the PRODUCER id (a
// latent mismatch). The registry path is the committed text unchanged
// (the closure the plugin branch hung on went with it).
func (s *Service) BumpGenerationOnIdentityChange(ctx context.Context, project, detectorID string, oldCfg, newCfg json.RawMessage) (bool, error) {
	d, ok := s.detectors.Detector(detectorID)
	if !ok {
		return false, nil
	}
	if !IdentityKnobChanged(d.ConfigSchema(), oldCfg, newCfg) {
		return false, nil
	}
	m := s.readGenMarker(ctx, project, detectorID)
	// IDEMPOTENCE (fix round MUST-FIX 3): the bump's callers are
	// observation-driven — the seed job's discovery re-runs on any
	// plane movement and on restarts, all before the seeding unit
	// completes and rewrites its own marker — so the SAME change can
	// arrive several times. The generation marker records the config
	// hash it bumped FOR: a call whose new config already IS the
	// marker's recorded hash is a re-delivery, never a second bump
	// (one knob change, one generation).
	if m.ConfigHash == detectorConfigHash(newCfg) {
		return false, nil
	}
	m.Generation++
	m.ConfigHash = detectorConfigHash(newCfg)
	raw, err := json.Marshal(m)
	if err != nil {
		return false, err
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET value = excluded.value,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		detectionGenPrefix+project+":"+detectorID, string(raw), nowMillis(), ActorSystem); err != nil {
		return false, err
	}
	s.log.Warn("detection policy: identity-affecting detector knob changed — the generation bumped; "+
		"stored facts speak the old identity until the recompute completes (the flip law)",
		"project", project, "detector", detectorID, "generation", m.Generation)
	return true, nil
}

// GenerationSnapshot answers the resolved per-detector generation
// markers of one project (the read surface; the policy view rides it).
// The scan uses PREFIX BOUNDS, never LIKE (fix round: project ids
// carry '_' — pro_… — and SQL LIKE treats '_' as a single-character
// wildcard, so a LIKE 'prefix:pro_abc:%' answers other projects'
// markers too; the range scan is exact and dialect-portable).
func (s *Service) GenerationSnapshot(ctx context.Context, project string) (map[string]int64, error) {
	prefix := detectionGenPrefix + project + ":"
	upper := prefix + "\U0010FFFF" // above every valid rune: the half-open range's upper bound
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT name, value FROM settings WHERE name >= ? AND name < ?`), prefix, upper)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]int64{}
	for rows.Next() {
		var name, raw string
		if err := rows.Scan(&name, &raw); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(name, prefix) {
			continue // belt to the range: never answer a foreign project's marker
		}
		var m detectionGenMarker
		_ = json.Unmarshal([]byte(raw), &m)
		out[strings.TrimPrefix(name, prefix)] = m.Generation
	}
	return out, rows.Err()
}

// --- the plugin detectors' save-time validation (design 2.2) ---------------

// pluginConfigValidateBound is the save-time validation's deadline for
// one plugin detector's config against the HOST-compiled schema. THE
// WIRE LANE'S MEASUREMENT: the validator's COMPILE of a
// reference-doubling chain is linear, but its Validate on that chain is
// EXPONENTIAL (a 22-level chain with a failing instance ran past this
// bound before the wire's expansion bound existed). The host's compile
// now refuses a schema whose expansion exceeds its bound, so a described
// schema cannot blow the validator up any more; this bound stays as the
// belt under it (a validator slower than the bound predicts, a value
// accepted by grammar alone before a describe) and a timeout REFUSES the
// save with a sentence that stands alone — an unvalidated config is
// never accepted. WHY A DEADLINE GOROUTINE HERE AND NONE AT DESCRIBE
// (host.go adds none there): the validator's call cannot be stopped, so
// at describe — once per spawn — a deadline goroutine per refused spawn
// would leak with every restart; the save path is rare and
// operator-driven, so the one abandoned validator is bounded by the
// number of such saves.
const pluginConfigValidateBound = 2 * time.Second

// errPluginConfigValidationTimeout is the bound's refusal: the caller
// answers its sentence UNPREFIXED (it must stand alone in the 400).
var errPluginConfigValidationTimeout = errors.New("could not be validated against its schema in time")

// validateCompiledBounded validates one config value against one
// HOST-compiled schema under the bound.
func validateCompiledBounded(compiled *jsonschema.Schema, raw json.RawMessage) error {
	done := make(chan error, 1)
	go func() {
		inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			done <- fmt.Errorf("not valid JSON: %v", err)
			return
		}
		if err := compiled.Validate(inst); err != nil {
			done <- fmt.Errorf("config does not satisfy the detector's schema: %v", err)
			return
		}
		done <- nil
	}()
	timer := time.NewTimer(pluginConfigValidateBound)
	defer timer.Stop() // the per-group gate validates per batch: no timer may outlive the answer
	select {
	case err := <-done:
		return err
	case <-timer.C:
		return errPluginConfigValidationTimeout
	}
}

// pluginConfigProblem is THE PER-GROUP GATE's validation (design 2.2's
// RULING: the one place a plugin config is validated before the wire).
func (s *Service) pluginConfigProblem(reg plugin.DetectorRegistration, config json.RawMessage) error {
	if len(config) == 0 || string(config) == "null" {
		return nil
	}
	return s.checkPluginDetectorConfig(reg, config)
}
