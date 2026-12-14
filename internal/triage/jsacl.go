package triage

// jsacl.go — THE AUTHORSHIP ACL (openspec add-js-detector-runtime, task
// 6, Zones B+D): the no-standing-filter law per tier. A JS detector
// reads the failures of every project its tier reaches (through its
// keys, its preview's samples, the defects its keys group) — so whoever
// AUTHORS one must be able to read every one of those projects
// UNFILTERED. A standing-filtered author could otherwise smuggle rows
// they cannot see past their boundary. Hence each tier is the
// intersection of two terms:
//
//	(a) a MANAGER ROLE reaching the tier's plane, and
//	(b) BYPASSING standing filters with NO standing filter anywhere in
//	    the tier's reach.
//
//   - PROJECT (js:p.): (a) the project-settings write bundle in the
//     project (maintainer/admin — the org maintainer's and the owner's
//     content bundles reach it too; the developer/triage role never
//     does); (b) a bypassing effective role there and no standing filter
//     on the actor in it (an explicit grant carrying a filter fails
//     closed, whatever its role).
//   - SPACE (js:s.): (a) an org role that bypasses (org maintainer/owner
//     — managers of every project in the org) or a SPACE-level grant
//     carrying a bypassing role and no filter; (b) bypass unfiltered on
//     EVERY member project of the space (explicit-beats-inherited: a
//     member where an explicit filtered grant replaces the space grant
//     fails closed). An unknown or foreign-org space authors nothing.
//   - ORG (js:g.): (a) the org role's GOVERNANCE bundle carries the
//     org-settings write (owner | admin) ∧ (b) the org role bypasses
//     standing filters (maintainer | owner) — the intersection is
//     EXACTLY THE OWNER: the org admin is content-blind (OrgContentScopes'
//     empty bundle) and never passes (b), the org maintainer never
//     passes (a). And no standing filter on any project the actor holds
//     an assignment in — an owner narrowed by a filtered grant fails
//     closed like anyone else.
//
// THE TERMS ARE ROLE BUNDLES (scope.go's laws), never the instance flag:
// the operations plane is not a content pass, and the authorship ACL is
// about content. Operator principals (tokens, keys, anonymous) never
// author — authorship is a membership act.
//
// THE BLIND 403: the refusal names WHO was refused and the TIER's
// requirement (the port's ForbiddenError) and NOTHING about the slug or
// the row — the check takes no slug, so a nonexistent slug and an
// existing one answer byte-for-byte the same. Call it BEFORE any lookup
// of the slug/row.
//
// THE RE-CHECK: memberships, space composition and grants drift, so the
// law runs again at ACTIVATION (JSACLRecheckFor) and the record is what
// the generation's acl_recheck_json stores. Every refusal is audited
// (who, tier — never the slug).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/jsdetector"
)

// errJSAuthorshipUnwired answers a server that never wired the access
// resolver: loud, never a silent refusal of everyone.
var errJSAuthorshipUnwired = errors.New("the JS detector authorship resolver is not wired on this server")

// The plane-write scopes the role laws are read through (auth's own
// vocabulary — what the settings routes require).
var (
	jsScopeProjectSettings = auth.Scope{Resource: "project-settings", Action: "write"}
	jsScopeOrgSettings     = auth.Scope{Resource: "org-settings", Action: "write"}
)

// Authorship answers which tiers the caller may author from the vantage
// — the port's method (jsdetector.Service): org (the vantage's org),
// space (the vantage project's CURRENT space; an ungrouped project has
// no space tier), project (the vantage project). The law is evaluated on
// the actor's EFFECTIVE ACCESS, read fresh from the store (never the
// request principal's cached role): the activation re-check relies on
// the same read. An unknown or non-member user authors nothing; a store
// failure propagates (fail closed — never a grant on an error).
func (s *Service) Authorship(ctx context.Context, v jsdetector.Vantage) (jsdetector.Capabilities, error) {
	ea, p, err := s.jsAuthorAccess(ctx, v)
	if err != nil || ea == nil {
		return jsdetector.Capabilities{}, err
	}
	caps := jsdetector.Capabilities{}
	caps.Project = s.jsMayAuthorProject(ctx, ea, p, v.OrgID, v.ProjectID)
	caps.Space = s.jsMayAuthorSpace(ctx, ea, v.OrgID, s.spaceOfProject(ctx, v.OrgID, v.ProjectID))
	caps.Org = s.jsMayAuthorOrg(ea, p, v.OrgID)
	return caps, nil
}

