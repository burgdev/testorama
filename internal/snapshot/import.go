package snapshot

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/case"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// Transformer upgrades a snapshot document from schema_version v to v+1,
// mutating the raw parsed JSON in place. Index i of a chain upgrades
// v(i+1) → v(i+2); a chain of length N supports versions up to N+1.
type Transformer func(raw map[string]any) error

// DefaultTransformers is the production upgrade chain. EMPTY today: v1 is
// current, so v1→v2 does not exist yet — the chain is the point, not its
// contents. The first shape change appends here (and bumps
// CurrentSchemaVersion), and older snapshots import unchanged.
func DefaultTransformers() []Transformer { return nil }

// ErrFutureVersion rejects snapshots claiming a schema_version above what
// this binary understands — a hard error, never a best-effort import.
var ErrFutureVersion = errors.New("snapshot: schema_version is from a NEWER testorama — upgrade the server before importing")

// ErrBadKind rejects documents that are not state snapshots.
var ErrBadJSON = errors.New("snapshot: not valid JSON")

var ErrBadKind = errors.New("snapshot: not a testorama state snapshot (kind mismatch)")

// ErrProjectMismatch rejects a snapshot whose project does not match the
// import target — restore operators get a clear error instead of silently
// merging two projects' state.
var ErrProjectMismatch = errors.New("snapshot: snapshot project does not match the import target project")

// globalSections is the fixed vocabulary of instance-global sections —
// tables with NO project predicate whose direct API routes sit on the
// KindGlobal config/plugins planes (auth/routes.go: config:write for
// settings/template_vars/link_templates/trackers, plugins:write for
// plugin_state). A project-scoped snapshot document must not silently
// expand into these namespaces (run-5 HIGH): rows land only when the
// caller's GlobalAuth callback admits the section.
var globalSections = map[string]string{
	"settings":       "config",
	"template_vars":  "config",
	"link_templates": "config",
	"link_types":     "config",
	"trackers":       "config",
	"plugin_state":   "plugins",
}

// ErrGlobalSectionsDenied reports a document carrying instance-global
// sections the caller is not authorized to restore. Sections names come
// from the fixed globalSections vocabulary — never document bytes.
type ErrGlobalSectionsDenied struct{ Sections []string }

func (e *ErrGlobalSectionsDenied) Error() string {
	return "snapshot: document carries instance-global sections the caller does not govern: " +
		strings.Join(e.Sections, ", ")
}

// ErrBadTrackerDef refuses a tracker definition row whose egress lane is
// not verifiably guarded (run-5 HIGH, credentialed-exfil lane): the import
// path re-validates every row — name/type shape plus an https base_url —
// because an imported def becomes the LIVE outbound lane for the
// deployment's stored tracker credential (Bearer token + rendered project
// data). http lanes (cloud-metadata, intranet, plaintext token) are
// refused; an operator restoring an http tracker re-creates it through the
// direct config API (the operator-trusted channel).
type ErrBadTrackerDef struct {
	Tracker string
	Reason  string
}

func (e *ErrBadTrackerDef) Error() string {
	return fmt.Sprintf("snapshot: tracker %q: %s", e.Tracker, e.Reason)
}

// ErrMissingTransformer reports a gap in the upgrade chain (an older
// binary importing through a version it lacks a transformer for).
type ErrMissingTransformer struct{ From int }

func (e *ErrMissingTransformer) Error() string {
	return fmt.Sprintf("snapshot: no transformer for v%d→v%d installed", e.From, e.From+1)
}

// Importer restores a snapshot into the database: schema-version check,
// transformer chain, then idempotent upserts by stable ids (defect ids,
// filter ids, mute ids, setting names, template var names, link template
// names). Re-running an import is a no-op;
// rows whose referents are missing (links/mutes for cases that have not
// been re-ingested yet) are SKIPPED and counted, so import works both
// before and after the re-ingest step of the documented restore path.
type Importer struct {
	d           *db.DB
	chain       []Transformer
	current     int
	now         func() time.Time
	allowCreate bool // ensure the project row exists (API default: true)
	globalAuth  func(section string) bool
}

// ImporterOptions tunes the importer (tests inject chains and pin the
// current version; production uses the defaults).
type ImporterOptions struct {
	Transformers []Transformer
	Current      int // defaults to CurrentSchemaVersion
	Now          func() time.Time
	// AllowProjectCreate inserts the project row when missing. The
	// documented restore path re-ingests first (project exists); the API
	// keeps true so import can bootstrap a fresh DB before re-ingest.
	AllowProjectCreate bool
	// GlobalAuth authorizes restoring INSTANCE-GLOBAL sections
	// (settings, plugin_state, template_vars, link_templates,
	// trackers) — the tables the direct API guards with KindGlobal
	// config:write / plugins:write. It receives the section name and
	// returns whether THIS caller may restore its rows. nil (and any
	// false) DENIES: a document carrying global rows then fails with
	// ErrGlobalSectionsDenied and nothing lands (fail closed — the
	// API handler passes the request principal's capability check).
	GlobalAuth func(section string) bool
}

