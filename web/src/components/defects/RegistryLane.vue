<script setup lang="ts">
/**
 * RegistryLane (OWNER RULING 2 / U1): the ONE list pane — the former
 * Defects / Queue / Mutes lanes collapsed into a single registry. The
 * toolbar's two rows follow the report anatomy:
 *
 *   1. the STATUS CHIP row (the run view's rp-statusrow grammar,
 *      verbatim): Total + Open / Closed / Queue / Muted, label + filled
 *      count badge, the ON state = the accent band, multi-select with
 *      Total AS the empty set, a chip that would select nothing
 *      DISABLES (Muted+Closed is empty by the mute-lift law). This
 *      replaced the Defects·Queue·Mutes tabs AND the Open|Closed pill.
 *   2. the controls row: select-all (list mode), title search, the
 *      split-mode sort menu, the List|Table view toggle.
 *
 * The bulk bar adapts to the SELECTED rows' kinds (U1): defect rows
 * keep the §1.3 defect verbs, queue rows keep Confirm/Dismiss, a mixed
 * selection honestly refuses. The lane renders, arms and emits; the
 * shell owns data + actions.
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
import {
  CHIP_LABELS,
  REGISTRY_CHIPS,
  describeChips,
  rowSelectable,
  type RegistryChip,
  type UnifiedRow,
} from '@/components/defects/registryRows'

const props = defineProps<{
  project: string
  rows: UnifiedRow[]
  /** the active chip set (empty = Total) */
  chips: ReadonlySet<RegistryChip>
  /** per-chip badge counts (U3: one source, fed by the shell) */
  chipCounts: Record<RegistryChip, number>
  /** the Total badge's number */
  totalCount: number
  /** the server's honest totals, for the page note */
  pageTotals: {
    open: number
    closed: number
    queue: number
    muted: number
    shownOpen: number
    shownClosed: number
    shownQueue: number
    shownMuted: number
  }
  search: string
  sortKey: RegistrySortKey
  sortDir: 'asc' | 'desc'
  selectedIds: Set<string>
  /** the row whose detail pane is open (any kind) */
  selectedRowId: string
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
  /** a chip toggled (the shell owns the set law) */
  chip: [c: RegistryChip]
  /** Total clicked: clear the set back to the empty selection */
  'chip-clear': []
  'update:search': [v: string]
  /** the visible `?` trigger: the shell owns the sheet's state */
  'toggle-help': []
  sort: [k: RegistrySortKey]
  'toggle-row': [row: UnifiedRow, on: boolean]
  'toggle-all': [on: boolean]
  /** sub-threshold bulk: rides the T1 engine (hold + Undo) */
  'bulk-transition': [to: string]
  /** threshold bulk: the T2 strip confirmed it — send NOW, no undo */
  'bulk-transition-now': [to: string]
  'bulk-category': [category: string]
  /** the registry MERGE verb (add-triage-fingerprint-scope): N selected
   *  defects, one survivor — the shell runs the ATOMIC merge endpoint
   *  per non-survivor (occurrences carried) */
  'bulk-merge': [survivorId: string, sourceIds: string[]]
  /** queue Merge: the medium-tier candidates merge (attach + case link)
   *  into their own candidate defects behind the T2 strip */
  'queue-merge': [ids: string[]]
  'bulk-mute-open': []
  'bulk-mute-done': []
  /** queue bulk (§1.3): T1 under the threshold, the strip at 10+ */
  'queue-bulk': [action: 'confirm' | 'dismiss', ids: string[]]
  clear: []
  open: [row: UnifiedRow]
  'set-cursor': [id: string]
  /** U2: a row's primary verb fired */
  primary: [row: UnifiedRow]
  view: [v: 'list' | 'table']
}>()

const searchModel = computed({
  get: () => props.search,
  set: (v: string) => emit('update:search', v),
})

