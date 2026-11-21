// Package snapshot implements versioned state snapshots (openspec
// add-state-snapshots): the human-entered half of the database — settings,
// pattern rules, case windows, defects + links, mutes, saved filters,
// plugin state, template variables, API-managed run link templates —
// serialized to JSON and stored in the same blob store as
// results, so the DB is recreatable from storage alone.
//
// Layout (the meta/ namespace is owned by this package; GC only sweeps
// blobs/ and raw/ prefixes, so snapshots are retention-immune):
//
//	meta/{project}/state-v{n}.json     one immutable snapshot per version
//	meta/{project}/state-latest.json   pointer: version + content hash
//
// Sections deliberately EXCLUDE keys/users/sessions/identities/audit_log/
// event_outbox/jobs and every raw/derived results table: keys are hashed
// secrets (never leave), users/sessions are re-provisioned, and results
// rebuild via re-ingest + `admin reconcile --repair`. Secrets are excluded
// by construction — the settings section reads only secret = 0 rows and a
// secret-exclusion test pins the whole document.
//
// Every snapshot carries schema_version; import upgrades older snapshots
// through a v1→vN transformer chain (the config-side twin of API
// versioning) and hard-errors on future versions.
package snapshot

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Kind tags every snapshot document (import rejects other kinds).
const Kind = "testorama-state"

// CurrentSchemaVersion is the snapshot schema this binary writes and
// understands. Bump it when a section changes shape and add a transformer
// to DefaultTransformers (index i upgrades v(i+1) → v(i+2)).
const CurrentSchemaVersion = 1

// Size caps: a section over its cap fails the export with an explicit
// truncation error — a snapshot must never be silently incomplete (the DR
// restore would quietly lose rows). Caps are fields on the Serializer so
// tests can lower them; these are the production defaults.
const (
	MaxFilters = 1000
	MaxDefects = 50000
	// MaxHidden bounds the hidden-flags section (add-deletion-hiding):
	// hidden DECISIONS across runs + results + cases. A project hiding
	// more than this is deletion-heavy beyond a state snapshot's remit —
	// purge (the DELETE lane) is the right tool there.
	MaxHidden = 50000
)

// Snapshot is one serialized project state document.
type Snapshot struct {
	Kind          string   `json:"kind"`
	SchemaVersion int      `json:"schema_version"`
	Project       string   `json:"project"`
	CreatedAt     int64    `json:"created_at"` // unix ms
	Sections      Sections `json:"sections"`
}

// Sections is the section inventory. Order is the serialization order —
// keep stable across versions for diffable snapshots (new sections
// append at the end; absent sections deserialize as empty and import as
// a no-op, so older snapshots keep working unchanged).
type Sections struct {
	Settings    SettingsSection    `json:"settings"`
	Patterns    PatternsSection    `json:"patterns"`
	Windows     WindowsSection     `json:"windows"`
	Defects     DefectsSection     `json:"defects"`
	Mutes       MutesSection       `json:"mutes"`
	Filters     FiltersSection     `json:"filters"`
	PluginState PluginStateSection `json:"plugin_state"`
	// Config-plane additions (add-link-templates): global, config-sized
	// tables — no cap needed (see MaxFilters/MaxDefects for the sized ones).
	TemplateVars  TemplateVarsSection  `json:"template_vars"`
	LinkTemplates LinkTemplatesSection `json:"link_templates"`
	// Link types (add-defect-typed-links): the org-wide registry the
	// typed external-link surfaces group by — global, config-sized, and
	// upsert-only on import (the builtin issue row never deletes).
	LinkTypes LinkTypesSection `json:"link_types"`
	// Tracker integrations (add-tracker-integrations): the API-managed
	// tracker definitions (global, config-sized; the trackers.yaml layer
	// deploys with the config dir and keeps winning — secrets never in the
	// DB, so never here) and the per-project defect↔issue mappings.
	Trackers      TrackersSection      `json:"trackers"`
	TrackerIssues TrackerIssuesSection `json:"tracker_issues"`
	// Hidden flags (add-deletion-hiding) — DECISION state, the whole
	// point of this section: hidden entities must survive a rebuild
	// (fresh DB → migrate → re-ingest raw → import snapshot → reconcile
	// re-applies the flags and re-derives counters; ids are deterministic
	// so the replay lands on identical rows). Purge-marked rows ride
	// along — a snapshot taken before the GC pass keeps the delete intent.
	Hidden HiddenSection `json:"hidden"`
}

// HiddenSection carries the hidden-flag decisions across the three
// granularities. It is the FULL truth for its project: import clears
// hidden state not present here (a state restore, not a merge).
type HiddenSection struct {
	Runs    []HiddenRow `json:"runs"`
	Results []HiddenRow `json:"results"`
	Cases   []HiddenRow `json:"cases"`
}

