// Milestones service surface (openspec add-analytics-foundations,
// section 1): entity CRUD with rename/merge alias memory, manual
// assignment (always wins), the source-rule planes (the requirement_
// sources pattern), the audited Re-derive job with dry-run preview, and
// the typed-dimension registry (property_keys + label_kinds.type scans,
// overrides, named-group derived-field registration + materialization).
//
// The derivation ENGINE lives in internal/db (DeriveTestRunMilestone) —
// ingest calls it inside its property-write transactions; this surface
// is the operator side: manual assignments, merges, re-derivation, and
// settings. Route mounting is the server lane's; every method here is
// the service contract behind those routes.
package query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// --- items --------------------------------------------------------------------

// MilestoneItem is the list-surface entity (run counts + the section-2
// verdict + case census included — the readiness summary reads the same
// numbers the verdict rule orders by).
type MilestoneItem struct {
	model.Milestone
	RunCount    int64 `json:"runCount"`
	AliasCount  int64 `json:"aliasCount"`
	OpenDefects int64 `json:"openDefects"` // defects introduced in this milestone, not fixed
	// Verdict (section 2): the ordered rule over milestone_cases, frozen
	// at released ('' = no case stamps yet). VerdictAt is the last
	// (re)compute stamp.
	Verdict     string `json:"verdict"`
	VerdictAt   int64  `json:"verdictAt"`
	CaseTotal   int64  `json:"caseTotal"`  // cases stamped for this milestone
	CaseFailed  int64  `json:"caseFailed"` // NEW fails (not defect-linked)
	CaseBroken  int64  `json:"caseBroken"`
	CaseKnown   int64  `json:"caseKnown"`   // known fails (defect-linked at stamp)
	CaseUnknown int64  `json:"caseUnknown"` // unknown + skipped (not-run)
	CasePassed  int64  `json:"casePassed"`
}

// MilestoneSource is one stored source rule (either plane) as surfaced
// by the settings UI.
type MilestoneSource struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	PropertyKey  string `json:"propertyKey"`
	KeyPattern   string `json:"keyPattern"`
	NameTemplate string `json:"nameTemplate"`
	Kind         string `json:"kind"`
	Enabled      bool   `json:"enabled"`
	Position     int    `json:"position"`
	Origin       string `json:"origin"` // global | project
	Hidden       bool   `json:"hidden,omitempty"`
	UpdatedAt    int64  `json:"updatedAt"`
	UpdatedBy    string `json:"updatedBy"`
}

// Source-plane origin labels.
const (
	mstSourceOriginGlobal  = "global"
	mstSourceOriginProject = "project"
)

// MilestoneSourceInput is the create/update payload.
type MilestoneSourceInput struct {
	Name         *string `json:"name"`
	PropertyKey  *string `json:"propertyKey"`
	KeyPattern   *string `json:"keyPattern"`
	NameTemplate *string `json:"nameTemplate"`
	Kind         *string `json:"kind"`
	Enabled      *bool   `json:"enabled"`
	Position     *int    `json:"position"`
}

func badMst(code, format string, a ...any) *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: code, Message: fmt.Sprintf(format, a...)}
}

// --- entity CRUD ---------------------------------------------------------------

// ListMilestones answers the milestones list (optionally filtered by
// status/kind; archived excluded unless asked).
func (s *Service) ListMilestones(ctx context.Context, org, project, status, kind string, includeArchived bool) ([]MilestoneItem, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	where := "m.project_id = ?"
	args := []any{project}
	if status != "" {
		if !model.ValidMilestoneStatus(status) {
			return nil, badMst("bad-milestone-status", "status %q is not open|released|archived", status)
		}
		where += " AND m.status = ?"
		args = append(args, status)
	} else if !includeArchived {
		where += " AND m.status <> 'archived'"
	}
	if kind != "" {
		if !model.ValidMilestoneKind(kind) {
			return nil, badMst("bad-milestone-kind", "kind %q is not milestone|iteration", kind)
		}
		where += " AND m.kind = ?"
		args = append(args, kind)
	}
	// The milestone census subselects (verdict + readiness counters —
	// milestone_cases aggregates; kept as correlated subselects because
	// milestone lists are small and the row shape stays trivial).
	const mstCaseCensus = `
	       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id), 0),
	       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status = 'failed' AND mc.known = 0), 0),
	       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status = 'broken'), 0),
	       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status = 'failed' AND mc.known = 1), 0),
	       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status IN ('unknown', 'skipped')), 0),
	       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status = 'passed'), 0)`

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT m.id, m.project_id, m.name, m.kind, m.status, m.origin, COALESCE(m.tracker_ref,''),
		       COALESCE(m.starts_at,0), COALESCE(m.ends_at,0), COALESCE(m.released_at,0),
		       COALESCE(m.description,''), m.created_at, m.updated_at, COALESCE(m.updated_by,''),
		       COALESCE(m.verdict,''), COALESCE(m.verdict_at,0),`+mstCaseCensus+`,
		       (SELECT COUNT(*) FROM testruns t WHERE t.milestone_id = m.id),
		       (SELECT COUNT(*) FROM milestone_aliases a WHERE a.milestone_id = m.id),
		       (SELECT COUNT(*) FROM defects d WHERE d.introduced_milestone_id = m.id
		         AND d.state IN ('new','known'))
		FROM milestones m WHERE `+where+`
		ORDER BY m.created_at DESC, m.id`), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []MilestoneItem{}
	for rows.Next() {
		var it MilestoneItem
		if err := rows.Scan(&it.ID, &it.ProjectID, &it.Name, &it.Kind, &it.Status, &it.Origin,
			&it.TrackerRef, &it.StartsAt, &it.EndsAt, &it.ReleasedAt, &it.Description,
			&it.CreatedAt, &it.UpdatedAt, &it.UpdatedBy, &it.Verdict, &it.VerdictAt,
			&it.CaseTotal, &it.CaseFailed, &it.CaseBroken, &it.CaseKnown, &it.CaseUnknown, &it.CasePassed,
			&it.RunCount, &it.AliasCount, &it.OpenDefects); err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// GetMilestone answers one entity (with its aliases).
func (s *Service) GetMilestone(ctx context.Context, org, project, id string) (*MilestoneItem, []string, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, nil, aerr
	}
	var it MilestoneItem
	// mstCaseCensus (declared at ListMilestones): the verdict + case
	// counters subselects shared by both list reads.
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT m.id, m.project_id, m.name, m.kind, m.status, m.origin, COALESCE(m.tracker_ref,''),
		       COALESCE(m.starts_at,0), COALESCE(m.ends_at,0), COALESCE(m.released_at,0),
		       COALESCE(m.description,''), m.created_at, m.updated_at, COALESCE(m.updated_by,''),
		       COALESCE(m.verdict,''), COALESCE(m.verdict_at,0),
		       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id), 0),
		       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status = 'failed' AND mc.known = 0), 0),
		       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status = 'broken'), 0),
		       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status = 'failed' AND mc.known = 1), 0),
		       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status IN ('unknown', 'skipped')), 0),
		       COALESCE((SELECT COUNT(*) FROM milestone_cases mc WHERE mc.milestone_id = m.id AND mc.status = 'passed'), 0),
		       (SELECT COUNT(*) FROM testruns t WHERE t.milestone_id = m.id),
		       (SELECT COUNT(*) FROM milestone_aliases a WHERE a.milestone_id = m.id),
		       (SELECT COUNT(*) FROM defects d WHERE d.introduced_milestone_id = m.id
		         AND d.state IN ('new','known'))
		FROM milestones m WHERE m.id = ? AND m.project_id = ?`), id, project).
		Scan(&it.ID, &it.ProjectID, &it.Name, &it.Kind, &it.Status, &it.Origin,
			&it.TrackerRef, &it.StartsAt, &it.EndsAt, &it.ReleasedAt, &it.Description,
			&it.CreatedAt, &it.UpdatedAt, &it.UpdatedBy, &it.Verdict, &it.VerdictAt,
			&it.CaseTotal, &it.CaseFailed, &it.CaseBroken, &it.CaseKnown, &it.CaseUnknown, &it.CasePassed,
			&it.RunCount, &it.AliasCount, &it.OpenDefects)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, notFound("milestone", id)
	}
	if err != nil {
		return nil, nil, s.internalQ(err)
	}
	arows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT name FROM milestone_aliases WHERE milestone_id = ? AND project_id = ? ORDER BY name`), id, project)
	if err != nil {
		return nil, nil, s.internalQ(err)
	}
	defer func() { _ = arows.Close() }()
	aliases := []string{}
	for arows.Next() {
		var n string
		if err := arows.Scan(&n); err != nil {
			return nil, nil, s.internalQ(err)
		}
		aliases = append(aliases, n)
	}
	if err := arows.Err(); err != nil {
		return nil, nil, s.internalQ(err)
	}
	return &it, aliases, nil
}

// getMilestoneRow loads the entity for guard checks.
func (s *Service) getMilestoneRow(ctx context.Context, project, id string) (*model.Milestone, error) {
	var m model.Milestone
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT id, project_id, name, kind, status, origin, created_at, updated_at
		FROM milestones WHERE id = ? AND project_id = ?`), id, project).
		Scan(&m.ID, &m.ProjectID, &m.Name, &m.Kind, &m.Status, &m.Origin, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// CreateMilestone mints a manual-origin entity (the operator path; the
// ingest path auto-materializes through the engine).
func (s *Service) CreateMilestone(ctx context.Context, org, project, actor, name, kind string,
	startsAt, endsAt int64, description string) (*MilestoneItem, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	name = strings.TrimSpace(name)
	if !model.ValidMilestoneName(name) {
		return nil, badMst("bad-milestone-name", "milestone name must be 1..%d chars, no control characters", model.MilestoneNameMax)
	}
	if kind == "" {
		kind = model.MilestoneKindMilestone
	}
	if !model.ValidMilestoneKind(kind) {
		return nil, badMst("bad-milestone-kind", "kind %q is not milestone|iteration", kind)
	}
	now := time.Now().UnixMilli()
	// GRAMMAR FIX (add-security-gates 4.2, found by the Postgres tenancy
	// matrix): ids.NewWithPrefix mints prefix+32-hex = 36 chars — over the
	// VARCHAR(30) id grammar law (SQLite ignores lengths; Postgres 500s).
	// model.NewID mints the 26-char ULID body the schema comment pins.
	id := model.NewID("mst_")
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	// Alias-shadowing guard: a name that already resolves as an ALIAS of
	// another milestone must not become a new entity's name — the exact-
	// name-first resolution would otherwise fork the namespace (every
	// later ingest of the name lands on the new entity, silently
	// stranding the aliased one). One name, one resolution: 409.
	var aliasOwner string
	err = tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT milestone_id FROM milestone_aliases WHERE project_id = ? AND name = ?`),
		project, name).Scan(&aliasOwner)
	if err == nil {
		return nil, &ingest.APIError{Status: 409, Code: "alias-conflict",
			Message:  fmt.Sprintf("%q already resolves as an alias of another milestone in this project", name),
			Guidance: "merge into the milestone the alias points at, or pick another name"}
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, s.internalQ(err)
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO milestones (id, org_id, project_id, name, kind, status, origin,
			starts_at, ends_at, description, created_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, 'open', 'manual', ?, ?, ?, ?, ?, ?)`),
		id, org, project, name, kind, nullableMs(startsAt), nullableMs(endsAt),
		strings.TrimSpace(description), now, now, actor); err != nil {
		if isUniqueViolationMst(err) {
			return nil, badMst("milestone-name-taken", "milestone %q already exists in this project", name)
		}
		return nil, s.internalQ(err)
	}
	if err := s.emitMstEvent(ctx, tx, model.EventMilestoneCreated, project, "", actor, map[string]any{
		"milestoneId": id, "name": name, "kind": kind, "origin": model.MilestoneOriginManual}); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	it, _, aerr := s.GetMilestone(ctx, org, project, id)
	return it, aerr
}

