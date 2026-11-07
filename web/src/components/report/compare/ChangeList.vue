<script setup lang="ts">
/**
 * ChangeList (openspec add-report-v3, C4): the compare page's LEFT
 * pane — the paired-test change list over C3's rows. Tabs
 * (Changed/All/Added/Removed, counts from the whole-pairing delta),
 * rows grouped by transition in the UI grouping law's order (Newly
 * failing → Fixed → Still failing → Content changed → Added → Removed
 * → Unchanged, the unchanged group COLLAPSED by default), each row the
 * two-status cell (TreeItemIcon per side, Allure's exact atom) + name
 * + full-ID subtitle + duration delta. The delta strip (the header's
 * class filter) and the tab both live in the parent; this pane renders
 * whatever they select.
 *
 * KEYBOARD (the house standard): the tab strip is the roving-tablist
 * pattern the report view uses (arrows/Home/End roam, the moved tab
 * focuses); rows are real buttons in groups labeled by their group
 * header. The component owns NO data: rows arrive ready-made, the
 * cursor walk is the parent's (load-more rides the honest
 * showing-X-of-Y row).
 */
import { computed, nextTick, ref, watch } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon, SvgIcon, allureIcons } from '@allurereport/web-components/core'
import {
  COMPARE_TABS,
  TRANSITIONS,
  TRANSITION_ORDER,
  durationDeltaText,
  pairKey,
  pairName,
  pairSubtitle,
  tabClasses,
  tabCount,
  type CompareDeltaW,
  type ComparePairW,
  type CompareTab,
  type TransitionClass,
} from './comparePage'
import type { ResultItem } from '@/api/types'

const props = defineProps<{
  pairs: ComparePairW[]
  /** the caseId → final-attempt name index (one per side, merged) */
  names: Map<string, ResultItem>
  delta: CompareDeltaW
  /** the whole pairing's pair count (page.total — never the loaded page) */
  total: number
  tab: CompareTab
  /** the delta strip's single-class filter ('' = none) */
  classFilter: TransitionClass | ''
  selectedKey: string
  loadingMore: boolean
  hasMore: boolean
  /** a failed cursor walk (inline here — it must never replace the
   *  loaded rows with a full-page Retry; the load-more button retries) */
  moreError?: string
}>()

const emit = defineEmits<{
  'update:tab': [tab: CompareTab]
  'update:classFilter': [c: TransitionClass | '']
  select: [pair: ComparePairW]
  more: []
}>()

// --- the tabs (roving tablist, the report view's pattern) ------------------------

const tabsEl = ref<HTMLElement | null>(null)

function setTab(t: CompareTab) {
  // a tab click clears the class filter when the class does not belong
  // to the new tab — the two controls never fight over the list
  if (props.classFilter && TRANSITIONS[props.classFilter].tab !== t) {
    emit('update:classFilter', '')
  }
  emit('update:tab', t)
}

function onTabsKeydown(e: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
  e.preventDefault()
  const idx = COMPARE_TABS.findIndex((t) => t.key === props.tab)
  const move = (n: number) => (n + COMPARE_TABS.length) % COMPARE_TABS.length
  const next =
    e.key === 'ArrowLeft'
      ? move(idx - 1)
      : e.key === 'ArrowRight'
        ? move(idx + 1)
        : e.key === 'Home'
          ? 0
          : COMPARE_TABS.length - 1
  if (next === idx) return
  setTab(COMPARE_TABS[next]!.key)
  void nextTick(() => tabsEl.value?.querySelector<HTMLButtonElement>(`#cmp-tab-${COMPARE_TABS[next]!.key}`)?.focus())
}

// --- grouping ---------------------------------------------------------------------

/** the classes the current view shows: the class filter narrows to one
 * class (inside the tab the strip switched to); the tab draws the rest */
const activeClasses = computed<TransitionClass[]>(() => {
  if (props.classFilter) return [props.classFilter]
  return tabClasses(props.tab)
})

