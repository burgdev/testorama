<script setup lang="ts">
/**
 * DefectsView — the SHELL (openspec add-defect-view-refactoring §2.3,
 * slice S1): the tab bar (Defects · Queue · Mutes with honest badge
 * counts), the URL<->state sync (useDefectsRoute: the §2.2 query keys
 * and the replace-vs-push law), and the registry|detail split laid out
 * with the shared SplitDivider (the split-separator law: min 240 list /
 * 280 detail, list capped 560). The lanes and the detail pane are the
 * §2.3 components this file was cut into — moves, not rewrites: every
 * fetch, optimistic rollback, toast, class, testid and aria attribute
 * is preserved verbatim in its new home (defects.spec.ts and
 * defectsPattern.spec.ts pass unchanged).
 *
 * The shell keeps what crosses lanes: the load that feeds all three
 * badge counts, the optimistic actions, and the bulk-selection state.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { Defect, ListEnvelope, Mute } from '@/api/types'
import { useToastStore } from '@/stores/toast'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import SplitDivider from '@/components/report/SplitDivider.vue'
import RegistryLane from '@/components/defects/RegistryLane.vue'
import DefectDetail from '@/components/defects/DefectDetail.vue'
import QueueLane from '@/components/defects/QueueLane.vue'
import MutesLane from '@/components/defects/MutesLane.vue'
import { useDefectsRoute } from '@/composables/useDefectsRoute'
import type { RegistrySortKey } from '@/composables/useDefectsRoute'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'

const toast = useToastStore()

const {
  project,
  tab,
  tabFromUrl,
  life: lifecycle,
  q: search,
  sortKey,
  sortDir,
  s: selected,
  defectId: selectedDefectId,
  setTab,
  setLife,
  setQ,
  toggleSort,
  setS,
  openDefect,
} = useDefectsRoute()

const loading = ref(true)
const error = ref<Error | null>(null)
const acting = ref('') // id of the in-flight action (disables its controls)

// badge counts: list envelopes' page.total (the truth), never the capped
// fetched-page length — 'Queue 25 forever' was the fetch cap leaking in.
const queueTotal = ref(0)
const openTotal = ref(0)
const closedTotal = ref(0)
const mutesTotal = ref(0)

const tabs = computed(() => [
  { key: 'defects' as const, label: 'Defects', count: openTotal.value, testid: 'triage-tab-defects' },
  { key: 'queue' as const, label: 'Queue', count: queueTotal.value, testid: 'triage-tab-queue' },
  { key: 'mutes' as const, label: 'Mutes', count: mutesTotal.value, testid: 'triage-tab-mutes' },
])

// --- defects registry (master) ----------------------------------------------------

/** Open shows the open set; Closed fetches the server's closed set
 *  (state=closed — fixed|verified|invalid) with its own page: the badge
 *  reads page.total (server truth), so >60-closed projects show the
 *  honest count over an honestly-paged table. */
const openRows = ref<SignatureDefect[]>([])
const closedRows = ref<SignatureDefect[]>([])
let searchTimer: ReturnType<typeof setTimeout> | null = null

const selectedIds = ref<Set<string>>(new Set())

const sortValue = (d: Defect, k: RegistrySortKey): string | number => {
  switch (k) {
    case 'title':
      return d.title.toLowerCase()
    case 'occurrences':
      return d.occurrences
    case 'cases':
      return d.caseCount ?? 0
    case 'lastFound':
      return d.lastOccurrenceAt ?? d.updatedAt
    case 'updated':
      return d.updatedAt
  }
}

const rows = computed(() => {
  const base = lifecycle.value === 'open' ? openRows.value : closedRows.value
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...base].sort((a, b) => {
    const va = sortValue(a, sortKey.value)
    const vb = sortValue(b, sortKey.value)
    if (va < vb) return -1 * dir
    if (va > vb) return 1 * dir
    return a.id < b.id ? -1 : 1
  })
})

const allShownSelected = computed(
  () => rows.value.length > 0 && rows.value.every((d) => selectedIds.value.has(d.id)),
)

function toggleRow(d: Defect, on: boolean) {
  const next = new Set(selectedIds.value)
  if (on) next.add(d.id)
  else next.delete(d.id)
  selectedIds.value = next
}

function toggleAll(on: boolean) {
  selectedIds.value = on ? new Set(rows.value.map((d) => d.id)) : new Set()
}

// --- the lanes' shared data --------------------------------------------------------

const queue = ref<SignatureSuggestion[]>([])
const mutes = ref<Mute[]>([])

