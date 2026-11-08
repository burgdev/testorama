<script setup lang="ts">
/**
 * App shell: left nav + top bar.
 *
 * Topbar (openspec add-ui-nav + direction doc §3): breadcrumb (All
 * projects → project → section), the GLOBAL filter builder in-box chips
 * (PoC FilterInput pattern; shown exactly on meta.filterable routes), the
 * theme toggle, and the user chip (keyed/anonymous → Settings).
 * Naive UI is themed through themeOverrides that point at the SAME CSS
 * vars the chrome uses (brand.css) — one source of truth per scheme.
 */
import { computed, h, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NConfigProvider,
  NDropdown,
  NSelect,
  NTooltip,
  darkTheme,
  type GlobalThemeOverrides,
} from 'naive-ui'
import TorIcon from '@/components/TorIcon.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import BuildBadge from '@/components/BuildBadge.vue'
import ToastStack from '@/components/ToastStack.vue'
import FilterBuilder from '@/components/FilterBuilder.vue'
import { useTheme } from '@/composables/useTheme'
import { useProjectsStore } from '@/stores/projects'
import { useDashboardsStore } from '@/stores/dashboards'
import { useAuthStore } from '@/stores/auth'
import { useUserPref } from '@/composables/useUserPref'
import { NAV_ITEMS, FIRST_SECTION, sectionRouteOf } from '@/lib/nav'
import { storedKey } from '@/api/client'
import { STATUS_PALETTE } from '@/styles/statusPalette'

const { resolved } = useTheme()
const route = useRoute()
const router = useRouter()
const projects = useProjectsStore()
const dashboardsStore = useDashboardsStore()
const auth = useAuthStore()

const project = computed(() => (route.params.project as string) ?? '')
const hasKey = ref(!!storedKey())

/** the collapsible nav (item 5): mini = logo + icons, persisted per user
 *  through the user-plane settings seam (nav_collapsed — verified live) */
const { value: navCollapsed, set: setNavCollapsed } = useUserPref<boolean>('nav_collapsed', false)

/** the topbar filter exists only on routes whose list reads ?filter= */
const filterable = computed(() => route.meta.filterable === true)

/** D4 (the Opus review, add-compare-structure): the compare page
 *  carries its OWN richer breadcrumb (projects → run → Compare), so
 *  the shell hides its crumb there — two stacked breadcrumbs read as
 *  duplicated chrome. Route meta `hideCrumbs` is the general hook;
 *  the compare route's name is pinned here so the router file keeps
 *  its single owner (no meta edit needed for the first consumer). */
const hideCrumbs = computed(() => route.meta.hideCrumbs === true || route.name === 'testrun-compare')

/** embed mode (add-metric-history slice 2): ?embed=1 renders bare content
 *  — the tier-2 viewer augmentation iframes the metrics page same-origin
 *  and the app chrome (sidenav/topbar) would eat the small frame.
 *  BARE routes (route meta.bare — the dev compare harness) render the
 *  same shell: a fullscreen surface that owns its own chrome.
 *  DERIVED BARE (add-report-refinements item 2): the testrun report
 *  keeps its shell by DEFAULT; ?nav=0 strips it — the same pattern as
 *  ?embed=1, per-URL instead of route meta (legacy meta.bare routes are
 *  unchanged; the report route itself carries no meta.bare anymore).
 *  SLICE D (add-dashboard-refactoring §5.1): a BOARD at ?nav=0 is the
 *  same derived-bare — the fullscreen board for management screens and
 *  TVs (its own slim header replaces the shell chrome; the dashboards
 *  shell hides the tab strip for that route). */
const embedMode = computed(
  () =>
    route.query.embed === '1' ||
    route.meta.bare === true ||
    (route.name === 'testrun-report' && route.query.nav === '0') ||
    (route.name === 'board' && route.query.nav === '0'),
)
const filter = computed(() => (route.query.filter as string) ?? '')

/** one navigation per filter change; a manual edit clears the saved pill
 *  (the apply path sets both together — the single-navigation fix). */