func nullableMs(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

// UpdateMilestone patches status/dates/description/kind and RENAMES
// (keeping the old name resolving as an alias — the rename half of the
// merge memory: CI still on the old name lands on the same entity).
// Releasing stamps released_at.
func (s *Service) UpdateMilestone(ctx context.Context, org, project, id, actor string,
	name, status, kind, description *string, startsAt, endsAt *int64) (*MilestoneItem, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	cur, err := s.getMilestoneRow(ctx, project, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("milestone", id)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	sets := []string{}
	args := []any{}
	oldName := ""
	if name != nil {
		n := strings.TrimSpace(*name)
		if !model.ValidMilestoneName(n) {
			return nil, badMst("bad-milestone-name", "milestone name must be 1..%d chars", model.MilestoneNameMax)
		}
		if n != cur.Name {
			oldName = cur.Name
			sets = append(sets, "name = ?")
			args = append(args, n)
			// Alias-shadowing guard (the rename half): the NEW name must
			// not resolve as another entity's alias — same hole as create.
			var aliasOwner string
			err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
				`SELECT milestone_id FROM milestone_aliases WHERE project_id = ? AND name = ?`),
				project, n).Scan(&aliasOwner)
			if err == nil && aliasOwner != id {
				return nil, &ingest.APIError{Status: 409, Code: "alias-conflict",
					Message:  fmt.Sprintf("%q already resolves as an alias of another milestone in this project", n),
					Guidance: "merge into the milestone the alias points at, or pick another name"}
			}
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, s.internalQ(err)
			}
		}
	}
	if status != nil {
		if !model.ValidMilestoneStatus(*status) {
			return nil, badMst("bad-milestone-status", "status %q is not open|released|archived", *status)
		}
		sets = append(sets, "status = ?")
		args = append(args, *status)
		if *status == model.MilestoneReleased && cur.Status != model.MilestoneReleased {
			sets = append(sets, "released_at = ?")
			args = append(args, time.Now().UnixMilli())
		}
	}
	if kind != nil {
		if !model.ValidMilestoneKind(*kind) {
			return nil, badMst("bad-milestone-kind", "kind %q is not milestone|iteration", *kind)
		}
		sets = append(sets, "kind = ?")
		args = append(args, *kind)
	}
	if description != nil {
		sets = append(sets, "description = ?")
		args = append(args, strings.TrimSpace(*description))
	}
	if startsAt != nil {
		sets = append(sets, "starts_at = ?")
		args = append(args, nullableMs(*startsAt))
	}
	if endsAt != nil {
		sets = append(sets, "ends_at = ?")
		args = append(args, nullableMs(*endsAt))
	}
	if len(sets) == 0 {
		it, _, aerr := s.GetMilestone(ctx, org, project, id)
		return it, aerr
	}
	now := time.Now().UnixMilli()
	sets = append(sets, "updated_at = ?", "updated_by = ?")
	args = append(args, now, actor, id, project)
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE milestones SET `+strings.Join(sets, ", ")+` WHERE id = ? AND project_id = ?`), args...); err != nil {
		if isUniqueViolationMst(err) {
			return nil, badMst("milestone-name-taken", "milestone name %q already exists in this project", *name)
		}
		return nil, s.internalQ(err)
	}
	// Section 2 wiring — THE VERDICT FREEZE: ENTERING the frozen set
	// (open -> released/archived) stamps the FINAL verdict from the
	// freshest case census in the SAME transaction (fill + forced
	// recompute — force bypasses the frozen guard that every later
	// recompute honors). A transition WITHIN the frozen set
	// (released -> archived, a retirement) never re-stamps — the pair
	// (census, verdict) frozen at release is the snapshot. Leaving the
	// frozen set (manual unrelease) re-enables the LIVE fill + recompute
	// in the same transaction, so the verdict tracks current truth again.
	wasFrozen := cur.Status == model.MilestoneReleased || cur.Status == model.MilestoneArchived
	if status != nil && (*status == model.MilestoneReleased || *status == model.MilestoneArchived) && !wasFrozen {
		if _, err := s.db.FillMilestoneCases(ctx, tx, id, now, true); err != nil {
			return nil, s.internalQ(err)
		}
		if _, _, err := s.db.RecomputeMilestoneVerdict(ctx, tx, id, now, true); err != nil {
			return nil, s.internalQ(err)
		}
	}
	if status != nil && *status == model.MilestoneOpen && wasFrozen {
		// Manual unrelease/unarchive: status is already open in this tx,
		// so the engine's guards are naturally off — fill + recompute live.
		if _, err := s.db.FillMilestoneCases(ctx, tx, id, now, false); err != nil {
			return nil, s.internalQ(err)
		}
		if _, _, err := s.db.RecomputeMilestoneVerdict(ctx, tx, id, now, false); err != nil {
			return nil, s.internalQ(err)
		}
	}
	// The rename keeps the old name resolving (alias) — but never shadows
	// an existing alias of ANOTHER entity (that conflict is a 409).
	if oldName != "" {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO milestone_aliases (org_id, project_id, milestone_id, name, created_at, created_by)
			VALUES (?, ?, ?, ?, ?, ?)`), org, project, id, oldName, now, actor); err != nil {
			if isUniqueViolationMst(err) {
				var owner string
				_ = tx.QueryRowContext(ctx, s.db.Rebind(
					`SELECT milestone_id FROM milestone_aliases WHERE project_id = ? AND name = ?`),
					project, oldName).Scan(&owner)
				if owner == id {
					// Already our alias (a rename back): keep it.
				} else {
					return nil, badMst("alias-conflict", "the old name %q is already an alias of another milestone", oldName)
				}
			} else {
				return nil, s.internalQ(err)
			}
		}
	}
	if err := s.emitMstEvent(ctx, tx, model.EventMilestoneUpdated, project, "", actor, map[string]any{
		"milestoneId": id, "renamedFrom": oldName}); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	it, _, aerr := s.GetMilestone(ctx, org, project, id)
	return it, aerr
}

