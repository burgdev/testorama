<script setup lang="ts">
/**
 * TorFilterPicker (fix-filter-unification design §6): the two-pane
 * field picker — left pane the namespace nav, right pane the selected
 * group's fields. Typing turns it into ONE sectioned result list
 * across all groups (type-ahead that never makes you pick a group
 * first). Enter on a field swaps the right pane to the VALUE step
 * (TorFilterValueStep); the commit lands through `apply`.
 *
 * The Saved group renders named filters (bookmark glyph rows); the
 * caller supplies the list (scope + favorite flags ride the wire).
 * Prefix scoping: typing "label." or "env." (a group prefix ending in
 * a dot) selects that group and the rest filters inside it; Backspace
 * over the dot clears the scope. env. is a picker shortcut only — it
 * is never written into RSQL.
 *
 * THE CARD OWNS THE WIDTH (openspec simplify-filter-field, R1): the picker
 * fills the card it stands in and never reads the viewport; the key and the
 * name both shrink with an ellipsis. THE FOOT (R7): a host that asks for it
 * gets the text verb "Filter syntax" under the field list, the walk's last
 * stop; the value step has its own foot.
 *
 * THE FOUR COMBOBOX LAWS (openspec fix-pickers-combobox-laws, design 3).
 * THE SEARCH NAMES ITS CURSOR: the search carries `aria-activedescendant`
 * naming the cursor's row exactly while the cursor rests on a row and none
 * while it rests nowhere (the Saved pane; a search that matches nothing);
 * the cursor's row is the listbox's one `aria-selected` option (the picker
 * adds a condition and keeps no pick of its own). THE CURSOR BELONGS TO A
 * ROW, never to a position: on every change of the listed rows under one
 * group view the cursor rests on its row while that row is listed, at its
 * new place, and on the FIRST listed row once its row has left; with no
 * rows it rests nowhere and its row is remembered, so the search cleared
 * returns it (the run switcher's law, openspec
 * fix-switcher-cursor-after-filter); a group switch hands it the group's
 * first row. THE VALUE STEP LANDS FOCUS on its Back button whenever the
 * picker opens it (Enter on the search, a click on a row). THE PICKER
 * SPEAKS through the polite `#tor-live`: "No matching field.", "<group
 * label>, <n> fields" and "Values for <field name>."
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import type { SavedFilter } from '@/api/types'
import type { PickerField, PickerGroup } from '@/lib/filterContexts'
import { scopeIcon } from '@/lib/filterContexts'
import type { Chip, Op } from '@/lib/rsql'
import TorIcon from '@/components/ui/TorIcon.vue'
import { announce } from '@/components/ui/layers'
import TorFilterValueStep from './TorFilterValueStep.vue'

const props = defineProps<{
  groups: PickerGroup[]
  savedFilters: SavedFilter[]
  /** value suggestions for the value step (testrun keys ask the
   *  suggest API; closed vocabs answer locally — the caller decides) */
  valuesFor: (key: string) => Promise<{ value: string; count?: number }[]>
  /** closed vocabulary for a key (null = suggest/free-form) */
  closedVocab: (key: string) => string[] | null
  /** scalar comparators allowed for a key */
  scalarAllowed: (key: string) => boolean
  /** the foot's "Filter syntax" verb (not inside the expand dialog, whose
   *  footer has Help) */
  help?: boolean
}>()

const emit = defineEmits<{
  apply: [chip: Chip]
  applySaved: [f: SavedFilter]
  help: []
}>()

// ── search + nav state ───────────────────────────────────────────────

const search = ref('')
const searchEl = ref<HTMLInputElement | null>(null)
const navKey = ref<string>('')
/** typed group scope: "label." / "env." … (picker shortcut, never RSQL) */
const scopePrefix = ref('')

/** group-prefix shortcuts that select a group (design §6) */
const GROUP_PREFIXES: Record<string, string> = {
  'label.': 'label',
  'env.': 'env',
  'build.': 'build',
  'executor.': 'executor',
  'milestone.': 'milestone',
  'run.': 'run',
  'testrun.': 'testrun',
}

