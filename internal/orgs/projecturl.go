// Project/space URL grammar resolution (openspec add-orgs-tenancy slice
// 4, tasks 4.1/4.2 — the design's "Slug-in-URL vs id-in-URL" + "URL
// grammar details" rulings): the read seam the request chain consumes to
// turn a project path SEGMENT into the live project row, and to decide
// an org's URL SHAPE (flat /projects/{seg} vs spaced
// /spaces/{space}/projects/{seg}).
//
// Laws this file owns:
//   - The project segment accepts id OR slug, interchangeably: the ID
//     resolves first (the "pro_ first" priority — a segment that is a
//     live project's id never falls through to a same-named slug), then
//     the slug IN SCOPE (the space the URL names, or the ungrouped
//     namespace under /spaces/general/; org-wide for the flat shape).
//   - Stale slugs heal: a segment that matches no current owner checks
//     slug_history (the last-resort 301 resolver — the same seam the
//     space/project rename bookkeeping writes) and answers the project
//     with FromHistory set; the URL layer redirects to the ID url
//     (immutable forever). Resolution is computed per request — nothing
//     is reserved, a freed name is claimable the moment it frees.
//   - Org-level uniformity (task 4.2): an org's URL shape is a property
//     of the ORG, never of one URL — no spaces in the org means the
//     flat shape, one or more spaces means the spaced shape (NULL space
//     renders as the reserved segment "general"). OrgUsesSpaces is the
//     one switch; the one-time adoption flip (first space created) is
//     absorbed by the same 301 seam, not by per-URL branching.
//   - "general" is RESERVED: the URL segment /spaces/general/ always
//     names the NULL space (ungrouped projects); a space can never own
//     the label (ValidateSpaceSegment — creation-side enforcement is
//     the auth store's seam).
//
// Tenancy law unchanged: org is a REQUIRED argument on every read (the
// orgs package's zone law); slugs are display/lookup ONLY.
package orgs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// GeneralSegment is the reserved URL segment naming the NULL space
// (ungrouped projects) in the spaced URL shape: /spaces/general/
// projects/{seg}. Reserved by the URL grammar — a space claiming the
// slug would shadow every ungrouped project's canonical URL.
const GeneralSegment = "general"

// ValidateSpaceSegment enforces the reserved-segment law for space
// slugs: "general" is the URL grammar's NULL-space name and can never
// be a space's own slug. The create/rename seam calls this before a
// space claims a derived slug (auth spaces store; refusal is an honest
// 400, the same class as the org slug's reserved labels).
func ValidateSpaceSegment(slug string) error {
	if slug == GeneralSegment {
		return fmt.Errorf("%w: %q is reserved (the URL segment for ungrouped projects)", ErrSlugInvalid, slug)
	}
	return nil
}

// ProjectRef is one resolved project row for URL purposes.
type ProjectRef struct {
	ProjectID string
	Slug      string
	// SpaceID: "" = ungrouped (NULL space → the "general" segment).
	SpaceID string
	// FromHistory: the segment was a STALE slug — no current owner
	// matched; a slug_history row forwarded it. The URL layer redirects
	// to the project's ID url (immutable forever).
	FromHistory bool
}

// SpaceSegment is a resolved /spaces/{segment} URL value.
type SpaceSegment struct {
	// SpaceID: the space the URL names; "" = the reserved "general"
	// segment (the NULL space / ungrouped scope).
	SpaceID string
	// Stale: the segment was a pre-rename space slug — slug_history
	// forwarded it (the URL layer heals via the canonical redirect).
	Stale bool
}

