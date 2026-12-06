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
 *
 * DEEP LINKS SURVIVE THE LANDING (improve-dashboards design 1): every
 * redirect from here to a board carries the incoming QUERY and HASH, as
 * ProjectSpaceRedirect does — `/dashboards?group_by=external_ref` used
 * to land with "Group by nothing". The create-from-template redirect is
 * the one exception: a newborn board opens on its own defaults, never on
 * a link meant for another board.
 *
 * THE ZERO-BOARD LANDING IS A PAGE (openspec add-ui-page-anatomy, task
 * 3.C; design 9, the master's ruling on the third review's item 3): it
 * is a List with no rows, on the List anatomy — TorPageHeader with the
 * title "Dashboards" and the count "0 dashboards" through `count`, the
 * template picker as the body under ONE TorEmptyState ("No dashboards
 * yet", the hint as its `hint`, the "or" line with DashboardNewPopover
 * after it). The hand `h1.empty-title` rule (the eleventh copy of the
 * page-title rule: L27's finding) is retired. The loading and error
 * branches keep their lines.
 */
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import DashboardTemplatePicker from '@/components/dashboards/DashboardTemplatePicker.vue'
import DashboardNewPopover from '@/components/dashboards/DashboardNewPopover.vue'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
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
const list = computed(() => store.projects[project.value]?.list ?? [])
const empty = computed(() => list.value.length === 0)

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
    router.replace({
      name: 'board',
      params: { ...projectParams(project.value), dashboardId: land },
      query: route.query,
      hash: route.hash,
    })
  } else {
    // boards exist but none resolve (should not happen: defaultId falls
    // back to tabs[0]); the manage list is the honest destination
    router.replace({ name: 'dashboards-manage', params: projectParams(project.value), query: route.query, hash: route.hash })
  }
})
</script>

<template>
  <!-- the loading and error lines: `.notice`, never `.state` (the
       TorEmptyState root's own class: a parent's scoped rule reaches the
       child's root, and this file's old `.state` padding overrode the
       primitive's, so the picker's cards sat on the frame's border: the
       opus UI review of record, item 4's 390 half) -->
  <p
    v-if="loading"
    class="notice"
  >
    Opening…
  </p>
  <p
    v-else-if="error"
    class="notice bad"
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
  <!-- THE ZERO-BOARD LANDING (the List anatomy, no rows): the header
       (the title, the count "0 dashboards"), then the one TorEmptyState
       whose body IS the create flow: the template picker, then the "or"
       line with the New dashboard door after it -->
  <section
    v-else
    class="landing"
    data-testid="dashboards-landing"
  >
    <TorPageHeader
      title="Dashboards"
      :count="{ n: list.length, noun: 'dashboard' }"
      data-testid="dashboards-landing-header"
    />
    <TorEmptyState
      class="empty"
      title="No dashboards yet"
      hint="Start from a default template: it creates your personal copy you can rearrange freely."
      block
      data-testid="dashboards-landing-empty"
    >
      <!-- the body is a COLUMN (the state's slot is a centered row): the
           picker, then the "or" line with the New dashboard door under it.
           `block`: the state's body and slot take the frame's whole
           content width, so the picker lays its cards out three across at
           1440 and inside the dashed frame's inset at 390 (the opus UI
           review of record, item 4; a centered slot shrank it to two) -->
      <div class="empty-body">
        <DashboardTemplatePicker
          class="empty-picker"
          :templates="templates"
          :creating="creating"
          @create="createFromTemplate"
        />
        <p class="empty-alt">
          or
          <!-- the picker is the landing's primary path: the door is the
               plain verb, not a second accent (item 5) -->
          <DashboardNewPopover
            :project="project"
            variant="default"
          />
        </p>
      </div>
    </TorEmptyState>
  </section>
</template>

<style scoped>
.notice {
  margin: 0;
  padding: var(--tor-space-6) 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.notice.bad {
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
.landing {
  display: flex;
  flex-direction: column;
}
/* the empty state's frame: the page's one state, the create flow its
   body (the picker and the "or" line stack under the title and hint) */
.empty {
  max-width: 920px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
}
.empty-body {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
  min-width: 0;
}
/* the picker spans the state's content width (the column centers its
   items, which would shrink the grid to its own content: two columns at
   1440 instead of three, the opus UI review of record's item 4) */
.empty-picker {
  width: 100%;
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
