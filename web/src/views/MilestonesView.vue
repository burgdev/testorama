<script setup lang="ts">
/**
 * MilestonesView (openspec add-analytics-foundations §4 item 1):
 * the milestones page — the list (name, status, verdict, the readiness
 * census, dates) + the Unassigned bucket + create/rename/merge +
 * release/archive transitions + Re-derive with its dry-run preview.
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
import ErrorState from '@/components/ErrorState.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import TorIcon from '@/components/TorIcon.vue'
import MilestonesTable from '@/components/milestones/MilestonesTable.vue'
import ReDerivePanel from '@/components/milestones/ReDerivePanel.vue'
import UnassignedRunsLane from '@/components/milestones/UnassignedRunsLane.vue'
import { createMilestone, fetchMilestones, fetchUnassignedRuns } from '@/components/milestones/api'
import { MILESTONE_KINDS } from '@/components/milestones/milestones'
import { errorLine, failText } from '@/lib/errorText'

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
const error = ref('')
const showArchived = ref(false)

const visible = computed(() => milestones.value.filter((m) => showArchived.value || m.status !== 'archived'))

async function load() {
  if (!project.value) return
  loading.value = true
  error.value = ''
  try {
    milestones.value = await fetchMilestones(project.value, { includeArchived: true })
  } catch (err) {
    const e = err as { status?: number }
    error.value =
      e?.status === 404
        ? 'The milestones API is not mounted on this server yet'
        : errorLine(err, 'Milestones did not load')
  } finally {
    loading.value = false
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
const unassignedTotal = ref<number | null>(null)

async function refreshUnassignedTotal() {
  try {
    const env = await fetchUnassignedRuns(project.value, { limit: 1 })
    unassignedTotal.value = env.page?.total ?? env.data.length
  } catch {
    unassignedTotal.value = null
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
    <header class="head">
      <div class="titles">
        <h1 class="title">
          Milestones
        </h1>
        <p class="subtitle">
          Release entities runs group into: verdicts and readiness from
          the case census, frozen at release. Unassigned runs stay
          first-class.
        </p>
      </div>
      <div class="actions">
        <ReDerivePanel
          :project="project"
          @applied="load"
        />
        <button
          type="button"
          class="tor-btn primary small"
          data-testid="milestone-create-toggle"
          @click="creating ? (creating = false) : openCreate()"
        >
          <TorIcon
            name="plus"
            :size="13"
          />
          {{ creating ? 'Close' : 'New milestone' }}
        </button>
      </div>
      <!-- the lane tabs (the Defects pattern: count-badged tabs) -->
      <div
        class="tabs"
        role="tablist"
        aria-label="Milestones sections"
      >
        <button
          type="button"
          class="tab"
          role="tab"
          :aria-selected="tab === 'milestones'"
          data-testid="milestones-tab-list"
          @click="setTab('milestones')"
        >
          Milestones
          <span
            class="tab-count tor-nums"
            :class="{ zero: !visible.length }"
          >{{ visible.length }}</span>
        </button>
        <button
          type="button"
          class="tab"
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
    </header>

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
          data-testid="milestone-create-starts"
        >
      </label>
      <label>
        <span class="lbl">Ends</span>
        <input
          v-model="newEnds"
          type="date"
          data-testid="milestone-create-ends"
        >
      </label>
      <label class="wide">
        <span class="lbl">Description</span>
        <input
          v-model="newDescription"
          type="text"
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
        Ingest auto-materializes milestones from source rules on first
        sight (the {{ '`milestone`' }} property key by default); creating
        here is the operator path (origin manual).
      </p>
    </form>

    <div class="body">
      <!-- a failed LIST load degrades only the milestones tab: the tabs
           and the Unassigned lane (a LIVE surface) stay navigable, and
           its badge loaded independently above -->
      <LoadingSkeleton v-if="loading && !milestones.length && tab === 'milestones'" />
      <ErrorState
        v-else-if="error && tab === 'milestones'"
        :message="error"
        guidance="The milestones service methods are committed; when the HTTP routes are mounted (the server lane's follow-up) this page lights up without changes."
        @retry="load"
      />
      <template v-else-if="tab === 'milestones'">
        <div class="listbar">
          <p class="listhint">
            {{ milestones.length }} milestone{{ milestones.length === 1 ? '' : 's' }} ·
            verdicts recompute as runs finish, freeze at release
          </p>
          <label class="archived-toggle">
            <input
              v-model="showArchived"
              type="checkbox"
              class="tor-check"
              data-testid="milestones-show-archived"
            >
            show archived
          </label>
        </div>
        <MilestonesTable
          :project="project"
          :milestones="visible"
          @changed="load"
        />
        <p
          v-if="!visible.length"
          class="empty"
        >
          No milestones yet: they appear automatically once a run carries
          a source-rule property (key <code class="tor-mono">milestone</code>),
          or create the first above.
        </p>
      </template>
      <UnassignedRunsLane
        v-else
        :project="project"
        @assigned="refreshUnassignedTotal"
      />
    </div>
  </section>
</template>

<style scoped>
.milestones {
  display: grid;
  grid-template-rows: auto auto minmax(0, 1fr);
  row-gap: var(--tor-space-3);
  height: 100%;
  min-height: 0;
}
.head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: var(--tor-space-3) var(--tor-space-4);
}
.titles {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 72ch;
}
.actions {
  display: flex;
  gap: var(--tor-space-2);
  align-items: center;
  margin-left: auto;
}
.tabs {
  display: flex;
  gap: var(--tor-space-1);
  flex-basis: 100%;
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
  font-weight: 600;
  border-bottom-color: var(--color-intent-primary-bg);
}
.tab:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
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
.create {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2) var(--tor-space-3);
  align-items: flex-end;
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
.create input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.create-hint {
  flex-basis: 100%;
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.body {
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.listbar {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-3);
}
.listhint {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.archived-toggle {
  margin-left: auto;
  display: inline-flex;
  align-items: baseline;
  gap: 6px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  cursor: pointer;
  /* one unit: the box and its words never break apart at compact
   * (the flex row may move the whole label to its own line) */
  white-space: nowrap;
}
.empty {
  margin: 0;
  padding: var(--tor-space-8) 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
</style>