// DeleteMilestone refuses while runs are assigned (merge or unassign
// first); milestone_cases ride the cascade (the retention story belongs
// to released entities, which this guard makes explicit).
func (s *Service) DeleteMilestone(ctx context.Context, org, project, id, actor string) *ingest.APIError {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	var assigned int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM testruns WHERE milestone_id = ?`), id).Scan(&assigned); err != nil {
		return s.internalQ(err)
	}
	if assigned > 0 {
		return &ingest.APIError{Status: 409, Code: "milestone-assigned",
			Message:  fmt.Sprintf("milestone %s still has %d assigned runs", id, assigned),
			Guidance: "merge it into its successor (the old name keeps resolving) or unassign the runs first"}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM milestones WHERE id = ? AND project_id = ?`), id, project)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("milestone", id)
	}
	if err := s.emitMstEvent(ctx, tx, model.EventMilestoneDeleted, project, "", actor, map[string]any{
		"milestoneId": id}); err != nil {
		return s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// MergeMilestones repoints every run (source AND manual — a merge is an
// operator truth), moves the source's aliases, and keeps its name
// resolving as an alias of the target: a later ingest of the old name
// (the typo, the pre-rename tag) lands on the target instead of forking
// a fresh entity. The target may NOT be archived; self-merge refuses.
func (s *Service) MergeMilestones(ctx context.Context, org, project, fromID, intoID, actor string) (*MilestoneItem, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	if fromID == intoID {
		return nil, badMst("self-merge", "cannot merge a milestone into itself")
	}
	from, err := s.getMilestoneRow(ctx, project, fromID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("milestone", fromID)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	into, err := s.getMilestoneRow(ctx, project, intoID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("milestone", intoID)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	if into.Status == model.MilestoneArchived {
		return nil, badMst("target-archived", "cannot merge into an archived milestone")
	}
	now := time.Now().UnixMilli()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET milestone_id = ? WHERE milestone_id = ?`), intoID, fromID); err != nil {
		return nil, s.internalQ(err)
	}
	// Alias move — PORTABLE (no SQLite-only UPDATE OR IGNORE): the move
	// only rewrites milestone_id, which no unique key of milestone_aliases
	// covers (the PK is (project_id, name) and one name resolves to at
	// most one row per project), so a plain UPDATE cannot violate
	// anything on either dialect. Nothing is silently dropped.
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE milestone_aliases SET milestone_id = ? WHERE milestone_id = ?`), intoID, fromID); err != nil {
		return nil, s.internalQ(err)
	}
	// Defect milestone stamps survive the merge: repoint BEFORE the
	// delete — the FK's ON DELETE SET NULL would otherwise erase every
	// introduced/fixed stamp of the merged entity (the "regressed in 1.4
	// after fixed in 1.3" history must ride the merge target).
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE defects SET introduced_milestone_id = ? WHERE introduced_milestone_id = ?`), intoID, fromID); err != nil {
		return nil, s.internalQ(err)
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE defects SET fixed_milestone_id = ? WHERE fixed_milestone_id = ?`), intoID, fromID); err != nil {
		return nil, s.internalQ(err)
	}
	// milestone_cases: keep the surviving entity's stamps; the merged
	// entity's rows move too (latest wins — ON CONFLICT keeps the target's).
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO milestone_cases (milestone_id, org_id, project_id, case_id, testrun_id, status, known, created_at, updated_at)
		SELECT ?, org_id, project_id, case_id, testrun_id, status, known, created_at, ?
		FROM milestone_cases WHERE milestone_id = ?
		ON CONFLICT(milestone_id, case_id) DO NOTHING`), intoID, now, fromID); err != nil {
		return nil, s.internalQ(err)
	}
	// Section 2 wiring: the merged run set re-fills the TARGET's case
	// stamps (live truth over the moved memory rows — a case whose only
	// live evidence is now a target run gets the target's final result;
	// tombstoned memory survives the stale delete) and recomputes its
	// verdict; a released/archived target stays frozen (the engine's
	// fill skip + verdict guard keep the release pair intact — runs
	// merged in after the release wait for an unrelease).
	if _, err := s.db.FillMilestoneCases(ctx, tx, intoID, now, false); err != nil {
		return nil, s.internalQ(err)
	}
	if _, _, err := s.db.RecomputeMilestoneVerdict(ctx, tx, intoID, now, false); err != nil {
		return nil, s.internalQ(err)
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO milestone_aliases (org_id, project_id, milestone_id, name, created_at, created_by)
		VALUES (?, ?, ?, ?, ?, ?)`), org, project, intoID, from.Name, now, actor); err != nil {
		if !isUniqueViolationMst(err) {
			return nil, s.internalQ(err)
		}
		// The name already resolves (an alias row or the target's own
		// name): fine as long as it points at the target — a third
		// entity's resolution refuses.
		var owner string
		if err := tx.QueryRowContext(ctx, s.db.Rebind(
			`SELECT COALESCE((SELECT milestone_id FROM milestone_aliases WHERE project_id = ? AND name = ?), '')`),
			project, from.Name).Scan(&owner); err == nil && owner != "" && owner != intoID {
			return nil, badMst("alias-conflict", "the merged name %q resolves to a different milestone", from.Name)
		}
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM milestones WHERE id = ?`), fromID); err != nil {
		return nil, s.internalQ(err)
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE milestones SET updated_at = ?, updated_by = ? WHERE id = ?`), now, actor, intoID); err != nil {
		return nil, s.internalQ(err)
	}
	if err := s.emitMstEvent(ctx, tx, model.EventMilestoneMerged, project, "", actor, map[string]any{
		"fromMilestoneId": fromID, "intoMilestoneId": intoID, "keptName": from.Name}); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	it, _, aerr := s.GetMilestone(ctx, org, project, intoID)
	return it, aerr
}

// --- manual assignment ---------------------------------------------------------

// AssignTestRunMilestone writes the MANUAL assignment (source='manual';
// manual always wins — derivation never overwrites it). milestoneID=""
// CLEARS the assignment and re-derives from the current rules (the
// Opus law: "clearing a manual assignment re-derives"). Foreign
// milestone ids — another project's, another org's — refuse with the
// SAME 404 as unknown ids (no existence oracle; the family's posture).
func (s *Service) AssignTestRunMilestone(ctx context.Context, org, project, testRunID, milestoneID, actor string) (*ingest.APIError, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	// The run must exist IN this project. milestone_id rides along: the
	// assignment move affects BOTH sides (the milestone that loses the
	// run re-fills too — section 2's rollup wiring).
	var runProject, runOldMst string
	var oldMst sql.NullString
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT project_id, milestone_id FROM testruns WHERE id = ?`), testRunID).Scan(&runProject, &oldMst)
	if oldMst.Valid {
		runOldMst = oldMst.String
	}
	if errors.Is(err, sql.ErrNoRows) || (err == nil && runProject != project) {
		return nil, notFound("testrun", testRunID)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if milestoneID != "" {
		// Ownership + assignability: the milestone must belong to the
		// SAME project as the run (a foreign id is indistinguishable
		// from an unknown one — the 404 carries no existence signal)
		// and be an ASSIGNABLE target — kind='milestone',
		// status != archived. Iterations are date-window entities whose
		// membership is computed (created_at ∈ window); archived entities
		// are retired from new assignments (merge them away instead).
		var mstKind, mstStatus string
		err := tx.QueryRowContext(ctx, s.db.Rebind(
			`SELECT kind, status FROM milestones WHERE id = ? AND project_id = ?`), milestoneID, project).Scan(&mstKind, &mstStatus)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("milestone", milestoneID)
		}
		if err != nil {
			return nil, s.internalQ(err)
		}
		if mstKind == model.MilestoneKindIteration {
			return nil, &ingest.APIError{Status: 400, Code: "milestone-not-assignable",
				Message:  fmt.Sprintf("milestone %s is an iteration (a date-window entity)", milestoneID),
				Guidance: "iterations compute membership from run created_at; assign runs to kind=milestone entities"}
		}
		if mstStatus == model.MilestoneArchived {
			return nil, &ingest.APIError{Status: 409, Code: "milestone-archived",
				Message:  fmt.Sprintf("milestone %s is archived", milestoneID),
				Guidance: "archived milestones take no new assignments; merge runs into an open/released milestone instead"}
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE testruns SET milestone_id = ?, milestone_source = 'manual' WHERE id = ?`),
			milestoneID, testRunID); err != nil {
			return nil, s.internalQ(err)
		}
		// Section 2 wiring: membership moved — re-fill both sides' case
		// stamps + verdicts inside the SAME transaction (a LIVE run fills
		// nothing yet; its finish stamp arrives via the rollup job).
		now := time.Now().UnixMilli()
		for _, m := range []string{milestoneID, runOldMst} {
			if err := s.fillMilestoneTx(ctx, tx, m, now); err != nil {
				return nil, s.internalQ(err)
			}
		}
		if err := s.emitMstEvent(ctx, tx, model.EventMilestoneAssigned, project, testRunID, actor, map[string]any{
			"milestoneId": milestoneID, "source": model.TestRunMilestoneSourceManual}); err != nil {
			return nil, s.internalQ(err)
		}
	} else {
		// Clear + re-derive: the pair is reset so the engine may derive.
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE testruns SET milestone_id = NULL, milestone_source = NULL WHERE id = ?`), testRunID); err != nil {
			return nil, s.internalQ(err)
		}
		der, derr := s.db.DeriveTestRunMilestone(ctx, tx, org, project, testRunID, time.Now().UnixMilli())
		if derr != nil {
			return nil, s.internalQ(derr)
		}
		// Section 2 wiring: the cleared side AND whatever the engine
		// re-derived both re-fill (der.MilestoneID; '' = stayed
		// unassigned). der.OldMilestoneID is the pre-clear id.
		now := time.Now().UnixMilli()
		for _, m := range []string{runOldMst, der.MilestoneID} {
			if err := s.fillMilestoneTx(ctx, tx, m, now); err != nil {
				return nil, s.internalQ(err)
			}
		}
		if err := s.emitMstEvent(ctx, tx, model.EventMilestoneCleared, project, testRunID, actor, map[string]any{}); err != nil {
			return nil, s.internalQ(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return nil, nil
}

func isUniqueViolationMst(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "UNIQUE constraint failed") ||
		strings.Contains(s, "duplicate key value") ||
		strings.Contains(s, "constraint failed: UNIQUE")
}

// emitMstEvent writes one milestone-plane event to the outbox.
// testrunID rides the event_outbox.testrun_id COLUMN (not just the
// payload): TestRunETag is MAX(id) WHERE testrun_id = ?, so an event
// that changes a run's milestone block MUST carry the run or the
// detail's conditional GET keeps answering 304 with the STALE block
// (the staleness the review caught on assign/clear). Run-scoped
// mutations pass the run; entity-level events pass ”.
func (s *Service) emitMstEvent(ctx context.Context, tx *sql.Tx, typ, projectID, testrunID, actor string, payload map[string]any) error {
	if actor == "" {
		actor = "system"
	}
	raw, err := jsonMarshalReq(payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, ?, ?, ?, ?)`),
		ids.NewEvent(), projectID, typ, projectID, testrunID, actor, raw, time.Now().UnixMilli())
	return err
}

// --- source rules (the requirement_sources plane pattern) -----------------------

