<script setup lang="ts">
/**
 * DashboardTabs (add-dashboard-refactoring §2.2, slice B): the quick
 * access strip — the tabs ARE the quick access (the effective tab order
 * from the dashboards store), one router-driven anchor per board.
 *
 * A11y contract (the design's tablist spec): role=tablist/tab,
 * aria-selected on the active board, a roving tabindex, arrow keys move
 * between tabs and Enter opens; Alt+ArrowLeft/Right REORDERS the
 * focused tab (persisting to the caller's tab list). Middle-click and
 * cmd-click open new tabs (plain anchors with real hrefs; the click
 * handler only intercepts plain left clicks for router navigation).
 * THE TABLIST OWNS TABS ONLY (fix-dashboards-tabs-a11y R1/R2): the strip
 * row carries no role; the scroller (a div) holds the tablist — the
 * APG's anchor-tabs shape, ul[role=tablist] > li[role=presentation] >
 * a[role=tab], `display: contents` so its tabs are the scroller's flex
 * items — and the right cluster is the scroller's sibling, outside it.
 * The active tab's ⋯ renders outside the tablist too, as its sibling,
 * placed after its tab by flex `order` (its box unchanged); a tablist
 * may own tabs and nothing else (axe aria-required-children).
 *
 * Marks: the DEFAULT board carries a muted home glyph and always leads;
 * personal boards carry a "me" person glyph (a glyph, never a hue).
 * Overflow: tabs beyond the measured strip width collapse into the
 * More popover (searchable, sections Pinned/Project/Personal, a pin
 * toggle per row, the active board's Publish / Copy verbs when it has
 * no tab of its own, and the New dashboard + Manage footer). The tab
 * context menu (right-click, or the ⋯ on the active tab) carries Set
 * as my default / Set as project default (maintainers) / Unpin /
 * Duplicate / Publish / Copy / Copy link / Open fullscreen (SLICE D:
 * the standalone board view ships — the item navigates to ?nav=0).
 *
 * Active tab law (DESIGN.md): --color-nav-item-text-active text, weight
 * 600, and a 2px FULL underline in --color-intent-primary-bg — a full
 * underline, never a side stripe (the ban).
 *
 * SLICE D (§5.1): the right cluster carries the ⟳ refresh control
 * (Off / 30s / 1m / 5m / On run finish — the choice rides ?refresh= so
 * a cadence is shareable; the doc's auto-refresh default is the
 * fallback) and the ⛶ fullscreen button (→ ?nav=0, filters preserved).
 *
 * THE MORE POPOVER'S ENGINE is TorPopover (law L38,
 * fix-a11y-floors-and-popovers): a `dialog` named "More dashboards",
 * the trigger's visible "More N" and the testids unchanged. Through the
 * primitive it answers the keyboard as every popover does (Escape
 * returns to the trigger, Tab in from the trigger and out past the
 * footer, a widget's ⋯ trigger taking focus closes it: one popover at a
 * time). The panel's surface is `.tor-pop`'s; the browser's own inset
 * (its 8px padding) is kept through the house grammar (TorToolbarMore:
 * a negative margin eats the panel's padding). The compact tier's More
 * is the SHEET, not this popover, and does not change.
 */
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDropdown } from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import DashboardNewPopover from './DashboardNewPopover.vue'
import { copyText } from '@/lib/clipboard'
import { withFlags, flagValue } from '@/lib/chromeFlags'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import { useViewport } from '@/lib/viewport'
import { useZen } from '@/composables/useZen'
import { useZenPillReserve } from './zenPillReserve'
import { useScrollFades } from '@/composables/useScrollFades'
import {
  effectiveRefreshMode,
  REFRESH_CHOICES,
  refreshShortLabel,
} from './boardRefresh'
import type { Dashboard } from '@/api/types'

const props = defineProps<{ project: string }>()
const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const toast = useToastStore()

const boards = computed(() => {
  const map = new Map<string, Dashboard>()
  for (const d of store.projects[props.project]?.list ?? []) map.set(d.id, d)
  return map
})
/** the board list has not been read (still loading, or its read failed): the
 *  strip holds the height its tabs will give it (openspec
 *  fix-loading-states, R2), so nothing under it moves when they land */
const unread = computed(() => !store.projects[props.project]?.loaded)
const tabIds = computed(() => store.tabs(props.project))
const defaultId = computed(() => store.defaultId(props.project))
const activeId = computed(() => (route.params.dashboardId as string) ?? '')
const onBoard = computed(() => route.name === 'board' || route.name === 'board-edit')
/** VIEW mode only (design §3.4: the sticky edit bar replaces the strip's
 *  right cluster while in board-edit — no second Edit/refresh/fullscreen
 *  while already editing, ux-overhaul major 8's one-Edit law) */
const viewing = computed(() => route.name === 'board')

/** ZEN (improve-dashboards-2 R1.1): on a board in zen (not TV) this
 *  strip renders the TABLIST and nothing else — no cadence, no
 *  fullscreen, no Edit, no active-tab ⋯; the More trigger renders ONLY
 *  while tabs are hidden (R2.1's count): it is the tablist's overflow.
 *  The shell's pill is zen's one exit; a wall's URL carries its
 *  `refresh=` (§8.9 amended, the owner's word Q6 folded). TV drops the
 *  whole strip (R1.2, the shell's own gate). */
const zen = useZen()
const inZen = computed(() => zen.active.value)
const inTv = computed(() => inZen.value && route.query.tv === '1')

/** THE PILL'S CORNER (improve-dashboards-2 R1.4, the hook's SECOND
 *  reader — the bar's is BoardBareHeader): EACH of the strip's two rows
 *  (the wide/narrow `.dtabs`, the compact `.dchips-row`) reserves the
 *  pill's box plus its right inset above 640 with a trailing spacer; 0
 *  at 640 and below and with no pill. Without it the pill sits ON the
 *  row's last control (the More trigger at wide, the last tab at
 *  narrow: the code review's F1, DSH-1's return). */
const pillReserve = useZenPillReserve(() => inZen.value)

// ── THE MOBILE LAW (fable Block 0 §2.4, R4): the tiers own the strip ──
//
// wide    the measured strip (tabs beyond the width collapse into the
//         More popover) — unchanged, the 1440 pair is pixel-stable
// narrow  the strip SCROLL-FADES (§2.4 "tab strip scroll-fade"): every
//         pinned tab rendered, the scroller carries the data-scroll
//         edge masks (the useScrollFades law, §2.6)
// compact the 34px underline strip is replaced by the 24px CHIP strip
//         (a horizontally scrolling chip strip, this file's .dchips),
//         and the toolbar collapses to ONE More in the
//         shell's grammar (aria-expanded + a bottom sheet, BottomBar's
//         More): the ⟳ cadence, fullscreen and the D4 Edit note ride
//         the sheet; the Edit button itself is HIDDEN (owner ruling:
//         "Hidden" — "Edit needs a wider screen" is the honest note)
const { compact, narrow, wide } = useViewport()

const listEl = ref<HTMLElement | null>(null)
const listFade = useScrollFades(listEl)
const chipsEl = ref<HTMLElement | null>(null)
const chipsFade = useScrollFades(chipsEl)

/** the active tab rides into view when the strip scrolls (narrow's
 *  scroller, compact's chips) — on route change and on tier entry.
 *  ONE FRAME (fix-micro-2026-12-06, item 10): both boxes are read in the
 *  viewport's, and the scroller's own scrollLeft carries the difference
 *  back into the scroller's content frame. The earlier
 *  `active.offsetLeft - el.offsetLeft` subtracted two different frames: a
 *  tab anchor's offsetParent is its OWN `position: relative` slot
 *  (.dtab-slot), so its offsetLeft is its inset in that slot, while the
 *  scroller's offsetLeft is read in its offsetParent's frame (the page's).
 *  The difference was about minus the scroller's page offset, the first
 *  test held at any scroll position, and the narrow strip was sent back
 *  to 0 at every tier entry and route change. */
function scrollActiveIntoView() {
  const el = compact.value ? chipsEl.value : narrow.value ? listEl.value : null
  if (!el) return
  const active = el.querySelector('[aria-selected="true"]')
  if (!(active instanceof HTMLElement)) return
  const left = active.getBoundingClientRect().left - el.getBoundingClientRect().left + el.scrollLeft
  if (left < el.scrollLeft || left + active.offsetWidth > el.scrollLeft + el.clientWidth) {
    el.scrollTo({ left: Math.max(0, left - 8) })
  }
}

// ── the compact More sheet (the shell's grammar, R2's BottomBar) ──────
const sheetOpen = ref(false)

function pickRefreshInSheet(value: string) {
  pickRefresh(value)
  sheetOpen.value = false
}

function fullscreenFromSheet() {
  sheetOpen.value = false
  openFullscreen(activeId.value)
}

/** the ⟳ control's current choice as a REFRESH_CHOICES value (the
 *  sheet's rows mark the effective cadence, like the desktop menu) */
