<script setup lang="ts">
/**
 * ProjectSpaceRedirect (openspec add-spaces-first-class — the REVERSED
 * c21ece6 law): project-scoped URLs (/projects/{p}/…) redirect TO their
 * space-scoped form (/spaces/{space}/projects/{p}/…), never away. The
 * space is ALWAYS in the URL — including the default space's reserved
 * "general" segment.
 *
 * A resolver component, not a sync redirect record: the target segment
 * is the project's OWN space, resolved from the visibility-scoped
 * projects listing (spaceSegmentOf). The rest of the path, the query
 * and the hash ride along verbatim — the tab and result selection
 * survive (the same preservation law the retired c21ece6 route had,
 * pointed the other way).
 *
 * An unknown project (revoked grant, deleted, cold listing) falls back
 * to the general segment: the server's URL grammar answers deep links
 * id-stable and heals a wrong space segment to the live canonical, so
 * the honest miss or the healed URL — never a dead end — is the result.
 *
 * THE REVERSED REDIRECT ANSWERS EVERY ROUTE CHANGE THAT LANDS ON THE
 * FLAT URL while this resolver is the matched view (openspec
 * fix-report-deeplink-selection-race, design §3) — never once per mount.
 * The redirect is asynchronous: vue-router awaits the entering record's
 * lazy component (the report view's chunk), and a same-document fragment
 * navigation that lands on the flat URL meanwhile supersedes it
 * (NAVIGATION_CANCELLED). Fired once per mount, the resolver stayed spent
 * on "Opening…" with the hash in the URL and the report never mounted.
 * Hence a watcher on route.fullPath (its immediate run is the mount's):
 * every fire reads the params, the query and the hash of the route THAT
 * fire answers — after its await, never a capture from setup — and the
 * record guard (route.name still this record, first and again after the
 * projects listing) refuses a fire whose navigation has already left the
 * flat URL. The guard after the await is the one the sequences exercise:
 * a navigation away that lands while the listing is awaited resumes after
 * <router-view> has unmounted the resolver. "Once" is kept by the
 * unmount: a replace that lands leaves the record, <router-view>
 * unmounts the resolver and the stopped watcher never fires again.
 */
import { watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { projectsStoreOrNull, spaceSegmentOf } from '@/lib/spaceNav'

const route = useRoute()
const router = useRouter()
// tolerant: router-only mounts (the spec pattern) degrade to the
// general segment — the server's URL grammar heals any wrong segment
const projects = projectsStoreOrNull()

watch(() => route.fullPath, async () => {
  // THE RECORD GUARD, first: only a route still on this record is answered
  if (route.name !== 'project-space-redirect') return
  await projects?.load().catch(() => {})
  // THE RECORD GUARD, again: a navigation away may have landed while the
  // listing was awaited (the resolver is unmounted by then); its late fire
  // is not owed to a route that is not its own
  if (route.name !== 'project-space-redirect') return
  // READ AT FIRE TIME — the route this fire answers, never a capture
  const raw = route.params.pathMatch
  const segs = Array.isArray(raw) ? raw : raw ? [raw] : []
  const project = segs[0] ?? ''
  // the bare shape (/projects or /projects/): the overview owns it
  // (the exact /projects record outranks this catch-all, so this is
  // only a trailing-slash artifact)
  if (!project) {
    router.replace({ name: 'dashboard' })
    return
  }
  const space = spaceSegmentOf(project, projects?.items ?? [])
  const rest = segs.slice(1).map((s) => encodeURIComponent(s))
  router.replace({
    path: ['/spaces', encodeURIComponent(space), 'projects', encodeURIComponent(project), ...rest].join('/'),
    query: route.query,
    hash: route.hash,
  })
}, { immediate: true })
</script>

<template>
  <p
    class="pending"
    aria-busy="true"
  >
    Opening…
  </p>
</template>

<style scoped>
.pending {
  margin: 0;
  padding: var(--tor-space-6) 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>