// normalizeMstSource validates the payload shape into a rule.
func normalizeMstSource(in MilestoneSourceInput) (name string, rule model.MilestoneSourceRule, aerr *ingest.APIError) {
	if in.Name == nil || strings.TrimSpace(*in.Name) == "" {
		return "", rule, badMst("bad-source-name", "source name is required")
	}
	name = strings.TrimSpace(*in.Name)
	if len(name) > 128 {
		return "", rule, badMst("bad-source-name", "source name longer than 128 chars")
	}
	if in.PropertyKey != nil {
		rule.PropertyKey = strings.TrimSpace(*in.PropertyKey)
	}
	if rule.PropertyKey == "" {
		rule.PropertyKey = "milestone"
	}
	if in.KeyPattern != nil {
		rule.KeyPattern = strings.TrimSpace(*in.KeyPattern)
	}
	if in.NameTemplate != nil {
		rule.NameTemplate = strings.TrimSpace(*in.NameTemplate)
	}
	if in.Kind != nil {
		rule.Kind = strings.TrimSpace(*in.Kind)
	}
	if rule.Kind == "" {
		rule.Kind = model.MilestoneKindMilestone
	}
	rule.Enabled = true
	if err := model.ValidateMilestoneSourceRule(rule); err != nil {
		return "", rule, badMst("bad-milestone-source", "%v", err)
	}
	return name, rule, nil
}

// ListGlobalMilestoneSources answers the global plane (admin surface).
func (s *Service) ListGlobalMilestoneSources(ctx context.Context) ([]MilestoneSource, *ingest.APIError) {
	return s.listMstSources(ctx, "", "")
}

// ListProjectMilestoneSources answers the project view: its own adds
// plus the globals with their hidden flags, in walk order.
func (s *Service) ListProjectMilestoneSources(ctx context.Context, org, project string) ([]MilestoneSource, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	return s.listMstSources(ctx, project, project)
}

func (s *Service) listMstSources(ctx context.Context, plane, hideProject string) ([]MilestoneSource, *ingest.APIError) {
	q := `
		SELECT s.id, s.name, s.property_key, s.key_pattern, s.name_template, s.kind,
		       s.enabled, s.position, s.updated_at, COALESCE(s.updated_by,''),
		       CASE WHEN s.project_id = '' THEN 1 ELSE 0 END`
	args := []any{}
	if hideProject != "" {
		q += `, EXISTS(SELECT 1 FROM milestone_source_hides h WHERE h.project_id = ? AND h.source_id = s.id)`
		args = append(args, hideProject)
	}
	q += `
		FROM milestone_sources s
		WHERE s.project_id = ? OR s.project_id = ''
		ORDER BY s.project_id = '' DESC, s.position, s.name, s.id`
	args = append(args, plane)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []MilestoneSource{}
	for rows.Next() {
		var src MilestoneSource
		var isGlobal, enabled int
		targets := []any{&src.ID, &src.Name, &src.PropertyKey, &src.KeyPattern, &src.NameTemplate,
			&src.Kind, &enabled, &src.Position, &src.UpdatedAt, &src.UpdatedBy, &isGlobal}
		if hideProject != "" {
			targets = append(targets, &src.Hidden)
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, s.internalQ(err)
		}
		src.Enabled = enabled == 1
		if isGlobal == 1 {
			src.Origin = mstSourceOriginGlobal
		} else {
			src.Origin = mstSourceOriginProject
		}
		out = append(out, src)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// getMstSourceRow loads one stored rule.
func (s *Service) getMstSourceRow(ctx context.Context, id string) (*MilestoneSource, error) {
	var src MilestoneSource
	var enabled, isGlobal int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT s.id, s.name, s.property_key, s.key_pattern, s.name_template, s.kind,
		       s.enabled, s.position, s.updated_at, COALESCE(s.updated_by,''),
		       CASE WHEN s.project_id = '' THEN 1 ELSE 0 END
		FROM milestone_sources s WHERE s.id = ?`), id).
		Scan(&src.ID, &src.Name, &src.PropertyKey, &src.KeyPattern, &src.NameTemplate,
			&src.Kind, &enabled, &src.Position, &src.UpdatedAt, &src.UpdatedBy, &isGlobal)
	if err != nil {
		return nil, err
	}
	src.Enabled = enabled == 1
	if isGlobal == 1 {
		src.Origin = mstSourceOriginGlobal
	} else {
		src.Origin = mstSourceOriginProject
	}
	return &src, nil
}

func (s *Service) nextMstSourcePosition(ctx context.Context, tx *sql.Tx, plane string) (int, error) {
	var pos int
	if err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(MAX(position) + 1, 0) FROM milestone_sources WHERE project_id = ?`),
		plane).Scan(&pos); err != nil {
		return 0, err
	}
	return pos, nil
}

func (s *Service) insertMstSource(ctx context.Context, tx *sql.Tx, org, plane, id string,
	name string, rule model.MilestoneSourceRule, enabled bool, position int, actor string) *ingest.APIError {
	now := time.Now().UnixMilli()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO milestone_sources (id, org_id, project_id, name, property_key, key_pattern,
			name_template, kind, enabled, position, created_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		id, org, plane, name, rule.PropertyKey, rule.KeyPattern, rule.NameTemplate,
		rule.Kind, b2iSettings(enabled), position, now, now, actor); err != nil {
		if isUniqueViolationMst(err) {
			return badMst("source-name-taken", "source %q already exists in this plane", name)
		}
		return s.internalQ(err)
	}
	return nil
}

// CreateGlobalMilestoneSources appends to the global plane.
func (s *Service) CreateGlobalMilestoneSource(ctx context.Context, actor string, in MilestoneSourceInput) (*MilestoneSource, *ingest.APIError) {
	org := model.DefaultOrgID
	name, rule, aerr := normalizeMstSource(in)
	if aerr != nil {
		return nil, aerr
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	if in.Position != nil && *in.Position < 0 {
		return nil, badMst("bad-source-position", "position must be >= 0")
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	position := 0
	if in.Position != nil {
		position = *in.Position
	} else if position, err = s.nextMstSourcePosition(ctx, tx, ""); err != nil {
		return nil, s.internalQ(err)
	}
	id := ids.New()
	if aerr := s.insertMstSource(ctx, tx, org, "", id, name, rule, enabled, position, actor); aerr != nil {
		return nil, aerr
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	src, gerr := s.getMstSourceRow(ctx, id)
	if gerr != nil {
		return nil, s.internalQ(gerr)
	}
	return src, nil
}

// CreateProjectMilestoneSource appends to the project plane.
func (s *Service) CreateProjectMilestoneSource(ctx context.Context, org, project, actor string, in MilestoneSourceInput) (*MilestoneSource, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	name, rule, aerr := normalizeMstSource(in)
	if aerr != nil {
		return nil, aerr
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	if in.Position != nil && *in.Position < 0 {
		return nil, badMst("bad-source-position", "position must be >= 0")
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	position := 0
	if in.Position != nil {
		position = *in.Position
	} else if position, err = s.nextMstSourcePosition(ctx, tx, project); err != nil {
		return nil, s.internalQ(err)
	}
	id := ids.New()
	if aerr := s.insertMstSource(ctx, tx, org, project, id, name, rule, enabled, position, actor); aerr != nil {
		return nil, aerr
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	src, gerr := s.getMstSourceRow(ctx, id)
	if gerr != nil {
		return nil, s.internalQ(gerr)
	}
	return src, nil
}

// updateMstSource patches one rule on its plane.
func (s *Service) updateMstSource(ctx context.Context, plane string, cur *MilestoneSource, actor string, in MilestoneSourceInput) (*MilestoneSource, *ingest.APIError) {
	next := model.MilestoneSourceRule{
		PropertyKey: cur.PropertyKey, KeyPattern: cur.KeyPattern,
		NameTemplate: cur.NameTemplate, Kind: cur.Kind, Enabled: cur.Enabled,
	}
	if in.PropertyKey != nil {
		next.PropertyKey = strings.TrimSpace(*in.PropertyKey)
	}
	if in.KeyPattern != nil {
		next.KeyPattern = strings.TrimSpace(*in.KeyPattern)
	}
	if in.NameTemplate != nil {
		next.NameTemplate = strings.TrimSpace(*in.NameTemplate)
	}
	if in.Kind != nil {
		next.Kind = strings.TrimSpace(*in.Kind)
	}
	if in.Enabled != nil {
		next.Enabled = *in.Enabled
	}
	name := cur.Name
	if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
		name = strings.TrimSpace(*in.Name)
	}
	if err := model.ValidateMilestoneSourceRule(next); err != nil {
		return nil, badMst("bad-milestone-source", "%v", err)
	}
	position := cur.Position
	if in.Position != nil {
		if *in.Position < 0 {
			return nil, badMst("bad-source-position", "position must be >= 0")
		}
		position = *in.Position
	}
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		UPDATE milestone_sources SET name = ?, property_key = ?, key_pattern = ?, name_template = ?,
			kind = ?, enabled = ?, position = ?, updated_at = ?, updated_by = ?
		WHERE id = ? AND project_id = ?`),
		name, next.PropertyKey, next.KeyPattern, next.NameTemplate, next.Kind,
		b2iSettings(next.Enabled), position, time.Now().UnixMilli(), actor, cur.ID, plane)
	if err != nil {
		if isUniqueViolationMst(err) {
			return nil, badMst("source-name-taken", "source %q already exists in this plane", name)
		}
		return nil, s.internalQ(err)
	}
	// Ownership backstop (the foreign-id matrix law): the scoped WHERE
	// no-ops when the row lives on ANOTHER plane — answer the same 404
	// as an unknown id, never re-read the foreign row into a 200.
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, notFound("milestone-source", cur.ID)
	}
	src, gerr := s.getMstSourceRow(ctx, cur.ID)
	if gerr != nil {
		return nil, s.internalQ(gerr)
	}
	return src, nil
}

// UpdateGlobalMilestoneSource patches a global rule.
func (s *Service) UpdateGlobalMilestoneSource(ctx context.Context, id, actor string, in MilestoneSourceInput) (*MilestoneSource, *ingest.APIError) {
	cur, err := s.getMstSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("milestone-source", id)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	if cur.Origin != mstSourceOriginGlobal {
		return nil, badMst("source-not-global", "source %s lives on the project plane — PATCH it under the owning project", id)
	}
	return s.updateMstSource(ctx, "", cur, actor, in)
}

// UpdateProjectMilestoneSource patches a project rule.
func (s *Service) UpdateProjectMilestoneSource(ctx context.Context, org, project, id, actor string, in MilestoneSourceInput) (*MilestoneSource, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	cur, err := s.getMstSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("milestone-source", id)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	if cur.Origin != mstSourceOriginProject {
		return nil, badMst("source-not-project", "source %s lives on the global plane — PATCH it globally", id)
	}
	return s.updateMstSource(ctx, project, cur, actor, in)
}

func (s *Service) deleteMstSource(ctx context.Context, plane, id string) *ingest.APIError {
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM milestone_sources WHERE id = ? AND project_id = ?`), id, plane)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("milestone-source", id)
	}
	return nil
}

// DeleteGlobalMilestoneSource removes a global rule (hides cascade).
func (s *Service) DeleteGlobalMilestoneSource(ctx context.Context, id string) *ingest.APIError {
	cur, err := s.getMstSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("milestone-source", id)
	}
	if err != nil {
		return s.internalQ(err)
	}
	if cur.Origin != mstSourceOriginGlobal {
		return badMst("source-not-global", "source %s lives on the project plane — DELETE it under the owning project", id)
	}
	return s.deleteMstSource(ctx, "", id)
}

// DeleteProjectMilestoneSource removes a project add.
func (s *Service) DeleteProjectMilestoneSource(ctx context.Context, org, project, id string) *ingest.APIError {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	cur, err := s.getMstSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("milestone-source", id)
	}
	if err != nil {
		return s.internalQ(err)
	}
	if cur.Origin != mstSourceOriginProject {
		return badMst("source-not-project", "source %s lives on the global plane — DELETE it globally", id)
	}
	return s.deleteMstSource(ctx, project, id)
}