const refreshValue = computed(() => {
  const m = refreshMode.value
  if (m.kind === 'run') return 'run'
  if (m.kind === 'off') return 'off'
  return String(m.sec)
})
/** the roving tabindex follows the ACTIVE board; when no tab matches
 *  (a stale board URL, the not-found state) the FIRST tab is the tab
 *  stop so the strip is never unreachable by keyboard */
const activeInStrip = computed(() => onBoard.value && visibleRows.value.some((r) => r.id === activeId.value))

interface Row {
  id: string
  name: string
  scope: 'project' | 'personal'
  widgets: number
  pinned: boolean
}

const allRows = computed<Row[]>(() =>
  tabIds.value.map((id) => {
    const d = boards.value.get(id)
    return {
      id,
      name: d?.doc?.name ?? d?.name ?? id,
      scope: d?.scope ?? 'project',
      widgets: d?.doc?.widgets.length ?? 0,
      pinned: true,
    }
  }),
)

/** every visible board, for the More sections (pinned + both scopes) */
const everyRow = computed<Row[]>(() => {
  const pinned = new Set(tabIds.value)
  const byPos = (a: Dashboard, b: Dashboard) => a.position - b.position || a.name.localeCompare(b.name)
  const list = [...(store.projects[props.project]?.list ?? [])].sort(byPos)
  return list.map((d) => ({
    id: d.id,
    name: d.doc?.name ?? d.name,
    scope: d.scope,
    widgets: d.doc?.widgets.length ?? 0,
    pinned: pinned.has(d.id),
  }))
})

// ── overflow: tabs beyond the measured width collapse into More ───────

const stripEl = ref<HTMLElement | null>(null)
const visibleCount = ref(Number.MAX_SAFE_INTEGER)
const GAP = 4

/** the active tab's ⋯ in the scroller's row (`.dtab-menu`, pulled 3px
 *  toward its tab) plus the scroller's gap before it: the room it takes
 *  beyond the active tab, outside zen where it renders. Its box is 24px,
 *  and 44 under a finger, by the sheet's own pointer query */
function menuRoom(): number {
  const coarse = typeof window.matchMedia === 'function' && window.matchMedia('(pointer: coarse)').matches
  return (coarse ? 44 : 24) - 3 + GAP
}

function recomputeOverflow() {
  // the tier law (§2.4): the measured prefix exists ONLY at wide —
  // narrow scroll-fades every tab, compact chips scroll; nothing is
  // ever hidden behind a measurement below the wide tier
  if (!wide.value) {
    visibleCount.value = Number.MAX_SAFE_INTEGER
    return
  }
  const el = stripEl.value
  if (!el || typeof ResizeObserver === 'undefined') return
  // no layout (jsdom / pre-paint): show everything, never clip to 1
  if (!el.clientWidth) {
    visibleCount.value = allRows.value.length
    return
  }
  const tabs = [...el.querySelectorAll<HTMLElement>('[role="tab"]')]
  // the More trigger + the right cluster + THE PILL'S RESERVE stay
  // reserved (R1.4: in zen the trailing spacer renders and its width is
  // taken here — the strip row's own clientWidth carries it)
  // the More trigger rides INSIDE `.right`, so that width carries it once;
  // a strip with no `.right` yet (nothing hidden: the trigger is not
  // mounted either) reserves the two estimates
  const right = el.querySelector<HTMLElement>('.right')
  const moreInRight = right?.querySelector('.more-trigger') != null
  const reserved = (moreInRight ? 0 : (el.querySelector<HTMLElement>('.more-trigger')?.offsetWidth ?? 110))
    + (right?.offsetWidth ?? 90)
    + (el.querySelector<HTMLElement>('.pill-reserve')?.offsetWidth ?? 0) + GAP * 2
  const avail = el.clientWidth - reserved
  // THE ACTIVE TAB IS ALWAYS KEPT (visibleRows appends it beyond the prefix
  // when its board lies behind More) and its ⋯ follows it: both are the
  // scroller's flex items beyond the prefix, so the prefix counts against
  // the room and, when the active board lies beyond that count, AGAIN with
  // its tab and its ⋯ taken out first — the prefix yields until both are
  // whole and the More count stays the hidden count (the final code
  // review's F1: I2's single reserve grew the prefix to the scroller's
  // edge and the appended tab hung past its overflow in 11 of 24 cells)
  const ai = allRows.value.findIndex((r) => r.id === activeId.value)
  const activeTab = onBoard.value && ai >= 0 ? tabs.find((t) => t.getAttribute('aria-selected') === 'true') : undefined
  // strip order: at the MAX reset every tab renders in strip order and the
  // tab at the active board's index is its own; between resets the rendered
  // tabs are the prefix plus the active tab APPENDED, which is no prefix
  // member (the count never absorbs it as the next board)
  const prefix = activeTab && tabs.indexOf(activeTab) !== ai ? tabs.filter((t) => t !== activeTab) : tabs
  const fit = (room: number): number => {
    let acc = 0
    let count = 0
    for (const t of prefix) {
      const w = t.offsetWidth + GAP
      if (count > 0 && acc + w > room) break
      acc += w
      count++
    }
    return count
  }
  // F-OP-4: the active tab's ⋯ follows it wherever it sits, so the first
  // fit reserves it too (the prefix's last member hung it past the strip)
  const menuW = activeTab && !inZen.value ? menuRoom() : 0
  let count = fit(avail - menuW)
  if (activeTab && ai >= count) {
    count = fit(avail - activeTab.offsetWidth - GAP - menuW)
  }
  visibleCount.value = Math.max(1, count)
  // THE TRIGGER'S OWN TEXT IS AN INPUT OF THIS MEASURE: a count that
  // appears or grows widens the trigger, and the right cluster with it,
  // AFTER the cluster was read — the prefix would hang past the scroller
  // by that growth (an in-app pick from the popover: no row-height change
  // wakes the observer there, and the active tab, the prefix's last, was
  // the one clipped). One more pass when the cluster grew, inward alone
  // (a smaller count can only keep or widen the text), so it settles
  if (right) {
    const measured = right.offsetWidth
    void nextTick(() => {
      if (!right.isConnected) return // the strip unmounted meanwhile
      if (right.offsetWidth > measured && visibleCount.value > 1) recomputeOverflow()
    })
  }
}

let ro: ResizeObserver | null = null
// the observer rides the REF, not onMounted: the strip unmounts at
// compact (v-if) and remounts on the way back — a stale observer on
// the detached node would freeze the measured prefix at "everything"
watch(
  stripEl,
  (node) => {
    ro?.disconnect()
    if (!node || typeof ResizeObserver === 'undefined') return
    ro = new ResizeObserver(() => recomputeOverflow())
    ro.observe(node)
    void nextTick(recomputeOverflow)
  },
  { immediate: true },
)
// a tier flip back to wide re-measures (the RO above also fires when
// the strip regains its width; the belt-and-suspenders watch covers
// the flip with no size change)
watch(wide, () => {
  visibleCount.value = Number.MAX_SAFE_INTEGER
  void nextTick(recomputeOverflow)
})
onBeforeUnmount(() => ro?.disconnect())
watch([allRows, () => props.project], () => {
  visibleCount.value = Number.MAX_SAFE_INTEGER
  void nextTick(recomputeOverflow)
})
// the active board's change re-measures through the MAX reset (its tab
// may be one the strip did not render, its width unknown until it does):
// the appended tab and its ⋯ are new scroller items and the prefix
// yields to them (the final review's F1; the RO never fired for it — the
// strip's own width does not move). The zen flip moves the ⋯ (out in
// zen, R1.1), the budget's other input, and rides the same reset
watch([activeId, inZen], () => {
  visibleCount.value = Number.MAX_SAFE_INTEGER
  void nextTick(recomputeOverflow)
})

// ── THE COMPACT CHIP ROW'S MEASURE (R2.3, DSH-2): at compact ON A
// BOARD the ACTIVE board's chip leads (aria-selected, the roving stop,
// the default board's home glyph kept), then the other tabs in strip
// order as far as the row fits beside the More trigger; the rest are
// the count (R2.1). The measurement rides the wide tier's
// recomputeOverflow shape, at the chip row. Off a board every chip
// renders and scrolls (today's law, no measurement).
const compactCount = ref(Number.MAX_SAFE_INTEGER)
let chipRo: ResizeObserver | null = null

function recomputeCompactOverflow() {
  if (!compact.value || !onBoard.value) {
    compactCount.value = Number.MAX_SAFE_INTEGER
    return
  }
  const el = chipsEl.value
  if (!el || typeof ResizeObserver === 'undefined') return
  // no layout (jsdom / pre-paint): show everything, never clip
  if (!el.clientWidth) {
    compactCount.value = allRows.value.length
    return
  }
  const chips = [...el.querySelectorAll<HTMLElement>('[role="tab"]')]
  // the room beside the More trigger (and, in zen, the pill's spacer) is
  // ALREADY this nav's clientWidth — trigger and spacer are the row's
  // flex siblings, so the flex box carves their widths out of the nav;
  // reserving them here too took the 40px fallback (the query finds
  // nothing: the trigger is NOT inside the nav) a second time and two
  // chips rendered where three fit (the review's F6). Only the row's
  // internal gaps stay to budget.
  const reserved = GAP * 2
  const avail = el.clientWidth - reserved
  let acc = 0
  let count = 0
  for (const t of chips) {
    const w = t.offsetWidth + GAP
    if (count > 0 && acc + w > avail) break
    acc += w
    count++
  }
  compactCount.value = Math.max(1, count)
}

