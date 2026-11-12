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
 *
 * Marks: the DEFAULT board carries a muted home glyph and always leads;
 * personal boards carry a "me" person glyph (a glyph, never a hue).
 * Overflow: tabs beyond the measured strip width collapse into the
 * More popover (searchable, sections Pinned/Project/Personal, a pin
 * toggle per row, and the New dashboard + Manage footer). The tab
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
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDropdown, NPopover } from 'naive-ui'
import TorIcon from '@/components/TorIcon.vue'
import DashboardNewPopover from './DashboardNewPopover.vue'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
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
const tabIds = computed(() => store.tabs(props.project))
const defaultId = computed(() => store.defaultId(props.project))
const activeId = computed(() => (route.params.dashboardId as string) ?? '')
const onBoard = computed(() => route.name === 'board' || route.name === 'board-edit')
/** VIEW mode only (design §3.4: the sticky edit bar replaces the strip's
 *  right cluster while in board-edit — no second Edit/refresh/fullscreen
 *  while already editing, ux-overhaul major 8's one-Edit law) */
const viewing = computed(() => route.name === 'board')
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

function recomputeOverflow() {
  const el = stripEl.value
  if (!el || typeof ResizeObserver === 'undefined') return
  // no layout (jsdom / pre-paint): show everything, never clip to 1
  if (!el.clientWidth) {
    visibleCount.value = allRows.value.length
    return
  }
  const tabs = [...el.querySelectorAll<HTMLElement>('[role="tab"]')]
  // the More trigger + the right cluster stay reserved
  const reserved = (el.querySelector<HTMLElement>('.more-trigger')?.offsetWidth ?? 110)
    + (el.querySelector<HTMLElement>('.right')?.offsetWidth ?? 90) + GAP * 2
  const avail = el.clientWidth - reserved
  let acc = 0
  let count = 0
  for (const t of tabs) {
    const w = t.offsetWidth + GAP
    if (count > 0 && acc + w > avail) break
    acc += w
    count++
  }
  visibleCount.value = Math.max(1, count)
}

let ro: ResizeObserver | null = null
onMounted(() => {
  if (typeof ResizeObserver === 'undefined' || !stripEl.value) return
  ro = new ResizeObserver(() => recomputeOverflow())
  ro.observe(stripEl.value)
  void nextTick(recomputeOverflow)
})
onBeforeUnmount(() => ro?.disconnect())
watch([allRows, () => props.project], () => {
  visibleCount.value = Number.MAX_SAFE_INTEGER
  void nextTick(recomputeOverflow)
})

