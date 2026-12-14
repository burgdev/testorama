package snapshot

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// Serializer reads the snapshot sections from the database. It is the
// single source of truth for both write lanes — the debounced job and the
// explicit export API/CLI serialize through the same code.
type Serializer struct {
	d        *db.DB
	patterns func(project string) []PatternRule // resolved config view (nil = no rules)
	standing func(ctx context.Context, project string) (*Boundary, error)
	now      func() time.Time
	maxFilt  int
	maxDef   int
	maxHid   int
}

// Boundary is a per-principal export's row-visibility boundary
// (add-user-management slice 3): RunFrag is the compiled testruns
// fragment — "(sql)" over the `l` alias — with its positional args. A
// bounded export is a VIEW: the case/run-derived sections (defects +
// links + scopes, mutes, tracker issues) ship only rows the caller's
// boundary admits, mirroring the gated list endpoints. Config-plane
// sections (settings, windows, filters, plugin state, templates,
// trackers) are human-entered project state and stay whole.
type Boundary struct {
	RunFrag string
	Args    []any
}

// SerializerOptions tunes the serializer (tests lower the caps and pin
// the clock; production uses the defaults).
type SerializerOptions struct {
	Patterns func(project string) []PatternRule
	// Standing resolves the export's boundary per request (nil = the
	// unrestricted export — the debounced job lane and bypassing
	// principals). Errors fail closed: the export refuses rather than
	// shipping an unbounded document.
	Standing   func(ctx context.Context, project string) (*Boundary, error)
	Now        func() time.Time
	MaxFilters int
	MaxDefects int
	MaxHidden  int
}

// NewSerializer binds the section readers. d must be migrated.
func NewSerializer(d *db.DB, opts SerializerOptions) *Serializer {
	s := &Serializer{d: d, patterns: opts.Patterns, standing: opts.Standing, now: opts.Now,
		maxFilt: opts.MaxFilters, maxDef: opts.MaxDefects, maxHid: opts.MaxHidden}
	if s.now == nil {
		s.now = time.Now
	}
	if s.maxFilt <= 0 {
		s.maxFilt = MaxFilters
	}
	if s.maxDef <= 0 {
		s.maxDef = MaxDefects
	}
	if s.maxHid <= 0 {
		s.maxHid = MaxHidden
	}
	return s
}

// Serialize reads every section for one project and enforces the size
// caps (an over-cap section fails the whole export — see ErrTooLarge).
// Under a Standing boundary (the per-principal export lane) the
// case/run-derived sections are gated; the boundary resolves ONCE here
// and threads through the section readers.
func (s *Serializer) Serialize(ctx context.Context, project string) (*Snapshot, error) {
	var b *Boundary
	if s.standing != nil {
		var err error
		b, err = s.standing(ctx, project)
		if err != nil {
			return nil, fmt.Errorf("snapshot: visibility boundary: %w", err)
		}
	}
	sec := Sections{}
	var err error
	if sec.Settings, err = s.readSettings(ctx); err != nil {
		return nil, err
	}
	sec.Patterns = s.readPatterns(project)
	if sec.Windows, err = s.readWindows(ctx, project); err != nil {
		return nil, err
	}
	var defectIDs map[string]bool
	if sec.Defects, defectIDs, err = s.readDefects(ctx, project, b); err != nil {
		return nil, err
	}
	if sec.Mutes, err = s.readMutes(ctx, project, b); err != nil {
		return nil, err
	}
	if sec.Filters, err = s.readFilters(ctx, project); err != nil {
		return nil, err
	}
	if sec.PluginState, err = s.readPluginState(ctx); err != nil {
		return nil, err
	}
	if sec.TemplateVars, err = s.readTemplateVars(ctx); err != nil {
		return nil, err
	}
	if sec.LinkTemplates, err = s.readLinkTemplates(ctx); err != nil {
		return nil, err
	}
	if sec.LinkTypes, err = s.readLinkTypes(ctx); err != nil {
		return nil, err
	}
	if sec.Trackers, err = s.readTrackers(ctx); err != nil {
		return nil, err
	}
	if sec.TrackerIssues, err = s.readTrackerIssues(ctx, project, b, defectIDs); err != nil {
		return nil, err
	}
	if sec.Hidden, err = s.readHidden(ctx, project); err != nil {
		return nil, err
	}
	if n := len(sec.Filters.Filters); n > s.maxFilt {
		return nil, &ErrTooLarge{Section: "filters", Count: n, Cap: s.maxFilt}
	}
	if n := len(sec.Defects.Defects); n > s.maxDef {
		return nil, &ErrTooLarge{Section: "defects", Count: n, Cap: s.maxDef}
	}
	if n := len(sec.Hidden.Runs) + len(sec.Hidden.Results) + len(sec.Hidden.Cases); n > s.maxHid {
		return nil, &ErrTooLarge{Section: "hidden", Count: n, Cap: s.maxHid}
	}
	return &Snapshot{
		Kind:          Kind,
		SchemaVersion: CurrentSchemaVersion,
		Project:       project,
		CreatedAt:     s.now().UnixMilli(),
		Sections:      sec,
	}, nil
}

