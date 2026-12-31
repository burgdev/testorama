<script setup lang="ts">
/**
 * DashboardGridEditor (add-dashboard-refactoring §3.1–3.4, slice C): the
 * grid-editing half of the old DashboardBuilder — grid-layout-plus on
 * the v2 grid (24 columns × 40px rows, gap 12), the visible lattice and
 * edit chrome from slice A, plus the slice C additions:
 *
 * - KEYBOARD (§3.3, the a11y law): Tab reaches widgets (roving focus on
 *   the grid items), arrows move one cell, Shift+arrows resize one cell
 *   (min sizes per type), Delete removes (with the Undo toast), Enter
 *   opens config, Esc deselects (never discards). Every move announces
 *   through the polite live region ("Nightly trend moved to column 9,
 *   row 4").
 * - UNDO: Ctrl/Cmd+Z undo, Shift+Z redo (the 50-op draft history lives
 *   in useDashboardDraft); Ctrl/Cmd+S saves.
 * - UNDER A FINGER ONE VERB (openspec fix-touch-floors-rest, R4): the
 *   tile's bar draws "Actions for <title>", 44 by 44, whose menu holds
 *   Configure, Duplicate and Remove; with a mouse the three stand as
 *   before. Both forms are in the markup; the pointer picks one.
 * - FIRST-FIT (§3.4): addWidget(type) places at the first free slot
 *   large enough for the type's default size, selects it, opens config,
 *   scrolls it into view, and plays the 320ms accent outline pulse.
 *
 * The draft/undo state is the caller's useDashboardDraft composable —
 * this component owns the gestures, never the history model.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { GridLayout, GridItem } from 'grid-layout-plus'
import { NDropdown, type DropdownOption } from 'naive-ui'
import { useToastStore } from '@/stores/toast'
import {
  DEFAULT_SIZES,
  GAP,
  GRID_COLS,
  MIN_SIZES,
  ROW_H,
  firstFit,
} from '@/lib/dashboardLayout'
import type { DashboardDraft } from '@/composables/useDashboardDraft'
import type { Widget, WidgetDataResult, WidgetType } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'
import WidgetRenderer from './WidgetRenderer.vue'

const props = defineProps<{
  project: string
  draft: DashboardDraft
  results: Map<string, WidgetDataResult>
}>()
const emit = defineEmits<{
  /** selection changed (null = deselected): the builder's panel follows */
  select: [id: string | null]
  change: []
  save: []
}>()

const toast = useToastStore()
const { draft, checkpoint, announce, announcement, undo, redo } = props.draft

const selectedId = ref<string | null>(null)

function select(id: string | null) {
  selectedId.value = id
  emit('select', id)
}

/** §3.3: the body is click-to-select, which OPENS the config panel */
function clickSelect(id: string) {
  select(id)
}

// ── layout plumbing (grid-layout-plus binding) ─────────────────────────

interface LayoutItem { i: string; x: number; y: number; w: number; h: number }

const sameGeom = (a: LayoutItem[], b: LayoutItem[]) =>
  a.length === b.length && a.every((it, j) => it.i === b[j].i && it.x === b[j].x && it.y === b[j].y && it.w === b[j].w && it.h === b[j].h)

/**
 * glp owns its OWN layout array (it clones the prop into an internal
 * ref, compacts at mount, and emits update:layout with ITS objects —
 * a computed wired straight into v-model fights that loop). The two
 * watchers sync draft ⇄ glp with an equality guard: external mutations
 * (keyboard, undo/redo, add/remove) flow draft→glp as a FRESH array
 * (glp watches the prop reference); gestures and glp's own adjustments
 * flow glp→draft. vertical-compact is OFF: arrow-key moves are precise,
 * a gap above a moved widget stays (compaction is a migration-time
 * concern; the old builder's compact would silently snap a lone
 * ArrowDown right back up).
 */
const glpLayout = ref<LayoutItem[]>([])

// draft → glp: every external mutation lands as a fresh array reference
watch(
  () => draft.value.widgets.map((w) => ({ i: w.id, ...w.gridPos })),
  (items) => {
    if (sameGeom(items, glpLayout.value)) return
    glpLayout.value = items
  },
  { immediate: true },
)