// NewImporter binds the restore path. d must be migrated.
func NewImporter(d *db.DB, opts ImporterOptions) *Importer {
	im := &Importer{d: d, chain: opts.Transformers, now: opts.Now,
		allowCreate: opts.AllowProjectCreate, globalAuth: opts.GlobalAuth}
	if im.chain == nil {
		im.chain = DefaultTransformers()
	}
	if im.current == 0 {
		im.current = CurrentSchemaVersion
	}
	if opts.Current > 0 {
		im.current = opts.Current
	}
	if im.now == nil {
		im.now = time.Now
	}
	return im
}

// ImportSummary is the restore report (API response + audit payload).
type ImportSummary struct {
	SchemaVersion int            `json:"schema_version"` // after upgrade
	Transformed   []int          `json:"transformed,omitempty"`
	Counts        map[string]int `json:"counts"`
	Sections      map[string]int `json:"sections"` // rows read per section
}

// Import restores one snapshot document into the target project.
func (im *Importer) Import(ctx context.Context, project string, body []byte) (*ImportSummary, error) {
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadJSON, err)
	}
	if k, _ := raw["kind"].(string); k != Kind {
		return nil, ErrBadKind
	}
	sv, err := schemaVersionOf(raw)
	if err != nil {
		return nil, err
	}
	if sv > im.current {
		return nil, ErrFutureVersion
	}
	summary := &ImportSummary{Counts: map[string]int{}, Sections: map[string]int{}}
	// Upgrade chain: v1→v2 … until current. Unknown-future was rejected
	// above; a too-old snapshot with a chain gap errors loudly.
	for v := sv; v < im.current; v++ {
		if v-1 >= len(im.chain) || v-1 < 0 {
			return nil, &ErrMissingTransformer{From: v}
		}
		if err := im.chain[v-1](raw); err != nil {
			return nil, fmt.Errorf("snapshot: transformer v%d→v%d: %w", v, v+1, err)
		}
		summary.Transformed = append(summary.Transformed, v+1)
	}
	upgraded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("snapshot: re-encode upgraded snapshot: %w", err)
	}
	var snap Snapshot
	if err := json.Unmarshal(upgraded, &snap); err != nil {
		return nil, fmt.Errorf("snapshot: malformed snapshot: %w", err)
	}
	if snap.Project != "" && snap.Project != project {
		return nil, ErrProjectMismatch
	}
	tx, err := im.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("snapshot: begin import tx: %w", err)
	}
	defer tx.Rollback()
	if err := im.importSections(ctx, tx, project, &snap, summary); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("snapshot: commit import: %w", err)
	}
	summary.SchemaVersion = im.current
	return summary, nil
}

func schemaVersionOf(raw map[string]any) (int, error) {
	v, ok := raw["schema_version"]
	if !ok {
		return 0, fmt.Errorf("snapshot: missing schema_version")
	}
	f, ok := v.(float64)
	if !ok || f != float64(int(f)) || int(f) < 1 {
		return 0, fmt.Errorf("snapshot: invalid schema_version %v", v)
	}
	return int(f), nil
}

