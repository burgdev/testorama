<script setup lang="ts">
/**
 * DashboardsLanding (add-dashboard-refactoring §2.1/§2.4, slice B): the
 * dashboards shell's '' child — it resolves where the section lands and
 * replace()s onto the board route:
 *
 *   1. the SESSION's last-viewed board when still visible (the
 *      within-session return: Dashboards → Test runs → Dashboards comes
 *      back where you were; sessionStorage, so it dies with the tab)
 *   2. else defaultId = user.default ?? project.default_dashboard ??
 *      tabs[0] (a FRESH landing is always the default — "default" means
 *      what it says)
 *
 * A project with no visible boards at all stays HERE and renders the
 * template-picker empty state (never a redirect to nowhere): a fresh
 * server offers a helpful create flow. The default resolution moved
 * into the store (one home; ProjectHomeRedirect collapsed with it).
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import DashboardTemplatePicker from '@/components/dashboards/DashboardTemplatePicker.vue'
import DashboardNewPopover from '@/components/dashboards/DashboardNewPopover.vue'
import type { DashboardTemplate } from '@/api/types'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')

const loading = computed(() => store.projects[project.value]?.loading ?? false)
const error = computed(() => store.projects[project.value]?.error ?? '')
const templates = computed<DashboardTemplate[]>(() => store.projects[project.value]?.templates ?? [])
const empty = computed(() => (store.projects[project.value]?.list.length ?? 0) === 0)

const creating = ref('')

async function createFromTemplate(t: DashboardTemplate) {
  creating.value = t.key
  try {
    // an ordinary create carrying the template doc (a personal copy)
    const d = await store.create(project.value, { name: t.name, scope: 'personal', doc: t.doc })
    if (d) {
      toast.success(`"${t.name}" created (your personal copy)`)
      router.replace({ name: 'board', params: { ...projectParams(project.value), dashboardId: d.id } })
      return
    }
    toast.error('Not created')
  } catch (err) {
    toast.error(`Not created: ${(err as Error).message}`)
  } finally {
    creating.value = ''
  }
}

onMounted(async () => {
  if (!project.value) {
    // HOT BUG GUARD: an empty project param must never build a board URL
    router.replace({ name: 'dashboard' })
    return
  }
  await store.load(project.value)
  if (empty.value) return // the template picker stays (the empty state)
  const land = store.landingId(project.value)
  if (land) {
    router.replace({ name: 'board', params: { ...projectParams(project.value), dashboardId: land } })
  } else {
    // boards exist but none resolve (should not happen: defaultId falls
    // back to tabs[0]); the manage list is the honest destination
    router.replace({ name: 'dashboards-manage', params: projectParams(project.value) })
  }
})
</script>

<template>
  <p
    v-if="loading"
    class="state"
  >
    Opening…
  </p>
  <p
    v-else-if="error"
    class="state bad"
  >
    Dashboards failed to load: {{ error }}.
    <button
      class="retry"
      type="button"
      @click="store.load(project, true)"
    >
      Retry
    </button>
  </p>
  <!-- EMPTY STATE: the template picker IS the landing (never a blank page) -->
  <section
    v-else
    class="empty"
    aria-label="Create your first dashboard"
  >
    <h1 class="empty-title">
      Dashboards
    </h1>
    <h2>No dashboards yet</h2>
    <p class="empty-hint">
      Start from a default template: it creates <strong>your personal
        copy</strong> you can rearrange freely.
    </p>
    <DashboardTemplatePicker
      :templates="templates"
      :creating="creating"
      @create="createFromTemplate"
    />
    <p class="empty-alt">
      or
      <DashboardNewPopover :project="project" />
    </p>
  </section>
</template>

<style scoped>
.state {
  margin: 0;
  padding: var(--tor-space-6) 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.state.bad {
  color: var(--color-status-failed-text);
}
.retry {
  margin-left: var(--tor-space-2);
  padding: 2px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.retry:hover {
  background: var(--color-control-bg-hover);
}
.retry:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.empty {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-6);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
  max-width: 920px;
}
.empty-title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.empty h2 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.empty-hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.empty-alt {
  margin: var(--tor-space-1) 0 0;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
</style>