// glp → draft: gestures (drag/resize) and glp's internal adjustments
watch(
  glpLayout,
  (items) => {
    for (const it of items) {
      const w = draft.value.widgets.find((x) => x.id === it.i)
      if (w && (w.gridPos.x !== it.x || w.gridPos.y !== it.y || w.gridPos.w !== it.w || w.gridPos.h !== it.h)) {
        w.gridPos = { x: it.x, y: it.y, w: it.w, h: it.h }
      }
    }
  },
  { deep: true },
)

/** clamp a rect to the v2 grid + the type's minimum (§3.1): x is
 *  bounded by the rect's OWN width (x + w ≤ 24 — clamping against the
 *  type minimum let a wide widget land past the right edge, and the
 *  save then failed server validGrid), w never exceeds the grid. */
function clampRect(w: Widget, pos: { x: number; y: number; w: number; h: number }) {
  const min = MIN_SIZES[w.type]
  const cw = Math.max(min.w, Math.min(pos.w, GRID_COLS))
  return {
    x: Math.max(0, Math.min(pos.x, GRID_COLS - cw)),
    y: Math.max(0, pos.y),
    w: cw,
    h: Math.max(min.h, pos.h),
  }
}

/** does a candidate rect collide with any OTHER widget? */
function collides(id: string, rect: { x: number; y: number; w: number; h: number }): boolean {
  return draft.value.widgets.some(
    (o) =>
      o.id !== id &&
      rect.x < o.gridPos.x + o.gridPos.w &&
      o.gridPos.x < rect.x + rect.w &&
      rect.y < o.gridPos.y + o.gridPos.h &&
      o.gridPos.y < rect.y + rect.h,
  )
}

// ── widget ops: add (first-fit §3.4), duplicate, remove ────────────────

let seq = 0
const newId = () => `w${Date.now().toString(36)}${(seq++).toString(36)}`

const pulseId = ref<string | null>(null)
let pulseTimer: ReturnType<typeof setTimeout> | undefined

/** + Add widget (§3.4): first free slot for the type's default size,
 *  select, open config, scroll into view, the 320ms accent pulse */
function addWidget(type: WidgetType) {
  const size = DEFAULT_SIZES[type]
  const id = newId()
  // the first-fit placement over the CURRENT draft geometry — the ONE
  // lib implementation (dashboardLayout.firstFit), not a local re-run
  const pos = firstFit(draft.value.widgets, size.w, size.h)
  checkpoint()
  const defaults: Record<WidgetType, Partial<Widget['query']>> = {
    kpi: { source: 'runs', metric: 'pass_rate' },
    'verdict-trend': { source: 'runs', window: { limit: 30 } },
    'verdict-pie': { source: 'runs' },
    'counts-bar': { source: 'runs', groupBy: 'verdict' },
    'metric-line': { source: 'metrics' },
    'quality-stack': { source: 'runs', window: { limit: 60 } },
  }
  draft.value.widgets.push({
    id,
    type,
    title: undefined,
    gridPos: pos,
    query: { source: 'runs', ...defaults[type] } as Widget['query'],
  })
  select(id)
  emit('change')
  announce(`Added a ${type} widget at column ${pos.x + 1}, row ${pos.y + 1}`)
  // scroll into view + the 320ms accent outline pulse (§3.4)
  void nextTick(() => {
    const el = itemEls.get(id)
    // jsdom has no scrollIntoView — the guard keeps the pulse working there
    el?.scrollIntoView?.({ block: 'nearest', behavior: 'smooth' })
    pulseId.value = id
    clearTimeout(pulseTimer)
    pulseTimer = setTimeout(() => (pulseId.value = null), 340)
  })
}

function duplicateWidget(id: string) {
  const src = draft.value.widgets.find((w) => w.id === id)
  if (!src) return
  const nid = newId()
  const maxRow = Math.max(0, ...draft.value.widgets.map((w) => w.gridPos.y + w.gridPos.h))
  checkpoint()
  const size = DEFAULT_SIZES[src.type]
  draft.value.widgets.push({
    ...JSON.parse(JSON.stringify(src)),
    id: nid,
    title: `${src.title || src.type} copy`,
    gridPos: { ...src.gridPos, w: Math.max(size.w, src.gridPos.w), h: Math.max(size.h, src.gridPos.h), y: maxRow },
  })
  select(nid)
  emit('change')
  announce(`Duplicated ${src.title || src.type}`)
}

