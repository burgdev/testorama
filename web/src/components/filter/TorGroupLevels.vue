<script setup lang="ts">
/**
 * TorGroupLevels (improve-dashboards design 1; the design-system delta
 * "Grouping levels are one primitive"): the Group by control as a ROW OF
 * LEVEL CHIPS — up to three ordered levels (`?group_by=a,b,c`; level 1
 * is the outer group), each chip re-picking its own level through
 * TorGroupByPicker, `+` adding one, `x` removing one. Every surface that
 * groups test runs by a dimension (the board's filter bar, the Test runs
 * list) renders its grouping through THIS one primitive, in its
 * TorFilterBar quick slot.
 *
 * THE ANATOMY: the `rows` glyph and the word, the level chips joined by
 * a muted `›` (aria-hidden), then `+`, always rendered (below three
 * "Add a grouping level"; at three "Grouping gallery": the `+` picker
 * then offers the gallery and the star alone, no dimension row — a
 * fourth level is the server's refusal). A chip is a 24px token
 * (--tor-filter-token-h, the control radius) holding TWO SIBLING
 * buttons, never nested (web-ui-defects M8): the pick button reading the
 * dimension's label in mono, and an `x` ("Remove level <name>"). Zero
 * levels: one chip reading "None", no `x` (dropped at the compact
 * tier, as the single picker did).
 *
 * THE TWO PICKERS: a chip's picker is `mode="replace"` — dimensions
 * only; its pick swaps that level, its "No grouping" row removes the
 * level. The `+` picker is `mode="add"` — alone carrying the gallery
 * (Favorites, Recent, Templates) and the star: a dimension APPENDS (a
 * dimension appears once: one already in the list moves to the new
 * position — the pointer's reorder), a gallery pick or a star REPLACES
 * the whole level list (a star is a list), and its "No grouping" row
 * CLEARS every level (fix-dashboards-band-row, ruling A2: the empty
 * grammar; the host's write law does the rest — a board drops the key or
 * writes it empty, the Test runs list writes its own URL).
 *
 * THE KEYBOARD: Alt+Left/Right on a focused chip moves it (the tab
 * strip's reorder grammar); no drag — a 24px token that opens a popover
 * and carries a remove button cannot take a third gesture without
 * mis-fires, and the pointer reorders by re-picking.
 *
 * QUICK CHIPS: the viewer's starred groupings (the grouping presets
 * marked favorite, this surface's own context) after the levels, at
 * --tor-filter-quick-h, at most three by position then name, from 1024
 * up, one click, the active one aria-pressed; below 1024 the gallery
 * only. A chip press REPLACES the whole list.
 *
 * RECENT: every value that becomes active here (a pick, a preset, a
 * quick chip or a URL — the host owns the URL, this control watches its
 * own value) is written to the account preference `grouping_recent`
 * (composables/useGroupingRecent), the picker's Recent section.
 *
 * The URL state is the HOST's: this control emits the whole grammar
 * ('' = no levels); it never reads or writes the route.
 *
 * A HOST VOCABULARY (openspec unify-defects-runs-look, design 5, Q2): a
 * surface whose dimensions are not run dimensions (Defects: Status,
 * Category, Test case) passes them as `groups` (a `PickerGroup[]`) and its
 * own ceiling as `maxLevels` (default MAX_GROUP_LEVELS, 3). On a host
 * vocabulary the control reads no run registry: the pickers list the
 * dimensions and "No grouping" alone (no Favorites, Recent or Templates),
 * the add button renders only UNDER the ceiling (no gallery at it), no
 * grouping preset is fetched and no `grouping_recent` entry is written
 * (those are run groupings'). THE COMPACT TIER on a host vocabulary keeps
 * its None chip and drops the add button's word alone ("Group by: [None]
 * [+]": the value stays visible in a narrow pane). No caller's default
 * moves: with `groups` absent the control is what it was.
 *
 * THE 44px FLOOR (openspec fix-grouping-control-and-defect-head, design
 * 1; the fix-forward of unify-defects-runs-look): under a coarse pointer
 * the pick, the x and the add stand in boxes of at least 44 by 44, and
 * the chip's own box takes the floor with them, BY THIS PRIMITIVE'S OWN
 * RULE on every host (never a host's copy: the fix round's R2 lived in
 * the registry's scoped style and only the registry got it). The floor
 * is the BOX where a host's row gives no band of its own (Cases, Test
 * runs, the dashboards: their chip and add stood 24). A host whose row
 * already gives a 44px band round a control-height line (the registry's
 * strip) passes `band`: there the chip takes the floor too, filling the
 * row's band (the owner's look-similar), and only the add keeps the
 * host's height (its .tor-hit band gives the 44 by 44 reach).
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { loadFieldRegistries, type FieldRegistries, type FilterContext, type PickerGroup } from '@/lib/filterContexts'
import {
  MAX_GROUP_LEVELS,
  appendLevel,
  dimLabel,
  groupDims,
  moveLevel,
  parseLevels,
  removeLevel,
  serializeLevels,
} from '@/lib/groupDims'
import { fetchGroupingPresets, type GroupingPreset } from '@/lib/groupingPresets'
import { useViewport } from '@/lib/viewport'
import { useGroupingRecent } from '@/composables/useGroupingRecent'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorGroupByPicker from './TorGroupByPicker.vue'

const props = withDefaults(
  defineProps<{
    /** the whole grouping: the `?group_by=` grammar ('' = no levels) */
    modelValue: string
    /** the filter context whose registries drive the vocabulary */
    context?: FilterContext
    project?: string
    testid?: string
    /** compact tier: the "None" chip drops (the glyph and the word stay) */
    compact?: boolean
    /** the word before the chips */
    word?: string
    /** starred groupings as quick chips after the levels (1024 up) */
    quickChips?: boolean
    /** the HOST'S dimension vocabulary (Defects, Cases); absent, the
     *  context's run dimensions (`groupDims`) */
    groups?: PickerGroup[]
    /** the surface's ceiling (default MAX_GROUP_LEVELS) */
    maxLevels?: number
    /** the host's row already gives the 44px coarse band round a
     *  control-height line (the registry's strip): under a coarse pointer
     *  the chip takes the floor too (it fills the band) and only the add
     *  keeps the host's height (off: every box takes it, the floor's law) */
    band?: boolean
  }>(),
  {
    context: 'testruns',
    project: '',
    testid: 'group-levels',
    compact: false,
    word: 'Group by:',
    quickChips: true,
    groups: undefined,
    maxLevels: MAX_GROUP_LEVELS,
    band: false,
  },
)
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

