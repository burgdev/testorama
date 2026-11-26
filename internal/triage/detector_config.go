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
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"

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
func (s *Service) checkDetectorConfig(id string, raw json.RawMessage) error {
	d, ok := s.detectors.Detector(id)
	if !ok {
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
func (s *Service) compiledSchema(detectorID string, schema json.RawMessage) *jsonschema.Schema {
	if len(schema) == 0 {
		return nil
	}
	s.schemaMu.Lock()
	defer s.schemaMu.Unlock()
	if s.schemas == nil {
		s.schemas = map[string]*jsonschema.Schema{}
	}
	if c, ok := s.schemas[detectorID]; ok {
		return c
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