function setFilter(v: string) {
  const q: Record<string, string> = {}
  for (const [k, val] of Object.entries(route.query)) {
    if (val !== undefined && val !== '' && k !== 'filter' && k !== 'saved') q[k] = String(val)
  }
  if (v) q.filter = v
  router.replace({ query: q })
}

/** one option row: virtual projects (M6) carry the (view) marker */
function projectLabel(id: string): string {
  // the crumb shows the project NAME (UX batch 2a): the selector's
  // selected label reads “Project demo”, not the raw id; unknown ids
  // (not yet loaded, virtual) fall back to the id
  if (id.startsWith('vp_')) return `${id} (view)`
  return projects.items.find((p) => p.id === id)?.name ?? id
}

/**
 * Picker options grouped by space (add-spaces): space buckets in server
 * order (the API sorts spaces position/name), ungrouped projects LAST.
 * A spaceless install keeps the flat list — no single "Ungrouped" group
 * wrapping everything (the pre-spaces look).
 */
const projectOptions = computed<
  Array<{ label: string; value: string } | { type: 'group'; label: string; key: string; children: { label: string; value: string }[] }>
>(() => {
  const rows = projects.items.map((p) => ({
    label: projectLabel(p.id),
    value: p.id,
    spaceName: p.spaceName ?? '',
    spaceId: p.spaceId ?? '',
  }))
  if (!rows.some((r) => r.spaceName !== '')) return rows.map(({ spaceName: _s, ...r }) => r)
  const groups: { type: 'group'; label: string; key: string; children: { label: string; value: string }[] }[] = []
  const bySpace = new Map<string, { label: string; children: { label: string; value: string }[] }>()
  const ungrouped: { label: string; value: string }[] = []
  for (const r of rows) {
    if (r.spaceId === '') ungrouped.push({ label: r.label, value: r.value })
    else {
      // bucket by spaceId (same-name spaces must not merge); first-seen
      // order follows the server's space ordering of the listing
      const bucket = bySpace.get(r.spaceId) ?? { label: r.spaceName, children: [] as { label: string; value: string }[] }
      bucket.children.push({ label: r.label, value: r.value })
      bySpace.set(r.spaceId, bucket)
    }
  }
  for (const [id, { label, children }] of bySpace) groups.push({ type: 'group', label, key: `space:${id}`, children })
  if (ungrouped.length) groups.push({ type: 'group', label: 'Ungrouped', key: 'space:__none', children: ungrouped })
  return groups
})

function switchProject(id: string | null) {
  if (!id) return
  // global surfaces (settings, the projects overview, storage) have no
  // project scope to swap — they land on the opening section instead
  // (§1.2: dashboards, following FIRST_SECTION)
  if (route.name === 'settings' || route.name === 'dashboard' || route.name === 'storage') {
    router.push({ name: FIRST_SECTION, params: { project: id } })
    return
  }
  // same section, new project scope; a detail view maps to its section
  // LIST — the old testrunId/caseId is not this project's; the filter
  // does not carry over
  router.push({
    name: sectionRouteOf(route.name as string) || FIRST_SECTION,
    params: { project: id },
    query: {},
  })
}

/** nav hrefs need a project even on the landing (no :project param):
 *  fall back to the first known project, else back to the landing.
 *  Built via router.resolve({name, params}) — the router's own truth:
 *  route NAME ≠ URL segment (cases → /testcases), so hand-concatenated
 *  paths 404 on the first mismatch (the 'Test cases' NotFound bug). */
function navTarget(item: { name: string; global?: boolean }): string {
  if (item.global) return router.resolve({ name: item.name }).href
  const p = project.value || projects.items[0]?.id || ''
  return p ? router.resolve({ name: item.name, params: { project: p } }).href : '/projects'
}

// ── the nav split (UX batch 2): main sections first, Storage + Settings
// as the separated "not commonly used" tail pinned at the rail's bottom
const TAIL_SETTINGS: (typeof NAV_ITEMS)[number] = { name: 'settings', label: 'Settings', icon: 'settings', global: true }
const mainNavItems = computed(() => NAV_ITEMS.filter((i) => !i.global))
const tailNavItems = computed(() => [...NAV_ITEMS.filter((i) => i.global), TAIL_SETTINGS])
function isNavActive(item: { name: string }): boolean {
  return item.name === 'settings' ? route.name === 'settings' : isActive(item.name)
}