// --- section readers -----------------------------------------------------------

// readSettings reads every NON-SECRET settings row. Secret rows (and the
// api_keys/users/sessions tables) are never read here — exclusion by
// construction, pinned by TestSerializeExcludesSecrets.
func (s *Serializer) readSettings(ctx context.Context) (SettingsSection, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT name, value, updated_at, updated_by FROM settings WHERE secret = 0 ORDER BY name`))
	if err != nil {
		return SettingsSection{}, fmt.Errorf("snapshot: read settings: %w", err)
	}
	defer rows.Close()
	out := SettingsSection{Rows: []SettingRow{}}
	for rows.Next() {
		var r SettingRow
		if err := rows.Scan(&r.Name, &r.Value, &r.UpdatedAt, &r.UpdatedBy); err != nil {
			return SettingsSection{}, fmt.Errorf("snapshot: scan settings: %w", err)
		}
		out.Rows = append(out.Rows, r)
	}
	return out, rows.Err()
}

func (s *Serializer) readPatterns(project string) PatternsSection {
	sec := PatternsSection{Rules: []PatternRule{}}
	if s.patterns == nil {
		return sec
	}
	for _, r := range s.patterns(project) {
		sec.Rules = append(sec.Rules, PatternRule(r))
	}
	return sec
}

func (s *Serializer) readWindows(ctx context.Context, project string) (WindowsSection, error) {
	var wt, wd int
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT window_testruns, window_days FROM case_window_config WHERE project_id = ?`), project).Scan(&wt, &wd)
	if err == sql.ErrNoRows {
		return WindowsSection{}, nil
	}
	if err != nil {
		return WindowsSection{}, fmt.Errorf("snapshot: read case window: %w", err)
	}
	return WindowsSection{Set: true, WindowTestruns: wt, WindowDays: wd}, nil
}

// visibleCaseIn renders the boundary's case-visibility subquery for a
// column holding a case id: the case appears in at least one visible
// testRun (the same rule the gated cases list uses). Args: the project,
// then the boundary fragment's own args.
func (b *Boundary) visibleCaseIn(project, col string) (string, []any) {
	return " AND " + col + " IN (SELECT r.case_id FROM test_results r JOIN testruns l ON l.id = r.testrun_id " +
		"WHERE r.project_id = ? AND " + b.RunFrag + ")", append([]any{project}, b.Args...)
}

