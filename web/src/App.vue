<script setup lang="ts">
/**
 * App shell: left nav + top bar (project switcher, connection, theme).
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
import { useTheme } from '@/composables/useTheme'
import { useProjectsStore } from '@/stores/projects'
import { storedKey } from '@/api/client'
import { STATUS_PALETTE } from '@/styles/statusPalette'

const { resolved } = useTheme()
const route = useRoute()
const router = useRouter()
const projects = useProjectsStore()

const nav = [
  { name: 'testruns', label: 'Test runs', icon: 'list' },
  { name: 'live', label: 'Live', icon: 'radio' },
  { name: 'triage', label: 'Triage', icon: 'shield' },
  { name: 'cases', label: 'Cases', icon: 'layers' },
  { name: 'reports', label: 'Reports', icon: 'file' },
] as const

const project = computed(() => (route.params.project as string) ?? '')
const hasKey = ref(!!storedKey())

const projectOptions = computed(() =>
  projects.items.map((p) => ({ label: p.id, value: p.id })),
)

function switchProject(id: string | null) {
  if (!id) return
  const target = { ...route, params: { ...route.params, project: id } }
  if (route.name === 'settings') {
    router.push({ name: 'testruns', params: { project: id } })
  } else {
    router.push(target)
  }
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
    <div class="shell">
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
          to="/"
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
            v-for="item in nav"
            :key="item.name"
          >
            <router-link
              class="nav-item"
              :to="`/p/${project}/${item.name}`"
              :class="{ active: route.name === item.name || (item.name === 'testruns' && route.name === 'testrun-detail') }"
              :aria-current="route.name === item.name ? 'page' : undefined"
            >
              <TorIcon :name="item.icon" />
              <span>{{ item.label }}</span>
            </router-link>
          </li>
          <li class="nav-sep" />
          <li>
            <router-link
              class="nav-item"
              to="/settings"
              :class="{ active: route.name === 'settings' }"
            >
              <TorIcon name="settings" />
              <span>Settings</span>
            </router-link>
          </li>
        </ul>
      </nav>

      <header class="topbar">
        <div class="topbar-project">
          <span
            id="project-label"
            class="topbar-label"
          >Project</span>
          <NSelect
            v-if="projectOptions.length"
            :value="project || undefined"
            :options="projectOptions"
            size="small"
            style="width: min(200px, 42vw)"
            aria-labelledby="project-label"
            @update:value="switchProject"
          />
          <span
            v-else
            class="topbar-empty"
          >{{ projects.error ? 'unavailable' : '…' }}</span>
        </div>
        <div class="topbar-right">
          <NTooltip placement="bottom">
            <template #trigger>
              <span
                class="auth-dot"
                :class="hasKey ? 'keyed' : 'anon'"
                data-testid="auth-state"
              >
                <span class="tor-sr">{{ hasKey ? 'API key set' : 'anonymous' }}</span>
              </span>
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
.shell {
  display: grid;
  grid-template-columns: 240px 1fr;
  grid-template-rows: 48px 1fr;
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
  border-right: 1px solid var(--color-border-default);
  /* dark rail in BOTH themes: the rail sits on the recessed canvas step
   * of the elevation ramp — darker than the content panes beside it. */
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
.nav-sep {
  height: 1px;
  margin: var(--tor-space-2) var(--tor-space-1);
  background: var(--color-border-subtle);
}

.topbar {
  grid-area: topbar;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-4);
  padding: 0 var(--tor-space-6);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  /* grid item: without this the 1fr column track inherits the topbar's
   * min-content (fixed-width project select) and the whole shell overflows
   * narrow viewports (QA5) — shrink, don't drive the track. */
  min-width: 0;
}
.topbar-project {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  min-width: 0;
}
.topbar-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.08em;
}
.topbar-empty {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.topbar-right {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.auth-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
}
.auth-dot.keyed {
  background: var(--color-focus-ring);
}
.auth-dot.anon {
  background: var(--color-border-strong);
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
