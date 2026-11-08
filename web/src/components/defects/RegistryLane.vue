<script setup lang="ts">
/**
 * RegistryLane (openspec add-defect-view-refactoring §2.3 + §1.3
 * "Bulk", slice S2): the Defects tab's master pane — the toolbar
 * (lifecycle switch, title search), the designed bulk bar (Acknowledge,
 * Mark fixed, Verify, Invalidate, Category…, Merge… with exactly two,
 * Mute cases…), and the sortable registry table. Bulk verbs T1 under
 * the threshold, T2 (this lane's ConsequenceStrip) at 10 or more rows.
 * The shell owns the data and the actions; the lane renders, arms and
 * emits.
 */
import { computed, ref, useTemplateRef } from 'vue'
import TorIcon from '@/components/TorIcon.vue'
import RegistryRow from '@/components/defects/RegistryRow.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import MuteDefectCases, { type MuteCaseRow } from '@/components/defects/MuteDefectCases.vue'
import {
  BULK_T2_THRESHOLD,
  DEFECT_CATEGORIES,
  bulkSideEffects,
  verbFor,
  type WireState,
} from '@/components/defects/workflow'
import type { RegistrySortKey } from '@/composables/useDefectsRoute'
import type { SignatureDefect } from '@/components/defects/signature'

const props = defineProps<{
  project: string
  rows: SignatureDefect[]
  lifecycle: 'open' | 'closed'
  openTotal: number
  closedTotal: number
  search: string
  sortKey: RegistrySortKey
  sortDir: 'asc' | 'desc'
  selectedIds: Set<string>
  selectedDefectId: string
  /** the j/k cursor row id */
  cursorId: string
  /** id of the in-flight action (disables its controls) */
  acting: string
  allShownSelected: boolean
  /** the union of linked cases for the bulk Mute… (null = closed) */
  bulkMuteCases: MuteCaseRow[] | null
  bulkMuteLoading: boolean
}>()

const emit = defineEmits<{
  life: [v: 'open' | 'closed']
  'update:search': [v: string]
  sort: [k: RegistrySortKey]
  'toggle-row': [d: SignatureDefect, on: boolean]
  'toggle-all': [on: boolean]
  /** sub-threshold bulk: rides the T1 engine (hold + Undo) */
  'bulk-transition': [to: string]
  /** threshold bulk: the T2 strip confirmed it — send NOW, no undo */
  'bulk-transition-now': [to: string]
  'bulk-category': [category: string]
  'bulk-merge': [source: SignatureDefect, target: SignatureDefect]
  'bulk-mute-open': []
  'bulk-mute-done': []
  clear: []
  open: [id: string]
  'set-cursor': [id: string]
}>()

const searchModel = computed({
  get: () => props.search,
  set: (v: string) => emit('update:search', v),
})

const searchEl = ref<HTMLInputElement | null>(null)
/** the v-for row component refs (j/k focus targets) */
const rowRefs = useTemplateRef<InstanceType<typeof RegistryRow>[]>('rowRefs')
/** `/` focuses the search box; j/k focus a row's open button (§2.5) */
defineExpose({
  focusSearch: () => searchEl.value?.focus(),
  focusRow: (i: number) => rowRefs.value?.[i]?.focusOpen(),
})

function sortAria(k: RegistrySortKey): 'ascending' | 'descending' | undefined {
  return props.sortKey === k ? (props.sortDir === 'desc' ? 'descending' : 'ascending') : undefined
}

// --- the bulk bar: T1 below the threshold, the T2 strip at/above it -------

const selectedRows = computed(() => props.rows.filter((d) => props.selectedIds.has(d.id)))
const isT2 = computed(() => selectedRows.value.length >= BULK_T2_THRESHOLD)
/** the armed T2 strip's verb target ('' = none) */
const stripTo = ref<'' | WireState>('')
const catOpen = ref(false)
const mergeOpen = ref(false)
const mergeSurvivor = ref<string | null>(null)

const busy = computed(() => props.acting === 'bulk')

const mergePair = computed(() =>
  selectedRows.value.filter((d) => ['new', 'known', 'fixed'].includes(d.state)),
)
const mergeSource = computed(() => mergePair.value.find((d) => d.id !== mergeSurvivor.value) ?? null)
const mergeTarget = computed(() => mergePair.value.find((d) => d.id === mergeSurvivor.value) ?? null)

/** the bulk verb: the §1.1 verb vocabulary applied to N rows */
function bulkVerb(to: string): string {
  return verbFor('new', to)
}

function onBulk(to: string) {
  if (isT2.value) {
    stripTo.value = to as WireState
    return
  }
  emit('bulk-transition', to)
}

function confirmBulkMerge() {
  const src = mergeSource.value
  const tgt = mergeTarget.value
  if (!src || !tgt) return
  mergeOpen.value = false
  emit('bulk-merge', src, tgt)
}