// readDefects reads the defects section. Under a boundary a defect is
// visible iff it ties to a visible run — an occurrence in one, or a
// linked case appearing in one (the triage plane's defectTie, mirrored
// exactly so the export matches the gated defects endpoint); its links
// additionally require the linked CASE visible; scopes ride the shipped
// defect set. Returns the section and the shipped defect ids (the
// tracker-issues filter).
func (s *Serializer) readDefects(ctx context.Context, project string, b *Boundary) (DefectsSection, map[string]bool, error) {
	out := DefectsSection{Defects: []DefectRow{}, Links: []DefectLinkRow{}, Scopes: []DefectScopeRow{}}
	defQ := `
		SELECT id, title, state, category, created_by, created_at, updated_at,
		       fingerprint, message, fixed_at, verified_at, occurrences, last_occurrence_at
		FROM defects WHERE project_id = ?`
	defArgs := []any{project}
	if b != nil {
		// Mirror of the triage plane's defectTie: the boundary grammar is
		// testRun RSQL and compiles inside the EXISTS where `l` is the
		// testruns alias; the project binds ahead of the fragment's args.
		// Occurrence ties count MATCH links only (review fix 12's ruling:
		// evidence rows are not occurrences — the export must count the
		// same world the UI's counters do).
		defQ += " AND EXISTS (SELECT 1 FROM testruns l WHERE l.project_id = ? AND " + b.RunFrag +
			" AND (l.id IN (SELECT o.testrun_id FROM defect_occurrences o WHERE o.defect_id = defects.id AND o.link_kind = 'match')" +
			" OR l.id IN (SELECT r.testrun_id FROM test_results r" +
			" WHERE r.case_id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = defects.id))))"
		defArgs = append(append(defArgs, project), b.Args...)
	}
	defQ += " ORDER BY created_at, id"
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(defQ), defArgs...)
	if err != nil {
		return out, nil, fmt.Errorf("snapshot: read defects: %w", err)
	}
	defer rows.Close()
	shipped := map[string]bool{}
	for rows.Next() {
		var (
			d        DefectRow
			fixed    sql.NullInt64
			verified sql.NullInt64
			lastOcc  sql.NullInt64
		)
		if err := rows.Scan(&d.ID, &d.Title, &d.State, &d.Category, &d.CreatedBy, &d.CreatedAt,
			&d.UpdatedAt, &d.Fingerprint, &d.Message, &fixed, &verified,
			&d.Occurrences, &lastOcc); err != nil {
			return out, nil, fmt.Errorf("snapshot: scan defects: %w", err)
		}
		if fixed.Valid {
			d.FixedAt = &fixed.Int64
		}
		if verified.Valid {
			d.VerifiedAt = &verified.Int64
		}
		if lastOcc.Valid {
			d.LastOccurrenceAt = &lastOcc.Int64
		}
		out.Defects = append(out.Defects, d)
		shipped[d.ID] = true
	}
	if err := rows.Err(); err != nil {
		return out, nil, fmt.Errorf("snapshot: defects rows: %w", err)
	}
	linkQ := `
		SELECT l.defect_id, l.case_id, l.created_at
		FROM defect_links l JOIN defects d ON d.id = l.defect_id
		WHERE d.project_id = ?`
	linkArgs := []any{project}
	if b != nil {
		// NOTE: the outer alias for defect_links is `l` in the ungated
		// query — renamed to dl2 here so the boundary's `l` (testruns)
		// stays unambiguous inside the subquery. The ungated lane keeps
		// its byte-stable ORDER BY (stored snapshots diff by content).
		linkQ = `
			SELECT dl2.defect_id, dl2.case_id, dl2.created_at
			FROM defect_links dl2 JOIN defects d ON d.id = dl2.defect_id
			WHERE d.project_id = ?`
		gate, gargs := b.visibleCaseIn(project, "dl2.case_id")
		linkQ += gate
		linkQ += " ORDER BY dl2.created_at, dl2.defect_id, dl2.case_id"
		linkArgs = append(linkArgs, gargs...)
	} else {
		linkQ += " ORDER BY l.created_at, l.defect_id, l.case_id"
	}
	lrows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(linkQ), linkArgs...)
	if err != nil {
		return out, nil, fmt.Errorf("snapshot: read defect links: %w", err)
	}
	defer lrows.Close()
	for lrows.Next() {
		var l DefectLinkRow
		if err := lrows.Scan(&l.DefectID, &l.CaseID, &l.CreatedAt); err != nil {
			return out, nil, fmt.Errorf("snapshot: scan defect links: %w", err)
		}
		if b != nil && !shipped[l.DefectID] {
			continue // the defect itself is outside the boundary: its links don't ship
		}
		out.Links = append(out.Links, l)
	}
	if err := lrows.Err(); err != nil {
		return out, nil, fmt.Errorf("snapshot: defect links rows: %w", err)
	}
	srows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(`
		SELECT sc.id, sc.defect_id, sc.scope_type, sc.scope_value
		FROM defect_scopes sc JOIN defects d ON d.id = sc.defect_id
		WHERE d.project_id = ? ORDER BY sc.id`), project)
	if err != nil {
		return out, nil, fmt.Errorf("snapshot: read defect scopes: %w", err)
	}
	defer srows.Close()
	for srows.Next() {
		var sc DefectScopeRow
		if err := srows.Scan(&sc.ID, &sc.DefectID, &sc.ScopeType, &sc.ScopeValue); err != nil {
			return out, nil, fmt.Errorf("snapshot: scan defect scopes: %w", err)
		}
		if b != nil && !shipped[sc.DefectID] {
			continue // scopes ride the shipped defect set
		}
		out.Scopes = append(out.Scopes, sc)
	}
	return out, shipped, srows.Err()
}

