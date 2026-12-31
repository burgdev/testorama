<script setup lang="ts">
/**
 * TorGroupByPicker (overhaul-grouping task 1): the GROUPING dimension
 * picker, the TorFilter way — the owner's ask, verbatim: "it should be
 * similar to the FILTER menu, with easy access to env and labels ..
 * With autocomplete search."
 *
 * It follows the unified filter picker's patterns (fix-filter-
 * unification design §6, TorFilterPicker): the two-pane body (left the
 * group nav, right the fields), typed search that flattens every
 * group into ONE sectioned ranked list, prefix scoping (label., env.,
 * build., executor.), 32px rows, the picker geometry tokens
 * (--tor-filter-picker-w / -nav-w / -row-h / -max-h) — the same visual
 * language, so grouping reads as the filter menu's sibling, not a new
 * control vocabulary. Picking a field applies IMMEDIATELY (a
 * dimension needs no value step: the values ARE the groups).
 *
 * "No grouping" is the pinned first row of every view of the list.
 *
 * THE TWO MODES (improve-dashboards design 1): `replace` is a LEVEL
 * CHIP's picker — dimensions only (no gallery, no star: its pick swaps
 * that level, its "No grouping" row removes the level); `add` is the
 * `+` picker — alone carrying the gallery (Favorites, RECENT,
 * Templates) and the star. A dimension pick emits `apply` with its
 * source so the host appends it (never at three levels: `atMax` hides
 * the field list, the gallery stays the door) while a gallery pick or a
 * star REPLACES the whole level list (a star is a list). `update:
 * modelValue` keeps firing the row's value for the hosts that own one
 * dimension. The `trigger` slot lets the level chips wear this picker
 * under their own button.
 *
 * THE PICKED STATE READS THE ACTIVE GROUPING (fix-dashboards-band-row,
 * ruling A2): the `add` host pins this picker's `modelValue` to '' and
 * passes the whole `levels` list, so the none row and the gallery rows
 * (a preset IS a whole list) compare against that list serialized —
 * "No grouping" picked at zero levels alone, a Favorites or Recent row
 * picked when its grouping is the level list. Without a list (a chip's
 * picker, a host of one dimension) the value itself is the active
 * grouping, as before. The dimension rows keep `modelValue`: a dimension
 * is one level, not the list.
 *
 * THE FOUR COMBOBOX LAWS (openspec fix-grouping-picker-combobox-laws,
 * design 3; the cursor spec's law applied, openspec
 * fix-switcher-cursor-after-filter: THE CURSOR BELONGS TO A ROW, NEVER TO A
 * POSITION). THE SEARCH NAMES ITS CURSOR: the search carries
 * `aria-activedescendant` naming the cursor's row exactly while the cursor
 * rests on a row and none while it rests nowhere (a reference to nothing reds
 * axe's `aria-valid-attr-value`, critical, measured). `aria-selected` IS THE
 * CURSOR's: the cursor's row is the listbox's one selected option (the pick
 * is told by the control's name, the chips and the picked fill). THE CURSOR
 * BELONGS TO A ROW AND A SEARCH RESTS IT ON NO NONE ROW: "No grouping" is
 * the cursor's HOME at rest (at open and on a group switch) and stays the
 * pinned first row of every view; WHILE a search is typed, every change of
 * the matched rows rests the cursor on its field row while that row is
 * matched, else on the first field row matched; with none matched it rests
 * nowhere (its row remembered), Enter is quiet and an arrow reaches the none
 * row; the search cleared rests it on its row where the shown group lists it,
 * else on home. THE PICKER SPEAKS through the polite `#tor-live`: "No
 * matching field." and "<group label>, <n> fields".
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { loadFieldRegistries, type FieldRegistries, type FilterContext, type PickerField, type PickerGroup } from '@/lib/filterContexts'
import { dimLabel, dimNote, groupDims, parseLevels, REGISTRY_GROUPS, serializeLevels } from '@/lib/groupDims'
import { useGroupingRecent } from '@/composables/useGroupingRecent'
import {
  builtinGroupingTemplates,
  fetchGroupingPresets,
  saveGroupingPreset,
  type GroupingPreset,
  type GroupingTemplate,
} from '@/lib/groupingPresets'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import { announce } from '@/components/ui/layers'

const props = withDefaults(
  defineProps<{
    /** the dimension key ('' = no grouping) */
    modelValue: string
    /** the filter context whose registries drive the vocabulary */
    context?: FilterContext
    project?: string
    testid?: string
    /** compact tier (B0R2-05): drop the muted "None" filler — the
     *  trigger reads "Group by:" until a dimension is picked (the one-row
     *  width diet; the picked value always stays; the accessible name
     *  keeps the anatomy's copy law, "Group by: None") */
    compact?: boolean
    /** `replace` = a level chip's picker (dimensions only); `add` = the
     *  `+` picker (the gallery and the star live here alone) */
    mode?: 'replace' | 'add'
    /** the WHOLE level list (the `add` picker's star saves it all); the
     *  default = this picker's own value, for a host of one dimension */
    levels?: string[]
    /** three levels are set: the `add` picker offers the gallery and
     *  the star alone (no dimension row — a fourth is refused) */
    atMax?: boolean
    /** the HOST'S dimension vocabulary (openspec unify-defects-runs-look,
     *  Q2: Defects, Cases): the picker lists these and "No grouping"
     *  alone: no registry read, no Favorites, Recent or Templates, no
     *  preset fetch, no star; absent, the context's run dimensions */
    groups?: PickerGroup[]
  }>(),
  { context: 'testruns', project: '', testid: 'group-by', compact: false, mode: 'add', levels: undefined, atMax: false, groups: undefined },
)
const emit = defineEmits<{
  'update:modelValue': [value: string]
  /** what a row stood for: a dimension (append me), none (remove the
   *  level) or the gallery (replace the whole list) */
  apply: [value: string, source: 'dimension' | 'none' | 'gallery']
}>()