/** nav highlight: a detail view highlights its section */
function isActive(name?: string): boolean {
  if (!name) return false
  if (route.name === name) return true
  if (name === 'testruns') {
    // testrun-detail is retired (add-report-ux-refinements 2.3): the
    // report route — now the run's ONE surface — highlights the section
    return route.name === 'testrun-report' || route.name === 'testrun-compare'
  }
  if (name === 'cases') return route.name === 'case-detail'
  // the dashboards shell's children (board view, board-edit, manage) all
  // highlight the section (§2.1: they share the always-mounted tab strip)
  if (name === 'dashboards')
    return ['board', 'board-edit', 'dashboards-manage'].includes(String(route.name))
  return false
}

const sectionLabel = computed(() => {
  if (route.name === 'settings') return 'Settings'
  const item = NAV_ITEMS.find((i) => isActive(i.name))
  return item?.label ?? ''
})

// ── the board crumb segments (UX batch 2–4): on a board route the
// section segment becomes a LINK into the dashboards section (charts
// icon, same weight as the Projects root) and a FOURTH segment — the
// dashboard selector — shows the active board's name (all visible
// boards in the dropdown; selecting navigates). On board-edit the
// fourth segment stays the board name (edit is the shell's state)
const onBoard = computed(() => route.name === 'board' || route.name === 'board-edit')
const dashboardId = computed(() => (route.params.dashboardId as string) ?? '')
const boardOptions = computed(() => {
  const list = dashboardsStore.projects[project.value]?.list ?? []
  return [...list]
    .sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))
    .map((d) => ({ label: d.doc?.name ?? d.name, value: d.id }))
})
function switchBoard(id: string | null) {
  if (!id || !project.value) return
  void router.push({ name: 'board', params: { project: project.value, dashboardId: id } })
}

/** theme overrides: surface/typography slots read the shared CSS vars
 *  (they land verbatim in Naive's CSS), but the COLOR family goes through
 *  seemly's rgba parser, which cannot resolve var() — those get real hex
 *  per scheme from the same brand ramp (brand.css is the source).
 *  resolved drives the swap, so data-theme and Naive switch together. */
const BRAND: Record<'light' | 'dark', { primary: string; hover: string; active: string }> = {
  light: { primary: '#046c73', hover: '#035b62', active: '#03565c' }, // teal-600 ramp
  dark: { primary: '#1fa96c', hover: '#23b679', active: '#1a9665' }, // spring-600 ramp
}

const overrides = computed<GlobalThemeOverrides>(() => {
  const brand = BRAND[resolved.value]
  const status = STATUS_PALETTE[resolved.value]
  return {
  common: {
    fontFamily: 'var(--tor-font-ui)',
    fontFamilyMono: 'var(--tor-font-mono)',
    // the type-scale bump (§6.3): Naive's three sizes follow the app
    // tokens — base 15, small 14, mini 13 (nothing renders below 12)
    fontSize: '15px',
    fontSizeSmall: '14px',
    fontSizeMini: '13px',
    borderRadius: '4px',
    borderRadiusSmall: '3px',
    primaryColor: brand.primary,
    primaryColorHover: brand.hover,
    primaryColorPressed: brand.active,
    primaryColorSuppl: brand.primary,
    textColorBase: 'var(--color-text-primary)',
    textColor1: 'var(--color-text-primary)',
    textColor2: 'var(--color-text-secondary)',
    textColor3: 'var(--color-text-muted)',
    bodyColor: 'var(--color-bg-canvas)',
    cardColor: 'var(--color-bg-primary)',
    modalColor: 'var(--color-bg-overlay)',
    popoverColor: 'var(--color-bg-overlay)',
    tableColor: 'var(--color-bg-primary)',
    inputColor: 'var(--color-control-bg)',
    actionColor: 'var(--color-bg-canvas)',
    hoverColor: 'var(--color-row-bg-hover)',
    borderColor: 'var(--color-border-default)',
    dividerColor: 'var(--color-border-subtle)',
    // status hex (not var()): this family feeds seemly rgba() too — the
    // values come from the Allure palette per scheme (statusPalette.ts,
    // sourced from @allurereport/web-components — statuses stay Allure-true)
    errorColor: status.failed,
    warningColor: status.broken,
    successColor: status.passed,
    infoColor: brand.primary,
    focusColor: brand.primary,
  },
  }
})

