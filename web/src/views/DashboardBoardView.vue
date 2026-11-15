<script setup lang="ts">
/**
 * DashboardBoardView (M5 → add-dashboard-refactoring §2.1, slice B): ONE
 * custom dashboard under the shell — the same component serves both
 * nested children: `board` (view) and `board-edit` (the builder). Edit
 * is a ROUTE now (shareable URL, Back exits, and the leave guard owns
 * unsaved drafts: onBeforeRouteLeave raises the INLINE confirm bar,
 * never window.confirm). All data flows through the dashboards store
 * (the list is visibility-scoped and carries docs, so no per-board
 * fetch); the old ?edit=1 query (slice A's create flow) redirects onto
 * the edit route once, so old links keep working.
 *
 * SLICE D (§5.1–5.2): ?nav=0 renders the BARE board (App.vue strips
 * the shell; the slim BoardBareHeader replaces the normal header, the
 * filter bar collapses into its read-only chips); &tv=1 scales the
 * board root (--tor-dash-scale 1.25) and hides every interactive
 * affordance; ?focus=<wid> renders one widget across the full board
 * area (Esc/Back return); the auto-refresh cadence (?refresh=, min
 * 30s, overriding the doc default) and the SSE run-finish trigger ride
 * useBoardAutoRefresh.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter, type RouteLocationNormalized } from 'vue-router'
import { NDropdown } from 'naive-ui'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import { relTime } from '@/lib/format'
import { selectionFromQuery, type FilterSelection } from '@/lib/dashboardFilters'
import { effectiveRefreshMode, modeIsLive, useBoardAutoRefresh } from '@/components/dashboards/boardRefresh'
import { useViewport } from '@/lib/viewport'
import { TV_SCALE } from '@/components/dashboards/tvScale'
import TorIcon from '@/components/TorIcon.vue'
import DashboardRuntime from '@/components/dashboards/DashboardRuntime.vue'
import DashboardFilterBar from '@/components/dashboards/DashboardFilterBar.vue'
import DashboardBuilder from '@/components/dashboards/DashboardBuilder.vue'
import BoardBareHeader from '@/components/dashboards/BoardBareHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import type { Dashboard } from '@/api/types'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const toast = useToastStore()

const project = computed(() => (route.params.project as string) ?? '')
const dashboardId = computed(() => (route.params.dashboardId as string) ?? '')
/** edit mode IS the route (§2.1) */
const editing = computed(() => route.name === 'board-edit')

const loading = computed(() => store.projects[project.value]?.loading ?? false)
const dashboard = computed<Dashboard | null>(() => store.board(project.value, dashboardId.value))
const saving = ref(false)

const canMaintain = computed(() => store.canMaintain(project.value))

/** editing a project board the caller cannot maintain forks it (§2.5):
 *  "Edit a copy" POSTs a personal copy and opens edit on THAT — the
 *  "editor saves personal, not project" scenario made visible. */
const editIsCopy = computed(() => dashboard.value?.scope === 'project' && !canMaintain.value)

async function load() {
  // HOT BUG GUARD: empty params never load (the URL would 404 on a
  // collapsed double-slash; better to show the honest not-found state)
  if (!project.value || !dashboardId.value) return
  await store.load(project.value)
}

onMounted(load)
watch([project, dashboardId], load)

/** the /edit ROUTE entry gate: a URL-visited edit of a project board
 *  the caller cannot maintain never mounts the builder (startEdit's
 *  fork is the UI gate, but the route itself must hold it too) — the
 *  visitor lands on the view, whose Edit button offers the fork.
 *  COMPACT (R4, owner ruling D4 — verbatim "Hidden"): the drag/resize
 *  builder does not exist at ≤640, so an /edit URL on a phone lands on
 *  the view the same way; the More sheet's "Edit needs a wider screen"
 *  note is the honest signpost */
const { compact } = useViewport()
watch(
  () => [editing.value, dashboard.value?.id, editIsCopy.value, compact.value] as const,
  ([edits, , isCopy, atCompact]) => {
    if (edits && (isCopy || atCompact) && dashboard.value) {
      router.replace({ name: 'board', params: { ...projectParams(project.value), dashboardId: dashboardId.value } })
    }
  },
  { immediate: true },
)

/** the slice A create flow pushed ?edit=1 — redirect onto the edit route
 *  once so old links keep working (consumed: a refresh opens view mode) */