const isAdd = computed(() => props.mode === 'add')
/** the active grouping the none row and the gallery rows read: the level
 *  list serialized when the host passes one, else this picker's own value */
const activeGrouping = computed(() => (props.levels ? serializeLevels(props.levels) : props.modelValue))
/** a host vocabulary: no registry, no gallery, no star, no preset fetch */
const hostVocab = computed(() => props.groups !== undefined)
/** the gallery and the star belong to the `add` picker alone, on the run
 *  dimensions alone (a host vocabulary has no saved groupings) */
const galleryEnabled = computed(() => isAdd.value && !hostVocab.value)
/** the field list steps aside at three levels (the gallery is the door) */
const fieldsHidden = computed(() => isAdd.value && props.atMax)

// ── the registries (settings-defined fields only, the shared seam) ──
const registries = ref<FieldRegistries>({ labelKinds: [], propertyKeys: [] })
const groups = computed<PickerGroup[]>(() => props.groups ?? groupDims(props.context, registries.value))

// ── registries mount (unchanged) ──────────────────────────────────────
onMounted(async () => {
  if (!props.project || hostVocab.value) return
  try {
    registries.value = await loadFieldRegistries(props.project)
  } catch {
    registries.value = { labelKinds: [], propertyKeys: [] }
  }
})

// ── open/close (S6b: TorPopover owns the engine — outside-close, Esc
// and the focus return ride the layer stack; the picker keeps its own
// roving, §3.6) ───────────────────────────────────────────────
const open = ref(false)
const searchEl = ref<HTMLInputElement | null>(null)

function close() {
  open.value = false
}
watch(open, (on) => {
  if (!on) return
  search.value = ''
  scopePrefix.value = ''
  // THE OPEN IS HOME (design 3.3): the cursor rests on the none row, as before, and forgets any row
  cursorRow.value = HOME
  lastRow.value = HOME
  starOpen.value = false
  starError.value = ''
  void loadPresets() // refresh on open: a star saved elsewhere this session shows immediately
  void nextTick(() => searchEl.value?.focus())
})

// ── search + nav state (the TorFilterPicker grammar) ────────────────
const search = ref('')
const navKey = ref('')
const scopePrefix = ref('')

/** group-prefix shortcuts that select a group while typing */
const GROUP_PREFIXES: Record<string, string> = {
  'label.': 'label',
  'env.': 'env',
  'build.': 'build',
  'executor.': 'executor',
}

watch(search, (q) => {
  const m = /^([a-z]+)\.(.*)$/.exec(q.toLowerCase())
  if (m && GROUP_PREFIXES[m[1] + '.'] && groupsByKey.value[GROUP_PREFIXES[m[1] + '.']]) {
    scopePrefix.value = m[1] + '.'
    navKey.value = GROUP_PREFIXES[m[1] + '.']
  } else if (scopePrefix.value) {
    if (!q.toLowerCase().startsWith(scopePrefix.value)) scopePrefix.value = ''
  }
})

const groupsByKey = computed<Record<string, PickerGroup>>(() =>
  Object.fromEntries(groups.value.map((g) => [g.key, g])),
)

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

// ── the gallery: FAVORITES + TEMPLATES above the field list ────────
// (fix-dashboards-grouping: the TorFilter saved-favorites precedent —
// named groupings, one click, deep-linkable through the URL state the
// host writes on our emit)
const presets = ref<GroupingPreset[]>([])
const presetError = ref('')
const builtins = computed<GroupingTemplate[]>(() => builtinGroupingTemplates(registries.value))

async function loadPresets() {
  if (!props.project || hostVocab.value) return
  try {
    // the preset store knows the two picker surfaces; every other
    // filter context reads the runs-list default
    const ctx = props.context === 'dashboard' ? 'dashboard' : 'testruns'
    presets.value = await fetchGroupingPresets(props.project, ctx)
    presetError.value = ''
  } catch {
    presets.value = [] // the gallery degrades to built-ins, never blocks picking
  }
}

const favorites = computed(() => presets.value.filter((p) => p.favorite))
const templates = computed(() => presets.value.filter((p) => !p.favorite))

// ── RECENT (improve-dashboards design 1): the last five distinct
// groupings applied in this project, between Favorites and Templates —
// the account preference grouping_recent, written whenever a grouping
// becomes active (a pick, a preset, a quick chip or a URL) ──────────
const recent = useGroupingRecent(() => props.project)
const recentRows = computed(() =>
  recent.list.value.map((groupBy) => ({
    groupBy,
    label: parseLevels(groupBy).map((k) => dimLabel(groups.value, k)).join(' › '),
  })),
)

function applyPreset(p: GroupingPreset | GroupingTemplate | { groupBy: string }) {
  emit('update:modelValue', p.groupBy)
  emit('apply', p.groupBy, 'gallery')
  close()
  void nextTick(() => triggerEl.value?.focus())
}

// starring the current grouping: name it once, one click forever
const starOpen = ref(false)
const starName = ref('')
const starBusy = ref(false)
const starError = ref('')

async function saveStar() {
  if (!props.project || starBusy.value) return
  const name = starName.value.trim()
  if (!name) return
  starBusy.value = true
  starError.value = ''
  try {
    // starring stars the WHOLE level list (a star is a list)
    await saveGroupingPreset(props.project, {
      name,
      context: props.context === 'dashboard' ? 'dashboard' : 'testruns',
      groupBy: serializeLevels(props.levels ?? (props.modelValue ? [props.modelValue] : [])),
      favorite: true,
    })
    starOpen.value = false
    starName.value = ''
    await loadPresets()
  } catch (err) {
    starError.value = (err as Error).message || 'Saving failed'
  } finally {
    starBusy.value = false
  }
}

