<script setup lang="ts">
/**
 * BoardWidgetView (add-dashboard-refactoring §5.2, slice D): the
 * STANDALONE single widget — `/projects/:p/dashboards/:id/widgets/:wid`
 * (name `board-widget`, meta.bare: App.vue serves the embed shell, no
 * sidenav/topbar). The widget renders edge to edge with an optional
 * title bar (`?title=0` hides it), INHERITS the board's URL filter
 * params (`?v.*`, `?filter`, `?from`/`?to`, `?refresh` — the same
 * selectionFromQuery + composeWidgetQuery composition as the board),
 * and takes its scheme from `?theme=light|dark` (default: follow the
 * viewer; the override restores the prior mode when the surface goes
 * away). Same-origin embeds need no new auth: the session cookie
 * authenticates and every visibility/standing-filter boundary applies
 * as the viewer (§5.3).
 */
import { computed, onScopeDispose, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDashboardsStore } from '@/stores/dashboards'
import { selectionFromQuery, type FilterSelection } from '@/lib/dashboardFilters'
import { effectiveRefreshMode, useBoardAutoRefresh } from './boardRefresh'
import { useSpaceNav } from '@/lib/spaceNav'
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { useTheme, type ThemeMode } from '@/composables/useTheme'
import DashboardRuntime from './DashboardRuntime.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const store = useDashboardsStore()
const theme = useTheme()

const project = computed(() => (route.params.project as string) ?? '')
const dashboardId = computed(() => (route.params.dashboardId as string) ?? '')
const wid = computed(() => (route.params.wid as string) ?? '')

watch(
  project,
  (p) => {
    if (p) void store.load(p)
  },
  { immediate: true },
)

const dashboard = computed(() => store.board(project.value, dashboardId.value))
const widget = computed(() => dashboard.value?.doc?.widgets.find((w) => w.id === wid.value) ?? null)

/** ?title=0 hides the title bar; the default shows it */
const showTitle = computed(() => route.query.title !== '0')

/** the inherited filter selection (the SAME URL grammar as the board) */
const selection = computed<FilterSelection>(() =>
  dashboard.value?.doc
    ? selectionFromQuery(route.query as Record<string, unknown>, dashboard.value.doc)
    : { vars: {}, adhoc: '' },
)

/** the inherited refresh cadence (?refresh= overrides the doc default) */
const refreshMode = computed(() =>
  effectiveRefreshMode(route.query.refresh, dashboard.value?.doc?.refresh),
)

// ── THE WAY BACK (improve-dashboards-2 R7.2, DSH-7): when the page is
// the TOP document (never inside an iframe), the bar's start carries
// "‹ <board name>", a link to the board carrying this page's own
// filter params and `focus=<wid>` — the larger view, the widget in
// place. `title` and `theme` are THIS surface's keys, never carried.
const isTop = typeof window !== 'undefined' && window.self === window.top
const backLabel = computed(() => dashboard.value?.doc?.name ?? dashboard.value?.name ?? '')
const backHref = computed(() => {
  if (!dashboard.value) return ''
  const q = new Map<string, unknown>([['focus', wid.value]])
  for (const [k, v] of Object.entries(route.query)) {
    if (k === 'title' || k === 'theme' || !isSafeQueryKey(k)) continue
    q.set(k, v)
  }
  return router.resolve({
    name: 'board',
    params: { ...projectParams(project.value), dashboardId: dashboardId.value },
    query: Object.fromEntries(q) as Record<string, string>,
  }).href
})
useBoardAutoRefresh({
  project: () => project.value,
  mode: () => refreshMode.value,
  active: () => !!widget.value,
})

