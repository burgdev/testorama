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