// readMutes reads the mutes section. Under a boundary a mute ships iff
// its case is visible — a mute's case_id, reason and actor are case
// existence data.
func (s *Serializer) readMutes(ctx context.Context, project string, b *Boundary) (MutesSection, error) {
	q := `
		SELECT id, case_id, scope, reason, defect_id, created_by, until, created_at
		FROM mutes WHERE project_id = ?`
	args := []any{project}
	if b != nil {
		gate, gargs := b.visibleCaseIn(project, "case_id")
		q += gate
		args = append(args, gargs...)
	}
	q += " ORDER BY created_at, id"
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(q), args...)
	if err != nil {
		return MutesSection{}, fmt.Errorf("snapshot: read mutes: %w", err)
	}
	defer rows.Close()
	out := MutesSection{Mutes: []MuteRow{}}
	for rows.Next() {
		var (
			m     MuteRow
			until sql.NullInt64
		)
		if err := rows.Scan(&m.ID, &m.CaseID, &m.Scope, &m.Reason, &m.DefectID,
			&m.CreatedBy, &until, &m.CreatedAt); err != nil {
			return MutesSection{}, fmt.Errorf("snapshot: scan mutes: %w", err)
		}
		if until.Valid {
			m.Until = &until.Int64
		}
		out.Mutes = append(out.Mutes, m)
	}
	return out, rows.Err()
}

func (s *Serializer) readFilters(ctx context.Context, project string) (FiltersSection, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(`
		SELECT id, name, filter, description, favorite, created_at, updated_at
		FROM saved_filters WHERE project_id = ? ORDER BY created_at, id`), project)
	if err != nil {
		return FiltersSection{}, fmt.Errorf("snapshot: read filters: %w", err)
	}
	defer rows.Close()
	out := FiltersSection{Filters: []FilterRow{}}
	for rows.Next() {
		var f FilterRow
		if err := rows.Scan(&f.ID, &f.Name, &f.Filter, &f.Description, &f.Favorite,
			&f.CreatedAt, &f.UpdatedAt); err != nil {
			return FiltersSection{}, fmt.Errorf("snapshot: scan filters: %w", err)
		}
		out.Filters = append(out.Filters, f)
	}
	return out, rows.Err()
}

// readPluginState reads the whole plugin key/value plane (global table,
// shared by every project snapshot — the plugin surface owns no secrets).
func (s *Serializer) readPluginState(ctx context.Context) (PluginStateSection, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT plugin, key, value, updated_at FROM plugin_state ORDER BY plugin, key`))
	if err != nil {
		return PluginStateSection{}, fmt.Errorf("snapshot: read plugin_state: %w", err)
	}
	defer rows.Close()
	out := PluginStateSection{Entries: []PluginStateRow{}}
	for rows.Next() {
		var p PluginStateRow
		if err := rows.Scan(&p.Plugin, &p.Key, &p.Value, &p.UpdatedAt); err != nil {
			return PluginStateSection{}, fmt.Errorf("snapshot: scan plugin_state: %w", err)
		}
		out.Entries = append(out.Entries, p)
	}
	return out, rows.Err()
}

// readTemplateVars reads the editable {var.*} rows (global config table,
// shared by every project snapshot — the locked layer is env/file config
// and never in the DB).
func (s *Serializer) readTemplateVars(ctx context.Context) (TemplateVarsSection, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT name, value, COALESCE(description, ''), updated_at, COALESCE(updated_by, '')
		 FROM template_vars ORDER BY name`))
	if err != nil {
		return TemplateVarsSection{}, fmt.Errorf("snapshot: read template_vars: %w", err)
	}
	defer rows.Close()
	out := TemplateVarsSection{Vars: []TemplateVarRow{}}
	for rows.Next() {
		var v TemplateVarRow
		if err := rows.Scan(&v.Name, &v.Value, &v.Description, &v.UpdatedAt, &v.UpdatedBy); err != nil {
			return TemplateVarsSection{}, fmt.Errorf("snapshot: scan template_vars: %w", err)
		}
		out.Vars = append(out.Vars, v)
	}
	return out, rows.Err()
}

