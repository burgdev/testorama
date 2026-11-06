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
// (docs/reference/plugin-protocol.md + schemas/plugin-protocol.v1.json
// via internal/plugin/gendocs) — a drift test fails the lane gate when
// the artifacts go stale.
//
// BARE NAMES (the 1.0.0 vocabulary: transform, import-format, …) alias
// their canonical grammar forms and are accepted on the wire and in
// manifests for TWO protocol minors (removed at 1.3.0 — the deprecation
// law): a 1.1 host normalizes them at every boundary. The alias map and
// the removal version are part of the contract, not an implementation
// detail.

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

// Capability grammar names (canonical forms). These are what the host
// speaks and what new plugins SHOULD declare.
const (
	CapResultsFormat      = "provider:results.format"      // junit, OTR, …
	CapDefectsTemplate    = "provider:defects.template"    // advisory issue prefill
	CapAnalyticsCollector = "provider:analytics.collector" // umami/plausible
	CapResultsTransform   = "hook:results.transform"       // ingest batches
	CapRequestsGate       = "hook:requests.gate"           // allow/deny/suggest
	CapEventsObserve      = "observer:events"              // event consumers
)

// Bare 1.0.0 capability names and their canonical aliases. Accepted on
// the manifest and in the handshake while the negotiated plugin API is
// below BareAliasRemovedIn; CanonicalCapability resolves them.
const (
	CapTransform       = "transform"          // → hook:results.transform
	CapImportFormat    = "import-format"      // → provider:results.format
	CapIssueTemplate   = "issue-template"     // → provider:defects.template
	CapRequestEvent    = "request-event"      // → hook:requests.gate
	CapEvents          = "events"             // → observer:events
	CapAnalyticsBare   = "analytics-provider" // → provider:analytics.collector
	BareAliasRemovedIn = "1.3.0"              // aliases die at this protocol minor
)

// bareAliases maps a 1.0.0 bare name to its canonical grammar form.
var bareAliases = map[string]string{
	CapTransform:     CapResultsTransform,
	CapImportFormat:  CapResultsFormat,
	CapIssueTemplate: CapDefectsTemplate,
	CapRequestEvent:  CapRequestsGate,
	CapEvents:        CapEventsObserve,
	CapAnalyticsBare: CapAnalyticsCollector,
}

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
	Qualifier   string   // "" | format | template | collector | transform | gate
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
		Description: "Supplies result import formats: describe (id, display name, detection hints, priority), detect (verdict + confidence, bounded), convert (path + host-created scratch dir → native allure-results layout written to disk; small JSON summary on the wire). Replaces importFormats.list (deprecated).",
	},
	{
		Role: RoleProvider, Resource: "defects", Qualifier: "template",
		Methods:     []string{MethodIssuePrefill},
		Since:       "1.0.0",
		Description: "Advisory issue prefill (title/body/labels) for a result. Bare alias since 1.0.0: issue-template.",
	},
	{
		Role: RoleProvider, Resource: "analytics", Qualifier: "collector",
		Methods:     []string{MethodAnalyticsDescribe, MethodAnalyticsForwardEvent},
		Since:       "1.1.0",
		Description: "Analytics collector: describe proposes script tag + CSP origins (the host validates against the operator allowlist before widening CSP — a plugin can never widen CSP by itself); forwardEvent sends one server-side event. Bare alias since 1.1.0: analytics-provider.",
	},
	{
		Role: RoleHook, Resource: "results", Qualifier: "transform",
		Methods:     []string{MethodTransformApply},
		Since:       "1.0.0",
		Description: "In-line ingest transform over the normalized batch (labels/metrics enrichment; may mutate, never add or drop). Carries a fail policy. Bare alias since 1.0.0: transform.",
	},
	{
		Role: RoleHook, Resource: "requests", Qualifier: "gate",
		Methods:     []string{MethodRequestEvent},
		Since:       "1.0.0",
		Description: "In-flight mutation gate: allow, deny (with reason) or suggest mutations the caller applies through the recorded pipeline. Bare alias since 1.0.0: request-event.",
	},
	{
		Role: RoleObserver, Resource: "events",
		Methods:     []string{MethodEventDeliver},
		Since:       "1.0.0",
		Description: "Event consumer: one routed event per request; the ack is load-bearing (the router audits terminal refusals). Bare alias since 1.0.0: events.",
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

// CanonicalCapability normalizes one capability name: a bare 1.0.0
// alias resolves to its grammar form; a registry grammar form returns
// itself; anything else returns "" and false. Aliases are accepted only
// below BareAliasRemovedIn (apiMinor gates the check; pass the host's
// current PluginAPI for load-time validation, or the NEGOTIATED version
// for wire-time validation).
func CanonicalCapability(name string, apiMinor string) (string, bool) {
	if _, ok := capabilityByGrammar(name); ok {
		return name, true
	}
	if canonical, ok := bareAliases[name]; ok {
		if !aliasesStillValid(apiMinor) {
			return "", false
		}
		return canonical, true
	}
	return "", false
}

// aliasesStillValid reports whether bare-name aliases are still
// accepted at the given plugin API version (they are removed at
// BareAliasRemovedIn per the deprecation law).
func aliasesStillValid(api string) bool {
	v, err := parseSemver(api)
	if err != nil {
		return true // unparseable (future?): stay tolerant
	}
	rem, err := parseSemver(BareAliasRemovedIn)
	if err != nil {
		return true
	}
	return v.compare(rem) < 0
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

// ValidateCapabilityString validates one declared capability against
// the registry (manifest gate: strict). It accepts canonical grammar
// forms and (below the alias removal minor) bare 1.0.0 names.
func ValidateCapabilityString(s string, api string) (canonical string, err error) {
	if c, ok := CanonicalCapability(s, api); ok {
		return c, nil
	}
	if _, _, _, gerr := parseCapabilityGrammar(s); gerr == nil {
		return "", fmt.Errorf("capabilities: %q is grammar-shaped but not in the capability registry (registry: %s)", s, grammarCapabilityNames())
	}
	return "", fmt.Errorf("capabilities: %q is not a known capability (known: %s; bare 1.0 names are aliases, removed at plugin API %s)",
		s, grammarCapabilityNames(), BareAliasRemovedIn)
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