// OrgUsesSpaces answers the org's URL SHAPE switch (org-level
// uniformity): false = the flat shape /projects/{seg} is canonical;
// true = the spaced shape /spaces/{space|general}/projects/{seg} is.
// The one-time adoption flip rides this read — the first space created
// flips every project URL at once, deliberately.
func (s *Store) OrgUsesSpaces(ctx context.Context, org string) (bool, error) {
	var used bool
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT EXISTS(SELECT 1 FROM spaces WHERE org_id = ?)`), org).Scan(&used)
	if err != nil {
		return false, fmt.Errorf("orgs: org uses spaces: %w", err)
	}
	return used, nil
}

// ResolveSpaceSegment resolves the /spaces/{segment} URL value: the
// reserved "general" segment is the NULL space (never a live-space
// lookup — a space cannot own it), a live slug resolves its space,
// else the space kind's slug_history row forwards it (Stale — a
// pre-rename label; the canonical redirect heals). ok=false: the
// segment names no space, current or historical — a genuine miss.
func (s *Store) ResolveSpaceSegment(ctx context.Context, org, segment string) (SpaceSegment, bool, error) {
	if segment == "" {
		return SpaceSegment{}, false, nil
	}
	if segment == GeneralSegment {
		return SpaceSegment{}, true, nil
	}
	var id string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT id FROM spaces WHERE org_id = ? AND slug = ?`), org, segment).Scan(&id)
	switch {
	case err == nil:
		return SpaceSegment{SpaceID: id}, true, nil
	case errors.Is(err, sql.ErrNoRows):
		// fall through to history
	default:
		return SpaceSegment{}, false, fmt.Errorf("orgs: resolve space segment: %w", err)
	}
	err = s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT entity_id FROM slug_history
		 WHERE org_id = ? AND kind = ? AND old_slug = ?
		 ORDER BY created_at DESC LIMIT 1`), org, KindSpace, segment).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return SpaceSegment{}, false, nil
	}
	if err != nil {
		return SpaceSegment{}, false, fmt.Errorf("orgs: resolve space segment: %w", err)
	}
	// The history row may outlive its space only if the delete forgot to
	// (ForgetSlugHistory clears on delete): a space that no longer exists
	// is a dead label, not a forward.
	var live string
	err = s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT id FROM spaces WHERE org_id = ? AND id = ?`), org, id).Scan(&live)
	if errors.Is(err, sql.ErrNoRows) {
		return SpaceSegment{}, false, nil
	}
	if err != nil {
		return SpaceSegment{}, false, fmt.Errorf("orgs: resolve space segment: %w", err)
	}
	return SpaceSegment{SpaceID: live, Stale: true}, true, nil
}

