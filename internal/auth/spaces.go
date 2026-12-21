package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/orgs"
)

// Spaces (openspec add-spaces): single-level shared containers for
// projects. A space is navigation grouping, a one-grant-covers-many role
// principal and a middle settings plane — NEVER a URL prefix and never a
// nesting level. Membership is the nullable projects.space_id (one hop
// everywhere); effective roles in a member project = the project's
// explicit grant when present, else the space grant fills the gap
// (explicit-beats-inherited, resolved in users.go EffectiveAccess).

// ErrSpaceNotFound is the typed not-found for the spaces surface.
var ErrSpaceNotFound = errors.New("auth: no such space")

// ErrSpaceNameTaken is the duplicate-space-name violation.
var ErrSpaceNameTaken = errors.New("auth: space name already taken")

// SpaceRecord is one space row (the detail surface adds member projects
// and role assignments; list rows carry the project count only).
type SpaceRecord struct {
	ID          string `json:"id"`
	OrgID       string `json:"org_id"`
	Slug        string `json:"slug"` // display/lookup ONLY (add-orgs-tenancy 3.1: the Slugify grammar)
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	CreatedAt   int64  `json:"created_at"`
	// ProjectCount is filled by the list query (flat rows only).
	ProjectCount int64 `json:"project_count,omitempty"`
	// IconURL (fix-nav-selectors) is the icon's serve URL when the space
	// carries one ("" = none — the client renders the letter fallback).
	// The bytes live on the blob plane content-addressed; the URL's ?v=
	// rides the icon hash prefix, so a replace changes the URL and
	// freshness heals without revalidation games.
	IconURL string `json:"iconUrl,omitempty"`
	// Members/roles are filled by GetSpace only.
	Members []SpaceMember `json:"members,omitempty"`
	Roles   []SpaceRole   `json:"roles,omitempty"`
}

// SpaceMember is one member project of a space (ungrouped = not listed).
type SpaceMember struct {
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
}

// SpaceRole is one space-grant role assignment (group or user lane).
type SpaceRole struct {
	Kind           string `json:"kind"` // "group" | "user"
	PrincipalID    string `json:"principal_id"`
	Role           string `json:"role"`
	StandingFilter string `json:"standing_filter,omitempty"`
	UpdatedAt      int64  `json:"updated_at"`
	UpdatedBy      string `json:"updated_by,omitempty"`
}

// validateSpaceName checks the name shape (mirrors group names: short,
// single-line, human).
func validateSpaceName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return fmt.Errorf("auth: space name must be 1-128 characters")
	}
	if strings.ContainsAny(name, "\x00\r\n") {
		return fmt.Errorf("auth: space name must not contain control characters")
	}
	return nil
}