onMounted(() => {
  if (route.name === 'board' && route.query.edit === '1') {
    router.replace({ name: 'board-edit', params: { ...projectParams(project.value), dashboardId: dashboardId.value }, query: {} })
  }
})

async function startEdit() {
  if (!dashboard.value) return
  if (editIsCopy.value) {
    try {
      const copy = await store.makePersonalCopy(project.value, dashboard.value.id)
      if (copy) {
        toast.success('Your copy was created. Edits save there, the project board stays put')
        router.push({ name: 'board-edit', params: { ...projectParams(project.value), dashboardId: copy.id } })
      }
    } catch (err) {
      toast.error(`Copy not created: ${(err as Error).message}`)
    }
    return
  }
  router.push({ name: 'board-edit', params: { ...projectParams(project.value), dashboardId: dashboard.value.id } })
}

/** save the doc, then leave to the view route (or the guard's
 *  original target when the leave-confirm bar initiated the save) */
async function saveDoc(doc: Dashboard['doc'], target?: RouteLocationNormalized | null) {
  if (!dashboard.value || !doc) return
  saving.value = true
  try {
    await store.saveDoc(project.value, dashboard.value.id, doc)
    toast.success('Dashboard saved')
    leaveBypass = true
    if (target) await router.push(target)
    else await router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: dashboard.value.id } })
  } catch (err) {
    // §3.4: a 400 highlights the NAMED widget inline (no hint copy)
    const msg = (err as Error).message
    toast.error(`Not saved: ${msg}`)
    builder.value?.selectWidgetFromError(msg)
  } finally {
    saving.value = false
    leaveBypass = false
  }
}

// ── the unsaved-draft leave guard (§2.1): inline confirm, never modal ──

const builder = ref<InstanceType<typeof DashboardBuilder> | null>(null)
const confirmLeave = ref(false)
const keepBtn = ref<HTMLButtonElement | null>(null)
let leaveBypass = false
let pendingTo: RouteLocationNormalized | null = null

onBeforeRouteLeave((to) => {
  if (leaveBypass || !editing.value) return true
  if (!builder.value?.dirty) return true
  // block and raise the inline confirm bar (never window.confirm)
  pendingTo = to
  confirmLeave.value = true
  return false
})

function keepEditing() {
  confirmLeave.value = false
  pendingTo = null
}

/** the bar takes focus when it appears (ux-overhaul, major 8): a confirm
 *  that never reads as focused is an a11y hole — focus lands on Keep
 *  editing, the SAFE action (Esc is its twin: cancel = stay here) */
watch(confirmLeave, (up) => {
  if (!up) return
  void nextTick(() => keepBtn.value?.focus())
})

async function discardAndLeave() {
  const to = pendingTo
  pendingTo = null
  confirmLeave.value = false
  leaveBypass = true
  try {
    if (to) await router.push(to)
    else await router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: dashboardId.value } })
  } finally {
    leaveBypass = false
  }
}

async function saveAndLeave() {
  // ONE save (ux-overhaul, blocker 3): the guard's Save runs the same
  // normalized doc the toolbar Save emits, but THROUGH saveDoc directly —
  // builder.save() would emit 'save' first and double-PUT the doc (two
  // toasts, two navigations racing)
  const doc = builder.value?.normalized()
  if (!doc) {
    void discardAndLeave()
    return
  }
  confirmLeave.value = false
  const to = pendingTo
  pendingTo = null
  await saveDoc(doc, to)
}

/** the builder's Cancel is an explicit discard: leave immediately */
function cancelEdit() {
  leaveBypass = true
  router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: dashboardId.value } })
}

// ── the header menu: the scope moves (§2.5) ────────────────────────────

const boardMenu = computed(() => {
  const items: { key: string; label: string; disabled?: boolean }[] = []
  if (dashboard.value?.scope === 'personal') {
    items.push({ key: 'publish', label: 'Publish to project', disabled: !canMaintain.value })
  }
  if (dashboard.value?.scope === 'project') {
    items.push({ key: 'copy', label: 'Make a personal copy' })
  }
  return items
})

async function onBoardMenu(key: string) {
  const d = dashboard.value
  if (!d) return
  try {
    if (key === 'publish') {
      await store.publishToProject(project.value, d.id)
      toast.success(`"${d.doc?.name ?? d.name}" is now shared with the project`)
    } else if (key === 'copy') {
      const copy = await store.makePersonalCopy(project.value, d.id)
      if (copy) {
        toast.success(`Your copy of "${d.doc?.name ?? d.name}" was created`)
        router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: copy.id } })
      }
    }
  } catch (err) {
    toast.error(`Not done: ${(err as Error).message}`)
  }
}

