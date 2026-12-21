// Template & link config API (openspec add-link-templates): the
// {var.*} CRUD surface with locked-vs-editable origins, and run link
// templates — links.yaml (config dir, deployment-owned, locked) merged
// with API-managed rows from the link_templates table, rendered over the
// testRun context ({testrun.*} named like the filter selectors, {props.*},
// {var.*}, {env.*}). Ported from the PoC's links.py/routes.py.
//
// The rendered surface: testRun detail carries the links; the report
// status merges them into its links block (routes_query / routes_reports
// call renderRunLinks — the minimal read-side hook).
//
// issue_templates (triage prefills, scope test|defect in the same
// links.yaml) keep their mini substitution engine for now; the
// tracker-integrations change ports them onto the shared engine
// (spec-delta note).
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/query"
	"github.com/burgdev/testorama/internal/repo"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/template"
	"go.yaml.in/yaml/v3"
)

// RunNamespaces are the namespaces a run-scoped template may reference.
var RunNamespaces = []string{"testrun", "props", "var", "env"}

// linkTemplate is one run-link definition (PoC link_templates shape) with
// its origin: links.yaml entries are locked (the deployment owns them),
// DB rows are API-managed.
type linkTemplate struct {
	Name        string `json:"name"`
	Scope       string `json:"scope,omitempty"` // always "run" here
	Label       string `json:"label,omitempty"`
	Icon        string `json:"icon,omitempty"`
	URLTemplate string `json:"url_template"`
	Condition   string `json:"condition,omitempty"`
	Description string `json:"description,omitempty"`
	SortOrder   int    `json:"sort_order"`
	Enabled     bool   `json:"enabled"`
	Locked      bool   `json:"locked"` // links.yaml-owned: API refuses writes
	Origin      string `json:"origin"` // "file" (links.yaml) | "api" (DB)
	// InvalidScheme marks a STORED template whose literal prefix fails
	// the 8.4 allowlist (legacy rows predating the save-time gate, or a
	// drifted links.yaml entry): the equivalent admin check the spec
	// asks for — the config surface reports the offender, the render
	// path drops its links, and the doctor story rides this flag.
	InvalidScheme bool `json:"invalid_scheme,omitempty"`
}

// annotateLinkScheme stamps the stored-offender flag on one list
// response (never persisted — the DB row keeps its bytes).
func annotateLinkScheme(links []linkTemplate) []linkTemplate {
	for i := range links {
		links[i].InvalidScheme = template.ValidateURLTemplateScheme(links[i].URLTemplate) != nil
	}
	return links
}

func (s *Server) routesTemplates(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/config/vars", s.handleVarsList)
	m.HandleFunc("PUT /api/v1/config/vars", s.handleVarsSet)
	m.HandleFunc("DELETE /api/v1/config/vars/{name}", s.handleVarsDelete)
	m.HandleFunc("GET /api/v1/config/links", s.handleRunLinksList)
	m.HandleFunc("PUT /api/v1/config/links", s.handleRunLinksReplace)
	m.HandleFunc("DELETE /api/v1/config/links/{name}", s.handleRunLinksDelete)
	m.HandleFunc("POST /api/v1/config/links/preview", s.handleRunLinksPreview)
}

// --- template vars ------------------------------------------------------------

func (s *Server) handleVarsList(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): template vars interpolate
	// into EVERY org's rendered links/issues — the config family is
	// instance-plane for org-stamped callers.
	if !s.instancePlaneGate(w, r, "template vars") {
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": s.vars.Payload(r.Context())})
}

