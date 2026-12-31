<script setup lang="ts">
/**
 * MilestonesView (openspec add-analytics-foundations §4 item 1):
 * the milestones page — the list (name, status, verdict, the readiness
 * census, dates) + the Unassigned bucket + create/rename/merge +
 * release/archive transitions + Re-derive with its dry-run preview.
 *
 * ON THE LIST ANATOMY (add-ui-page-anatomy, task 2.A1b; design 1, D9):
 * TorPageHeader carries the page name, the count ("2 milestones", the
 * total) with the status breakdown after it (design 5's count line: the
 * total first, then the breakdown), the actions on the count line (the
 * Re-derive TRIGGER, the "Show archived" toggle, the one primary "New
 * milestone") and a one-sentence description on one line (the opus UI
 * review's P1-4: the clamp is the guard, never the normal state, so the
 * copy fits 72ch at the wide tiers); the lane tabs sit under the
 * header; the Re-derive panel and the create form sit inline in the
 * page flow under the tabs; the body is the List's (the table at 1024
 * and up, two-line TorListRow rows below 1024: MilestonesTable) with
 * the state ladder (TorSkeleton, TorErrorState, TorEmptyState). No hand
 * page-title rule and no hand count line live here (L27, L34).
 *
 * Route: /projects/{p}/milestones (routes.ts; no nav item yet — the
 * nav rail is another lane's zone; the runs list and the report
 * header's combobox link here).
 */
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NSelect } from 'naive-ui'
import type { MilestoneItem } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import MilestonesTable from '@/components/milestones/MilestonesTable.vue'
import ReDerivePanel from '@/components/milestones/ReDerivePanel.vue'
import UnassignedRunsLane from '@/components/milestones/UnassignedRunsLane.vue'
import { createMilestone, fetchMilestones, fetchUnassignedRuns } from '@/components/milestones/api'
import { MILESTONE_KINDS } from '@/components/milestones/milestones'
import { failText } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'

const route = useRoute()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')

const tab = ref<'milestones' | 'unassigned'>((route.query.tab as string) === 'unassigned' ? 'unassigned' : 'milestones')

watch(
  () => route.query.tab,
  (t) => {
    tab.value = t === 'unassigned' ? 'unassigned' : 'milestones'
  },
)

function setTab(t: 'milestones' | 'unassigned') {
  tab.value = t
}

// ── the list ──────────────────────────────────────────────────────────────

const milestones = ref<MilestoneItem[]>([])
const loading = ref(false)
/** the list's load failure, kept as THROWN: the error state's copy is derived
 *  BY FAILURE KIND (`errorCopy` through `useErrorCopy` — a 404 is the
 *  server's own answer, the client kind; fix-error-copy-by-kind-everywhere,
 *  R1 and R2) */
const { failure: error, copy: errorCopy } = useErrorCopy('Milestones unavailable')
const showArchived = ref(false)
/** the project whose list has answered ('' = none yet): until then no count
 *  stands, in the head or on the tab (openspec fix-loading-states, R1) */
const answeredFor = ref('')
const answered = computed(() => answeredFor.value === project.value)

const visible = computed(() => milestones.value.filter((m) => showArchived.value || m.status !== 'archived'))

/** the Re-derive panel's open state: the TRIGGER lives in the header's
 *  toolbar (aria-expanded), the PANEL in the page flow under the tabs
 *  (the opus UI review's P1-1: inside the toolbar it grew the actions
 *  cluster and pushed the title down) */
const rederiveOpen = ref(false)

/** the count line's breakdown (design 5: the total first, then the
 *  breakdown): the milestones by status, only the statuses that count */
const STATUS_ORDER: readonly MilestoneItem['status'][] = ['open', 'released', 'archived']
const statusBreakdown = computed(() =>
  STATUS_ORDER.map((s) => {
    const n = milestones.value.filter((m) => m.status === s).length
    return n ? `${n} ${s}` : null
  }),
)