watch(search, (q) => {
  const m = /^([a-z]+)\.(.*)$/.exec(q.toLowerCase())
  if (m && GROUP_PREFIXES[m[1] + '.'] && groupsByKey.value[GROUP_PREFIXES[m[1] + '.']]) {
    scopePrefix.value = m[1] + '.'
    navKey.value = GROUP_PREFIXES[m[1] + '.']
  } else if (scopePrefix.value) {
    // keep the scope while the text still starts with it
    if (!q.toLowerCase().startsWith(scopePrefix.value)) scopePrefix.value = ''
  }
})

const groupsByKey = computed<Record<string, PickerGroup>>(() =>
  Object.fromEntries(props.groups.map((g) => [g.key, g])),
)

/** the ranked match of one field against the query */
function matchRank(f: PickerField, q: string): number {
  const key = f.key.toLowerCase()
  const name = f.name.toLowerCase()
  if (key.startsWith(q)) return 0
  if (name.startsWith(q)) return 1
  if (key.includes(q)) return 2
  if (name.includes(q)) return 3
  return -1
}

interface Row {
  group: PickerGroup
  field: PickerField
  id: string
}

/** searching = one sectioned cross-group list; scoped search filters
 *  inside the scoped group; at rest = the selected group's fields */
const sections = computed<{ group: PickerGroup; rows: Row[] }[]>(() => {
  const q = search.value.trim().toLowerCase().replace(scopePrefix.value, '')
  const searching = Boolean(search.value.trim())
  const build = (g: PickerGroup): { group: PickerGroup; rows: Row[] } => ({
    group: g,
    rows: g.fields.map((f) => ({ group: g, field: f, id: `${g.key}:${f.key}` })),
  })
  // the Saved pane renders no row: the search reads collapsed there and Enter and the
  // arrows act on nothing (on the tip Enter opened an invisible row's value step and
  // dropped focus to the body)
  if (!searching && navKey.value === 'saved') return []
  if (!searching) {
    const g = groupsByKey.value[navKey.value] ?? props.groups[0]
    return g ? [build(g)] : []
  }
  const pool = scopePrefix.value && groupsByKey.value[navKey.value]
    ? [groupsByKey.value[navKey.value]]
    : props.groups
  return pool
    .map(build)
    .map((s) => ({
      ...s,
      rows: s.rows
        .map((r) => ({ r, rank: matchRank(r.field, q) }))
        .filter((x) => x.rank >= 0)
        .sort((a, b) => a.rank - b.rank)
        .map((x) => x.r),
    }))
    .filter((s) => s.rows.length)
})

/** the flat, keyboard-walkable field rows across sections */
const flatRows = computed<Row[]>(() => sections.value.flatMap((s) => s.rows))

/** THE CURSOR BELONGS TO A ROW, never to a position (openspec
 *  fix-pickers-combobox-laws, design 3.2; the run switcher's law, openspec
 *  fix-switcher-cursor-after-filter): its state is the row under it (the
 *  `group:field` id). Its index is DERIVED below, for the option's
 *  `aria-selected`, the search's descendant and the scroll; the keys and
 *  the pointer's hover write this row, never an index. While the list is
 *  empty the cursor rests nowhere and its row is REMEMBERED, so the search
 *  cleared returns the cursor to it. (On the tip the state was an index
 *  that a clamp kept across a search: a cursor that rested on "known
 *  fails" stayed on the THIRD row while three searches narrowed the list
 *  under it, and Enter opened another row's step: measured, design 1.) */
const cursorRow = ref<string | null>(null)
/** the cursor's DERIVED index into `flatRows`: -1 while it rests nowhere */
const activeIdx = computed(() => flatRows.value.findIndex((r) => r.id === cursorRow.value))
/** THE SEARCH NAMES ITS CURSOR (design 3.1): the cursor's option id exactly
 *  while the cursor rests on a row, absent with none. THE SECOND HALF IS
 *  NOT OPTIONAL: a reference left on with no row reds axe's
 *  `aria-valid-attr-value` CRITICAL (measured in all four cells). The row
 *  ids stay by index (`tfp-row-N`, the landed law and the standing cell in
 *  torFilter.spec.ts): a refilter can keep this VALUE while the row beneath
 *  it changes (design 6 (g), one case named for the UI review's ear). */