func (s *Server) handleVarsSet(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW, before the body parses (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "template vars") {
		return
	}
	var body struct {
		Vars []struct {
			Name        string `json:"name"`
			Value       string `json:"value"`
			Description string `json:"description"`
		} `json:"vars"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Vars == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-vars-body",
			Message: "body needs a \"vars\" list: [{name, value, description?}]"})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	// One transaction for the whole list (SetMany): a mid-list failure
	// — bad name, locked name — rolls back instead of half-applying,
	// matching replaceLinks' all-or-nothing one screen below.
	entries := make([]config.VarEntry, 0, len(body.Vars))
	for _, e := range body.Vars {
		if strings.TrimSpace(e.Name) == "" {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-vars-body",
				Message: "each variable needs a name"})
			return
		}
		entries = append(entries, config.VarEntry{Name: e.Name, Value: e.Value, Description: e.Description})
	}
	if err := s.vars.SetMany(r.Context(), entries, p.Actor(), s.clientIP(r)); err != nil {
		s.writeVarErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": s.vars.Payload(r.Context())})
}

func (s *Server) handleVarsDelete(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "template vars") {
		return
	}
	name := r.PathValue("name")
	p := auth.PrincipalFromContext(r.Context())
	err := s.vars.Delete(r.Context(), name, p.Actor(), s.clientIP(r))
	if errors.Is(err, os.ErrNotExist) {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "var-not-found",
			Message: "no such template variable"})
		return
	}
	if err != nil {
		s.writeVarErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": s.vars.Payload(r.Context())})
}

func (s *Server) writeVarErr(w http.ResponseWriter, err error) {
	var nameErr *config.ErrVarName
	switch {
	case errors.Is(err, config.ErrVarLocked):
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "var-locked",
			Message:  err.Error(),
			Guidance: "this variable is pinned by the deployment (TESTORAMA_VARS_FILE / TESTORAMA_VAR_*); change it there"})
	case errors.As(err, &nameErr):
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-var-name", Message: err.Error()})
	default:
		s.writeErr(w, err)
	}
}

// --- link templates: config-dir surface -----------------------------------------

// buildRunLinksFn resolves the links.yaml layer: hot through the config
// manager when wired (links.yaml reloads live), else read once from the
// config dir at startup. Entries with scope test|defect belong to the
// triage prefill surface and are skipped here.
func (s *Server) buildRunLinksFn(opts Options) func() []map[string]any {
	if opts.Manager != nil {
		return func() []map[string]any {
			snap := opts.Manager.Current()
			if snap == nil || snap.Dir == nil {
				return nil
			}
			return snap.Dir.Links
		}
	}
	if s.cfg.ConfigDir == "" {
		return func() []map[string]any { return nil }
	}
	raw, err := os.ReadFile(s.cfg.ConfigDir + "/links.yaml")
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			s.log.Warn("links.yaml unreadable", "err", err.Error())
		}
		return func() []map[string]any { return nil }
	}
	var list []map[string]any
	if err := parseYAMLList(raw, &list); err != nil {
		s.log.Warn("links.yaml invalid", "err", err.Error())
		return func() []map[string]any { return nil }
	}
	return func() []map[string]any { return list }
}

// parseYAMLList decodes a YAML top-level list without strict keys —
// validation happens per-entry in parseRunLinks (strictness belongs to
// the surface that owns the entry).
func parseYAMLList(raw []byte, out *[]map[string]any) error {
	return yaml.NewDecoder(bytes.NewReader(raw)).Decode(out)
}

// parseRunLinks converts links.yaml entries into run link templates:
// scope ""/"run" entries parse, scope "test"/"defect" entries are skipped
// (triage prefill surface), anything else is loud.
func parseRunLinks(raw []map[string]any) ([]linkTemplate, error) {
	var out []linkTemplate
	names := map[string]bool{}
	for i, m := range raw {
		where := fmt.Sprintf("links.yaml: entry %d", i)
		scope, _ := m["scope"].(string)
		switch scope {
		case "test", "defect":
			continue // triage prefill templates (spec 12) — not run links
		case "", "run":
		default:
			return nil, fmt.Errorf("%s: unknown scope %q (run links use scope run; test|defect belong to the triage surface)", where, scope)
		}
		l := linkTemplate{Scope: "run", Enabled: true}
		bad := func(format string, args ...any) error {
			return fmt.Errorf("%s: %s", where, fmt.Sprintf(format, args...))
		}
		for k, v := range m {
			str := func() string {
				if s, ok := v.(string); ok {
					return s
				}
				return fmt.Sprintf("%v", v)
			}
			switch k {
			case "name":
				l.Name = strings.TrimSpace(str())
			case "scope":
				// read before the loop; accepted (run | "" — test|defect skipped)
			case "url", "url_template":
				l.URLTemplate = strings.TrimSpace(str())
			case "label":
				l.Label = str()
			case "icon":
				l.Icon = str()
			case "condition":
				l.Condition = strings.TrimSpace(str())
			case "description":
				l.Description = str()
			case "sort_order":
				if n, ok := v.(int); ok {
					l.SortOrder = n
				} else if _, err := fmt.Sscanf(str(), "%d", &l.SortOrder); err != nil {
					return nil, bad("sort_order must be an integer, got %q", str())
				}
			case "enabled":
				if b, ok := v.(bool); ok {
					l.Enabled = b
				} else {
					return nil, bad("enabled must be a boolean, got %q", str())
				}
			default:
				return nil, bad("unknown key %q (name, url, label, icon, condition, description, sort_order, enabled, scope)", k)
			}
		}
		if err := validateLink(l); err != nil {
			return nil, bad("%v", err)
		}
		if names[l.Name] {
			return nil, bad("duplicate link name %q", l.Name)
		}
		names[l.Name] = true
		l.Locked, l.Origin = true, "file"
		out = append(out, l)
	}
	return out, nil
}

// validateLink is the save-time check (PoC normalize semantics): name +
// url_template required, scope run-only, the template validates against
// the run namespaces, and an optional condition parses as an RSQL filter
// over the testRun fields.
func validateLink(l linkTemplate) error {
	if l.Name == "" || l.URLTemplate == "" {
		return fmt.Errorf("a link needs a 'name' and a 'url_template'")
	}
	if l.Scope != "run" {
		return fmt.Errorf("unknown link scope %q (this surface manages run links; prefill templates live in links.yaml with scope test|defect)", l.Scope)
	}
	if err := template.Validate(l.URLTemplate, RunNamespaces...); err != nil {
		return err
	}
	// Scheme allowlist on save (openspec add-security-gates 8.4,
	// link-templates delta): the literal prefix must open http(s)/mailto
	// — a javascript:/data: template never stores, and a variable can
	// never smuggle a scheme the prefix didn't already declare.
	if err := template.ValidateURLTemplateScheme(l.URLTemplate); err != nil {
		return err
	}
	if l.Condition != "" {
		if _, _, err := query.TestRunWhere(l.Condition); err != nil {
			return fmt.Errorf("bad condition %q: %w", l.Condition, err)
		}
	}
	return nil
}

// fileLinks returns the parsed links.yaml run entries (invalid file →
// none, already logged at load).
func (s *Server) fileLinks() []linkTemplate {
	if s.runLinksFn == nil {
		return nil
	}
	entries, err := parseRunLinks(s.runLinksFn())
	if err != nil {
		// A links.yaml that grew a bad run entry must not take down
		// renders: drop the file layer (loud) and keep the API layer.
		s.log.Warn("links.yaml run entries invalid", "err", err.Error())
		return nil
	}
	return entries
}

// dbLinks loads the API-managed (editable) layer.
func (s *Server) dbLinks(ctx context.Context) ([]linkTemplate, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT name, scope, COALESCE(label,''), COALESCE(icon,''), url_template,
		        COALESCE(condition,''), COALESCE(description,''), sort_order, enabled
		 FROM link_templates ORDER BY sort_order, name`))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []linkTemplate
	for rows.Next() {
		var l linkTemplate
		var enabled int
		if err := rows.Scan(&l.Name, &l.Scope, &l.Label, &l.Icon, &l.URLTemplate,
			&l.Condition, &l.Description, &l.SortOrder, &enabled); err != nil {
			return nil, err
		}
		l.Enabled, l.Origin = enabled != 0, "api"
		out = append(out, l)
	}
	return out, rows.Err()
}

