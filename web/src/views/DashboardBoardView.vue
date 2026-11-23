<script setup lang="ts">
/**
 * DashboardBoardView (M5 → add-dashboard-refactoring §2.1, slice B): ONE
 * custom dashboard under the shell — the same component serves both
 * nested children: `board` (view) and `board-edit` (the builder). Edit
 * is a ROUTE now (shareable URL, Back exits, and the draft guard rides
 * the LAYER STACK's dirty contract — S6b, §7.3's guard-ordering fix:
 * the board-edit surface registers dirty() on its layer, no private
 * onBeforeRouteLeave, and the discard replay goes through
 * router.go(delta) once settled, never a push — the live offender the
 * review named). All data flows through the dashboards store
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
import { useRoute, useRouter } from 'vue-router'
import { NDropdown } from 'naive-ui'
import { useDashboardsStore } from '@/stores/dashboards'
import { useToastStore } from '@/stores/toast'
import { useSpaceNav } from '@/lib/spaceNav'
import { relTime } from '@/lib/format'
import { selectionFromQuery, type FilterSelection } from '@/lib/dashboardFilters'
import { effectiveRefreshMode, modeIsLive, useBoardAutoRefresh } from '@/components/dashboards/boardRefresh'
import { useViewport } from '@/lib/viewport'
import { TV_SCALE } from '@/components/dashboards/tvScale'
import { useZen } from '@/composables/useZen'
import { copyText } from '@/lib/clipboard'
import { dirtyAskArmed, popLayer, pushLayer, resolveDirtyAsk, type LayerHandle } from '@/components/ui/layers'
import { installKeyRegistry, registerKey } from '@/components/ui/keys'
import TorIcon from '@/components/ui/TorIcon.vue'
import DashboardRuntime from '@/components/dashboards/DashboardRuntime.vue'
import DashboardFilterBar from '@/components/dashboards/DashboardFilterBar.vue'
import DashboardBuilder from '@/components/dashboards/DashboardBuilder.vue'
import BoardBareHeader from '@/components/dashboards/BoardBareHeader.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import type { Dashboard } from '@/api/types'

/** module scope: the mount counter the no-remount proof reads
 *  (§7.6's real-surface proof, ds-shell-zen) — a remount would re-run
 *  onMounted and bump it; staying put keeps it */
let mountTotal = 0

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

/** the counter the journey asserts (null until mounted — the mark is a
 *  mount fact, not a render fact) */
const mountN = ref<string | null>(null)

onMounted(() => {
  mountTotal += 1
  mountN.value = String(mountTotal)
  void load()
})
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

/** save the doc, then leave to the view route (a SAVED draft is not
 *  dirty — the layer stops asking the moment the save lands) */
async function saveDoc(doc: Dashboard['doc']) {
  if (!dashboard.value || !doc) return
  saving.value = true
  try {
    await store.saveDoc(project.value, dashboard.value.id, doc)
    toast.success('Dashboard saved')
    await router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: dashboard.value.id } })
  } catch (err) {
    // §3.4: a 400 highlights the NAMED widget inline (no hint copy)
    const msg = (err as Error).message
    toast.error(`Not saved: ${msg}`)
    builder.value?.selectWidgetFromError(msg)
  } finally {
    saving.value = false
  }
}

// ── the unsaved-draft guard on the LAYER STACK (§2.1 → S6b, §7.3's
// guard-ordering fix): the board-edit surface registers dirty() on its
// own URL-BACKED layer — the ONE beforeEach guard owns the order, so a
// Back with a popover open over a dirty draft asks about the draft
// (the old onBeforeRouteLeave ran before the layer guard and raced it).
// The ask is the same inline bar; its Discard resolves through the
// stack (popLayer fires the replay hook: router.go(delta) with the
// ORIGINAL delta once isSettling() === false — never a push, which
// would mint an entry and eat the Back slot the traversal was using).
const builder = ref<InstanceType<typeof DashboardBuilder> | null>(null)
const confirmLeave = ref(false)
const keepBtn = ref<HTMLButtonElement | null>(null)
let draftLayer: LayerHandle | null = null

/** the layer exists exactly while the builder route does: pushed on
 *  edit-mount, popped on leave/unmount — urlBacked (the route IS its
 *  URL state: Back closes it through the navigation itself), non-modal
 *  (the builder is the page, not an overlay), never focus-moving */
watch(
  () => editing.value && !editIsCopy.value && !!dashboard.value,
  (on) => {
    if (on && !draftLayer) {
      draftLayer = pushLayer({
        id: 'board-draft',
        modal: false,
        urlBacked: true,
        focusOnOpen: false,
        opener: null,
        dirty: () => !!builder.value?.dirty,
        onDirtyAsk: () => {
          confirmLeave.value = true
        },
        close: () => {
          // the stack's Esc on the (dirty) layer IS the ask; a clean
          // draft's Esc is the builder's own (deselect) — the layer
          // never closes on keypresses, only with the route
          if (builder.value?.dirty) confirmLeave.value = true
        },
      })
    } else if (!on && draftLayer) {
      const h = draftLayer
      draftLayer = null
      popLayer(h)
    }
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  if (draftLayer) {
    const h = draftLayer
    draftLayer = null
    popLayer(h)
  }
})