func (im *Importer) importSections(ctx context.Context, tx *sql.Tx, project string, snap *Snapshot, sum *ImportSummary) error {
	// Global-sections gate (run-5 HIGH): the instance-global tables are
	// NOT project state — restoring their rows requires the caller's
	// explicit authorization (the API wires the config:write /
	// plugins:write capability; nil = nobody). Checked BEFORE any write:
	// a denied document leaves the database byte-identical (the tx
	// rolls back in Import).
	if denied := im.deniedGlobalSections(snap); len(denied) > 0 {
		return &ErrGlobalSectionsDenied{Sections: denied}
	}
	// The project row is the FK root for everything below. The documented
	// restore path re-ingests raw first (project exists); when it does not
	// (fresh DB, import-first) create it so section upserts pass.
	if im.allowCreate {
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO projects (id, slug, name, description, created_at)
			VALUES (?, ?, ?, '', ?) ON CONFLICT (id) DO NOTHING`),
			project, project, project, im.now().UnixMilli()); err != nil {
			return fmt.Errorf("snapshot: ensure project: %w", err)
		}
	}
	if err := im.importSettings(ctx, tx, snap, sum); err != nil {
		return err
	}
	if snap.Sections.Windows.Set {
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO case_window_config (project_id, window_testruns, window_days)
			VALUES (?, ?, ?)
			ON CONFLICT (project_id) DO UPDATE SET
				window_testruns = excluded.window_testruns,
				window_days = excluded.window_days`),
			project, snap.Sections.Windows.WindowTestruns, snap.Sections.Windows.WindowDays); err != nil {
			return fmt.Errorf("snapshot: import windows: %w", err)
		}
		sum.Counts["windows"] = 1
	}
	if err := im.importDefects(ctx, tx, project, snap, sum); err != nil {
		return err
	}
	if err := im.importMutes(ctx, tx, project, snap, sum); err != nil {
		return err
	}
	if err := im.importFilters(ctx, tx, project, snap, sum); err != nil {
		return err
	}
	if err := im.importPluginState(ctx, tx, snap, sum); err != nil {
		return err
	}
	if err := im.importTemplateVars(ctx, tx, snap, sum); err != nil {
		return err
	}
	if err := im.importLinkTemplates(ctx, tx, snap, sum); err != nil {
		return err
	}
	if err := im.importLinkTypes(ctx, tx, snap, sum); err != nil {
		return err
	}
	if err := im.importTrackers(ctx, tx, snap, sum); err != nil {
		return err
	}
	if err := im.importTrackerIssues(ctx, tx, project, snap, sum); err != nil {
		return err
	}
	return im.importHidden(ctx, tx, project, snap, sum)
}

// deniedGlobalSections lists the instance-global sections carrying rows
// that GlobalAuth does not admit (fixed-vocabulary names, deterministic
// order).
func (im *Importer) deniedGlobalSections(snap *Snapshot) []string {
	counts := map[string]int{
		"settings":       len(snap.Sections.Settings.Rows),
		"plugin_state":   len(snap.Sections.PluginState.Entries),
		"template_vars":  len(snap.Sections.TemplateVars.Vars),
		"link_templates": len(snap.Sections.LinkTemplates.Links),
		"link_types":     len(snap.Sections.LinkTypes.Types),
		"trackers":       len(snap.Sections.Trackers.Trackers),
	}
	var denied []string
	for _, name := range []string{"settings", "plugin_state", "template_vars", "link_templates", "link_types", "trackers"} {
		if counts[name] == 0 {
			continue
		}
		if im.globalAuth == nil || !im.globalAuth(name) {
			denied = append(denied, name)
		}
	}
	return denied
}

