package plugin

// resources.go — the capability grammar and the resource registry
// (openspec: add-plugin-platform).
//
// Every capability is `role:resource[.qualifier]`. Roles are defined by
// DELIVERY SEMANTICS, not by what the code does:
//
//	provider:*  — host-initiated request/response that SUPPLIES a
//	              capability (a format the host can convert from, a
//	              template it can render, an analytics collector).
//	hook:*      — in-line pipeline participation; can alter or VETO the
//	              pipeline and carries a fail policy.
//	observer:*  — fire-and-forget with an ack (event consumers).
//
// Resources come from ONE registry (this file): capabilities, and later
// token scopes / event topics, all name the same resource vocabulary.
// The registry is the SOURCE OF TRUTH for the generated docs
// (docs/reference/plugins.md + schemas/plugin-protocol.v1.json via
// internal/plugin/gendocs) — a drift test fails the lane gate when
// the artifacts go stale.
//
// Alpha law (owner ruling 2026-11-11: "We are in alpha and dont need
// backwards compatibility"): ONLY the canonical grammar forms are
// accepted, on the manifest and on the wire. The pre-grammar 1.0.0
// bare names (transform, import-format, …) were dropped outright —
// they never shipped outside the tree.

import (
	"fmt"
	"sort"
	"strings"
)

// Roles (delivery semantics; see file comment).
const (
	RoleProvider = "provider"
	RoleHook     = "hook"
	RoleObserver = "observer"
)

// Capability grammar names (the ONLY accepted spellings — canonical
// forms on the manifest and the wire; alpha: no compat aliases).
const (
	CapResultsFormat      = "provider:results.format"      // junit, OTR, …
	CapDefectsTemplate    = "provider:defects.template"    // advisory issue prefill
	CapAnalyticsCollector = "provider:analytics.collector" // umami/plausible
	CapResultsTransform   = "hook:results.transform"       // ingest batches
	CapRequestsGate       = "hook:requests.gate"           // allow/deny/suggest
	CapEventsObserve      = "observer:events"              // event consumers
	CapTriageDetector     = "provider:triage.detector"     // defect detection producers (plugin API 1.2.0)
	CapTriageRules        = "provider:triage.rules"        // proposed tier-0 rules (plugin API 1.3.0)
)

// Resource is one entry of the resource registry — the shared
// vocabulary capabilities (and, later, scopes and event topics) name.
type Resource struct {
	Name        string
	Description string
}

// CapabilitySpec is one registry capability: the grammar form plus the
// wire methods it gates and the plugin API minor it appeared in.
type CapabilitySpec struct {
	Role        string   // provider | hook | observer
	Resource    string   // registry resource name
	Qualifier   string   // "" | format | template | collector | transform | gate | detector | rules
	Methods     []string // wire methods the capability gates
	Since       string   // plugin API minor the capability appeared in
	Description string
}

// Grammar renders role:resource[.qualifier].
func (c CapabilitySpec) Grammar() string {
	s := c.Role + ":" + c.Resource
	if c.Qualifier != "" {
		s += "." + c.Qualifier
	}
	return s
}

// registryResources is the resource registry, declaration order stable
// (docs render it in this order; code must not rely on map iteration).
var registryResources = []Resource{
	{Name: "results", Description: "Test results: import formats that convert to native allure-results (provider), ingest-batch transforms (hook)."},
	{Name: "defects", Description: "Defects: advisory issue templates (provider); tracker adapters are a future slice-2 capability."},
	{Name: "analytics", Description: "Product analytics collectors (provider): script injection proposals and server-side event forwarding."},
	{Name: "requests", Description: "In-flight mutation gates (hook): allow/deny/suggest verdicts on triage operations."},
	{Name: "events", Description: "Server events (observer): fire-and-forget delivery with an ack (notification channels)."},
	{Name: "triage", Description: "Triage: defect detection producers (provider) and proposed tier-0 rules (provider). Plugin detectors are declared in the manifest, described at handshake and answer Keys-only detect calls (plugin API 1.2.0); a rules plugin answers its proposed rules once per spawn, each a standalone regex pair a human accepts or a project admin opts into auto-merging (plugin API 1.3.0)."},
}