// effectiveLinks is the merged set: links.yaml entries (locked) win over
// same-named API rows; sorted by (sort_order, name) like the PoC listing.
func (s *Server) effectiveLinks(ctx context.Context) ([]linkTemplate, error) {
	merged := map[string]linkTemplate{}
	for _, l := range s.fileLinks() {
		merged[l.Name] = l
	}
	api, err := s.dbLinks(ctx)
	if err != nil {
		return nil, err
	}
	for _, l := range api {
		if _, locked := merged[l.Name]; !locked {
			merged[l.Name] = l
		}
	}
	out := make([]linkTemplate, 0, len(merged))
	for _, l := range merged {
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// --- link templates: API --------------------------------------------------------

func (s *Server) handleRunLinksList(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): the run-link template
	// registry shapes every org's run surfaces.
	if !s.instancePlaneGate(w, r, "run-link templates") {
		return
	}
	links, err := s.effectiveLinks(r.Context())
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if links == nil {
		links = []linkTemplate{}
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"links":      annotateLinkScheme(links),
		"namespaces": RunNamespaces,
		"filters":    template.Filters,
	}})
}

// linkBody is one PUT entry; pointers keep "absent" distinguishable from
// zero (PoC defaults: enabled true, scope run).
type linkBody struct {
	Name        string  `json:"name"`
	URLTemplate string  `json:"url_template"`
	Scope       string  `json:"scope"`
	Label       *string `json:"label"`
	Icon        *string `json:"icon"`
	Condition   *string `json:"condition"`
	Description *string `json:"description"`
	SortOrder   int     `json:"sort_order"`
	Enabled     *bool   `json:"enabled"`
}