// AuthorizeJSAuthor is the per-tier check for ONE explicit owner — the
// authoring-time gate (a create with an explicit owner, a draft on a
// stored row) and, re-run, the activation re-check. nil = allowed; else
// the blind 403 (the port's ForbiddenError: who, tier, requirement — no
// slug, no existence). The owner must be an entity of the vantage's org
// at that tier (the org itself at the org tier); otherwise the same 403.
// The refusal is audited (who, tier — never the slug).
func (s *Service) AuthorizeJSAuthor(ctx context.Context, v jsdetector.Vantage, tier, owner string) *jsdetector.ForbiddenError {
	rec, forbidden := s.JSACLRecheckFor(ctx, v, tier, owner)
	if forbidden == nil {
		return nil
	}
	s.auditf(ctx, v.Actor, "detector.authorship.refused", "js-tier:"+tier, nil, map[string]any{
		"userId": v.UserID, "tier": tier, "requirement": forbidden.Requirement, "granted": rec.Granted})
	return forbidden
}

// JSACLRecheck is the activation's authorship re-check record — what the
// generation's acl_recheck_json stores (the spec: the activation records
// the re-check).
type JSACLRecheck struct {
	Actor   string `json:"actor"` // who was checked (the audit field's form)
	UserID  string `json:"userId"`
	OrgID   string `json:"orgId"`
	Tier    string `json:"tier"`
	OwnerID string `json:"ownerId"`
	// Granted is the law's answer at CheckedAt.
	Granted bool `json:"granted"`
	// Requirement names the tier's requirement (the blind 403's words);
	// Reason carries it on a refusal.
	Requirement string `json:"requirement"`
	Reason      string `json:"reason,omitempty"`
	CheckedAt   int64  `json:"checkedAt"`
}

// JSACLRecheckFor runs the law for one (tier, owner) and answers the
// record of that run plus the refusal (nil when granted). The activate
// flow stores the record; the authoring flow returns the refusal.
func (s *Service) JSACLRecheckFor(ctx context.Context, v jsdetector.Vantage, tier, owner string) (JSACLRecheck, *jsdetector.ForbiddenError) {
	rec := JSACLRecheck{Actor: v.Actor, UserID: v.UserID, OrgID: v.OrgID, Tier: tier, OwnerID: owner,
		Requirement: jsdetector.Requirement(tier), CheckedAt: nowMillis()}
	refuse := func(why string) (JSACLRecheck, *jsdetector.ForbiddenError) {
		rec.Granted, rec.Reason = false, why
		return rec, &jsdetector.ForbiddenError{Actor: v.Actor, Tier: tier, Requirement: rec.Requirement}
	}
	ea, p, err := s.jsAuthorAccess(ctx, v)
	if err != nil {
		return refuse("the author's access could not be resolved")
	}
	if ea == nil {
		return refuse("not a member of the organization")
	}
	var granted bool
	switch tier {
	case jsdetector.TierProject:
		granted = s.jsMayAuthorProject(ctx, ea, p, v.OrgID, owner)
	case jsdetector.TierSpace:
		granted = s.jsMayAuthorSpace(ctx, ea, v.OrgID, owner)
	case jsdetector.TierOrg:
		granted = owner == v.OrgID && s.jsMayAuthorOrg(ea, p, v.OrgID)
	}
	if !granted {
		return refuse("the no-standing-filter law: " + rec.Requirement)
	}
	rec.Granted = true
	return rec, nil
}

// jsAuthorAccess resolves the vantage's actor to its fresh effective
// access and principal: (nil, nil, nil) for a principal that is not a
// user (operators never author) or a user the store does not know.
func (s *Service) jsAuthorAccess(ctx context.Context, v jsdetector.Vantage) (*auth.EffectiveAccess, *auth.Principal, error) {
	if v.UserID == "" {
		return nil, nil, nil
	}
	if s.JSAuthorAccess == nil {
		return nil, nil, errJSAuthorshipUnwired
	}
	ea, err := s.JSAuthorAccess(ctx, v.UserID)
	if errors.Is(err, auth.ErrNotFound) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("JS detector authorship: resolve access for %s: %w", v.Actor, err)
	}
	if ea == nil || ea.User == nil || ea.User.Disabled || ea.User.OrgID != v.OrgID || ea.OrgRole == "" {
		// membership is the door, and only in the vantage's own org
		return nil, nil, nil
	}
	return ea, ea.Principal(), nil
}

// jsBypassesUnfiltered answers term (b) for ONE project: a bypassing
// effective role there (the org role's default or a grant) and NO
// standing filter on the actor in it — a filter on any grant fails
// closed, whatever the role.
func jsBypassesUnfiltered(ea *auth.EffectiveAccess, project string) bool {
	pa := ea.Projects[project]
	if pa != nil && len(pa.StandingFilters) > 0 {
		return false
	}
	return auth.OrgRoleBypassesStandingFilters(ea.OrgRole) || (pa != nil && pa.BypassesStandingFilters)
}