// importHidden re-applies the hidden-flag DECISIONS and re-derives the
// affected aggregates (openspec add-deletion-hiding — the deterministic
// rebuild replay's second half):
//
//  1. clear-then-set per table: the section is the project's FULL hidden
//     truth (a state restore, not a merge) — ids absent from it unhide;
//  2. ids are deterministic (spec 03 rebuild parity), so a re-ingested
//     raw plane lands on identical rows and the section re-binds;
//  3. every run holding hidden results re-derives its stored counters
//     (RefreshVerdict live / RefreshCounters frozen — the Option A
//     split), so the replay lands on the exact post-hide counters;
//  4. every case holding hidden results/run rows re-runs case-layer
//     maintenance (hidden-aware computeCase).
//
// Entities missing from the target (a snapshot imported before its raw
// re-ingest) are counted and skipped: the re-ingest creates them with
// hidden = 0, and a LATER import of the same section binds them.
func (im *Importer) importHidden(ctx context.Context, tx *sql.Tx, project string, snap *Snapshot, sum *ImportSummary) error {
	sec := snap.Sections.Hidden
	sum.Sections["hidden"] = len(sec.Runs) + len(sec.Results) + len(sec.Cases)
	applied := 0
	type tbl struct {
		name  string
		rows  []HiddenRow
		count *int
	}
	for _, t := range []tbl{{"testruns", sec.Runs, nil}, {"test_results", sec.Results, nil}, {"test_cases", sec.Cases, nil}} {
		// Clear: the section is the full truth for this table.
		if _, err := tx.ExecContext(ctx, im.d.Rebind(
			`UPDATE `+t.name+` SET hidden = 0, hidden_by = '', hidden_at = NULL, hidden_reason = '', purge = 0
			WHERE project_id = ? AND hidden = 1`), project); err != nil {
			return fmt.Errorf("snapshot: clear hidden %s: %w", t.name, err)
		}
		for _, r := range t.rows {
			p := 0
			if r.Purge {
				p = 1
			}
			res, err := tx.ExecContext(ctx, im.d.Rebind(
				`UPDATE `+t.name+` SET hidden = 1, hidden_by = ?, hidden_at = ?, hidden_reason = ?, purge = ?
				WHERE id = ? AND project_id = ?`),
				r.HiddenBy, r.HiddenAt, r.HiddenReason, p, r.ID, project)
			if err != nil {
				return fmt.Errorf("snapshot: apply hidden %s %s: %w", t.name, r.ID, err)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				applied++
			}
		}
	}
	sum.Counts["hidden_applied"] = applied

	// Counter re-derivation: every run holding hidden results, plus every
	// hidden run's counters left alone (Option A — hiding a RUN re-derives
	// nothing); case maintenance covers hidden results and hidden runs.
	runRows, err := tx.QueryContext(ctx, im.d.Rebind(
		`SELECT DISTINCT r.testrun_id, l.lifecycle FROM test_results r
			JOIN testruns l ON l.id = r.testrun_id
			WHERE r.project_id = ? AND r.hidden = 1`), project)
	if err != nil {
		return fmt.Errorf("snapshot: hidden-result runs: %w", err)
	}
	var rederive []string
	for runRows.Next() {
		var id, lifecycle string
		if err := runRows.Scan(&id, &lifecycle); err != nil {
			runRows.Close()
			return err
		}
		rederive = append(rederive, id)
		var counts model.Counts
		var derr error
		if lifecycle == string(model.LifecycleLive) {
			counts, derr = ingest.RefreshVerdict(ctx, tx, im.d.Rebind, project, id)
		} else {
			counts, derr = ingest.RefreshCounters(ctx, tx, im.d.Rebind, id)
		}
		if derr != nil {
			runRows.Close()
			return fmt.Errorf("snapshot: re-derive counters for %s: %w", id, derr)
		}
		_ = counts
	}
	if err := runRows.Err(); err != nil {
		runRows.Close()
		return err
	}
	runRows.Close()
	sum.Counts["hidden_rederived"] = len(rederive)

	// Case maintenance: cases with hidden results (their aggregates
	// excluded them) and cases of hidden runs (the run exits aggregates).
	caseRows, err := tx.QueryContext(ctx, im.d.Rebind(
		`SELECT DISTINCT r.case_id FROM test_results r
			LEFT JOIN testruns l ON l.id = r.testrun_id
			WHERE r.project_id = ? AND (r.hidden = 1 OR l.hidden = 1)`), project)
	if err != nil {
		return fmt.Errorf("snapshot: hidden-affected cases: %w", err)
	}
	var cases []string
	for caseRows.Next() {
		var id string
		if err := caseRows.Scan(&id); err != nil {
			caseRows.Close()
			return err
		}
		cases = append(cases, id)
	}
	if err := caseRows.Err(); err != nil {
		caseRows.Close()
		return err
	}
	caseRows.Close()
	if len(cases) > 0 {
		m := testcase.NewMaintainer(im.d, nil)
		if err := m.Maintain(ctx, tx, project, "", cases, im.now().UnixMilli(), testcase.ReasonRepair,
			func(events.Event) error { return nil }); err != nil {
			return fmt.Errorf("snapshot: maintain hidden-affected cases: %w", err)
		}
	}
	sum.Counts["hidden_cases_maintained"] = len(cases)
	return nil
}

// importSettings upserts non-secret rows and NEVER touches a row that is
// secret in the target DB (a secret row would be clobbered with an empty
// value — secrets are write-only and never snapshot-carried).
func (im *Importer) importSettings(ctx context.Context, tx *sql.Tx, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["settings"] = len(snap.Sections.Settings.Rows)
	for _, r := range snap.Sections.Settings.Rows {
		var secret int
		err := tx.QueryRowContext(ctx, im.d.Rebind(
			`SELECT secret FROM settings WHERE name = ?`), r.Name).Scan(&secret)
		if err == nil && secret != 0 {
			sum.Counts["settings_skipped_secret"]++
			continue
		}
		if err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("snapshot: probe setting %s: %w", r.Name, err)
		}
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO settings (name, value, secret, updated_at, updated_by)
			VALUES (?, ?, 0, ?, ?)
			ON CONFLICT (name) DO UPDATE SET
				value = excluded.value, updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
			r.Name, r.Value, r.UpdatedAt, r.UpdatedBy); err != nil {
			return fmt.Errorf("snapshot: import setting %s: %w", r.Name, err)
		}
		sum.Counts["settings"]++
	}
	return nil
}