function keepEditing() {
  confirmLeave.value = false
  if (draftLayer) resolveDirtyAsk(draftLayer, 'keep')
}

/** the bar takes focus when it appears (ux-overhaul, major 8): a confirm
 *  that never reads as focused is an a11y hole — focus lands on Keep
 *  editing, the SAFE action (Esc is its twin: cancel = stay here) */
watch(confirmLeave, (up) => {
  if (!up) return
  void nextTick(() => keepBtn.value?.focus())
})

/** Discard: resolve the ask and CLOSE THE LAYER — popLayer fires the
 *  stack's replay (go(delta) with the blocked traversal's original
 *  delta once settled) when the ask was traversal-armed; with nothing
 *  armed (a ✕-style ask) it falls back to the view route. The probe
 *  FIRST: armed means the replay owns the navigation and this code
 *  must NOT push — the push is synchronous, the replay's go(delta)
 *  settles after whenSettled, so a blind fallback races it, mints an
 *  entry and eats the Back slot (§7.3's never-a-push law, the S6b
 *  review's finding) */
async function discardAndLeave() {
  const entry = draftLayer
  confirmLeave.value = false
  let replayArmed = false
  if (entry) {
    if (entry === draftLayer) {
      replayArmed = dirtyAskArmed(entry)
      draftLayer = null
      popLayer(entry) // fires the replay when the traversal armed it
    }
  }
  // the no-replay fallback (the ask was not traversal-armed): the
  // plain view route
  if (!replayArmed && route.name === 'board-edit') {
    await router.push({ name: 'board', params: { ...projectParams(project.value), dashboardId: dashboardId.value } })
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
  await saveDoc(doc)
}

/** the builder's Cancel is an explicit discard: leave immediately —
 *  the layer pops FIRST (the Cancel button IS the answered ask; a
 *  push over a still-dirty layer would raise it again) */
function cancelEdit() {
  if (draftLayer) {
    const h = draftLayer
    draftLayer = null
    popLayer(h)
  }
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

/** the board's zen (S6b, §7.6): the fullscreen board is ZEN — read
 * through useZen (`?zen=1` is the writers' spelling; the legacy
 * `?nav=0` stays readable in place as the alias — chromeOf folds it;
 * it lives in bookmarks and on wall screens). The app shell hides
 * its chrome via `.shell.is-zen`; this view swaps its normal header
 * for the slim BoardBareHeader (§5.1's anatomy, now the zen bar) */
const zen = useZen()
const bare = computed(() => route.name === 'board' && zen.active.value)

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
/** &tv=1: the TV/kiosk scale + no interactive affordances (§5.1) —
 *  tv is the surface's OWN state: zen never carries it in or out */
const tv = computed(() => zen.active.value && route.query.tv === '1')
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

/** Exit the bare board (§5.1 → S6b §7.6): the zen exit — Back when
 *  the previous entry is this route without the chrome-off state,
 *  else replace with the flag dropped; the alias spelling (nav=0)
 *  drops only its chrome-off part, and tv stays (the surface's own
 *  state). Every filter (and focus) param rides along. */
function exitBare() {
  void zen.exit()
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
  // §7.4: an iframe that wants a bare surface uses ?embed=1 — the
  // one flag that means "no chrome inside this frame" on every route
  const src = `${window.location.origin}/projects/${encodeURIComponent(project.value)}/dashboards/${encodeURIComponent(dashboardId.value)}/widgets/${encodeURIComponent(wid)}?embed=1`
  return `<iframe src="${src}" width="600" height="320" frameborder="0" title="${title}"></iframe>`
}

async function copyEmbed(wid: string) {
  const snippet = embedSnippet(wid)
  // S6b L3: the ONE clipboard (the layer-aware execCommand fallback
  // covers insecure origins — the embed dialog's copy works over http)
  const ok = await copyText(snippet)
  if (ok) toast.success('Embed code copied')
  else toast.error('The clipboard refused the copy — your browser blocked it')
}

// S6b (L15, the one key owner): Esc's board rungs ride the registry —
// focus-in-place is a rung ABOVE zen (the narrower escape first), so a
// SURFACE binding owns it while a widget is focused; the zen exit
// itself is the global binding's (ui/keys.ts, gated on the empty
// stack — §7.6). The registry owns field suppression (an Esc aimed at
// a text entry is that entry's), and the layer stack consumes Esc for
// open layers before either (§7.3's one owner).
installKeyRegistry()
const unregisterFocusEsc = registerKey({
  id: 'board:exit-focus',
  key: 'Escape',
  scope: 'surface',
  label: 'leave the larger widget view',
  when: () => !editing.value && !!focusId.value,
  run: () => exitFocus(),
})
onBeforeUnmount(() => unregisterFocusEsc())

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
    data-testid="board-surface"
    :data-tor-mount="mountN"
  >
    <!-- the inline unsaved-changes confirm bar (replaces the native confirm).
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
        <TorEmptyState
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
        </TorEmptyState>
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
  letter-spacing: var(--tor-tracking-tight);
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
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-status-failed-text);
}
/* the empty-board verb (DESIGN.md empty-state law): ONE teal action,
   link-styled like every TorEmptyState verb */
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
  
  
  border-radius: var(--tor-radius-control);
}
.foot-meta {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>