// registryCapabilities is the closed capability set. Unknown grammar
// forms are rejected in the manifest (as today) and tolerated with a
// warning in the handshake (review round 1: wire-tolerant,
// manifest-strict).
var registryCapabilities = []CapabilitySpec{
	{
		Role: RoleProvider, Resource: "results", Qualifier: "format",
		Methods:     []string{MethodFormatDescribe, MethodFormatDetect, MethodFormatConvert},
		Since:       "1.1.0",
		Description: "Supplies result import formats: describe (id, display name, detection hints, priority), detect (verdict + confidence, bounded), convert (path + host-created scratch dir → native allure-results layout written to disk; small JSON summary on the wire). A format plugin speaks plugin API 1.1.0 or later: the 1.0.x id/name registration was removed at 1.3.0, and a format plugin negotiating below 1.1.0 is refused at spawn with the removal named.",
	},
	{
		Role: RoleProvider, Resource: "defects", Qualifier: "template",
		Methods:     []string{MethodIssuePrefill},
		Since:       "1.0.0",
		Description: "Advisory issue prefill (title/body/labels) for a result.",
	},
	{
		Role: RoleProvider, Resource: "analytics", Qualifier: "collector",
		Methods:     []string{MethodAnalyticsDescribe, MethodAnalyticsForwardEvent},
		Since:       "1.1.0",
		Description: "Analytics collector: describe proposes script tag + CSP origins (the host validates against the operator allowlist before widening CSP, so a plugin can never widen CSP by itself); forwardEvent sends one server-side event.",
	},
	{
		Role: RoleHook, Resource: "results", Qualifier: "transform",
		Methods:     []string{MethodTransformApply},
		Since:       "1.0.0",
		Description: "In-line ingest transform over the normalized batch (labels/metrics enrichment; may mutate, never add or drop). Carries a fail policy.",
	},
	{
		Role: RoleHook, Resource: "requests", Qualifier: "gate",
		Methods:     []string{MethodRequestEvent},
		Since:       "1.0.0",
		Description: "In-flight mutation gate: allow, deny (with reason) or suggest mutations the caller applies through the recorded pipeline.",
	},
	{
		Role: RoleObserver, Resource: "events",
		Methods:     []string{MethodEventDeliver},
		Since:       "1.0.0",
		Description: "Event consumer: one routed event per request; the ack is load-bearing (the router audits terminal refusals).",
	},
	{
		Role: RoleProvider, Resource: "triage", Qualifier: "detector",
		Methods:     []string{MethodDetectorDescribe, MethodDetectorDetect},
		Since:       "1.2.0",
		Description: "Defect detection producer: the manifest declares its detectors (detectors:, holding ids, `plugin:<slug>` types and roles, known at load time before any process speaks); describe (once per spawn) repeats each type's role and adds confidence, the formula generation, the needs and the config schema; detect answers KEYS for a batch of failures. Only the declared needs cross the wire (never a result, project, org or case id, never a stored hash); the host alone hashes. Bounded by the call budget: a progress notification never extends a detect call; three consecutive hangs, crashes or refused describes disable the plugin.",
	},
	{
		Role: RoleProvider, Resource: "triage", Qualifier: "rules",
		Methods:     []string{MethodDetectorRules},
		Since:       "1.3.0",
		Description: "Proposed tier-0 rules: detector.rules (once per spawn, after initialized) answers the plugin's proposed rules, each a stable key and a regex pair over the failure's message and trace, and nothing else — no manifest key, no name, no description (the host stores and shows neither), no target, no mode, no routing flag, no priority (a name, description, target, mode, flag or priority field is refused by its mere presence). The params are {}: no project, org, case, result or defect id crosses in either direction. A proposal is INERT: it lands per project as a waiting row a human accepts, or the project admin's opt-in merges under a fence (standalone, the confirm gate, below every human-authored rule). Structural garbage refuses the whole answer (one plugin.rules_rejected audit row per refused spawn, naming the field; the plugin keeps its other capabilities and proposes nothing that spawn); content garbage drops the entry; an empty list is a valid answer. Bounded by the call budget; no breaker counts a rules call.",
	},
}

// Resources returns the registry resources (declaration order).
func Resources() []Resource {
	out := make([]Resource, len(registryResources))
	copy(out, registryResources)
	return out
}