func (im *Importer) importDefects(ctx context.Context, tx *sql.Tx, project string, snap *Snapshot, sum *ImportSummary) error {
	sec := snap.Sections.Defects
	sum.Sections["defects"] = len(sec.Defects)
	for _, d := range sec.Defects {
		// Cross-project bound (run-5 MED): the upsert may only touch THIS
		// project's rows. A colliding id owned by another project is a
		// skip + count, never an overwrite — the DO UPDATE predicate
		// binds the update to the importing project (the same id+
		// project_id law as importHidden/importTrackerIssues).
		res, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO defects (id, project_id, title, state, category, created_by, created_at,
			                     updated_at, fingerprint, message, fixed_at, verified_at,
			                     occurrences, last_occurrence_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				title = excluded.title, state = excluded.state, category = excluded.category,
				updated_at = excluded.updated_at, fingerprint = excluded.fingerprint,
				message = excluded.message, fixed_at = excluded.fixed_at,
				verified_at = excluded.verified_at, occurrences = excluded.occurrences,
				last_occurrence_at = excluded.last_occurrence_at
			WHERE defects.project_id = excluded.project_id`),
			d.ID, project, d.Title, d.State, d.Category, d.CreatedBy, d.CreatedAt,
			d.UpdatedAt, d.Fingerprint, d.Message, d.FixedAt, d.VerifiedAt,
			d.Occurrences, d.LastOccurrenceAt)
		if err != nil {
			return fmt.Errorf("snapshot: import defect %s: %w", d.ID, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			sum.Counts["defects"]++
		} else {
			sum.Counts["defects_skipped_foreign_id"]++
		}
	}
	// Links: FK demands both the defect and the test case. A restore that
	// imports BEFORE re-ingesting raw lacks the case rows — skip and
	// count; the re-ingest + import re-run heals (idempotent upserts).
	// Both referent probes are project-bound (run-5): a foreign project's
	// defect or case id is "missing" for this project — the link never
	// lands, keyed to nothing outside the import target.
	for _, l := range sec.Links {
		defOK, err := im.exists2(ctx, tx,
			`SELECT 1 FROM defects WHERE id = ? AND project_id = ?`, l.DefectID, project)
		if err != nil {
			return fmt.Errorf("snapshot: probe defect %s: %w", l.DefectID, err)
		}
		if !defOK {
			sum.Counts["links_skipped_no_defect"]++
			continue
		}
		ok, err := im.exists2(ctx, tx, `SELECT 1 FROM test_cases WHERE id = ? AND project_id = ?`, l.CaseID, project)
		if err != nil {
			return fmt.Errorf("snapshot: probe case %s: %w", l.CaseID, err)
		}
		if !ok {
			sum.Counts["links_skipped_no_case"]++
			continue
		}
		res, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO defect_links (defect_id, case_id, created_at)
			VALUES (?, ?, ?) ON CONFLICT (defect_id, case_id) DO NOTHING`),
			l.DefectID, l.CaseID, l.CreatedAt)
		if err != nil {
			return fmt.Errorf("snapshot: import link %s→%s: %w", l.DefectID, l.CaseID, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			sum.Counts["links"]++
		} else {
			sum.Counts["links_skipped_existing"]++
		}
	}
	sum.Sections["scopes"] = len(sec.Scopes)
	for _, sc := range sec.Scopes {
		// Project-bound defect referent (run-5): a scope row must not
		// attach another project's defect to attacker-chosen patterns.
		defOK, err := im.exists2(ctx, tx,
			`SELECT 1 FROM defects WHERE id = ? AND project_id = ?`, sc.DefectID, project)
		if err != nil {
			return fmt.Errorf("snapshot: probe defect %s: %w", sc.DefectID, err)
		}
		if !defOK {
			sum.Counts["scopes_skipped_no_defect"]++
			continue
		}
		res, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value)
			VALUES (?, ?, ?, ?) ON CONFLICT (id) DO NOTHING`),
			sc.ID, sc.DefectID, sc.ScopeType, sc.ScopeValue)
		if err != nil {
			return fmt.Errorf("snapshot: import scope %s: %w", sc.ID, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			sum.Counts["scopes"]++
		} else {
			sum.Counts["scopes_skipped_existing"]++
		}
	}
	return nil
}

func (im *Importer) importMutes(ctx context.Context, tx *sql.Tx, project string, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["mutes"] = len(snap.Sections.Mutes.Mutes)
	for _, m := range snap.Sections.Mutes.Mutes {
		// Project-bound case probe (run-5 MED): the mute must key to a case
		// in the IMPORTING project — a foreign project's case id is a skip,
		// never an injected cross-project suppression.
		ok, err := im.exists2(ctx, tx, `SELECT 1 FROM test_cases WHERE id = ? AND project_id = ?`, m.CaseID, project)
		if err != nil {
			return fmt.Errorf("snapshot: probe case %s: %w", m.CaseID, err)
		}
		if !ok {
			sum.Counts["mutes_skipped_no_case"]++
			continue
		}
		// A defect-driven mute's defect referent is project-bound too (fix
		// round): a mute naming another project's defect is a skip, never
		// a cross-project referent on our row.
		if m.DefectID != "" {
			defOK, derr := im.exists2(ctx, tx,
				`SELECT 1 FROM defects WHERE id = ? AND project_id = ?`, m.DefectID, project)
			if derr != nil {
				return fmt.Errorf("snapshot: probe defect %s: %w", m.DefectID, derr)
			}
			if !defOK {
				sum.Counts["mutes_skipped_foreign_defect"]++
				continue
			}
		}
		// Cross-project id bound: a colliding mute id owned by another
		// project is a skip + count, never an overwrite.
		res, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO mutes (id, project_id, case_id, scope, reason, until, defect_id, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				scope = excluded.scope, reason = excluded.reason, until = excluded.until,
				defect_id = excluded.defect_id, created_by = excluded.created_by
			WHERE mutes.project_id = excluded.project_id`),
			m.ID, project, m.CaseID, m.Scope, m.Reason, m.Until, m.DefectID, m.CreatedBy, m.CreatedAt)
		if err != nil {
			return fmt.Errorf("snapshot: import mute %s: %w", m.ID, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			sum.Counts["mutes"]++
		} else {
			sum.Counts["mutes_skipped_foreign_id"]++
		}
	}
	return nil
}