// ── the registries: the dimension labels ───────────────────────────────
const registries = ref<FieldRegistries>({ labelKinds: [], propertyKeys: [] })
/** a host vocabulary reads no run registry, no preset, no Recent */
const hostVocab = computed(() => props.groups !== undefined)
const dims = computed<PickerGroup[]>(() => props.groups ?? groupDims(props.context, registries.value))
onMounted(async () => {
  if (!props.project || hostVocab.value) return
  try {
    registries.value = await loadFieldRegistries(props.project)
  } catch {
    registries.value = { labelKinds: [], propertyKeys: [] }
  }
})

// ── the levels ──────────────────────────────────────────────────────────
const levels = computed<string[]>(() => parseLevels(props.modelValue))
const atMax = computed(() => levels.value.length >= props.maxLevels)
const dimName = (key: string): string => dimLabel(dims.value, key)

/** the write answers whether its grammar CHANGES the levels (openspec
 *  fix-grouping-control-and-defect-head, N1: `serializeLevels(next)`
 *  against the levels as they stand) — a re-pick that leaves them alone
 *  (a used dimension moved to its own slot, a level re-picked as itself)
 *  emits the grammar held and answers false; its clear on entry stays
 *  (a pending index from a write the host refused dies at the next write) */
function write(next: string[]): boolean {
  refocusIdx = null // a pending index from a write the host refused dies at the next write
  const value = serializeLevels(next)
  const changed = value !== serializeLevels(levels.value)
  emit('update:modelValue', value)
  return changed
}

/** a chip's picker: a dimension takes this level — the count NEVER
 *  changes (a pick replaces, it never adds: at three levels a fourth
 *  chip would stand over a list the server refuses, "at most 3 group_by
 *  keys"). A dimension already in the list MOVES to the picked slot
 *  (design 1's letter — the levels between its old and new slots
 *  shifting to fill; at two levels that is a swap, at three [a, b, c]
 *  with the third chip picking `a` reads [b, c, a]; the code review's
 *  F16). A FRESH dimension replaces the slot in place (the re-check's
 *  N1: the F16 rewrite filtered nothing out for a fresh pick and
 *  spliced it IN, one level becoming two, three becoming four).
 *  "No grouping" removes the level. */