// HideGlobalMilestoneSource hides a global rule for one project.
func (s *Service) HideGlobalMilestoneSource(ctx context.Context, org, project, id, actor string) *ingest.APIError {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	cur, err := s.getMstSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("milestone-source", id)
	}
	if err != nil {
		return s.internalQ(err)
	}
	if cur.Origin != mstSourceOriginGlobal {
		// OWNERSHIP FIRST (the foreign-id matrix law, the add-review-
		// hygiene task-10 pattern): a project-plane row belonging to
		// ANOTHER project answers the same 404 as an unknown id — never
		// the 400 that would reveal a foreign source exists. Only the
		// caller's OWN project-plane row earns the honest 400.
		own, oerr := s.mstSourceInPlane(ctx, id, project)
		if oerr != nil {
			return s.internalQ(oerr)
		}
		if !own {
			return notFound("milestone-source", id)
		}
		return badMst("source-not-global", "only GLOBAL rules can be hidden")
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO milestone_source_hides (org_id, project_id, source_id, hidden_at, hidden_by)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (project_id, source_id) DO NOTHING`),
		org, project, id, time.Now().UnixMilli(), actor); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// mstSourceInPlane reports whether the milestone-source row belongs to
// the named project plane (the hide lane's ownership backstop).
func (s *Service) mstSourceInPlane(ctx context.Context, id, project string) (bool, error) {
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM milestone_sources WHERE id = ? AND project_id = ?`), id, project).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// UnhideGlobalMilestoneSource reverses a hide.
func (s *Service) UnhideGlobalMilestoneSource(ctx context.Context, org, project, id string) *ingest.APIError {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM milestone_source_hides WHERE project_id = ? AND source_id = ?`), project, id)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("hidden-source", id)
	}
	return nil
}

// --- the auto-create setting ---------------------------------------------------

// GetMilestoneAutoCreate reads the setting (absent = default 'auto').
func (s *Service) GetMilestoneAutoCreate(ctx context.Context, org, project string) (string, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return "", aerr
	}
	var v string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = ?`),
		project, model.MilestoneAutoCreateSetting).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return model.DefaultMilestoneAutoCreate, nil
	}
	if err != nil {
		return "", s.internalQ(err)
	}
	v = strings.Trim(strings.TrimSpace(v), `"`)
	if !model.ValidMilestoneAutoCreate(v) {
		return model.DefaultMilestoneAutoCreate, nil
	}
	return v, nil
}