const activeId = computed(() => (activeIdx.value >= 0 ? `tfp-row-${activeIdx.value}` : undefined))

/** ONE SETTLE on every change of the listed rows under one group view (a
 *  search typed or cleared, a letter at a time; a scope prefix typed or
 *  removed): the cursor rests on its row while that row is listed, at its
 *  new place (the index is derived: nothing to keep), and on the FIRST
 *  listed row once its row has left; with no rows it rests nowhere and its
 *  row is remembered. The candidates refused (design 3.2): every change to
 *  the first row (a walk undone by the next filter), the clamp's last row
 *  (a position still). */
/** THE CURSOR's ROW IS SEEN WHEREVER THE CURSOR SETTLES (openspec design-system, the requirement ADDED by
 *  fix-house-picker-models-2): the scroll hangs on the settle's watcher (the listed rows' change) and the arrows' move,
 *  NEVER on a watcher over the cursor's state (the hover writes it and must not scroll); it runs AFTER the rows
 *  render (a tick past the flush: jsdom and the lazy answer alike), `block: 'nearest'` so nothing jumps, both page
 *  axes left alone.
 *  Measured on the tip (design 4): at 390 a cleared search left the cursor's row 74 px above the list's edge. */
watch(flatRows, (listed) => {
  if (listed.length && !listed.some((r) => r.id === cursorRow.value)) cursorRow.value = listed[0]!.id
  if (listed.length) void nextTick(scrollCursorIntoView)
})

/** the cursor's row scrolled into view on the settle (the arrows keep their own call) */
function scrollCursorIntoView(): void {
  if (activeIdx.value < 0) return
  const el = document.getElementById(`tfp-row-${activeIdx.value}`)
  if (el && typeof el.scrollIntoView === 'function') el.scrollIntoView({ block: 'nearest' })
}

/** THE EMPTY SEARCH'S WORD (design 3.4): "No matching field." when a search
 *  COMES to match nothing (the arrival alone: the letters typed on inside
 *  the empty state repeat nothing). The archived change's deferred word, as
 *  ResultDefectLinks.vue speaks "No matching defect.": the note is seen, the
 *  region makes it heard. */
const noMatch = computed(() => search.value.trim() !== '' && flatRows.value.length === 0)
watch(noMatch, (on) => {
  if (on) announce('No matching field.')
})

/** per-group match counts while searching (nav dims zero-match groups) */
const groupCounts = computed<Record<string, number>>(() => {
  if (!search.value.trim()) {
    return Object.fromEntries(props.groups.map((g) => [g.key, g.fields.length]))
  }
  const q = search.value.trim().toLowerCase().replace(scopePrefix.value, '')
  const counts: Record<string, number> = {}
  for (const g of props.groups) counts[g.key] = g.fields.filter((f) => matchRank(f, q) >= 0).length
  return counts
})

/** the nav list: the context's groups, Saved first when present */
const navItems = computed<{ key: string; label: string; count: number }[]>(() => {
  const items: { key: string; label: string; count: number }[] = []
  if (props.savedFilters.length) items.push({ key: 'saved', label: 'Saved', count: props.savedFilters.length })
  for (const g of props.groups) items.push({ key: g.key, label: g.label, count: groupCounts.value[g.key] ?? 0 })
  return items
})

watch(
  () => props.groups,
  () => {
    if (!navKey.value || (!groupsByKey.value[navKey.value] && navKey.value !== 'saved')) {
      navKey.value = navItems.value[0]?.key ?? ''
    }
  },
  { immediate: true },
)

function selectNav(key: string) {
  navKey.value = key
  search.value = ''
  scopePrefix.value = ''
  // THE HAND: a group switch hands the cursor the group's first row (the archived scenario's "the
  // cursor on the first row" stands). The settle alone would KEEP a listed row: under a search that
  // listed more than one group's rows the cursor would stay on its row, in the group it never left
  cursorRow.value = flatRows.value[0]?.id ?? null
}