/** the empty state's truth: no milestone at all, or only archived ones
 *  hidden by the toggle (its verb turns the toggle on) */
const allArchived = computed(() => !visible.value.length && milestones.value.length > 0)

/** the latest ask of the list: only its answer lands. The project is no key
 *  here: a reader who leaves and returns has asked again, and the first
 *  visit's late answer is still the same project's */
let loadSeq = 0
async function load() {
  if (!project.value) return
  loading.value = true
  error.value = null
  const asked = project.value
  const seq = ++loadSeq
  try {
    const list = await fetchMilestones(asked, { includeArchived: true })
    if (seq !== loadSeq) return
    milestones.value = list
    answeredFor.value = asked
  } catch (err) {
    if (seq === loadSeq) error.value = err
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

onMounted(() => {
  void load()
  void refreshUnassignedTotal()
})
watch(project, () => {
  void load()
  void refreshUnassignedTotal()
})

// the Unassigned tab badge count (quiet: the lane refetches its own
// truth when opened). Loads INDEPENDENTLY of the milestones list: a
// failed list load must never take the live Unassigned surface down
/** the badge is its own project's count: none after a switch until that
 *  project's read answers */
const unassigned = ref<{ project: string; total: number } | null>(null)
const unassignedTotal = computed(() =>
  unassigned.value?.project === project.value ? unassigned.value.total : null)

/** the badge's latest ask, keyed like the list's */
let unassignedSeq = 0
async function refreshUnassignedTotal() {
  const asked = project.value
  const seq = ++unassignedSeq
  try {
    const env = await fetchUnassignedRuns(asked, { limit: 1 })
    if (seq !== unassignedSeq) return
    unassigned.value = { project: asked, total: env.page?.total ?? env.data.length }
  } catch {
    if (seq === unassignedSeq) unassigned.value = null
  }
}

// ── create ────────────────────────────────────────────────────────────────

const creating = ref(false)
const newName = ref('')
const newKind = ref<'milestone' | 'iteration'>('milestone')
const newDescription = ref('')
const newStarts = ref('')
const newEnds = ref('')
const creatingBusy = ref(false)

function openCreate() {
  creating.value = true
  newName.value = ''
  newKind.value = 'milestone'
  newDescription.value = ''
  newStarts.value = ''
  newEnds.value = ''
}

/** yyyy-MM-dd → epoch ms (local midnight); '' passes as 0 = unset */
function dayMs(s: string): number {
  if (!s) return 0
  const t = new Date(`${s}T00:00:00`)
  return Number.isNaN(t.getTime()) ? 0 : t.getTime()
}

async function commitCreate() {
  const name = newName.value.trim()
  if (!name || creatingBusy.value) return
  creatingBusy.value = true
  try {
    const m = await createMilestone(project.value, {
      name,
      kind: newKind.value,
      description: newDescription.value.trim() || undefined,
      startsAt: dayMs(newStarts.value) || undefined,
      endsAt: dayMs(newEnds.value) || undefined,
    })
    toast.success(`Milestone ${m.name} created`)
    creating.value = false
    await load()
  } catch (err) {
    toast.error(failText('Milestone not created', err))
  } finally {
    creatingBusy.value = false
  }
}
</script>

<template>
  <section
    class="milestones"
    data-testid="milestones-view"
  >
    <!-- THE LIST HEADER (design 1): the page name, the count with the
         status breakdown, the actions on the count line (the primary
         last, at the right), the description on one line under both -->
    <TorPageHeader
      title="Milestones"
      :count="answered ? { n: milestones.length, noun: 'milestone' } : undefined"
      :counting="!answered && !error"
      :unread="!answered && !!error"
      :meta="statusBreakdown"
    >
      <template #actions>
        <!-- the Re-derive TRIGGER alone (aria-expanded): its panel is in
             the page flow under the tabs, never inside the toolbar -->
        <button
          type="button"
          class="tor-btn ghost small tor-hit"
          :aria-expanded="rederiveOpen"
          :aria-controls="rederiveOpen ? 'rederive-body' : undefined"
          data-testid="rederive-toggle"
          @click="rederiveOpen = !rederiveOpen"
        >
          <TorIcon
            name="refresh"
            :size="14"
          />
          Re-derive
        </button>
        <!-- the hidden toggle (design 5): sentence case, one shape, an
             aria-pressed button whose label stays put -->
        <button
          type="button"
          class="tor-btn ghost small archived-toggle tor-hit"
          :aria-pressed="showArchived"
          data-testid="milestones-show-archived"
          @click="showArchived = !showArchived"
        >
          Show archived
        </button>
        <button
          type="button"
          class="tor-btn primary small tor-hit"
          data-testid="milestone-create-toggle"
          @click="creating ? (creating = false) : openCreate()"
        >
          <!-- the icon follows the label: plus to open, x to close (the
               opus UI review's P2: a plus on a button reading Close) -->
          <TorIcon
            :name="creating ? 'x' : 'plus'"
            :size="14"
          />
          {{ creating ? 'Close' : 'New milestone' }}
        </button>
      </template>
      <template #description>
        Group test runs into releases and iterations; verdicts freeze at
        release.
      </template>
    </TorPageHeader>

    <!-- the lane tabs under the header (the Defects pattern:
         count-badged tabs) -->
    <div
      class="tabs"
      role="tablist"
      aria-label="Milestones sections"
    >
      <button
        type="button"
        class="tab tor-ring-inset"
        role="tab"
        :aria-selected="tab === 'milestones'"
        data-testid="milestones-tab-list"
        @click="setTab('milestones')"
      >
        Milestones
        <span
          class="tab-count tor-nums"
          :class="{ zero: !answered || !visible.length }"
        >{{ answered ? visible.length : '·' }}</span>
      </button>
      <button
        type="button"
        class="tab tor-ring-inset"
        role="tab"
        :aria-selected="tab === 'unassigned'"
        data-testid="milestones-tab-unassigned"
        @click="setTab('unassigned')"
      >
        Unassigned runs
        <span
          class="tab-count tor-nums"
          :class="{ zero: !unassignedTotal }"
        >{{ unassignedTotal ?? '·' }}</span>
      </button>
    </div>

    <!-- the Re-derive panel: inline in the page flow under the tabs
         (where the create form sits), never a modal, never inside the
         header's toolbar (the opus UI review's P1-1) -->
    <!-- keyed like the lane below: a dry run is its own project's, and Apply
         writes to the project it was run for -->
    <ReDerivePanel
      :key="project"
      :project="project"
      :open="rederiveOpen"
      @applied="load"
    />

    <!-- create form (inline, never a modal — DESIGN.md) -->
    <form
      v-if="creating"
      class="create"
      data-testid="milestone-create-form"
      @submit.prevent="commitCreate"
    >
      <label>
        <span class="lbl">Name</span>
        <input
          v-model="newName"
          type="text"
          class="tor-ring-inset"
          maxlength="256"
          placeholder="1.4.0"
          data-testid="milestone-create-name"
          required
        >
      </label>
      <label>
        <span class="lbl">Kind</span>
        <NSelect
          v-model:value="newKind"
          class="kind-select"
          :options="MILESTONE_KINDS.map((k) => ({ label: k, value: k }))"
          data-testid="milestone-create-kind"
        />
      </label>
      <label>
        <span class="lbl">Starts</span>
        <input
          v-model="newStarts"
          type="date"
          class="tor-ring-inset"
          data-testid="milestone-create-starts"
        >
      </label>
      <label>
        <span class="lbl">Ends</span>
        <input
          v-model="newEnds"
          type="date"
          class="tor-ring-inset"
          data-testid="milestone-create-ends"
        >
      </label>
      <label class="wide">
        <span class="lbl">Description</span>
        <input
          v-model="newDescription"
          type="text"
          class="tor-ring-inset"
          maxlength="512"
          placeholder="optional"
          data-testid="milestone-create-description"
        >
      </label>
      <button
        type="submit"
        class="tor-btn primary small"
        :disabled="creatingBusy || !newName.trim()"
        data-testid="milestone-create-commit"
      >
        Create
      </button>
      <p class="create-hint">
        Milestones also appear by themselves when a run names one (in its
        <code class="tor-mono">milestone</code> property by default).
      </p>
    </form>

    <div class="body">
      <!-- a failed LIST load degrades only the milestones tab: the tabs
           and the Unassigned lane (a LIVE surface) stay navigable, and
           its badge loaded independently above -->
      <!-- until THIS project's list has answered (a former project's rows
           never stand for it), and while an empty list is read again -->
      <TorSkeleton v-if="((!answered && !errorCopy) || (loading && !milestones.length)) && tab === 'milestones'" />
      <TorErrorState
        v-else-if="errorCopy && tab === 'milestones'"
        :message="errorCopy.message"
        :guidance="errorCopy.guidance"
        :correlation-id="errorCopy.correlationId"
        @retry="load"
      />
      <!-- the List's state ladder: the body when it has rows, the one
           TorEmptyState per truth when it has none (L35: the exclusive
           branches count once) -->
      <template v-else-if="tab === 'milestones'">
        <MilestonesTable
          v-if="visible.length"
          :project="project"
          :milestones="visible"
          @changed="load"
        />
        <TorEmptyState
          v-else-if="allArchived"
          title="No milestones to show"
          :hint="`Every milestone of this project is archived (${milestones.length} in all).`"
          data-testid="milestones-empty-archived"
        >
          <button
            type="button"
            class="tor-verb"
            data-testid="milestones-empty-show-archived"
            @click="showArchived = true"
          >
            Show archived
          </button>
        </TorEmptyState>
        <TorEmptyState
          v-else
          title="No milestones yet"
          hint="They appear by themselves when a run names one. You can also create one here."
          data-testid="milestones-empty"
        >
          <button
            type="button"
            class="tor-verb"
            data-testid="milestones-empty-create"
            @click="openCreate()"
          >
            New milestone
          </button>
        </TorEmptyState>
      </template>
      <!-- keyed: the lane loads on mount, so a project switch gives a fresh
           one, holding no row of the former project -->
      <UnassignedRunsLane
        v-else
        :key="project"
        :project="project"
        @assigned="refreshUnassignedTotal"
      />
    </div>
  </section>
</template>

<style scoped>
/* the page: a column of the header, the tabs, (the create form) and
 * the body. The header owns the space below it (--tor-space-4, its
 * chapter): no gap of the page's between the header and the tabs */
.milestones {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}
.tabs {
  display: flex;
  gap: var(--tor-space-1);
  margin-block-end: var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 2px;
  margin-bottom: -1px;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  background: none;
  border: 0;
  border-bottom: 2px solid transparent;
  cursor: pointer;
}
.tab:hover {
  color: var(--color-text-primary);
}
.tab[aria-selected='true'] {
  color: var(--color-nav-item-text-active);
  font-weight: 500;
  border-bottom-color: var(--color-intent-primary-bg);
}
.tab-count {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  padding: 0 5px;
  line-height: 16px;
}
.tab-count.zero {
  opacity: 0.6;
}
/* the "Show archived" toggle's pressed state: the nav's active pair (the
 * pressed toggle grammar Cases' quiet toggle reads) */
.archived-toggle[aria-pressed='true'] {
  color: var(--color-nav-item-text-active);
  background: var(--color-nav-item-bg-active);
  border-color: var(--color-accent-border);
}
.create {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2) var(--tor-space-3);
  align-items: flex-end;
  margin-block-end: var(--tor-space-3);
  padding: var(--tor-space-3);
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.create label {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.create .wide {
  flex: 1;
  min-width: 220px;
}
.lbl {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.create input[type='text'],
.create input[type='date'] {
  padding: 4px 8px;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
}
.kind-select {
  min-width: 128px;
}
.create-hint {
  flex-basis: 100%;
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.body {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
</style>