const searchEl = ref<HTMLInputElement | null>(null)
/** the v-for row component refs (j/k focus targets) */
const rowRefs = useTemplateRef<InstanceType<typeof RegistryRow>[]>('rowRefs')
/** `/` focuses the search box; j/k focus a row's open button (§2.5);
 *  the keymap hooks (overlayOpen/escClose) answer the shell's ONE
 *  dispatcher */
defineExpose({
  focusSearch: () => searchEl.value?.focus(),
  focusRow: (i: number) => rowRefs.value?.[i]?.focusOpen(),
  overlayOpen,
  escClose,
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

// --- the ONE keymap's lane hooks (keymap.ts): the shell's dispatcher
//     asks the lane what it has open before any key acts or Esc walks
//     its ladder past it -------------------------------------------------

/** the overlay guard's lane half: the sort menu, an armed T2 strip,
 *  the category row or the bulk mute surface — while one is open the
 *  shell's keymap yields (only '?' and Esc stay live) */
function overlayOpen(): boolean {
  return (
    sortMenuOpen.value ||
    !!stripTo.value ||
    !!queueBulkStrip.value ||
    !!queueMergeStrip.value ||
    mergeOpen.value ||
    catOpen.value ||
    !!props.bulkMuteCases
  )
}

/** the Esc ladder's lane rung: close this pane's own open things
 *  (every strip and menu at once — they are mutually exclusive by
 *  construction), never the detail under them */
function escClose(): boolean {
  let closed = false
  if (sortMenuOpen.value) {
    sortMenuOpen.value = false
    closed = true
  }
  if (stripTo.value) {
    stripTo.value = ''
    closed = true
  }
  if (queueBulkStrip.value) {
    queueBulkStrip.value = ''
    closed = true
  }
  if (queueMergeStrip.value) {
    queueMergeStrip.value = ''
    closed = true
  }
  if (mergeOpen.value) {
    mergeOpen.value = false
    closed = true
  }
  if (catOpen.value) {
    catOpen.value = false
    closed = true
  }
  if (props.bulkMuteCases) {
    emit('bulk-mute-done')
    closed = true
  }
  return closed
}

// --- the bulk bar (§1.3): kind-aware since U1 ----------------------------

const selectedRows = computed(() => props.rows.filter((r) => props.selectedIds.has(r.id)))
const selectedDefects = computed(() =>
  selectedRows.value.filter((r) => r.kind === 'defect' && r.defect),
)
const selectedSuggestions = computed(() =>
  selectedRows.value.filter((r) => r.kind === 'queue' && r.suggestion),
)
/** a mixed selection has no honest bulk verb — refuse, never guess */
const mixedSelection = computed(
  () => selectedDefects.value.length > 0 && selectedSuggestions.value.length > 0,
)
const isT2 = computed(() => selectedRows.value.length >= BULK_T2_THRESHOLD)
/** the armed T2 strip's verb target ('' = none) */
const stripTo = ref<'' | WireState>('')
const catOpen = ref(false)
const mergeOpen = ref(false)
const mergeSurvivor = ref<string | null>(null)

const busy = computed(() => props.acting === 'bulk')

// --- queue bulk (the retired QueueLane's bar, same tiers) ----------------

const queueSelectedCount = computed(() => selectedSuggestions.value.length)
const queueBulkStrip = ref<'' | 'confirm' | 'dismiss'>('')
const queueIsT2 = computed(() => queueSelectedCount.value >= BULK_T2_THRESHOLD)

function onQueueBulk(action: 'confirm' | 'dismiss') {
  if (!queueSelectedCount.value) return
  if (queueIsT2.value) {
    queueBulkStrip.value = action
    return
  }
  emit('queue-bulk', action, selectedSuggestions.value.map((r) => r.id))
}

function confirmQueueBulkStrip() {
  const action = queueBulkStrip.value
  queueBulkStrip.value = ''
  if (!action || !queueSelectedCount.value) return
  emit('queue-bulk', action, selectedSuggestions.value.map((r) => r.id))
}

const queueBulkCopy = computed(() => {
  const n = queueSelectedCount.value
  const verb = queueBulkStrip.value === 'confirm' ? 'Confirm' : 'Dismiss'
  const tail =
    queueBulkStrip.value === 'confirm'
      ? 'Each creates or attaches a defect and mutes its case.'
      : 'The failures stay unassigned; a later failure of the same shape opens a new suggestion.'
  return `${verb} ${n} suggestion${n === 1 ? '' : 's'}. ${tail}`
})

// --- the defect bulk verbs (unchanged §1.3) -------------------------------

const mergePair = computed(() =>
  selectedDefects.value.filter((d) => ['new', 'known', 'fixed'].includes(d.defect!.state)),
)
const mergeSource = computed(() => mergePair.value.find((d) => d.id !== mergeSurvivor.value) ?? null)
const mergeTarget = computed(() => mergePair.value.find((d) => d.id === mergeSurvivor.value) ?? null)

/** the §1.3 bulk verb: the §1.1 verb vocabulary applied to N rows */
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

/** the N-way merge confirm: every selected defect EXCEPT the picked
 *  survivor merges into it (the shell loops the atomic endpoint). */
function confirmBulkMerge() {
  const tgt = mergeTarget.value
  if (!tgt || mergePair.value.length < 2) return
  mergeOpen.value = false
  const sources = mergePair.value.filter((d) => d.id !== tgt.id).map((d) => d.id)
  emit('bulk-merge', tgt.id, sources)
}

// --- queue Merge (add-triage-fingerprint-scope): the medium-tier
//     candidates only — plain misses and verify rows have nothing to
//     merge into and keep Confirm/Verify -----------------------------------------

const queueMergeable = computed(() =>
  selectedSuggestions.value.filter(
    (r) => r.suggestion!.kind === 'fingerprint' && r.suggestion!.confidence === 'medium' && !!r.suggestion!.defectId,
  ),
)
/** a queue selection can Merge ONLY when every selected row is a
 *  medium-tier candidate (a mixed tier selection refuses honestly:
 *  Confirm covers the rest) */
const queueMergeOnly = computed(
  () => selectedSuggestions.value.length > 1 && queueMergeable.value.length === selectedSuggestions.value.length,
)
const queueMergeStrip = ref('')

function onQueueMerge() {
  if (!queueMergeOnly.value || !queueMergeable.value.length) return
  queueMergeStrip.value = 'merge'
}

function confirmQueueMergeStrip() {
  if (queueMergeStrip.value !== 'merge' || !queueMergeable.value.length) {
    queueMergeStrip.value = ''
    return
  }
  queueMergeStrip.value = ''
  emit('queue-merge', queueMergeable.value.map((r) => r.id))
}

const queueMergeCopy = computed(() => {
  const n = queueMergeable.value.length
  return `Merge ${n} suggestion${n === 1 ? '' : 's'}. Each attaches its occurrence and links its case to its own candidate defect. No fingerprint is rewritten.`
})

/** the §1.3 bulk T2 copy: "<Verb> <n> defects. <aggregate side effects>." */
const stripCopy = computed(() => {
  const n = selectedDefects.value.length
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

// --- honesty: what the loaded page is, per source --------------------------

/** every chip but Total caps its source page (queue 25, mutes 10,
 *  defects 30/60): the note names the first page of the set the chips
 *  select, never "all" */
const pageNote = computed(() => {
  const t = props.pageTotals
  const parts: string[] = []
  const chipOn = (c: RegistryChip) => props.chips.has(c)
  const statesOnly = !chipOn('queue') && !chipOn('muted')
  if (statesOnly || chipOn('open')) {
    if (t.open > t.shownOpen) parts.push(`open: first ${t.shownOpen} of ${t.open}`)
  }
  if (statesOnly || chipOn('closed')) {
    if (t.closed > t.shownClosed) parts.push(`closed: first ${t.shownClosed} of ${t.closed}`)
  }
  if (chipOn('queue') && t.queue > t.shownQueue) parts.push(`queue: first ${t.shownQueue} of ${t.queue}`)
  if (chipOn('muted') && t.muted > t.shownMuted) parts.push(`mutes: first ${t.shownMuted} of ${t.muted}`)
  return parts.join(' · ')
})

/** the empty state names the composition honestly (U1) */
const emptyText = computed(() => {
  const set = describeChips(props.chips)
  if (!props.chips.size)
    return 'Nothing here yet: defects appear when a suggestion is confirmed, mutes when cases are muted.'
  if (props.chips.has('muted') && props.chips.has('closed') && !props.chips.has('queue') && !props.chips.has('open'))
    return 'No rows: a defect-driven mute lifts the moment its defect closes, so a mute can never be closed.'
  return `No ${set} rows match${props.search ? ' the search' : ''}.`
})
</script>

<template>
  <div class="lane">
    <!-- the STATUS CHIP row (U1): the run view's grammar — label + filled
         count badge, the accent band ON, Total IS the empty set -->
    <div
      class="chiprow"
      role="group"
      aria-label="Filter by status"
      data-testid="registry-chips"
    >
      <button
        type="button"
        class="chipbtn"
        :class="{ on: !chips.size }"
        :aria-pressed="!chips.size"
        data-testid="status-total"
        title="Every row: defects, suggestions and mutes in one list"
        @click="emit('chip-clear')"
      >
        Total <b class="chipbadge tor-nums total">{{ totalCount }}</b>
      </button>
      <button
        v-for="c in REGISTRY_CHIPS"
        :key="c"
        type="button"
        class="chipbtn"
        :class="[c, { on: chips.has(c) }]"
        :aria-pressed="chips.has(c)"
        :disabled="!chipCounts[c] && !chips.has(c)"
        :data-testid="`status-${c}`"
        @click="emit('chip', c)"
      >
        {{ CHIP_LABELS[c] }} <b class="chipbadge tor-nums">{{ chipCounts[c] }}</b>
      </button>
    </div>

    <div class="reg-toolbar">
      <!-- list mode has no header row: select-all lives here (the
           table mode thead keeps its own) -->
      <input
        v-if="view === 'list' && rows.length"
        type="checkbox"
        class="checkbox"
        :checked="allShownSelected"
        aria-label="Select all shown rows"
        data-testid="bulk-all"
        @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
      >
      <input
        ref="searchEl"
        v-model="searchModel"
        class="find"
        type="search"
        placeholder="Find defect, suggestion or mute…"
        aria-keyshortcuts="/"
        aria-label="Find by title, message or case"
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
          <TorIcon
            class="caret"
            name="chevron-down"
            :size="11"
          />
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
            <TorIcon
              v-if="sortKey === k"
              class="sortcheck"
              name="check"
              :size="11"
            />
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
      <!-- the cheat sheet's visible trigger (the audit: the sheet had
           none); `?` stays the keyboard path -->
      <button
        class="helpbtn"
        type="button"
        title="Keyboard shortcuts (?)"
        aria-label="Keyboard shortcuts"
        aria-keyshortcuts="?"
        data-testid="registry-help"
        @click="emit('toggle-help')"
      >
        <TorIcon
          name="help"
          :size="13"
        />
      </button>
    </div>

    <!-- the bulk bar (§1.3), kind-aware: defect verbs / queue verbs /
         a mixed selection refuses honestly -->
    <div
      v-if="selectedIds.size"
      class="bulkbar"
      data-testid="bulk-bar"
    >
      <span class="tor-nums">{{ selectedIds.size }} selected</span>
      <template v-if="mixedSelection">
        <span class="mixnote">defects and suggestions mix: bulk verbs need one kind</span>
      </template>
      <template v-else-if="selectedDefects.length">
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
          v-if="mergePair.length >= 2"
          class="btn"
          type="button"
          aria-keyshortcuts="m"
          :disabled="acting === 'bulk' || mergePair.length < 2"
          :title="mergePair.length >= 2 ? `Merge the ${mergePair.length} selected defects` : 'The selected defects must be in an open or fixed state'"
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
      </template>
      <template v-else-if="selectedSuggestions.length">
        <button
          v-if="queueMergeOnly"
          class="btn"
          type="button"
          :disabled="acting === 'bulk'"
          data-testid="queue-bulk-merge"
          title="Every selected suggestion is a merge candidate: attach + case link into its candidate defect"
          @click="onQueueMerge"
        >
          Merge
        </button>
        <button
          class="btn"
          type="button"
          :disabled="acting === 'bulk'"
          data-testid="queue-bulk-confirm"
          @click="onQueueBulk('confirm')"
        >
          Confirm
        </button>
        <button
          class="btn"
          type="button"
          :disabled="acting === 'bulk'"
          data-testid="queue-bulk-dismiss"
          @click="onQueueBulk('dismiss')"
        >
          Dismiss
        </button>
      </template>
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
      v-if="catOpen && selectedIds.size && !mixedSelection && selectedDefects.length"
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
      :verb="`${bulkVerb(stripTo)} ${selectedDefects.length} defects`"
      verb-testid="bulk-t2-confirm"
      primary
      :busy="busy"
      @confirm="confirmBulkStrip"
      @cancel="stripTo = ''"
    />

    <!-- the queue bulk T2 strip (the retired lane's, verbatim) -->
    <ConsequenceStrip
      v-if="queueBulkStrip"
      :label="`Confirm the bulk ${queueBulkStrip}`"
      testid="queue-bulk-strip"
      :copy="queueBulkCopy"
      :verb="`${queueBulkStrip === 'confirm' ? 'Confirm' : 'Dismiss'} ${queueSelectedCount} suggestions`"
      verb-testid="queue-bulk-confirm-verb"
      primary
      @confirm="confirmQueueBulkStrip"
      @cancel="queueBulkStrip = ''"
    />

    <!-- Merge… (two or more): which one survives, then the shell runs
         the atomic merge endpoint per non-survivor -->
    <ConsequenceStrip
      v-if="mergeOpen && mergePair.length >= 2"
      label="Confirm the merge"
      testid="bulk-merge-strip"
      :verb="`Merge ${mergePair.length - 1} into the survivor`"
      verb-testid="bulk-merge-confirm"
      primary
      :busy="busy"
      :verb-disabled="!mergeTarget || !mergeSource"
      @confirm="confirmBulkMerge"
      @cancel="mergeOpen = false"
    >
      <template #consequence>
        <p class="mstrip-copy">
          Pick the survivor. The other {{ mergePair.length - 1 }} defect{{ mergePair.length - 1 === 1 ? '' : 's' }}
          {{ mergePair.length - 1 === 1 ? 'stops' : 'stop' }} matching and its occurrences
          re-attach to the survivor (or re-enter triage when no single
          pattern covers both shapes honestly).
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
            {{ d.defect!.title }} survives
          </label>
        </div>
      </template>
    </ConsequenceStrip>

    <!-- the queue Merge T2 strip (merges are always T2): each row merges
         into its own candidate defect -->
    <ConsequenceStrip
      v-if="queueMergeStrip"
      label="Confirm the bulk merge"
      testid="queue-merge-strip"
      :copy="queueMergeCopy"
      :verb="`Merge ${queueMergeable.length} suggestions`"
      verb-testid="queue-merge-confirm-verb"
      primary
      @confirm="confirmQueueMergeStrip"
      @cancel="queueMergeStrip = ''"
    />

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

    <!-- the self-scrolling rows area: the chip row, toolbar and strips
         stay put, the rows scroll under them (the report's per-pane law) -->
    <div class="lane-scroll">
      <!-- quiet lane empty (ux-overhaul P2): NO second watermark —
           the right pane's overview/empty state is the one illustration -->
      <p
        v-if="!rows.length"
        class="lane-empty"
        data-testid="defect-lane-empty"
      >
        {{ emptyText }}
      </p>
      <ul
        v-else-if="view === 'list'"
        class="reg-list"
        data-testid="registry-list"
      >
        <RegistryRow
          v-for="r in rows"
          :key="r.id"
          ref="rowRefs"
          mode="list"
          :row="r"
          :selected="selectedIds.has(r.id) && rowSelectable(r)"
          :current="r.id === selectedRowId"
          :cursor="r.id === cursorId"
          :acting="acting"
          :timelines="timelines"
          @toggle="(row, on) => emit('toggle-row', row, on)"
          @open="(row) => emit('open', row)"
          @set-cursor="(id) => emit('set-cursor', id)"
          @primary="(row) => emit('primary', row)"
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
                aria-label="Select all shown rows"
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
                Title <TorIcon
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
              Status
            </th>
            <th scope="col">
              <span class="visually-hidden">Row action</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <RegistryRow
            v-for="r in rows"
            :key="r.id"
            ref="rowRefs"
            mode="table"
            :row="r"
            :selected="selectedIds.has(r.id) && rowSelectable(r)"
            :current="r.id === selectedRowId"
            :cursor="r.id === cursorId"
            :acting="acting"
            :timelines="timelines"
            @toggle="(row, on) => emit('toggle-row', row, on)"
            @open="(row) => emit('open', row)"
            @set-cursor="(id) => emit('set-cursor', id)"
            @primary="(row) => emit('primary', row)"
          />
        </tbody>
      </table>
      <p
        v-if="rows.length && pageNote"
        class="lane-note tor-nums"
        data-testid="registry-page-note"
      >
        showing the first page ({{ pageNote }}); refine the search to narrow within them
      </p>
    </div>
  </div>
</template>

<style scoped>
/* the LIST PANE (R2/D1): a self-contained surface — the chip row,
 * toolbar and strips stay put, the rows scroll under them;
 * container-type lets the rows hide their sparklines under 300px (A2).
 * No horizontal scroll exists: nothing may exceed the pane. */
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

/* the STATUS CHIP row (U1): the report's rp-statusrow grammar — label +
 * FILLED count badge, the badge carries the status tone (no dot beside
 * the label), multi-select with the accent band ON per chip */
.chiprow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1);
  margin-bottom: var(--tor-space-2);
  flex-wrap: wrap;
}
.chipbtn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 24px;
  padding: 0 6px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.chipbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.chipbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.chipbtn:disabled {
  opacity: 0.4;
  cursor: default;
}
/* the ON state: the accent band lives ON the chip (the quick-filter
 * vocabulary — "this filter is active") */
.chipbtn.on {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
/* the filled count badge: the tree-row pill vocabulary (stadium, filled
 * status pair, bold numeral — the badge IS the color) */
.chipbadge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 17px;
  padding: 0 5px;
  border-radius: 999px;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  line-height: 1;
}
.chipbadge.total {
  background: var(--color-control-bg);
  color: var(--color-text-primary);
}
.chipbadge.open,
.chipbtn.open .chipbadge {
  background: var(--color-status-failed-bg);
  color: var(--color-status-failed-on-bg);
}
.chipbadge.closed,
.chipbtn.closed .chipbadge {
  background: var(--color-status-skipped-bg);
  color: var(--color-status-skipped-on-bg);
}
.chipbadge.queue,
.chipbtn.queue .chipbadge {
  background: var(--color-status-unknown-bg);
  color: var(--color-status-unknown-on-bg);
}
.chipbadge.muted,
.chipbtn.muted .chipbadge {
  background: var(--color-status-broken-bg);
  color: var(--color-status-broken-on-bg);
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
.seg[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-weight: 500;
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
}
.helpbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.helpbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.helpbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.mixnote {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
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
.visually-hidden {
  position: absolute;
  width: 1px;
  height: 1px
  ;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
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