onMounted(async () => {
  // key-auth lifecycle: client dispatches tor:* window events
  window.addEventListener('tor:unauthorized', onUnauthorized)
  window.addEventListener('tor:keychange', onKeyChange)
  await Promise.all([projects.load(), auth.load()])
})
onUnmounted(() => {
  window.removeEventListener('tor:unauthorized', onUnauthorized)
  window.removeEventListener('tor:keychange', onKeyChange)
})

/** remember the last visited project (§1.3): AppLanding's 2nd
 *  resolution step reads it when no user pref pins a default.
 *  IMMEDIATE: a direct entry (fresh load onto /projects/demo/…) counts
 *  as a project entry too (UX batch 5a — the write fires on EVERY
 *  project entry, initial load included) */
watch(
  project,
  (p) => {
    if (!p) return
    try {
      localStorage.setItem('testorama.lastProject', p)
    } catch {
      /* private mode: resolution falls through to projects[0] */
    }
  },
  { immediate: true },
)

function onUnauthorized() {
  // the credential died (revoked session/key): the identity door is the
  // honest destination — it re-probes and offers sign-in; ?next= returns
  if (route.name !== 'login') {
    const next = route.fullPath && route.fullPath !== '/' ? route.fullPath : undefined
    router.push({ name: 'login', query: next ? { next } : {} })
  }
}
function onKeyChange() {
  hasKey.value = !!storedKey()
  projects.load(true)
  void auth.load()
}

/** the identity chip menu (login sessions): profile header + Settings + Sign out */
const userMenu = computed(() => [
  {
    key: 'who',
    type: 'render' as const,
    render: () =>
      h('div', { class: 'whoami' }, [
        h('div', { class: 'whoami-name' }, auth.displayName),
        h('div', { class: 'whoami-roles' }, auth.rolesSummary),
      ]),
  },
  { key: 'settings', label: 'Settings' },
  { key: 'signout', label: 'Sign out' },
])

async function onUserMenu(key: string | number) {
  if (key === 'settings') router.push({ name: 'settings' })
  if (key === 'signout') {
    await auth.logout()
    router.push({ name: 'login' })
  }
}

function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean)
  if (!parts.length) return '?'
  return (parts[0][0] + (parts[1]?.[0] ?? '')).toUpperCase()
}
</script>