/** the §1.3 bulk T2 copy: "<Verb> <n> defects. <aggregate side effects>." */
const stripCopy = computed(() => {
  const n = selectedRows.value.length
  const to = stripTo.value
  if (!to) return ''
  const verb = bulkVerb(to)
  return `${verb} ${n} defect${n === 1 ? '' : 's'}. ${bulkSideEffects(to)}`
})

function confirmBulkStrip() {
  const to = stripTo.value
  stripTo.value = ''
  emit('bulk-transition-now', to)
}
</script>

<template>
  <div class="master">
    <div class="reg-toolbar">
      <div
        class="segmented"
        role="tablist"
        aria-label="Defect lifecycle"
      >
        <button
          v-for="lk in ['open', 'closed'] as const"
          :key="lk"
          class="seg"
          type="button"
          role="tab"
          :aria-selected="lifecycle === lk"
          :data-testid="`lifecycle-${lk}`"
          @click="emit('life', lk)"
        >
          {{ lk === 'open' ? 'Open' : 'Closed' }}
          <span class="seg-n tor-nums">{{ lk === 'open' ? openTotal : closedTotal }}</span>
        </button>
      </div>
      <input
        ref="searchEl"
        v-model="searchModel"
        class="find"
        type="search"
        placeholder="Find defect…"
        aria-keyshortcuts="/"
        aria-label="Find defect by title"
        data-testid="defect-search"
      >
    </div>

    <div
      v-if="selectedIds.size"
      class="bulkbar"
      data-testid="bulk-bar"
    >
      <span class="tor-nums">{{ selectedIds.size }} selected</span>
      <button
        class="btn"
        type="button"
        aria-keyshortcuts="a"
        :disabled="acting === 'bulk'"
        data-testid="bulk-known"
        @click="onBulk('known')"
      >
        Acknowledge
      </button>
      <button
        class="btn"
        type="button"
        aria-keyshortcuts="f"
        :disabled="acting === 'bulk'"
        data-testid="bulk-fixed"
        @click="onBulk('fixed')"
      >
        Mark fixed
      </button>
      <button
        class="btn"
        type="button"
        aria-keyshortcuts="v"
        :disabled="acting === 'bulk'"
        data-testid="bulk-verified"
        @click="onBulk('verified')"
      >
        Verify
      </button>
      <button
        class="btn"
        type="button"
        aria-keyshortcuts="i"
        :disabled="acting === 'bulk'"
        data-testid="bulk-invalid"
        @click="onBulk('invalid')"
      >
        Invalidate
      </button>
      <button
        class="btn"
        type="button"
        data-testid="bulk-category"
        :disabled="acting === 'bulk'"
        @click="catOpen = !catOpen"
      >
        Category…
      </button>
      <button
        v-if="selectedIds.size === 2"
        class="btn"
        type="button"
        aria-keyshortcuts="m"
        :disabled="acting === 'bulk' || mergePair.length !== 2"
        :title="mergePair.length === 2 ? 'Merge the two selected defects' : 'Both selected defects must be in an open or fixed state'"
        data-testid="bulk-merge"
        @click="mergeOpen = true"
      >
        Merge…
      </button>
      <button
        class="btn"
        type="button"
        :disabled="acting === 'bulk' || bulkMuteLoading"
        data-testid="bulk-mute"
        @click="emit('bulk-mute-open')"
      >
        Mute cases…
      </button>
      <button
        class="btn ghost"
        type="button"
        @click="emit('clear')"
      >
        Clear
      </button>
    </div>

    <!-- Category… (T0): immediate bulk reassignment, a row of four -->
    <div
      v-if="catOpen && selectedIds.size"
      class="catrow"
      data-testid="bulk-category-row"
    >
      <span>Set category</span>
      <button
        v-for="c in DEFECT_CATEGORIES"
        :key="c"
        class="btn ghost"
        type="button"
        :data-testid="`bulk-cat-${c}`"
        @click="catOpen = false; emit('bulk-category', c)"
      >
        {{ c }}
      </button>
      <button
        class="btn ghost"
        type="button"
        @click="catOpen = false"
      >
        Cancel
      </button>
    </div>

    <!-- the ≥10 T2 strip: aggregate consequences stated before the verb -->
    <ConsequenceStrip
      v-if="stripTo"
      :label="`Confirm the bulk ${bulkVerb(stripTo).toLowerCase()}`"
      testid="bulk-t2-strip"
      :copy="stripCopy"
      :verb="`${bulkVerb(stripTo)} ${selectedRows.length} defects`"
      verb-testid="bulk-t2-confirm"
      primary
      :busy="busy"
      @confirm="confirmBulkStrip"
      @cancel="stripTo = ''"
    />

    <!-- Merge… (exactly two): which one survives, then the shared
         composition runs in the shell -->
    <ConsequenceStrip
      v-if="mergeOpen && mergePair.length === 2"
      label="Confirm the merge"
      testid="bulk-merge-strip"
      verb="Merge"
      verb-testid="bulk-merge-confirm"
      primary
      :busy="busy"
      :verb-disabled="!mergeTarget || !mergeSource"
      @confirm="confirmBulkMerge"
      @cancel="mergeOpen = false"
    >
      <template #consequence>
        <p class="mstrip-copy">
          Pick the survivor. The other defect stops matching and its
          occurrences re-attach to the survivor.
        </p>
        <div class="mstrip-pick">
          <label
            v-for="d in mergePair"
            :key="d.id"
          >
            <input
              v-model="mergeSurvivor"
              type="radio"
              name="bulk-merge-survivor"
              :value="d.id"
              :data-testid="`bulk-survivor-${d.id}`"
            >
            {{ d.title }} survives
          </label>
        </div>
      </template>
    </ConsequenceStrip>

    <!-- the bulk Mute cases… strip: the union of linked cases -->
    <p
      v-if="bulkMuteLoading"
      class="lane-empty"
    >
      loading linked cases…
    </p>
    <MuteDefectCases
      v-if="bulkMuteCases"
      :project="project"
      defect-title="the selected defects"
      :cases="bulkMuteCases"
      @done="emit('bulk-mute-done')"
      @close="emit('bulk-mute-done')"
    />

    <!-- quiet lane empty (ux-overhaul P2): NO second watermark —
         the detail pane's empty state is the one illustration */ -->
    <p
      v-if="!rows.length"
      class="lane-empty"
      data-testid="defect-lane-empty"
    >
      {{ lifecycle === 'open' ? 'No open defects: confirmed suggestions create defects here.' : 'No closed defects: fixed, verified, or invalid defects collect here.' }}
    </p>
    <table
      v-else
      class="reg"
    >
      <thead>
        <tr>
          <th scope="col">
            <input
              type="checkbox"
              class="checkbox"
              :checked="allShownSelected"
              aria-label="Select all shown defects"
              data-testid="bulk-all"
              @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
            >
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('title')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'title')"
            >
              Defect <TorIcon
                :name="sortKey === 'title' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('occurrences')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'occurrences')"
            >
              Count <TorIcon
                :name="sortKey === 'occurrences' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('cases')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'cases')"
            >
              Cases <TorIcon
                :name="sortKey === 'cases' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('lastFound')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'lastFound')"
            >
              Last found <TorIcon
                :name="sortKey === 'lastFound' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('updated')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'updated')"
            >
              Updated <TorIcon
                :name="sortKey === 'updated' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th scope="col">
            State
          </th>
        </tr>
      </thead>
      <tbody>
        <RegistryRow
          v-for="d in rows"
          :key="d.id"
          ref="rowRefs"
          :d="d"
          :selected="selectedIds.has(d.id)"
          :current="d.id === selectedDefectId"
          :cursor="d.id === cursorId"
          :acting="acting"
          @toggle="(dd, on) => emit('toggle-row', dd, on)"
          @open="(id) => emit('open', id)"
          @set-cursor="(id) => emit('set-cursor', id)"
        />
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.master {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
  box-shadow: var(--tor-shadow-sm);
}
/* the registry's nowrap columns (title + counts + state select) exceed a
 * narrow pane — the pane scrolls horizontally instead of clipping the
 * state column off-screen (vision review catch) */