watch(
  chipsEl,
  (node) => {
    chipRo?.disconnect()
    if (!node || typeof ResizeObserver === 'undefined') return
    chipRo = new ResizeObserver(() => recomputeCompactOverflow())
    chipRo.observe(node)
    void nextTick(recomputeCompactOverflow)
  },
  { immediate: true },
)
watch([compact, onBoard, allRows], () => {
  compactCount.value = Number.MAX_SAFE_INTEGER
  void nextTick(recomputeCompactOverflow)
})
onBeforeUnmount(() => chipRo?.disconnect())

/** the compact chip row's slots: the active chip FIRST on a board
 *  (R2.3), then the others in strip order, truncated at the measured
 *  count; off a board, every chip in strip order */
const compactRows = computed<Row[]>(() => {
  if (!onBoard.value) return allRows.value
  const ai = allRows.value.findIndex((r) => r.id === activeId.value)
  if (ai < 0) return allRows.value
  const ordered = [allRows.value[ai]!, ...allRows.value.filter((_, i) => i !== ai)]
  return ordered.slice(0, Math.min(compactCount.value, ordered.length))
})
const activeInCompact = computed(() => onBoard.value && compactRows.value.some((r) => r.id === activeId.value))

// ── THE MORE COUNT IS THE HIDDEN COUNT (R2.1, Q4 RULED "yes"): wide —
// the boards behind the measured prefix, the ACTIVE tab counted as
// shown (it is appended to the prefix); narrow — every tab scrolls,
// nothing hidden, NO count; compact — the chips behind the measured
// chip row (the active chip leads on a board, R2.3). Zero hidden reads
// "More" alone; the accessible name follows the visible text.
const moreHidden = computed<number>(() => {
  if (compact.value) {
    if (!onBoard.value) return 0
    return Math.max(0, allRows.value.length - compactRows.value.length)
  }
  if (narrow.value) return 0
  return Math.max(0, allRows.value.length - visibleRows.value.length)
})
const moreText = computed(() => (moreHidden.value > 0 ? `More ${moreHidden.value}` : 'More'))

/** the visible prefix; the ACTIVE tab is always kept in the strip */
const visibleRows = computed(() => {
  const rows = allRows.value.slice(0, Math.min(visibleCount.value, allRows.value.length))
  const ai = allRows.value.findIndex((r) => r.id === activeId.value)
  if (onBoard.value && ai >= rows.length) rows.push(allRows.value[ai])
  return rows
})

/** the active tab's row IN THE STRIP (null when the active board has no
 *  tab: off a board route, or a board the user unpinned) — the ⋯'s owner.
 *  The ⋯ sits OUTSIDE the tablist (a tablist owns tabs only), a sibling
 *  placed after its tab by flex `order`: the slots stand at 2i, so the
 *  ⋯ at 2i+1 lands between its tab and the next (fix-dashboards-tabs-a11y
 *  R2; the tablist is `display: contents`, so the ⋯ and the tabs share
 *  the scroller's flex row) */
const activeTabIndex = computed(() => visibleRows.value.findIndex((r) => r.id === activeId.value))
// F-OP-3: a direct load mounts with the board already set and the tabs not
// yet rendered, so the id never changes: the RENDERED TAB COUNT is a source
// too, and `flush: 'post'` hands the first measure the laid-out tabs
watch([activeId, compact, narrow, () => visibleRows.value.length], () => scrollActiveIntoView(), { flush: 'post' })
// ...and the scroller's own box settles AFTER that first scroll on a load
// (the right cluster mounts and narrows it by ~19px: the target clamped
// to the old, shorter range and stopped short), so a resize of the
// scroller keeps the active tab in view too — a no-op while it already is
let scrollRo: ResizeObserver | null = null
watch(
  [listEl, chipsEl],
  (nodes) => {
    scrollRo?.disconnect()
    if (typeof ResizeObserver === 'undefined') return
    scrollRo = new ResizeObserver(() => scrollActiveIntoView())
    for (const n of nodes) if (n) scrollRo.observe(n)
  },
  { immediate: true, flush: 'post' },
)
onBeforeUnmount(() => scrollRo?.disconnect())
const activeTabRow = computed<Row | null>(() => (activeTabIndex.value >= 0 ? visibleRows.value[activeTabIndex.value] : null))
const menuOrder = computed(() => 2 * activeTabIndex.value + 1)

function tabHref(id: string): string {
  return router.resolve({ name: 'board', params: { ...projectParams(props.project), dashboardId: id } }).href
}

function tabAria(r: Row): string {
  const parts = [r.name]
  if (r.id === defaultId.value) parts.push('default dashboard')
  if (r.scope === 'personal') parts.push('yours')
  return parts.join(', ')
}

function onTabClick(e: MouseEvent, id: string) {
  // an engaged drag just ended: swallow the click so the drop does not
  // ALSO navigate (the flag resets here; plain clicks flow again)
  if (suppressClick) {
    suppressClick = false
    e.preventDefault()
    return
  }
  // modifiers / non-left clicks keep the browser's native anchor behavior
  if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return
  e.preventDefault()
  router.push({ name: 'board', params: { ...projectParams(props.project), dashboardId: id } })
}

// ── keyboard: arrows move focus, Alt+arrows reorder, Home/End jump ─────

const tabAnchors = ref<HTMLElement[]>([])
function collectAnchor(el: unknown) {
  // function refs rebuild the list each patch; unknown = unmounted slot.
  // BOTH strips carry [role=tab] — the wide/narrow strip and the
  // compact chips — so the keyboard walk queries whichever is mounted
  void el
  void nextTick(() => {
    const host = stripEl.value ?? chipsEl.value
    tabAnchors.value = host ? [...host.querySelectorAll<HTMLElement>('[role="tab"]')] : []
  })
}

function focusTab(i: number) {
  const n = tabAnchors.value.length
  if (!n) return
  tabAnchors.value[((i % n) + n) % n].focus()
}

/** focus one tab's anchor by board id (after a reorder the slot moved).
 *  CSS.escape guards exotic ids; jsdom has no CSS global, and generated
 *  board ids are hex/ksuid-safe anyway */
function focusTabId(id: string) {
  const esc = typeof CSS !== 'undefined' && typeof CSS.escape === 'function' ? CSS.escape(id) : id
  void nextTick(() => {
    const host = stripEl.value ?? chipsEl.value
    host?.querySelector<HTMLElement>(`[data-testid="tab-${esc}"]`)?.focus()
  })
}

/** the FULL tab-list position of a board. visibleRows is a measured
 *  PREFIX (plus a possibly-appended active tab), so every reorder must
 *  map through HERE — a visible index passed straight to store.reorder
 *  moves the WRONG board whenever anything overflowed into More */
function fullIndexOf(id: string): number {
  return allRows.value.findIndex((r) => r.id === id)
}

/** move one board one slot in the FULL list, CLAMPED at the ends (an
 *  explicit boundary, never a silent no-op mid-list; the default board
 *  always stays first — the display clamps around it, the persisted
 *  order keeps the intent) */
function moveTab(id: string, dir: -1 | 1) {
  const len = allRows.value.length
  const from = fullIndexOf(id)
  if (from < 0) return
  const to = Math.min(len - 1, Math.max(0, from + dir))
  if (to === from) return
  void store.reorder(props.project, from, to)
}

function onTabKeydown(e: KeyboardEvent, r: Row, i: number) {
  if (e.altKey && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) {
    e.preventDefault()
    moveTab(r.id, e.key === 'ArrowLeft' ? -1 : 1)
    focusTabId(r.id)
    return
  }
  if (e.key === 'ArrowRight') {
    e.preventDefault()
    focusTab(i + 1)
  } else if (e.key === 'ArrowLeft') {
    e.preventDefault()
    focusTab(i - 1)
  } else if (e.key === 'Home') {
    e.preventDefault()
    focusTab(0)
  } else if (e.key === 'End') {
    e.preventDefault()
    focusTab(tabAnchors.value.length - 1)
  }
  // Enter falls through: the anchor's own click navigates
}

// ── pointer drag reorder (Alt+arrows are the keyboard twin) ────────────

const drag = ref<{ id: string; index: number; dx: number; over: number } | null>(null)
/** an engaged drag suppresses the click that follows pointerup (the
 *  drop must never ALSO navigate) */
let suppressClick = false