// SetMilestoneAutoCreate writes the setting.
func (s *Service) SetMilestoneAutoCreate(ctx context.Context, org, project, actor, value string) *ingest.APIError {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	if !model.ValidMilestoneAutoCreate(value) {
		return badMst("bad-auto-create", "value %q is not auto|tracker_only|off", value)
	}
	now := time.Now().UnixMilli()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO project_settings (org_id, project_id, key, value, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (project_id, key) DO UPDATE SET value = excluded.value,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		org, project, model.MilestoneAutoCreateSetting, value, now, actor); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// --- Re-derive (dry-run preview + bounded audited apply) ------------------------

// reDeriveChunkSize bounds one re-derive chunk transaction (the loop
// body commits per chunk — a chunked job never holds one giant tx).
const reDeriveChunkSize = 500

// reDerivePreviewCap is the preview's hard examine cap: the dry-run
// walk stops here and reports truncated=true (the preview is a read —
// looping unbounded over a huge project would be one unbounded read).
const reDerivePreviewCap = 100000

// ReDerivePreview answers the dry-run counts ("N runs would move, M
// unassigned") over SOURCE-derived runs only — manual rows are never in
// the walk. Same engine reads, zero writes, keyset-chunked to the hard
// cap; truncated=true says the walk stopped at the cap (re-run after
// applying, or read it as "at least these numbers").
func (s *Service) ReDerivePreview(ctx context.Context, org, project string) (*ReDerivePreviewResult, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	p := &ReDerivePreviewResult{}
	var afterAt int64
	var afterID string
	for {
		walked, outcomes, err := s.db.ReDeriveChunk(ctx, s.db.Read, org, project,
			afterAt, afterID, reDeriveChunkSize, true, time.Now().UnixMilli())
		if err != nil {
			return nil, s.internalQ(err)
		}
		for _, o := range outcomes {
			switch o.Action {
			case "assigned":
				p.WouldMove++
			case "cleared":
				p.WouldUnassign++
			case "capped":
				p.Capped++
			case "skipped":
				p.Skipped++
			}
		}
		p.Examined += int64(len(outcomes))
		if len(walked) < reDeriveChunkSize {
			return p, nil // walk complete
		}
		last := walked[len(walked)-1]
		afterAt, afterID = last.CreatedAt, last.ID
		if p.Examined >= reDerivePreviewCap {
			more, err := s.db.ReDeriveMore(ctx, s.db.Read, project, afterAt, afterID)
			if err != nil {
				return nil, s.internalQ(err)
			}
			p.Truncated = more
			return p, nil
		}
	}
}

// ReDerivePreviewResult is the dry-run / apply report.
type ReDerivePreviewResult struct {
	Examined      int64 `json:"examined"`
	WouldMove     int64 `json:"wouldMove"`
	WouldUnassign int64 `json:"wouldUnassign"`
	Capped        int64 `json:"capped"`
	Skipped       int64 `json:"skipped"`
	// Truncated: the walk stopped at a bound (the preview's hard cap /
	// the apply's change budget) with rows still remaining — run again;
	// every run makes progress (the keyset advances past re-walked rows).
	Truncated bool `json:"truncated"`
	// MilestonesFilled (apply only, section 2): how many affected
	// milestones re-filled their case stamps + verdicts after the walk.
	MilestonesFilled int64 `json:"milestonesFilled,omitempty"`
}

// ReDeriveApply runs the bounded, audited job: it loops keyset-bounded
// chunks to COMPLETION (each chunk its own transaction, ≤ reDeriveChunk
// rows — no giant tx), bounded by the CHANGE budget `limit` (default
// 2000, max 10000): assigned+cleared writes. Unchanged rows cost a
// re-examine but never consume the budget, so every apply progresses
// (the old oldest-N window could re-walk the same rows forever).
// Manual rows are never touched; one event_outbox row records the
// outcome counts + the truncated flag.
func (s *Service) ReDeriveApply(ctx context.Context, org, project, actor string, limit int) (*ReDerivePreviewResult, *ingest.APIError) {
	return s.reDeriveApply(ctx, org, project, actor, limit, reDeriveChunkSize)
}

func (s *Service) reDeriveApply(ctx context.Context, org, project, actor string, limit, chunkSize int) (*ReDerivePreviewResult, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	if limit <= 0 || limit > 10000 {
		limit = 2000
	}
	if chunkSize <= 0 {
		chunkSize = reDeriveChunkSize
	}
	now := time.Now().UnixMilli()
	p := &ReDerivePreviewResult{}
	var afterAt int64
	var afterID string
	changes := 0
	// Section 2 wiring: the affected-milestone set (assigned/cleared
	// outcomes touch the target AND the side that lost the run) fills
	// after the walk — one tx per milestone, idempotent.
	affected := map[string]bool{}
	for {
		// The change budget caps the CHUNK size too — one chunk may not
		// spend more changes than the job has left (a budget-1 job that
		// walks a 500-row chunk would otherwise move 500 runs).
		chunk := chunkSize
		if limit-changes < chunk {
			chunk = limit - changes
			if chunk < 1 {
				chunk = 1
			}
		}
		tx, err := s.db.Write.BeginTx(ctx, nil)
		if err != nil {
			return nil, s.internalQ(err)
		}
		walked, outcomes, err := s.db.ReDeriveChunk(ctx, tx, org, project, afterAt, afterID, chunk, false, now)
		if err != nil {
			_ = tx.Rollback()
			return nil, s.internalQ(err)
		}
		if err := tx.Commit(); err != nil {
			return nil, s.internalQ(err)
		}
		for _, o := range outcomes {
			switch o.Action {
			case "assigned":
				p.WouldMove++ // in apply these DID move
				changes++
				affected[o.MilestoneID] = true
				if o.OldMilestoneID != "" {
					affected[o.OldMilestoneID] = true
				}
			case "cleared":
				p.WouldUnassign++
				changes++
				if o.OldMilestoneID != "" {
					affected[o.OldMilestoneID] = true
				}
			case "capped":
				p.Capped++
			case "skipped":
				p.Skipped++
			}
		}
		p.Examined += int64(len(outcomes))
		if len(walked) < chunk {
			break // walk complete
		}
		last := walked[len(walked)-1]
		afterAt, afterID = last.CreatedAt, last.ID
		if changes >= limit {
			more, merr := s.db.ReDeriveMore(ctx, s.db.Read, project, afterAt, afterID)
			if merr != nil {
				return nil, s.internalQ(merr)
			}
			p.Truncated = more
			break // change budget spent; re-run to continue
		}
	}
	// Fill the affected milestones' case stamps + verdicts (bounded set
	// from the outcomes; frozen verdicts skip inside the engine).
	filledN, ferr := s.fillMilestonesLoop(ctx, affected)
	if ferr != nil {
		return nil, s.internalQ(ferr)
	}
	p.MilestonesFilled = int64(filledN)
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.emitMstEvent(ctx, tx, model.EventMilestoneReDerived, project, "", actor, map[string]any{
		"examined": p.Examined, "moved": p.WouldMove, "unassigned": p.WouldUnassign,
		"capped": p.Capped, "skipped": p.Skipped, "truncated": p.Truncated,
		"milestonesFilled": filledN}); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return p, nil
}

// --- @current/@previous resolution (RSQL + dashboard filter tokens) -------------

// CurrentMilestone resolves the project's CURRENT milestone: the newest
// OPEN milestone-entity by (created_at, id). @previous is the one before
// it (offset 1). Empty answers ("") when none exist.
func (s *Service) CurrentMilestone(ctx context.Context, org, project string, offset int) (string, *ingest.APIError) {
	var id string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT id FROM milestones
		WHERE project_id = ? AND status = 'open' AND kind = 'milestone'
		ORDER BY created_at DESC, id DESC LIMIT 1 OFFSET ?`), project, offset).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", s.internalQ(err)
	}
	return id, nil
}

// --- typed-dimension registry ---------------------------------------------------

// PropertyKeyItem is one registry row (confidence basis included).
type PropertyKeyItem struct {
	Key            string `json:"key"`
	ParentKey      string `json:"parentKey,omitempty"`
	Type           string `json:"type"`
	Regex          string `json:"regex,omitempty"`
	Status         string `json:"status"`
	ValuesSeen     int64  `json:"valuesSeen"`
	ValuesMatching int64  `json:"valuesMatching"`
	DistinctValues int64  `json:"distinctValues"`
	EnumSuggested  bool   `json:"enumSuggested"`
	FirstSeenAt    int64  `json:"firstSeenAt"`
	UpdatedAt      int64  `json:"updatedAt"`
	UpdatedBy      string `json:"updatedBy"`
	// Hidden (fix-dashboards-grouping): picker VISIBILITY only — the
	// data stays, queries referencing the key still compile and answer
	// (saved URLs degrade gracefully, never error).
	Hidden bool `json:"hidden"`
}

// ListPropertyKeys answers the registry (base keys then their derived
// groups, by key).
func (s *Service) ListPropertyKeys(ctx context.Context, org, project string) ([]PropertyKeyItem, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT key, parent_key, type, regex, status, values_seen, values_matching,
		       distinct_values, COALESCE(first_seen_at,0), updated_at, COALESCE(updated_by,''), COALESCE(hidden,0)
		FROM property_keys WHERE project_id = ?
		ORDER BY (parent_key = ''), parent_key, key`), project)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []PropertyKeyItem{}
	for rows.Next() {
		var it PropertyKeyItem
		var hid int
		if err := rows.Scan(&it.Key, &it.ParentKey, &it.Type, &it.Regex, &it.Status,
			&it.ValuesSeen, &it.ValuesMatching, &it.DistinctValues, &it.FirstSeenAt,
			&it.UpdatedAt, &it.UpdatedBy, &hid); err != nil {
			return nil, s.internalQ(err)
		}
		it.EnumSuggested = it.Status != "confirmed" && model.SuggestEnum(it.DistinctValues)
		it.Hidden = hid == 1
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// propScanWindow bounds the per-key value sample the type scan reads
// (the confidence surface needs a sample, not the table).
const propScanWindow = 500

// propScanKeysCap bounds how many distinct keys one scan examines
// (keys beyond the cap keep their last scan until the next pass).
const propScanKeysCap = 1000

// scanKeyList runs a bounded distinct-key read.
func (s *Service) scanKeyList(ctx context.Context, q string, args ...any) ([]string, *ingest.APIError) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// scanKeyValues runs a bounded per-key value read (the caller's query
// carries LIMIT propScanWindow and the newest-first ordering).
func (s *Service) scanKeyValues(ctx context.Context, q string, args ...any) ([]string, *ingest.APIError) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// upsertInferredPropKey writes one INFERRED registry row. The type
// refreshes on every scan while status='inferred' (counters move, the
// heuristic may revise — e.g. a first-sample int that later values
// poison to text); a CONFIRMED row keeps the operator's type forever.
func (s *Service) upsertInferredPropKey(ctx context.Context, org, project, key, parent string, sm model.PropTypeSample, now int64) *ingest.APIError {
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
			values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, '', 'inferred', ?, ?, ?, ?, ?, 'system')
		ON CONFLICT(project_id, key) DO UPDATE SET
			type = CASE WHEN property_keys.status = 'inferred' THEN excluded.type ELSE property_keys.type END,
			values_seen = excluded.values_seen,
			values_matching = excluded.values_matching,
			distinct_values = excluded.distinct_values,
			updated_at = excluded.updated_at`),
		org, project, key, parent, string(sm.Inferred), sm.ValuesSeen, sm.ValuesMatching,
		sm.Distinct, now, now); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// InferPropertyTypes is the type scan: over the project's run property
// values, label values, and derived-group values it infers each key's
// type and upserts INFERRED rows — confirmed rows are never re-inferred
// over (the settings override is truth), inferred rows REFRESH with
// their counters. Every read is WINDOWED: per key, the latest
// propScanWindow values; per scan, at most propScanKeysCap keys — the
// scan's work is bounded by keys × window, never the table size. For
// labels, the scan only touches existing draft rows (code-level defaults
// stay code-level until an override). Returns the base-key samples it
// computed (the confidence surface: "seen 47, all match").
func (s *Service) InferPropertyTypes(ctx context.Context, org, project string) ([]model.PropTypeSample, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	now := time.Now().UnixMilli()

	// 1. Run-property keys: bounded distinct-key list, windowed values.
	propKeys, aerr := s.scanKeyList(ctx, `
		SELECT DISTINCT p.key FROM testrun_properties p
		JOIN testruns l ON l.id = p.testrun_id
		WHERE l.project_id = ? ORDER BY p.key LIMIT ?`, project, propScanKeysCap)
	if aerr != nil {
		return nil, aerr
	}
	samples := make([]model.PropTypeSample, 0, len(propKeys))
	for _, k := range propKeys {
		values, aerr := s.scanKeyValues(ctx, `
			SELECT p.value FROM testrun_properties p
			JOIN testruns l ON l.id = p.testrun_id
			WHERE l.project_id = ? AND p.key = ?
			ORDER BY l.created_at DESC, l.id DESC, p.source LIMIT ?`, project, k, propScanWindow)
		if aerr != nil {
			return nil, aerr
		}
		sm := model.InferPropTypeSample(k, values)
		samples = append(samples, sm)
		if aerr := s.upsertInferredPropKey(ctx, org, project, k, "", sm, now); aerr != nil {
			return nil, aerr
		}
	}

	// 2. Label kinds: type only, drafts only (a confirmed row's type is
	// operator truth; a default-kind row is operator data too). Storage
	// v2: the dictionary IS project-scoped — the kinds scan reads it
	// directly (UNIQUE index prefix), the EXISTS keeping only kinds
	// with live pairs (purged labels' dictionary rows linger until a
	// future GC — the old table's rows cascade-deleted with results).
	labelKinds, aerr := s.scanKeyList(ctx, `
		SELECT DISTINCT lv.kind FROM label_values lv
		WHERE lv.project_id = ?
		  AND EXISTS (SELECT 1 FROM result_labels rl WHERE rl.label_id = lv.id)
		ORDER BY lv.kind LIMIT ?`, project, propScanKeysCap)
	if aerr != nil {
		return nil, aerr
	}
	for _, kind := range labelKinds {
		// The value window walks the pairs in result order (the join
		// keeps only referenced dictionary rows — multiplicity matches
		// the old per-label-row stream; created_at was always the
		// result's own batch stamp).
		values, aerr := s.scanKeyValues(ctx, `
			SELECT lv.value
			FROM label_values lv
			JOIN result_labels rl ON rl.label_id = lv.id
			JOIN test_results r ON r.rid = rl.result_rid
			WHERE lv.project_id = ? AND lv.kind = ?
			ORDER BY r.created_at DESC LIMIT ?`, project, kind, propScanWindow)
		if aerr != nil {
			return nil, aerr
		}
		sm := model.InferPropTypeSample(kind, values)
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			UPDATE label_kinds SET type = ?, updated_at = ?, updated_by = 'system'
			WHERE project_id = ? AND kind = ? AND status = 'draft' AND type = 'text'`),
			string(sm.Inferred), now, project, kind); err != nil {
			return nil, s.internalQ(err)
		}
	}

	// 3. Derived-group keys (testrun_derived): windowed per key, upserted
	// as inferred rows under their parent — the registry's group types
	// refine from real extracted values on every scan.
	derivedKeys, aerr := s.scanKeyList(ctx, `
		SELECT DISTINCT d.key FROM testrun_derived d
		JOIN testruns l ON l.id = d.testrun_id
		WHERE l.project_id = ? AND d.key LIKE '%.%' ORDER BY d.key LIMIT ?`, project, propScanKeysCap)
	if aerr != nil {
		return nil, aerr
	}
	for _, k := range derivedKeys {
		parent := k[:strings.LastIndex(k, ".")]
		values, aerr := s.scanKeyValues(ctx, `
			SELECT d.value FROM testrun_derived d
			JOIN testruns l ON l.id = d.testrun_id
			WHERE l.project_id = ? AND d.key = ?
			ORDER BY l.created_at DESC, l.id DESC LIMIT ?`, project, k, propScanWindow)
		if aerr != nil {
			return nil, aerr
		}
		sm := model.InferPropTypeSample(k, values)
		if aerr := s.upsertInferredPropKey(ctx, org, project, k, parent, sm, now); aerr != nil {
			return nil, aerr
		}
	}
	return samples, nil
}