func (im *Importer) importFilters(ctx context.Context, tx *sql.Tx, project string, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["filters"] = len(snap.Sections.Filters.Filters)
	for _, f := range snap.Sections.Filters.Filters {
		// Cross-project id bound (run-5): a colliding filter id owned by
		// another project is a skip + count, never an overwrite.
		res, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO saved_filters (id, project_id, name, filter, description, favorite, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET
				name = excluded.name, filter = excluded.filter, description = excluded.description,
				favorite = excluded.favorite, updated_at = excluded.updated_at
			WHERE saved_filters.project_id = excluded.project_id`),
			f.ID, project, f.Name, f.Filter, f.Description, f.Favorite, f.CreatedAt, f.UpdatedAt)
		if err != nil {
			return fmt.Errorf("snapshot: import filter %s: %w", f.ID, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			sum.Counts["filters"]++
		} else {
			sum.Counts["filters_skipped_foreign_id"]++
		}
	}
	return nil
}

func (im *Importer) importPluginState(ctx context.Context, tx *sql.Tx, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["plugin_state"] = len(snap.Sections.PluginState.Entries)
	for _, p := range snap.Sections.PluginState.Entries {
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO plugin_state (plugin, key, value, updated_at)
			VALUES (?, ?, ?, ?)
			ON CONFLICT (plugin, key) DO UPDATE SET
			value = excluded.value, updated_at = excluded.updated_at`),
			p.Plugin, p.Key, p.Value, p.UpdatedAt); err != nil {
			return fmt.Errorf("snapshot: import plugin_state %s/%s: %w", p.Plugin, p.Key, err)
		}
		sum.Counts["plugin_state"]++
	}
	return nil
}

// importTemplateVars restores the editable {var.*} rows by name. A name
// the deployment pins through env/file stays locked — the import upserts
// the DB row anyway (harmless: locked wins at render time), which is the
// deployment-owns semantics, not a restore failure.
func (im *Importer) importTemplateVars(ctx context.Context, tx *sql.Tx, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["template_vars"] = len(snap.Sections.TemplateVars.Vars)
	for _, v := range snap.Sections.TemplateVars.Vars {
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO template_vars (name, value, description, updated_at, updated_by)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (name) DO UPDATE SET
				value = excluded.value, description = excluded.description,
				updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
			v.Name, v.Value, v.Description, v.UpdatedAt, v.UpdatedBy); err != nil {
			return fmt.Errorf("snapshot: import template_var %s: %w", v.Name, err)
		}
		sum.Counts["template_vars"]++
	}
	return nil
}

