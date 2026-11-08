<script setup lang="ts">
/**
 * RegistryLane (openspec add-defect-view-refactoring §2.3 + §1.3
 * "Bulk", slices S2 + R2/D1): the Defects tab's list pane — the toolbar
 * (lifecycle switch, title search, the split-mode sort menu, the
 * List|Table view toggle), the designed bulk bar (Acknowledge, Mark
 * fixed, Verify, Invalidate, Category…, Merge… with exactly two, Mute
 * cases…), and the registry in EITHER anatomy:
 *
 *   list  the split pane's two-line rows (A2) — the columns are gone,
 *         so sorting lives in the toolbar's sort menu; the sparkline
 *         rides each row from the batched timeline feed
 *   table the full-width sortable table (A1, behind the "Table view"
 *         toggle): every column, Category and Age included
 *
 * The pane carries container-type: inline-size — rows hide their
 * sparklines under a 300px pane (A2), and NOTHING scrolls sideways
 * (the old overflow-x rescue is deleted; the row cannot exceed the
 * pane by construction). The shell owns data + actions; the lane
 * renders, arms and emits.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue'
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
import type { DefectTimelines } from '@/components/defects/overview/defectOverview'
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
  /** 'list' = split pane rows; 'table' = the full-width table (A1) */
  view: 'list' | 'table'
  /** the batched timeline feed (S0) — the rows' sparkline source */
  timelines: DefectTimelines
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
  view: [v: 'list' | 'table']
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

// --- the sort menu (A2): the columns go away in split mode, so the
//     toolbar owns the choice; the report's link-style menu vocabulary --

const SORT_LABELS: Record<RegistrySortKey, string> = {
  title: 'Title',
  category: 'Category',
  occurrences: 'Occurrences',
  cases: 'Cases',
  age: 'Age',
  lastFound: 'Last seen',
  updated: 'Updated',
}
/** the designed menu items (A2); Title/Category stay table-header-only
 *  but must still label the button honestly if set from the table */
const SORT_MENU: readonly RegistrySortKey[] = ['lastFound', 'occurrences', 'cases', 'age', 'updated']

const sortMenuOpen = ref(false)
const sortBtnEl = ref<HTMLButtonElement | null>(null)
/** the v-for menu item refs (the roving focus targets) */
const sortItemEls = useTemplateRef<HTMLButtonElement[]>('sortItemEls')

function onDocClick(e: MouseEvent) {
  if (!(e.target as HTMLElement)?.closest?.('.sortwrap')) sortMenuOpen.value = false
}

function focusSortBtn() {
  sortBtnEl.value?.focus()
}

/** opening the menu moves focus in (the checked item when set); the
 *  ARIA menu pattern: arrows rove, Escape closes AND returns focus to
 *  the button, Tab-away closes (focusout leaves the sortwrap) */
function toggleSortMenu() {
  sortMenuOpen.value = !sortMenuOpen.value
  if (sortMenuOpen.value)
    void nextTick(() => {
      const items = sortItemEls.value ?? []
      const checked = items.findIndex((b) => b?.getAttribute('aria-checked') === 'true')
      ;(items[checked >= 0 ? checked : 0] ?? sortBtnEl.value)?.focus()
    })
}

function onMenuKey(e: KeyboardEvent) {
  if (!sortMenuOpen.value) return
  const items = sortItemEls.value ?? []
  const i = items.findIndex((b) => b === document.activeElement)
  if (e.key === 'Escape') {
    sortMenuOpen.value = false
    focusSortBtn()
    e.preventDefault()
    e.stopPropagation() // this Escape closes the menu, not the detail
  } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    e.stopPropagation() // the report's pane arrows stay free
    if (!items.length) return
    const step = e.key === 'ArrowDown' ? 1 : -1
    const next = i < 0 ? 0 : (i + step + items.length) % items.length
    items[next]?.focus()
  }
}

/** focus leaving the whole sortwrap (Tab past the last item) closes —
 *  a menu left open with focus elsewhere is a lie */