function targetIndexAt(x: number, _from: number): number {
  const anchors = tabAnchors.value
  for (let i = 0; i < anchors.length; i++) {
    const r = anchors[i].getBoundingClientRect()
    if (x < r.left + r.width / 2) return i
  }
  return anchors.length - 1
}

function onPointerDown(e: PointerEvent, r: Row, i: number) {
  if (e.button !== 0) return
  const startX = e.clientX
  let engaged = false
  const move = (ev: PointerEvent) => {
    const dx = ev.clientX - startX
    if (!engaged) {
      if (Math.abs(dx) < 6) return
      engaged = true
    }
    ev.preventDefault()
    // one object mutation through a local handle (TS narrowing: the
    // closure outlives the null check, so bind the object, not the ref)
    const d = drag.value ?? { id: r.id, index: i, dx: 0, over: i }
    d.dx = dx
    d.over = targetIndexAt(ev.clientX, i)
    drag.value = d
  }
  const up = () => {
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', up)
    window.removeEventListener('pointercancel', up)
    if (engaged && drag.value) {
      suppressClick = true
      // clear after the click chain settles: a drop on a DIFFERENT tab
      // or on the gap fires the click on a common ancestor no anchor
      // sees, so onTabClick cannot be the only clearer or the flag
      // swallows the user's NEXT genuine click (review re-ver)
      setTimeout(() => {
        suppressClick = false
      }, 0)
      // map the drop target through the FULL list (a visible index is
      // only a prefix of it; see fullIndexOf)
      const overVisible = drag.value.over
      drag.value = null
      const from = fullIndexOf(r.id)
      const targetId = visibleRows.value[overVisible]?.id
      const to = targetId ? fullIndexOf(targetId) : -1
      if (from >= 0 && to >= 0 && to !== from) void store.reorder(props.project, from, to)
    }
  }
  window.addEventListener('pointermove', move, { passive: false })
  window.addEventListener('pointerup', up)
  window.addEventListener('pointercancel', up)
}

// ── the tab context menu (right-click or the ⋯ on the active tab) ──────

const menuShow = ref(false)
const menuX = ref(0)
const menuY = ref(0)
const menuRow = ref<Row | null>(null)

function openMenu(r: Row, e: MouseEvent) {
  menuRow.value = r
  menuX.value = e.clientX
  menuY.value = e.clientY
  menuShow.value = true
}

const canMaintain = computed(() => store.canMaintain(props.project))

/** one context-menu option: a labeled action or an NDropdown DIVIDER
 *  (a plain {label: ''} renders as a clickable empty option) */
type MenuOption =
  | { key: string; label: string; disabled?: boolean }
  | { type: 'divider'; key: string }

const menuOptions = computed<MenuOption[]>(() => {
  const r = menuRow.value
  if (!r) return []
  const head: MenuOption[] = []
  if (r.id !== store.prefsFor(props.project).default)
    head.push({ key: 'mydefault', label: 'Set as my default' })
  if (r.scope === 'project' && canMaintain.value && r.id !== (store.projects[props.project]?.projectDefault ?? ''))
    head.push({ key: 'projectdefault', label: 'Set as project default' })
  const items: MenuOption[] = [...head]
  if (head.length) items.push({ type: 'divider', key: 'd1' })
  items.push({ key: 'unpin', label: 'Unpin', disabled: !r.pinned })
  items.push({ key: 'duplicate', label: 'Duplicate' })
  if (r.scope === 'personal' && canMaintain.value) items.push({ key: 'publish', label: 'Publish to project' })
  if (r.scope === 'project') items.push({ key: 'copy', label: 'Make a personal copy' })
  items.push({ type: 'divider', key: 'd2' })
  // slice D: the standalone board view is live — Open fullscreen goes
  items.push({ key: 'fullscreen', label: 'Open fullscreen' })
  items.push({ key: 'copylink', label: 'Copy link' })
  return items
})

async function copyLink(r: Row) {
  const href = `${window.location.origin}${tabHref(r.id)}`
  // S6b L3: the ONE clipboard (the layer-aware execCommand fallback
  // covers insecure origins — the reason this used to hand-roll it)
  const ok = await copyText(href)
  if (ok) toast.success('Link copied')
  else toast.error(`Copy the link from the address bar: ${href}`)
}

async function onMenuSelect(key: string) {
  const r = menuRow.value
  menuShow.value = false
  if (!r) return
  try {
    if (key === 'mydefault') {
      // a failed SERVER-plane write keeps the plane and the optimistic
      // session state (a 401/403 already moved local) — surface it
      const ok = await store.setMyDefault(props.project, r.id)
      if (ok) toast.success('Your default dashboard is set')
      else toast.error('Not saved on the server; your default applies for this session')
    } else if (key === 'projectdefault') {
      await store.setProjectDefault(props.project, r.id)
      toast.success('The project default dashboard is set')
    } else if (key === 'unpin') {
      await store.unpin(props.project, r.id)
    } else if (key === 'duplicate' || key === 'copy') {
      const d = await store.makePersonalCopy(props.project, r.id)
      if (d) {
        toast.success(`Your copy of "${r.name}" was created`)
        router.push({ name: 'board', params: { ...projectParams(props.project), dashboardId: d.id } })
      }
    } else if (key === 'publish') {
      await store.publishToProject(props.project, r.id)
      toast.success(`"${r.name}" is now shared with the project`)
    } else if (key === 'fullscreen') {
      openFullscreen(r.id)
    } else if (key === 'copylink') {
      await copyLink(r)
    }
  } catch (err) {
    toast.error(`Not done: ${(err as Error).message}`)
  }
}

// ── the More popover (§2.2): search + Pinned/Project/Personal ──────────

const moreShow = ref(false)
const moreQuery = ref('')
const moreSearchEl = ref<HTMLInputElement | null>(null)

function clearMoreSearch() {
  moreQuery.value = ''
  moreSearchEl.value?.focus()
}

function matches(r: Row): boolean {
  const q = moreQuery.value.trim().toLowerCase()
  return !q || r.name.toLowerCase().includes(q)
}

const moreSections = computed(() => {
  const rows = everyRow.value.filter(matches)
  // ONE ENTRY PER BOARD (R2.2, Q4): a pinned board files under Pinned
  // alone; the Project and Personal sections list the UNPINNED boards
  // of each scope — a pinned personal board never lists twice
  const pinned = rows.filter((r) => r.pinned)
  const project = rows.filter((r) => !r.pinned && r.scope === 'project')
  const personal = rows.filter((r) => !r.pinned && r.scope === 'personal')
  const sections: { key: string; label: string; rows: Row[] }[] = [
    { key: 'pinned', label: 'Pinned', rows: pinned },
    { key: 'project', label: 'Project', rows: project },
    { key: 'personal', label: 'Personal', rows: personal },
  ]
  return sections.filter((s) => s.rows.length)
})

function openBoard(id: string) {
  moreShow.value = false
  sheetOpen.value = false
  router.push({ name: 'board', params: { ...projectParams(props.project), dashboardId: id } })
}

async function togglePin(r: Row) {
  try {
    if (r.pinned) await store.unpin(props.project, r.id)
    else await store.pin(props.project, r.id)
  } catch (err) {
    toast.error(`Not done: ${(err as Error).message}`)
  }
}

// ── the right cluster: ⟳ refresh · ⛶ fullscreen · Edit (§2.2/§5.1) ────

const activeBoard = computed(() => boards.value.get(activeId.value) ?? null)
const editIsCopy = computed(() => activeBoard.value?.scope === 'project' && !canMaintain.value)

/** the active board as the tab menu's row: the compact sheet's board
 *  verbs run the SAME handler (`onMenuSelect`) under the SAME
 *  conditions as `menuOptions`. The opus UI review of record, item 2:
 *  on a board route the strip renders no tabs at compact, so without
 *  these rows "Publish to project" and "Make a personal copy" were
 *  unreachable at 390 (the delta's scenario "One menu, in the strip"
 *  must hold at every tier) */
const activeRow = computed<Row | null>(() => everyRow.value.find((r) => r.id === activeId.value) ?? null)
const sheetVerbs = computed<{ key: string; label: string; icon: string }[]>(() => {
  const r = activeRow.value
  if (!r) return []
  const verbs: { key: string; label: string; icon: string }[] = []
  if (r.scope === 'personal' && canMaintain.value) verbs.push({ key: 'publish', label: 'Publish to project', icon: 'users' })
  if (r.scope === 'project') verbs.push({ key: 'copy', label: 'Make a personal copy', icon: 'copy' })
  return verbs
})

/** a sheet verb: the active row is the menu's row, the sheet closes,
 *  the tab menu's own handler runs the verb */
function sheetVerb(key: string) {
  menuRow.value = activeRow.value
  sheetOpen.value = false
  void onMenuSelect(key)
}

/** a verb in the wide More popover (the sonnet code review of record,
 *  round 1, item 1): a board the user UNPINNED and then opened (the
 *  popover's own row, Manage's link-row) has no tab at 640 and up, so
 *  no ⋮ of its own; the popover's verb block is its door, under the
 *  same two conditions (`sheetVerbs`). The active row is the menu's
 *  row, the popover closes, the tab menu's own handler runs the verb */