/** THE REPLACE COMMIT'S FOCUS (the UI pre-review's F2): a replace
 *  commit re-renders the levels list, so the picker's own trigger is a
 *  DEAD node and its focus return drops to body (the add path's trigger
 *  survives and holds — its return works). The chip's re-picked pick
 *  button is the focus's home: same chip when it survives, the last
 *  chip when a removal shrank the list, the add button at None. The
 *  focus lands AFTER the levels change (the move's own pattern below):
 *  a route-driven host (Cases: `?view=tree`) re-renders a tick LATER
 *  than the emit, and at its ceiling its add button mounts only then.
 *
 * THE ARMING LAW (N1, openspec fix-grouping-control-and-defect-head): each
 *  return is ARMED only by a write that changes the levels and DISARMED
 *  once it fires. An unchanged re-pick never fires the `levels` watch, so
 *  an index armed by it would wait for a change the control did not
 *  write (a Back navigation) and pull the focus to a chip. */
let refocusIdx: number | null = null
function refocusChip(i: number, changed: boolean) {
  if (changed) refocusIdx = i
}
watch(levels, async () => {
  if (refocusIdx === null) return
  const i = refocusIdx
  refocusIdx = null
  await nextTick()
  const root = document.querySelector<HTMLElement>(`[data-testid="${props.testid}"]`)
  const at = (idx: number) => root?.querySelector<HTMLElement>(`[data-testid="${props.testid}-${idx}"]`)
  const add = root?.querySelector<HTMLElement>(`[data-testid="${props.testid}-add"]`)
  ;(at(i) ?? at(i - 1) ?? add ?? root)?.focus()
})

function onChipPick(i: number, value: string, source: 'dimension' | 'none' | 'gallery') {
  if (source === 'dimension') {
    let changed: boolean
    if (levels.value.includes(value)) {
      const rest = levels.value.filter((l) => l !== value) // a USED dimension moves (F16)
      rest.splice(Math.min(i, rest.length), 0, value)
      changed = write(rest)
    } else {
      const next = [...levels.value]
      next[i] = value // a FRESH dimension replaces the slot: the count unchanged
      changed = write(next)
    }
    refocusChip(i, changed) // N1: armed only when the write changed the levels
  } else if (source === 'none') {
    refocusChip(i - 1, write(removeLevel(levels.value, i))) // the level is gone: the chip before it, or the add at None
  }
}

/** the `+` picker: a dimension appends (or moves); the gallery replaces
 *  the whole list; "No grouping" clears every level — the row's own
 *  words ("One flat list, no groups"): the EMPTY grammar
 *  (serializeLevels([])), whatever the count (the chip picker's none
 *  row removes ONE level; this one is the add picker's, and a level
 *  list is all or nothing here). The host's write law does the rest
 *  (DashboardFilterBar's setGroupBy drops or empties the key; the
 *  builder's panel maps '' to no groupBy). */
function onAdd(value: string, source: 'dimension' | 'none' | 'gallery') {
  if (source === 'dimension') {
    // the surface's ceiling: a dimension already listed MOVES to the end,
    // a fresh one appends only under the ceiling (appendLevel refuses a
    // fourth; a host ceiling under three refuses sooner)
    const rest = levels.value.filter((l) => l !== value)
    if (rest.length >= props.maxLevels) return
    const next = appendLevel(levels.value, value)
    const changed = write(next)
    // THE CEILING'S FOCUS (openspec fix-grouping-control-and-defect-head,
    // F3b): on a host vocabulary the add button leaves at the ceiling, so
    // the picker's own return hits a dead node (the focus fell to body:
    // the registry's third level, Cases' only add). The return goes to the
    // NEW chip's pick (the last index: a fresh append's, or the slot a
    // moved dimension took), armed by the write and landed by the watcher
    if (hostVocab.value && next.length >= props.maxLevels) refocusChip(next.length - 1, changed)
  }
  else if (source === 'gallery') write(parseLevels(value))
  else write([])
}

/** the x: the level leaves (a level always leaves: the write changed the
 *  levels) and the focus returns to the chip NOW AT the removed slot (the
 *  one that slid into it), else the chip before it, else the add button
 *  (openspec fix-grouping-control-and-defect-head, F3a, D3) — the
 *  watcher's own chain `at(i) ?? at(i - 1) ?? add ?? root` */