/** ?theme=light|dark forces the scheme while this surface is open; the
 *  viewer's prior mode restores on leave. NOTE (review fix-first 4): a
 *  truly NON-PERSISTING override is not cheap here — useTheme.set()
 *  writes localStorage and the composable (outside this slice's zone)
 *  offers no ephemeral setter, so the restore-on-leave writes the old
 *  value back for every in-app navigation, and an embed tab that is
 *  simply CLOSED keeps the override in storage (alpha-honest; the fix
 *  is an ephemeral flag on useTheme, owned by its zone). */
const prevMode = theme.mode.value as ThemeMode
watch(
  () => route.query.theme,
  (t) => {
    if (t === 'light' || t === 'dark') theme.set(t)
    else theme.set(prevMode)
  },
  { immediate: true },
)
onScopeDispose(() => theme.set(prevMode))
</script>

<template>
  <section
    class="bw"
    data-testid="board-widget-view"
  >
    <header
      v-if="showTitle && widget"
      class="bw-title"
    >
      <!-- the way back (R7.2): top-level only — an iframe never shows it -->
      <RouterLink
        v-if="isTop && backHref"
        class="bw-back tor-ring-inset tor-hit"
        :to="backHref"
        :title="`Open the board ${backLabel} with this widget in place`"
        data-testid="board-widget-back"
      >
        <TorIcon
          name="chevron-left"
          :size="12"
        />
        {{ backLabel }}
      </RouterLink>
      <span
        class="bw-name"
        :title="widget.title || dashboard?.doc?.name || dashboard?.name || 'Widget'"
      >{{ widget.title || dashboard?.doc?.name || dashboard?.name || 'Widget' }}</span>
    </header>

    <p
      v-if="store.projects[project]?.loading"
      class="bw-state"
      aria-busy="true"
    >
      Loading widget…
    </p>
    <p
      v-else-if="!dashboard"
      class="bw-state bad"
    >
      Dashboard not found.
    </p>
    <p
      v-else-if="!widget"
      class="bw-state bad"
    >
      Widget not found.
    </p>

    <DashboardRuntime
      v-else
      :project="project"
      :doc="dashboard.doc!"
      :selection="selection"
      :dashboard-id="dashboardId"
      :solo="wid"
      class="bw-runtime"
    />
  </section>
</template>

<style scoped>
/* edge to edge: a bare route (App.vue's embed shell), so this view owns
 * the whole viewport — the title bar is the only chrome */
.bw {
  display: flex;
  flex-direction: column;
  height: 100vh;
  height: 100dvh;
  min-width: 0;
  /* --tor-dash-scale inherits its 1 from :root (tokens.css); a TV
   * root overrides it through the runtime :style binding */
}
.bw-title {
  flex: none;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: 36px;
  padding: 0 var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the way back (R7.2): the board's name, muted until hover like the
 * list's secondary links; the chevron marks the direction */
.bw-back {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex: none;
  height: 24px;
  padding: 0 var(--tor-space-1);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  font-weight: 400;
  text-decoration: none;
}
.bw-back:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
@media (pointer: coarse) {
  /* the way back wears .tor-hit (the 44px coarse floor, F-OP-2): the bar
   * that carries it grows to host the band — a 24px link and its 10px
   * inset either side — where this header's overflow (the name's
   * ellipsis) clipped the band to 35px while the computed style still
   * read 44 (the base.css .tor-ask precedent). 44 and the 1px border:
   * the box is border-box. A framed page shows no link and keeps its
   * 36px bar. */
  .bw-title:has(.bw-back) {
    height: 45px;
  }
}
.bw-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* B1B-08 (fix-b1b-musts, FABLE-DECIDED): no EmptyState chrome on the
 * bare route (nothing to navigate inside an iframe, no Retry/Back),
 * but the state is token-styled AND centered in the embed viewport —
 * muted sm text, the failed hue on the bad twin, filling the flex
 * column so loading/error never hug the top-left corner. */
.bw-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: var(--tor-space-4);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  text-align: center;
}
.bw-state.bad {
  color: var(--color-status-failed-text);
}
.bw-runtime {
  flex: 1;
  min-height: 0;
}
</style>