function moreVerb(key: string) {
  menuRow.value = activeRow.value
  moreShow.value = false
  void onMenuSelect(key)
}

/** Open fullscreen (§5.1 → S6b §7.6): the board's ZEN surface, written
 *  as `?zen=1` through the flag builder (the one chrome-off spelling,
 *  L20; the legacy `?nav=0` board links stay readable as aliases —
 *  chromeOf folds them). For the ACTIVE board the current query
 *  (filters, focus) rides along; a context-menu row gets a clean slate
 *  (another board's filters must not leak into its fullscreen view). */
function openFullscreen(id: string) {
  const keep = id === activeId.value ? route.query : {}
  router.push({
    name: 'board',
    params: { ...projectParams(props.project), dashboardId: id },
    query: withFlags({ name: 'board', query: keep }, { zen: flagValue(true) }),
  })
}

/** the ⟳ control's effective mode: the URL token wins, else the doc's
 *  auto-refresh default (the settings panel's Off/30s/1m/5m) */
const refreshMode = computed(() =>
  effectiveRefreshMode(route.query.refresh, activeBoard.value?.doc?.refresh),
)
const refreshLabel = computed(() => refreshShortLabel(refreshMode.value))
const refreshAria = computed(() => {
  const m = refreshMode.value
  if (m.kind === 'run') return 'Auto-refresh: on run finish. Change cadence'
  if (m.kind === 'off') return 'Auto-refresh: off. Change cadence'
  return `Auto-refresh: every ${m.sec} seconds. Change cadence`
})

/** one URL write per choice (shareable cadence): 'off' collapses away
 *  when the board has no default (no junk params), stays explicit when
 *  it must override an on-by-default board */
function pickRefresh(value: string) {
  const q: Record<string, unknown> = { ...route.query }
  const docDefault = activeBoard.value?.doc?.refresh ?? 0
  if (value === 'off' && !docDefault) delete q.refresh
  else q.refresh = value
  void router.replace({ query: q as Record<string, string | undefined> })
}

async function startEdit() {
  if (!activeBoard.value) return
  if (editIsCopy.value) {
    // §2.5: editing a project board you cannot maintain forks it
    try {
      const d = await store.makePersonalCopy(props.project, activeBoard.value.id)
      if (d) {
        toast.success('Your copy was created. Edits save there, the project board stays put')
        router.push({ name: 'board-edit', params: { ...projectParams(props.project), dashboardId: d.id } })
      }
    } catch (err) {
      toast.error(`Copy not created: ${(err as Error).message}`)
    }
    return
  }
  router.push({ name: 'board-edit', params: { ...projectParams(props.project), dashboardId: activeBoard.value.id } })
}

defineExpose({
  visibleRows,
  allRows,
  everyRow,
  onTabKeydown,
  onTabClick,
  onMenuSelect,
  openMenu,
  togglePin,
  openBoard,
  startEdit,
  menuOptions,
  moreSections,
  openFullscreen,
  refreshMode,
  pickRefresh,
  compactRows,
  compactCount,
  moreHidden,
  moreText,
  inZen,
  inTv,
})
</script>