async function load() {
  loading.value = true
  error.value = null
  try {
    const [q, open, closed, m] = await Promise.all([
      api<ListEnvelope<SignatureSuggestion>>(`/api/v1/projects/${project.value}/triage/queue`, {
        params: { limit: 25 },
      }).catch((): ListEnvelope<SignatureSuggestion> => ({ data: [] })),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 30, state: 'open', ...(search.value ? { q: search.value } : {}) },
      }).catch((): ListEnvelope<SignatureDefect> => ({ data: [] })),
      api<ListEnvelope<SignatureDefect>>(`/api/v1/projects/${project.value}/defects`, {
        params: { limit: 60, state: 'closed', ...(search.value ? { q: search.value } : {}) },
      }).catch((): ListEnvelope<SignatureDefect> => ({ data: [] })),
      api<ListEnvelope<Mute>>(`/api/v1/projects/${project.value}/mutes`, {
        params: { limit: 10 },
      }).catch((): ListEnvelope<Mute> => ({ data: [] })),
    ])
    queue.value = q.data
    queueTotal.value = q.page?.total ?? q.data.length
    openRows.value = open.data
    openTotal.value = open.page?.total ?? open.data.length
    closedRows.value = closed.data
    closedTotal.value = closed.page?.total ?? closed.data.length
    mutes.value = m.data
    mutesTotal.value = m.page?.total ?? m.data.length
    // DEFAULT TO THE WORK (ux-overhaul P2): a bare landing with zero open
    // defects but a non-empty triage queue opens on Queue — the tab with
    // the decision waiting, never an empty registry plus a buried badge
    if (!tabFromUrl && tab.value === 'defects' && openTotal.value === 0 && queueTotal.value > 0) {
      setTab('queue')
    }
    if (selected.value && !queue.value.some((s) => s.id === selected.value)) {
      selected.value = queue.value[0]?.id ?? ''
    }
    // selection survives reloads only for rows still shown
    const shown = new Set([...openRows.value, ...closedRows.value].map((d) => d.id))
    selectedIds.value = new Set([...selectedIds.value].filter((id) => shown.has(id)))
    if (selectedDefectId.value && !shown.has(selectedDefectId.value)) selectedDefectId.value = ''
  } catch (err) {
    error.value = err as Error
  } finally {
    loading.value = false
  }
}

watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => void load(), 300)
})
watch(queue, (q) => {
  if (!q.some((s) => s.id === selected.value)) selected.value = q[0]?.id ?? ''
})