defineExpose({ startEdit, onBoardMenu, saveDoc, cancelEdit, editing })

// ── the filter bar (§4): the viewer's selections live in the URL — a
// filtered board is shareable; the runtime composes them client-side
const filterSelection = computed<FilterSelection>(() =>
  dashboard.value?.doc
    ? selectionFromQuery(route.query as Record<string, unknown>, dashboard.value.doc)
    : { vars: {}, adhoc: '' },
)

// ── SLICE D: the bare board, TV mode, focus-in-place, auto-refresh ────

/** ?nav=0 (on the board route): the fullscreen board — App.vue serves
 *  the embed shell and the shell hides the tab strip; this view swaps
 *  its normal header for the slim BoardBareHeader (§5.1) */
const bare = computed(() => route.name === 'board' && route.query.nav === '0')

/** the root's RUNTIME token overrides (the one sanctioned --tor-*
 * override lane — static definitions live in tokens.css only, the
 * token-lint law): tv multiplies the board's text (--tor-dash-scale
 * 1.25, §5.1); the bare board owns its viewport, so the in-place
 * focus surface sizes against its SHORTER offset (--tor-focus-h — the
 * fixed TV header overlays the board, the shell's default offset
 * would leave the focused widget clipped under it). */
const rootStyle = computed<Record<string, string>>(() => {
  const s: Record<string, string> = {}
  if (tv.value) s['--tor-dash-scale'] = String(TV_SCALE)
  if (bare.value) s['--tor-focus-h'] = 'calc(100dvh - 150px)'
  return s
})
/** &tv=1: the TV/kiosk scale + no interactive affordances (§5.1) */
const tv = computed(() => bare.value && route.query.tv === '1')
/** ?focus=<wid>: one widget across the full board area (§5.2) */
const focusId = computed(() => (typeof route.query.focus === 'string' ? route.query.focus : ''))

/** the auto-refresh cadence: the ?refresh= token (min 30s) overrides
 *  the doc's stored default; active only in view mode (§5.1) */
const refreshMode = computed(() => effectiveRefreshMode(route.query.refresh, dashboard.value?.doc?.refresh))
useBoardAutoRefresh({
  project: () => project.value,
  mode: () => refreshMode.value,
  active: () => !editing.value && !!dashboard.value,
})

/** Exit the bare board (§5.1): back to nav on — the board route minus
 *  the nav/tv tokens, every filter (and focus) param riding along */
function exitBare() {
  const q: Record<string, unknown> = { ...route.query }
  delete q.nav
  delete q.tv
  void router.replace({ query: q as Record<string, string | undefined> })
}

/** leave focus-in-place (§5.2): Esc clears the param (replace — no
 *  history spam); Back works too (View larger pushed the param) */
function exitFocus() {
  const q: Record<string, unknown> = { ...route.query }
  delete q.focus
  void router.replace({ query: q as Record<string, string | undefined> })
}

/** the widget menu's View larger (§5.2): a ROUTE state, not a modal —
 *  push so Back returns (Esc is the twin) */
function viewLarger(wid: string) {
  void router.push({ query: { ...route.query, focus: wid } as Record<string, string | undefined> })
}

/** the widget menu's Copy embed code (§5.2): the iframe snippet for
 *  the SAME-ORIGIN embed route (frame-ancestors 'self' is the boundary;
 *  the viewer's cookie authenticates — §5.3, no new auth) */
function embedSnippet(wid: string): string {
  const w = dashboard.value?.doc?.widgets.find((x) => x.id === wid)
  const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;')
  const title = esc(w?.title || dashboard.value?.doc?.name || 'Dashboard widget')
  const src = `${window.location.origin}/projects/${encodeURIComponent(project.value)}/dashboards/${encodeURIComponent(dashboardId.value)}/widgets/${encodeURIComponent(wid)}?nav=0`
  return `<iframe src="${src}" width="600" height="320" frameborder="0" title="${title}"></iframe>`
}

async function copyEmbed(wid: string) {
  const snippet = embedSnippet(wid)
  try {
    await navigator.clipboard.writeText(snippet)
    toast.success('Embed code copied')
  } catch {
    toast.error('The clipboard refused the copy — your browser blocked it')
  }
}