// HiddenRow is one hidden-entity decision (deterministic entity id + the
// five flag columns; hidden_at anchors the purge grace window).
type HiddenRow struct {
	ID           string `json:"id"`
	HiddenBy     string `json:"hidden_by,omitempty"`
	HiddenAt     int64  `json:"hidden_at"`
	HiddenReason string `json:"hidden_reason,omitempty"`
	Purge        bool   `json:"purge"`
}

// SettingsSection carries non-secret runtime settings rows (secret rows
// are excluded at read time — never serialized, never restored).
type SettingsSection struct {
	Rows []SettingRow `json:"rows"`
}

// SettingRow mirrors one settings row (secret flag deliberately absent:
// imports always write secret = 0).
type SettingRow struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	UpdatedAt int64  `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`
}

// PatternsSection records the project's resolved attachment pattern rules
// (ops.RetentionView — first-match keep/purge_after rules). The rules
// deploy with the config dir (projects/<id>.yaml); the snapshot carries
// them for DR audit and future restore tooling, not for re-import.
type PatternsSection struct {
	Rules []PatternRule `json:"rules"`
}

// PatternRule is the wire shape of one ops pattern rule.
type PatternRule struct {
	Pattern        string `json:"pattern"` // "attachment:*.mp4" | "type:video/*" | "case:login.*" | bare glob
	Keep           bool   `json:"keep"`
	PurgeAfterDays int    `json:"purge_after_days,omitempty"`
}

// WindowsSection is the project's case-layer trailing window override
// (case_window_config). Set = a row exists.
type WindowsSection struct {
	Set            bool `json:"set"`
	WindowTestruns int  `json:"window_testruns,omitempty"`
	WindowDays     int  `json:"window_days,omitempty"`
}

// DefectsSection carries defects with their N:M case links and scopes.
// Occurrences/last_occurrence_at are matcher-maintained counters — they
// ride along as informational and re-converge via re-ingest after a DR
// restore. Occurrence ROWS (defect_occurrences) are derived and excluded.
type DefectsSection struct {
	Defects []DefectRow      `json:"defects"`
	Links   []DefectLinkRow  `json:"links"`
	Scopes  []DefectScopeRow `json:"scopes"`
}

// DefectRow mirrors one defects row (all post-00006 columns).
type DefectRow struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	State            string `json:"state"`
	Category         string `json:"category"`
	CreatedBy        string `json:"created_by"`
	CreatedAt        int64  `json:"created_at"`
	UpdatedAt        int64  `json:"updated_at"`
	Fingerprint      string `json:"fingerprint,omitempty"`
	Message          string `json:"message,omitempty"`
	FixedAt          *int64 `json:"fixed_at,omitempty"`
	VerifiedAt       *int64 `json:"verified_at,omitempty"`
	Occurrences      int64  `json:"occurrences,omitempty"`
	LastOccurrenceAt *int64 `json:"last_occurrence_at,omitempty"`
}

// DefectLinkRow is one N:M defect↔case link.
type DefectLinkRow struct {
	DefectID  string `json:"defect_id"`
	CaseID    string `json:"case_id"`
	CreatedAt int64  `json:"created_at"`
}

// DefectScopeRow is one defect link-suggestion scope.
type DefectScopeRow struct {
	ID         string `json:"id"`
	DefectID   string `json:"defect_id"`
	ScopeType  string `json:"scope_type"`
	ScopeValue string `json:"scope_value"`
}

// MutesSection carries manual + defect-driven mutes (lift history lives in
// the triage action log — a delete deletes the row, so absent rows are
// simply absent).
type MutesSection struct {
	Mutes []MuteRow `json:"mutes"`
}

// MuteRow mirrors one mutes row.
type MuteRow struct {
	ID        string `json:"id"`
	CaseID    string `json:"case_id"`
	Scope     string `json:"scope,omitempty"`
	Reason    string `json:"reason,omitempty"`
	DefectID  string `json:"defect_id,omitempty"`
	CreatedBy string `json:"created_by,omitempty"`
	Until     *int64 `json:"until,omitempty"`
	CreatedAt int64  `json:"created_at"`
}

// FiltersSection carries saved filters (upserted by stable id on import).
type FiltersSection struct {
	Filters []FilterRow `json:"filters"`
}

