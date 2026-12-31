<script setup lang="ts">
/**
 * AppLanding (add-dashboard-refactoring §1.3): the `/` resolver — the
 * app opens on DASHBOARDS (the user's "Open with dashboards"), and the
 * project is resolved in this order:
 *
 *   1. the `start_page` pref (add-settings-redesign R1: 'last_project'
 *      opens the remembered project, 'projects' the overview, any other
 *      non-empty string pins that project) — seeded once from the
 *      retired server-side `default_project` key when the account had
 *      pinned one
 *   2. the per-browser last-project record (navigation memory, the
 *      device bucket's `_lastProject`; App.vue updates it whenever the
 *      project param changes)
 *   3. the first known project
 *   4. no projects → the projects overview (`dashboard`), which owns
 *      the empty / first-run state
 *
 * A tiny real component (the vue-router redirect record is synchronous;
 * this resolves asynchronously like ProjectHomeRedirect — the same
 * pattern) that replace()s onto `{ name: 'dashboards', params }`.
 *
 * R1: the prefs store owns the reads (no direct /me/prefs access here
 * anymore — the six-loader unification); whenSettled() waits out the
 * auth probe + hydration so a signed-in user's pinned start page wins
 * over the local guesses.
 */
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import { usePrefsStore } from '@/stores/prefs'
import { spaceSegmentOf } from '@/lib/spaceNav'

const router = useRouter()
const projects = useProjectsStore()
const prefs = usePrefsStore()

onMounted(async () => {
  // the pref plane settles first (boot/local at once; a signed-in user
  // after hydration — a blip keeps the local guesses, never blocks)
  await prefs.whenSettled().catch(() => {})
  // candidates in priority order; a STALE id (deleted project, revoked
  // grant) falls through to the next instead of landing on a dead
  // route: the pin and the record are validated against the known list
  // — which is visibility-scoped, so a revoked grant drops out exactly
  // like a deleted project
  const start = String(prefs.get('start_page') ?? 'last_project')
  const candidates: string[] = []
  // 1. the user's pinned start page (an explicit project id)
  if (start !== 'last_project' && start !== 'projects') candidates.push(start)
  // 2. the remembered project this browser visited (the default mode)
  if (start === 'last_project') {
    const last = prefs.lastProject
    if (last) candidates.push(last)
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
  // 3. the projects overview is itself the chosen start page
  if (start === 'projects') {
    router.replace({ name: 'dashboard' })
    return
  }
  // 4. the first known project
  const first = projects.items[0]?.id
  if (first) {
    router.replace({ name: 'dashboards', params: { spaceId: spaceSegmentOf(first, projects.items), project: first } })
    return
  }
  // 5. empty install: the projects overview owns the first-run state
  router.replace({ name: 'dashboard' })
})
</script>

<template>
  <p
    class="landing"
    aria-busy="true"
  >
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
