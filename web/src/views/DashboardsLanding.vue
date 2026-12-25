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
 *
 * IT SPEAKS ONLY FROM A SETTLED READ (openspec fix-false-facts R1): the
 * zero-board page needs a board list that has been read and holds no
 * board. Until then, and from boards known until the board route takes
 * this one's place, the page is the opening line. The landing is resolved
 * when the read settles, not when the page mounts, so a Retry that finds
 * boards opens them.
 *
 * RUNS AND NO BOARD (fix-false-facts R12): a project with at least one
 * test run renders the shipped "Last test runs" template here, read-only
 * (no board id: no widget menu, no edit verb, nothing written), with
 * "Save as my dashboard" as the one primary. No run, an unread or
 * unknowable count (a virtual project) or no such template keeps the
 * picker.
 */
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDashboardsStore } from '@/stores/dashboards'
import { useProjectsStore } from '@/stores/projects'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import DashboardTemplatePicker from '@/components/dashboards/DashboardTemplatePicker.vue'
import DashboardNewPopover from '@/components/dashboards/DashboardNewPopover.vue'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import type { DashboardTemplate } from '@/api/types'

/** the runtime (and its charts) load only when a default board is drawn:
 *  the landing itself stays a small chunk on the way to a saved board */
const DashboardRuntime = defineAsyncComponent(() => import('@/components/dashboards/DashboardRuntime.vue'))

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')

const slice = computed(() => store.projects[project.value])
const error = computed(() => slice.value?.error ?? '')
/** the board list has been read (R1): the one fact "none" may stand on */
const read = computed(() => !!slice.value?.loaded)
const templates = computed<DashboardTemplate[]>(() => slice.value?.templates ?? [])
const list = computed(() => slice.value?.list ?? [])

// ── runs and no board (R12) ─────────────────────────────────────────────

/** the template the read-only default board is drawn from */
const DEFAULT_TEMPLATE = 'last-test-runs'

const projects = useProjectsStore()
/** the project whose number of runs has been read for this landing */
const countedFor = ref('')

/** the default board's template, when this project is owed one: its own
 *  listing row counts a run (a virtual project's row carries no count) */
const defaultBoard = computed(() => {
  if (countedFor.value !== project.value || projects.errorCopy) return undefined
  const row = projects.items.find((p) => p.id === project.value)
  if (!row || row.kind === 'virtual' || !(row.testruns > 0)) return undefined
  return templates.value.find((t) => t.key === DEFAULT_TEMPLATE)
})

/** what the page may say: nothing about boards until the list is read and
 *  holds none, and then nothing until the number of runs is read too */
const phase = computed<'opening' | 'failed' | 'default' | 'none'>(() => {
  if (error.value) return 'failed'
  if (!read.value || list.value.length) return 'opening'
  if (countedFor.value !== project.value) return 'opening'
  return defaultBoard.value ? 'default' : 'none'
})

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

/** THE RESOLUTION, run when the read settles: with boards, onto the
 *  landing board; without, the number of runs is read fresh (the listing
 *  the app booted with may predate the project's first upload) */
async function land() {
  const p = project.value
  if (!list.value.length) {
    countedFor.value = ''
    await projects.load(true)
    if (project.value === p) countedFor.value = p
    return
  }
  const target = store.landingId(p)
  if (target) {
    router.replace({
      name: 'board',
      params: { ...projectParams(p), dashboardId: target },
      query: route.query,
      hash: route.hash,
    })
  } else {
    // boards exist but none resolve (should not happen: defaultId falls
    // back to tabs[0]); the manage list is the honest destination
    router.replace({ name: 'dashboards-manage', params: projectParams(p), query: route.query, hash: route.hash })
  }
}

// keyed on the READ, never on the list: a board created here (the picker,
// "Save as my dashboard", the New dashboard popover) is opened by the verb
// that created it, and this must not answer it a second time
watch(
  () => [project.value, read.value] as const,
  ([p, isRead]) => {
    if (route.name !== 'dashboards') return
    if (!p) {
      // HOT BUG GUARD: an empty project param must never build a board URL
      router.replace({ name: 'dashboard' })
      return
    }
    if (isRead) void land()
    else void store.load(p)
  },
  { immediate: true },
)
</script>

<template>
  <!-- the loading and error lines: `.notice`, never `.state` (the
       TorEmptyState root's own class: a parent's scoped rule reaches the
       child's root, and this file's old `.state` padding overrode the
       primitive's, so the picker's cards sat on the frame's border: the
       opus UI review of record, item 4's 390 half) -->
  <p
    v-if="phase === 'opening'"
    class="notice"
  >
    Opening…
  </p>
  <p
    v-else-if="phase === 'failed'"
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
  <!-- ONE PAGE, TWO BODIES, one header (L26). With runs and no board
       (R12) it is the default board: the template from the project's own
       data, read-only (no board id: the runtime draws no widget menu), with
       no filter bar, no auto-refresh and no reading of the link's query: a
       view to look at, and saving it gives the rest. Else THE ZERO-BOARD
       LANDING (the List anatomy, no rows): the title, the count "0
       dashboards", then the one TorEmptyState whose body IS the create
       flow: the template picker, then the "or" line with the New dashboard
       door after it -->
  <section
    v-else
    class="landing"
    :data-testid="defaultBoard ? 'dashboards-default' : 'dashboards-landing'"
  >
    <TorPageHeader
      :title="defaultBoard ? defaultBoard.name : 'Dashboards'"
      :count="defaultBoard ? undefined : { n: list.length, noun: 'dashboard' }"
      :meta="defaultBoard ? ['default view, not saved'] : undefined"
      data-testid="dashboards-landing-header"
    >
      <template
        v-if="defaultBoard"
        #actions
      >
        <button
          type="button"
          class="tor-btn primary"
          :disabled="!!creating"
          data-testid="default-board-save"
          @click="createFromTemplate(defaultBoard)"
        >
          Save as my dashboard
        </button>
        <DashboardNewPopover
          :project="project"
          variant="default"
        />
      </template>
    </TorPageHeader>
    <DashboardRuntime
      v-if="defaultBoard"
      :key="project"
      :project="project"
      :doc="defaultBoard.doc"
    />
    <TorEmptyState
      v-else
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
