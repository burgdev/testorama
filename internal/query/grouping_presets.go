// Grouping presets (openspec fix-dashboards-grouping): the saved-filter
// pattern applied to the grouping dimension picker — named, one-click,
// deep-linkable grouping presets. Scope personal = the viewer's
// favorites; scope project = a maintainer-published template. Context
// is the picker surface ('testruns' | 'dashboard'); group_by carries
// the comma-joined group keys in the same grammar the lists and the
// widget batch speak (up to 3 keys, the runGroupsCore law).
package query

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
)

// preset scope + context vocabularies (the CHECK constraints of
// migration 00047 mirrored in code).
const (
	PresetScopePersonal = "personal"
	PresetScopeProject  = "project"
	PresetContextRuns   = "testruns"
	PresetContextBoard  = "dashboard"
)

// GroupingPreset is one stored grouping preset row.
type GroupingPreset struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	Context   string `json:"context"`
	GroupBy   string `json:"groupBy"`
	Scope     string `json:"scope"`
	Owner     string `json:"owner,omitempty"`
	Favorite  bool   `json:"favorite"`
	Position  int    `json:"position"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// GroupingPresetViewer is the resolved caller for preset reads and
// writes (the DashboardViewer shape: the saved-filter FilterViewer
// minus the group lane — presets have only personal|project scopes).
// nil means an unrestricted caller (none-mode single admin).
type GroupingPresetViewer struct {
	Actor string // "user:<id>" | "key:<id>" | "admin" | "anonymous"
	// SharedWrite marks maintainer+ in this project
	// (project-settings:write): may save and edit project templates.
	SharedWrite bool
	// Admin marks the global-admin flag / none-mode.
	Admin bool
}

// sees reports whether the viewer may READ the preset (personal = the
// owner, project = everyone).
func (gv *GroupingPresetViewer) sees(p *GroupingPreset) bool {
	if gv == nil || gv.Admin {
		return true
	}
	switch p.Scope {
	case PresetScopeProject:
		return true
	default: // personal
		return p.Owner == gv.Actor
	}
}

// edits reports whether the viewer may MODIFY or DELETE the preset:
// personal = the owner, project = maintainer+.
func (gv *GroupingPresetViewer) edits(p *GroupingPreset) bool {
	if gv == nil || gv.Admin {
		return true
	}
	if p.Scope == PresetScopePersonal {
		return p.Owner == gv.Actor
	}
	return gv.SharedWrite
}

func validPresetScope(scope string) bool {
	return scope == PresetScopePersonal || scope == PresetScopeProject
}

func validPresetContext(c string) bool {
	return c == PresetContextRuns || c == PresetContextBoard
}

// validatePresetGroupBy checks the comma-joined group keys: 1-3 keys,
// each 1-128 chars without control characters, no leading underscore
// (the widget grammar's hidden-internal-key law).
func validatePresetGroupBy(groupBy string) *ingest.APIError {
	keys := strings.Split(groupBy, ",")
	if len(keys) > 3 {
		return badReq("bad-preset-body", "at most 3 group keys per preset")
	}
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" || len(k) > 128 {
			return badReq("bad-preset-body", "each group key must be 1-128 chars")
		}
		if strings.HasPrefix(k, "_") {
			return badReq("bad-preset-body", "internal group keys (leading _) are not presettable")
		}
		if strings.ContainsAny(k, "\x00\r\n\t") {
			return badReq("bad-preset-body", "group keys must not contain control characters")
		}
	}
	return nil
}

// ListGroupingPresets answers the presets a viewer sees, optional
// context filter, ordered favorites-first then position, name.
func (s *Service) ListGroupingPresets(ctx context.Context, org, project, contextSel string, gv *GroupingPresetViewer) ([]GroupingPreset, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	if contextSel != "" && !validPresetContext(contextSel) {
		return nil, badReq("bad-preset-context", "context must be one of testruns|dashboard")
	}
	q := `SELECT id, project_id, name, context, group_by, scope, owner, favorite, position, created_at, updated_at
		FROM grouping_presets WHERE project_id = ?`
	args := []any{project}
	if contextSel != "" {
		q += " AND context = ?"
		args = append(args, contextSel)
	}
	q += " ORDER BY favorite DESC, position, name"
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []GroupingPreset{}
	for rows.Next() {
		var p GroupingPreset
		var fav int
		if err := rows.Scan(&p.ID, &p.ProjectID, &p.Name, &p.Context, &p.GroupBy,
			&p.Scope, &p.Owner, &fav, &p.Position, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, s.internalQ(err)
		}
		p.Favorite = fav == 1
		if gv.sees(&p) {
			out = append(out, p)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// CreateGroupingPreset validates and stores one preset. Scope omitted =
// personal (the safe default; the shared template plane is opt-in and
// maintainer-gated at write, exactly like saved filters).
func (s *Service) CreateGroupingPreset(ctx context.Context, org, project, name, contextSel, groupBy, scope string, favorite bool, position int, gv *GroupingPresetViewer) (*GroupingPreset, *ingest.APIError) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return nil, badReq("bad-preset-body", "name must be 1-128 chars")
	}
	if strings.ContainsAny(name, "\x00\r\n\t") {
		return nil, badReq("bad-preset-body", "name must not contain control characters")
	}
	if contextSel == "" {
		contextSel = PresetContextRuns
	}
	if !validPresetContext(contextSel) {
		return nil, badReq("bad-preset-body", "context must be one of testruns|dashboard")
	}
	groupBy = strings.TrimSpace(groupBy)
	if aerr := validatePresetGroupBy(groupBy); aerr != nil {
		return nil, aerr
	}
	if scope == "" {
		scope = PresetScopePersonal
	}
	if !validPresetScope(scope) {
		return nil, badReq("bad-preset-body", "scope must be one of personal|project, got %q", scope)
	}
	if scope != PresetScopePersonal && gv != nil && !gv.SharedWrite && !gv.Admin {
		return nil, &ingest.APIError{Status: 403, Code: "preset-scope-forbidden",
			Message:  "publishing project templates requires the maintainer role in this project",
			Guidance: "save a personal favorite instead; a maintainer (project-settings:write) curates templates"}
	}
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	owner := ""
	if scope == PresetScopePersonal && gv != nil {
		owner = gv.Actor
	}
	now := time.Now().UnixMilli()
	fav := 0
	if favorite {
		fav = 1
	}
	p := &GroupingPreset{ID: ids.New(), ProjectID: project, Name: name, Context: contextSel,
		GroupBy: groupBy, Scope: scope, Owner: owner, Favorite: favorite, Position: position,
		CreatedAt: now, UpdatedAt: now}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO grouping_presets (id, org_id, project_id, name, context, group_by, scope, owner, favorite, position, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		p.ID, org, p.ProjectID, p.Name, p.Context, p.GroupBy, p.Scope, p.Owner, fav, p.Position, p.CreatedAt, p.UpdatedAt); err != nil {
		return nil, s.internalQ(err)
	}
	return p, nil
}

// getPresetRow loads one row with read scoping (an invisible preset is
// a 404, never a 403 — no oracle, the saved-filter law).
// A read that FAILS answers the reporter's 500 for the caller to
// return: a failed read is not a missing preset.
func (s *Service) getPresetRow(ctx context.Context, project, id string, gv *GroupingPresetViewer) (*GroupingPreset, bool, *ingest.APIError) {
	var p GroupingPreset
	var fav int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id, project_id, name, context, group_by, scope, owner, favorite, position, created_at, updated_at
		 FROM grouping_presets WHERE id = ? AND project_id = ?`), id, project).
		Scan(&p.ID, &p.ProjectID, &p.Name, &p.Context, &p.GroupBy, &p.Scope, &p.Owner,
			&fav, &p.Position, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !gv.sees(&p)) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, s.internalQ(err)
	}
	p.Favorite = fav == 1
	return &p, true, nil
}