function removeWidget(id: string) {
  const idx = draft.value.widgets.findIndex((x) => x.id === id)
  if (idx < 0) return
  const w = draft.value.widgets[idx]
  checkpoint()
  draft.value.widgets = draft.value.widgets.filter((x) => x.id !== id)
  if (selectedId.value === id) {
    selectedId.value = null
    emit('select', null)
  }
  emit('change')
  announce(`Removed ${w.title || w.type}`)
  // the Undo toast (§3.3): restore THIS removal directly, never the
  // generic undo() — a later nudge within the 8s window would make
  // undo() pop the wrong entry (review follow-up 1); the snapshot
  // restore splices back at the ORIGINAL index (order preserved) and
  // survives history having moved on
  const restored = { ...w, gridPos: { ...w.gridPos } }
  const at = idx
  toast.success(`Removed ${w.title || w.type}.`, {
    label: 'Undo',
    run: () => {
      if (draft.value.widgets.some((x) => x.id === restored.id)) return
      checkpoint()
      draft.value.widgets = [
        ...draft.value.widgets.slice(0, at),
        restored,
        ...draft.value.widgets.slice(at),
      ]
      emit('change')
      announce(`Restored ${restored.title || restored.type}`)
    },
  })
}

// ── the tile's ONE verb under a finger (openspec fix-touch-floors-rest, R4) ─
// Three verbs need 132 px and the smallest tile has 95: under a coarse pointer
// the bar draws one icon verb, "Actions for" and the widget's title, whose
// menu holds Configure, Duplicate and Remove with the effects they have as
// buttons (the rows carry the buttons' test ids). Both forms are in the markup
// and the pointer picks one by `display` (the style block), so no reader hears
// both.

function tileActions(id: string): DropdownOption[] {
  // Naive types an option's props as Vue's HTMLAttributes, which names no
  // data-* key: the test id rides a typed record (an object literal is
  // checked for unknown keys, a variable is not)
  const row = (key: string, label: string, verb: string): DropdownOption => {
    const props: Record<string, string> = { 'data-testid': `builder-${verb}-${id}` }
    return { key, label, props }
  }
  return [row('configure', 'Configure', 'config'), row('duplicate', 'Duplicate', 'duplicate'), row('remove', 'Remove', 'rm')]
}

function onTileAction(key: string | number, id: string) {
  if (key === 'configure') select(id)
  else if (key === 'duplicate') duplicateWidget(id)
  else if (key === 'remove') removeWidget(id)
}

// ── keyboard: move / resize / delete / config (§3.3, the a11y law) ─────

const itemEls = new Map<string, HTMLElement>()
function setItemEl(id: string, el: unknown) {
  if (el instanceof HTMLElement) itemEls.set(id, el)
  else itemEls.delete(id)
}
onBeforeUnmount(() => itemEls.clear())

function widgetTitle(w: Widget): string {
  return w.title || w.type
}

/** arrows move one cell; Shift+arrows resize one cell (§3.3). Denies
 *  moves that collide or leave the grid; every applied move announces
 *  "«title» moved to column X, row Y" through the live region.
 *
 *  INNER-CONTROL GUARD (review must-fix 3): the handler only acts when
 *  the event target IS the grid item — a focused inner button (Duplicate,
 *  Remove, the edit-bar actions) keeps its own keys (Enter clicks it,
 *  Delete must not nuke the widget underneath).
 *
 *  Shift+arrow semantics: the RIGHT/BOTTOM edges resize (Shift+Right
 *  grows w, Shift+Down grows h) and Shift+Left/Up SHRINK, clamped to
 *  the type's minimum and the grid's right edge (x + w ≤ 24) — left/top
 *  resize is a mouse-gesture concern (the .tor-rz-l/.tor-rz-t handles);
 *  on the keyboard, left/top resize ≡ move. */
