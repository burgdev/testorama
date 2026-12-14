/**
 * Space-scoped navigation law (openspec add-spaces-first-class, the
 * owner ruling verbatim: "spaces should be fixed in the url and each
 * projects needs to belong to a space"): the space segment rides EVERY
 * project URL — /spaces/{space}/projects/{project}/… — including the
 * default (ungrouped) space.
 *
 * The segment grammar mirrors the server's URL law (orgs/projecturl.go,
 * add-orgs-tenancy tasks 4.1/4.2):
 *   - a REAL space answers by its id or slug interchangeably (the SPA
 *     writes the id — the visibility-scoped projects listing carries
 *     spaceId, never the slug; the server heals either form to the
 *     canonical slug on reload, so a post-F5 URL may carry a slug and
 *     every consumer below treats the segment as OPAQUE);
 *   - the reserved "general" segment names the NULL space (ungrouped
 *     projects) — a space can never own that label (server law);
 *   - API calls never change: the space is URL routing only.
 */
import { useRoute } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'

/** the reserved URL segment naming the NULL space (ungrouped projects):
 *  /spaces/general/projects/{seg} — mirrors orgs.GeneralSegment */
export const GENERAL_SPACE = 'general'

/** the display label for the general segment (the selector's option and
 *  the space landing's derived name): the default space is a real scope,
 *  not a "no space" absence */
export const GENERAL_SPACE_LABEL = 'General'

/** the URL space segment for one project id from the visibility-scoped
 *  listing: the project's space id, or the reserved general segment when
 *  the project is ungrouped, not yet in the listing (cold store), or
 *  unknown (revoked/deleted — the server's grammar answers the honest
 *  miss, and a wrong space segment heals to the live canonical). */
export function spaceSegmentOf(
  projectId: string | undefined | null,
  items: ReadonlyArray<{ id: string; spaceId?: string }>,
): string {
  if (!projectId) return GENERAL_SPACE
  return items.find((p) => p.id === projectId)?.spaceId || GENERAL_SPACE
}

/** the space-slug grammar, mirrored from the server (orgs.Slugify —
 *  internal/orgs/slug.go; internal/auth/spaces.go derives every space
 *  slug from its name at create AND rename, so the client can resolve
 *  a healed slug segment from the listing's spaceName without the
 *  admin plane): lowercase, every character outside [a-z0-9] folds
 *  into ONE dash, ends trimmed, capped at 64. "" = no alphanumerics. */
export function spaceSlugOf(name: string): string {
  let out = ''
  let lastDash = false
  for (const ch of name.toLowerCase()) {
    if ((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')) {
      out += ch
      lastDash = false
    } else if (!lastDash) {
      out += '-'
      lastDash = true
    }
  }
  out = out.replace(/^-+|-+$/g, '')
  return out.length > 64 ? out.slice(0, 64).replace(/-+$/, '') : out
}

/** resolve a URL space segment to the space ID the member filter
 *  compares (the opaque-segment law, fix-space-slug): the segment may
 *  be the id OR the slug — the server heals either form to the
 *  canonical slug on reload, so a post-F5 URL carries the slug and the
 *  client resolves it through the visibility-scoped listing. The
 *  listing's spaceSlug (fix-ledger-go, the İ edge) is compared FIRST:
 *  it is the server's own orgs.Slugify value — the one every URL heal
 *  answers — so no client-side re-derivation can drift (JS
 *  "İ".toLowerCase() yields "i̇", Go yields "i"; a "İzmir QA" space
 *  server-slugs to izmir-qa where the mirror below would derive
 *  i-zmir-qa and miss). The mirrored grammar stays ONLY as the
 *  fallback for rows the server has not yet stamped (cold store,
 *  older payload): same grammar, secondary seat. The reserved general
 *  segment (and an empty one) answers '' — the NULL space. A segment
 *  matching NOTHING answers itself: the honest-unknown path (zero
 *  members, the empty state) must stay intact. */
export function resolveSpaceScope(
  segment: string,
  items: ReadonlyArray<{ spaceId?: string; spaceName?: string; spaceSlug?: string }>,
): string {
  if (!segment || segment === GENERAL_SPACE) return ''
  if (items.some((p) => (p.spaceId ?? '') === segment)) return segment
  for (const p of items) {
    if (p.spaceSlug && p.spaceSlug === segment) return p.spaceId ?? ''
  }
  for (const p of items) {
    // the mirrored grammar serves ONLY rows the server has not stamped
    // — a stamped row answers its server slug alone, so each space has
    // ONE slug key (plus the id), never two that can disagree
    if (p.spaceSlug) continue
    const id = p.spaceId ?? ''
    if (id && p.spaceName && spaceSlugOf(p.spaceName) === segment) return id
  }
  return segment
}

/** project-route params carrying the space (the add-spaces-first-class
 *  URL law): every router.push / router-link onto a project-scoped
 *  route spreads this in. The segment follows the CURRENT URL when the
 *  target is the same project (a slug form the server healed on reload
 *  survives in-app navigation without flipping back to the id), else
 *  the target project's own segment from the listing. */
/** tolerant projects-store access: null when no pinia is active (the
 *  unit-mount spec pattern mounts single views with no store install)
 *  — callers degrade to the empty listing, never throw at setup */
export function projectsStoreOrNull(): ReturnType<typeof useProjectsStore> | null {
  try {
    return useProjectsStore()
  } catch {
    return null
  }
}

export function useSpaceNav() {
  // TOLERANT context access: unit mounts of single views (the spec
  // pattern: a mocked vue-router, no pinia install) can carry no route
  // or no active pinia — the composable degrades to the data-derived
  // segment (general when nothing is known) instead of throwing at
  // setup; the installed app always has both
  const route = useRoute() as ReturnType<typeof useRoute> | undefined
  const projects = projectsStoreOrNull()
  function projectParams(project: string | undefined | null): { spaceId: string; project: string } {
    const p = project ?? ''
    const seg =
      p && route?.params?.project === p && route.params.spaceId
        ? String(route.params.spaceId)
        : spaceSegmentOf(p, projects?.items ?? [])
    return { spaceId: seg, project: p }
  }
  return { projectParams }
}
