// space.go — the push-time space resolution (openspec
// add-push-space-default): the owner's law, verbatim intent —
// "Usually if a project is pushed it should go automatically into a
// space, if user (or token) belongs to only one space this is the
// default, if it has multiple a space needs to be defined when pushing
// test results".
//
// The resolution order, applied at PROJECT-MINT time only (a re-push of
// an existing project never moves it):
//
//  1. EXPLICIT — the push carries a space segment (slug or id, the
//     opaque-segment law; the reserved "general" segment is the
//     explicit ungrouped choice). A segment naming no space in the
//     push's org is an honest 400 naming what was sent — never a
//     silent ungrouped landing.
//  2. TOKEN — a space scoped to the upload token. BLOCKED today: the
//     token model (api_keys / PATs) carries project scope + scopes,
//     no space binding exists yet (see the change's proposal); the
//     resolution skips this tier cleanly.
//  3. USER — the pushing identity (the session user, or a PAT's
//     owner — the server resolves who that is and passes the user id)
//     belongs to EXACTLY ONE space: that space is the default.
//     Multiple spaces without an explicit choice REFUSE, naming the
//     spaces (the honest refusal beats the surprise ungrouped
//     landing). Zero memberships — or no identity at all (CI keys,
//     auth=none, the volume watcher, offline imports) — keeps
//     ungrouped, today's behavior.
//  4. UNGROUPED — no space resolves; space_id NULL.
//
// The identity→spaces lookup is INJECTED by the server (the auth store
// owns it); ingest stays auth-free. A nil callback (bare constructors,
// embedders) means tier 3 never fires — every non-explicit push lands
// ungrouped exactly as before.
package ingest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// SpaceRef is one space of a pushing identity, shaped for the refusal
// message: the name (human label) and the slug (the passable segment),
// plus the id.
type SpaceRef struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// generalSegment mirrors the reserved URL segment (orgs.GeneralSegment
// — repeated here so ingest stays orgs-free): the NULL space's name.
const generalSegment = "general"

// resolveMintSpace resolves the space a NEWLY MINTED project lands in:
// explicit segment > the pushing identity's single space > ungrouped.
// Callers run it ONLY on the mint path; existing projects keep their
// space. org must be the normalized write org (never "").
func (s *Service) resolveMintSpace(ctx context.Context, org, explicit, pusherUserID string) (string, *APIError) {
	explicit = strings.TrimSpace(explicit)
	if explicit != "" {
		// The reserved segment IS the ungrouped choice (the opaque-
		// segment law: "general" names the NULL space; no live space can
		// own that slug).
		if explicit == generalSegment {
			return "", nil
		}
		var id string
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT id FROM spaces WHERE org_id = ? AND (id = ? OR slug = ?)`),
			org, explicit, explicit).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return "", apiErr(400, "space-not-found",
				fmt.Sprintf("space %q not found in this org", explicit),
				"pass a space id or slug (see GET /api/v1/admin/spaces), or the reserved segment \"general\" to push ungrouped")
		}
		if err != nil {
			return "", s.internalErr(err)
		}
		return id, nil
	}
	// Tier 2 (token-scoped space): the api_keys model carries projects +
	// scopes only — no space binding exists to resolve. Skipped; a PAT
	// resolves through its OWNER below (the owner's law: "if user (or
	// token) belongs to only one space").
	if pusherUserID == "" || s.SpaceMemberships == nil {
		return "", nil // no identity (or no lookup wired): ungrouped, today's law
	}
	refs, err := s.SpaceMemberships(ctx, org, pusherUserID)
	if err != nil {
		return "", s.internalErr(err)
	}
	switch len(refs) {
	case 0:
		return "", nil // no membership: ungrouped
	case 1:
		return refs[0].ID, nil
	default:
		return "", apiErr(400, "space-ambiguous",
			fmt.Sprintf("%s belongs to %d spaces: %s — a space needs to be defined when pushing test results",
				pusherUserID, len(refs), spaceList(refs)),
			"pass --space <slug-or-id> (testo upload/watch/run), the space upload parameter (X-Space header, ?space= or the space form field), or --space general to push ungrouped")
	}
}

// spaceList renders the refusal's space names: `Payments (payments),
// Checkout (checkout)` — the human label plus the passable segment
// (once when they coincide).
func spaceList(refs []SpaceRef) string {
	parts := make([]string, 0, len(refs))
	for _, r := range refs {
		if r.Name != "" && r.Name != r.Slug {
			parts = append(parts, fmt.Sprintf("%s (%s)", r.Name, r.Slug))
		} else {
			parts = append(parts, r.Slug)
		}
	}
	return strings.Join(parts, ", ")
}