// importLinkTemplates restores the API-managed run link rows by name
// (rows were validated at save time; the links.yaml layer keeps winning
// over same-named restored rows — it is config-dir state, not DB state).
func (im *Importer) importLinkTemplates(ctx context.Context, tx *sql.Tx, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["link_templates"] = len(snap.Sections.LinkTemplates.Links)
	for _, l := range snap.Sections.LinkTemplates.Links {
		enabled := 0
		if l.Enabled {
			enabled = 1
		}
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO link_templates (name, scope, label, icon, url_template, condition, description, sort_order, enabled)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (name) DO UPDATE SET
				scope = excluded.scope, label = excluded.label, icon = excluded.icon,
				url_template = excluded.url_template, condition = excluded.condition,
				description = excluded.description, sort_order = excluded.sort_order,
				enabled = excluded.enabled`),
			l.Name, l.Scope, l.Label, l.Icon, l.URLTemplate, l.Condition, l.Description,
			l.SortOrder, enabled); err != nil {
			return fmt.Errorf("snapshot: import link_template %s: %w", l.Name, err)
		}
		sum.Counts["link_templates"]++
	}
	return nil
}

// importLinkTypes restores the org-wide link-type registry by key.
// UPSERT-ONLY by design (add-defect-typed-links): restored rows
// relabel/reshape — icon, label, has_state, position — but no import
// path DELETES, so the builtin issue row (and any row a live instance
// added) survives every restore. The has_state flag of the builtin
// issue stays pinned server-side anyway: the upsert below lets a
// snapshot carry it, but the API surface never writes it off.
func (im *Importer) importLinkTypes(ctx context.Context, tx *sql.Tx, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["link_types"] = len(snap.Sections.LinkTypes.Types)
	for _, t := range snap.Sections.LinkTypes.Types {
		hasState, builtin := 0, 0
		if t.HasState {
			hasState = 1
		}
		if t.Builtin {
			builtin = 1
		}
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO link_types (key, label, icon, has_state, builtin, position, updated_at, updated_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'snapshot')
			ON CONFLICT (key) DO UPDATE SET
				label = excluded.label, icon = excluded.icon,
				has_state = CASE WHEN link_types.builtin = 1 THEN link_types.has_state ELSE excluded.has_state END,
				position = excluded.position`),
			t.Key, t.Label, t.Icon, hasState, builtin, t.Position, im.now().UnixMilli()); err != nil {
			return fmt.Errorf("snapshot: import link_type %s: %w", t.Key, err)
		}
		sum.Counts["link_types"]++
	}
	return nil
}