const groups = computed(() => {
  const byClass = new Map<TransitionClass, ComparePairW[]>()
  for (const p of props.pairs) {
    const list = byClass.get(p.transition) ?? []
    list.push(p)
    byClass.set(p.transition, list)
  }
  return TRANSITION_ORDER.filter((c) => activeClasses.value.includes(c) && byClass.has(c)).map((c) => ({
    key: c,
    label: TRANSITIONS[c].label,
    pairs: byClass.get(c)!,
  }))
})

/** collapsed groups (by class key) — Unchanged starts collapsed (the
 * grouping law); every group is collapsible when a class floods the
 * list */
const collapsed = ref(new Set<string>(['unchanged']))
function toggleGroup(c: string) {
  const next = new Set(collapsed.value)
  if (next.has(c)) next.delete(c)
  else next.add(c)
  collapsed.value = next
}

// a class-filter pick that lands on a collapsed group opens it — the
// strip is the user's pointer into the list, never a dead end
watch(
  () => props.classFilter,
  (c) => {
    if (c && collapsed.value.has(c)) {
      const next = new Set(collapsed.value)
      next.delete(c)
      collapsed.value = next
    }
  },
)

/** a selection that lands inside a COLLAPSED group opens it (the
 *  review's fix 4): a deep link outside the active tab arrives with a
 *  fresh tab + selectedKey in one flush — without this the row is
 *  invisible (no highlight, the pager undefined) */
watch(
  [() => props.selectedKey, () => props.tab, () => props.classFilter],
  () => {
    const p = props.pairs.find((x) => pairKey(x) === props.selectedKey)
    if (!p) return
    if (!activeClasses.value.includes(p.transition)) return
    if (collapsed.value.has(p.transition)) {
      const next = new Set(collapsed.value)
      next.delete(p.transition)
      collapsed.value = next
    }
  },
)

// --- rows --------------------------------------------------------------------------

const rowsVisible = computed(() => groups.value.flatMap((g) => (collapsed.value.has(g.key) ? [] : g.pairs)))

/** the walk order for the keyboard: the flat filtered order — a pair
 *  inside a collapsed group still selects (the selectedKey watch
 *  opens its group), so j/k never dead-ends at a fold */
const flatPairs = computed(() => groups.value.flatMap((g) => g.pairs))

/** j/k or ↑/↓ walk the list from anywhere inside it (the friction-3
 *  ask; the report reader's own law) */
function onBodyKeydown(e: KeyboardEvent) {
  const fwd = e.key === 'j' || e.key === 'ArrowDown'
  const back = e.key === 'k' || e.key === 'ArrowUp'
  if (!fwd && !back) return
  if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return
  const list = flatPairs.value
  if (!list.length) return
  e.preventDefault()
  const idx = list.findIndex((p) => pairKey(p) === props.selectedKey)
  const next = fwd ? (idx < 0 ? 0 : Math.min(idx + 1, list.length - 1)) : idx < 0 ? list.length - 1 : Math.max(idx - 1, 0)
  if (next !== idx) emit('select', list[next]!)
}

function durationDelta(p: ComparePairW): string {
  return durationDeltaText(p.base?.duration, p.current?.duration)
}

function durationTitle(p: ComparePairW): string {
  const b = p.base ? `base ${Math.round(p.base.duration)}ms` : 'not in the base run'
  const c = p.current ? `current ${Math.round(p.current.duration)}ms` : 'not in the current run'
  return `${b} → ${c}`
}

/** the two-status cell's screen text: "failed → passed" (color never
 * alone — the icons carry hue, this carries meaning) */
function statusTitle(p: ComparePairW): string {
  const b = p.base?.status ?? 'absent'
  const c = p.current?.status ?? 'absent'
  return `base ${b} → current ${c} (${TRANSITIONS[p.transition].label})`
}

function select(p: ComparePairW) {
  emit('select', p)
}
</script>