// jsMayAuthorProject is the project tier's law for one project of the
// org: (a) the project-settings write bundle in it, (b) unfiltered
// bypass there. A project outside the org (or unknown) authors nothing.
func (s *Service) jsMayAuthorProject(ctx context.Context, ea *auth.EffectiveAccess, p *auth.Principal, org, project string) bool {
	if project == "" || org == "" {
		return false
	}
	var projectOrg string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT org_id FROM projects WHERE id = ?`), project).Scan(&projectOrg); err != nil || projectOrg != org {
		return false
	}
	return p.GrantsIn(project, jsScopeProjectSettings) && jsBypassesUnfiltered(ea, project)
}

// jsMayAuthorSpace is the space tier's law for one space of the org:
// (a) an org role that bypasses, or a space-level grant with a bypassing
// role and no filter; (b) unfiltered bypass on EVERY member project. A
// space outside the org (or unknown) authors nothing — and an empty
// space has no member to stand on: only (a) decides there.
func (s *Service) jsMayAuthorSpace(ctx context.Context, ea *auth.EffectiveAccess, org, space string) bool {
	if space == "" || org == "" {
		return false
	}
	var spaceOrg string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT org_id FROM spaces WHERE id = ?`), space).Scan(&spaceOrg); err != nil || spaceOrg != org {
		return false
	}
	if !auth.OrgRoleBypassesStandingFilters(ea.OrgRole) && !s.jsHoldsSpaceGrant(ctx, org, ea.User.ID, space) {
		return false
	}
	members, err := s.spaceMemberProjects(ctx, space, org)
	if err != nil {
		return false // fail closed on a read failure
	}
	for _, member := range members {
		if !jsBypassesUnfiltered(ea, member) {
			return false // a member the author cannot read unfiltered
		}
	}
	return true
}

// jsHoldsSpaceGrant answers whether the user holds a SPACE-level grant
// (the user lane or a group's) on the space with a bypassing role and no
// standing filter of its own.
func (s *Service) jsHoldsSpaceGrant(ctx context.Context, org, userID, space string) bool {
	probe := func(q string, args ...any) bool {
		grants, err := s.spaceGrantsOf(ctx, q, args...)
		if err != nil {
			return false
		}
		for _, g := range grants {
			if g.standing == "" && auth.BypassesStandingFilters(g.role) {
				return true
			}
		}
		return false
	}
	if probe(`SELECT usr.role, COALESCE(usr.standing_filter,'') FROM user_space_roles usr
			WHERE usr.space_id = ? AND usr.user_id = ?`, space, userID) {
		return true
	}
	return probe(`SELECT gsr.role, COALESCE(gsr.standing_filter,'') FROM group_space_roles gsr
			JOIN group_members gm ON gm.group_id = gsr.group_id
			WHERE gsr.space_id = ? AND gm.user_id = ?`, space, userID)
}

// spaceMemberProjects lists a space's member projects inside the org.
func (s *Service) spaceMemberProjects(ctx context.Context, space, org string) ([]string, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id FROM projects WHERE space_id = ? AND org_id = ?`), space, org)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var member string
		if err := rows.Scan(&member); err != nil {
			return nil, err
		}
		out = append(out, member)
	}
	return out, rows.Err()
}

// spaceGrant is one loaded (role, standing filter) pair.
type spaceGrant struct{ role, standing string }

// spaceGrantsOf loads the (role, standing filter) rows of one lane's
// query (a read failure answers false — fail closed).
func (s *Service) spaceGrantsOf(ctx context.Context, q string, args ...any) ([]spaceGrant, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []spaceGrant
	for rows.Next() {
		var g spaceGrant
		if err := rows.Scan(&g.role, &g.standing); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// jsMayAuthorOrg is the org tier's law: the governance write (owner |
// admin) ∧ the org role's bypass (maintainer | owner) = EXACTLY THE
// OWNER — and no standing filter on any project the actor holds an
// assignment in (the org detector reads every project of the org).
func (s *Service) jsMayAuthorOrg(ea *auth.EffectiveAccess, p *auth.Principal, org string) bool {
	if org == "" || ea.User.OrgID != org {
		return false
	}
	if !ea.GovScopes.Grants(jsScopeOrgSettings) || !auth.OrgRoleBypassesStandingFilters(ea.OrgRole) {
		return false
	}
	for _, pa := range ea.Projects {
		if len(pa.StandingFilters) > 0 {
			return false
		}
	}
	return true
}

// spaceOfProject answers the project's CURRENT space ("" = ungrouped or
// unknown) inside the org — the vantage's space tier is the vantage
// project's space.
func (s *Service) spaceOfProject(ctx context.Context, org, project string) string {
	if project == "" {
		return ""
	}
	var space sql.NullString
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT space_id FROM projects WHERE id = ? AND org_id = ?`), project, org).Scan(&space); err != nil {
		return ""
	}
	return space.String
}