.master {
  overflow-x: auto;
}
.reg-toolbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  margin-bottom: var(--tor-space-3);
  flex-wrap: wrap;
}
.segmented {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.seg {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border: 0;
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.seg + .seg {
  border-left: 1px solid var(--color-border-default);
}
.seg[aria-selected='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-weight: 500;
}
.seg-n {
  font-size: var(--tor-text-xs);
  opacity: 0.85;
}
.find {
  flex: 1;
  min-width: 160px;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.bulkbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin-bottom: var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  font-size: var(--tor-text-sm);
  color: var(--color-intent-primary-text);
  flex-wrap: wrap;
}
.bulkbar .btn {
  background: var(--color-bg-overlay);
  color: var(--color-text-primary);
}
.catrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin-bottom: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  flex-wrap: wrap;
}
.catrow > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
/* the bulk merge strip's extras */
.mstrip-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.mstrip-pick {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.mstrip-pick label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
/* QUIET LANE EMPTY (ux-overhaul P2): a muted inline note — the ONE
 * watermark per view lives in the detail pane's empty state */
.lane-empty {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.reg {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
.reg th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
.th-sort {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-transform: inherit;
  letter-spacing: inherit;
  cursor: pointer;
  padding: 0;
}
.th-sort:hover {
  color: var(--color-text-primary);
}
.reg tbody tr:last-child td {
  border-bottom: 0;
}
.btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:disabled {
  opacity: 0.5;
  cursor: default;
}
.btn.ghost {
  background: none;
}
</style>