/** the visible prefix; the ACTIVE tab is always kept in the strip */
const visibleRows = computed(() => {
  const rows = allRows.value.slice(0, Math.min(visibleCount.value, allRows.value.length))
  const ai = allRows.value.findIndex((r) => r.id === activeId.value)
  if (onBoard.value && ai >= rows.length) rows.push(allRows.value[ai])
  return rows
})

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
  // function refs rebuild the list each patch; unknown = unmounted slot
  void el
  void nextTick(() => {
    tabAnchors.value = stripEl.value ? [...stripEl.value.querySelectorAll<HTMLElement>('[role="tab"]')] : []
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
    stripEl.value?.querySelector<HTMLElement>(`[data-testid="tab-${esc}"]`)?.focus()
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
  try {
    await navigator.clipboard.writeText(href)
    toast.success('Link copied')
  } catch {
    toast.error(`Copy the link from the address bar: ${href}`)
  }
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

function matches(r: Row): boolean {
  const q = moreQuery.value.trim().toLowerCase()
  return !q || r.name.toLowerCase().includes(q)
}

const moreSections = computed(() => {
  const rows = everyRow.value.filter(matches)
  const pinned = rows.filter((r) => r.pinned)
  const project = rows.filter((r) => r.scope === 'project')
  const personal = rows.filter((r) => r.scope === 'personal')
  const sections: { key: string; label: string; rows: Row[] }[] = [
    { key: 'pinned', label: 'Pinned', rows: pinned },
    { key: 'project', label: 'Project', rows: project },
    { key: 'personal', label: 'Personal', rows: personal },
  ]
  return sections.filter((s) => s.rows.length)
})

function openBoard(id: string) {
  moreShow.value = false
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

/** Open fullscreen (§5.1): the standalone board surface (?nav=0). For
 *  the ACTIVE board the current query (filters, focus) rides along; a
 *  context-menu row gets a clean slate (another board's filters must
 *  not leak into its fullscreen view). */
function openFullscreen(id: string) {
  const keep = id === activeId.value ? route.query : {}
  router.push({ name: 'board', params: { ...projectParams(props.project), dashboardId: id }, query: { ...keep, nav: '0' } })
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
})
</script>

<template>
  <div class="dtabs-wrap">
    <div
      ref="stripEl"
      class="dtabs"
      role="tablist"
      aria-label="Project dashboards"
      data-testid="dashboard-tabs"
    >
      <ul class="dtabs-list">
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
        >
          <a
            :ref="collectAnchor"
            :href="tabHref(t.id)"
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
          <button
            v-if="t.id === activeId && onBoard"
            class="dtab-menu"
            type="button"
            :aria-label="`Actions for ${t.name}`"
            :data-testid="`tab-menu-${t.id}`"
            @click.stop="openMenu(t, $event)"
          >
            <TorIcon
              name="more"
              :size="14"
            />
          </button>
        </li>
      </ul>

      <div class="right">
        <!-- the ⟳ refresh control (§5.1): the choice rides ?refresh= so
             a cadence is a shareable link; the doc default is the
             fallback (the label shows the EFFECTIVE mode) -->
        <NDropdown
          v-if="viewing && activeBoard"
          trigger="click"
          placement="bottom-end"
          :options="REFRESH_CHOICES.map((c) => ({ key: c.value, label: c.label }))"
          @select="pickRefresh"
        >
          <button
            class="ctl"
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
             current filters riding along -->
        <button
          v-if="viewing && activeBoard"
          class="ctl icon"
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

        <NPopover
          v-model:show="moreShow"
          trigger="click"
          placement="bottom-end"
          :show-arrow="false"
        >
          <template #trigger>
            <button
              class="more-trigger"
              type="button"
              data-testid="dashboard-more-trigger"
              :aria-expanded="moreShow"
            >
              More
              <TorIcon
                name="chevron-down"
                :size="12"
              />
              <span class="tor-nums">{{ everyRow.length }}</span>
            </button>
          </template>
          <div
            class="more-menu"
            data-testid="dashboard-more"
          >
            <input
              v-model="moreQuery"
              class="more-search"
              type="search"
              placeholder="Search dashboards"
              aria-label="Search dashboards"
              data-testid="more-search"
            >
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
                    class="more-open"
                    type="button"
                    :data-testid="`more-open-${r.id}`"
                    @click="openBoard(r.id)"
                  >
                    <span class="more-name">{{ r.name }}</span>
                    <span class="more-count tor-nums">{{ r.widgets }}</span>
                  </button>
                  <button
                    class="more-pin"
                    type="button"
                    :aria-label="r.pinned ? `Unpin ${r.name}` : `Pin ${r.name}`"
                    :title="r.pinned ? 'Unpin' : 'Pin to tabs'"
                    :data-testid="`more-pin-${r.id}`"
                    @click.stop="togglePin(r)"
                  >
                    <TorIcon
                      :name="r.pinned ? 'pin' : 'pin-off'"
                      :size="13"
                    />
                  </button>
                </li>
              </ul>
            </section>
            <footer class="more-foot">
              <DashboardNewPopover
                :project="props.project"
                @created="moreShow = false"
              />
              <router-link
                class="more-manage"
                :to="{ name: 'dashboards-manage', params: projectParams(props.project) }"
                data-testid="more-manage"
                @click="moreShow = false"
              >
                Manage dashboards
              </router-link>
            </footer>
          </div>
        </NPopover>

        <button
          v-if="viewing && activeBoard"
          class="primary"
          type="button"
          data-testid="dashboard-edit"
          :title="editIsCopy ? 'Creates your personal copy and opens it in edit mode' : undefined"
          @click="startEdit"
        >
          {{ editIsCopy ? 'Edit a copy' : 'Edit' }}
        </button>
      </div>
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
  list-style: none;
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
  border-radius: 1px;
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
a[role='tab']:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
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
  border-radius: 1px 1px 0 0;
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
 * area (WCAG 2.5.8) — padding grows the box, the icon never does */
.dtab-menu {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  margin-left: 1px;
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
.dtab-menu:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.ctl:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.ctl.icon {
  width: 28px;
  padding: 0;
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
.more-trigger:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.more-trigger .tor-nums {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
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
.primary:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>

<style>
/* the More popover content — UNSCOPED: NPopover portals to body */
.more-menu {
  display: flex;
  flex-direction: column;
  width: 320px;
  max-height: 420px;
  overflow-y: auto;
  padding: var(--tor-space-2);
  gap: var(--tor-space-2);
}
.more-search {
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.more-search:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
  letter-spacing: 0.04em;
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
.more-open:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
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
.more-pin:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.more-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  padding-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
}
.more-foot .primary {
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
.more-foot .primary:hover {
  background: var(--color-intent-primary-bg-hover);
}
.more-foot .primary:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.more-manage {
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
}
.more-manage:hover {
  text-decoration: underline;
}
.more-manage:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
  border-radius: var(--tor-radius-control);
}
</style>