<template>
  <div
    class="clist"
    data-testid="compare-change-list"
  >
    <div
      ref="tabsEl"
      class="clist-tabs"
      role="tablist"
      aria-label="Change list views"
      @keydown="onTabsKeydown"
    >
      <button
        v-for="t in COMPARE_TABS"
        :id="`cmp-tab-${t.key}`"
        :key="t.key"
        type="button"
        class="clist-tab"
        role="tab"
        :aria-selected="tab === t.key"
        :tabindex="tab === t.key ? 0 : -1"
        :data-testid="`cmp-tab-${t.key}`"
        @click="setTab(t.key)"
      >
        <span class="clist-tab-label">{{ t.label }}</span>
        <span
          class="clist-tab-count tor-nums"
          :data-testid="`cmp-tab-count-${t.key}`"
        >{{ tabCount(t.key, delta, total) }}</span>
      </button>
    </div>

    <div
      class="clist-body"
      role="tabpanel"
      :aria-labelledby="`cmp-tab-${tab}`"
      @keydown="onBodyKeydown"
    >
      <p
        v-if="!groups.length"
        class="clist-empty"
        data-testid="cmp-list-empty"
      >
        {{ classFilter
          ? `No ${TRANSITIONS[classFilter].label.toLowerCase()} pairs in this view.`
          : tab === 'changed'
            ? 'No transitions against the base: every shared case held its status and content.'
            : 'No pairs in this view.' }}
      </p>

      <section
        v-for="g in groups"
        :key="g.key"
        class="clist-group"
        :aria-label="`${g.label} pairs`"
      >
        <button
          type="button"
          class="clist-ghead"
          :aria-expanded="!collapsed.has(g.key)"
          :data-testid="`cmp-group-${g.key}`"
          @click="toggleGroup(g.key)"
        >
          <span class="clist-gchev"><PreactIsland
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 'xs' }"
          /></span>
          <span class="clist-glabel">{{ g.label }}</span>
          <span class="clist-gcount tor-nums">{{ g.pairs.length }}</span>
        </button>
        <ul
          v-if="!collapsed.has(g.key)"
          class="clist-rows"
        >
          <li
            v-for="p in g.pairs"
            :key="pairKey(p)"
          >
            <button
              type="button"
              class="clist-row"
              :class="{ selected: selectedKey === pairKey(p) }"
              :data-testid="`cmp-pair-${pairKey(p)}`"
              :data-transition="p.transition"
              @click="select(p)"
            >
              <span
                class="clist-status"
                :title="statusTitle(p)"
                :aria-label="statusTitle(p)"
                role="img"
              >
                <PreactIsland
                  v-if="p.base"
                  class="clist-sicon base"
                  :comp="TreeItemIcon"
                  :island-props="{ status: p.base.status }"
                />
                <PreactIsland
                  v-else
                  class="clist-snone"
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineGeneralMinusCircle, size: 'xs' }"
                />
                <PreactIsland
                  v-if="p.current"
                  class="clist-sicon"
                  :comp="TreeItemIcon"
                  :island-props="{ status: p.current.status }"
                />
                <PreactIsland
                  v-else
                  class="clist-snone"
                  :comp="SvgIcon"
                  :island-props="{ id: allureIcons.lineGeneralMinusCircle, size: 'xs' }"
                />
              </span>
              <span class="clist-main">
                <span class="clist-name">{{ pairName(p, names) }}</span>
                <span
                  v-if="pairSubtitle(p, names)"
                  class="clist-sub tor-mono"
                  :title="pairSubtitle(p, names)"
                >{{ pairSubtitle(p, names) }}</span>
              </span>
              <span
                v-if="durationDelta(p)"
                class="clist-delta tor-nums"
                :title="durationTitle(p)"
              >{{ durationDelta(p) }}</span>
            </button>
          </li>
        </ul>
      </section>

      <!-- the honest pager row: never silent truncation; a failed cursor
           walk surfaces INLINE (rows stay; the button retries) -->
      <div
        v-if="hasMore"
        class="clist-more"
        data-testid="cmp-list-more-row"
      >
        <span class="clist-more-info">
          <span class="tor-nums">showing {{ pairs.length }} of {{ total }} pairs</span>
          <span
            v-if="moreError"
            class="clist-more-err"
            role="alert"
            data-testid="cmp-more-error"
          >{{ moreError }}</span>
        </span>
        <button
          type="button"
          class="clist-more-btn"
          :disabled="loadingMore"
          data-testid="cmp-list-more"
          @click="emit('more')"
        >
          {{ loadingMore ? 'loading…' : moreError ? 'retry' : 'load more' }}
        </button>
      </div>
      <p
        v-else-if="pairs.length"
        class="clist-done tor-nums"
      >
        {{ rowsVisible.length }} of {{ total }} pairs shown
      </p>
    </div>
  </div>