/** at rest = the selected group's fields; searching = one sectioned
 *  cross-group ranked list; scoped search filters inside the scope */
const sections = computed<{ group: PickerGroup; rows: Row[] }[]>(() => {
  const q = search.value.trim().toLowerCase().replace(scopePrefix.value, '')
  const searching = Boolean(search.value.trim())
  const build = (g: PickerGroup): { group: PickerGroup; rows: Row[] } => ({
    group: g,
    rows: g.fields.map((f) => ({ group: g, field: f, id: `${g.key}:${f.key}` })),
  })
  if (!searching) {
    const g = groupsByKey.value[navKey.value] ?? groups.value[0]
    return g ? [build(g)] : []
  }
  const pool = scopePrefix.value && groupsByKey.value[navKey.value] ? [groupsByKey.value[navKey.value]] : groups.value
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

/** the flat keyboard-walkable list: No-grouping first, then the rows */
const flatRows = computed<(Row | null)[]>(() => [null, ...sections.value.flatMap((s) => s.rows)])
/** the field rows alone (the none row is pinned above the list and is no
 *  match): the list a search hands the cursor */
const fieldRows = computed<Row[]>(() => sections.value.flatMap((s) => s.rows))
/** a search is typed (the sections' own predicate) */
const searching = computed(() => Boolean(search.value.trim()))

/** THE CURSOR's ROWS in its state: HOME is the none row ("No grouping") and
 *  NOWHERE is no row at all; a field's row is its `Row.id` (`group:key`,
 *  which never collides with either: it carries a colon) */
const HOME = 'none'
const NOWHERE = ''

/** THE CURSOR BELONGS TO A ROW, never to a position (openspec
 *  fix-grouping-picker-combobox-laws, design 3.3; the run switcher's law,
 *  openspec fix-switcher-cursor-after-filter, applied with one rule the
 *  switcher needs no twin of: the none row is pinned first). The state is the
 *  row under the cursor; its index is DERIVED below, for the option's
 *  `aria-selected`, the search's descendant and the scroll, so it can never
 *  name another row than the one held. The keys and the pointer's hover write
 *  the row, never an index. (On the tip the state was an index that a clamp
 *  kept across a search: the cursor resting on "No grouping" at open STAYED
 *  there under "ver" and Enter applied NO grouping, both levels lost at
 *  `verdict › env`; the fourth row of the Run view stayed fourth under "e"
 *  and became "Lifecycle", Enter applying it; Enter on a search matching
 *  nothing removed the grouping: measured, design 1.) */
const cursorRow = ref<string>(HOME)
/** the row the cursor rested on before it went NOWHERE: REMEMBERED, so the
 *  search cleared returns it where the shown group lists it */
const lastRow = ref<string>(HOME)
/** the cursor's DERIVED index into the list: -1 while it rests nowhere */
const activeIdx = computed(() => {
  if (cursorRow.value === NOWHERE) return -1
  if (cursorRow.value === HOME) return 0
  return flatRows.value.findIndex((r) => r?.id === cursorRow.value)
})

/** THE SEARCH NAMES ITS CURSOR (design 3.1): the cursor's option id exactly
 *  while the cursor rests on a row, ABSENT with it nowhere. THE SECOND HALF
 *  IS NOT OPTIONAL: measured on the built tree (both themes at 1440 and at
 *  390), a reference left dangling reds axe's `aria-valid-attr-value`
 *  CRITICAL; on the tip the combobox named no active descendant in any state
 *  (the arrows flipped only the options' selected flags). The row ids stay by
 *  index (`<testid>-row-<n>`, the landed law and the standing cells' regex):
 *  a refilter can keep this VALUE while the row beneath it changes (the
 *  reader hears the row the descendant now names: design 3.1's one residual,
 *  for the UI review's ear). */
const activeId = computed(() => (activeIdx.value >= 0 ? `${props.testid}-row-${activeIdx.value}` : undefined))

/** ONE SETTLE on every change of the listed rows under one group view (a
 *  letter typed or removed, a scope prefix, a group switch, the registries
 *  landing): keyed on the search, its scope and the listed rows' ids, so a
 *  walk made while nothing changed STANDS (the arrows and the hover may rest
 *  the cursor on the none row until the search changes again), and a next
 *  letter runs the settle though it list the same rows (the combobox's own
 *  convention: every keystroke back on the top match). The rule, each road on
 *  the tip's measured lists (design 3.3):
 *  - WHILE A SEARCH IS TYPED: the cursor's FIELD row still matched is KEPT at
 *    its new place; ELSE the first field row matched: from home ("ver" from
 *    "No grouping" rests on Verdict, where the tip applied no grouping), from
 *    a walk to the none row ("ver", ArrowUp, "d": Verdict again), once its
 *    field row has left the list ("Run ref" under "v" rests on Verdict; the
 *    tip: severity) and from nowhere once a field row is matched. With no
 *    field row matched the cursor rests NOWHERE, its row remembered ("zzzz":
 *    nothing selected, nothing named, Enter quiet; the tip: the none row
 *    selected and Enter REMOVING the grouping). No first-letter case exists:
 *    the first letter is the first change that finds the cursor on the none
 *    row.
 *  - AT REST (no search typed): its row while the shown group's list holds
 *    it, else HOME: the open's and a group switch's home (the hand in
 *    `selectNav`), and a cleared search whose row the group does not list. */
const settleKey = computed(() => [search.value, scopePrefix.value, ...flatRows.value.map((r) => r?.id ?? HOME)].join('\u0000'))

function settle(): void {
  const cur = cursorRow.value
  if (searching.value) {
    if (cur !== NOWHERE && cur !== HOME && fieldRows.value.some((r) => r.id === cur)) return
    const first = fieldRows.value[0]
    if (first) {
      cursorRow.value = first.id
    } else {
      if (cur !== NOWHERE) lastRow.value = cur
      cursorRow.value = NOWHERE
    }
    return
  }
  const want = cur === NOWHERE ? lastRow.value : cur
  cursorRow.value = want !== HOME && fieldRows.value.some((r) => r.id === want) ? want : HOME
}

/** THE CURSOR's ROW IS SEEN WHEREVER THE CURSOR SETTLES (openspec design-system, the requirement ADDED by
 *  fix-house-picker-models-2): the scroll hangs on the settle's watcher (the listed rows' change) and the arrows' move,
 *  NEVER on a watcher over the cursor's state (the hover writes it and must not scroll); it runs AFTER the rows
 *  render (a tick past the flush: jsdom and the lazy answer alike), `block: 'nearest'` so nothing jumps, both page
 *  axes left alone.
 *  Measured on the tip (design 4): at 390 a narrowed search rested the cursor 29 px above the list's edge. */
watch(settleKey, () => {
  settle()
  void nextTick(scrollCursorIntoView)
})

/** the cursor's row scrolled into view on the settle (the arrows keep their own call: the same element, the same block) */
function scrollCursorIntoView(): void {
  if (activeIdx.value < 0) return
  const el = document.getElementById(`${props.testid}-row-${activeIdx.value}`)
  if (el && typeof el.scrollIntoView === 'function') el.scrollIntoView({ block: 'nearest' })
}

/** THE EMPTY SEARCH'S WORD (design 3.4): "No matching field." when a search
 *  COMES to match nothing (the arrival alone: the letters typed on inside the
 *  empty state repeat nothing). The archived change's deferred word, as
 *  ResultDefectLinks.vue speaks "No matching defect." and the filter picker
 *  speaks this one: the note is seen, the region makes it heard. */
const noMatch = computed(() => searching.value && fieldRows.value.length === 0)
watch(noMatch, (on) => {
  if (on) announce('No matching field.')
})

const groupCounts = computed<Record<string, number>>(() => {
  if (!search.value.trim()) {
    return Object.fromEntries(groups.value.map((g) => [g.key, g.fields.length]))
  }
  const q = search.value.trim().toLowerCase().replace(scopePrefix.value, '')
  const counts: Record<string, number> = {}
  for (const g of groups.value) counts[g.key] = g.fields.filter((f) => matchRank(f, q) >= 0).length
  return counts
})

watch(
  groups,
  () => {
    if (!navKey.value || !groupsByKey.value[navKey.value]) navKey.value = groups.value[0]?.key ?? ''
  },
  { immediate: true },
)

function selectNav(key: string) {
  navKey.value = key
  search.value = ''
  scopePrefix.value = ''
  // THE HAND (design 3.3): a group switch is HOME, the none row (the cursor's at rest, as before;
  // the settle alone would keep a field row of a group shown again) and any remembered row is forgotten
  cursorRow.value = HOME
  lastRow.value = HOME
}

/** THE GROUP'S WORD (design 3.4): "<group label>, <n> fields" (singular "field" at one) when the
 * KEYBOARD switches group (PageDown, PageUp): at rest the hand rests the cursor on the none row whose
 * id is `row-0` before and after the switch, so the descendant's VALUE does not change (the filter
 * picker's road): the word makes the switch heard. The count is the group's own, read after the switch
 * (the switch clears a typed search). A nav row's CLICK is no keyboard switch: the focused button
 * names itself. */
function speakGroupSwitch(key: string): void {
  const g = groupsByKey.value[key]
  if (!g) return
  const n = g.fields.length
  announce(`${g.label}, ${n} field${n === 1 ? '' : 's'}`)
}

function pick(row: Row | null) {
  const value = row ? row.field.key : ''
  emit('update:modelValue', value)
  emit('apply', value, row ? 'dimension' : 'none')
  close()
  void nextTick(() => triggerEl.value?.focus())
}

// ── keyboard: ↑/↓ walk, Ctrl+↑/↓ switch group, Enter picks ─────────
const triggerEl = ref<HTMLButtonElement | null>(null)

function onSearchKeydown(e: KeyboardEvent) {
  // ESCAPE IS THE ENGINE's ALONE (openspec fix-house-picker-models-2, design 3; the popover contract: "never a local
  // Escape handler"): the local branch that stood here closed this picker, dead under a REAL key (the stack's capture-phase
  // listener closes the layer first) and LIVE under an IME's (a real composition's Escape carries `isComposing`, which the
  // stack's own guard leaves to the IME: measured, the picker closed on it), so it is struck; a real Escape closes the
  // picker on its trigger through the stack, one key.
  // A typed scope is cleared with the close (the open's watcher resets it): one key, never two.
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const listed = flatRows.value
    if (!listed.length) return
    const dir = e.key === 'ArrowDown' ? 1 : -1
    const at = activeIdx.value
    // the keys write the ROW, never an index (design 3.3); from NOWHERE the list's first row
    // (under a search matching nothing, the none row: the deliberate road to it, two keys).
    // THE HOUSE's ONE SHAPE is the WAI-ARIA combobox's: ArrowUp from nowhere takes the LAST
    // listed row, ArrowDown the first (the run switcher's line, the milestone picker's model).
    // This picker MEETS it at every nowhere its settle reaches: nowhere comes only under a
    // search matching no field row, and there the none row is the ONE listed row, first and
    // last the same, so `listed[0]` IS the last row (measured, openspec
    // fix-house-picker-models-2 design 2: an edit whose difference no reachable state shows
    // has no red oracle) and the line stands.
    const next = at < 0 ? listed[0] : listed[(at + dir + listed.length) % listed.length]
    cursorRow.value = next ? next.id : HOME
    void nextTick(() => document.getElementById(`${props.testid}-row-${activeIdx.value}`)?.scrollIntoView({ block: 'nearest' }))
    return
  }
  if (e.key === 'PageDown' || e.key === 'PageUp') {
    e.preventDefault()
    const items = groups.value.filter((g) => groupCounts.value[g.key] > 0 || !search.value.trim())
    const cur = items.findIndex((g) => g.key === navKey.value)
    const dir = e.key === 'PageDown' ? 1 : -1
    const next = items[(cur + dir + items.length) % items.length]
    if (next) {
      selectNav(next.key)
      speakGroupSwitch(next.key)
    }
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    const at = activeIdx.value
    // NOWHERE IS QUIET (design 3.3): no emit, the picker stays open (the tip took the none row
    // here and removed the grouping)
    if (at < 0) return
    pick(flatRows.value[at] ?? null)
  }
}

const label = computed(() => dimLabel(groups.value, props.modelValue))
/** R6.2 (improve-dashboards-2): a row prints its key in mono ONLY for a
 *  registry field — a property path a viewer may type (`env.os`); a
 *  built-in reads its name alone ("Verdict", never "verdict verdict") */
function isRegistryGroup(groupKey: string): boolean {
  return REGISTRY_GROUPS.has(groupKey)
}
</script>

<template>
  <TorPopover
    v-model:open="open"
    kind="dialog"
    label="Pick a grouping field"
    placement="bottom-start"
    :width="480"
    shift-into-view
  >
    <template #trigger="{ props: tp, pin }">
      <!-- the level chips wear this picker under their own button (the
           slot); a host of one dimension takes the default trigger -->
      <slot
        name="trigger"
        :props="tp"
        :pin="pin"
        :open="open"
      >
        <button
          v-bind="tp"
          class="tgp-trigger"
          type="button"
          :class="{ on: !!modelValue }"
          :aria-label="`Group by: ${modelValue ? label : 'None'}`"
          :title="modelValue ? `Grouped by ${label}` : 'Group the runs by any field'"
          :data-testid="testid"
          @keydown.down.prevent="pin()"
          @keydown.up.prevent="pin()"
        >
          <!-- fix-defect-icon-system §1c/2b.2: the GROUP BY concept reads
               `rows` — `layers` is the Test cases entity glyph and may not
               collide (one icon per concept) -->
          <TorIcon
            name="rows"
            :size="14"
          />
          <!-- THE ANATOMY'S COPY LAW (design-system "The UI copy of the
               anatomy"): the grouping control reads "Group by: None" -->
          <span class="tgp-word">Group by:</span>
          <span
            v-if="modelValue || !compact"
            class="tgp-value tor-mono"
            :class="{ none: !modelValue }"
          >{{ modelValue ? label : 'None' }}</span>
          <TorIcon
            name="chevron-down"
            :size="12"
            class="tgp-chev"
          />
        </button>
      </slot>
    </template>
    <div
      class="tgp-pop"
      :data-testid="`${testid}-popover`"
    >
      <!-- THE SEARCH NAMES ITS CURSOR (design 3.1): `aria-activedescendant` is `activeId`, the
           cursor's option id exactly while the cursor rests on a row and ABSENT with it nowhere
           (a reference left dangling reds axe's aria-valid-attr-value, critical, measured: the
           comment at `activeId` says why). THE CURSOR's HOME is the none row at rest; a SEARCH never
           rests the cursor on it by its own hand: `settle` hands the cursor the first field row
           matched (design 3.3, the comment at `cursorRow`) -->
      <input
        v-if="!fieldsHidden"
        ref="searchEl"
        v-model="search"
        class="tgp-search tor-ring-inset"
        type="text"
        role="combobox"
        :aria-expanded="true"
        aria-controls="tgp-list"
        :aria-activedescendant="activeId"
        aria-autocomplete="list"
        :placeholder="scopePrefix ? `Searching ${scopePrefix}…` : 'Search grouping fields…'"
        spellcheck="false"
        :data-testid="`${testid}-search`"
        @keydown="onSearchKeydown"
      >
      <!-- THE GALLERY (fix-dashboards-grouping): Favorites + Templates
           above the field list — one click applies (the saved-filter
           precedent), the current grouping is starrable -->
      <div
        v-if="galleryEnabled && !search.trim() && (favorites.length || recentRows.length || templates.length || builtins.length || modelValue || levels?.length)"
        class="tgp-gallery"
        :data-testid="`${testid}-gallery`"
      >
        <div
          v-if="favorites.length"
          class="tgp-gsec"
        >
          <p class="tgp-ghead">
            <TorIcon
              name="star"
              :size="12"
            />Favorites
          </p>
          <button
            v-for="p in favorites"
            :key="p.id"
            class="tgp-grow tor-ring-inset"
            type="button"
            :class="{ picked: p.groupBy === activeGrouping }"
            :data-testid="`${testid}-preset-${p.id}`"
            @click="applyPreset(p)"
          >
            <span class="tgp-gname">{{ p.name }}</span>
            <span class="tgp-gkey tor-mono">{{ p.groupBy }}</span>
          </button>
        </div>
        <!-- RECENT: the last five distinct groupings applied here -->
        <div
          v-if="recentRows.length"
          class="tgp-gsec"
          :data-testid="`${testid}-recent`"
        >
          <p class="tgp-ghead">
            <TorIcon
              name="clock"
              :size="12"
            />Recent
          </p>
          <button
            v-for="(r, i) in recentRows"
            :key="r.groupBy"
            class="tgp-grow tor-ring-inset"
            type="button"
            :class="{ picked: r.groupBy === activeGrouping }"
            :data-testid="`${testid}-recent-${i}`"
            :title="r.groupBy"
            @click="applyPreset(r)"
          >
            <span class="tgp-gname">{{ r.label }}</span>
          </button>
        </div>
        <div
          v-if="templates.length || builtins.length"
          class="tgp-gsec"
        >
          <p class="tgp-ghead">
            Templates
          </p>
          <button
            v-for="p in templates"
            :key="p.id"
            class="tgp-grow tor-ring-inset"
            type="button"
            :class="{ picked: p.groupBy === activeGrouping }"
            :data-testid="`${testid}-preset-${p.id}`"
            @click="applyPreset(p)"
          >
            <span class="tgp-gname">{{ p.name }}</span>
            <span class="tgp-gtag">template</span>
            <span class="tgp-gkey tor-mono">{{ p.groupBy }}</span>
          </button>
          <button
            v-for="t in builtins"
            :key="t.groupBy"
            class="tgp-grow tor-ring-inset"
            type="button"
            :class="{ picked: t.groupBy === activeGrouping }"
            :data-testid="`${testid}-builtin-${t.name.replace(/\s+/g, '-')}`"
            @click="applyPreset(t)"
          >
            <span class="tgp-gname">{{ t.name }}</span>
            <span class="tgp-gtag">built-in</span>
            <span class="tgp-gkey tor-mono">{{ t.groupBy }}</span>
          </button>
        </div>
        <!-- star the current grouping: name it once, one click forever -->
        <div
          v-if="modelValue || levels?.length"
          class="tgp-star"
        >
          <template v-if="!starOpen">
            <button
              class="tgp-starbtn tor-hit"
              type="button"
              :data-testid="`${testid}-star`"
              @click="starOpen = true"
            >
              <TorIcon
                name="star"
                :size="12"
              />Save this grouping as a favorite
            </button>
          </template>
          <template v-else>
            <!-- The name field carries NO Escape handler (the fifth site struck, openspec
                 fix-house-picker-models-2, design 3: its `@keydown.esc` collapsed the star form
                 and dropped the focus to the body under an IME's Escape, which the stack leaves
                 to the IME; a real Escape is the stack's and closes the panel with the form).
                 The open's watcher resets `starOpen`: no stale form outlives a close. -->
            <input
              v-model="starName"
              class="tgp-starname"
              type="text"
              placeholder="Name this grouping…"
              maxlength="128"
              :data-testid="`${testid}-star-name`"
              @keydown.enter.prevent="saveStar"
            >
            <button
              class="tgp-starsave tor-hit"
              type="button"
              :disabled="starBusy || !starName.trim()"
              :data-testid="`${testid}-star-save`"
              @click="saveStar"
            >
              {{ starBusy ? 'Saving…' : 'Save' }}
            </button>
          </template>
          <p
            v-if="starError"
            class="tgp-starerr"
          >
            {{ starError }}
          </p>
        </div>
      </div>
      <!-- at three levels the field list steps aside: the gallery (and
           the star) is the door; a fourth level is the server's refusal -->
      <p
        v-if="fieldsHidden"
        class="tgp-maxnote"
        :data-testid="`${testid}-at-max`"
      >
        Three grouping levels are set. Pick a saved grouping above, or remove a level first.
      </p>
      <div
        v-else
        class="tgp-body"
      >
        <nav
          class="tgp-nav"
          aria-label="Field groups"
        >
          <button
            v-for="g in groups"
            :key="g.key"
            class="tgp-navrow"
            type="button"
            :class="{ active: navKey === g.key, dim: search.trim() && groupCounts[g.key] === 0 && navKey !== g.key }"
            :aria-current="navKey === g.key"
            :data-testid="`${testid}-nav-${g.key}`"
            @click="selectNav(g.key)"
          >
            <span class="tgp-navlabel">{{ g.label }}</span>
            <span class="tgp-navcount tor-nums">{{ groupCounts[g.key] ?? 0 }}</span>
          </button>
        </nav>
        <!-- THE LISTBOX IS NO TAB STOP EITHER (the UI review's UI-F1, the grouping picker's
             parity with its sibling: never in flow today, the same keyboard-focusable-scroller
             hazard wherever a list's rows leave the Tab order) -->
        <ul
          id="tgp-list"
          class="tgp-list"
          role="listbox"
          tabindex="-1"
          aria-label="Grouping fields"
          :data-testid="`${testid}-list`"
        >
          <!-- ONE LISTBOX WHOSE OPTIONS ARE THE ROW BUTTONS (openspec
               fix-group-by-picker-a11y, design 3): the `button` carries
               `role="option"`, its row id (the keyboard walk's
               scroll-into-view) and `aria-selected`; an option holds NO
               focusable child (it is named by its own content); the `li`
               round it, a section head and the no-match note take
               `role="presentation"`: a list item takes no role of its
               own (a `listitem` or a `group` in a listbox reds axe's
               aria-required-children, aria-allowed-role and
               nested-interactive, minor and serious alike). The role
               brings the coarse-pointer floor with it (base.css's
               list-row family): an option paints 44 tall under a coarse
               pointer, 32 on a fine one. THE OPTIONS ARE NO TAB STOPS
               (openspec fix-house-picker-models-2, item 1; the milestone
               picker's landed model carried, archived
               fix-milestone-picker-keyboard-model): measured before it, 4
               of the panel's 10 tabbables at rest and 24 of 29 under a
               search were option buttons, where the arrows and the
               letters were dead and Enter picked. Each option keeps its
               button, its role, its id, its `aria-selected`, its inset
               ring and its click, and takes `tabindex="-1"`: the arrows
               and the pointer are the road to every row, the search the
               combobox naming its cursor, and the gallery's rows, the
               star and the nav keep the Tab order (K3 closes at the last
               of them, after the trigger). -->
          <li role="presentation">
            <button
              :id="`${testid}-row-0`"
              role="option"
              :tabindex="-1"
              :aria-selected="activeIdx === 0"
              class="tgp-row tor-ring-inset"
              type="button"
              :class="{ active: activeIdx === 0, picked: !activeGrouping }"
              :data-testid="`${testid}-field-`"
              @click="pick(null)"
              @mousemove="cursorRow = HOME"
            >
              <TorIcon
                name="list"
                :size="12"
                class="tgp-mark"
              />
              <span class="tgp-name">No grouping</span>
              <span class="tgp-type">{{ dimNote('') }}</span>
            </button>
          </li>
          <template
            v-for="(s, si) in sections"
            :key="s.group.key"
          >
            <li
              class="tgp-sec"
              role="presentation"
            >
              <p
                :id="`${testid}-sec-${si}`"
                class="tgp-sechead"
              >
                {{ s.group.label }}
              </p>
            </li>
            <li
              v-for="row in s.rows"
              :key="row.id"
              role="presentation"
            >
              <button
                :id="`${testid}-row-${flatRows.indexOf(row)}`"
                role="option"
                :tabindex="-1"
                :aria-selected="flatRows.indexOf(row) === activeIdx"
                class="tgp-row tor-ring-inset"
                type="button"
                :class="{ active: flatRows.indexOf(row) === activeIdx, picked: row.field.key === modelValue }"
                :data-testid="`${testid}-field-${row.field.key}`"
                @click="pick(row)"
                @mousemove="cursorRow = row.id"
              >
                <span class="tgp-name">{{ row.field.name }}</span>
                <span
                  v-if="isRegistryGroup(row.group.key)"
                  class="tgp-key tor-mono"
                >
                  <span
                    v-if="row.field.prefix"
                    class="tgp-prefix"
                  >{{ row.field.prefix }}</span>{{ row.field.key.slice((row.field.prefix ?? '').length) }}
                </span>
                <span
                  v-if="row.field.draft"
                  class="tgp-tag"
                >draft</span>
                <span class="tgp-type">{{ row.field.kind }}</span>
              </button>
            </li>
          </template>
          <li
            v-if="flatRows.length <= 1"
            role="presentation"
          >
            <p class="tgp-note">
              No matching field.
            </p>
          </li>
        </ul>
      </div>
    </div>
  </TorPopover>
</template>

<style scoped>
.tgp {
  display: inline-flex;
}
/* ── the gallery (fix-dashboards-grouping): Favorites + Templates ── */
.tgp-gallery {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 6px 8px 4px;
  border-bottom: 1px solid var(--color-border-subtle, var(--color-border-default));
  max-height: 40%;
  overflow-y: auto;
}
.tgp-gsec {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.tgp-ghead {
  display: flex;
  align-items: center;
  gap: 5px;
  margin: 2px 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
.tgp-grow {
  display: flex;
  align-items: center;
  gap: 8px;
  height: var(--tor-filter-picker-row-h, 28px);
  padding: 0 8px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
}
.tgp-grow:hover,
.tgp-grow:focus-visible {
  background: var(--color-control-bg-hover);
}
.tgp-grow.picked {
  color: var(--color-intent-primary-text);
}
/* a picked gallery row under the pointer or in its keyboard focus reads
 * the field row's picked pair (the accent fill and the active text
 * colour), never its name's colour on the hover fill (3.91:1 in the dark
 * theme) — the muted-on-fill law, openspec fix-group-by-picker-a11y */
.tgp-grow.picked:hover,
.tgp-grow.picked:focus-visible {
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
}
.tgp-gname {
  flex: none;
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tgp-gtag {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
}
.tgp-gkey {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-muted);
  text-align: right;
}
.tgp-grow:hover .tgp-gkey,
.tgp-grow:hover .tgp-gtag,
.tgp-grow:focus-visible .tgp-gkey,
.tgp-grow:focus-visible .tgp-gtag {
  color: var(--color-text-secondary);
}
.tgp-star {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
  padding-top: 6px;
  border-top: 1px dashed var(--color-border-subtle, var(--color-border-default));
}
.tgp-starbtn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 8px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
}
.tgp-starbtn:hover,
.tgp-starbtn:focus-visible {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong, var(--color-border-default));
}
.tgp-starname {
  flex: 1;
  min-width: 0;
  height: 26px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.tgp-starsave {
  flex: none;
  height: 26px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.tgp-starsave:disabled {
  opacity: 0.5;
  cursor: default;
}
.tgp-starsave:not(:disabled):hover,
.tgp-starsave:not(:disabled):focus-visible {
  background: var(--color-control-bg-hover);
}
.tgp-starerr {
  margin: 2px 0 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-2xs);
}
.tgp-maxnote {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-1);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the trigger: the toolbar cluster grammar (one height/radius/padding
 * with every control; the ON state carries the accent pair) */
.tgp-trigger {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: var(--tor-control-h);
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tgp-trigger:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tgp-trigger.on {
  color: var(--color-intent-primary-text);
}
.tgp-value {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-xs);
}
/* S-C3 #5 (audit cluster 2, R0-a): the "None" value reads on the
 * trigger's control fill — secondary is the fill tier (L21); "unset"
 * still reads from the word + the mono face */
.tgp-value.none {
  color: var(--color-text-secondary);
  font-family: inherit;
}
.tgp-chev {
  color: var(--color-text-muted);
}
/* the popover CONTENT (S6b: TorPopover owns the surface, positioning
 * and the entrance — the unified picker's INTERNAL geometry stays:
 * the two panes, the row heights, the picker width token) */
.tgp-pop {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  /* the house "eat the padding" grammar: the margin eats the card's
   * padding and the body takes the card's PADDING box (a block box's
   * `auto` width under negative side margins). NO width here: a
   * percentage resolves against the card's content box, 24 px narrow
   * and hugging the left border (fix-group-by-picker-body-inset) */
  margin: calc(var(--tor-space-3) * -1);
}
.tgp-search {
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
.tgp-body {
  display: flex;
  gap: var(--tor-space-2);
  min-height: 0;
}
.tgp-nav {
  flex: none;
  width: var(--tor-filter-picker-nav-w);
  display: flex;
  flex-direction: column;
  gap: 1px;
  overflow-y: auto;
  max-height: var(--tor-filter-picker-max-h);
}
.tgp-navrow {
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
.tgp-navrow:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tgp-navrow.active {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.tgp-navrow.dim {
  color: var(--color-text-muted);
}
.tgp-navcount {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.tgp-navrow.active .tgp-navcount {
  color: var(--color-nav-item-text-active);
}
/* THE MUTED-ON-FILL LAW (L21: on a fill, text steps to secondary), the
 * nav's rows (openspec fix-group-by-picker-a11y, design 2): scoped
 * :not(.active) so the active row's count keeps its active text colour
 * (a hover rule appended at equal specificity flipped it under the
 * pointer); the dimmed row's LABEL read muted on its hover fill, its dim
 * rule being declared after the hover at equal specificity */
.tgp-navrow:not(.active):hover .tgp-navcount {
  color: var(--color-text-secondary);
}
.tgp-navrow.dim:hover {
  color: var(--color-text-secondary);
}
/* EVERY ROW IS ITS OWN TARGET AT TOUCH (fix-group-by-picker-body-inset):
 * the gallery's and the nav's rows are buttons with no role, so the
 * options' role floor never reaches them. A stacked row that is a
 * control takes the BOX floor under its component's own coarse rule: its
 * box is both the hit target and the visual (the grouping chip's shape),
 * never a hit inset between stacked rows (a later sibling's band eats it:
 * 33 / 38 / 28 measured). The options keep the role's floor alone. */
@media (pointer: coarse) {
  .tgp-grow,
  .tgp-navrow {
    min-height: 44px;
  }
  /* THE STAR AND ITS SAVE wear the band (tor-hit in the template; openspec
   * fix-touch-floors-rest, lot 3): the gallery is a scroller, so its last
   * line gives the band the room the clip would take: the band reaches 9 px
   * under the star's 26, the gallery padded 4 */
  .tgp-gallery:has(.tgp-star) {
    padding-bottom: 10px;
  }
}
.tgp-list {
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
.tgp-sec {
  position: sticky;
  top: 0;
  z-index: 1;
  background: var(--color-bg-overlay);
}
.tgp-sechead {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-1);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.tgp-row {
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
.tgp-row:hover,
.tgp-row.active {
  background: var(--color-control-bg-hover);
}
/* the picked dimension carries the accent pair (selection state) */
.tgp-row.picked {
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
}
.tgp-key {
  flex: none;
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tgp-prefix {
  color: var(--color-text-muted);
}
/* THE MUTED-ON-FILL LAW (L21: muted text only on the four-step surface
 * ramp; on a fill, text steps to secondary — quietness comes from weight
 * and size; openspec fix-group-by-picker-a11y, design 2): a field row's
 * quiet text (the note, the registry key's dotted prefix, the draft tag)
 * reads SECONDARY on the row's fills: the hover wash, the keyboard's
 * active row (no quarter-second wash: the cursor stays) and the picked
 * row. Measured in the dark theme: the muted tier reads 3.68:1 on the
 * active fill, secondary 4.57:1. The mark's glyph KEEPS muted (not text:
 * the 3:1 non-text law); the key inherits the row's own colour */
.tgp-row:hover .tgp-type,
.tgp-row:hover .tgp-tag,
.tgp-row:hover .tgp-prefix,
.tgp-row.active .tgp-type,
.tgp-row.active .tgp-tag,
.tgp-row.active .tgp-prefix,
.tgp-row.picked .tgp-type,
.tgp-row.picked .tgp-tag,
.tgp-row.picked .tgp-prefix {
  color: var(--color-text-secondary);
}
.tgp-name {
  flex: 1;
  min-width: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tgp-row:hover .tgp-name,
.tgp-row.active .tgp-name,
.tgp-row.picked .tgp-name {
  color: inherit;
}
.tgp-type,
.tgp-tag {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.tgp-tag {
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
}
.tgp-mark {
  color: var(--color-text-muted);
  flex: none;
}
.tgp-note {
  margin: 0;
  padding: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* THE ROW KEEPS ITS NAME (openspec fix-grouping-control-and-defect-head,
 * F7, design 5 / D6): the name was the row's shrinking item (flex: 1,
 * basis 0) and the note never shrank (flex: none), so at 390 "One flat
 * list, no groups" took the row and "No grouping" read "N…" (measured: a
 * 188px row beside the picker's nav column, the note 122, the name 22).
 * The decorations yield before the name: the name takes its words as its
 * basis, the note and the key (improve-dashboards-2's R6.2, a registry
 * path beside the name) shrink first — a weight far above the name's —
 * and clip with an ellipsis. THE WEIGHT (measured in Chromium 156 at
 * 390): flex shrink is shared in proportion to weight times basis, so at
 * 100 the name still lost half a pixel of its 76 and an ellipsis painted
 * ("No groupi…") while scrollWidth read equal to clientWidth; at 100000
 * the name's share of the step stays under a layout unit (a 64th of a
 * pixel) until the decorations are spent, and the flex algorithm's
 * frozen-minimum redistribution then lets the name shrink as before (a
 * row narrower than the name alone never overflows). Two rules; the row
 * height law (--tor-filter-picker-row-h) stays. The record's two shapes
 * (the description stacked under the name; a single column under 640)
 * each move a law: the yield is the few lines the gate asks for.
 * (openspec fix-group-by-picker-a11y, design 1: the ellipsis IS the
 * designed yield; its boundary is pinned: the clipped note stays inside
 * the row and the option's accessible name keeps its whole words.) */
.tgp-name {
  flex: 1 1 auto;
}
.tgp-type,
.tgp-key {
  flex: 0 100000 auto;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
