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
 */
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { projectsStoreOrNull, spaceSegmentOf } from '@/lib/spaceNav'

const route = useRoute()
const router = useRouter()
// tolerant: router-only mounts (the spec pattern) degrade to the
// general segment — the server's URL grammar heals any wrong segment
const projects = projectsStoreOrNull()

onMounted(async () => {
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
  await projects?.load().catch(() => {})
  const space = spaceSegmentOf(project, projects?.items ?? [])
  const rest = segs.slice(1).map((s) => encodeURIComponent(s))
  router.replace({
    path: ['/spaces', encodeURIComponent(space), 'projects', encodeURIComponent(project), ...rest].join('/'),
    query: route.query,
    hash: route.hash,
  })
})
</script>

<template>
  <p class="pending">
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
