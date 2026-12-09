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
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import type { SavedFilter } from '@/api/types'
import type { PickerField, PickerGroup } from '@/lib/filterContexts'
import { scopeIcon } from '@/lib/filterContexts'
import type { Chip, Op } from '@/lib/rsql'
import TorIcon from '@/components/ui/TorIcon.vue'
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
  narrow?: boolean
}>()

const emit = defineEmits<{
  close: []
  apply: [chip: Chip]
  applySaved: [f: SavedFilter]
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
const activeIdx = ref(0)
watch(flatRows, () => {
  activeIdx.value = Math.min(activeIdx.value, Math.max(0, flatRows.value.length - 1))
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
  activeIdx.value = 0
}

// ── the value step ───────────────────────────────────────────────────

const stepField = ref<PickerField | null>(null)
const work = ref<{ op: Op; values: string[]; noValue: boolean }>({ op: '==', values: [], noValue: false })
const stepValues = ref<{ value: string; count?: number }[]>([])
const stepLoading = ref(false)
let vseq = 0

async function openField(f: PickerField) {
  stepField.value = f
  work.value = { op: '==', values: [], noValue: false }
  stepValues.value = []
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
  if (e.key === 'Escape') {
    if (scopePrefix.value) {
      scopePrefix.value = ''
      search.value = ''
      return
    }
    emit('close')
    return
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    if (!flatRows.value.length) return
    const dir = e.key === 'ArrowDown' ? 1 : -1
    activeIdx.value = (activeIdx.value + dir + flatRows.value.length) % flatRows.value.length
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
    if (next) selectNav(next.key)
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
    :class="{ narrow }"
    data-testid="filter-picker"
  >
    <input
      v-if="!stepField"
      ref="searchEl"
      v-model="search"
      class="tfp-search tor-ring-inset"
      type="text"
      role="combobox"
      :aria-expanded="flatRows.length > 0"
      aria-controls="tfp-list"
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
      <!-- nav: Saved + the context's groups (horizontal chips when narrow) -->
      <nav
        v-if="!narrow"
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
      <div
        v-else
        class="tfp-navstrip"
        role="tablist"
        aria-label="Field groups"
      >
        <button
          v-for="n in navItems"
          :key="n.key"
          class="tfp-navchip"
          type="button"
          :class="{ active: navKey === n.key, dim: search.trim() && n.count === 0 && navKey !== n.key }"
          :aria-current="navKey === n.key"
          @click="selectNav(n.key)"
        >
          {{ n.label }} <span class="tor-nums">{{ n.count }}</span>
        </button>
      </div>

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
      <ul
        v-else
        id="tfp-list"
        class="tfp-list"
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
             on a fine one. -->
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
              :aria-selected="flatRows.indexOf(row) === activeIdx"
              class="tfp-row tor-ring-inset"
              type="button"
              :class="{ active: flatRows.indexOf(row) === activeIdx }"
              :data-testid="`filter-picker-field-${row.field.key}`"
              @click="openField(row.field)"
              @mousemove="activeIdx = flatRows.indexOf(row)"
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

    <!-- the value step replaces the right pane (Enter on a field) -->
    <TorFilterValueStep
      v-else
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
        class="tfp-commit-btn"
        type="button"
        data-testid="filter-value-commit"
        :disabled="!work.noValue && !work.values.length"
        @click="commitStep"
      >
        Add filter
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
  max-width: calc(100vw - 48px);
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
  max-height: var(--tor-filter-picker-max-h);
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
.tfp-navstrip {
  display: flex;
  gap: var(--tor-space-1);
  overflow-x: auto;
  padding-bottom: 2px;
}
.tfp-navchip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: var(--tor-filter-token-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  cursor: pointer;
}
.tfp-navchip.active {
  background: var(--color-nav-item-bg-active);
  border-color: transparent;
  color: var(--color-nav-item-text-active);
}
.tfp-navchip.dim {
  color: var(--color-text-secondary);
}
/* the list: 32px rows, sticky section heads */
.tfp-list {
  list-style: none;
  margin: 0;
  padding: 0;
  flex: 1;
  min-width: 0;
  max-height: var(--tor-filter-picker-max-h);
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
  flex: none;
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