// readLinkTypes reads the org-wide link-type registry (global config
// table beside link_templates; the external-link surfaces group by it).
// SEEDS ARE NOT STATE: a registry still exactly equal to the migration
// seeds exports as an EMPTY section — every migrated DB already carries
// those rows, so shipping them would make every project-scoped snapshot
// carry "instance-global rows" the caller does not govern and trip the
// global-auth denial (the seeds add nothing a fresh DB lacks). Any edit
// — a relabel, a re-order, an added type — makes the section real and
// governed.
func (s *Serializer) readLinkTypes(ctx context.Context) (LinkTypesSection, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT key, label, COALESCE(icon, 'link'), has_state, builtin, position
		 FROM link_types ORDER BY position, key`))
	if err != nil {
		return LinkTypesSection{}, fmt.Errorf("snapshot: read link_types: %w", err)
	}
	defer rows.Close()
	out := LinkTypesSection{Types: []LinkTypeRow{}}
	for rows.Next() {
		var (
			t        LinkTypeRow
			hasState int
			builtin  int
		)
		if err := rows.Scan(&t.Key, &t.Label, &t.Icon, &hasState, &builtin, &t.Position); err != nil {
			return LinkTypesSection{}, fmt.Errorf("snapshot: scan link_types: %w", err)
		}
		t.HasState, t.Builtin = hasState != 0, builtin != 0
		out.Types = append(out.Types, t)
	}
	if err := rows.Err(); err != nil {
		return LinkTypesSection{}, err
	}
	if linkTypesEqualSeed(out.Types) {
		return LinkTypesSection{Types: []LinkTypeRow{}}, nil
	}
	return out, nil
}

// seedLinkTypes is the migration's seed registry (00035) — the shape a
// fresh database starts with (order = position order).
var seedLinkTypes = []LinkTypeRow{
	{Key: "issue", Label: "Issue", Icon: "bug", HasState: true, Builtin: true, Position: 0},
	{Key: "requirement", Label: "Requirement", Icon: "clipboard-check", HasState: false, Builtin: false, Position: 1},
	{Key: "other", Label: "Other", Icon: "link", HasState: false, Builtin: false, Position: 2},
}

func linkTypesEqualSeed(got []LinkTypeRow) bool {
	if len(got) != len(seedLinkTypes) {
		return false
	}
	for i := range got {
		if got[i] != seedLinkTypes[i] {
			return false
		}
	}
	return true
}

// readLinkTemplates reads the API-managed run link templates (global
// config table, shared by every project snapshot — the links.yaml layer
// deploys with the config dir and is not DB state).
func (s *Serializer) readLinkTemplates(ctx context.Context) (LinkTemplatesSection, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT name, scope, COALESCE(label, ''), COALESCE(icon, ''), url_template,
		        COALESCE(condition, ''), COALESCE(description, ''), sort_order, enabled
		 FROM link_templates ORDER BY name`))
	if err != nil {
		return LinkTemplatesSection{}, fmt.Errorf("snapshot: read link_templates: %w", err)
	}
	defer rows.Close()
	out := LinkTemplatesSection{Links: []LinkTemplateRow{}}
	for rows.Next() {
		var (
			l       LinkTemplateRow
			enabled int
		)
		if err := rows.Scan(&l.Name, &l.Scope, &l.Label, &l.Icon, &l.URLTemplate,
			&l.Condition, &l.Description, &l.SortOrder, &enabled); err != nil {
			return LinkTemplatesSection{}, fmt.Errorf("snapshot: scan link_templates: %w", err)
		}
		l.Enabled = enabled != 0
		out.Links = append(out.Links, l)
	}
	return out, rows.Err()
}

