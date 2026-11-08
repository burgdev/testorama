// Milestones (openspec add-analytics-foundations, section 1): the
// entity vocabulary, the hybrid source-rule derivation engine (pure),
// and the guard-rail constants. The Opus design (add-competitive-scan
// OPINION.md Part 2) is law:
//
//   - a project's EFFECTIVE source rules walk run properties
//     (global plane first, then the project's adds; first match wins);
//   - the matched name resolves to a milestone entity by name or alias,
//     auto-materializing on first sight under the guard rails;
//   - manual assignment always wins over derivation;
//   - derivation is idempotent and safe to re-run on every property
//     write (properties arrive late: env file, executor, finish body);
//   - a run matching no rule is UNASSIGNED — first-class, never an error.
//
// The SQL half of the engine lives in internal/db (DeriveTestRunMilestone)
// so ingest (property writes) and query (Re-derive) share one walk.
package model

import (
	"fmt"
	"regexp"
	"strings"
)

// Milestone statuses (OPINION.md Part 2: "dates, status (open/released)").
// archived covers merged-away/retired entities — a merge keeps the old
// name resolving through milestone_aliases, so archived rows never fork.
const (
	MilestoneOpen     = "open"
	MilestoneReleased = "released"
	MilestoneArchived = "archived"
)

// ValidMilestoneStatus reports whether s is in the normative set.
func ValidMilestoneStatus(s string) bool {
	return s == MilestoneOpen || s == MilestoneReleased || s == MilestoneArchived
}

// Milestone kinds: 'milestone' is the release entity runs assign into;
// 'iteration' is a sprint window (starts_at/ends_at) whose membership is
// COMPUTED (created_at ∈ window) — iterations never take run assignment.
const (
	MilestoneKindMilestone = "milestone"
	MilestoneKindIteration = "iteration"
)

// ValidMilestoneKind reports whether k is in the normative set.
func ValidMilestoneKind(k string) bool {
	return k == MilestoneKindMilestone || k == MilestoneKindIteration
}

// Milestone origins: who minted the entity.
const (
	MilestoneOriginManual  = "manual"  // operator
	MilestoneOriginIngest  = "ingest"  // auto-materialize on first sight
	MilestoneOriginTracker = "tracker" // Phase B pull
)

// ValidMilestoneOrigin reports whether o is in the normative set.
func ValidMilestoneOrigin(o string) bool {
	return o == MilestoneOriginManual || o == MilestoneOriginIngest || o == MilestoneOriginTracker
}

// TestRun assignment sources: 'source' = rule-derived (rewritten by
// derivation and Re-derive), 'manual' = operator (always wins).
const (
	TestRunMilestoneSourceDerived = "source"
	TestRunMilestoneSourceManual  = "manual"
)

// MilestoneAutoCreateCap is the default guard rail on auto-created OPEN
// milestones with origin=ingest per project (OPINION.md: "default 100").
// Beyond the cap the run stays unassigned and the outcome carries the
// warning — never an ingest failure.
const MilestoneAutoCreateCap = 100

// MilestoneAutoCreateSetting is the project_settings key for the
// auto/tracker_only/off setting.
const MilestoneAutoCreateSetting = "milestones.auto_create"

// Milestone auto-create modes (OPINION.md Part 2, tracker-governed
// projects):
//   - auto:         derive + auto-materialize unknown names (the default)
//   - tracker_only: derive, but link only to names already pulled from
//     the tracker (never create)
//   - off:          no derivation at all — runs stay unassigned until a
//     manual assignment
const (
	MilestoneAutoCreateAuto        = "auto"
	MilestoneAutoCreateTrackerOnly = "tracker_only"
	MilestoneAutoCreateOff         = "off"
)

// DefaultMilestoneAutoCreate is the absent-row default.
const DefaultMilestoneAutoCreate = MilestoneAutoCreateAuto

// ValidMilestoneAutoCreate reports whether s is a valid setting value.
func ValidMilestoneAutoCreate(s string) bool {
	return s == MilestoneAutoCreateAuto || s == MilestoneAutoCreateTrackerOnly || s == MilestoneAutoCreateOff
}

// MilestoneNameMax bounds a milestone name (entity names are UI-listed,
// not content — 256 keeps lists sane while allowing full version strings).
const MilestoneNameMax = 256