function onKeydown(e: KeyboardEvent, id: string) {
  if (e.target !== e.currentTarget) return // inner controls keep their keys
  const w = draft.value.widgets.find((x) => x.id === id)
  if (!w) return
  const meta = e.ctrlKey || e.metaKey
  if (e.key === 'Escape') {
    if (e.defaultPrevented) return
    // Esc deselects — it NEVER discards the draft (§3.3)
    if (selectedId.value !== null) {
      e.preventDefault()
      selectedId.value = null
      emit('select', null)
    }
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    selectedId.value = id
    emit('select', id)
    return
  }
  if (e.key === 'Delete' || e.key === 'Backspace') {
    e.preventDefault()
    removeWidget(id)
    return
  }
  if (meta && (e.key === 'z' || e.key === 'Z')) {
    // the BUILDER's global listener owns undo/redo (it must work from
    // anywhere in edit mode); the item handler lets it bubble
    return
  }
  const dirs: Record<string, [number, number]> = {
    ArrowLeft: [-1, 0],
    ArrowRight: [1, 0],
    ArrowUp: [0, -1],
    ArrowDown: [0, 1],
  }
  const d = dirs[e.key]
  if (!d) return
  e.preventDefault()
  const [dx, dy] = d
  if (e.shiftKey) {
    // resize one cell: Right/Down GROW the right/bottom edges, Left/Up
    // SHRINK them (floored at the type minimum, capped at the grid edge)
    const min = MIN_SIZES[w.type]
    const growW = dx > 0 ? 1 : dx < 0 ? -1 : 0
    const growH = dy > 0 ? 1 : dy < 0 ? -1 : 0
    const targetW = Math.min(Math.max(w.gridPos.w + growW, min.w), GRID_COLS - w.gridPos.x)
    const targetH = Math.max(w.gridPos.h + growH, min.h)
    const next = clampRect(w, { ...w.gridPos, w: targetW, h: targetH })
    if (next.w === w.gridPos.w && next.h === w.gridPos.h) {
      announce(`${widgetTitle(w)} is already at its ${growW || growH < 0 ? 'minimum' : 'edge'}`)
      return
    }
    if (collides(id, next)) {
      announce(`${widgetTitle(w)} cannot resize there`)
      return
    }
    checkpoint()
    w.gridPos = next
    announce(`${widgetTitle(w)} resized to ${next.w} × ${next.h}`)
  } else {
    // move one cell
    const next = clampRect(w, { ...w.gridPos, x: w.gridPos.x + dx, y: w.gridPos.y + dy })
    if (next.x === w.gridPos.x && next.y === w.gridPos.y) return
    if (collides(id, next)) {
      announce(`${widgetTitle(w)} is blocked`)
      return
    }
    checkpoint()
    w.gridPos = next
    announce(`${widgetTitle(w)} moved to column ${next.x + 1}, row ${next.y + 1}`)
  }
  emit('change')
}

// ── the visible lattice (§3.2): geometry from the live width ───────────

const wrapEl = ref<HTMLElement | null>(null)
const wrapWidth = ref(0)
let ro: ResizeObserver | null = null
onMounted(() => {
  if (typeof ResizeObserver === 'undefined' || !wrapEl.value) return
  ro = new ResizeObserver((entries) => {
    for (const e of entries) wrapWidth.value = e.contentRect.width
  })
  ro.observe(wrapEl.value)
})
onBeforeUnmount(() => ro?.disconnect())

/** one column's width at the measured container width (glp's own math) */
const colW = computed(() => (wrapWidth.value > 0 ? (wrapWidth.value - (GRID_COLS - 1) * GAP) / GRID_COLS : 0))

/** fix-audit-cluster-3, finding 10 (the "P." title): the edit bar's
 *  fixed chrome (padding + grip + gap + the three 24px action
 *  buttons ≈ 122px) outruns a narrow tile — the saved kpi spans 4
 *  grid columns ≈ 108px at 820 / 129px at 1440, so flex squeezed the
 *  title to a 13px "P." while the icons rode full-size (the mixed
 *  overflow). Below EDIT_BAR_MIN there is no honest title left: the
 *  bar drops the title AND the grip (drag starts from the whole
 *  bar — drag-allow-from=".edit-bar" — so nothing is lost) and
 *  centers the actions; the item group's aria-label keeps the
 *  identity for assistive tech. */
const EDIT_BAR_MIN = 180
function itemPixelWidth(item: { w: number }): number {
  return item.w * colW.value + (item.w - 1) * GAP
}
function isNarrowItem(item: { w: number }): boolean {
  return colW.value > 0 && itemPixelWidth(item) < EDIT_BAR_MIN
}

const latticeStyle = computed(() => {
  const maxRow = Math.max(0, ...draft.value.widgets.map((w) => w.gridPos.y + w.gridPos.h))
  return {
    '--col-w': `${colW.value > 0 ? colW.value : 0}px`,
    '--row-h': `${ROW_H}px`,
    '--gap': `${GAP}px`,
    'min-height': `${(maxRow + 6) * (ROW_H + GAP)}px`,
  } as Record<string, string>
})