// importTrackers restores the API-managed tracker definitions by name
// (rows were validated at save time; the trackers.yaml layer keeps winning
// over same-named restored rows — it is config-dir state, and its secrets
// never lived in the DB anyway).
//
// Egress-lane guard (run-5 HIGH, credentialed exfil): an imported tracker
// definition IS the live outbound lane — the plane rebuilds its client from
// the stored row and attaches the deployment's env-resolved credential.
// The import path therefore re-validates every row (Def.validate
// semantics: name shape, type + type-required fields) and additionally
// requires an https base_url: http lanes (cloud metadata, intranet, a
// plaintext Bearer token over the wire) are refused unless the operator
// re-creates them through the direct config API. A bad row refuses the
// WHOLE import (one tx, no partial state).
func (im *Importer) importTrackers(ctx context.Context, tx *sql.Tx, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["trackers"] = len(snap.Sections.Trackers.Trackers)
	for _, t := range snap.Sections.Trackers.Trackers {
		if err := validateTrackerRow(t); err != nil {
			return err
		}
		projects, labels, closeMap, stateMap := "[]", "[]", "{}", "{}"
		if raw, err := json.Marshal(t.Projects); err == nil {
			projects = string(raw)
		}
		if raw, err := json.Marshal(t.Labels); err == nil {
			labels = string(raw)
		}
		if raw, err := json.Marshal(t.CloseMap); err == nil {
			closeMap = string(raw)
		}
		if raw, err := json.Marshal(t.StateMap); err == nil {
			stateMap = string(raw)
		}
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO trackers (name, type, enabled, base_url, repo, project, projects, issue_title,
			       issue_body, comment_tpl, labels, create_on, close_map, state_map, timeout_ms, rate_per_min,
			       updated_at, updated_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'snapshot-restore')
			ON CONFLICT (name) DO UPDATE SET
				type = excluded.type, enabled = excluded.enabled, base_url = excluded.base_url,
				repo = excluded.repo, project = excluded.project, projects = excluded.projects,
				issue_title = excluded.issue_title, issue_body = excluded.issue_body,
				comment_tpl = excluded.comment_tpl, labels = excluded.labels,
				create_on = excluded.create_on, close_map = excluded.close_map,
				state_map = excluded.state_map, timeout_ms = excluded.timeout_ms,
				rate_per_min = excluded.rate_per_min, updated_at = excluded.updated_at`),
			t.Name, t.Type, b2iSnapshot(t.Enabled), t.BaseURL, t.Repo, t.Project, projects,
			t.IssueTitle, t.IssueBody, t.CommentTpl, labels, t.CreateOn, closeMap, stateMap,
			t.TimeoutMS, t.RatePerMin, im.now().UnixMilli()); err != nil {
			return fmt.Errorf("snapshot: import tracker %s: %w", t.Name, err)
		}
		sum.Counts["trackers"]++
	}
	return nil
}

var trackerNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// validateTrackerRow is the import lane's Def.validate twin (the full
// save-time check lives in internal/tracker; this carries the shape +
// egress-lane rules a snapshot row must satisfy before it can become a
// live outbound lane).
func validateTrackerRow(t TrackerDefRow) error {
	if !trackerNameRe.MatchString(t.Name) {
		return &ErrBadTrackerDef{Tracker: t.Name,
			Reason: fmt.Sprintf("name must be [a-z][a-z0-9-]{0,63}, got %q", t.Name)}
	}
	switch t.Type {
	case "github":
		if t.Repo == "" || !strings.Contains(t.Repo, "/") {
			return &ErrBadTrackerDef{Tracker: t.Name,
				Reason: fmt.Sprintf("github tracker needs repo %q (owner/repo)", t.Repo)}
		}
	case "jira":
		if t.Project == "" {
			return &ErrBadTrackerDef{Tracker: t.Name, Reason: "jira tracker needs project (the key issues file under)"}
		}
		if t.BaseURL == "" {
			return &ErrBadTrackerDef{Tracker: t.Name, Reason: "jira tracker needs base_url"}
		}
	default:
		return &ErrBadTrackerDef{Tracker: t.Name,
			Reason: fmt.Sprintf("type must be github or jira, got %q", t.Type)}
	}
	// The lane guard itself: an empty github base_url defaults to the
	// vendored https://api.github.com lane (guarded); every explicit
	// base_url must be absolute https — the importer cannot verify the
	// deployment's netguard opt-in, so http:// is treated as an unguarded
	// lane and refused (the direct config API remains the operator's
	// channel for on-prem http trackers).
	if t.BaseURL == "" && t.Type == "github" {
		return nil
	}
	u, err := url.Parse(t.BaseURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return &ErrBadTrackerDef{Tracker: t.Name,
			Reason: fmt.Sprintf("base_url must be an absolute https URL (the egress lane carries the deployment's tracker credential; http lanes are refused on import), got %q", t.BaseURL)}
	}
	return nil
}

// importTrackerIssues restores the defect↔issue mappings, skipping rows
// whose defect or tracker definition is missing (skipped+counted — the
// documented restore path re-imports config before mappings resolve; a
// snapshot cannot resurrect a removed tracker).
func (im *Importer) importTrackerIssues(ctx context.Context, tx *sql.Tx, project string, snap *Snapshot, sum *ImportSummary) error {
	sum.Sections["tracker_issues"] = len(snap.Sections.TrackerIssues.Issues)
	for _, t := range snap.Sections.TrackerIssues.Issues {
		defOK, err := im.exists(ctx, tx, `SELECT 1 FROM trackers WHERE name = ?`, t.Tracker)
		if err != nil {
			return err
		}
		defectOK, err := im.exists2(ctx, tx,
			`SELECT 1 FROM defects WHERE id = ? AND project_id = ?`, t.DefectID, project)
		if err != nil {
			return err
		}
		if !defOK || !defectOK {
			sum.Counts["tracker_issues_skipped"]++
			continue
		}
		// PK bound (fix round): the row id is globally unique — a document
		// reusing another project's mapping id must skip + count, never
		// surface a PK-violation 500 (an existence leak) mid-import.
		idFree, err := im.exists2(ctx, tx,
			`SELECT 1 FROM tracker_issues WHERE id = ? AND project_id <> ?`, t.ID, project)
		if err != nil {
			return err
		}
		if idFree {
			sum.Counts["tracker_issues_skipped"]++
			continue
		}
		if _, err := tx.ExecContext(ctx, im.d.Rebind(`
			INSERT INTO tracker_issues (id, project_id, tracker, defect_id, issue_key, issue_url, state, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (tracker, issue_key) DO UPDATE SET
				issue_url = excluded.issue_url, state = excluded.state, updated_at = excluded.updated_at
			WHERE tracker_issues.project_id = excluded.project_id`),
			t.ID, project, t.Tracker, t.DefectID, t.IssueKey, t.IssueURL, t.State,
			t.CreatedAt, t.UpdatedAt); err != nil {
			return fmt.Errorf("snapshot: import tracker_issue %s: %w", t.ID, err)
		}
		sum.Counts["tracker_issues"]++
	}
	return nil
}

func b2iSnapshot(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (im *Importer) exists(ctx context.Context, tx *sql.Tx, query string, arg any) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx, im.d.Rebind(query), arg).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// exists2 is exists with two bind args (defect + project checks).
func (im *Importer) exists2(ctx context.Context, tx *sql.Tx, query string, a, b any) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx, im.d.Rebind(query), a, b).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
