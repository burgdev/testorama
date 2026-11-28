package triage

// customs_kind.go — THE CUSTOMS KIND (openspec add-detector-plugin-
// protocol, design section 7, RULING R9): the tier-0 custom-pattern
// pass as the detector platform's VIEW and PROVENANCE, never a second
// matcher. Custom patterns are routing rules (owned by the archived
// add-custom-patterns: custom_matcher.go, matcher.go, overrides.go,
// retriage.go) evaluated BEFORE the computed ladder; the platform wires
// AROUND that pass. This file holds exactly three things and nothing
// that evaluates:
//
//   - DetectorKindOf: the provenance vocabulary `builtin | plugin | js |
//     custom` over every real match_source, link_kind and proposed_by
//     value the tree can write;
//   - CustomsKindDescriptor: the kind's descriptor in the plugin wire's
//     descriptor shape, its active count and highest priority taken from
//     the EXISTING ListCustomPatterns read (no new active predicate, no
//     SQL of the kind's own);
//   - no regex, no matcher construction, no cache, no ordering, no link
//     write and no call into the customs pass (the allow-list AST test
//     pins it: customs_kind_test.go).
//
// NO DELEGATING RESOLVE (review item 8): nothing in production would
// call it — resolveMatchTx calls customPassTx directly and stays
// read-only — so "the kind agrees with the pass because it calls the
// pass" could never fail, a tautology that gates nothing. If a later
// change gives the kind a production caller, a delegating adapter may
// return with that caller as its proof; not here.

import (
	"context"
	"strings"
)

// DetectorKind is the platform's provenance vocabulary: WHO matched a
// failure — a builtin window (computed or the declared fallback), a
// plugin detector, a script detector, or a tier-0 custom pattern.
type DetectorKind string

// The four kinds, and the NAMED DEFAULT an unrecognized provenance maps
// to. The vocabulary is closed (section 13); an unknown value is
// treated as the builtin kind — the only honest default for a defect
// the platform itself computed — and the table test pins the mapping.
const (
	DetectorKindBuiltin DetectorKind = "builtin"
	DetectorKindPlugin  DetectorKind = "plugin"
	DetectorKindJS      DetectorKind = "js"
	DetectorKindCustom  DetectorKind = "custom"
	DetectorKindDefault              = DetectorKindBuiltin
)

// proposedByCustom is the tier-0 confirm gate's proposer marker (the
// value matchResultTx writes on a custom's suggestion; matcher.go and
// service.go compare the same literal).
const proposedByCustom = "custom"

// DetectorKindOf maps a defect's or a suggestion's provenance — its
// match_source, its occurrence link_kind and its proposed_by — to ONE
// kind. The custom evidence is read first (a tier-0 pattern routed or
// proposed the shape: proposed_by 'custom', a supplement custom's
// custom-kind link, or a replace custom's target set match_source
// 'override'), then the async producers' prefixes (a plugin: or js:
// suggest type proposed the candidate), else the builtin kind —
// 'computed', 'fallback' (the declared builtin fallback) and any
// unrecognized value alike (the named default).
//
//	match_source  : computed | override | fallback
//	link_kind     : match | manual | custom
//	proposed_by   : '' | message | plugin:<slug> | js:<g|s|p>.<slug> | custom
func DetectorKindOf(matchSource, linkKind, proposedBy string) DetectorKind {
	switch {
	case proposedBy == proposedByCustom, linkKind == LinkCustom, matchSource == MatchOverride:
		return DetectorKindCustom
	case strings.HasPrefix(proposedBy, FPTypePluginPrefix):
		return DetectorKindPlugin
	case strings.HasPrefix(proposedBy, JSTypePrefix):
		return DetectorKindJS
	}
	return DetectorKindDefault
}

// The customs kind's descriptor identity (design 7.2): id custom-patterns,
// kind custom, evaluation host (the server evaluates the kind itself —
// no out-of-process producer ever serves detector.detect for it).
const (
	CustomsKindID         = "custom-patterns"
	CustomsKindEvaluation = "host"
)

// CustomsKindDescriptor is the tier-0 customs kind in the plugin wire's
// descriptor shape (the candidates read's `tier0` object, design section
// 6): the SAME shape a plugin's detector.describe returns, so the one
// detector list is uniform across kinds. The field names are the
// client's (web/src/api/types.ts Tier0Descriptor).
type CustomsKindDescriptor struct {
	// ID is "custom-patterns".
	ID string `json:"id"`
	// Kind is "custom".
	Kind DetectorKind `json:"kind"`
	// Evaluation is "host": the server evaluates the kind itself.
	Evaluation string `json:"evaluation"`
	// Types is ALWAYS empty: a custom pattern is never a policy type —
	// never in enabled[], never a primary, never a suggest entry; tier-0
	// states that customs run first and outrank the chain.
	Types []string `json:"types"`
	// Active is the project's active custom pattern count.
	Active int `json:"active"`
	// HighestPriority is the highest priority among the active patterns
	// (0 when none is active).
	HighestPriority int `json:"highestPriority"`
}

// CustomsKindDescriptor answers the customs kind's descriptor for one
// project: the active count and the highest priority counted and maxed
// over the EXISTING ListCustomPatterns read (whose rows carry Active
// and Priority — review item 8: no new active predicate, no SQL here).
// A project that does not exist answers ListCustomPatterns' own 404.
func (s *Service) CustomsKindDescriptor(ctx context.Context, project string) (*CustomsKindDescriptor, error) {
	rows, err := s.ListCustomPatterns(ctx, project)
	if err != nil {
		return nil, err
	}
	active, highest := 0, 0
	for _, p := range rows {
		if !p.Active {
			continue
		}
		active++
		if active == 1 || p.Priority > highest {
			highest = p.Priority
		}
	}
	return &CustomsKindDescriptor{
		ID:              CustomsKindID,
		Kind:            DetectorKindCustom,
		Evaluation:      CustomsKindEvaluation,
		Types:           []string{},
		Active:          active,
		HighestPriority: highest,
	}, nil
}