// ── gestures: the size badge (§3.3) ─────────────────────────────────────

const gesture = ref<{ x: number; y: number; w: number; h: number } | null>(null)
function onItemMove(i: string, x: number, y: number) {
  // the FIRST move/resize event of a gesture is the LAST moment the
  // draft still holds the PRE-gesture geometry — the checkpoint goes
  // here (checkpointing at @moved/@resized would snapshot the POST-gesture
  // state, making that drag's undo a no-op)
  if (!gesture.value) checkpoint()
  const it = draft.value.widgets.find((w) => w.id === i)
  if (it) gesture.value = { x, y, w: it.gridPos.w, h: it.gridPos.h }
}
function onItemResize(i: string, h: number, w: number) {
  if (!gesture.value) checkpoint()
  const it = draft.value.widgets.find((w2) => w2.id === i)
  if (it) gesture.value = { x: it.gridPos.x, y: it.gridPos.y, w, h }
}
function clearGesture() {
  gesture.value = null
}

/** drag/resize END = a semantic history boundary (§3.3): checkpoint
 *  BEFORE the committed layout lands — grid-layout-plus mutates the
 *  layout binding after the gesture ends, so the checkpoint goes here */
function onGestureEnd(id: string) {
  const w = draft.value.widgets.find((x) => x.id === id)
  if (w) announce(`${widgetTitle(w)} placed at column ${w.gridPos.x + 1}, row ${w.gridPos.y + 1}, size ${w.gridPos.w} × ${w.gridPos.h}`)
  emit('change')
}

const badgeStyle = computed(() => {
  const g = gesture.value
  if (!g || colW.value <= 0) return null
  const left = g.x * (colW.value + GAP)
  const top = g.y * (ROW_H + GAP)
  return {
    left: `${left}px`,
    top: `${top}px`,
    width: `${g.w * colW.value + (g.w - 1) * GAP}px`,
    height: `${g.h * ROW_H + (g.h - 1) * GAP}px`,
  }
})

/** edge config through resizeOption (the §3.3 spike, slice A): ALL
 *  four edges — left/top adjust x/w and y/h together natively (U2). */
const RESIZE_EDGES = {
  edges: { left: '.tor-rz-l', right: '.tor-rz-r', top: '.tor-rz-t', bottom: '.tor-rz-b' },
} as const

/** minimum sizes per type enforced on grid-layout-plus items (§3.1) */
const minFor = (type: WidgetType) => MIN_SIZES[type]

defineExpose({ selectedId, select, addWidget, duplicateWidget, removeWidget, undo, redo })
</script>