// UpdateGroupingPreset merges changes into one preset: content edits
// (name, groupBy, position) and the owner's favorite star need edit
// rights; re-scoping is management (maintainer+).
func (s *Service) UpdateGroupingPreset(ctx context.Context, org, project, id string,
	name, groupBy, scope *string, favorite *bool, position *int, gv *GroupingPresetViewer) (*GroupingPreset, *ingest.APIError) {
	p, ok, aerr := s.getPresetRow(ctx, project, id, gv)
	if aerr != nil {
		return nil, aerr
	}
	if !ok {
		return nil, notFound("grouping-preset", id)
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" || len(n) > 128 || strings.ContainsAny(n, "\x00\r\n\t") {
			return nil, badReq("bad-preset-body", "name must be 1-128 chars without control characters")
		}
		p.Name = n
	}
	if groupBy != nil {
		g := strings.TrimSpace(*groupBy)
		if aerr := validatePresetGroupBy(g); aerr != nil {
			return nil, aerr
		}
		p.GroupBy = g
	}
	scopeChange := false
	if scope != nil && *scope != p.Scope {
		if !validPresetScope(*scope) {
			return nil, badReq("bad-preset-body", "scope must be one of personal|project")
		}
		if gv != nil && !gv.SharedWrite && !gv.Admin {
			return nil, &ingest.APIError{Status: 403, Code: "preset-scope-forbidden",
				Message:  "re-scoping a preset requires the maintainer role in this project",
				Guidance: "the scope boundary decides who sees the preset — only maintainers move it"}
		}
		p.Scope = *scope
		if p.Scope == PresetScopePersonal {
			p.Owner = ""
			if gv != nil {
				p.Owner = gv.Actor
			}
		} else {
			p.Owner = ""
		}
		scopeChange = true
	}
	if favorite != nil {
		p.Favorite = *favorite
	}
	if position != nil {
		p.Position = *position
	}
	// every mutation path needs edit rights on the (possibly re-scoped) row
	if !gv.edits(p) && !scopeChange {
		return nil, &ingest.APIError{Status: 403, Code: "preset-forbidden",
			Message:  "only the owner edits a personal preset; project templates are maintainer-curated",
			Guidance: "save your own favorite instead"}
	}
	p.UpdatedAt = time.Now().UnixMilli()
	fav := 0
	if p.Favorite {
		fav = 1
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE grouping_presets SET name = ?, group_by = ?, scope = ?, owner = ?, favorite = ?, position = ?, updated_at = ?
		 WHERE id = ? AND project_id = ?`),
		p.Name, p.GroupBy, p.Scope, p.Owner, fav, p.Position, p.UpdatedAt, id, project); err != nil {
		return nil, s.internalQ(err)
	}
	return p, nil
}

// DeleteGroupingPreset removes one preset (edit rights; an invisible
// preset is a 404).
func (s *Service) DeleteGroupingPreset(ctx context.Context, org, project, id string, gv *GroupingPresetViewer) *ingest.APIError {
	p, ok, aerr := s.getPresetRow(ctx, project, id, gv)
	if aerr != nil {
		return aerr
	}
	if !ok {
		return notFound("grouping-preset", id)
	}
	if !gv.edits(p) {
		return &ingest.APIError{Status: 403, Code: "preset-forbidden",
			Message:  "only the owner deletes a personal preset; project templates are maintainer-curated",
			Guidance: "a maintainer (project-settings:write) manages the shared template plane"}
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM grouping_presets WHERE id = ? AND project_id = ?`), id, project); err != nil {
		return s.internalQ(err)
	}
	return nil
}
