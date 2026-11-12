<script setup lang="ts">
/**
 * ProjectHomeRedirect (M5 → add-dashboard-refactoring §2.1/§2.4, slice
 * B): the project home now collapses to a plain replace onto the
 * dashboards shell — the DEFAULT-board resolution moved into the store
 * and the shell's '' landing child (one home; it was duplicated in two
 * views). The store's resolution skips stale ids at read (and prunes
 * them on the next write), which replaces this view's old verify-then-
 * DELETE dance (a DELETE a non-maintainer could never perform anyway).
 */
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

onMounted(() => {
  const project = String(route.params.project ?? '')
  const spaceId = String(route.params.spaceId ?? '')
  // HOT BUG GUARD: an empty project param (a stale link, a trailing-slash
  // route match) must never build a board/dashboard URL — /projects//dashboards
  // collapses and the router reads it as {project:'dashboards'}. The overview.
  if (!project || !spaceId) {
    router.replace({ name: 'dashboard' })
    return
  }
  // the space segment rides along (add-spaces-first-class): the home
  // replace stays INSIDE the same space-scoped project URL
  router.replace({ name: 'dashboards', params: { spaceId, project } })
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