<template>
  <div class="editor">
    <!-- the polite live region (§3.3): every move/resize/add/remove is
         announced; the keyed span re-triggers on identical texts -->
    <div
      class="sr-only"
      aria-live="polite"
      data-testid="grid-live-region"
    >
      <span :key="announcement?.id ?? 0">{{ announcement?.text ?? '' }}</span>
    </div>

    <div
      ref="wrapEl"
      class="gridwrap editing"
      data-testid="builder-grid"
      :style="latticeStyle"
    >
      <GridLayout
        v-model:layout="glpLayout"
        :col-num="GRID_COLS"
        :row-height="ROW_H"
        :margin="[GAP, GAP]"
        :is-draggable="true"
        :is-resizable="true"
        :vertical-compact="false"
        :use-css-transforms="true"
        @layout-updated="clearGesture"
      >
        <GridItem
          v-for="item in glpLayout"
          :key="item.i"
          :x="item.x"
          :y="item.y"
          :w="item.w"
          :h="item.h"
          :i="item.i"
          :min-w="minFor(draft.widgets.find(w => w.id === item.i)!.type).w"
          :min-h="minFor(draft.widgets.find(w => w.id === item.i)!.type).h"
          :class="{ selected: item.i === selectedId, pulse: item.i === pulseId }"
          drag-allow-from=".edit-bar"
          :resize-option="RESIZE_EDGES"
          tabindex="0"
          role="group"
          aria-roledescription="widget"
          :aria-current="item.i === selectedId ? 'true' : undefined"
          :aria-label="`${draft.widgets.find(w => w.id === item.i)?.title || item.i}, column ${item.x + 1}, row ${item.y + 1}, size ${item.w} × ${item.h}`"
          :data-testid="`grid-item-${item.i}`"
          @click="clickSelect(item.i)"
          @keydown="onKeydown($event, item.i)"
          @move="onItemMove"
          @moved="() => { clearGesture(); onGestureEnd(item.i) }"
          @resize="onItemResize"
          @resized="() => { clearGesture(); onGestureEnd(item.i) }"
        >
          <div
            :ref="(el) => setItemEl(item.i, el)"
            class="item-inner"
          >
            <div
              class="edit-bar"
              :class="{ narrow: isNarrowItem(item) }"
            >
              <span
                class="grip"
                aria-hidden="true"
              ><TorIcon
                name="grip"
                :size="16"
              /></span>
              <span class="edit-title">{{ draft.widgets.find(w => w.id === item.i)?.title || item.i }}</span>
              <span class="edit-actions">
                <button
                  class="ebtn"
                  type="button"
                  title="Configure"
                  :aria-label="`Configure ${draft.widgets.find(w => w.id === item.i)?.title ?? item.i}`"
                  :data-testid="`builder-config-${item.i}`"
                  @click.stop="select(item.i)"
                >
                  <TorIcon
                    name="settings"
                    :size="14"
                  />
                </button>
                <button
                  class="ebtn"
                  type="button"
                  title="Duplicate"
                  :aria-label="`Duplicate ${draft.widgets.find(w => w.id === item.i)?.title ?? item.i}`"
                  :data-testid="`builder-duplicate-${item.i}`"
                  @click.stop="duplicateWidget(item.i)"
                >
                  <TorIcon
                    name="copy"
                    :size="14"
                  />
                </button>
                <button
                  class="ebtn danger"
                  type="button"
                  title="Remove"
                  :aria-label="`Remove ${draft.widgets.find(w => w.id === item.i)?.title ?? item.i}`"
                  :data-testid="`builder-rm-${item.i}`"
                  @click.stop="removeWidget(item.i)"
                >
                  <TorIcon
                    name="trash"
                    :size="14"
                  />
                </button>
              </span>
              <!-- under a finger ONE verb stands beside them (R4): the drag
                   bar is its parent, so the tap never selects the tile -->
              <span class="edit-more">
                <NDropdown
                  trigger="click"
                  placement="bottom-end"
                  :options="tileActions(item.i)"
                  @select="(key: string | number) => onTileAction(key, item.i)"
                >
                  <button
                    class="ebtn"
                    type="button"
                    :aria-label="`Actions for ${draft.widgets.find(w => w.id === item.i)?.title ?? item.i}`"
                    :data-testid="`builder-actions-${item.i}`"
                    @click.stop
                  >
                    <TorIcon
                      name="more"
                      :size="14"
                    />
                  </button>
                </NDropdown>
              </span>
            </div>
            <div class="edit-body">
              <!-- R7.4 (DSH-10): the edit bar is the tile's name and its
                   verbs — the preview renders no title row at all -->
              <WidgetRenderer
                :widget="draft.widgets.find(w => w.id === item.i)!"
                :result="results.get(item.i)"
                :title-row="false"
              />
            </div>
          </div>
          <span class="tor-rz-e tor-rz-l" />
          <span class="tor-rz-e tor-rz-r" />
          <span class="tor-rz-e tor-rz-t" />
          <span class="tor-rz-e tor-rz-b" />
          <span class="tor-rz-c tor-rz-r tor-rz-b" />
        </GridItem>
      </GridLayout>
      <p
        v-if="!draft.widgets.length"
        class="empty-hint"
      >
        The grid is open: add a widget with Add widget above.
      </p>
      <div
        v-if="badgeStyle"
        class="size-badge tor-mono"
        :style="badgeStyle"
        data-testid="builder-size-badge"
      >
        <span>{{ gesture?.w }} × {{ gesture?.h }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.editor {
  min-width: 0;
}
/* the polite live region: visible to AT, invisible to sighted users */
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}

