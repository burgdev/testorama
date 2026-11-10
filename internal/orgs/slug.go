// Slug laws (openspec add-orgs-tenancy slice 3, task 3.1; design rules
// 5/6b + the soft-forwarding decision): spaces and projects carry
// display/lookup slugs unique per space (grouped) / per org (ungrouped)
// — the partial unique indexes in 00001 enforce ownership; this file
// owns the DERIVATION (Slugify), the REname bookkeeping (slug_history:
// current-owner-wins, prune-on-yield) and the RESOLUTION seam
// (current slug first, history row second → the 301 target for slice
// 4's URL grammar).
package orgs

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// Slug kinds — exactly the two slug-bearing entities below orgs (rule
// 6b). Orgs do not appear: an org slug rename changes the HOST and
// rides org_host_redirects instead.
const (
	KindProject = "project"
	KindSpace   = "space"
)

// IsReservedSlug reports whether the label is an instance-reserved infra
// label (www, api, mcp, …): under subdomain routing such hosts belong to
// the PLATFORM, never an org. The org URL grammar (slice 4) consults
// this to decide which {label}.{suffix} hosts are org-addressed at all;
// creation already refuses the labels (ValidateOrgSlug), so the two
// lists can never drift apart.
func IsReservedSlug(slug string) bool {
	return reservedOrgSlugs[strings.ToLower(slug)]
}

// slugMax bounds derived slugs (spaces/projects): URL-path-friendly,
// comfortably under every header/path limit while staying readable.
const slugMax = 64

// slugKindTable maps a kind to its owning table (the resolution seam's
// two consumers). Adding a kind is a schema event (a new slug-bearing
// entity) — the map stays closed.
var slugKindTable = map[string]string{KindProject: "projects", KindSpace: "spaces"}

// Slugify derives a URL slug from a display name: lowercase, every
// character outside [a-z0-9] collapses to a dash, dashes fold, ends
// trimmed, capped at slugMax. "" means the name carries no alphanumeric
// at all — the caller refuses (the same law as the CLI's project-id
// grammar).
func Slugify(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	lastDash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash { // fold runs of non-alphanumerics into one dash
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > slugMax {
		out = strings.TrimRight(out[:slugMax], "-")
	}
	return out
}

// SlugRenamed records one entity's slug change in slug_history (the
// last-resort 301 resolver) and prunes the rows the rename supersedes:
//
//   - the freed oldSlug gets a history row (a stale landing link to it
//     forwards to THIS entity's id URL) unless the entity re-claims a
//     slug it held before (idempotent re-record, PK (entity_id,
//     old_slug));
//   - every OTHER entity's alias row for newSlug dies — the renamed
//     entity is the current owner of that label and a redirect row
//     pointing anywhere else would shadow it (current-owner-wins).
//
// oldSlug == newSlug (or either empty) is a no-op — the call sites ride
// the create/update diffs, never book-keep themselves.
func (s *Store) SlugRenamed(ctx context.Context, org, kind, entityID, oldSlug, newSlug string) error {
	if oldSlug == "" || newSlug == "" || oldSlug == newSlug {
		return nil
	}
	if _, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM slug_history WHERE org_id = ? AND kind = ? AND old_slug = ? AND entity_id != ?`),
		org, kind, newSlug, entityID); err != nil {
		return err
	}
	_, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`INSERT INTO slug_history (org_id, kind, entity_id, old_slug, created_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT (entity_id, old_slug) DO UPDATE SET created_at = excluded.created_at`),
		org, kind, entityID, oldSlug, time.Now().UnixMilli())
	return err
}

// ClaimSlug prunes the alias rows a freshly CLAIMED slug supersedes (a
// create, or a rename onto a freed label): the claiming entity becomes
// the current owner and every history row that would redirect that
// label to a former holder yields and is pruned (prune-on-yield; the
// current owner of a name always wins — names are never locked).
func (s *Store) ClaimSlug(ctx context.Context, org, kind, slug string) error {
	if slug == "" {
		return nil
	}
	_, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM slug_history WHERE org_id = ? AND kind = ? AND old_slug = ?`),
		org, kind, slug)
	return err
}

// ForgetSlugHistory drops every history row of one entity (its space
// or project was deleted): a stale link to a deleted entity is a
// genuine 404, never a forward to a dead id.
func (s *Store) ForgetSlugHistory(ctx context.Context, org, kind, entityID string) error {
	_, err := s.d.Write.ExecContext(ctx, s.d.Rebind(
		`DELETE FROM slug_history WHERE org_id = ? AND kind = ? AND entity_id = ?`),
		org, kind, entityID)
	return err
}

// SlugResolution is ResolveSlug's answer.
type SlugResolution struct {
	EntityID string
	// FromHistory: the slug belongs to NO current owner — a history row
	// forwarded it (the stale-landing 301 seam). false = a live current
	// owner answered.
	FromHistory bool
}

// ResolveSlug resolves one slug in an org to its owning entity:
// the CURRENT owner first (projects/spaces partial-unique namespace),
// else the most recent slug_history row (the soft-forwarding
// last resort). ok=false: neither live nor forwarded — a genuine 404.
// org is REQUIRED (the resolution is per-org by law; the caller's
// stamp owns it).
func (s *Store) ResolveSlug(ctx context.Context, org, kind, slug string) (SlugResolution, bool, error) {
	table, ok := slugKindTable[kind]
	if !ok {
		return SlugResolution{}, false, errors.New("orgs: unknown slug kind " + kind)
	}
	if slug == "" {
		return SlugResolution{}, false, nil
	}
	var id string
	err := s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT id FROM `+table+` WHERE org_id = ? AND slug = ?`), org, slug).Scan(&id)
	switch {
	case err == nil:
		return SlugResolution{EntityID: id}, true, nil
	case errors.Is(err, sql.ErrNoRows):
		// fall through to history
	default:
		return SlugResolution{}, false, err
	}
	err = s.d.Read.QueryRowContext(ctx, s.d.Rebind(
		`SELECT entity_id FROM slug_history
		 WHERE org_id = ? AND kind = ? AND old_slug = ?
		 ORDER BY created_at DESC LIMIT 1`), org, kind, slug).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return SlugResolution{}, false, nil
	}
	if err != nil {
		return SlugResolution{}, false, err
	}
	return SlugResolution{EntityID: id, FromHistory: true}, true, nil
}