// CreateSpace validates and inserts a space in one org (required — a
// space is an org-owned container; the org comes from the creating
// principal's resolved context).
func (s *UserStore) CreateSpace(ctx context.Context, org, name, description string, position int) (*SpaceRecord, error) {
	if err := validateSpaceName(name); err != nil {
		return nil, err
	}
	if position < 0 || position > 100000 {
		return nil, fmt.Errorf("auth: position must be 0..100000")
	}
	if model.IDKind(org) != model.PrefixOrg {
		return nil, fmt.Errorf("auth: create space: org must be an org_ id (got %q)", org)
	}
	// spc_-grammar id + slug (rule 1/6b: spaces carry slugs; add-orgs-
	// tenancy 3.1 owns the slug rules — the slug derives from the name
	// through the orgs.Slugify grammar (lowercase [a-z0-9-], URL-safe;
	// the name stays the human label). The rename HISTORY rides the
	// handler seam (orgs.Store.SlugRenamed — the server wires it).
	slug := orgs.Slugify(name)
	if slug == "" {
		return nil, fmt.Errorf("auth: space name must contain at least one letter or digit")
	}
	if err := orgs.ValidateSpaceSegment(slug); err != nil {
		return nil, err // "general" is the URL grammar's NULL-space segment
	}
	rec := &SpaceRecord{ID: model.NewID(model.PrefixSpace), OrgID: org, Slug: slug, Name: strings.TrimSpace(name),
		Description: strings.TrimSpace(description), Position: position,
		CreatedAt: s.now().UnixMilli()}
	_, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO spaces (id, org_id, slug, name, description, position, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`),
		rec.ID, rec.OrgID, slug, rec.Name, rec.Description, rec.Position, rec.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSpaceNameTaken
		}
		return nil, fmt.Errorf("auth: create space: %w", err)
	}
	return rec, nil
}

// spaceCols selects space rows with the member-project count. Correlated
// subquery on the alias sp — queries must alias `FROM spaces sp`. The icon
// hash rides every row (fix-nav-selectors): the URL builds in scanSpace.
const spaceCols = `sp.id, sp.org_id, sp.slug, sp.name, sp.description, sp.position, sp.created_at,
	sp.icon_hash,
	(SELECT COUNT(*) FROM projects p WHERE p.space_id = sp.id)`

// SpaceIconURL builds the icon's serve URL from the stored hash prefix
// ("" when iconless) — one implementation for the admin records and the
// projects listing's per-space field.
func SpaceIconURL(id, iconHash string) string {
	if iconHash == "" {
		return ""
	}
	return "/api/v1/spaces/" + id + "/icon?v=" + iconHash[:8]
}

func scanSpace(sc interface{ Scan(...any) error }) (*SpaceRecord, error) {
	var r SpaceRecord
	var iconHash string
	if err := sc.Scan(&r.ID, &r.OrgID, &r.Slug, &r.Name, &r.Description, &r.Position, &r.CreatedAt,
		&iconHash, &r.ProjectCount); err != nil {
		return nil, err
	}
	r.IconURL = SpaceIconURL(r.ID, iconHash)
	return &r, nil
}

// GetSpace returns one space with its member projects (id order) and
// every space-grant assignment (groups first, then users). org (when
// non-empty) scopes the read — a foreign-org space is the same
// ErrSpaceNotFound as an unknown one (no existence oracle).
func (s *UserStore) GetSpace(ctx context.Context, org, id string) (*SpaceRecord, error) {
	where, args := `sp.id = ?`, []any{id}
	if org != "" {
		where += ` AND sp.org_id = ?`
		args = append(args, org)
	}
	rec, err := scanSpace(s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT `+spaceCols+` FROM spaces sp WHERE `+where), args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSpaceNotFound
	}
	if err != nil {
		return nil, err
	}
	{
		rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
			`SELECT p.id, p.name FROM projects p WHERE p.space_id = ? ORDER BY p.id`), id)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		rec.Members = []SpaceMember{}
		for rows.Next() {
			var m SpaceMember
			if err := rows.Scan(&m.ProjectID, &m.Name); err != nil {
				return nil, err
			}
			rec.Members = append(rec.Members, m)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	roles, err := s.listSpaceRoles(ctx, id)
	if err != nil {
		return nil, err
	}
	rec.Roles = roles
	return rec, nil
}