function onSortFocusOut(e: FocusEvent) {
  if (!sortMenuOpen.value) return
  const to = e.relatedTarget as HTMLElement | null
  if (!to || !to.closest?.('.sortwrap')) sortMenuOpen.value = false
}
onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))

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

/** the fetched page vs the server's total (both anatomies say it):
 *  the FIRST PAGE by name — never "all" (the overview no longer
 *  claims the table lists everything; this note is the honest one) */
const pageNote = computed(() => {
  const total = props.lifecycle === 'open' ? props.openTotal : props.closedTotal
  return total > props.rows.length ? `showing the first page: ${props.rows.length} of ${total}` : ''
})
</script>

<template>
  <div class="lane">
    <div class="reg-toolbar">
      <!-- list mode has no header row: select-all lives here (the
           table mode thead keeps its own) -->
      <input
        v-if="view === 'list' && rows.length"
        type="checkbox"
        class="checkbox"
        :checked="allShownSelected"
        aria-label="Select all shown defects"
        data-testid="bulk-all"
        @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
      >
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
      <span class="tb-spacer" />
      <!-- the split-mode sort menu (A2): columns are gone, the toolbar
           owns the choice; same key re-clicked flips the direction -->
      <span
        v-if="view === 'list'"
        class="sortwrap"
        @keydown="onMenuKey"
        @focusout="onSortFocusOut"
      >
        <button
          ref="sortBtnEl"
          type="button"
          class="sortbtn"
          :aria-expanded="sortMenuOpen"
          aria-haspopup="menu"
          :aria-label="`Sort by ${SORT_LABELS[sortKey]}`"
          :title="`Sort by ${SORT_LABELS[sortKey]}`"
          data-testid="registry-sort"
          @click="toggleSortMenu()"
        >
          <TorIcon
            :name="sortDir === 'asc' ? 'sort-up' : 'sort-down'"
            :size="11"
          />
          <span class="sort-text"><span class="sort-dim">Sort</span> {{ SORT_LABELS[sortKey] }}</span>
          <span
            class="caret"
            aria-hidden="true"
          >▾</span>
        </button>
        <div
          v-if="sortMenuOpen"
          class="sortpop"
          role="menu"
          aria-label="Sort the registry"
        >
          <button
            v-for="k in SORT_MENU"
            :key="k"
            ref="sortItemEls"
            type="button"
            class="sortitem"
            role="menuitemradio"
            :aria-checked="sortKey === k"
            :data-testid="`registry-sort-${k}`"
            @click="emit('sort', k); sortMenuOpen = false; focusSortBtn()"
          >
            <span>{{ SORT_LABELS[k] }}</span>
            <span
              v-if="sortKey === k"
              class="sortcheck"
              aria-hidden="true"
            >✓</span>
          </button>
        </div>
      </span>
      <!-- the anatomy toggle (the owner's ruling made the overview the
           default; the full-width table stays one click away) -->
      <div
        class="segmented"
        role="group"
        aria-label="Registry view"
      >
        <button
          class="seg"
          type="button"
          :aria-pressed="view === 'list'"
          data-testid="view-list"
          title="Two-line rows beside the detail or overview"
          @click="emit('view', 'list')"
        >
          List
        </button>
        <button
          class="seg"
          type="button"
          :aria-pressed="view === 'table'"
          data-testid="view-table"
          title="The full-width sortable table"
          @click="emit('view', 'table')"
        >
          Table
        </button>
      </div>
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

    <!-- the self-scrolling rows area: the toolbar and strips stay put,
         the rows scroll under them (the report's per-pane law) -->
    <div class="lane-scroll">
      <!-- quiet lane empty (ux-overhaul P2): NO second watermark —
           the right pane's overview/empty state is the one illustration -->
      <p
        v-if="!rows.length"
        class="lane-empty"
        data-testid="defect-lane-empty"
      >
        {{ lifecycle === 'open' ? 'No open defects: confirmed suggestions create defects here.' : 'No closed defects: fixed, verified, or invalid defects collect here.' }}
      </p>
      <ul
        v-else-if="view === 'list'"
        class="reg-list"
        data-testid="registry-list"
      >
        <RegistryRow
          v-for="d in rows"
          :key="d.id"
          ref="rowRefs"
          mode="list"
          :d="d"
          :selected="selectedIds.has(d.id)"
          :current="d.id === selectedDefectId"
          :cursor="d.id === cursorId"
          :acting="acting"
          :timelines="timelines"
          @toggle="(dd, on) => emit('toggle-row', dd, on)"
          @open="(id) => emit('open', id)"
          @set-cursor="(id) => emit('set-cursor', id)"
        />
      </ul>
      <table
        v-else
        class="reg"
        data-testid="registry-table"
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
              :aria-sort="sortAria('category')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'category')"
              >
                Category <TorIcon
                  :name="sortKey === 'category' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                  :size="11"
                />
              </button>
            </th>
            <th
              scope="col"
              :aria-sort="sortAria('age')"
            >
              <button
                class="th-sort"
                type="button"
                @click="emit('sort', 'age')"
              >
                Age <TorIcon
                  :name="sortKey === 'age' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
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
            mode="table"
            :d="d"
            :selected="selectedIds.has(d.id)"
            :current="d.id === selectedDefectId"
            :cursor="d.id === cursorId"
            :acting="acting"
            :timelines="timelines"
            @toggle="(dd, on) => emit('toggle-row', dd, on)"
            @open="(id) => emit('open', id)"
            @set-cursor="(id) => emit('set-cursor', id)"
          />
        </tbody>
      </table>
      <p
        v-if="rows.length && pageNote"
        class="lane-note tor-nums"
        data-testid="registry-page-note"
      >
        {{ pageNote }}; refine the search to narrow within them
      </p>
    </div>
  </div>
</template>

<style scoped>
/* the LIST PANE (R2/D1): a self-contained surface — header rows stay
 * put, the rows scroll under them; container-type lets the rows hide
 * their sparklines under 300px (A2). No horizontal scroll exists:
 * nothing may exceed the pane, by construction. */
.lane {
  flex: 1;
  min-height: 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4) 0;
  box-shadow: var(--tor-shadow-sm);
  container-type: inline-size;
  overflow: hidden;
}
.reg-toolbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin-bottom: var(--tor-space-3);
  flex-wrap: wrap;
}
.reg-toolbar .checkbox {
  flex: none;
  accent-color: var(--color-intent-primary-bg);
}
.tb-spacer {
  flex: 1;
}
.segmented {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-control-bg);
}
.seg {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.seg + .seg {
  border-left: 1px solid var(--color-border-default);
}
.seg[aria-selected='true'],
.seg[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-weight: 500;
}
.seg-n {
  font-size: var(--tor-text-xs);
  opacity: 0.85;
}
.find {
  flex: 1 1 160px;
  min-width: 120px;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.find:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}

/* the sort menu: the report's link-style dropdown vocabulary */
.sortwrap {
  position: relative;
  display: inline-flex;
}
.sortbtn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.sortbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.sort-dim {
  color: var(--color-text-muted);
}
.caret {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.sortpop {
  position: absolute;
  top: calc(100% + 4px);
  right: 0;
  z-index: 20;
  min-width: 168px;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.sortitem {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  width: 100%;
  padding: 5px 10px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  cursor: pointer;
}
.sortitem:hover {
  background: var(--color-control-bg-hover);
}
.sortitem[aria-checked='true'] {
  color: var(--color-intent-primary-text);
  font-weight: 500;
}
.sortcheck {
  color: var(--color-intent-primary-text);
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
/* the rows area: the pane's own scroll (the page never scrolls) */
.lane-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
  margin: 0 calc(-1 * var(--tor-space-4));
  padding: 0 var(--tor-space-4) var(--tor-space-3);
}
/* QUIET LANE EMPTY (ux-overhaul P2): a muted inline note — the ONE
 * watermark per view lives in the right pane */
.lane-empty {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.lane-note {
  margin: var(--tor-space-2) 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.reg-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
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