func (b linkBody) toTemplate() linkTemplate {
	l := linkTemplate{Name: strings.TrimSpace(b.Name), Scope: "run",
		URLTemplate: strings.TrimSpace(b.URLTemplate), SortOrder: b.SortOrder, Enabled: true}
	if b.Scope != "" {
		l.Scope = b.Scope
	}
	if b.Label != nil {
		l.Label = *b.Label
	}
	if b.Icon != nil {
		l.Icon = *b.Icon
	}
	if b.Condition != nil {
		l.Condition = strings.TrimSpace(*b.Condition)
	}
	if b.Description != nil {
		l.Description = *b.Description
	}
	if b.Enabled != nil {
		l.Enabled = *b.Enabled
	}
	return l
}

// handleLinksReplace swaps the API-managed layer (PoC PUT semantics: full
// replace, all-or-nothing). links.yaml entries are the deployment's — a
// PUT naming one is refused (locked wins, like template vars).
func (s *Server) handleRunLinksReplace(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW, before the body parses (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "run-link templates") {
		return
	}
	var body struct {
		Links []linkBody `json:"links"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Links == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-links-body",
			Message: "body needs a \"links\" list: [{name, url_template, …}]"})
		return
	}
	lockedNames := map[string]bool{}
	for _, l := range s.fileLinks() {
		lockedNames[l.Name] = true
	}
	seen := map[string]bool{}
	entries := make([]linkTemplate, 0, len(body.Links))
	for i, b := range body.Links {
		l := b.toTemplate()
		if err := validateLink(l); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-link",
				Message: fmt.Sprintf("links[%d]: %v", i, err)})
			return
		}
		if lockedNames[l.Name] {
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "link-locked",
				Message:  fmt.Sprintf("links[%d]: %q is owned by links.yaml (the deployment)", i, l.Name),
				Guidance: "rename the API link or move the definition out of links.yaml"})
			return
		}
		if seen[l.Name] {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-link",
				Message: fmt.Sprintf("links[%d]: duplicate name %q", i, l.Name)})
			return
		}
		seen[l.Name] = true
		entries = append(entries, l)
	}
	if err := s.replaceLinks(r.Context(), entries); err != nil {
		s.writeErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "links.set", Target: "config/links",
		After: map[string]any{"count": len(entries)}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"links": mustLinks(s, r)}})
}

// replaceLinks validates the whole set, then swaps the table in one
// transaction (all-or-nothing, PoC store_templates).
func (s *Server) replaceLinks(ctx context.Context, entries []linkTemplate) error {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM link_templates`)); err != nil {
		return err
	}
	for _, l := range entries {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO link_templates (name, scope, label, icon, url_template, condition, description, sort_order, enabled)
			 VALUES (?, 'run', ?, ?, ?, ?, ?, ?, ?)`),
			l.Name, l.Label, l.Icon, l.URLTemplate, l.Condition, l.Description,
			l.SortOrder, b2i(l.Enabled)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Server) handleRunLinksDelete(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "run-link templates") {
		return
	}
	name := r.PathValue("name")
	for _, l := range s.fileLinks() {
		if l.Name == name {
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "link-locked",
				Message:  fmt.Sprintf("%q is owned by links.yaml (the deployment)", name),
				Guidance: "remove it from links.yaml"})
			return
		}
	}
	if _, err := s.db.Write.ExecContext(r.Context(), s.db.Rebind(
		`DELETE FROM link_templates WHERE name = ?`), name); err != nil {
		s.writeErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "links.delete", Target: "config/links:" + name,
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"links": mustLinks(s, r)}})
}

func mustLinks(s *Server, r *http.Request) []linkTemplate {
	links, err := s.effectiveLinks(r.Context())
	if err != nil {
		s.log.Error("links list", "err", err.Error())
		return []linkTemplate{}
	}
	if links == nil {
		return []linkTemplate{}
	}
	return annotateLinkScheme(links)
}

// handleLinksPreview renders a candidate template against one run (the
// most recent by default): unresolved placeholders are reported, not
// failed — the config UI shows them while typing (PoC preview).
func (s *Server) handleRunLinksPreview(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): the preview is the links
	// family's editor companion — same plane, same gate.
	if !s.instancePlaneGate(w, r, "run-link templates") {
		return
	}
	var body struct {
		URLTemplate string `json:"url_template"`
		TestRunID   string `json:"testrun_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if strings.TrimSpace(body.URLTemplate) == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-preview-body",
			Message: "'url_template' is required"})
		return
	}
	if err := template.Validate(body.URLTemplate, RunNamespaces...); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-template", Message: err.Error()})
		return
	}
	// The preview sees what save sees (8.4): the scheme law fires on the
	// candidate while typing, not as a dead link after save.
	if err := template.ValidateURLTemplateScheme(body.URLTemplate); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-scheme", Message: err.Error()})
		return
	}
	it, props, ok := s.previewRun(r.Context(), body.TestRunID)
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "no-testrun",
			Message: "no test run to preview against"})
		return
	}
	rendered, err := template.Render(body.URLTemplate, s.runContext(r.Context(), it, props))
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-template", Message: err.Error()})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"testrun_id": it.ID, "url": rendered.Text, "missing": missingOrEmpty(rendered.Missing),
	}})
}