// Capabilities returns the registry capability specs (declaration order).
func Capabilities() []CapabilitySpec {
	out := make([]CapabilitySpec, len(registryCapabilities))
	copy(out, registryCapabilities)
	return out
}

// capabilityByGrammar resolves a canonical grammar form.
func capabilityByGrammar(s string) (CapabilitySpec, bool) {
	for _, c := range registryCapabilities {
		if c.Grammar() == s {
			return c, true
		}
	}
	return CapabilitySpec{}, false
}

// knownResource reports whether name is a registry resource.
func knownResource(name string) bool {
	for _, r := range registryResources {
		if r.Name == name {
			return true
		}
	}
	return false
}

// ValidateCapabilityString validates one declared capability against
// the registry (manifest gate: strict, canonical grammar forms ONLY —
// the pre-grammar 1.0.0 bare names were dropped in alpha and are
// refused like any other unknown capability).
func ValidateCapabilityString(s string) (canonical string, err error) {
	if _, ok := capabilityByGrammar(s); ok {
		return s, nil
	}
	if _, _, _, gerr := parseCapabilityGrammar(s); gerr == nil {
		return "", fmt.Errorf("capabilities: %q is grammar-shaped but not in the capability registry (registry: %s)", s, grammarCapabilityNames())
	}
	return "", fmt.Errorf("capabilities: %q is not a known capability (known: %s)",
		s, grammarCapabilityNames())
}

// parseCapabilityGrammar splits role:resource[.qualifier] without
// consulting the registry — the SHAPE parser (the manifest id is dotted
// reverse-DNS; capabilities are dotted after the colon; the two
// namespaces must never be confused — examples show both).
func parseCapabilityGrammar(s string) (role, resource, qualifier string, err error) {
	role, rest, ok := strings.Cut(s, ":")
	if !ok {
		return "", "", "", fmt.Errorf("capability %q: want role:resource[.qualifier]", s)
	}
	switch role {
	case RoleProvider, RoleHook, RoleObserver:
	default:
		return "", "", "", fmt.Errorf("capability %q: unknown role %q (want provider, hook or observer)", s, role)
	}
	resource, qualifier, _ = strings.Cut(rest, ".")
	if resource == "" {
		return "", "", "", fmt.Errorf("capability %q: empty resource", s)
	}
	for _, part := range []string{role, resource, qualifier} {
		if part == "" {
			continue
		}
		for _, r := range part {
			lower := r >= 'a' && r <= 'z'
			digit := r >= '0' && r <= '9'
			if !lower && !digit && r != '-' {
				return "", "", "", fmt.Errorf("capability %q: %q must be lowercase alphanumerics with dashes", s, part)
			}
		}
	}
	return role, resource, qualifier, nil
}

// grammarCapabilityNames renders the canonical capability set, sorted.
func grammarCapabilityNames() string {
	names := make([]string, 0, len(registryCapabilities))
	for _, c := range registryCapabilities {
		names = append(names, c.Grammar())
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// ResourceNames returns the registry resource names (declaration order).
func ResourceNames() []string {
	out := make([]string, 0, len(registryResources))
	for _, r := range registryResources {
		out = append(out, r.Name)
	}
	return out
}

// ValidateScopeString checks one token scope against the registry:
// grammar `resource:action` (action: read|write) plus the wildcard
// escape hatches `read:*` and `*`. The RESOURCE half must be a registry
// resource — manifest scopes tightened from shape-only to
// registry-checked (review round 1).
func ValidateScopeString(s string) error {
	if s == "" || strings.ContainsAny(s, " \t") {
		return fmt.Errorf("scopes: %q must be non-empty and space-free (e.g. %q)", s, "results:read")
	}
	if s == "*" || s == "read:*" {
		return nil
	}
	resource, action, ok := strings.Cut(s, ":")
	if !ok {
		return fmt.Errorf("scopes: %q must be resource:action (e.g. results:read), read:* or *", s)
	}
	if !knownResource(resource) {
		return fmt.Errorf("scopes: %q names resource %q which is not in the resource registry (registry: %s)", s, resource, strings.Join(ResourceNames(), ", "))
	}
	if action != "read" && action != "write" {
		return fmt.Errorf("scopes: %q action must be read or write", s)
	}
	return nil
}
