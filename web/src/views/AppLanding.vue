<script setup lang="ts">
/**
 * AppLanding (add-dashboard-refactoring §1.3): the `/` resolver — the
 * app opens on DASHBOARDS (the user's "Open with dashboards"), and the
 * project is resolved in this order:
 *
 *   1. user pref `default_project` (the existing overlapping key)
 *   2. localStorage `testorama.lastProject` (App.vue writes it whenever
 *      the project param changes)
 *   3. the first known project
 *   4. no projects → the projects overview (`dashboard`), which owns
 *      the empty / first-run state
 *
 * A tiny real component (the vue-router redirect record is synchronous;
 * this resolves asynchronously like ProjectHomeRedirect — the same
 * pattern) that replace()s onto `{ name: 'dashboards', params }`.
 */
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api/client'
import { useProjectsStore } from '@/stores/projects'
import { spaceSegmentOf } from '@/lib/spaceNav'

const router = useRouter()
const projects = useProjectsStore()

const LAST_PROJECT_KEY = 'testorama.lastProject'

function readPrefDefaultProject(rows: { key: string; value?: unknown }[]): string {
  const row = rows.find((e) => e.key === 'default_project')
  return typeof row?.value === 'string' && row.value ? row.value : ''
}

onMounted(async () => {
  // candidates in priority order; a STALE id (deleted project, revoked
  // grant) falls through to the next instead of landing on a dead
  // route (review fix): the pref and lastProject are validated against
  // the known list — which is visibility-scoped, so a revoked grant
  // drops out exactly like a deleted project
  const candidates: string[] = []
  // 1. the user's pinned default project
  try {
    const res = await api<{ data?: { key: string; value?: unknown }[] }>('/api/v1/me/prefs')
    const pref = readPrefDefaultProject(res.data ?? [])
    if (pref) candidates.push(pref)
  } catch {
    /* prefs unreadable (no session / scope) — next steps are local */
  }
  // 2. the last project this browser visited
  try {
    const last = localStorage.getItem(LAST_PROJECT_KEY)
    if (last) candidates.push(last)
  } catch {
    /* private mode */
  }
  // the known list (the store may still be cold — App.vue's load races
  // ours; load() is the store's idempotent promise-shaped fetch)
  await projects.load().catch(() => {})
  const known = new Set(projects.items.map((p) => p.id))
  const pick = candidates.find((id) => known.has(id))
  if (pick) {
    router.replace({ name: 'dashboards', params: { spaceId: spaceSegmentOf(pick, projects.items), project: pick } })
    return
  }
  // 3. the first known project
  const first = projects.items[0]?.id
  if (first) {
    router.replace({ name: 'dashboards', params: { spaceId: spaceSegmentOf(first, projects.items), project: first } })
    return
  }
  // 4. empty install: the projects overview owns the first-run state
  router.replace({ name: 'dashboard' })
})
</script>

<template>
  <p class="landing">
    Opening…
  </p>
</template>

<style scoped>
.landing {
  margin: 0;
  padding: var(--tor-space-6) 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>