/** THE GROUP'S WORD (design 3.4): "<group label>, <n> fields" (singular "field" at one) when the
 *  KEYBOARD switches group (PageDown, PageUp). The hand puts the cursor on the new group's first
 *  row, whose id is `tfp-row-0` before and after, so the descendant's VALUE does not change
 *  (design 6 (g)): the word makes the switch heard. The count is the group's own, read after the
 *  switch (the switch clears a typed search). The Saved pane lists filters, not fields: its word
 *  names what it lists. A nav row's CLICK is no keyboard switch and speaks nothing. */
function speakGroupSwitch(key: string): void {
  if (key === 'saved') {
    const n = props.savedFilters.length
    announce(`Saved, ${n} saved filter${n === 1 ? '' : 's'}`)
    return
  }
  const g = groupsByKey.value[key]
  if (!g) return
  const n = g.fields.length
  announce(`${g.label}, ${n} field${n === 1 ? '' : 's'}`)
}

// ── the value step ───────────────────────────────────────────────────

const stepField = ref<PickerField | null>(null)
const work = ref<{ op: Op; values: string[]; noValue: boolean }>({ op: '==', values: [], noValue: false })
const stepValues = ref<{ value: string; count?: number }[]>([])
const stepLoading = ref(false)
let vseq = 0

/** the value step, asked to land (design 3.3): the step exposes its landing, and only the host that
 *  asks gets it (the condition popover's host in TorFilter.vue asks not) */
const stepRef = ref<InstanceType<typeof TorFilterValueStep> | null>(null)

async function openField(f: PickerField) {
  stepField.value = f
  work.value = { op: '==', values: [], noValue: false }
  stepValues.value = []
  // THE VALUE STEP LANDS FOCUS (design 3.3): the search is `v-if="!stepField"`, so Enter unmounts the
  // element that held focus, and the step mounts nothing that takes it (on the tip focus fell to the
  // body in every cell: measured, design 1). The picker asks the step to land on its Back button (the
  // first control, the way up) on the tick after it mounts, whatever the values' loading does.
  void nextTick(() => stepRef.value?.land())
  // THE WORD on the step's entry (design 3.4): the dialog's name does not change on the swap, and the
  // Back button's name carries the key, not the field's name
  announce(`Values for ${f.name}.`)
  const vocab = props.closedVocab(f.key)
  if (vocab) {
    stepValues.value = vocab.map((value) => ({ value }))
    stepLoading.value = false
    return
  }
  const mySeq = ++vseq
  stepLoading.value = true
  try {
    const items = await props.valuesFor(f.key)
    if (vseq === mySeq) stepValues.value = items
  } catch {
    if (vseq === mySeq) stepValues.value = []
  } finally {
    if (vseq === mySeq) stepLoading.value = false
  }
}

function backToFields() {
  stepField.value = null
  void nextTick(() => searchEl.value?.focus())
}

/** commit the value step: one chip through `apply` */
function commitStep() {
  const w = work.value
  const f = stepField.value
  if (!f) return
  let chip: Chip | null = null
  if (w.noValue) chip = { key: f.key, op: '==', value: '' }
  else if (w.values.length === 1) chip = { key: f.key, op: w.op, value: w.values[0]! }
  else if (w.values.length > 1) chip = { key: f.key, op: w.op === '=out=' ? '=out=' : '=in=', value: w.values.join(',') }
  if (chip) emit('apply', chip)
  stepField.value = null
}

function toggleStepValue(v: string, on: boolean) {
  const w = work.value
  w.values = on ? [...w.values, v] : w.values.filter((x) => x !== v)
  if (w.values.length > 1 && w.op !== '=out=') w.op = '=in='
}

function addFreeValue(v: string) {
  if (!work.value.values.includes(v)) toggleStepValue(v, true)
}

// ── keyboard (§6): ↑/↓ walk rows, Ctrl+↑/↓ switch group, Enter picks ──