/* ── the visible lattice (§3.2) — lanes behind the items, fading in ───── */
.gridwrap {
  position: relative;
  min-width: 0;
  border-radius: var(--tor-radius-pane);
}
.gridwrap.editing {
  outline: 1px dashed var(--color-border-default);
  outline-offset: 6px;
  --vgl-item-dragging-opacity: 0.92;
  --vgl-item-resizing-opacity: 0.92;
  --vgl-item-dragging-z-index: 30;
  --vgl-item-resizing-z-index: 30;
}
.gridwrap.editing::before {
  content: '';
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    repeating-linear-gradient(to right,
      var(--tor-grid-lane) 0 var(--col-w),
      transparent var(--col-w) calc(var(--col-w) + var(--gap))),
    repeating-linear-gradient(to bottom,
      transparent 0 var(--row-h),
      var(--tor-grid-line) var(--row-h) calc(var(--row-h) + 1px),
      transparent calc(var(--row-h) + 1px) calc(var(--row-h) + var(--gap)));
  border-radius: var(--tor-radius-pane);
  opacity: 1;
  transition: opacity var(--tor-motion-base) var(--tor-ease-out);
  z-index: 0;
}
@starting-style {
  .gridwrap.editing::before {
    opacity: 0;
  }
}

:deep(.vgl-item) {
  position: relative;
  display: flex;
  flex-direction: column;
}
:deep(.vgl-item:not(.vgl-item--dragging):not(.vgl-item--resizing)) {
  transition: transform var(--tor-motion-base) var(--tor-ease-out);
}
:deep(.vgl-item--dragging),
:deep(.vgl-item--resizing) {
  box-shadow: var(--tor-shadow-overlay);
}
:deep(.vgl-item.selected) {
  /* a STATE mark (the builder's selected widget), not focus — painted
   * as a shadow ring so no component focus-ring outline survives the
   * sweep; focus is the global outline (the rule right below) */
  box-shadow: 0 0 0 1px var(--color-focus-ring);
  border-radius: var(--tor-radius-card);
  z-index: 10;
}
:deep(.vgl-item:focus-visible) {
  border-radius: var(--tor-radius-card);
}
/* the one-shot 320ms accent pulse on first-fit placement (§3.4) —
 * transform/opacity only, and skipped entirely under reduced motion */
:deep(.vgl-item.pulse) {
  /* S6b (L12): the one-shot placement pulse collapses onto the shared
   * tor-flash preset (§6.5 — the 23 local keyframes die into the
   * base.css set; a background flash reads as clearly as the outline
   * ring and survives forced-colors better) */
  animation: tor-flash var(--tor-motion-slow) var(--tor-ease-out);
}
@media (prefers-reduced-motion: reduce) {
  :deep(.vgl-item.pulse) {
    animation: none;
    outline: 2px solid var(--color-intent-primary-bg);
    outline-offset: 3px;
  }
}

:deep(.vgl-item__resizer) {
  display: none;
}
.item-inner {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}

/* ── the always-on edit bar (§3.3) ─────────────────────────────────────── */
:deep(.vgl-item .edit-bar) {
  display: flex;
  align-items: center;
  gap: 6px;
  height: var(--tor-control-h);
  flex: none;
  padding: 0 6px;
  cursor: grab;
  background: var(--color-bg-raised);
  border-bottom: 1px solid var(--color-border-subtle);
}
:deep(.vgl-item--dragging .edit-bar) {
  cursor: grabbing;
}
/* the narrow-tile edit bar (finding 10): no honest title fits —
 * actions centered, identity rides the item group's aria-label */
:deep(.vgl-item .edit-bar.narrow) {
  justify-content: center;
}
:deep(.vgl-item .edit-bar.narrow) .grip,
:deep(.vgl-item .edit-bar.narrow) .edit-title {
  display: none;
}
.grip {
  display: inline-flex;
  color: var(--color-text-muted);
}
.edit-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.edit-actions {
  display: inline-flex;
  gap: 2px;
}
/* the tile's one verb (openspec fix-touch-floors-rest, R4): a finger's
   form, hidden from a mouse. Under a coarse pointer the bar draws the one,
   44 by 44 at its right end, and the three stand `display: none`: both are
   in the markup, the pointer picks one, so no reader hears both */
