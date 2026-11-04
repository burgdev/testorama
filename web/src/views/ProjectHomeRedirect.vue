<script setup lang="ts">
/**
 * ProjectHomeRedirect (M5): the project home — when the project's
 * settings carry a `default_dashboard` id (the set-default surface), the
 * home lands there; otherwise Test runs (the historical landing). A real
 * component because vue-router redirects are synchronous and the default
 * check is one fetch; renders nothing but a quiet pending line.
 */
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'

const route = useRoute()
const router = useRouter()
const failed = ref(false)

onMounted(async () => {
  const project = String(route.params.project ?? '')
  try {
    const res = await api<{ data?: { key: string; value?: unknown }[] }>(
      `/api/v1/projects/${encodeURIComponent(project)}/settings`,
    )
    const row = (res.data ?? []).find((e) => e.key === 'default_dashboard')
    if (row && typeof row.value === 'string' && row.value) {
      router.replace({ name: 'board', params: { project, dashboardId: row.value } })
      return
    }
  } catch {
    /* settings unreadable — the plain section landing */
  }
  router.replace({ name: 'testruns', params: { project } })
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