// ListSpaces returns the org's spaces with their project count ("" org
// = every org, the instance/operator scope).
func (s *UserStore) ListSpaces(ctx context.Context, org string) ([]*SpaceRecord, error) {
	where, args := "", []any{}
	if org != "" {
		where = ` WHERE sp.org_id = ?`
		args = append(args, org)
	}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT `+spaceCols+` FROM spaces sp`+where+` ORDER BY sp.position, sp.name`), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []*SpaceRecord{}
	for rows.Next() {
		r, err := scanSpace(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateSpace merges changes into one space. A NAME change re-derives
// the slug (orgs.Slugify — the naming laws; a slug collision is the
// same 409 as a duplicate name).
func (s *UserStore) UpdateSpace(ctx context.Context, id string, name, description *string, position *int) (*SpaceRecord, error) {
	sets := []string{}
	args := []any{}
	if name != nil {
		if err := validateSpaceName(*name); err != nil {
			return nil, err
		}
		slug := orgs.Slugify(*name)
		if slug == "" {
			return nil, fmt.Errorf("auth: space name must contain at least one letter or digit")
		}
		if err := orgs.ValidateSpaceSegment(slug); err != nil {
			return nil, err
		}
		sets = append(sets, "name = ?", "slug = ?")
		args = append(args, strings.TrimSpace(*name), slug)
	}
	if description != nil {
		sets = append(sets, "description = ?")
		args = append(args, strings.TrimSpace(*description))
	}
	if position != nil {
		if *position < 0 || *position > 100000 {
			return nil, fmt.Errorf("auth: position must be 0..100000")
		}
		sets = append(sets, "position = ?")
		args = append(args, *position)
	}
	if len(sets) > 0 {
		args = append(args, id)
		res, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
			`UPDATE spaces SET `+strings.Join(sets, ", ")+` WHERE id = ?`), args...)
		if err != nil {
			if isUniqueViolation(err) {
				return nil, ErrSpaceNameTaken
			}
			return nil, fmt.Errorf("auth: update space: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, ErrSpaceNotFound
		}
	}
	return s.GetSpace(ctx, "", id)
}

// DeleteSpace removes a space: member projects become ungrouped (the FK's
// SET NULL), role grants cascade with the row.
func (s *UserStore) DeleteSpace(ctx context.Context, id string) (bool, error) {
	res, err := s.d.Write.ExecContext(ctx, s.d.Rebind(`DELETE FROM spaces WHERE id = ?`), id)
	if err != nil {
		return false, fmt.Errorf("auth: delete space: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return false, nil
	}
	s.invalidateAll() // space grants vanish from every resolution
	return true, nil
}

// --- push-time space resolution (openspec add-push-space-default) ----------

// SpaceInfo is a space shaped for membership listing: the id, the slug
// (the passable push segment) and the human name — the refusal message
// names all three tiers of value.
type SpaceInfo struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// UserSpaces returns the DISTINCT spaces the user belongs to in one
// org: direct user_space_roles grants UNION group space grants (via
// group membership) — the push-time resolution's identity tier. Ordered
// by slug, so the multi-space refusal message is stable. This is the
// same membership notion EffectiveAccess resolves roles through
// (resolveSpaceAssignments), read here as a flat space list.
func (s *UserStore) UserSpaces(ctx context.Context, org, userID string) ([]SpaceInfo, error) {
	if org == "" {
		org = model.DefaultOrgID
	}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT DISTINCT sp.id, sp.slug, sp.name
			 FROM spaces sp
			 WHERE sp.org_id = ?
			   AND sp.id IN (
			       SELECT space_id FROM user_space_roles WHERE user_id = ?
			       UNION
			       SELECT gsr.space_id
			       FROM group_members gm
			       JOIN group_space_roles gsr ON gsr.group_id = gm.group_id
			       WHERE gm.user_id = ?
			   )
			 ORDER BY sp.slug`), org, userID, userID)
	if err != nil {
		return nil, fmt.Errorf("auth: user spaces: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []SpaceInfo{}
	for rows.Next() {
		var r SpaceInfo
		if err := rows.Scan(&r.ID, &r.Slug, &r.Name); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- project membership ---------------------------------------------------------

// spaceExists checks the FK target for a readable error.
func (s *UserStore) spaceExists(ctx context.Context, id string) error {
	var one int
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(`SELECT 1 FROM spaces WHERE id = ?`), id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSpaceNotFound
	}
	return err
}

func (s *UserStore) spaceOrg(ctx context.Context, id string) (string, error) {
	var org string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT org_id FROM spaces WHERE id = ?`), id).Scan(&org)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrSpaceNotFound
	}
	return org, err
}

// AssignProject puts a project into a space (one hop: any previous space
// membership is replaced — a project belongs to at most one space). The
// project must be in the SPACE's org (a space is an org-owned container;
// a cross-org assignment answers the same not-found as an unknown
// project — no existence oracle).
func (s *UserStore) AssignProject(ctx context.Context, spaceID, project, actor string) error {
	sorg, err := s.spaceOrg(ctx, spaceID)
	if err != nil {
		return err
	}
	if err := s.checkProjectInOrg(ctx, project, sorg); err != nil {
		return err
	}
	// ONE transaction: the membership update and the virtual-binding
	// restamp land together or not at all (add-projects-as-config: the
	// tx-aware core is the move's one implementation — this route and the
	// declared-projects application share it).
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("auth: assign project to space: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.assignProjectTx(ctx, tx, spaceID, project); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("auth: assign project to space: %w", err)
	}
	s.invalidateAll() // the space grant set may now cover this project
	return nil
}

// UnassignProject removes a project from its space (idempotent when the
// project is ungrouped or in another space — it only clears THIS space's
// membership when it matches).
func (s *UserStore) UnassignProject(ctx context.Context, spaceID, project string) error {
	if err := s.spaceExists(ctx, spaceID); err != nil {
		return err
	}
	if err := s.projectExists(ctx, project); err != nil {
		return err
	}
	// ONE transaction: the membership clear and the restamp together —
	// the same core the declared-projects application uses.
	tx, err := s.d.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("auth: unassign project from space: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.unassignProjectTx(ctx, tx, spaceID, project); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("auth: unassign project from space: %w", err)
	}
	s.invalidateAll()
	return nil
}

// assignProjectTx is AssignProject's tx-aware core: the membership
// UPDATE plus the virtual-binding restamp, on the caller's transaction
// (add-projects-as-config design §3: a declared move goes through the
// membership calls' own core, so the restamp never separates from the
// move it belongs to). No cache drop here — the commit caller's.
func (s *UserStore) assignProjectTx(ctx context.Context, tx *sql.Tx, spaceID, project string) error {
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`UPDATE projects SET space_id = ? WHERE id = ?`), spaceID, project); err != nil {
		return fmt.Errorf("auth: assign project to space: %w", err)
	}
	return s.restampVirtualBindingsTx(ctx, tx, project)
}

// unassignProjectTx is UnassignProject's tx-aware core: the membership
// clear (only when the row sits in the given space) plus the restamp, on
// the caller's transaction. No cache drop here — the commit caller's.
func (s *UserStore) unassignProjectTx(ctx context.Context, tx *sql.Tx, spaceID, project string) error {
	if _, err := tx.ExecContext(ctx, s.d.Rebind(
		`UPDATE projects SET space_id = NULL WHERE id = ? AND space_id = ?`), project, spaceID); err != nil {
		return fmt.Errorf("auth: unassign project from space: %w", err)
	}
	return s.restampVirtualBindingsTx(ctx, tx, project)
}

// restampVirtualBindingsSQL is the 00039 restamp derivation, shared by
// the tx-aware cores (one statement, one law). The comment below is the
// statement's law record.
//
// The restamp re-derives the space binding of every virtual project
// that counts project as a member, after the project moved spaces
// (AssignProject/UnassignProject rewrite projects.space_id without
// going through the virtual-project write paths, so the binding stamped
// on virtual_project_defs would otherwise go STALE — reads serve
// space_id+name from that column, and a stale value shows the pre-move
// space id AND NAME, which can reach a viewer who can no longer see
// that space). The derivation is the 00039 law verbatim: the one
// member group covering EVERY member stamps its space; a mixed or
// all-ungrouped set stamps NULL (mixed then reads as ungrouped on the
// wire by design — the one-space law refuses it on the next
// virtual-project write). Scoped to the moved project's virtual
// projects via the members index (ix_virtual_project_members_project);
// the read-side resolvers' TTL memo converges within its window, the
// same accepted staleness as every other mutation on that path.
const restampVirtualBindingsSQL = `UPDATE virtual_project_defs
 SET space_id = (
     SELECT p.space_id
     FROM projects p
     JOIN virtual_project_members m
       ON m.vp_id = virtual_project_defs.project_id AND m.project_id = p.id
     GROUP BY p.space_id
     HAVING COUNT(*) = (SELECT COUNT(*)
                        FROM virtual_project_members mm
                        WHERE mm.vp_id = virtual_project_defs.project_id))
 WHERE project_id IN (SELECT vp_id FROM virtual_project_members WHERE project_id = ?)`

// restampVirtualBindingsTx is restampVirtualBindings on the caller's
// transaction — the same derivation, so a move and its restamp commit
// together (add-projects-as-config: the declared application's moves
// restamp inside its transaction, never after it).
func (s *UserStore) restampVirtualBindingsTx(ctx context.Context, tx *sql.Tx, project string) error {
	if _, err := tx.ExecContext(ctx, s.d.Rebind(restampVirtualBindingsSQL), project); err != nil {
		return fmt.Errorf("auth: restamp virtual-project space bindings: %w", err)
	}
	return nil
}

// --- space-grant role assignment --------------------------------------------------

// listSpaceRoles returns a space's grant assignments: the group lane
// then the user lane, each id order.
func (s *UserStore) listSpaceRoles(ctx context.Context, spaceID string) ([]SpaceRole, error) {
	if err := s.spaceExists(ctx, spaceID); err != nil {
		return nil, err
	}
	out := []SpaceRole{}
	{
		rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
			`SELECT group_id, role, standing_filter, updated_at, updated_by
			 FROM group_space_roles WHERE space_id = ? ORDER BY group_id`), spaceID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var r SpaceRole
			if err := rows.Scan(&r.PrincipalID, &r.Role, &r.StandingFilter, &r.UpdatedAt, &r.UpdatedBy); err != nil {
				return nil, err
			}
			r.Kind = "group"
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	{
		rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
			`SELECT user_id, role, standing_filter, updated_at, updated_by
			 FROM user_space_roles WHERE space_id = ? ORDER BY user_id`), spaceID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var r SpaceRole
			if err := rows.Scan(&r.PrincipalID, &r.Role, &r.StandingFilter, &r.UpdatedAt, &r.UpdatedBy); err != nil {
				return nil, err
			}
			r.Kind = "user"
			out = append(out, r)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// SetGroupSpaceRole upserts a group's role (and standing filter) on one
// space — the one-grant-covers-many lane. The space must be in the
// GROUP's org, and (org non-empty) in the CALLER's org too — a
// foreign-org space is the same ErrSpaceNotFound as an unknown one
// (add-audit-fixes-3 finding 1: the role lanes never cross tenants,
// and the miss is not an existence oracle).
func (s *UserStore) SetGroupSpaceRole(ctx context.Context, org, groupID, spaceID, role, standingFilter, actor string) error {
	gorg, err := s.groupOrg(ctx, groupID)
	if err != nil {
		return err
	}
	sorg, err := s.spaceOrg(ctx, spaceID)
	if err != nil {
		return err
	}
	if gorg != sorg || (org != "" && sorg != org) {
		return ErrSpaceNotFound // no org-existence oracle
	}
	if err := s.validateAssignment(role, standingFilter); err != nil {
		return err
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO group_space_roles (org_id, group_id, space_id, role, standing_filter, updated_at, updated_by)
			 VALUES ((SELECT org_id FROM spaces WHERE id = ?), ?, ?, ?, ?, ?, ?)
			 ON CONFLICT (group_id, space_id) DO UPDATE SET
			role = excluded.role, standing_filter = excluded.standing_filter,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		spaceID, groupID, spaceID, role, standingFilter, s.now().UnixMilli(), actor); err != nil {
		return fmt.Errorf("auth: set group space role: %w", err)
	}
	s.invalidateAll()
	return nil
}

// ClearGroupSpaceRole removes a group's grant on one space. org (when
// non-empty) scopes the clear to the caller's tenant — a foreign-org
// space is the same ErrSpaceNotFound as an unknown one.
func (s *UserStore) ClearGroupSpaceRole(ctx context.Context, org, groupID, spaceID string) error {
	if err := s.groupExists(ctx, groupID); err != nil {
		return err
	}
	if org != "" {
		sorg, err := s.spaceOrg(ctx, spaceID)
		if err != nil {
			return err
		}
		if sorg != org {
			return ErrSpaceNotFound // no org-existence oracle
		}
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM group_space_roles WHERE group_id = ? AND space_id = ?`), groupID, spaceID); err != nil {
		return fmt.Errorf("auth: clear group space role: %w", err)
	}
	s.invalidateAll()
	return nil
}

