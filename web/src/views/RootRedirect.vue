<script setup lang="ts">
/** Landing: / redirects to the first project's testruns once projects
 *  resolve; empty-server gets an onboarding state (no projects yet). */
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useProjectsStore } from '@/stores/projects'
import EmptyState from '@/components/EmptyState.vue'
import ErrorState from '@/components/ErrorState.vue'

const router = useRouter()
const projects = useProjectsStore()
const settled = ref(false)

onMounted(async () => {
  await projects.load(true)
  settled.value = true
  if (projects.items.length) {
    router.replace({ name: 'testruns', params: { project: projects.items[0].id } })
  }
})

function retry() {
  void projects.load(true).then(() => {
    if (projects.items.length) {
      router.replace({ name: 'testruns', params: { project: projects.items[0].id } })
    }
  })
}
</script>

<template>
  <ErrorState
    v-if="projects.error"
    :message="`Projects unavailable: ${projects.error}`"
    guidance="Check the server is reachable and your API key is valid (Settings)."
    @retry="retry"
  />
  <EmptyState
    v-else-if="settled"
    title="No projects yet"
    hint="Upload results for a project and it appears here: curl -F files=@results.zip <server>/api/v1/projects/<name>/uploads"
  />
  <div
    v-else
    class="landing"
    aria-busy="true"
  >
    Loading projects…
  </div>
</template>

<style scoped>
.landing {
  padding: var(--tor-space-8);
  color: var(--color-text-muted);
}
</style>