async function transition(d: Defect, to: string) {
  if (to === d.state) return
  acting.value = d.id
  const prev = d.state
  d.state = to // optimistic
  try {
    await api(`/api/v1/projects/${project.value}/defects/${d.id}/transition`, {
      method: 'POST',
      body: { to },
    })
    toast.success(`Defect → ${to}${to === 'fixed' || to === 'invalid' ? ' (defect-driven mutes lifted)' : ''}`)
    void load() // the open/closed sets re-shuffle
  } catch (err) {
    d.state = prev // rollback
    toast.error(`Transition failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

/** bulk transitions ride the bulk endpoint (cap 500; per-id failures
 *  counted server-side) — optimistic deselect, then an honest reload. */
async function bulkTransition(to: string) {
  const ids = [...selectedIds.value]
  if (!ids.length) return
  acting.value = 'bulk'
  try {
    const res = await api<{ data: { applied: number; failed: number } }>(
      `/api/v1/projects/${project.value}/defects/bulk`,
      { method: 'POST', body: { ids, action: 'transition', to } },
    )
    const { applied, failed } = res.data
    if (applied) toast.success(`${applied} defect${applied === 1 ? '' : 's'} → ${to}`)
    if (failed) toast.error(`${failed} transition${failed === 1 ? '' : 's'} failed (state machine rejected)`)
    selectedIds.value = new Set()
    void load()
  } catch (err) {
    toast.error(`Bulk action failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// --- queue actions (optimistic, with rollback) --------------------------------------

async function confirmSuggestion(s: SignatureSuggestion) {
  acting.value = s.id
  const prev = queue.value
  queue.value = prev.filter((x) => x.id !== s.id) // optimistic
  const merging = s.kind === 'fingerprint' && s.confidence === 'medium' && !!s.defectId
  try {
    await api(`/api/v1/projects/${project.value}/triage/queue/${s.id}/confirm`, {
      method: 'POST',
      body: merging ? { note: 'merged from the triage queue: attach + case link' } : {},
    })
    if (s.kind === 'verify') {
      toast.success('Defect verified: the human decision is recorded')
    } else if (merging) {
      toast.success(
        `Merged into defect ${s.defectId!.slice(0, 10)}: occurrence attached, case linked (fingerprint untouched)`,
      )
    } else {
      toast.success(`Confirmed: defect created & linked (${s.sampleMessage ? s.sampleMessage.slice(0, 40) : s.id.slice(0, 10)}…)`,
      )
    }
    void load() // defects registry grew
  } catch (err) {
    queue.value = prev // rollback
    toast.error(`${merging ? 'Merge' : 'Confirm'} failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

async function dismissSuggestion(s: SignatureSuggestion) {
  acting.value = s.id
  const prev = queue.value
  queue.value = prev.filter((x) => x.id !== s.id) // optimistic
  queueTotal.value = Math.max(0, queueTotal.value - 1) // badge follows
  try {
    await api(`/api/v1/projects/${project.value}/triage/queue/${s.id}/dismiss`, {
      method: 'POST',
      body: {},
    })
    toast.info('Suggestion dismissed')
  } catch (err) {
    queue.value = prev // rollback
    queueTotal.value += 1 // badge rollback
    toast.error(`Dismiss failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// --- mutes --------------------------------------------------------------------------

async function liftMute(m: Mute) {
  acting.value = m.id
  const prev = mutes.value
  mutes.value = prev.filter((x) => x.id !== m.id) // optimistic
  try {
    await api(`/api/v1/projects/${project.value}/mutes/${m.id}`, { method: 'DELETE' })
    toast.success(`Mute lifted${m.caseName ? `: ${m.caseName}` : ''}`)
  } catch (err) {
    mutes.value = prev // rollback
    toast.error(`Unmute failed: ${(err as Error).message}`)
  } finally {
    acting.value = ''
  }
}

// --- the registry|detail resizable split (the split-separator law) -------------------
//
// The shared SplitDivider carries interaction + style (report-ux-
// refinements item 1); this shell keeps the RATIO model + persistence,
// the same width law as the report and compare splits: min 240px on
// the list, 280px on the detail, and a 560px cap on the list.

const DEFAULT_SPLIT = 0.55
const SPLIT_KEY = 'tor.defects-split'
const LIST_MIN_PX = 240
const LIST_MAX_PX = 560
const RIGHT_MIN_PX = 280
const splitEl = ref<HTMLElement | null>(null)
/** the split body's live width (aria + bounds honest on resize) */
const splitWidth = ref(0)

function loadSplit(): number {
  try {
    const v = Number(localStorage.getItem(SPLIT_KEY))
    return Number.isFinite(v) && v > 0.15 && v < 0.85 ? v : DEFAULT_SPLIT
  } catch {
    return DEFAULT_SPLIT
  }
}

const split = ref(loadSplit())

function splitBounds(): { min: number; max: number } {
  const w = Math.max(1, splitWidth.value || splitEl.value?.clientWidth || 1200)
  const min = Math.min(0.5, LIST_MIN_PX / w)
  const max = Math.max(min, Math.min(0.85, LIST_MAX_PX / w, 1 - RIGHT_MIN_PX / w))
  return { min, max }
}

function clampSplit(v: number): number {
  const { min, max } = splitBounds()
  return Math.max(min, Math.min(max, v))
}

function setSplit(v: number, persist = true) {
  split.value = clampSplit(v)
  if (persist) {
    try {
      localStorage.setItem(SPLIT_KEY, String(split.value))
    } catch {
      /* unreadable storage: the session split still works */
    }
  }
}

/** SplitDivider events → the ratio model. Drag positions persist on
 *  RELEASE (dragend), never per move — the report split's law. */
function onSplitResize(clientX: number) {
  if (!splitEl.value) return
  const r = splitEl.value.getBoundingClientRect()
  setSplit((clientX - r.left) / Math.max(1, r.width), false)
}
function onSplitKeyStep(delta: 1 | -1) {
  setSplit(split.value + delta * 0.02)
}
function onSplitBound(which: 'min' | 'max') {
  setSplit(which === 'min' ? splitBounds().min : splitBounds().max)
}
function onSplitDragEnd() {
  try {
    localStorage.setItem(SPLIT_KEY, String(split.value))
  } catch {
    /* no storage — the session split still works */
  }
}

const splitPct = computed(() => Math.round(split.value * 100))
const ariaSplitMin = computed(() => Math.round(splitBounds().min * 100))
const ariaSplitMax = computed(() => Math.round(splitBounds().max * 100))
/** the registry's grid track: a PERCENT of the body width so the divider
 *  sits exactly under the pointer (fr shares would redistribute) */
const registryCol = computed(() => `minmax(${LIST_MIN_PX}px, ${(split.value * 100).toFixed(2)}%)`)

function onBodyResize() {
  splitWidth.value = splitEl.value?.clientWidth ?? 0
  split.value = clampSplit(split.value)
}

onMounted(() => {
  void load()
  splitWidth.value = splitEl.value?.clientWidth ?? 0
  window.addEventListener('resize', onBodyResize)
})
onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
  window.removeEventListener('resize', onBodyResize)
})
</script>

<template>
  <section class="defects">
    <header class="head">
      <div>
        <h1 class="title">
          Defects
        </h1>
        <p class="subtitle">
          Confirm failure-signature suggestions, move defects through their states, lift mutes:
          every action applies immediately.
        </p>
      </div>
    </header>

    <!-- count-badged tab bar: one surface, three lanes -->
    <div
      class="tabs"
      role="tablist"
      aria-label="Defects sections"
    >
      <button
        v-for="t in tabs"
        :key="t.key"
        class="tab"
        type="button"
        role="tab"
        :aria-selected="tab === t.key"
        :data-testid="t.testid"
        @click="setTab(t.key)"
      >
        {{ t.label }}
        <span
          class="tab-count tor-nums"
          :class="{ zero: !t.count }"
        >{{ t.count }}</span>
      </button>
    </div>

    <LoadingSkeleton v-if="loading" />
    <ErrorState
      v-else-if="error"
      :message="error.message"
      @retry="load"
    />
    <template v-else>
      <!-- DEFECTS: sortable registry + bulk-select, master-detail in the
           resizable split -->
      <div
        v-if="tab === 'defects'"
        ref="splitEl"
        class="master-detail"
        data-testid="defect-list"
      >
        <RegistryLane
          :rows="rows"
          :lifecycle="lifecycle"
          :open-total="openTotal"
          :closed-total="closedTotal"
          :search="search"
          :sort-key="sortKey"
          :sort-dir="sortDir"
          :selected-ids="selectedIds"
          :selected-defect-id="selectedDefectId"
          :acting="acting"
          :all-shown-selected="allShownSelected"
          @life="setLife"
          @update:search="setQ"
          @sort="toggleSort"
          @toggle-row="toggleRow"
          @toggle-all="toggleAll"
          @bulk="bulkTransition"
          @clear="selectedIds = new Set()"
          @open="openDefect"
          @transition="transition"
        />

        <SplitDivider
          class="reg-split"
          label="Resize the defect registry"
          :min="ariaSplitMin"
          :max="ariaSplitMax"
          :now="splitPct"
          testid="defects-split"
          @resize="onSplitResize"
          @key="onSplitKeyStep"
          @bound="onSplitBound"
          @dragend="onSplitDragEnd"
          @reset="setSplit(DEFAULT_SPLIT)"
        />

        <DefectDetail
          :project="project"
          :defect-id="selectedDefectId"
          :rows="rows"
          @changed="() => void load()"
        />
      </div>

      <!-- QUEUE + MUTES: their own lanes (§2.3 components) -->
      <QueueLane
        v-else-if="tab === 'queue'"
        :project="project"
        :queue="queue"
        :selected="selected"
        :acting="acting"
        @select="setS"
        @confirm="confirmSuggestion"
        @dismiss="dismissSuggestion"
        @open-defect="openDefect"
      />
      <MutesLane
        v-else
        :mutes="mutes"
        :acting="acting"
        @lift="liftMute"
      />
    </template>
  </section>
</template>

<style scoped>
.defects {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 70ch;
}

/* tabs: count-badged, full-width surface */
.tabs {
  display: flex;
  gap: var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: var(--tor-control-h);
  padding: 0 var(--tor-space-3);
  border: 0;
  border-bottom: 2px solid transparent;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tab:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.tab[aria-selected='true'] {
  color: var(--color-nav-item-text-active);
  border-bottom-color: var(--color-nav-item-text-active);
  font-weight: 500;
}
.tab-count {
  padding: 0 7px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.tab-count.zero {
  background: var(--color-control-bg-hover);
  color: var(--color-text-muted);
}

/* the registry|detail split: the registry as a share of the body width,
 * the shared SplitDivider's track between, the detail pane floored */
.master-detail {
  display: grid;
  grid-template-columns: v-bind(registryCol) var(--tor-split-track) minmax(280px, 1fr);
  align-items: start;
}
/* narrow screens keep the monolith's stacked fallback: one column, the
 * separator hidden (nothing to resize between stacked panes) */
@media (max-width: 1080px) {
  .master-detail {
    grid-template-columns: 1fr;
  }
  .reg-split {
    display: none;
  }
}
</style>