// SetUserSpaceRole upserts the user's DIRECT grant on one space. The
// space must be in the USER's org, and (org non-empty) in the CALLER's
// org too — the same no-oracle miss as the group lane.
func (s *UserStore) SetUserSpaceRole(ctx context.Context, org, userID, spaceID, role, standingFilter, actor string) error {
	u, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	sorg, err := s.spaceOrg(ctx, spaceID)
	if err != nil {
		return err
	}
	if u.OrgID != sorg || (org != "" && sorg != org) {
		return ErrSpaceNotFound // no org-existence oracle
	}
	if err := s.validateAssignment(role, standingFilter); err != nil {
		return err
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO user_space_roles (org_id, user_id, space_id, role, standing_filter, updated_at, updated_by)
			 VALUES ((SELECT org_id FROM spaces WHERE id = ?), ?, ?, ?, ?, ?, ?)
			 ON CONFLICT (user_id, space_id) DO UPDATE SET
			role = excluded.role, standing_filter = excluded.standing_filter,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		spaceID, userID, spaceID, role, standingFilter, s.now().UnixMilli(), actor); err != nil {
		return fmt.Errorf("auth: set user space role: %w", err)
	}
	s.invalidate(userID)
	s.invalidateAll()
	return nil
}

// ClearUserSpaceRole removes the user's direct grant on one space.
// org (when non-empty) scopes the clear like the set lane.
func (s *UserStore) ClearUserSpaceRole(ctx context.Context, org, userID, spaceID string) error {
	if _, err := s.GetUser(ctx, userID); err != nil {
		return err
	}
	if org != "" {
		sorg, err := s.spaceOrg(ctx, spaceID)
		if err != nil {
			return err
		}
		if sorg != org {
			return ErrSpaceNotFound // no org-existence oracle
		}
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM user_space_roles WHERE user_id = ? AND space_id = ?`), userID, spaceID); err != nil {
		return fmt.Errorf("auth: clear user space role: %w", err)
	}
	s.invalidate(userID)
	s.invalidateAll()
	return nil
}

// ListUserSpaceRoles returns a user's space grants (the me/detail lane).
func (s *UserStore) ListUserSpaceRoles(ctx context.Context, userID string) ([]SpaceRole, error) {
	if _, err := s.GetUser(ctx, userID); err != nil {
		return nil, err
	}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT space_id, role, standing_filter, updated_at, updated_by
		 FROM user_space_roles WHERE user_id = ? ORDER BY space_id`), userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []SpaceRole{}
	for rows.Next() {
		var r SpaceRole
		if err := rows.Scan(&r.PrincipalID, &r.Role, &r.StandingFilter, &r.UpdatedAt, &r.UpdatedBy); err != nil {
			return nil, err
		}
		r.Kind = "space" // the principal is the caller; this column names the SPACE
		out = append(out, r)
	}
	return out, rows.Err()
}

