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
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NConfigProvider,
  NSelect,
  NTooltip,
  darkTheme,
  type GlobalThemeOverrides,
} from 'naive-ui'
import TorIcon from '@/components/TorIcon.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import ToastStack from '@/components/ToastStack.vue'
import FilterBuilder from '@/components/FilterBuilder.vue'
import { useTheme } from '@/composables/useTheme'
import { useProjectsStore } from '@/stores/projects'
import { NAV_ITEMS, sectionRouteOf } from '@/lib/nav'
import { storedKey } from '@/api/client'
import { STATUS_PALETTE } from '@/styles/statusPalette'

const { resolved } = useTheme()
const route = useRoute()
const router = useRouter()
const projects = useProjectsStore()

/** first live nav item — where "open this project" lands (spec scenario) */
const FIRST_SECTION = NAV_ITEMS.find((i) => i.name)?.name ?? 'cases'

const project = computed(() => (route.params.project as string) ?? '')
const hasKey = ref(!!storedKey())

/** the topbar filter exists only on routes whose list reads ?filter= */
const filterable = computed(() => route.meta.filterable === true)

/** embed mode (add-metric-history slice 2): ?embed=1 renders bare content
 *  — the tier-2 viewer augmentation iframes the metrics page same-origin
 *  and the app chrome (sidenav/topbar) would eat the small frame. */
const embedMode = computed(() => route.query.embed === '1')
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

const projectOptions = computed(() => projects.items.map((p) => ({ label: p.id, value: p.id })))

function switchProject(id: string | null) {
  if (!id) return
  if (route.name === 'settings' || route.name === 'projects') {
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
function navTarget(name: string): string {
  const p = project.value || projects.items[0]?.id || ''
  return p ? router.resolve({ name, params: { project: p } }).href : '/projects'
}

/** nav highlight: a detail view highlights its section */
function isActive(name?: string): boolean {
  if (!name) return false
  if (route.name === name) return true
  if (name === 'testruns') return route.name === 'testrun-detail'
  if (name === 'cases') return route.name === 'case-detail'
  return false
}

const sectionLabel = computed(() => {
  if (route.name === 'settings') return 'Settings'
  const item = NAV_ITEMS.find((i) => isActive(i.name))
  return item?.label ?? ''
})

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
    fontSize: '14px',
    fontSizeSmall: '13px',
    fontSizeMini: '12px',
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
  await projects.load()
})
onUnmounted(() => {
  window.removeEventListener('tor:unauthorized', onUnauthorized)
  window.removeEventListener('tor:keychange', onKeyChange)
})

function onUnauthorized() {
  if (route.name !== 'settings') {
    router.push({ name: 'settings' })
  }
}
function onKeyChange() {
  hasKey.value = !!storedKey()
  projects.load(true)
}
</script>

<template>
  <NConfigProvider
    :theme="resolved === 'dark' ? darkTheme : null"
    :theme-overrides="overrides"
  >
    <!-- embed mode (?embed=1): the tier-2 iframe mount — content only -->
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
      class="shell"
    >
      <a
        href="#main"
        class="skip-link"
      >Skip to content</a>
      <nav
        class="sidenav"
        aria-label="Primary"
      >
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
        <ul>
          <li
            v-for="item in NAV_ITEMS"
            :key="item.label"
          >
            <router-link
              v-if="item.name"
              class="nav-item"
              :to="navTarget(item.name)"
              :class="{ active: isActive(item.name) }"
              :aria-current="isActive(item.name) ? 'page' : undefined"
            >
              <TorIcon :name="item.icon" />
              <span>{{ item.label }}</span>
            </router-link>
            <!-- reserved slot: visible so the order reads final, not live -->
            <span
              v-else
              class="nav-item reserved"
              :title="`${item.label} arrive with the dashboards slot`"
            >
              <TorIcon :name="item.icon" />
              <span>{{ item.label }}</span>
            </span>
          </li>
          <li class="nav-sep" />
          <li>
            <router-link
              class="nav-item"
              to="/settings"
              :class="{ active: route.name === 'settings' }"
              :aria-current="route.name === 'settings' ? 'page' : undefined"
            >
              <TorIcon name="settings" />
              <span>Settings</span>
            </router-link>
          </li>
        </ul>
      </nav>

      <header class="topbar">
        <!-- breadcrumb: All projects → project (selector) → section -->
        <nav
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
          <template v-if="project">
            <span
              class="crumb-sep"
              aria-hidden="true"
            >/</span>
            <span
              id="project-label"
              class="tor-sr"
            >Project</span>
            <NSelect
              v-if="projectOptions.length"
              :value="project"
              :options="projectOptions"
              size="small"
              class="crumb-project"
              aria-labelledby="project-label"
              data-testid="project-switcher"
              @update:value="switchProject"
            />
            <span
              v-else
              class="crumb-project tor-mono"
            >{{ project }}</span>
            <span
              v-if="sectionLabel"
              class="crumb-sep"
              aria-hidden="true"
            >/</span>
            <span
              v-if="sectionLabel"
              class="crumb-section"
              aria-current="page"
            >{{ sectionLabel }}</span>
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
          <NTooltip placement="bottom">
            <template #trigger>
              <!-- the user chip: keyed vs anonymous, one door to Settings -->
              <button
                class="user-chip"
                :class="hasKey ? 'keyed' : 'anon'"
                type="button"
                data-testid="user-chip"
                @click="router.push({ name: 'settings' })"
              >
                <TorIcon
                  name="user"
                  :size="14"
                />
                <span class="tor-sr">{{ hasKey ? 'API key set — open settings' : 'anonymous — open settings' }}</span>
              </button>
            </template>
            {{ hasKey ? 'API key is set (Bearer auth)' : 'No API key set (works only with auth=none)' }}
          </NTooltip>
          <ThemeToggle />
        </div>
      </header>

      <main
        id="main"
        class="content"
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
  font-size: 15px;
}
.brand-name {
  letter-spacing: 0.01em;
}
.sidenav ul {
  list-style: none;
  margin: var(--tor-space-2) 0 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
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
/* reserved slot (Dashboards): reads as a nav item, does not navigate */
.nav-item.reserved {
  color: var(--color-text-muted);
  cursor: default;
}
.nav-item.reserved:hover {
  background: none;
  color: var(--color-text-muted);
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
  width: 28px;
  height: 28px;
  border-radius: 50%;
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

@media (max-width: 860px) {
  .shell {
    grid-template-columns: 56px 1fr;
    grid-template-areas: 'sidenav topbar' 'sidenav content';
  }
  .brand-name,
  .nav-item span {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
  }
  .sidenav {
    padding: var(--tor-space-3) var(--tor-space-1);
  }
  .nav-item {
    justify-content: center;
  }
  .brand {
    justify-content: center;
  }
  .content {
    padding: var(--tor-space-4);
  }
}
</style>