/** Esc returns from focus-in-place (§5.2) and exits the bare/TV board
 *  (ux-overhaul, major 8): focus wins (the narrower escape), then bare.
 *  defaultPrevented guards the Esc a popover/dropdown already consumed;
 *  the builder's own Esc (deselect) lives on the board-edit route where
 *  focus/bare never apply */
function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape' || e.defaultPrevented) return
  // the text-entry guard (review fix-first 3, the consequence-strip bug
  // class): TorFilter's popover dismissal consumes Esc WITHOUT
  // preventDefault — an Esc aimed at an input/textarea/select/
  // contenteditable never steals focus/bare mode from under the cursor
  const t = e.target
  if (
    t instanceof HTMLElement &&
    (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable)
  ) {
    return
  }
  if (focusId.value) {
    exitFocus()
    return
  }
  if (bare.value) exitBare()
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))

/** a dirty draft also guards the tab/window close itself (ux-overhaul,
 *  major 8): the leave bar only covers in-app routes — beforeunload is
 *  the browser's own unsaved-changes prompt, armed only while dirty */
function onBeforeUnload(e: BeforeUnloadEvent) {
  if (!editing.value || !builder.value?.dirty) return
  e.preventDefault()
  e.returnValue = ''
}
onMounted(() => window.addEventListener('beforeunload', onBeforeUnload))
onBeforeUnmount(() => window.removeEventListener('beforeunload', onBeforeUnload))
</script>