// LookupProjectSegment resolves one project path segment (id OR slug)
// inside a scope. scope=nil is the FLAT shape: the id resolves first
// (org-wide), then the slug org-wide (0..N rows — a slug is unique per
// space, so a spaces org can legitimately answer several current
// owners; the flat landing then serves the picker, never a guess).
// scope!=nil is the SPACED shape: the id resolves first (a live id is
// the truth wherever the URL put it — a wrong space heals at the URL
// layer), then the slug IN that scope (the named space, or the
// ungrouped namespace under the reserved general segment), then the
// slug ORG-WIDE live (design rule 5's "mismatch → canonical redirect":
// a project that moved spaces keeps its old-space URLs healing, the
// same law as the adoption flip).
//
// A slug segment with no current owner anywhere falls to slug_history
// — the last-resort 301 seam (FromHistory). Empty answer: a genuine
// miss. Rows are ordered (space, id) so the ambiguous case is
// deterministic.
func (s *Store) LookupProjectSegment(ctx context.Context, org string, scope *SpaceSegment, segment string) ([]ProjectRef, error) {
	if segment == "" {
		return nil, nil
	}
	// ID first (the resolver's priority law): an id that matches is the
	// answer wherever the URL's scope pointed it.
	if ref, ok, err := s.projectByID(ctx, org, segment); err != nil {
		return nil, err
	} else if ok {
		return []ProjectRef{ref}, nil
	}
	// Slug in scope first (the address), then org-wide live as the
	// wrong-space heal (rule 5's "mismatch → canonical redirect"), then
	// history. A nil scope IS the org-wide (flat) lookup.
	refs, err := s.lookupProjectSlug(ctx, org, scope, segment)
	if err != nil {
		return nil, err
	}
	if len(refs) == 0 && scope != nil {
		refs, err = s.lookupProjectSlug(ctx, org, nil, segment)
		if err != nil {
			return nil, err
		}
	}
	if len(refs) > 0 {
		return refs, nil
	}
	// History: the stale-slug heal (org-wide — the history row names the
	// entity; its CURRENT row decides the canonical URL).
	var id string
	err = s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT entity_id FROM slug_history
		 WHERE org_id = ? AND kind = ? AND old_slug = ?
		 ORDER BY created_at DESC LIMIT 1`), org, KindProject, segment).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // a genuine miss
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: lookup project segment: %w", err)
	}
	ref, ok, err := s.projectByID(ctx, org, id)
	if err != nil || !ok {
		return nil, err // a dead history row (project gone): a genuine miss
	}
	ref.FromHistory = true
	return []ProjectRef{ref}, nil
}

// lookupProjectSlug scans the CURRENT owners of one slug: org-wide
// when scope is nil (the flat shape's ambiguity surface), inside the
// named space / ungrouped namespace otherwise. Ordered (space, id) so
// the ambiguous answer is deterministic.
func (s *Store) lookupProjectSlug(ctx context.Context, org string, scope *SpaceSegment, slug string) ([]ProjectRef, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if scope == nil {
		rows, err = s.d.Read.QueryContext(ctx, s.d.Rebind(
			`SELECT id, slug, space_id FROM projects
			 WHERE org_id = ? AND slug = ? AND slug <> ''
			 ORDER BY space_id, id`), org, slug)
	} else if scope.SpaceID == "" {
		rows, err = s.d.Read.QueryContext(ctx, s.d.Rebind(
			`SELECT id, slug, space_id FROM projects
			 WHERE org_id = ? AND slug = ? AND slug <> '' AND space_id IS NULL`), org, slug)
	} else {
		rows, err = s.d.Read.QueryContext(ctx, s.d.Rebind(
			`SELECT id, slug, space_id FROM projects
			 WHERE org_id = ? AND slug = ? AND slug <> '' AND space_id = ?`), org, slug, scope.SpaceID)
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: lookup project slug: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []ProjectRef{}
	for rows.Next() {
		var r ProjectRef
		var space sql.NullString
		if err := rows.Scan(&r.ProjectID, &r.Slug, &space); err != nil {
			return nil, err
		}
		if space.Valid {
			r.SpaceID = space.String
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Store) projectByID(ctx context.Context, org, id string) (ProjectRef, bool, error) {
	var r ProjectRef
	var space sql.NullString
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT id, slug, space_id FROM projects WHERE org_id = ? AND id = ?`), org, id).
		Scan(&r.ProjectID, &r.Slug, &space)
	if errors.Is(err, sql.ErrNoRows) {
		return ProjectRef{}, false, nil
	}
	if err != nil {
		return ProjectRef{}, false, fmt.Errorf("orgs: project by id: %w", err)
	}
	if space.Valid {
		r.SpaceID = space.String
	}
	return r, true, nil
}

// SpaceSegmentFor renders the URL segment a project's space answers to:
// the space's CURRENT slug (live row — never a stale one), or the
// reserved general segment for the NULL space. ok=false: the project's
// space row vanished (a hand-edited table; the FK keeps deletes
// consistent) — the URL layer treats the project as ungrouped.
func (s *Store) SpaceSegmentFor(ctx context.Context, org, spaceID string) (string, bool, error) {
	if spaceID == "" {
		return GeneralSegment, true, nil
	}
	var slug string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT slug FROM spaces WHERE org_id = ? AND id = ?`), org, spaceID).Scan(&slug)
	if errors.Is(err, sql.ErrNoRows) {
		return GeneralSegment, false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("orgs: space segment: %w", err)
	}
	if slug == "" {
		return GeneralSegment, false, nil // slugless row: outside the namespace
	}
	return slug, true, nil
}