.edit-more {
  display: none;
}
@media (pointer: coarse) {
  :deep(.vgl-item .edit-bar) {
    height: 44px;
  }
  .edit-actions {
    display: none;
  }
  .edit-more {
    display: inline-flex;
  }
  /* the bar is the drag handle: the verb takes the BOX floor, 44 by 44 (a
     band over the bar would take the handle's own taps) */
  .edit-more .ebtn {
    width: 44px;
    height: 44px;
  }
  /* the narrow-tile law keeps its threshold (no title, no grip); the verb
     stands at the right end and the rest of the bar stays the handle */
  :deep(.vgl-item .edit-bar.narrow) {
    justify-content: flex-end;
  }
}
.ebtn {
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
}
.ebtn:hover,
.ebtn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ebtn.danger:hover,
.ebtn.danger:focus-visible {
  color: var(--color-status-failed-text);
  background: var(--color-status-failed-bg-subtle);
}
.edit-body {
  flex: 1;
  min-height: 0;
}

/* ── the visible resize grips (§3.3) ──────────────────────────────────── */
.tor-rz-e {
  position: absolute;
  z-index: 6;
}
.tor-rz-e.tor-rz-r {
  top: 6px;
  bottom: 6px;
  right: -3px;
  width: 6px;
  cursor: col-resize;
}
/* U2: the LEFT/TOP edges mirror right/bottom — glp adjusts x/w and
 * y/h together natively (the resizeOption edges config carries them) */
.tor-rz-e.tor-rz-l {
  top: 6px;
  bottom: 6px;
  left: -3px;
  width: 6px;
  cursor: col-resize;
}
.tor-rz-e.tor-rz-t {
  left: 6px;
  right: 6px;
  top: -3px;
  height: 6px;
  cursor: row-resize;
}
/* under a finger the top handle stops short of the verb (R4): it covered
   3 px of it, and a tap 1 px inside its upper edge reached the handle */
@media (pointer: coarse) {
  .tor-rz-e.tor-rz-t {
    right: 56px;
  }
}
.tor-rz-e.tor-rz-b {
  left: 6px;
  right: 6px;
  bottom: -3px;
  height: 6px;
  cursor: row-resize;
}
.tor-rz-e.tor-rz-r::after,
.tor-rz-e.tor-rz-l::after,
.tor-rz-e.tor-rz-b::after,
.tor-rz-e.tor-rz-t::after {
  content: '';
  position: absolute;
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
  background: var(--color-focus-ring);
}
.tor-rz-e.tor-rz-r::after {
  top: 0;
  bottom: 0;
  right: 2px;
  width: 2px;
}
.tor-rz-e.tor-rz-l::after {
  top: 0;
  bottom: 0;
  left: 2px;
  width: 2px;
}
.tor-rz-e.tor-rz-b::after {
  left: 0;
  right: 0;
  bottom: 2px;
  height: 2px;
}
.tor-rz-e.tor-rz-t::after {
  left: 0;
  right: 0;
  top: 2px;
  height: 2px;
}
.tor-rz-e:hover::after,
.tor-rz-e:focus-visible::after {
  opacity: 1;
}
.tor-rz-c {
  position: absolute;
  right: -4px;
  bottom: -4px;
  z-index: 7;
  width: 20px;
  height: 20px;
  cursor: nwse-resize;
}
.tor-rz-c::before,
.tor-rz-c::after {
  content: '';
  position: absolute;
  width: 12px;
  height: 1.5px;
  border-radius: var(--tor-radius-control);
  background: color-mix(in oklab, var(--color-text-muted) 70%, transparent);
  right: 4px;
  transition: background var(--tor-motion-fast) var(--tor-ease-out);
}
.tor-rz-c::before {
  bottom: 7px;
  transform: rotate(-45deg);
}
.tor-rz-c::after {
  bottom: 4px;
  transform: rotate(-45deg);
}
.tor-rz-c:hover::before,
.tor-rz-c:hover::after,
.tor-rz-c:focus-visible::before,
.tor-rz-c:focus-visible::after {
  background: var(--color-intent-primary-text);
}

/* ── the drop target (§3.3): placeholder + size badge ─────────────────── */
:deep(.vgl-item--placeholder) {
  background: var(--tor-grid-target-bg);
  border: 1.5px dashed var(--tor-grid-target-border);
  border-radius: var(--tor-radius-card);
  z-index: 1;
}
.size-badge {
  position: absolute;
  z-index: 40;
  pointer-events: none;
  display: flex;
  justify-content: flex-end;
}
.size-badge > span {
  padding: 2px 8px;
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  box-shadow: var(--tor-shadow-sm);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-secondary);
}
.empty-hint {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  pointer-events: none;
}
</style>