function remove(i: number) {
  refocusChip(i, write(removeLevel(levels.value, i)))
}

/** Alt+Left/Right: the focused chip moves; focus follows the MOVED level
 *  once the host has written the new order (the URL write is async, so
 *  the focus lands after the levels change, by the level's own name) */
let focusLevel = ''
function move(i: number, delta: -1 | 1) {
  const to = i + delta
  if (to < 0 || to >= levels.value.length) return
  write(moveLevel(levels.value, i, to))
  focusLevel = levels.value[i]!
}
watch(levels, async () => {
  if (!focusLevel) return
  const target = focusLevel
  focusLevel = ''
  await nextTick()
  // (found by property, not by an escaped selector: level keys are the
  // registry's, and no CSS.escape dependency rides a focus hop)
  const root = document.querySelector<HTMLElement>(`[data-testid="${props.testid}"]`)
  const button = root && [...root.querySelectorAll<HTMLElement>('[data-level]')].find((el) => el.dataset.level === target)
  button?.focus()
})

// ── RECENT: every value that becomes active here is remembered ─────────
const recent = useGroupingRecent(() => props.project)
watch(
  () => props.modelValue,
  (v) => {
    // Recent is a RUN grouping's memory: a host vocabulary writes none
    if (!hostVocab.value) recent.remember(v)
  },
  { immediate: true },
)

// ── the starred quick chips (1024 up; at most three by position then name)
const presets = ref<GroupingPreset[]>([])
onMounted(async () => {
  if (!props.project || hostVocab.value) return
  try {
    const ctx = props.context === 'dashboard' ? 'dashboard' : 'testruns'
    const list = await fetchGroupingPresets(props.project, ctx)
    presets.value = Array.isArray(list) ? list : [] // a malformed answer degrades to no chips
  } catch {
    presets.value = [] // the gallery still carries them inside the picker
  }
})
const starred = computed<GroupingPreset[]>(() =>
  presets.value
    .filter((p) => p.favorite)
    .sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
    .slice(0, 3),
)
const { wide } = useViewport()
const showQuick = computed(() => props.quickChips && wide.value && starred.value.length > 0)

/** the control's accessible name — the anatomy's copy law: "Group by:
 *  None" at zero levels, "Group by: verdict › env.os" otherwise */
const accessibleName = computed(() =>
  levels.value.length ? `${props.word} ${levels.value.map(dimName).join(' › ')}` : `${props.word} None`,
)

function applyQuick(p: GroupingPreset) {
  write(parseLevels(p.groupBy))
}
</script>