function onSearchKeydown(e: KeyboardEvent) {
  // ESCAPE IS THE ENGINE's ALONE (openspec fix-house-picker-models-2, design 3; the popover contract: "never a local
  // Escape handler"): the local branch that stood here closed this picker, dead under a REAL key (the stack's capture-phase
  // listener closes the layer first) and LIVE under an IME's (a real composition's Escape carries `isComposing`, which the
  // stack's own guard leaves to the IME: measured, the picker closed on it), so it is struck; a real Escape closes the
  // picker on its trigger through the stack, one key.
  // The component's `close` emit went with the branch (nothing else fired it): a real Escape
  // closes the card through the engine on a page surface (its `update:open` already calls the
  // host's close), and the dialog's layer, or its dirty ask, inline.
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const listed = flatRows.value
    if (!listed.length) return
    const dir = e.key === 'ArrowDown' ? 1 : -1
    const at = activeIdx.value
    // the keys write the ROW, never the index (design 4, hazard 10); from nowhere, the first row.
    // THE HOUSE's ONE SHAPE is the WAI-ARIA combobox's: ArrowUp from nowhere takes the LAST
    // listed row, ArrowDown the first (the run switcher's line, the milestone picker's model).
    // This picker MEETS it at every nowhere its settle reaches: nowhere comes in the Saved
    // pane and under a search matching nothing, where NO row is listed and both arrows are
    // quiet (measured, openspec fix-house-picker-models-2 design 2: an edit whose difference
    // no reachable state shows has no red oracle) and the line stands.
    const row = at < 0 ? listed[0]! : listed[(at + dir + listed.length) % listed.length]!
    cursorRow.value = row.id
    void nextTick(() => document.getElementById(`tfp-row-${activeIdx.value}`)?.scrollIntoView({ block: 'nearest' }))
    return
  }
  if ((e.ctrlKey || e.metaKey) && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) return
  if (e.key === 'PageDown' || e.key === 'PageUp' || ((e.ctrlKey || e.metaKey) && (e.key === 'ArrowDown' || e.key === 'ArrowUp'))) {
    e.preventDefault()
    const items = navItems.value.filter((n) => n.count > 0 || !search.value.trim())
    const cur = items.findIndex((n) => n.key === navKey.value)
    const dir = e.key === 'PageDown' || e.key === 'ArrowDown' ? 1 : -1
    const next = items[(cur + dir + items.length) % items.length]
    if (next) {
      selectNav(next.key)
      speakGroupSwitch(next.key)
    }
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    const row = flatRows.value[activeIdx.value]
    if (row) openField(row.field)
  }
}

onMounted(() => {
  navKey.value = navItems.value[0]?.key ?? ''
  void nextTick(() => searchEl.value?.focus())
})
</script>