<template>
  <div
    class="dtabs-wrap"
    :class="{ 'is-unread': unread }"
  >
    <!-- COMPACT (R4, §2.4): the 24px chip strip (the picker's narrow
         variant) + the ONE More trigger (the shell's grammar) — the
         34px underline strip and its right cluster never render at
         this tier (Edit included: D4, "Hidden" — the sheet carries
         the honest note). ON A BOARD ROUTE the ACTIVE board's chip
         leads and the others follow as far as the row fits beside
         More (improve-dashboards-2 R2.3, amending E2's strip half);
         other children (manage) keep their chips — no h1 duplicates a
         board name there. -->
    <div
      v-if="compact"
      class="dchips-row"
      :class="{ 'only-more': compact && onBoard && !compactRows.length }"
    >
      <!-- R2.3 (DSH-2, the owner's word folded): ON A BOARD the chip strip
           renders the ACTIVE board's chip first (aria-selected, the roving
           stop, the default board's home glyph kept), then the others in
           strip order as far as the row fits beside More; the rest are the
           count. Off a board every chip renders and scrolls (E2's crumb
           half stands; the h1 stays). -->
      <nav
        ref="chipsEl"
        class="dchips"
        role="tablist"
        aria-label="Project dashboards"
        data-testid="dashboard-tabs"
        :data-scroll="chipsFade"
      >
        <a
          v-for="(t, i) in compactRows"
          :key="t.id"
          :ref="collectAnchor"
          :href="tabHref(t.id)"
          class="dchip tor-ring-inset"
          :class="{ active: t.id === activeId && onBoard, default: t.id === defaultId }"
          role="tab"
          draggable="false"
          :aria-selected="t.id === activeId && onBoard ? 'true' : 'false'"
          :aria-label="tabAria(t)"
          :tabindex="(onBoard && t.id === activeId) || (!activeInCompact && i === 0) ? 0 : -1"
          :data-testid="`tab-${t.id}`"
          @click="onTabClick($event, t.id)"
          @keydown="onTabKeydown($event, t, i)"
        >
          <TorIcon
            v-if="t.id === defaultId"
            name="home"
            :size="12"
            class="mark"
            aria-hidden="true"
          />
          <span class="tname">{{ t.name }}</span>
          <TorIcon
            v-if="t.scope === 'personal'"
            name="user"
            :size="12"
            class="mark me"
            aria-hidden="true"
          />
        </a>
      </nav>
      <!-- the More trigger: the tools' door off zen; in zen it is the
           tablist's OVERFLOW and renders only while tabs are hidden
           (R1.1), its count the hidden count (R2.1) -->
      <button
        v-if="!inZen || moreHidden > 0"
        ref="sheetBtn"
        class="more-trigger tor-hit"
        type="button"
        data-testid="dashboard-more-trigger"
        :aria-expanded="sheetOpen"
        aria-haspopup="dialog"
        :aria-label="sheetOpen ? `${moreText}: close the dashboard tools` : `${moreText}: open the dashboard tools (boards, auto-refresh, fullscreen)`"
        @click="sheetOpen = !sheetOpen"
      >
        <TorIcon
          name="more"
          :size="14"
        />
        {{ moreText }}
      </button>
      <!-- the pill's corner (R1.4, the review's F1): the compact row
           reserves it too, above 640 in zen; 0 at 640 and below (the
           pill sits bottom right there) -->
      <span
        v-if="inZen"
        class="pill-reserve"
        :style="{ minWidth: `${pillReserve}px` }"
        aria-hidden="true"
      />
    </div>

    <!-- WIDE + NARROW: the strip (narrow: the strip scroll-fades, every
         pinned tab rendered; wide: the measured prefix + More) -->
    <div
      v-else
      ref="stripEl"
      class="dtabs"
      data-testid="dashboard-tabs"
    >
      <!-- the scroller (a div: the measured prefix's container, the narrow
           scroll-fade's scroller; no role, no list) holds the tablist and,
           after it, the active tab's ⋯ — both its flex items (the tablist
           is display: contents); the right cluster is its sibling -->
      <div
        ref="listEl"
        class="dtabs-list"
        :class="{ scroll: narrow }"
        :data-scroll="narrow ? listFade : undefined"
      >
        <ul
          class="dtabs-tablist"
          role="tablist"
          aria-label="Project dashboards"
        >
          <li
            v-for="(t, i) in visibleRows"
            :key="t.id"
            role="presentation"
            class="dtab-slot"
            :class="{
              active: t.id === activeId,
              default: t.id === defaultId,
              'drop-before': drag && drag.over === i && drag.index !== i,
            }"
            :style="{ order: 2 * i }"
          >
            <a
              :ref="collectAnchor"
              :href="tabHref(t.id)"
              class="tor-ring-inset"
              role="tab"
              draggable="false"
              :aria-selected="t.id === activeId && onBoard ? 'true' : 'false'"
              :aria-label="tabAria(t)"
              :tabindex="(onBoard && t.id === activeId) || (!activeInStrip && i === 0) ? 0 : -1"
              :data-testid="`tab-${t.id}`"
              :style="drag && drag.id === t.id ? { transform: `translateX(${drag.dx}px)` } : undefined"
              @click="onTabClick($event, t.id)"
              @keydown="onTabKeydown($event, t, i)"
              @contextmenu.prevent="openMenu(t, $event)"
              @pointerdown="onPointerDown($event, t, i)"
            >
              <TorIcon
                v-if="t.id === defaultId"
                name="home"
                :size="12"
                class="mark"
                aria-hidden="true"
              />
              <span class="tname">{{ t.name }}</span>
              <TorIcon
                v-if="t.scope === 'personal'"
                name="user"
                :size="12"
                class="mark me"
                aria-hidden="true"
              />
            </a>
          </li>
        </ul>
        <!-- the active tab's ⋯ (its context menu's trigger): OUTSIDE the
             tablist (a tablist owns tabs only), the tablist's next sibling,
             placed right after its tab by `order` (view mode, as before).
             ZEN reads: the ⋯ is management, out (R1.1). -->
        <button
          v-if="activeTabRow && onBoard && !inZen"
          class="dtab-menu tor-hit"
          type="button"
          :style="{ order: menuOrder }"
          :aria-label="`Actions for ${activeTabRow.name}`"
          :data-testid="`tab-menu-${activeTabRow.id}`"
          @click.stop="openMenu(activeTabRow, $event)"
        >
          <TorIcon
            name="more"
            :size="14"
          />
        </button>
      </div>

      <div
        v-if="!inZen || moreHidden > 0"
        class="right"
      >
        <!-- the ⟳ refresh control (§5.1): the choice rides ?refresh= so
             a cadence is a shareable link; the doc default is the
             fallback (the label shows the EFFECTIVE mode). ZEN reads:
             the cadence is management, out — a wall's URL carries its
             `refresh=`, one Esc away (R1.1). -->
        <NDropdown
          v-if="viewing && activeBoard && !inZen"
          trigger="click"
          placement="bottom-end"
          :options="REFRESH_CHOICES.map((c) => ({ key: c.value, label: c.label }))"
          @select="pickRefresh"
        >
          <button
            class="ctl tor-hit"
            type="button"
            :aria-label="refreshAria"
            aria-haspopup="menu"
            data-testid="board-refresh"
            title="Auto-refresh cadence"
          >
            <TorIcon
              name="refresh"
              :size="14"
            />
            {{ refreshLabel }}
          </button>
        </NDropdown>

        <!-- ⛶ fullscreen (§5.1): the standalone board (?nav=0), the
             current filters riding along. ZEN reads: out (R1.1; the
             browser-level ⛶ stays on the bare bar). -->
        <button
          v-if="viewing && activeBoard && !inZen"
          class="ctl icon tor-hit"
          type="button"
          aria-label="Open board fullscreen"
          title="Open fullscreen board"
          data-testid="board-fullscreen"
          @click="openFullscreen(activeId)"
        >
          <TorIcon
            name="fullscreen"
            :size="14"
          />
        </button>

        <TorPopover
          v-model:open="moreShow"
          kind="dialog"
          label="More dashboards"
          placement="bottom-end"
        >
          <template #trigger="{ props }">
            <button
              v-bind="props"
              class="more-trigger tor-hit"
              type="button"
              data-testid="dashboard-more-trigger"
            >
              {{ moreText }}
              <TorIcon
                name="chevron-down"
                :size="12"
              />
            </button>
          </template>
          <div
            class="more-menu more-pop"
            data-testid="dashboard-more"
          >
            <div class="more-search-row">
              <input
                ref="moreSearchEl"
                v-model="moreQuery"
                class="more-search"
                type="text"
                placeholder="Search dashboards"
                aria-label="Search dashboards"
                data-testid="more-search"
              >
              <button
                v-if="moreQuery"
                type="button"
                class="more-search-x tor-hit"
                aria-label="Clear dashboard search"
                data-testid="more-search-clear"
                @click="clearMoreSearch"
              >
                <TorIcon
                  name="x"
                  :size="12"
                />
              </button>
            </div>
            <p
              v-if="!moreSections.length"
              class="more-empty"
            >
              Nothing matches "{{ moreQuery }}".
            </p>
            <section
              v-for="s in moreSections"
              :key="s.key"
              class="more-sec"
              :aria-label="s.label"
            >
              <h3 class="more-h">
                {{ s.label }}
              </h3>
              <ul class="more-list">
                <li
                  v-for="r in s.rows"
                  :key="`${s.key}-${r.id}`"
                  class="more-row"
                  :class="{ active: r.id === activeId }"
                >
                  <button
                    class="more-open tor-ring-inset"
                    type="button"
                    :data-testid="`more-open-${r.id}`"
                    @click="openBoard(r.id)"
                  >
                    <span class="more-name">{{ r.name }}</span>
                    <span class="more-count tor-nums">{{ r.widgets }}</span>
                  </button>
                  <button
                    class="more-pin tor-hit"
                    type="button"
                    :aria-label="r.pinned ? `Unpin ${r.name}` : `Pin ${r.name}`"
                    :title="r.pinned ? 'Unpin' : 'Pin to tabs'"
                    :data-testid="`more-pin-${r.id}`"
                    @click.stop="togglePin(r)"
                  >
                    <TorIcon
                      :name="r.pinned ? 'pin' : 'pin-off'"
                      :size="14"
                    />
                  </button>
                </li>
              </ul>
            </section>
            <!-- the active board's two verbs when it has no tab in the strip (a
                 board the user unpinned): the popover is their door at 640 and
                 up, where the strip renders no ⋮ for them (the sonnet code
                 review of record, round 1, item 1); the tab menu's own
                 conditions, its own handler -->
            <div
              v-if="!activeInStrip && sheetVerbs.length"
              class="more-verbs"
              data-testid="more-verbs"
            >
              <button
                v-for="v in sheetVerbs"
                :key="v.key"
                class="more-open tor-ring-inset"
                type="button"
                :data-testid="`more-${v.key}`"
                @click="moreVerb(v.key)"
              >
                <TorIcon
                  :name="v.icon"
                  :size="14"
                />
                {{ v.label }}
              </button>
            </div>
            <footer class="more-foot">
              <!-- the same door grammar at both tiers: the popover's footer is a
                   menu's row too, not the page's primary path: the plain verb
                   (the opus UI re-review of record, round 2, N3) -->
              <DashboardNewPopover
                :project="props.project"
                variant="default"
                @created="moreShow = false"
              />
              <router-link
                class="more-manage tor-hit"
                :to="{ name: 'dashboards-manage', params: projectParams(props.project) }"
                data-testid="more-manage"
                @click="moreShow = false"
              >
                Manage dashboards
              </router-link>
            </footer>
          </div>
        </TorPopover>

        <button
          v-if="viewing && activeBoard && !inZen"
          class="primary tor-hit"
          type="button"
          data-testid="dashboard-edit"
          :title="editIsCopy ? 'Creates your personal copy and opens it in edit mode' : undefined"
          @click="startEdit"
        >
          {{ editIsCopy ? 'Edit a copy' : 'Edit' }}
        </button>
      </div>

      <!-- the pill's corner (R1.4, the review's F1): the strip row is
           the SECOND row that reserves it (the bar's is BoardBareHeader);
           last in the row, so the scroller stops short of it as a flex
           sibling and no tab, trigger or verb sits under the pill -->
      <span
        v-if="inZen"
        class="pill-reserve"
        :style="{ minWidth: `${pillReserve}px` }"
        aria-hidden="true"
      />
    </div>

    <!-- the tab context menu: a popover, never a modal -->
    <NDropdown
      trigger="manual"
      :show="menuShow"
      :x="menuX"
      :y="menuY"
      :options="menuOptions"
      placement="bottom-start"
      trigger-style="position: fixed"
      @select="onMenuSelect"
      @clickoutside="menuShow = false"
    />

    <!-- COMPACT (R4): the toolbar's More, the SHELL'S grammar (R2's
         BottomBar More — aria-expanded trigger + a bottom sheet, not a
         desktop popover): the ⟳ cadence rows, Open fullscreen, and
         the D4 note ride the sheet on board routes; the boards browser
         (search + sections + New/Manage) rides it on every route. A
         cadence pick or fullscreen closes it; Esc/Back/backdrop close
         it (S6b: TorSheet placement="bottom", the stack owns Esc and
         the focus return) -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: route-bound rides the tag line (the sheet closes through the navigation/stack, never a URL key of its own) -->
    <TorSheet v-if="compact" route-bound :open="sheetOpen" title="More" label="More dashboard tools" placement="bottom" view-state data-testid="dashboard-more-sheet" @close="sheetOpen = false">
      <div class="dsheet">
        <!-- ZEN reads (R1.1): the sheet lists boards alone — the cadence,
             fullscreen and Edit rows stay out; changing the cadence is
             one Esc away, the bar's live dot states the effect. -->
        <template v-if="viewing && activeBoard && !inZen">
          <section
            class="dsheet-sec"
            aria-label="Auto-refresh"
          >
            <h3 class="more-h">
              Auto-refresh
            </h3>
            <ul class="dsheet-choices">
              <li
                v-for="c in REFRESH_CHOICES"
                :key="c.value"
              >
                <button
                  class="dsheet-choice tor-ring-inset"
                  type="button"
                  :aria-current="refreshValue === c.value ? 'true' : undefined"
                  :data-testid="`sheet-refresh-${c.value}`"
                  @click="pickRefreshInSheet(c.value)"
                >
                  <span>{{ c.label }}</span>
                  <TorIcon
                    v-if="refreshValue === c.value"
                    name="check"
                    :size="14"
                    class="dsheet-check"
                  />
                </button>
              </li>
            </ul>
          </section>
          <button
            class="dsheet-row tor-ring-inset"
            type="button"
            data-testid="sheet-fullscreen"
            @click="fullscreenFromSheet"
          >
            <TorIcon
              name="fullscreen"
              :size="16"
            />
            Open fullscreen
          </button>
          <!-- the active board's two verbs (the tab menu's own, under its
               own conditions): the strip renders no tabs here, so the
               sheet is their door at this tier -->
          <button
            v-for="v in sheetVerbs"
            :key="v.key"
            class="dsheet-row tor-ring-inset"
            type="button"
            :data-testid="`sheet-${v.key}`"
            @click="sheetVerb(v.key)"
          >
            <TorIcon
              :name="v.icon"
              :size="16"
            />
            {{ v.label }}
          </button>
          <!-- D4 (the owner's ruling, verbatim "Hidden"): Edit does not
               render at compact — the honest note says why and where -->
          <p
            class="dsheet-note"
            data-testid="sheet-edit-note"
          >
            <TorIcon
              name="pencil"
              :size="12"
            />
            Edit needs a wider screen
          </p>
        </template>

        <div class="more-menu dsheet-boards">
          <div class="more-search-row">
            <input
              ref="moreSearchEl"
              v-model="moreQuery"
              class="more-search"
              type="text"
              placeholder="Search dashboards"
              aria-label="Search dashboards"
              data-testid="more-search"
            >
            <button
              v-if="moreQuery"
              type="button"
              class="more-search-x tor-hit"
              aria-label="Clear dashboard search"
              data-testid="more-search-clear"
              @click="clearMoreSearch"
            >
              <TorIcon
                name="x"
                :size="12"
              />
            </button>
          </div>
          <p
            v-if="!moreSections.length"
            class="more-empty"
          >
            Nothing matches "{{ moreQuery }}".
          </p>
          <section
            v-for="s in moreSections"
            :key="s.key"
            class="more-sec"
            :aria-label="s.label"
          >
            <h3 class="more-h">
              {{ s.label }}
            </h3>
            <ul class="more-list">
              <li
                v-for="r in s.rows"
                :key="`${s.key}-${r.id}`"
                class="more-row"
                :class="{ active: r.id === activeId }"
              >
                <button
                  class="more-open tor-ring-inset"
                  type="button"
                  :data-testid="`more-open-${r.id}`"
                  @click="openBoard(r.id)"
                >
                  <span class="more-name">{{ r.name }}</span>
                  <span class="more-count tor-nums">{{ r.widgets }}</span>
                </button>
                <button
                  class="more-pin tor-hit"
                  type="button"
                  :aria-label="r.pinned ? `Unpin ${r.name}` : `Pin ${r.name}`"
                  :title="r.pinned ? 'Unpin' : 'Pin to tabs'"
                  :data-testid="`more-pin-${r.id}`"
                  @click.stop="togglePin(r)"
                >
                  <TorIcon
                    :name="r.pinned ? 'pin' : 'pin-off'"
                    :size="14"
                  />
                </button>
              </li>
            </ul>
          </section>
          <footer class="more-foot">
            <!-- the sheet's footer is a menu's row, not the page's primary
                 path: the plain verb (the opus UI review of record, item 5) -->
            <DashboardNewPopover
              :project="props.project"
              variant="default"
              @created="sheetOpen = false"
            />
            <router-link
              class="more-manage tor-hit"
              :to="{ name: 'dashboards-manage', params: projectParams(props.project) }"
              data-testid="more-manage"
              @click="sheetOpen = false"
            >
              Manage dashboards
            </router-link>
          </footer>
        </div>
      </div>
    </TorSheet>
  </div>
</template>

<style scoped>
.dtabs-wrap {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  min-width: 0;
}
.dtabs {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  border-bottom: 1px solid var(--color-border-subtle);
  padding-bottom: 1px;
}
.dtabs-list {
  display: flex;
  align-items: center;
  gap: 4px;
  margin: 0;
  padding: 0;
  min-width: 0;
  overflow: hidden;
  flex: 1;
  white-space: nowrap;
}
/* the tablist owns tabs only (fix-dashboards-tabs-a11y R1): the APG's
 * anchor-tabs shape inside the scroller, `display: contents` so its
 * slots are the scroller's own flex items (same gap, same slots); the
 * list resets stay as the fallback should a browser ever give it a box */
.dtabs-tablist {
  display: contents;
  list-style: none;
  margin: 0;
  padding: 0;
}
/* NARROW (R4, §2.4 "tab strip scroll-fade"): every pinned tab
 * renders and the strip scrolls — bar hidden, the data-scroll edge
 * fades (useScrollFades, §2.6) mark the edges that hold more; smooth
 * scroll is motion-safe only */
.dtabs-list.scroll {
  overflow-x: auto;
  scrollbar-width: none;
  padding-right: var(--tor-space-2);
}
.dtabs-list.scroll::-webkit-scrollbar {
  display: none;
}
.dtabs-list.scroll[data-scroll='start'] {
  /* the EDGE LAW (useScrollFades): 'start' = scrolled to the start,
   * more tabs to the RIGHT, so the RIGHT edge dissolves — the old
   * pair faded the edge that held nothing (the retro review's fix 5) */
  mask-image: linear-gradient(to left, transparent 0, #fff 24px);
}
.dtabs-list.scroll[data-scroll='end'] {
  mask-image: linear-gradient(to right, transparent 0, #fff 24px);
}
.dtabs-list.scroll[data-scroll='middle'] {
  mask-image:
    linear-gradient(to right, transparent 0, #fff 24px),
    linear-gradient(to left, transparent 0, #fff 24px);
  mask-composite: intersect;
  -webkit-mask-composite: source-in;
}
@media (prefers-reduced-motion: no-preference) {
  .dtabs-list.scroll {
    scroll-behavior: smooth;
  }
}
/* ── COMPACT (R4, §2.4): the chip strip row ───────────────────────── */
/* the row: the chip strip scrolls (fades below), the ONE More trigger
 * sits right — no underline strip, no ⟳/⛶/Edit cluster at this tier */
.dchips-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  border-bottom: 1px solid var(--color-border-subtle);
  padding-bottom: var(--tor-space-2);
}
/* E2 (fix-ux-escalations): on a board route the chips yield to the
 * h1 and the More trigger carries the row alone — it keeps the RIGHT
 * edge it always had (the strip's overflow end), never jumps to the
 * row's start */
.dchips-row.only-more {
  justify-content: flex-end;
}
/* THE CHIP STRIP (fable-decided): a horizontally scrolling strip of
 * 24px chips — bar hidden, the data-scroll fades */
.dchips {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1);
  flex: 1;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
  padding: 1px 2px 2px; /* the active tint's breathing room, no clip */
}
.dchips::-webkit-scrollbar {
  display: none;
}
.dchips[data-scroll='start'] {
  /* the EDGE LAW (useScrollFades, the mirrored pair above): 'start' =
   * more chips to the RIGHT, so the RIGHT edge dissolves */
  mask-image: linear-gradient(to left, transparent 0, #fff 20px);
}
.dchips[data-scroll='end'] {
  mask-image: linear-gradient(to right, transparent 0, #fff 20px);
}
.dchips[data-scroll='middle'] {
  mask-image:
    linear-gradient(to right, transparent 0, #fff 20px),
    linear-gradient(to left, transparent 0, #fff 20px);
  mask-composite: intersect;
  -webkit-mask-composite: source-in;
}
@media (prefers-reduced-motion: no-preference) {
  .dchips {
    scroll-behavior: smooth;
  }
}
/* THE CHIP STRIP (fable-decided): a horizontally
 * scrolling strip of 24px chips — bar hidden, the data-scroll fades.
 * Scoped as `.dchips a.dchip` on purpose: the DESKTOP tab rules
 * (`a[role='tab'] { height: 34px … }` + the active ::after underline)
 * match chips too (they are role=tab anchors) and would win the tie —
 * the chip grammar is NOT the 34px underline grammar */
.dchips a.dchip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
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
  transition: background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.dchips a.dchip:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the ACTIVE law is the picker chip's: the nav tint pill (never an
 * underline — the 34px strip's grammar does not exist at this tier,
 * and its ::after bar is explicitly retired) */
.dchips a.dchip.active {
  background: var(--color-nav-item-bg-active);
  border-color: transparent;
  color: var(--color-nav-item-text-active);
}
.dchips a.dchip[aria-selected='true']::after {
  content: none;
}
.dchips a.dchip .tname {
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.dchips a.dchip.default .mark {
  color: var(--color-nav-item-text-active);
  opacity: 0.75;
}
/* the compact row's More trigger rides the shared .more-trigger below */

/* WHILE THE BOARDS ARE UNREAD (openspec fix-loading-states, R2): the box of
 * one tab, or of one chip and its row's padding, reserved and unpainted. A
 * coarse pointer's floor is 44 (base.css's [role='tab']) */
.is-unread .dtabs-list {
  min-height: 34px;
}
.is-unread .dchips {
  min-height: calc(var(--tor-filter-token-h) + 3px);
}
@media (pointer: coarse) {
  .is-unread .dtabs-list {
    min-height: 44px;
  }
  .is-unread .dchips {
    min-height: 47px;
  }
}

.dtab-slot {
  position: relative;
  display: flex;
  align-items: center;
  flex: none;
}
.dtab-slot.drop-before::before {
  /* the keyboard/drag insertion mark: a full-height bar, not a stripe
   * on a card (this is a cursor, not a container accent) */
  content: '';
  position: absolute;
  left: -2px;
  top: 4px;
  bottom: 4px;
  width: 2px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-intent-primary-bg);
}
a[role='tab'] {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 10px;
  border-radius: var(--tor-radius-control) var(--tor-radius-control) 0 0;
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  transition: background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
a[role='tab']:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the ACTIVE law (§2.2): nav-active text, weight 600, and a 2px FULL
 * underline in the intent color — a full underline, never a side stripe */
a[role='tab'][aria-selected='true'] {
  color: var(--color-nav-item-text-active);
  font-weight: 600;
}
a[role='tab'][aria-selected='true']::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: -1px;
  height: 2px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-intent-primary-bg);
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.tname {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.mark {
  color: var(--color-text-muted);
  flex: none;
}
.dtab-slot.default .mark {
  color: var(--color-nav-item-text-active);
  opacity: 0.75;
}
/* M12 (fix-status-contrast): the ⋮ action gets a 24px minimum HIT
 * area (WCAG 2.5.8) — padding grows the box, the icon never does.
 * A flex item of the scroller (R2: outside the tablist, placed after its
 * tab by order): the scroller's 4px gap less 3, so it sits 1px after
 * the tab exactly as it did inside the slot; `flex: none` keeps the 24px
 * box when the scroller overflows at narrow, as the slots do */
.dtab-menu {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 24px;
  height: 24px;
  margin-left: -3px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.dtab-menu:hover,
.dtab-menu:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.right {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: none;
  margin-left: auto;
}
/* the ⟳ / ⛶ controls: quiet icon-button twins of the More trigger */
.ctl {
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
  font-size: var(--tor-text-xs);
  cursor: pointer;
  transition: background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.ctl:hover,
.ctl:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ctl.icon {
  width: 28px;
  padding: 0;
}
/* under a finger the two icon-only controls are 44 wide by their boxes;
 * the height is the band's (tor-hit) */
@media (pointer: coarse) {
  .dtab-menu,
  .ctl.icon {
    justify-content: center;
    min-width: 44px;
  }
}
.more-trigger {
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
  transition: background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.more-trigger:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.more-trigger .tor-nums {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
/* the pill's corner (R1.4): a zero-width span that only the min-width
 * binding sizes — flex: none so the scroller (flex: 1) stops short of
 * the pill's box plus its right inset */
.pill-reserve {
  flex: none;
  display: inline-block;
  width: 0;
}
.primary {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-intent-primary-bg);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.primary:hover {
  background: var(--color-intent-primary-bg-hover);
}
</style>

<style>
/* the More popover content — UNSCOPED: the panel renders in TorPopover's
 * body-level layer container (the compact sheet's content is NDrawer's
 * portal) */

/* ── COMPACT (R4): the toolbar's More SHEET — UNSCOPED for the same
 * reason (NDrawer portals its panel to body). The shell's More-sheet
 * grammar (R2's BottomBar): head row + full-width rows ≥44px (thumb
 * targets, §2.6), safe-area bottom padding, reduced motion handled by
 * the drawer laws BottomBar already ships */
.dsheet {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-4) var(--tor-space-4) calc(var(--tor-space-4) + env(safe-area-inset-bottom));
}
.dsheet-sec {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.dsheet-choices {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
/* a cadence row: the shell's sheet-row density — full-width, ≥44px,
 * the active choice marked by the check glyph + aria-current (never
 * color alone) */
.dsheet-choice,
.dsheet-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: 0 var(--tor-space-2);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-md);
  text-align: left;
  cursor: pointer;
}
.dsheet-row {
  justify-content: flex-start;
  gap: 10px;
}
.dsheet-choice:hover,
.dsheet-row:hover,
.dsheet-choice:focus-visible,
.dsheet-row:focus-visible {
  background: var(--color-control-bg-hover);
}
.dsheet-choice[aria-current='true'] {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.dsheet-check {
  color: var(--color-nav-item-text-active);
}
/* D4's honest note: muted, an icon + the owner's words — Edit is
 * HIDDEN at compact, and this is the spot that says where it went */
.dsheet-note {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  padding: var(--tor-space-2);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
/* the boards browser reuses the popover's .more-menu grammar; in the
 * drawer it goes full-width and the drawer owns the scroll */
.dsheet .dsheet-boards.more-menu {
  width: auto;
  max-height: none;
  overflow-y: visible;
  padding: 0;
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-2);
}

/* the popover's browser (the compact sheet reuses the grammar below
 * WITHOUT the negative margin: the sheet owns its own padding) */
.more-pop {
  /* TorPopover owns the surface (.tor-pop, 12px padding): the house
   * grammar — a negative margin eats the panel's padding so the
   * browser's own 8px inset reads as before (TorToolbarMore's rows).
   * The browser's 320px box plus the eaten 24px: the panel stands 346
   * (the raw Naive popover stood 348) */
  width: 344px;
  margin: calc(var(--tor-space-3) * -1);
}
.more-menu {
  display: flex;
  flex-direction: column;
  width: 320px;
  max-height: 420px;
  overflow-y: auto;
  padding: var(--tor-space-2);
  gap: var(--tor-space-2);
}
.more-search-row {
  display: flex;
  align-items: center;
  gap: 4px;
}
.more-search {
  flex: 1;
  min-width: 0;
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.more-search-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
@media (hover: hover) {
  .more-search-x:hover {
    color: var(--color-text-primary);
    background: var(--color-control-bg-hover);
  }
}
@media (pointer: coarse) {
  .more-search-x {
    min-width: 44px;
  }
}
.more-empty {
  margin: 0;
  padding: var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.more-h {
  margin: var(--tor-space-1) 0 2px;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.more-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.more-row {
  display: flex;
  align-items: center;
  gap: 2px;
  border-radius: var(--tor-radius-control);
}
.more-row.active {
  background: var(--color-nav-item-bg-active);
}
.more-open {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  padding: 5px 8px;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  cursor: pointer;
  border-radius: var(--tor-radius-control);
}
.more-open:hover {
  background: var(--color-control-bg-hover);
}
.more-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.more-count {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  flex: none;
}
/* fix-l21-muted-words-on-class-fills: the active board's quiet word (its
 * widget count) in the More browser reads the SECONDARY text tier on the
 * row's fill, at rest and on hover: the muted-on-fill law (L21) applied at a
 * site its landed scanner cannot see (the row's fill arrives through a :class
 * binding). ONE rule for the popover's and the compact sheet's rows (the
 * placements share the classes). On the nav-active fill the muted tier reads
 * 4.86:1 dark and 4.88:1 light over the popover's overlay, 5.98:1 dark and
 * 4.67:1 light over the sheet's primary surface; the secondary tier reads
 * 6.04:1 / 6.56:1 and 7.43:1 / 6.27:1. On the hovered row's fill over the
 * overlay the muted tier reads 3.67:1 dark and 4.74:1 light, the secondary
 * 4.56:1 dark and 6.37:1 light (the contrast gate's measures). The higher
 * specificity wins whatever the order */
.more-open:hover .more-count,
.more-row.active .more-count {
  color: var(--color-text-secondary);
}
.more-pin {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  flex: none;
}
.more-pin:hover,
.more-pin:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.more-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  padding-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
}
/* the active board's verbs (no tab in the strip): the footer's own
   separator above, the open row's own button grammar below (its hover,
   its inset ring), left-aligned so the glyph leads the label */
.more-verbs {
  display: flex;
  flex-direction: column;
  padding-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
}
.more-verbs .more-open {
  flex: none;
  justify-content: flex-start;
}
/* the footer's New dashboard door is DashboardNewPopover's tor-btn (the
   button law's floor carries it here too; the popover's hand rule is gone) */
.more-manage {
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
}
.more-manage:hover {
  text-decoration: underline;
}
.more-manage:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
/* under a finger (openspec fix-touch-floors-rest): a board's row is itself
 * the control and stands 44; its pin is 44 wide; the Manage link's band has
 * its room over and under; and the panel opens clear of its own trigger's
 * band, 2px further than the engine sets it */
@media (pointer: coarse) {
  .more-open {
    min-height: 44px;
  }
  .more-pin {
    min-width: 44px;
  }
  .more-manage {
    margin-block: 11px;
  }
  /* 8px, not 2: it replaces the engine's own 6px margin (Naive's --n-space) */
  .tor-pop:has(> .more-pop) {
    margin-block: var(--tor-space-2);
  }
}
</style>