// SetPropertyKeyType is the settings override: writes the CONFIRMED type
// for one base key (operator truth; never re-inferred over). A regex may
// be declared alongside (the named-group derivation) — it validates via
// the derivation rules and registers the derived `<key>.<group>` rows.
// The semver preset ships as model.SemverPresetPattern.
func (s *Service) SetPropertyKeyType(ctx context.Context, org, project, key, typ, regex, actor string) ([]PropertyKeyItem, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	if !model.ValidPropType(typ) {
		return nil, badMst("bad-prop-type", "type %q is not one of text|int|float|semver|date|enum|commit", typ)
	}
	if regex == "" && model.PropType(typ) == model.PropTypeSemver {
		regex = model.SemverPresetPattern // the semver preset is the default derivation
	}
	var derived []model.DerivedGroup
	var derivedRe *regexp.Regexp
	if regex != "" {
		var err error
		derivedRe, derived, err = model.DerivedFieldRegex(regex)
		if err != nil {
			return nil, badMst("bad-derived-regex", "%v", err)
		}
	}
	if !model.ValidMilestonePropertyKey(key) {
		return nil, badMst("bad-prop-key", "key %q is not a valid property key", key)
	}
	now := time.Now().UnixMilli()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
			values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
		VALUES (?, ?, ?, '', ?, ?, 'confirmed', 0, 0, 0, ?, ?, ?)
		ON CONFLICT(project_id, key) DO UPDATE SET
			type = excluded.type, regex = excluded.regex, status = 'confirmed',
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		org, project, key, typ, regex, now, now, actor); err != nil {
		return nil, s.internalQ(err)
	}
	// Re-register derived fields: replace the key's group rows (group
	// shapes may change with the regex). Group rows ride as status=
	// 'inferred' under the confirmed parent: their TYPES come from the
	// project's real values (a bounded extraction over the latest
	// propScanWindow values — numeric groups register int/float NOW, so
	// RSQL comparisons are numeric from the first filter, never lexical
	// "10" < "9"), and the type scan keeps refining them afterward. An
	// operator can still confirm a group's type itself (SetProperty
	// KeyType on <key>.<group>); ON CONFLICT DO NOTHING keeps it.
	groupTypes := s.extractDerivedGroupTypes(ctx, project, key, derivedRe)
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM property_keys WHERE project_id = ? AND parent_key = ? AND status = 'inferred'`), project, key); err != nil {
		return nil, s.internalQ(err)
	}
	for _, g := range derived {
		gt := string(model.PropTypeText)
		if t, ok := groupTypes[g.Name]; ok {
			gt = string(t)
		} else {
			// Zero values seen: the semver preset's numeric groups are int
			// by grammar; anything else starts text and the first scan
			// (or first value) refines it.
			if model.PropType(typ) == model.PropTypeSemver &&
				(g.Name == "major" || g.Name == "minor" || g.Name == "patch") {
				gt = string(model.PropTypeInt)
			}
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
				values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
			VALUES (?, ?, ?, ?, ?, '', 'inferred', 0, 0, 0, ?, ?, ?)
			ON CONFLICT(project_id, key) DO NOTHING`),
			org, project, key+"."+g.Name, key, gt, now, now, actor); err != nil {
			return nil, s.internalQ(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	out, aerr := s.ListPropertyKeys(ctx, org, project)
	return out, aerr
}

// SetPropertyKeyHidden (fix-dashboards-grouping): the picker-visibility
// write — a hidden property key vanishes from the FILTER and GROUPING
// pickers and the suggest key feed, while the data stays and every
// query referencing the key still compiles and answers (saved URLs
// degrade gracefully, never error). The write NEVER touches type or
// status (a hidden key keeps its confirmed type), and both the
// discovery hook and the type scan preserve the flag by construction
// (their ON CONFLICT clauses never list hidden). A key with no
// registry row upserts one (confirmed, text): "hide any key" works
// even before a scan has seen it.
func (s *Service) SetPropertyKeyHidden(ctx context.Context, org, project, key string, hidden bool, actor string) ([]PropertyKeyItem, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	if !model.ValidMilestonePropertyKey(key) {
		return nil, badMst("bad-prop-key", "key %q is not a valid property key", key)
	}
	if strings.HasPrefix(key, "_") {
		return nil, badMst("bad-prop-key", "internal keys (leading _) are not registry rows")
	}
	now := time.Now().UnixMilli()
	hid := 0
	if hidden {
		hid = 1
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
			values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by, hidden)
		VALUES (?, ?, ?, '', 'text', '', 'confirmed', 0, 0, 0, ?, ?, ?, ?)
		ON CONFLICT(project_id, key) DO UPDATE SET
			hidden = excluded.hidden, updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		org, project, key, now, now, actor, hid); err != nil {
		return nil, s.internalQ(err)
	}
	out, aerr := s.ListPropertyKeys(ctx, org, project)
	return out, aerr
}

// extractDerivedGroupTypes infers each named group's type from the
// project's real values of the base key (the latest propScanWindow
// values, regex-extracted exactly the way ProjectDerivedProps
// materializes them). Groups with no values yet are absent from the
// answer (the caller falls back to grammar-known defaults).
func (s *Service) extractDerivedGroupTypes(ctx context.Context, project, key string, re *regexp.Regexp) map[string]model.PropType {
	out := map[string]model.PropType{}
	if re == nil {
		return out
	}
	values, aerr := s.scanKeyValues(ctx, `
		SELECT p.value FROM testrun_properties p
		JOIN testruns l ON l.id = p.testrun_id
		WHERE l.project_id = ? AND p.key = ?
		ORDER BY l.created_at DESC, l.id DESC, p.source LIMIT ?`, project, key, propScanWindow)
	if aerr != nil {
		return out
	}
	buckets := map[string][]model.DerivedValue{}
	for _, v := range values {
		for _, dv := range model.ExtractDerivedGroups(re, key, v) {
			name := strings.TrimPrefix(dv.Key, key+".")
			buckets[name] = append(buckets[name], dv)
		}
	}
	for name, dvs := range buckets {
		out[name] = model.InferDerivedGroupTypes(dvs)
	}
	return out
}

// SetLabelKindType is the label-side override (confirmed truth on
// label_kinds; materializes the row when absent — a default-kind edit).
func (s *Service) SetLabelKindType(ctx context.Context, org, project, kind, typ, actor string) *ingest.APIError {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	if !model.ValidLabelKind(kind) {
		return badMst("bad-label-kind", "kind %q is not a valid label kind", kind)
	}
	if !model.ValidPropType(typ) {
		return badMst("bad-prop-type", "type %q is not one of text|int|float|semver|date|enum|commit", typ)
	}
	now := time.Now().UnixMilli()
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		UPDATE label_kinds SET type = ?, updated_at = ?, updated_by = ?
		WHERE project_id = ? AND kind = ?`), typ, now, actor, project, kind)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// Materialize (a default-kind edit or a not-yet-discovered kind).
		status := model.LabelKindConfirmed
		if model.DefaultLabelKindSet(kind) {
			status = model.LabelKindDefault
		}
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO label_kinds (org_id, project_id, kind, display_name, type, position,
				use_tree, use_metadata, use_facet, hidden, status, first_seen_at, updated_at, updated_by)
			VALUES (?, ?, ?, '', ?, ?, 0, 1, 1, 0, ?, ?, ?, ?)`),
			org, project, kind, typ, 1000, status, now, now, actor); err != nil {
			return s.internalQ(err)
		}
	}
	return nil
}