<template>
  <NConfigProvider
    :theme="resolved === 'dark' ? darkTheme : null"
    :theme-overrides="overrides"
  >
    <!-- embed mode (?embed=1): the tier-2 iframe mount: content only -->
    <div
      v-if="embedMode"
      class="embed-shell"
    >
      <main id="main">
        <router-view />
      </main>
    </div>
    <div
      v-else
      :class="['shell', { 'mini-nav': navCollapsed }]"
    >
      <a
        href="#main"
        class="skip-link"
      >Skip to content</a>
      <nav
        class="sidenav"
        :class="{ mini: navCollapsed }"
        aria-label="Primary"
      >
        <div class="nav-head">
          <router-link
            class="brand"
            to="/projects"
            aria-label="Testorama home (all projects)"
          >
            <!-- the color mark: the sidebar header is the one controlled brand
                 moment (DESIGN.md logo system); mono everywhere else. -->
            <img
              src="/logo.svg"
              width="24"
              height="24"
              alt=""
              aria-hidden="true"
            >
            <span class="brand-name">Testorama</span>
          </router-link>
          <!-- the collapse toggle (user ruling): next-to-logo. The icon is
               the DOUBLE chevron pointing where the action goes (« collapses
               the rail leftward, » expands it rightward); in the collapsed
               rail the toggle sits RIGHT OF THE LOGO (the [logo][toggle]
               top row of the user's sketch — never stacked below it). -->
          <button
            class="collapse-toggle"
            type="button"
            :aria-expanded="!navCollapsed"
            :aria-label="navCollapsed ? 'Expand the navigation' : 'Collapse to icons'"
            :title="navCollapsed ? 'Expand the navigation' : 'Collapse to icons'"
            data-testid="nav-collapse-toggle"
            @click="setNavCollapsed(!navCollapsed)"
          >
            <TorIcon :name="navCollapsed ? 'chevrons-right' : 'chevrons-left'" />
          </button>
        </div>
        <!-- the main items: icon at a FIXED left inset — the label sits at
             a fixed offset right of it and the mini state only clips the
             label; the icons never move (UX batch 3) -->
        <ul>
          <li
            v-for="item in mainNavItems"
            :key="item.label"
          >
            <router-link
              class="nav-item"
              :to="navTarget(item)"
              :class="isNavActive(item) ? 'active' : undefined"
              :aria-current="isNavActive(item) ? 'page' : undefined"
              :title="item.label"
            >
              <TorIcon :name="item.icon" />
              <span>{{ item.label }}</span>
            </router-link>
          </li>
        </ul>
        <!-- the tail group (UX batch 2): Storage + Settings are the
             "not commonly used" bottom cluster — same separator pattern,
             pinned above the build stamp -->
        <ul
          class="nav-tail"
          data-testid="nav-tail"
        >
          <li class="nav-sep" />
          <li
            v-for="item in tailNavItems"
            :key="item.label"
          >
            <router-link
              class="nav-item"
              :to="navTarget(item)"
              :class="isNavActive(item) ? 'active' : undefined"
              :aria-current="isNavActive(item) ? 'page' : undefined"
              :title="item.label"
            >
              <TorIcon :name="item.icon" />
              <span>{{ item.label }}</span>
            </router-link>
          </li>
        </ul>
        <!-- build provenance (add-test-strategy layer 4): the stamp travels
             with the dist: an old stamp here means an old embedded bundle -->
        <div class="sidenav-footer">
          <BuildBadge />
        </div>
      </nav>

      <header class="topbar">
        <!-- breadcrumb: All projects → project (selector) → section.
             HIDDEN on routes that carry their own richer crumb (D4:
             the compare page) — never two stacked breadcrumbs. -->
        <nav
          v-if="!hideCrumbs"
          class="crumbs"
          aria-label="Breadcrumb"
        >
          <router-link
            class="crumb root"
            to="/projects"
            title="All projects"
          >
            <TorIcon
              name="projects"
              :size="13"
            />
            <span>Projects</span>
          </router-link>
          <span
            v-if="projectOptions.length"
            class="crumb-sep"
            aria-hidden="true"
          >/</span>
          <template v-if="projectOptions.length">
            <span
              id="project-label"
              class="tor-sr"
            >Project</span>
            <NSelect
              :value="project || null"
              :options="projectOptions"
              :placeholder="'Select project'"
              size="small"
              class="crumb-project"
              aria-labelledby="project-label"
              data-testid="project-switcher"
              @update:value="switchProject"
            >
              <!-- the footer action (§1.2): the navbar is the ONE place
                   project selection happens — “All projects” keeps the
                   overview reachable now that the nav item is gone -->
              <template #action>
                <button
                  class="switcher-all"
                  type="button"
                  data-testid="switcher-all-projects"
                  @click="router.push({ name: 'dashboard' })"
                >
                  All projects
                </button>
              </template>
            </NSelect>
          </template>
          <span
            v-if="project && sectionLabel"
            class="crumb-sep"
            aria-hidden="true"
          >/</span>
          <!-- UX batch 2b/2c/4: on a board route the section segment is a
               LINK into the dashboards section (charts icon, the same
               weight as the Projects root icon) and a FOURTH segment —
               the dashboard selector — carries the active board's name.
               Other sections keep the plain aria-current leaf. -->
          <router-link
            v-if="project && sectionLabel && onBoard"
            class="crumb-section link"
            :to="{ name: 'dashboards', params: { project } }"
          >
            <TorIcon
              name="charts"
              :size="13"
            />
            <span>{{ sectionLabel }}</span>
          </router-link>
          <span
            v-else-if="project && sectionLabel"
            class="crumb-section"
            aria-current="page"
          >{{ sectionLabel }}</span>
          <template v-if="onBoard && boardOptions.length">
            <span
              class="crumb-sep"
              aria-hidden="true"
            >/</span>
            <span
              id="dashboard-label"
              class="tor-sr"
            >Dashboard</span>
            <NSelect
              :value="dashboardId || null"
              :options="boardOptions"
              size="small"
              class="crumb-project"
              aria-labelledby="dashboard-label"
              data-testid="dashboard-switcher"
              @update:value="switchBoard"
            />
          </template>
        </nav>

        <!-- the global filter: in-box chip builder, exactly on filterable
             routes (URL state ?filter= is the single source of truth) -->
        <FilterBuilder
          v-if="filterable"
          :filter="filter"
          @update:filter="setFilter"
        />
        <span
          v-else
          class="topbar-spacer"
        />

        <div class="topbar-right">
          <!-- the identity chip (M2): whoami-driven. Login session → avatar
               + menu (whoami header, Settings, Sign out); key/admin bearer
               → the keyed chip → Settings; auth=none → the neutral
               anonymous chip with NO login prompt; signed out where the
               plane is active → the sign-in door. -->
          <NDropdown
            v-if="auth.status === 'user'"
            :options="userMenu"
            trigger="click"
            @select="onUserMenu"
          >
            <button
              class="user-chip session"
              type="button"
              data-testid="identity-chip"
            >
              <span class="avatar tor-mono">{{ initials(auth.displayName) }}</span>
              <span class="chip-name">{{ auth.displayName }}</span>
              <TorIcon
                name="chevron-down"
                :size="12"
              />
            </button>
          </NDropdown>
          <NTooltip
            v-else-if="auth.status === 'principal'"
            placement="bottom"
          >
            <template #trigger>
              <button
                class="user-chip keyed"
                type="button"
                data-testid="user-chip"
                @click="router.push({ name: 'settings' })"
              >
                <TorIcon
                  name="user"
                  :size="14"
                />
                <span class="tor-sr">API key identity: open settings</span>
              </button>
            </template>
            Bearer credential {{ auth.profile?.name || 'API key' }} (Settings manages keys)
          </NTooltip>
          <NTooltip
            v-else-if="auth.status === 'anonymous'"
            placement="bottom"
          >
            <template #trigger>
              <button
                class="user-chip anon"
                type="button"
                data-testid="user-chip"
                @click="router.push({ name: 'settings' })"
              >
                <TorIcon
                  name="user"
                  :size="14"
                />
                <span class="tor-sr">anonymous: open settings</span>
              </button>
            </template>
            Auth is disabled on this server: every visitor is the anonymous admin
          </NTooltip>
          <button
            v-else
            class="user-chip signin"
            type="button"
            data-testid="signin-chip"
            @click="router.push({ name: 'login' })"
          >
            <TorIcon
              name="user"
              :size="14"
            />
            <span>Sign in</span>
          </button>
          <ThemeToggle />
        </div>
      </header>

      <main
        id="main"
        class="content"
        :class="{ wide: route.meta.wide === true, uncapped: route.meta.uncapped === true }"
      >
        <router-view />
      </main>
    </div>
    <ToastStack />
  </NConfigProvider>
</template>

<style scoped>
.embed-shell {
  min-height: 100vh;
}
.shell {
  display: grid;
  grid-template-columns: 240px 1fr;
  transition: grid-template-columns var(--tor-motion-fast) var(--tor-ease-out);
  /* auto topbar: 48px at rest, grows when the filter's chips wrap */
  grid-template-rows: auto 1fr;
  grid-template-areas: 'sidenav topbar' 'sidenav content';
  height: 100vh;
  height: 100dvh;
  overflow: hidden; /* per-pane scroll law: panes scroll, never the page */
}
.skip-link {
  position: absolute;
  left: -9999px;
  top: 0;
  background: var(--color-bg-raised);
  color: var(--color-text-primary);
  padding: 8px 16px;
  z-index: 100;
}
.skip-link:focus {
  left: 0;
}

.shell.mini-nav {
  /* the collapsed rail: 76px fits the [logo][toggle] top row of the
   * user's sketch (24 + 4 + 28 + the rail's own padding) with the icon
   * items below — icons stay at their FIXED left inset (UX batch 1+3) */
  grid-template-columns: 76px 1fr;
}
/* the rail resize animates the COLUMN, never the icons inside (UX
 * batch 3): progressive enhancement — engines without animatable grid
 * tracks just snap (no motion, still correct); reduced motion snaps
 * everywhere */
.shell {
  transition: grid-template-columns var(--tor-motion-base) var(--tor-ease-out);
}
@media (prefers-reduced-motion: reduce) {
  .shell {
    transition: none;
  }
}
.sidenav {
  grid-area: sidenav;
  /* dark rail in BOTH themes: the rail sits on the recessed canvas step
   * of the elevation ramp — darker than the content panes beside it; the
   * border is the rail's separation line (strong on dark, where canvas
   * and pane sit one step apart — web-brand review finding). */
  border-right: 1px solid var(--tor-rail-border);
  background: var(--color-bg-canvas);
  display: flex;
  flex-direction: column;
  padding: var(--tor-space-3) var(--tor-space-2);
  gap: var(--tor-space-2);
  overflow-y: auto;
}
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 10px;
  text-decoration: none;
  color: var(--color-text-primary);
  font-weight: 600;
  font-size: var(--tor-text-md);
}
.brand-name {
  letter-spacing: 0.01em;
}
/* the nav header row: brand at left, the collapse toggle next-to-logo
 * at right (the user-ruled position); the icon rail stacks them
 * (mini pref or the narrow breakpoint) so both stay centered in 56px */