// FilterRow mirrors one saved_filters row.
type FilterRow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Filter      string `json:"filter"`
	Description string `json:"description,omitempty"`
	Favorite    bool   `json:"favorite,omitempty"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

// PluginStateSection carries the plugin key/value state plane.
type PluginStateSection struct {
	Entries []PluginStateRow `json:"entries"`
}

// PluginStateRow mirrors one plugin_state row.
type PluginStateRow struct {
	Plugin    string `json:"plugin"`
	Key       string `json:"key"`
	Value     string `json:"value"`
	UpdatedAt int64  `json:"updated_at"`
}

// TemplateVarsSection carries the EDITABLE {var.*} rows. The locked half
// is deployment-owned config (TESTORAMA_VARS_FILE / TESTORAMA_VAR_*) and
// never lives in the DB, so it is never snapshotted — restoring into a
// deployment that pins a name leaves the pinned value winning, which is
// exactly the deployment-owns semantics. Global table, config-sized —
// no cap.
type TemplateVarsSection struct {
	Vars []TemplateVarRow `json:"vars"`
}

// TemplateVarRow mirrors one template_vars row.
type TemplateVarRow struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	UpdatedAt   int64  `json:"updated_at"`
	UpdatedBy   string `json:"updated_by"`
}

// LinkTemplatesSection carries the API-managed run link templates. The
// links.yaml layer deploys with the config dir (a deployment artifact,
// backed up with the files — see the DR how-to) and is not DB state; it
// keeps winning over same-named restored rows. Global table,
// config-sized — no cap.
type LinkTemplatesSection struct {
	Links []LinkTemplateRow `json:"links"`
}

// LinkTypesSection carries the org-wide typed-link registry
// (add-defect-typed-links): the link_types table the external-link
// surfaces group by. Import is UPSERT-ONLY by design — restored rows
// relabel/reshape, but no import path deletes (the builtin issue row
// with its state lifecycle survives every restore).
type LinkTypesSection struct {
	Types []LinkTypeRow `json:"types"`
}

// LinkTypeRow mirrors one link_types row.
type LinkTypeRow struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Icon     string `json:"icon"`
	HasState bool   `json:"has_state"`
	Builtin  bool   `json:"builtin"`
	Position int    `json:"position"`
}

// LinkTemplateRow mirrors one link_templates row.
type LinkTemplateRow struct {
	Name        string `json:"name"`
	Scope       string `json:"scope"`
	Label       string `json:"label,omitempty"`
	Icon        string `json:"icon,omitempty"`
	URLTemplate string `json:"url_template"`
	Condition   string `json:"condition,omitempty"`
	Description string `json:"description,omitempty"`
	SortOrder   int    `json:"sort_order"`
	Enabled     bool   `json:"enabled"`
}

// TrackersSection carries the API-managed tracker definitions (the
// trackers.yaml locked layer is config-dir state, not DB state — restored
// rows lose to it by name, the deployment-owns semantics). Secrets are
// excluded BY CONSTRUCTION: the table has no secret columns.
type TrackersSection struct {
	Trackers []TrackerDefRow `json:"trackers"`
}

// TrackerDefRow mirrors one trackers row.
type TrackerDefRow struct {
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	Enabled    bool              `json:"enabled"`
	BaseURL    string            `json:"base_url,omitempty"`
	Repo       string            `json:"repo,omitempty"`
	Project    string            `json:"project,omitempty"`
	Projects   []string          `json:"projects,omitempty"`
	IssueTitle string            `json:"issue_title,omitempty"`
	IssueBody  string            `json:"issue_body,omitempty"`
	CommentTpl string            `json:"comment_template,omitempty"`
	Labels     []string          `json:"labels,omitempty"`
	CreateOn   string            `json:"create_on"`
	CloseMap   map[string]string `json:"close_map,omitempty"`
	StateMap   map[string]string `json:"state_map,omitempty"`
	TimeoutMS  int               `json:"timeout_ms"`
	RatePerMin int               `json:"rate_per_min"`
}

// TrackerIssuesSection carries the per-project defect↔issue mappings (the
// link-back). Restored only when the defect AND the tracker definition
// exist — a snapshot cannot resurrect a removed tracker.
type TrackerIssuesSection struct {
	Issues []TrackerIssueRow `json:"issues"`
}

// TrackerIssueRow mirrors one tracker_issues row.
type TrackerIssueRow struct {
	ID        string `json:"id"`
	Tracker   string `json:"tracker"`
	DefectID  string `json:"defect_id"`
	IssueKey  string `json:"issue_key"`
	IssueURL  string `json:"issue_url,omitempty"`
	State     string `json:"state,omitempty"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// ContentHash is the stable content identity of a snapshot's sections
// (marshal is deterministic: struct field order). Stored in the latest
// pointer, it lets the debounced job skip no-op writes when a cheap
// fingerprint changed but the content did not.
func ContentHash(s Sections) string {
	b, err := json.Marshal(s)
	if err != nil { // Sections contains only JSON-safe types
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// ErrTooLarge is the explicit truncation error: a section exceeded its cap
// and the export MUST fail rather than ship a silently partial snapshot.
type ErrTooLarge struct {
	Section string
	Count   int
	Cap     int
}

func (e *ErrTooLarge) Error() string {
	return fmt.Sprintf("snapshot: section %q has %d rows, over the %d cap — refusing to write a silently incomplete snapshot; split the project or raise the cap", e.Section, e.Count, e.Cap)
}