<template>
  <section
    class="view"
    :class="{ bare, tv }"
    :style="rootStyle"
  >
    <!-- the inline unsaved-changes confirm bar (replaces window.confirm).
         Esc = Keep editing (the safe action); focus lands on that button
         when the bar appears (ux-overhaul, major 8) -->
    <div
      v-if="confirmLeave"
      class="leave-bar"
      data-testid="unsaved-confirm"
      role="alertdialog"
      aria-label="Unsaved changes"
      @keydown.esc.stop.prevent="keepEditing"
    >
      <span class="leave-text">Unsaved changes on "{{ dashboard?.doc?.name ?? dashboard?.name }}"</span>
      <span class="leave-actions">
        <button
          ref="keepBtn"
          class="ghost"
          type="button"
          data-testid="unsaved-keep"
          @click="keepEditing"
        >
          Keep editing
        </button>
        <button
          class="ghost"
          type="button"
          data-testid="unsaved-discard"
          @click="discardAndLeave"
        >
          Discard
        </button>
        <button
          class="primary"
          type="button"
          data-testid="unsaved-save"
          :disabled="saving"
          @click="saveAndLeave"
        >
          {{ saving ? 'saving…' : 'Save' }}
        </button>
      </span>
    </div>

    <!-- the filter bar (§4.1): one row DIRECTLY under the tabs (the
         design's strip composition: tabs, filter bar, board); collapses
         to a single + Filter when the board declares nothing. Edit mode
         mounts its own draft-bound bar inside the builder. The BARE
         board hides it — its read-only chips ride the slim header. -->
    <DashboardFilterBar
      v-if="dashboard?.doc && !editing && !bare"
      :project="project"
      :doc="dashboard.doc"
      quick-chips
      data-testid="board-filter-bar"
    />

    <!-- the BARE board header (§5.1): the slim 40px chrome — board name,
         read-only filter chips, the updated stamp + live dot, Exit and
         browser fullscreen. TV mode overlays + auto-hides inside it. -->
    <BoardBareHeader
      v-if="dashboard && bare"
      :name="dashboard.doc?.name ?? dashboard.name"
      :doc="dashboard.doc!"
      :selection="filterSelection"
      :updated-at="dashboard.updatedAt"
      :live="modeIsLive(refreshMode)"
      :tv="tv"
      @exit="exitBare"
    />

    <header
      v-if="dashboard && !bare"
      class="head"
    >
      <div class="head-main">
        <h1 class="title">
          {{ dashboard.doc?.name ?? dashboard.name }}
        </h1>
        <!-- the scope mark (§2.5): icon + label, muted, no status hue -->
        <span
          class="scope-mark"
          :data-scope="dashboard.scope"
        >
          <TorIcon
            :name="dashboard.scope === 'project' ? 'users' : 'user'"
            :size="13"
          />
          {{ dashboard.scope === 'project' ? 'Shared with project' : 'Only you' }}
        </span>
      </div>
      <span
        v-if="saving"
        class="state"
      >saving…</span>
      <NDropdown
        v-if="boardMenu.length"
        :options="boardMenu"
        trigger="click"
        @select="onBoardMenu"
      >
        <button
          class="iconbtn"
          type="button"
          aria-label="Dashboard actions"
          data-testid="board-menu"
        >
          <TorIcon
            name="more"
            :size="16"
          />
        </button>
      </NDropdown>
    </header>

    <p
      v-if="loading"
      class="state"
    >
      Loading dashboard…
    </p>
    <p
      v-else-if="!dashboard"
      class="state bad"
    >
      Dashboard not found.
      <router-link :to="{ name: 'dashboards', params: projectParams(project) }">
        Back to dashboards
      </router-link>
    </p>

    <template v-else-if="dashboard.doc">
      <template v-if="!editing">
        <!-- the EMPTY board (ux-overhaul, major 8): a teaching empty
             state, never a blank grid — the Edit verb is the one teal
             action (DESIGN.md empty-state law) -->
        <EmptyState
          v-if="!dashboard.doc.widgets.length"
          data-testid="board-empty"
          title="This board is empty"
          hint="Widgets you add in edit mode appear here."
        >
          <button
            v-if="!bare && !tv && !compact"
            class="verb"
            type="button"
            data-testid="board-empty-edit"
            @click="startEdit"
          >
            {{ editIsCopy ? 'Edit a copy' : 'Add widgets' }}
          </button>
        </EmptyState>
        <DashboardRuntime
          v-else
          :key="`rt-${dashboard.id}-${dashboard.updatedAt}`"
          :project="project"
          :doc="dashboard.doc"
          :selection="filterSelection"
          :dashboard-id="dashboard.id"
          :focus="focusId || undefined"
          :tv="tv"
          @view-larger="viewLarger"
          @copy-embed="copyEmbed"
          @exit-focus="exitFocus"
        />
      </template>
      <DashboardBuilder
        v-else-if="!editIsCopy"
        ref="builder"
        :project="project"
        :doc="dashboard.doc"
        :dashboard-id="dashboard.id"
        @save="(doc: Dashboard['doc']) => saveDoc(doc)"
        @cancel="cancelEdit"
      />
    </template>

    <p
      v-if="dashboard && !editing && !bare"
      class="foot-meta"
    >
      {{ dashboard.doc?.widgets.length ?? 0 }} widget{{ (dashboard.doc?.widgets.length ?? 0) === 1 ? '' : 's' }} · updated {{ relTime(dashboard.updatedAt) }}
    </p>
  </section>
</template>

<style scoped>
.view {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  min-width: 0;
}
/* the BARE board (§5.1): App.vue's embed shell owns the viewport, so
 * this view pads itself and the board area breathes — the normal view
 * gets its padding from the shell's content column */
.view.bare {
  gap: var(--tor-space-2);
  padding: 0 0 var(--tor-space-4);
  /* the TV header overlays the board (fixed): the focus-surface height
   * override rides the root's runtime :style binding (rootStyle) — no
   * component-local --tor-* definition (token-lint law) */
}
.view.bare .runtime {
  padding: var(--tor-space-3) var(--tor-space-4) 0;
}
.view.bare.tv .runtime {
  padding-top: 44px;
}
/* the inline leave-confirm bar: part of the surface, never a modal */
.leave-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
}
.leave-text {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  font-weight: 500;
}
.leave-actions {
  display: flex;
  gap: var(--tor-space-2);
}
.leave-actions .ghost,
.leave-actions .primary {
  height: 28px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.leave-actions .primary {
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.leave-actions .primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.leave-actions .primary:disabled {
  opacity: 0.6;
  cursor: default;
}
.leave-actions .ghost {
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.leave-actions .ghost:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.leave-actions .primary:focus-visible,
.leave-actions .ghost:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.head-main {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
}
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the scope mark (§2.5): icon + label, muted — scope is not a status,
 * never a hue */
.scope-mark {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.iconbtn {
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
.iconbtn:hover,
.iconbtn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.iconbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-status-failed-text);
}
/* the empty-board verb (DESIGN.md empty-state law): ONE teal action,
   link-styled like every EmptyState verb */
.verb {
  margin: 0;
  padding: 0;
  border: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.verb:hover,
.verb:focus-visible {
  text-decoration: underline;
}
.verb:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
  border-radius: var(--tor-radius-control);
}
.foot-meta {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