<template>
  <div
    class="tfp"
    :class="{ 'has-foot': help }"
    data-testid="filter-picker"
  >
    <!-- THE SEARCH NAMES ITS CURSOR: `aria-activedescendant` is `activeId`, the cursor's option id
         exactly while the cursor rests on a row and absent with none (a reference left dangling
         reds axe's aria-valid-attr-value, critical, measured: the comment at `activeId` says why) -->
    <input
      v-if="!stepField"
      ref="searchEl"
      v-model="search"
      class="tfp-search tor-ring-inset"
      type="text"
      role="combobox"
      :aria-expanded="flatRows.length > 0"
      aria-controls="tfp-list"
      :aria-activedescendant="activeId"
      aria-autocomplete="list"
      :placeholder="scopePrefix ? `Searching ${scopePrefix}…` : 'Search all fields…'"
      spellcheck="false"
      data-testid="filter-picker-search"
      @keydown="onSearchKeydown"
    >
    <div
      v-if="!stepField"
      class="tfp-body"
    >
      <!-- nav: Saved + the context's groups -->
      <nav
        class="tfp-nav"
        aria-label="Field groups"
      >
        <button
          v-for="n in navItems"
          :key="n.key"
          class="tfp-navrow"
          type="button"
          :class="{ active: navKey === n.key, dim: search.trim() && n.count === 0 && navKey !== n.key }"
          :aria-current="navKey === n.key"
          :aria-controls="flatRows.length ? 'tfp-list' : undefined"
          :data-testid="`filter-picker-nav-${n.key}`"
          @click="selectNav(n.key)"
        >
          <span class="tfp-navlabel">{{ n.label }}</span>
          <span class="tfp-navcount tor-nums">{{ n.count }}</span>
        </button>
      </nav>

      <!-- right pane: the saved rows, or the field list -->
      <div
        v-if="navKey === 'saved' && !search.trim()"
        class="tfp-list saved"
        data-testid="filter-picker-saved"
      >
        <button
          v-for="f in savedFilters"
          :key="f.id"
          class="tfp-row tor-ring-inset"
          type="button"
          :data-template="f.name"
          :title="f.filter"
          @click="emit('applySaved', f)"
        >
          <TorIcon
            name="bookmark"
            :size="12"
            class="tfp-mark"
          />
          <span class="tfp-name">{{ f.name }}</span>
          <TorIcon
            v-if="scopeIcon(f.scope)"
            :name="scopeIcon(f.scope)"
            :size="12"
            class="tfp-mark"
          />
          <span class="tfp-savedfilter tor-mono">{{ f.filter }}</span>
        </button>
        <p
          v-if="!savedFilters.length"
          class="tfp-note"
        >
          No saved filters for this context yet.
        </p>
      </div>
      <!-- THE LISTBOX IS NO TAB STOP EITHER (the UI review's UI-F1): with every option at
           `tabindex="-1"` the list, a scroll container with no keyboard-focusable child, became a
           sequential focus stop in Chromium wherever it overflows (keyboard-focusable scrollers):
           in the expand dialog's in-flow panel the seventh Tab rested on the list itself, where
           the arrows move no cursor and Enter is quiet, and no engine K3 closes there. The
           attribute keeps the scroller out of the Tab order on every mount. -->
      <ul
        v-else
        id="tfp-list"
        class="tfp-list"
        tabindex="-1"
        :role="flatRows.length ? 'listbox' : undefined"
        aria-label="Fields"
      >
        <!-- A LISTBOX EXISTS WHILE IT OWNS AN OPTION (openspec
             fix-filter-picker-empty-listbox): an empty search leaves a plain
             list whose note sits in a BARE item (a presentational one reds
             the engine's `list` rule). The search reads `aria-expanded`
             exactly while the listbox exists and keeps `aria-controls` (the
             run switcher's pair: the engine passes a closed combobox's
             reference); a nav row's `aria-controls` is worn exactly then.
             ONE LISTBOX WHOSE OPTIONS ARE THE ROW BUTTONS (openspec
             fix-group-by-picker-body-inset, design 3: the grouping
             picker's two laws, fix-group-by-picker-a11y): the `button`
             carries `role="option"`, its row id (the keyboard walk's
             scroll-into-view) and `aria-selected`; an option holds NO
             focusable child; the `li` round it and a section head
             take `role="presentation"` (the no-match note's item is bare):
             a list item takes
             no role of its own (a `group` or `option` on an `li` reds
             axe's aria-required-children, aria-allowed-role and
             nested-interactive). The role brings the coarse-pointer
             floor: an option paints 44 tall under a coarse pointer, 32
             on a fine one. THE OPTIONS ARE NO TAB STOPS (openspec
             fix-house-picker-models-2, item 1; the milestone picker's
             landed model carried, archived
             fix-milestone-picker-keyboard-model): measured before it, 11
             of the panel's 17 tabbables were option buttons, where the
             arrows and the letters were dead. Each option keeps its
             button, its role, its id, its `aria-selected`, its inset ring
             and its click, and takes `tabindex="-1"`: the arrows and the
             pointer are the road to every row, the search the panel's
             first tabbable control, and the nav's rows (the saved rows
             where the Saved pane shows) its other stops. -->
        <template
          v-for="s in sections"
          :key="s.group.key"
        >
          <li
            class="tfp-sec"
            role="presentation"
          >
            <p class="tfp-sechead">
              {{ s.group.label }}
            </p>
          </li>
          <li
            v-for="row in s.rows"
            :key="row.id"
            role="presentation"
          >
            <button
              :id="`tfp-row-${flatRows.indexOf(row)}`"
              role="option"
              :tabindex="-1"
              :aria-selected="row.id === cursorRow"
              class="tfp-row tor-ring-inset"
              type="button"
              :class="{ active: row.id === cursorRow }"
              :data-testid="`filter-picker-field-${row.field.key}`"
              @click="openField(row.field)"
              @mousemove="cursorRow = row.id"
            >
              <span class="tfp-key tor-mono">
                <span
                  v-if="row.field.prefix"
                  class="tfp-prefix"
                >{{ row.field.prefix }}</span>{{ row.field.key.slice((row.field.prefix ?? '').length) }}
              </span>
              <span class="tfp-name">{{ row.field.name }}</span>
              <span
                v-if="row.field.draft"
                class="tfp-tag"
              >draft</span>
              <span class="tfp-type">{{ row.field.kind }}</span>
            </button>
          </li>
        </template>
        <li v-if="!flatRows.length">
          <p class="tfp-note">
            No matching field.
          </p>
        </li>
      </ul>
    </div>
    <!-- the value step replaces the right pane (Enter on a field); `openField` asks it to land -->
    <TorFilterValueStep
      v-else
      ref="stepRef"
      :field-key="stepField.key"
      :values="stepValues"
      :loading="stepLoading"
      :scalar="scalarAllowed(stepField.key)"
      :op="work.op"
      :selected="work.values"
      :no-value="work.noValue"
      :freeform="!closedVocab(stepField.key)"
      @set-op="(o) => (work.op = o)"
      @toggle="toggleStepValue"
      @no-value="(on) => { work.noValue = on; if (on) work.values = [] }"
      @add-free="addFreeValue"
      @back="backToFields"
    />
    <div
      v-if="stepField"
      class="tfp-commit"
    >
      <button
        class="tfp-commit-btn tor-hit"
        type="button"
        data-testid="filter-value-commit"
        :disabled="!work.noValue && !work.values.length"
        @click="commitStep"
      >
        Add filter
      </button>
    </div>
    <div
      v-if="help && !stepField"
      class="tfp-foot"
    >
      <button
        class="tfp-help tor-verb"
        type="button"
        data-testid="filter-picker-help"
        @click="emit('help')"
      >
        Filter syntax
      </button>
    </div>
  </div>
</template>

<style scoped>
.tfp {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  width: var(--tor-filter-picker-w);
  max-width: 100%;
  /* the panes' cap; the foot takes its height out of it, so a full card is
   * no taller than without a foot */
  --tfp-foot-h: 28px;
  --tfp-pane-max-h: var(--tor-filter-picker-max-h);
}
.tfp.has-foot {
  --tfp-pane-max-h: calc(var(--tor-filter-picker-max-h) - var(--tfp-foot-h) - 1px - var(--tor-space-2));
}
.tfp-search {
  height: var(--tor-control-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.tfp-body {
  display: flex;
  gap: var(--tor-space-2);
  min-height: 0;
}
/* nav pane: 152px, 32px rows, counts right-aligned tabular */
.tfp-nav {
  flex: none;
  width: var(--tor-filter-picker-nav-w);
  display: flex;
  flex-direction: column;
  gap: 1px;
  overflow-y: auto;
  max-height: var(--tfp-pane-max-h);
}
/* on a phone the group pane is as wide as its content, capped by its token:
 * the field list takes the rest */
@media (max-width: 640px) {
  .tfp-nav {
    width: auto;
    max-width: var(--tor-filter-picker-nav-w);
  }
}
.tfp-navrow {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-1);
  height: var(--tor-filter-picker-row-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-2) 0 var(--tor-space-3);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.tfp-navrow:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tfp-navrow.active {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.tfp-navrow.dim {
  color: var(--color-text-muted);
}
/* THE MUTED-ON-FILL LAW (L21: on a fill, text steps to secondary) and
 * L22 (quieter text picks a lower token, never opacity < 1): the dimmed
 * row's count read the faded muted tier (opacity 0.6: about 3.3:1 at rest
 * in dark, 2.5:1 in light); it reads the muted tier whole now, as its
 * label does, and the secondary tier under the pointer through the
 * not-active rule below (openspec fix-group-by-picker-body-inset, design 3) */
.tfp-navcount {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.tfp-navrow.active .tfp-navcount {
  color: var(--color-nav-item-text-active);
}
.tfp-navrow:not(.active):hover .tfp-navcount {
  color: var(--color-text-secondary);
}
.tfp-navrow.dim:hover {
  color: var(--color-text-secondary);
}
/* the list: 32px rows, sticky section heads */
.tfp-list {
  list-style: none;
  margin: 0;
  padding: 0;
  flex: 1;
  min-width: 0;
  max-height: var(--tfp-pane-max-h);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.tfp-list.saved {
  padding: var(--tor-space-1);
}
.tfp-sec {
  position: sticky;
  top: 0;
  z-index: 1;
  background: var(--color-bg-overlay);
}
.tfp-sechead {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-1);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.tfp-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  min-width: 0;
  height: var(--tor-filter-picker-row-h);
  /* the sticky section head's height kept above the row on every scroll road (the UI review's
   * UI-F3): scrollIntoView({ block: 'nearest' }) aligned a row above the box flush with the
   * scroller's top edge, under the head; the margin rests it below */
  scroll-margin-top: var(--tor-filter-picker-sec-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-2);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.tfp-row:hover,
.tfp-row.active {
  background: var(--color-control-bg-hover);
}
.tfp-key {
  flex: 0 1 auto;
  min-width: 0;
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tfp-prefix {
  color: var(--color-text-muted);
}
.tfp-name {
  flex: 1;
  min-width: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tfp-row:hover .tfp-name,
.tfp-row.active .tfp-name {
  color: var(--color-text-primary);
}
/* THE MUTED-ON-FILL LAW (L21), the field rows' quiet text (the note, the
 * key's dotted prefix, the draft tag) and the saved rows' filter text read
 * SECONDARY on the row's fills: the hover wash and the keyboard's active
 * row. The mark's glyph keeps muted (the 3:1 non-text law); the key
 * inherits (openspec fix-group-by-picker-body-inset, design 3) */
.tfp-row:hover .tfp-type,
.tfp-row:hover .tfp-tag,
.tfp-row:hover .tfp-prefix,
.tfp-row.active .tfp-type,
.tfp-row.active .tfp-tag,
.tfp-row.active .tfp-prefix,
.tfp-list.saved .tfp-row:hover .tfp-savedfilter {
  color: var(--color-text-secondary);
}
.tfp-type,
.tfp-tag {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.tfp-tag {
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
}
.tfp-mark {
  color: var(--color-text-muted);
  flex: none;
}
.tfp-savedfilter {
  flex: none;
  max-width: 40%;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tfp-note {
  margin: 0;
  padding: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}

/* EVERY ROW IS ITS OWN TARGET AT TOUCH (openspec fix-group-by-picker-body-inset):
 * the nav's rows and the Saved pane's rows are buttons with no role, so the
 * options' role floor never reaches them: the BOX floor, by this component's
 * own coarse rule (never a hit inset between stacked rows). The options keep
 * the role's floor alone. */
@media (pointer: coarse) {
  .tfp-navrow,
  .tfp-list.saved .tfp-row {
    min-height: 44px;
  }
  .tfp {
    --tfp-foot-h: 44px;
  }
}
.tfp-foot {
  display: flex;
  justify-content: flex-start;
  border-top: 1px solid var(--color-border-subtle);
}
.tfp-help {
  min-height: var(--tfp-foot-h);
  padding: 0 var(--tor-space-2);
}
.tfp-commit {
  display: flex;
  justify-content: flex-end;
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-2);
}
.tfp-commit-btn {
  display: inline-flex;
  align-items: center;
  height: 28px;
  padding: 0 14px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tfp-commit-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