// readTrackers reads the API-managed tracker definitions (global config
// table, shared by every project snapshot). Secrets never live in the
// table — the section is secret-free by construction.
func (s *Serializer) readTrackers(ctx context.Context) (TrackersSection, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT name, type, enabled, base_url, repo, project, projects, issue_title, issue_body,
		        comment_tpl, labels, create_on, close_map, state_map, timeout_ms, rate_per_min
		 FROM trackers ORDER BY name`))
	if err != nil {
		return TrackersSection{}, fmt.Errorf("snapshot: read trackers: %w", err)
	}
	defer rows.Close()
	out := TrackersSection{Trackers: []TrackerDefRow{}}
	for rows.Next() {
		var (
			t                  TrackerDefRow
			enabled            int
			projects, labels   string
			closeMap, stateMap string
		)
		if err := rows.Scan(&t.Name, &t.Type, &enabled, &t.BaseURL, &t.Repo, &t.Project, &projects,
			&t.IssueTitle, &t.IssueBody, &t.CommentTpl, &labels, &t.CreateOn, &closeMap, &stateMap,
			&t.TimeoutMS, &t.RatePerMin); err != nil {
			return TrackersSection{}, fmt.Errorf("snapshot: scan trackers: %w", err)
		}
		t.Enabled = enabled != 0
		_ = json.Unmarshal([]byte(projects), &t.Projects)
		_ = json.Unmarshal([]byte(labels), &t.Labels)
		_ = json.Unmarshal([]byte(closeMap), &t.CloseMap)
		_ = json.Unmarshal([]byte(stateMap), &t.StateMap)
		out.Trackers = append(out.Trackers, t)
	}
	return out, rows.Err()
}

// readHidden loads the hidden-flag DECISIONS (add-deletion-hiding):
// config-plane state, never boundary-gated — a bounded export is a view
// of RUN-DERIVED rows, and hidden flags are human decisions like
// filters. Order is id-ascending per table for diffable snapshots.
func (s *Serializer) readHidden(ctx context.Context, project string) (HiddenSection, error) {
	var sec HiddenSection
	read := func(table string, dst *[]HiddenRow) error {
		rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(`
			SELECT id, hidden_by, COALESCE(hidden_at, 0), hidden_reason, purge
			FROM `+table+` WHERE project_id = ? AND hidden = 1 ORDER BY id`), project)
		if err != nil {
			return fmt.Errorf("snapshot: read hidden %s: %w", table, err)
		}
		defer rows.Close()
		for rows.Next() {
			var r HiddenRow
			if err := rows.Scan(&r.ID, &r.HiddenBy, &r.HiddenAt, &r.HiddenReason, &r.Purge); err != nil {
				return err
			}
			*dst = append(*dst, r)
		}
		return rows.Err()
	}
	if err := read("testruns", &sec.Runs); err != nil {
		return sec, err
	}
	if err := read("test_results", &sec.Results); err != nil {
		return sec, err
	}
	if err := read("test_cases", &sec.Cases); err != nil {
		return sec, err
	}
	return sec, nil
}

// readTrackerIssues reads the project's defect↔issue mappings. Under a
// boundary the rows ride the shipped defect set (an invisible defect's
// issue mapping is defect data).
func (s *Serializer) readTrackerIssues(ctx context.Context, project string, b *Boundary, shipped map[string]bool) (TrackerIssuesSection, error) {
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT id, tracker, defect_id, issue_key, COALESCE(issue_url,''), COALESCE(state,''), created_at, updated_at
		 FROM tracker_issues WHERE project_id = ? ORDER BY created_at, tracker`), project)
	if err != nil {
		return TrackerIssuesSection{}, fmt.Errorf("snapshot: read tracker_issues: %w", err)
	}
	defer rows.Close()
	out := TrackerIssuesSection{Issues: []TrackerIssueRow{}}
	for rows.Next() {
		var t TrackerIssueRow
		if err := rows.Scan(&t.ID, &t.Tracker, &t.DefectID, &t.IssueKey, &t.IssueURL,
			&t.State, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return TrackerIssuesSection{}, fmt.Errorf("snapshot: scan tracker_issues: %w", err)
		}
		if b != nil && !shipped[t.DefectID] {
			continue
		}
		out.Issues = append(out.Issues, t)
	}
	return out, rows.Err()
}

// --- dirty fingerprint ---------------------------------------------------------