// missingOrEmpty renders a nil slice as [] (not null) on the wire.
func missingOrEmpty(m []string) []string {
	if len(m) == 0 {
		return []string{}
	}
	return m
}

// previewRun loads the named run (or the most recent one).
func (s *Server) previewRun(ctx context.Context, id string) (*query.TestRunItem, map[string]string, bool) {
	var it *query.TestRunItem
	if id != "" {
		item, err := s.q.GetTestRunItem(ctx, auth.OrgFromContext(ctx), id)
		if err != nil {
			return nil, nil, false
		}
		it = item
	} else {
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT id FROM testruns WHERE hidden = 0 ORDER BY created_at DESC LIMIT 1`))
		if err != nil {
			return nil, nil, false
		}
		defer rows.Close()
		var latest string
		for rows.Next() {
			_ = rows.Scan(&latest)
		}
		// The iteration's error is read, not dropped: the preview fails
		// closed (nil, nil, false) like every other read of this function.
		if err := rows.Err(); err != nil {
			return nil, nil, false
		}
		if latest == "" {
			return nil, nil, false
		}
		item, err := s.q.GetTestRunItem(ctx, auth.OrgFromContext(ctx), latest)
		if err != nil {
			return nil, nil, false
		}
		it = item
	}
	props, err := s.q.TestRunProps(ctx, auth.OrgFromContext(ctx), it.ID)
	if err != nil {
		return nil, nil, false
	}
	return it, props, true
}

// --- rendering -------------------------------------------------------------------

// renderRunLinks is the read-side hook every consumer calls (testRun
// detail, report status, preview): the effective, enabled templates whose
// condition matches the run, rendered to completion — a template with
// unresolved placeholders contributes no link (the PoC applicability
// rule). After the templates, the project repository pair's builder
// contributes its three links (add-project-git-link, design §5.1) — the
// owner's case is no template at all, so the old no-template
// short-circuit is gone; the setting is the only source of the address
// and a template link of the same name wins.
func (s *Server) renderRunLinks(ctx context.Context, it *query.TestRunItem, props map[string]string) []query.RunLink {
	links, err := s.effectiveLinks(ctx)
	if err != nil {
		s.log.Error("link templates unreadable", "err", err.Error())
		return nil
	}
	var out []query.RunLink
	templateNames := map[string]bool{} // the names a template link contributed — the builder skips them
	for _, l := range links {
		if !l.Enabled {
			continue
		}
		if !s.linkConditionMatch(ctx, l.Condition, it.ID) {
			continue
		}
		rendered, err := template.Render(l.URLTemplate, s.runContext(ctx, it, props))
		if err != nil {
			// Stored templates validated at save; a drifted links.yaml
			// entry is logged, never fatal.
			s.log.Warn("link template render failed", "link", l.Name, "err", err.Error())
			continue
		}
		if !rendered.Complete() {
			continue
		}
		// Scheme gate (catch-up review F3 + openspec add-security-gates
		// 8.4): templates validate syntax, not schemes — a stored
		// `javascript:`/`data:`/protocol-relative URL must never reach the
		// API or the embedded viewer. Absolute http(s) (host required) and
		// mailto (the spec's allowlist — a mailto: prefix on a variable
		// keeps working) pass; anything else is skipped and logged like a
		// failed render (defense in depth — the Vue layer also neutralizes,
		// but API consumers and the vendored viewer rely on the server).
		if u, perr := url.Parse(rendered.Text); perr != nil ||
			u.Scheme == "" || !template.SchemeAllowed(u.Scheme) ||
			(u.Scheme != "mailto" && u.Host == "") {
			s.log.Warn("link template rendered a non-allowed URL; skipped", "link", l.Name, "url", rendered.Text)
			continue
		}
		label := l.Label
		if label == "" {
			label = l.Name
		}
		out = append(out, query.RunLink{Name: l.Name, Label: label, Icon: l.Icon, URL: rendered.Text})
		templateNames[l.Name] = true
	}
	// The repository pair's three links (add-project-git-link, design
	// §5.1): after the templates, when the run's real project row
	// carries a pair. A template link of the same name wins (§5.3).
	if it.ProjectID != "" {
		out = append(out, s.buildRepoLinks(ctx, it.ProjectID, props, templateNames)...)
	}
	return out
}

// linkConditionMatch evaluates an RSQL condition against one run by
// reusing the query layer's compiled filter (exact filter-selector
// semantics, one indexed row read). Empty conditions always match;
// invalid ones never do (validated at save; defense in depth here).
func (s *Server) linkConditionMatch(ctx context.Context, cond, testRunID string) bool {
	if cond == "" {
		return true
	}
	where, args, err := query.TestRunWhere(cond)
	if err != nil || where == "" {
		return false
	}
	var one int
	q := s.db.Rebind("SELECT 1 FROM testruns l WHERE l.id = ? AND l.hidden = 0 AND (" + where + ")")
	scanArgs := append([]any{testRunID}, args...)
	err = s.db.Read.QueryRowContext(ctx, q, scanArgs...).Scan(&one)
	return err == nil
}

// runContext builds the template context for one run: {testrun.*} named
// like the filter selectors (group = project, build_* from properties),
// {props.*}, {var.*} (locked wins), {env.*} (allowlist).
func (s *Server) runContext(ctx context.Context, it *query.TestRunItem, props map[string]string) template.Context {
	status := it.Verdict
	if status == "" {
		// No stored verdict yet (live, results pending): derive the
		// presented verdict from the counters directly (same mapping as
		// model.PresentedVerdict over stored values).
		status = model.PresentedVerdict(string(it.Counters.CoarseVerdict()),
			it.Counters.NewFails, it.Counters.KnownFails, it.Counters.Total)
	}
	successRatio := 0.0
	if it.Counters.Total > 0 {
		successRatio = float64(it.Counters.Passed) / float64(it.Counters.Total)
	}
	run := map[string]any{
		"id":            it.ID,
		"group":         it.ProjectID,
		"external_ref":  it.ExternalRef,
		"title":         it.Title,
		"lifecycle":     it.Lifecycle,
		"verdict":       it.Verdict,
		"status":        status,
		"start":         it.StartedAt,
		"finished":      it.FinishedAt,
		"created":       it.CreatedAt,
		"passed":        it.Counters.Passed,
		"failed":        it.Counters.Failed,
		"broken":        it.Counters.Broken,
		"skipped":       it.Counters.Skipped,
		"unknown":       it.Counters.Unknown,
		"total":         it.Counters.Total,
		"flaky":         it.Counters.Flaky,
		"success_ratio": successRatio,
		// PoC run columns that are properties here (spec 04 selectors):
		"build_name":  props["build.name"],
		"build_order": props["build.order"],
		"build_url":   props["build.url"],
		"report_url":  props["report.url"],
	}
	propNS := make(map[string]any, len(props))
	for k, v := range props {
		propNS[k] = v
	}
	return template.Context{
		"testrun": run,
		"props":   propNS,
		// {var.*} resolves project > global > locked for run links
		// (add-project-properties; project vars over the global surface,
		// the deployment-locked layer still wins).
		"var": toAny(s.vars.EffectiveFor(ctx, it.ProjectID)),
		"env": toAny(s.vars.EnvVars()),
	}
}

func toAny(m map[string]string) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// renderStatusLinks renders run links into the report status link shape
// (the minimal read-side function the reports route merges into
// Status.Links — internal/reports itself stays engine-free).
func (s *Server) renderStatusLinks(ctx context.Context, it *query.TestRunItem, props map[string]string) []reports.StatusLink {
	links := s.renderRunLinks(ctx, it, props)
	if len(links) == 0 {
		return nil
	}
	out := make([]reports.StatusLink, 0, len(links))
	for _, l := range links {
		out = append(out, reports.StatusLink{Label: l.Label, URL: l.URL, Value: l.Value})
	}
	return out
}

// buildRepoLinks is the project repository pair's builder (openspec
// add-project-git-link, design §5.1): when the project's row carries a
// pair, it reads the run's values, validates each (design §3's grammars)
// and renders the provider's three templates through template.Render —
// the same engine, the same grammar and the same scheme gate — over the
// context {"repo": {commit, branch, merge_request}}. An absent or invalid
// value is left out of the context, so the engine reports the placeholder
// missing and the link drops (the engine's own rule); a name a template
// link already rendered is skipped (design §5.3: the template wins). The
// address is the STORED pair alone — the run supplies values, never
// addresses — and nothing here ever dials the repository host.
func (s *Server) buildRepoLinks(ctx context.Context, projectID string, props map[string]string, taken map[string]bool) []query.RunLink {
	row, err := dbqueries.NewRebind(s.db.Read, s.db.Rebind).GetProjectRepo(ctx, projectID, auth.OrgFromContext(ctx))
	if err != nil {
		// A read failure is logged, never fatal — the same degrade the
		// template lane takes for an unreadable links.yaml.
		s.log.Warn("project repository pair unreadable", "project", projectID, "err", err.Error())
		return nil
	}
	if row.RepoUrl == "" {
		return nil // no pair, no links
	}
	// The reader (design §5.1): the sha from git.commit, else the
	// upload-environment table in the plugin's order; the branch and the
	// merge-request id from their own keys.
	commit := ""
	for _, k := range []string{"git.commit", "git_sha", "GIT_SHA", "GITHUB_SHA", "CI_COMMIT_SHA"} {
		if v := props[k]; v != "" {
			commit = v
			break
		}
	}
	branch := props["git.branch"]
	mergeRequest := props["git.merge_request"]
	repoCtx := template.Context{"repo": {}}
	if repo.ValidCommitSHA(commit) {
		repoCtx["repo"]["commit"] = commit
	}
	if repo.ValidBranchName(branch) {
		repoCtx["repo"]["branch"] = branch
	}
	if repo.ValidMergeRequestID(mergeRequest) {
		repoCtx["repo"]["merge_request"] = mergeRequest
	}
	var out []query.RunLink
	for _, tp := range repo.Templates(row.RepoProvider) {
		if taken[tp.Name] {
			continue
		}
		// {base} is the stored address, the template's literal prefix —
		// ValidateURLTemplateScheme holds by construction, and every run
		// value is percent-encoded as a path segment by the engine.
		rendered, rerr := template.Render(strings.Replace(tp.Template, "{base}", row.RepoUrl, 1), repoCtx)
		if rerr != nil || !rendered.Complete() {
			continue // the placeholder's value is absent or invalid
		}
		// The same scheme gate the template lane answers to (defense in
		// depth: the stored pair passed R3/R4b at the seam already).
		if u, perr := url.Parse(rendered.Text); perr != nil ||
			u.Scheme == "" || !template.SchemeAllowed(u.Scheme) || u.Host == "" {
			s.log.Warn("repository link rendered a non-allowed URL; skipped", "link", tp.Name, "url", rendered.Text)
			continue
		}
		out = append(out, query.RunLink{Name: tp.Name, Label: tp.Label, URL: rendered.Text,
			Value: repoValueFor(tp.Name, repoCtx)})
	}
	return out
}

// repoValueFor reads the run's own value back off the context (present
// entries only — a dropped link's value never rides another link).
func repoValueFor(name string, ctx template.Context) string {
	if v, ok := ctx["repo"][name].(string); ok {
		return v
	}
	return ""
}