</template>

<style scoped>
.clist {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  height: 100%;
}
/* the tab strip: the report view's rp-pane-tab vocabulary */
.clist-tabs {
  flex: none;
  display: flex;
  gap: 2px;
  padding: 0 var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}
.clist-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 10px;
  border: 0;
  border-bottom: 2px solid transparent;
  background: none;
  font: inherit;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.clist-tab:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.clist-tab[aria-selected='true'] {
  color: var(--color-text-primary);
  font-weight: 600;
  border-bottom-color: var(--color-intent-primary-bg);
}
.clist-tab:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.clist-tab-count {
  min-width: 16px;
  padding: 0 5px;
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  border: 1px solid var(--tor-chip-border);
  color: var(--color-text-secondary);
  font-size: 11px;
  line-height: 16px;
  text-align: center;
}

.clist-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: var(--tor-space-1) 0 var(--tor-space-3);
}
.clist-empty {
  margin: var(--tor-space-4) var(--tor-space-3);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}

/* groups: header rows in the quiet uppercase vocabulary */
.clist-ghead {
  position: sticky;
  top: 0;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  padding: 5px var(--tor-space-3) 5px var(--tor-space-2);
  border: 0;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
  text-align: left;
  cursor: pointer;
}
.clist-ghead:hover {
  color: var(--color-text-primary);
}
.clist-ghead:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.clist-gchev {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text-muted);
}
.clist-gchev :deep(.preact-island),
.clist-gchev :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.clist-ghead[aria-expanded='false'] .clist-gchev :deep(svg) {
  transform: rotate(-90deg);
}
@media (prefers-reduced-motion: reduce) {
  .clist-gchev :deep(svg) {
    transition: none;
  }
}
.clist-glabel {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.clist-gcount {
  flex: none;
  color: var(--color-text-secondary);
}

/* rows: the TreeNodeRow anatomy (36px, no dividers, band selection) */
.clist-rows {
  list-style: none;
  margin: 0;
  padding: 0;
}
.clist-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-height: 36px;
  padding: 3px var(--tor-space-3) 3px var(--tor-space-2);
  border: 0;
  background: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.clist-row:hover {
  background: var(--color-row-bg-hover);
}
.clist-row.selected {
  background: var(--tor-row-selected);
  box-shadow: inset 0 0 0 1.5px var(--color-accent-border);
}
.clist-row.selected .clist-name {
  font-weight: 600;
}
.clist-row:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}

/* the two-status cell: base icon, current icon (a missing side is the
 * honest em dash, never a fake status) */
.clist-status {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  width: 38px;
  justify-content: center;
}
.clist-sicon {
  display: inline-flex;
}
.clist-sicon.base {
  opacity: 0.55;
}
.clist-status :deep(.preact-island),
.clist-status :deep(svg) {
  display: inline-flex;
}
.clist-snone {
  color: var(--color-text-muted);
}
.clist-snone :deep(.preact-island),
.clist-snone :deep(svg) {
  display: inline-flex;
}

.clist-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
.clist-name {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.clist-sub {
  font-size: 11px;
  line-height: 1.25;
  color: var(--color-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.clist-delta {
  flex: none;
  font-size: 12px;
  color: var(--color-text-muted);
  min-width: 40px;
  text-align: right;
}

/* the pager row */
.clist-more {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.clist-more-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}
.clist-more-err {
  color: var(--color-status-failed-text);
  overflow-wrap: anywhere;
}
.clist-more-btn {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  padding: 1px 10px;
  cursor: pointer;
}
.clist-more-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.clist-more-btn:disabled {
  opacity: 0.6;
  cursor: default;
}
.clist-more-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.clist-done {
  margin: var(--tor-space-2) var(--tor-space-3) 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
