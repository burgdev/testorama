<script setup lang="ts">
/**
 * ProjectHomeRedirect (M5, bug-3 fix): the project home — when the
 * project's settings carry a `default_dashboard` id, the home lands
 * there; otherwise the dashboards LIST (which carries the template
 * picker — never a dead error page). The default board is VERIFIED
 * before the redirect: a stale id (deleted/foreign board) falls back
 * to the list AND clears the stale KV row so the next visit is clean.
 */
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'

const route = useRoute()
const router = useRouter()
const failed = ref(false)

onMounted(async () => {
  const project = String(route.params.project ?? '')
  // HOT BUG GUARD: an empty project param (a stale link, a redirect from
  // a page that lost its project, a trailing-slash route match) must
  // never build a board/dashboard URL — it collapses to
  // /projects//dashboards which the router mis-parses as
  // {project:'dashboards'}. Land on the overview instead.
  if (!project) {
    router.replace({ name: 'dashboard' })
    return
  }
  try {
    const res = await api<{ data?: { key: string; value?: unknown }[] }>(
      `/api/v1/projects/${encodeURIComponent(project)}/settings`,
    )
    const row = (res.data ?? []).find((e) => e.key === 'default_dashboard')
    const boardId = typeof row?.value === 'string' ? row.value : ''
    if (boardId) {
      try {
        // VERIFY the board exists before redirecting (a stale id must
        // never land on "not found")
        await api(`/api/v1/projects/${encodeURIComponent(project)}/dashboards/${encodeURIComponent(boardId)}`)
        router.replace({ name: 'board', params: { project, dashboardId: boardId } })
        return
      } catch {
        // stale default: clear the KV row, land on the dashboards list
        void api(`/api/v1/projects/${encodeURIComponent(project)}/settings/default_dashboard`, { method: 'DELETE' }).catch(() => {})
      }
    }
  } catch {
    /* settings unreadable — the dashboards list still lands helpfully */
  }
  router.replace({ name: 'dashboards', params: { project } })
})
</script>

<template>
  <p class="pending">
    {{ failed ? 'Project not found.' : 'Opening…' }}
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