.nav-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
}
.sidenav ul {
  list-style: none;
  margin: var(--tor-space-2) 0 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.sidenav-footer {
  /* the tail group owns the bottom pin (margin-top auto); the stamp
   * follows it directly (UX batch 2) */
  padding: var(--tor-space-2) var(--tor-space-2) 0;
}
/* the tail group: Storage + Settings, the separated "not commonly
 * used" cluster pinned above the build stamp */
.nav-tail {
  margin-top: auto;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 10px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--tor-text-base);
  transition: background var(--tor-motion-fast) var(--tor-ease-out), color var(--tor-motion-fast) var(--tor-ease-out);
}
.nav-item:hover {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
}
.nav-item.active {
  /* full-width tint pill spanning the row (never a side-stripe) */
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.nav-item.active :deep(svg) {
  color: var(--color-nav-item-icon-active);
}
.nav-item.active:hover {
  background: var(--color-nav-item-bg-active-hover);
}
.nav-sep {
  height: 1px;
  margin: var(--tor-space-2) var(--tor-space-1);
  background: var(--color-border-subtle);
}

/* --- topbar: breadcrumb + global filter + user -------------------------------- */
.topbar {
  grid-area: topbar;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2) var(--tor-space-4);
  min-height: 48px;
  padding: var(--tor-space-1) var(--tor-space-6);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  /* grid item: without this the 1fr column track inherits the topbar's
   * min-content (fixed-width project select) and the whole shell overflows
   * narrow viewports (QA5) — shrink, don't drive the track. */
  min-width: 0;
}
.crumbs {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  flex: none;
}
.crumb.root {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  text-decoration: none;
  font-size: var(--tor-text-sm);
  white-space: nowrap;
}
.crumb.root:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.crumb-sep {
  color: var(--color-text-muted);
}
.crumb-project {
  width: min(200px, 40vw);
}
.crumb-project.tor-mono {
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.crumb-project :deep(.n-base-selection) {
  --n-height: 28px !important;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
}
.crumb-section {
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 500;
  white-space: nowrap;
}
/* UX batch 2b/4: the dashboards section segment as a LINK — the same
 * quiet style as the Projects root (icon + label, hover lift) */
.crumb-section.link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  text-decoration: none;
}
.crumb-section.link:hover,
.crumb-section.link:focus-visible {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.crumb-section.link:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.topbar-spacer {
  flex: 1;
}
.topbar-right {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex: none;
  margin-left: auto;
}
/* the user chip: a quiet avatar-style circle; keyed reads teal (the
 * interaction accent), anonymous reads neutral — never a status hue */
.user-chip {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-width: 28px;
  height: 28px;
  padding: 0 8px;
  border-radius: 999px;
  border: 1px solid var(--color-border-default);
  cursor: pointer;
  background: var(--color-bg-raised);
  color: var(--color-text-secondary);
}
.user-chip:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.user-chip.keyed {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
/* the login-session identity: avatar + name, the one loud identity moment */
.user-chip.session {
  padding: 0 10px 0 3px;
  color: var(--color-text-primary);
}
.avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
}
.chip-name {
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
}
.user-chip.signin {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  font-size: var(--tor-text-sm);
}
/* the whoami header lives in an UNSCOPED block below: NDropdown renders
   its options through a portal — scoped attrs never reach them */

.content {
  grid-area: content;
  min-width: 0;
  min-height: 0;
  padding: var(--tor-space-6);
  max-width: 1440px;
  width: 100%;
  margin: 0 auto;
  /* per-pane scroll law: the content region is THE scroll pane */
  overflow-y: auto;
  overscroll-behavior: contain;
}
/* wide views (test-run detail): full width, capped at 1920px for very
 * large screens (the design system's content-width upper bound) */
.content.wide {
  max-width: 1920px;
}
/* UNCAPPED views (add-report-refinements item 4 hand-off): the two-panel
 * report spans the full content width — NO cap, at 1920 and at 2560
 * alike (the pane split, not a page column, is the width governor).
 * Fix round (height overflow): the report is also the pane's own
 * world height-wise — flush edges, NO scroll of its own (per-pane
 * law: the report's own columns scroll); .rp fills this box at
 * exactly 100%, where 100dvh overflowed by the topbar */
.content.uncapped {
  max-width: none;
  padding: 0;
  overflow: hidden;
}


/* the COLLAPSIBLE mini view: logo + icons only — the per-user
 * nav_collapsed pref. THE ICON-LOCK LAW (UX batch 3): the icons sit at
 * a FIXED left inset (the sidenav's padding + the item's padding are
 * state-INVARIANT); the mini state only clips the labels out of flow
 * (absolute sr-only) — nothing re-centers, nothing shifts. The rail's
 * WIDTH is the only thing that changes (the .shell column transition). */
.sidenav.mini .brand-name,
.sidenav.mini .nav-item span {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
}
/* the head row NEVER stacks (UX batch 1): collapsed shows [logo][toggle]
 * side by side — the space-between row in the 76px rail IS that sketch */
/* the collapse toggle: a quiet icon button (tooltip + aria-label name
 * it; the double chevron points where the action goes). Same hover
 * vocabulary as nav items. */
.collapse-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  cursor: pointer;
  transition:
    background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.collapse-toggle:hover {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
}

@media (max-width: 860px) {
  .shell {
    grid-template-columns: 76px 1fr;
    grid-template-areas: 'sidenav topbar' 'sidenav content';
  }
  .brand-name,
  .nav-item span {
    /* the icon-lock law holds at the narrow breakpoint too: labels
     * clip, icons keep their fixed inset, nothing centers */
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
  }
  .content {
    padding: var(--tor-space-4);
  }
}
</style>

<style>
/* the whoami dropdown header — UNSCOPED on purpose: NDropdown portals its
 * options to body, outside this component's scoped-attribute reach. */
.whoami {
  padding: 4px 2px 8px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.whoami-name {
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.whoami-roles {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}

/* the project switcher's footer action (§1.2): the NSelect #action slot
 * portals into the dropdown menu — UNSCOPED like the whoami header, and
 * styled as a full-width menu row (Naive already pads the action slot) */
.switcher-all {
  display: flex;
  align-items: center;
  width: 100%;
  padding: 6px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.switcher-all:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.switcher-all:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>