// ValidMilestoneName guards the name shape: non-empty after trim, within
// the bound, no control characters.
func ValidMilestoneName(name string) bool {
	n := strings.TrimSpace(name)
	if n == "" || len(n) > MilestoneNameMax {
		return false
	}
	for _, r := range n {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// Milestone is the release/sprint entity.
type Milestone struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`   // milestone | iteration
	Status      string `json:"status"` // open | released | archived
	Origin      string `json:"origin"` // manual | ingest | tracker
	TrackerRef  string `json:"trackerRef,omitempty"`
	StartsAt    int64  `json:"startsAt,omitempty"`
	EndsAt      int64  `json:"endsAt,omitempty"`
	ReleasedAt  int64  `json:"releasedAt,omitempty"`
	Description string `json:"description,omitempty"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
	UpdatedBy   string `json:"updatedBy,omitempty"`
}

// MilestoneSourceRule is one source rule (stored in milestone_sources,
// both planes). Kind is the kind an auto-materialized entity gets.
type MilestoneSourceRule struct {
	Name         string `json:"name"`
	PropertyKey  string `json:"propertyKey"`
	KeyPattern   string `json:"keyPattern"`   // "" = whole value; g1 if groups
	NameTemplate string `json:"nameTemplate"` // "" = the extracted name
	Kind         string `json:"kind"`         // milestone | iteration
	Enabled      bool   `json:"enabled"`
	Position     int    `json:"position"`
}

// DefaultMilestoneSourceRule is the out-of-the-box world (OPINION.md: "Out
// of the box there is exactly one source rule, `milestone` → whole
// value"): the dedicated property, whole value, no pattern. Seeded in
// CODE (like DefaultRequirementExtractionConfig / DefaultLabelKinds) —
// the effective list is empty only until an operator adds rules, and this
// rule fills that default; an explicit rule list REPLACES it.
func DefaultMilestoneSourceRule() MilestoneSourceRule {
	return MilestoneSourceRule{
		Name: "milestone", PropertyKey: "milestone",
		Kind: MilestoneKindMilestone, Enabled: true, Position: 0,
	}
}

// MilestoneKeyPatternMax bounds a stored key_pattern (the requirement-
// sources guard rail: pattern length is the ReDoS surface — Go's RE2
// engine is linear-time by construction, so the bound is belt+braces
// against absurd patterns, not a backtracking defense).
const MilestoneKeyPatternMax = 512

// MilestoneNameTemplateMax bounds a stored name_template.
const MilestoneNameTemplateMax = 256

// ValidMilestonePropertyKey guards the rule's property key: a RUN
// property only. Labels are result-level and can hold many values per
// run — the label.* / label: addressing shapes are refused here (the
// adversarial "label-as-source refusal").
func ValidMilestonePropertyKey(key string) bool {
	k := strings.TrimSpace(key)
	if k == "" || len(k) > 128 {
		return false
	}
	lower := strings.ToLower(k)
	if strings.HasPrefix(lower, "label.") || strings.HasPrefix(lower, "label:") {
		return false
	}
	for _, c := range k {
		if !(c == '-' || c == '_' || c == '.' || (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

// ValidateMilestoneSourceRule runs every stored-shape guard on one rule
// (shared by the CRUD surface and the settings import). The pattern must
// COMPILE (and be bounded); a rule that cannot compile is refused loudly,
// never silently degraded.
func ValidateMilestoneSourceRule(r MilestoneSourceRule) error {
	if !ValidMilestonePropertyKey(r.PropertyKey) {
		return fmt.Errorf("property_key %q is not a run property key (labels are result-level and multi-valued; dotted run-property keys are fine)", r.PropertyKey)
	}
	if p := strings.TrimSpace(r.KeyPattern); p != "" {
		if len(p) > MilestoneKeyPatternMax {
			return fmt.Errorf("key_pattern longer than %d chars", MilestoneKeyPatternMax)
		}
		if _, err := regexp.Compile(p); err != nil {
			return fmt.Errorf("key_pattern does not compile: %w", err)
		}
	}
	if t := strings.TrimSpace(r.NameTemplate); t != "" {
		if len(t) > MilestoneNameTemplateMax {
			return fmt.Errorf("name_template longer than %d chars", MilestoneNameTemplateMax)
		}
		if err := ValidateGroupNameTemplate(t); err != nil {
			return fmt.Errorf("name_template: %w", err)
		}
	}
	if r.Kind != "" && !ValidMilestoneKind(r.Kind) {
		return fmt.Errorf("kind %q is not one of milestone|iteration", r.Kind)
	}
	return nil
}

// --- the pure derivation core -------------------------------------------------
//
// ResolveMilestoneName walks the effective rule list and the run's
// properties and answers the milestone NAME the rules derive, if any.
//
// Walk order: rules in the given order (the effective walk — global
// plane first, then project adds, each by (position, name, id); the
// caller supplies that order), first rule that matches wins. Within one
// key, the value precedence is api > ci > executor > transform:<id> >
// file (OPINION.md Part 2); the FIRST-seen source tier wins ties inside
// a tier (a single (testrun, key, source) row exists per source).
//
// A rule matches when the key has any property row and the value matches
// the pattern (no pattern: any non-empty value). The name is group 1 if
// the pattern has groups, else the whole match (requirement_sources
// semantics), rendered through the name_template ({g0} = whole match,
// {g1..} = groups) when one is set.

// propSourceRank orders property sources for value precedence.
func propSourceRank(source string) int {
	switch {
	case source == "api":
		return 0
	case source == "ci":
		return 1
	case source == "executor":
		return 2
	case strings.HasPrefix(source, "transform:"):
		return 3
	default: // file and anything unknown
		return 4
	}
}

// winningPropValues reduces the run's properties to ONE value per key
// (the precedence law). Later calls with equal rank never displace an
// earlier winner (deterministic under map iteration).
func winningPropValues(props []Property) map[string]string {
	best := map[string]int{}
	out := map[string]string{}
	for _, p := range props {
		v := strings.TrimSpace(p.Value)
		if v == "" {
			continue
		}
		rank := propSourceRank(p.Source)
		if prev, ok := best[p.Key]; !ok || rank < prev {
			best[p.Key] = rank
			out[p.Key] = v
		}
	}
	return out
}

// MilestoneDerivation is one rule's resolution against one run.
type MilestoneDerivation struct {
	RuleName string // the matching rule's name ("" = no rule matched)
	Name     string // the derived milestone name
	Kind     string // the rule's kind (materialization default)
}

// ResolveMilestoneName is the pure core (see the block comment above).
// rules is the EFFECTIVE walk order; props the run's property rows.
func ResolveMilestoneName(rules []MilestoneSourceRule, props []Property) (MilestoneDerivation, bool) {
	values := winningPropValues(props)
	for _, r := range rules {
		if !r.Enabled {
			continue
		}
		v, ok := values[r.PropertyKey]
		if !ok {
			continue
		}
		pattern := strings.TrimSpace(r.KeyPattern)
		if pattern == "" {
			name := v
			if t := strings.TrimSpace(r.NameTemplate); t != "" {
				name = RenderGroupNameTemplate(t, []string{v})
			}
			if !ValidMilestoneName(name) {
				continue // a rule that yields an invalid name does not match
			}
			return MilestoneDerivation{RuleName: r.Name, Name: strings.TrimSpace(name), Kind: r.Kind}, true
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			continue // a stored pattern that stopped compiling degrades to skip — loud at CRUD time
		}
		m := re.FindStringSubmatch(v)
		if m == nil {
			continue
		}
		name := m[0]
		if len(m) > 1 {
			name = m[1]
		}
		if t := strings.TrimSpace(r.NameTemplate); t != "" {
			name = RenderGroupNameTemplate(t, m)
		}
		if !ValidMilestoneName(name) {
			continue
		}
		return MilestoneDerivation{RuleName: r.Name, Name: strings.TrimSpace(name), Kind: r.Kind}, true
	}
	return MilestoneDerivation{}, false
}

// RenderGroupNameTemplate substitutes {g0} (whole match), {g1}.. (capture
// groups) into the template. Unknown or out-of-range groups render as
// the EMPTY string — a typo'd group must never leak braces into a stored
// milestone name — and the grammar is intentionally the {gN} subset (no
// filters, no other namespaces): names are data, not prose.
func RenderGroupNameTemplate(tpl string, groups []string) string {
	var b strings.Builder
	for i := 0; i < len(tpl); i++ {
		if tpl[i] != '{' {
			b.WriteByte(tpl[i])
			continue
		}
		j := strings.IndexByte(tpl[i:], '}')
		if j < 0 {
			b.WriteByte(tpl[i])
			continue
		}
		token := tpl[i+1 : i+j]
		if len(token) >= 2 && token[0] == 'g' && token[1] >= '0' && token[1] <= '9' {
			n := 0
			for _, c := range token[1:] {
				if c < '0' || c > '9' {
					n = -1
					break
				}
				n = n*10 + int(c-'0')
			}
			if n >= 0 {
				if n < len(groups) {
					b.WriteString(groups[n])
				}
				i += j
				continue
			}
		}
		b.WriteString(tpl[i : i+j+1]) // not a group token: literal
		i += j
	}
	return b.String()
}

// ValidateGroupNameTemplate accepts only {gN} tokens and literal text.
func ValidateGroupNameTemplate(tpl string) error {
	for i := 0; i < len(tpl); i++ {
		if tpl[i] != '{' {
			continue
		}
		j := strings.IndexByte(tpl[i:], '}')
		if j < 0 {
			return fmt.Errorf("unterminated '{' at offset %d", i)
		}
		token := tpl[i+1 : i+j]
		ok := len(token) >= 2 && token[0] == 'g'
		if ok {
			for _, c := range token[1:] {
				if c < '0' || c > '9' {
					ok = false
					break
				}
			}
		}
		if !ok {
			return fmt.Errorf("token %q is not a group var ({g0} = whole match, {g1..} = groups)", "{"+token+"}")
		}
		i += j
	}
	return nil
}

// Milestone events — names in the canonical registry style; defined here
// (not internal/events) to keep this change zero-touch on the shared
// registry file (the requirements-change discipline).
const (
	EventMilestoneCreated   = "milestone.created"
	EventMilestoneUpdated   = "milestone.updated"
	EventMilestoneDeleted   = "milestone.deleted"
	EventMilestoneMerged    = "milestone.merged"
	EventMilestoneAssigned  = "milestone.assigned"  // manual assignment (source=manual)
	EventMilestoneCleared   = "milestone.cleared"   // manual clear
	EventMilestoneReDerived = "milestone.rederived" // the audited Re-derive job
)