<template>
  <div
    class="tgl"
    :class="{ 'tgl-band': band }"
    role="group"
    :aria-label="accessibleName"
    :data-testid="testid"
  >
    <TorIcon
      name="rows"
      :size="14"
      class="tgl-glyph"
    />
    <span class="tgl-word">{{ word }}</span>

    <!-- zero levels: one chip reading "None", no x (the compact tier drops
         it) — the anatomy's copy law: the control reads "Group by: None" -->
    <span
      v-if="!levels.length && (!compact || hostVocab)"
      class="tgl-chip tgl-none"
      data-testid="group-levels-none"
    >None</span>

    <!-- THE LEVEL CHIPS: a 24px token holding two SIBLING buttons (never
         nested) — the pick (this level's picker, replace mode) and the x.
         One flex item per level, its leading `›` INSIDE it: the separator
         and its chip wrap together, so a wrapped row never ends in a
         dangling separator (the re-check's N4 at 390) -->
    <span
      v-for="(level, i) in levels"
      :key="level"
      class="tgl-level"
    >
      <span
        v-if="i > 0"
        class="tgl-sep"
        aria-hidden="true"
      >›</span>
      <span
        class="tgl-chip"
        :data-testid="`${testid}-chip-${i}`"
      >
        <TorGroupByPicker
          :model-value="level"
          mode="replace"
          :context="context"
          :project="project"
          :groups="groups"
          :testid="`${testid}-${i}`"
          @apply="(v: string, s: 'dimension' | 'none' | 'gallery') => onChipPick(i, v, s)"
        >
          <template #trigger="{ props: tp }">
            <button
              v-bind="tp"
              type="button"
              class="tgl-pick tor-mono tor-hit"
              :class="{ 'tor-ring-inset': band }"
              :data-testid="`${testid}-${i}`"
              :data-level="level"
              :aria-label="`Level ${i + 1}: ${dimName(level)}`"
              :title="`${dimName(level)} (Alt+Left/Right moves the level)`"
              @keydown.alt.left.prevent="move(i, -1)"
              @keydown.alt.right.prevent="move(i, 1)"
            ><span class="tgl-pick-text">{{ dimName(level) }}</span></button>
          </template>
        </TorGroupByPicker>
        <button
          type="button"
          class="tgl-x tor-hit"
          :class="{ 'tor-ring-inset': band }"
          :aria-label="`Remove level ${dimName(level)}`"
          :data-testid="`${testid}-remove-${i}`"
          @click="remove(i)"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </span>
    </span>

    <!-- THE ADD PICKER: always rendered; at three levels it is the
         gallery's door ("Grouping gallery": the saved groupings and the
         star, no dimension row) -->
    <TorGroupByPicker
      v-if="!hostVocab || !atMax"
      :model-value="''"
      mode="add"
      :levels="levels"
      :at-max="atMax"
      :context="context"
      :project="project"
      :groups="groups"
      :testid="`${testid}-add`"
      @apply="onAdd"
    >
      <template #trigger="{ props: tp }">
        <button
          v-bind="tp"
          type="button"
          class="tgl-add tor-hit"
          :aria-label="atMax ? 'Grouping gallery' : 'Add a grouping level'"
          :title="atMax ? 'Grouping gallery' : 'Add a grouping level'"
          :data-testid="`${testid}-add`"
        >
          <TorIcon
            name="plus"
            :size="12"
          />
          <!-- the word drops at the compact tier (as the None chip does):
               the accessible name keeps it; the phone spent 153 px of a
               364 px row on it and crushed the chips (the UI review's F6) -->
          <span
            v-if="!compact"
            class="tgl-addword"
          >{{ atMax ? 'Grouping gallery' : 'Add a grouping level' }}</span>
        </button>
      </template>
    </TorGroupByPicker>

    <!-- THE QUICK CHIPS: starred groupings, one click, the active one
         pressed (1024 up; below, the picker's gallery carries them) -->
    <template v-if="showQuick">
      <span
        class="tgl-sep tgl-sep-quick"
        aria-hidden="true"
      />
      <button
        v-for="p in starred"
        :key="p.id"
        type="button"
        class="tgl-quick"
        :aria-pressed="p.groupBy === modelValue"
        :class="{ pressed: p.groupBy === modelValue }"
        :title="p.groupBy"
        :data-testid="`${testid}-quick-${p.id}`"
        @click="applyQuick(p)"
      >{{ p.name }}</button>
    </template>
  </div>
</template>

<style scoped>
/* the row: the glyph, the word, the chips joined by a muted `›`, the
   add button, the quick chips — the filter bar's own gap */
.tgl {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  row-gap: var(--tor-space-1);
  gap: var(--tor-space-1-5);
  min-width: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.tgl-glyph {
  flex: none;
  color: var(--color-text-muted);
}
.tgl-word {
  flex: none;
}
.tgl-sep {
  flex: none;
  color: var(--color-text-muted);
}
/* one level = one flex item (its `›` and its chip): a flex item never
   splits across the wrapped rows, so the separator always travels with
   the chip it introduces (the re-check's N4). No clip here either: the
   chip's .tor-hit floor reaches past this box */
.tgl-level {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: var(--tor-space-1-5);
}
/* the level chip: the filter geometry's 24px token, the control radius
   (DESIGN.md "Typography & spacing", the filter geometry). NO overflow
   clip on the chip (the code review's F10): the shared .tor-hit
   extension reaches 22px past the 24px token at a coarse pointer and a
   clipping chip cut it back; the buttons carry the corner radii and
   their own text clipping instead */
.tgl-chip {
  display: inline-flex;
  flex: none;
  align-items: center;
  height: var(--tor-filter-token-h);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
}
.tgl-none {
  padding: 0 var(--tor-space-2);
  color: var(--color-text-secondary);
  font-family: inherit;
}
.tgl-pick {
  display: inline-flex;
  align-items: center;
  height: 100%;
  min-width: 0;
  /* the chip's left corners (the token itself — the lint's radius law) */
  border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  max-width: 200px;
  padding: 0 var(--tor-space-2);
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  cursor: pointer;
}
/* the pick's ellipsis lives on its label, NEVER on the button: a clipping
   button cuts its own .tor-hit ::before back to its 22px box (the fix
   round's re-check at a coarse pointer: a tap 8px above the pick landed
   on the filter bar) */
.tgl-pick-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tgl-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  width: 20px;
  border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  border: 0;
  border-left: 1px solid var(--color-border-subtle);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.tgl-pick:focus-visible {
  background: var(--color-control-bg-hover);
}
.tgl-x:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
@media (hover: hover) {
  .tgl-pick:hover {
    background: var(--color-control-bg-hover);
  }
  .tgl-x:hover {
    background: var(--color-control-bg-hover);
    color: var(--color-text-primary);
  }
}
/* the add button: the token's height, a dashed border (the "add" grammar
   of the bar's + Filter) */
.tgl-add {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: var(--tor-filter-token-h);
  padding: 0 var(--tor-space-2);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  cursor: pointer;
}
.tgl-add:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
@media (hover: hover) {
  .tgl-add:hover {
    background: var(--color-control-bg-hover);
    color: var(--color-text-primary);
  }
}
/* THE FLOOR (unify-defects-runs-anatomy's fix round, zone R: P13 names the
 * Group by trigger; the 44px touch floor is a law for every control) IS
 * THE PRIMITIVE'S OWN BOX (openspec fix-grouping-control-and-defect-head,
 * design 1): under a coarse pointer the add, the chip and the two buttons
 * stand in boxes of at least 44 by 44, on EVERY host. The add first (the
 * compact trigger is its 12px glyph alone: 30 wide and 24 tall without it),
 * then the chip's painted box (nothing a chip contains paints outside it:
 * the fix round's measured 36 was the shared .tor-hit band, as wide as a
 * 20px x, eaten by the row below), then the fix round's R2 rule verbatim
 * (the pick and the x as 44px boxes: the band alone measured 39-42), its
 * selectors riding .tor-hit so the mutant that drops the class keeps its
 * bite. A host whose row already gives the band passes `band`: the band
 * rule, one class over the block's own, hands the ADD's height back to
 * the host's rules alone (a min-height beats a host's height at any
 * specificity: CSS alone cannot let a host's band win); the chip keeps
 * the floor, filling the band, and the pick and the x sit inside it */
@media (pointer: coarse) {
  .tgl-add {
    min-width: 44px;
    min-height: 44px;
  }
  .tgl-chip {
    min-height: 44px;
  }
  .tgl-pick.tor-hit,
  .tgl-x.tor-hit {
    min-width: 44px;
    min-height: 44px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  .tgl-band .tgl-add {
    min-height: 0;
  }
  /* THE PAINT STAYS INSIDE THE CHIP'S BORDER (fix-grouping-control-and-defect-head
   * G1, the opus UI review): the buttons' 44px boxes equal the chip's
   * border box, so their hover and focus fill would cover its 1px border.
   * The box stays (the reach); the PAINT is trimmed top and bottom by the
   * chip's border: a transparent block border eaten by `background-clip:
   * padding-box`. The x's seam is a 1px gradient layer in the trimmed box,
   * never a border-left (a border paints the box's full 44) */
  .tgl-pick.tor-hit,
  .tgl-x.tor-hit {
    border-block: 1px solid transparent;
    background-clip: padding-box;
  }
  .tgl-x.tor-hit {
    border-left: 0;
    background-image: linear-gradient(var(--color-border-subtle), var(--color-border-subtle));
    background-repeat: no-repeat;
    background-size: 1px 100%;
    background-position: left top;
  }
}
.tgl-addword {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the starred quick chips: the filter geometry's quick height, the
   pressed state carrying the accent pair (the bar's active chip) */
.tgl-sep-quick {
  margin: 0 var(--tor-space-1);
}
.tgl-quick {
  display: inline-flex;
  align-items: center;
  height: var(--tor-filter-quick-h);
  max-width: 200px;
  padding: 0 var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  cursor: pointer;
}
.tgl-quick:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
@media (hover: hover) {
  .tgl-quick:hover {
    background: var(--color-control-bg-hover);
    color: var(--color-text-primary);
  }
}
.tgl-quick.pressed {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
</style>