// CheapFingerprint is the debounced job's poll signal: a hash over cheap
// aggregates (row counts + max timestamps + the window values) of every
// snapshotted table for one project. Any mutation — insert, update,
// DELETE (count drops) — moves it, without coupling to audit action names
// or outbox event types. It is a dirty signal only: the write path
// re-checks the full content hash before spending a version.
func (s *Serializer) CheapFingerprint(ctx context.Context, project string) (string, error) {
	q := func(query string, args ...any) (string, error) {
		var v sql.NullString
		if err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(query), args...).Scan(&v); err != nil {
			return "", err
		}
		if !v.Valid {
			return "<null>", nil
		}
		return v.String, nil
	}
	parts := make([]string, 0, 8)
	add := func(label, query string, args ...any) error {
		v, err := q(query, args...)
		if err != nil {
			return fmt.Errorf("snapshot: fingerprint %s: %w", label, err)
		}
		parts = append(parts, label+"="+v)
		return nil
	}
	steps := []struct {
		label string
		query string
		args  []any
	}{
		{"settings", `SELECT COUNT(*) || ':' || COALESCE(MAX(updated_at), 0) FROM settings WHERE secret = 0`, nil},
		{"windows", `SELECT COUNT(*) || ':' || COALESCE(MAX(window_testruns), -1) || ':' || COALESCE(MAX(window_days), -1) FROM case_window_config WHERE project_id = ?`, []any{project}},
		{"defects", `SELECT COUNT(*) || ':' || COALESCE(MAX(created_at), 0) || ':' || COALESCE(MAX(updated_at), 0) || ':' || COALESCE(MAX(fixed_at), 0) || ':' || COALESCE(MAX(verified_at), 0) FROM defects WHERE project_id = ?`, []any{project}},
		{"links", `SELECT COUNT(*) || ':' || COALESCE(MAX(l.created_at), 0) FROM defect_links l JOIN defects d ON d.id = l.defect_id WHERE d.project_id = ?`, []any{project}},
		{"scopes", `SELECT COUNT(*) FROM defect_scopes sc JOIN defects d ON d.id = sc.defect_id WHERE d.project_id = ?`, []any{project}},
		{"mutes", `SELECT COUNT(*) || ':' || COALESCE(MAX(created_at), 0) FROM mutes WHERE project_id = ?`, []any{project}},
		{"filters", `SELECT COUNT(*) || ':' || COALESCE(MAX(updated_at), 0) FROM saved_filters WHERE project_id = ?`, []any{project}},
		{"plugin_state", `SELECT COUNT(*) || ':' || COALESCE(MAX(updated_at), 0) FROM plugin_state`, nil},
		{"template_vars", `SELECT COUNT(*) || ':' || COALESCE(MAX(updated_at), 0) FROM template_vars`, nil},
	}
	for _, st := range steps {
		if err := add(st.label, st.query, st.args...); err != nil {
			return "", err
		}
	}
	// Patterns come from the config dir, not the DB — include them so a
	// config-dir rule change still bumps the fingerprint while serving.
	if s.patterns != nil {
		var b strings.Builder
		for _, r := range s.patterns(project) {
			fmt.Fprintf(&b, "%s|%t|%d;", r.Pattern, r.Keep, r.PurgeAfterDays)
		}
		parts = append(parts, "patterns="+b.String())
	}
	// link_templates has no mutation timestamp — hash the whole (config-
	// sized) section so a same-count edit still moves the fingerprint.
	links, err := s.readLinkTemplates(ctx)
	if err != nil {
		return "", fmt.Errorf("snapshot: fingerprint link_templates: %w", err)
	}
	var lb strings.Builder
	for _, l := range links.Links {
		fmt.Fprintf(&lb, "%s|%s|%s|%s|%s|%s|%s|%d|%t;", l.Name, l.Scope, l.Label, l.Icon,
			l.URLTemplate, l.Condition, l.Description, l.SortOrder, l.Enabled)
	}
	parts = append(parts, "link_templates="+lb.String())
	// trackers likewise (config-sized, no mutation timestamp beyond the
	// shared updated_at — hash the content); tracker_issues carries
	// timestamps and key state.
	trk, err := s.readTrackers(ctx)
	if err != nil {
		return "", fmt.Errorf("snapshot: fingerprint trackers: %w", err)
	}
	var tb strings.Builder
	for _, t := range trk.Trackers {
		fmt.Fprintf(&tb, "%s|%s|%t|%s|%s|%s|%v|%s|%s|%s|%v|%s|%v|%v|%d|%d;", t.Name, t.Type, t.Enabled,
			t.BaseURL, t.Repo, t.Project, t.Projects, t.IssueTitle, t.IssueBody, t.CommentTpl, t.Labels,
			t.CreateOn, t.CloseMap, t.StateMap, t.TimeoutMS, t.RatePerMin)
	}
	parts = append(parts, "trackers="+tb.String())
	if err := add("tracker_issues",
		`SELECT COUNT(*) || ':' || COALESCE(MAX(updated_at), 0) FROM tracker_issues WHERE project_id = ?`,
		project); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(sum[:]), nil
}

// Projects lists snapshot-eligible projects (every project — the
// debounced job snapshots them all).
func Projects(ctx context.Context, d *db.DB) ([]string, error) {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`SELECT id FROM projects ORDER BY id`))
	if err != nil {
		return nil, fmt.Errorf("snapshot: list projects: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("snapshot: scan project: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