// ProjectDerivedProps materializes derived-field rows (testrun_derived)
// for one project: for every base key carrying a regex, the runs'
// property values are parsed and the named groups upserted. Bounded by
// runsLimit (default 5000). Ingest will do this incrementally on
// property writes; this pass is the reconcile surface (first-seen for
// existing data + after regex changes).
func (s *Service) ProjectDerivedProps(ctx context.Context, org, project string, runsLimit int) (int, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return 0, aerr
	}
	if runsLimit <= 0 {
		runsLimit = 5000
	}
	// Confirmed base keys with a regex.
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, regex FROM property_keys WHERE project_id = ? AND parent_key = '' AND regex <> ''`),
		project)
	if err != nil {
		return 0, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	type keyed struct{ key, regex string }
	var keyedRules []keyed
	for rows.Next() {
		var k keyed
		if err := rows.Scan(&k.key, &k.regex); err != nil {
			return 0, s.internalQ(err)
		}
		keyedRules = append(keyedRules, k)
	}
	if err := rows.Err(); err != nil {
		return 0, s.internalQ(err)
	}
	if len(keyedRules) == 0 {
		return 0, nil
	}
	// The runs carrying any of the keys (bounded, newest first).
	runs, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT DISTINCT l.id FROM testruns l
		JOIN testrun_properties p ON p.testrun_id = l.id
		WHERE l.project_id = ?
		ORDER BY l.created_at DESC LIMIT ?`), project, runsLimit)
	if err != nil {
		return 0, s.internalQ(err)
	}
	defer func() { _ = runs.Close() }()
	var runIDs []string
	for runs.Next() {
		var id string
		if err := runs.Scan(&id); err != nil {
			return 0, s.internalQ(err)
		}
		runIDs = append(runIDs, id)
	}
	if err := runs.Err(); err != nil {
		return 0, s.internalQ(err)
	}
	compiled := map[string]*regexp.Regexp{}
	for _, kr := range keyedRules {
		re, _, err := model.DerivedFieldRegex(kr.regex)
		if err != nil || re == nil {
			continue
		}
		compiled[kr.key] = re
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	written := 0
	for _, runID := range runIDs {
		prows, err := tx.QueryContext(ctx, s.db.Rebind(
			`SELECT key, value FROM testrun_properties WHERE testrun_id = ?`), runID)
		if err != nil {
			return 0, s.internalQ(err)
		}
		type kv struct{ k, v string }
		var runProps []kv
		for prows.Next() {
			var p kv
			if err := prows.Scan(&p.k, &p.v); err != nil {
				_ = prows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the per-run loop: a defer would stack one close per run until the function returns
				return 0, s.internalQ(err)
			}
			runProps = append(runProps, p)
		}
		_ = prows.Close()
		if err := prows.Err(); err != nil {
			return 0, s.internalQ(err)
		}
		for _, p := range runProps {
			re := compiled[p.k]
			if re == nil {
				continue
			}
			for _, dv := range model.ExtractDerivedGroups(re, p.k, p.v) {
				var num any
				if dv.NumOK {
					num = dv.Num
				}
				if _, err := tx.ExecContext(ctx, s.db.Rebind(`
					INSERT INTO testrun_derived (org_id, testrun_id, key, value, num_value)
					VALUES (?, ?, ?, ?, ?)
					ON CONFLICT(testrun_id, key) DO UPDATE SET value = excluded.value,
						num_value = excluded.num_value`),
					org, runID, dv.Key, dv.Value, num); err != nil {
					return 0, s.internalQ(err)
				}
				written++
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, s.internalQ(err)
	}
	return written, nil
}

// --- defect milestone stamps (the resolution helper for the triage lane) --------

// MilestoneOfRun answers a run's assigned milestone id (” = none) — the
// single seam the defect lifecycle stamps (introduced at first
// occurrence, fixed at the fixed transition) read through.
func (s *Service) MilestoneOfRun(ctx context.Context, org, testRunID string) (string, error) {
	var id sql.NullString
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT milestone_id FROM testruns WHERE id = ?`), testRunID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !id.Valid {
		return "", nil
	}
	return id.String, nil
}

// --- the per-request field resolver (typed dimensions + milestone tokens) ------

// typedPropDefs loads the scope's CONFIRMED property_keys as
// kPropTyped field defs (base keys and their derived groups). Only
// confirmed BASE keys drive RSQL semantics (the user law: "the confirmed
// type drives RSQL comparison"); inferred base rows are the settings
// surface's confidence view. DERIVED group rows ride their parent's
// confirmation whatever their own status (they register only under a
// confirmed-with-regex parent, and their types refine from real values).
//
// ids is the scope's project id set (sc.projectIDs()): a REAL read
// passes one id (today's behavior exactly); a VIRTUAL read passes
// every EFFECTIVE member — the typed semantics of the aggregate view
// are the UNION of the members' registries, resolved first-wins in
// stored member order (deterministic; a key typed differently in two
// members keeps the earlier member's type). Without the union, every
// confirmed comparison would silently degrade to plain text under a
// virtual URL — the same key, different semantics per URL.
func (s *Service) typedPropDefs(ctx context.Context, ids []string) (map[string]fieldDef, error) {
	out := map[string]fieldDef{}
	for _, project := range ids {
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT key, parent_key, type FROM property_keys WHERE project_id = ? AND (status = 'confirmed' OR parent_key <> '')`), project)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var key, parent, typ string
			if err := rows.Scan(&key, &parent, &typ); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the per-project loop: a defer would stack one close per member until the function returns
				return nil, err
			}
			if !model.ValidPropType(typ) {
				continue
			}
			if _, dup := out[key]; dup {
				continue // first member wins (stored member order)
			}
			out[key] = fieldDef{kind: kPropTyped, prop: key, propType: typ, derived: parent != ""}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	return out, nil
}

// milestoneTokensOf walks an AST for milestone identity comparisons and
// resolves the @current/@previous tokens that appear (two bounded reads,
// only when the filter names a token). Answered ids ride the fieldDef.
func (s *Service) milestoneTokensOf(ctx context.Context, org, project string, n node) map[string]string {
	if n == nil {
		return nil
	}
	need := map[string]bool{}
	var walk func(n node)
	walk = func(n node) {
		switch t := n.(type) {
		case *andNode:
			for _, ch := range t.children {
				walk(ch)
			}
		case *orNode:
			for _, ch := range t.children {
				walk(ch)
			}
		case *cmpNode:
			field := t.field
			if len(field) > 8 && field[:8] == "testrun." {
				field = field[8:]
			}
			if field != "milestone" {
				return
			}
			for _, v := range t.values {
				if v == MilestoneTokenCurrent || v == MilestoneTokenPrevious {
					need[v] = true
				}
			}
		}
	}
	walk(n)
	if len(need) == 0 {
		return nil
	}
	tokens := map[string]string{}
	for tok := range need {
		offset := 0
		if tok == MilestoneTokenPrevious {
			offset = 1
		}
		id, aerr := s.CurrentMilestone(ctx, org, project, offset)
		if aerr != nil {
			id = ""
		}
		tokens[tok] = id
	}
	return tokens
}

// testRunFieldResolver is the per-request testRun resolver: built-ins
// first (milestone fields carrying the resolved tokens), then the
// confirmed typed-dimension overlay, then the property fallback — the
// pre-registry behavior, byte-for-byte, for unregistered keys. A
// `label.<kind>` key naming a CHARTABLE registry kind (the grouping's own
// question, labelGroupKind) resolves to the label lane FIRST
// (fix-label-leaf-expansion L1); every other label.* key keeps the
// property path (L5).
func (s *Service) testRunFieldResolver(ctx context.Context, org, project string, ids []string, ast node) (resolver, *ingest.APIError) {
	var typed map[string]fieldDef
	var tokens map[string]string
	if ast != nil {
		t, err := s.typedPropDefs(ctx, ids)
		if err != nil {
			return nil, s.internalQ(err)
		}
		typed = t
		tokens = s.milestoneTokensOf(ctx, org, project, ast)
	}
	labelKinds := map[string]string{} // per-closure memo of labelGroupKind
	labelKindOf := func(name string) string {
		if k, seen := labelKinds[name]; seen {
			return k
		}
		k, _ := s.labelGroupKind(ctx, org, project, name)
		labelKinds[name] = k
		return k
	}
	return func(name string) (fieldDef, bool) {
		if d, ok := testRunFields[name]; ok {
			if d.kind == kMilestone {
				d.tokens = tokens
			}
			return d, true
		}
		if ast != nil && strings.HasPrefix(name, "label.") {
			if kind := labelKindOf(name); kind != "" {
				return fieldDef{prop: kind, kind: kLabelSet, scope: ids}, true
			}
		}
		if d, ok := typed[name]; ok {
			return d, true
		}
		if strings.HasPrefix(name, "_") {
			return fieldDef{}, false
		}
		return fieldDef{prop: name, kind: kProp}, true
	}, nil
}

// resultFieldResolver wraps the testRun resolver under the testrun.
// prefix (results/history inherit run fields through the l join).
func (s *Service) resultFieldResolver(ctx context.Context, org, project string, ids []string, ast node) (resolver, *ingest.APIError) {
	base, aerr := s.testRunFieldResolver(ctx, org, project, ids, ast)
	if aerr != nil {
		return nil, aerr
	}
	return func(name string) (fieldDef, bool) {
		if len(name) > 8 && name[:8] == "testrun." {
			return base(name[8:])
		}
		d, ok := resultFields[name]
		// kFTS defs are dialect-parameterized (add-message-search): the
		// compile lane needs the engine (FTS5 MATCH vs ILIKE), and the
		// def map is a package-level value — stamp the copy, never the
		// shared def.
		if ok && d.kind == kFTS {
			d.dialect = s.db.Dialect
		}
		return d, ok
	}, nil
}

// historyFieldResolver is the history-view variant: created maps to
// the run's created_at (the history surface's own field), everything
// else rides the results resolver.
func (s *Service) historyFieldResolver(ctx context.Context, org, project string, ids []string, ast node) (resolver, *ingest.APIError) {
	base, aerr := s.resultFieldResolver(ctx, org, project, ids, ast)
	if aerr != nil {
		return nil, aerr
	}
	return func(name string) (fieldDef, bool) {
		if name == "created" {
			return fieldDef{expr: "l.created_at", kind: kDateMs}, true
		}
		return base(name)
	}, nil
}