// resolveSpaceAssignments loads every space grant for one user: the
// group lane (via membership) plus the direct lane, keyed by space id.
// Standing predicates ride along (group predicates OR, user ANDs on top
// — the same shape as the project lane). Org-aware (slice 2): only
// spaces in the USER's org resolve — a foreign-org grant is dead weight
// (writes refuse it; this is the read-side backstop).
func (s *UserStore) resolveSpaceAssignments(ctx context.Context, userID, org string) (map[string][]rawAssignment, error) {
	perSpace := map[string][]rawAssignment{}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT gsr.space_id, gsr.role, gsr.standing_filter, gsr.group_id
			 FROM group_members gm
			 JOIN group_space_roles gsr ON gsr.group_id = gm.group_id
			 JOIN spaces sp ON sp.id = gsr.space_id AND sp.org_id = ?
			 WHERE gm.user_id = ?`), org, userID)
	if err != nil {
		return nil, fmt.Errorf("auth: resolve group space roles: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var spaceID, role, standing, groupID string
		if err := rows.Scan(&spaceID, &role, &standing, &groupID); err != nil {
			return nil, err
		}
		perSpace[spaceID] = append(perSpace[spaceID], rawAssignment{role, standing, "group:" + groupID})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT usr.space_id, usr.role, usr.standing_filter FROM user_space_roles usr
			 JOIN spaces sp ON sp.id = usr.space_id AND sp.org_id = ?
			 WHERE usr.user_id = ?`), org, userID)
	if err != nil {
		return nil, fmt.Errorf("auth: resolve user space roles: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var spaceID, role, standing string
		if err := rows.Scan(&spaceID, &role, &standing); err != nil {
			return nil, err
		}
		perSpace[spaceID] = append(perSpace[spaceID], rawAssignment{role, standing, "user"})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return perSpace, nil
}

// spaceMembers maps space id -> member project ids for the spaces in
// `want` (the user's granted spaces — other spaces' memberships are
// skipped; the resolution never needs them).
func (s *UserStore) spaceMembers(ctx context.Context, want map[string][]rawAssignment) (map[string][]string, error) {
	members := map[string][]string{}
	rows, err := s.d.Read.QueryContext(ctx, s.d.Rebind(
		`SELECT space_id, id FROM projects WHERE space_id IS NOT NULL ORDER BY space_id, id`))
	if err != nil {
		return nil, fmt.Errorf("auth: resolve space members: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var spaceID, projectID string
		if err := rows.Scan(&spaceID, &projectID); err != nil {
			return nil, err
		}
		if len(want[spaceID]) == 0 {
			continue
		}
		members[spaceID] = append(members[spaceID], projectID)
	}
	return members, rows.Err()
}
