<script setup lang="ts">
/**
 * THE living styleguide route (add-design-system S2, DESIGN.md §4.1):
 * `/_styleguide` — every ui/ primitive in every state, rendered from
 * PURE fixtures (no API, no store) inside the real app shell with the
 * real tokens, theme switch and Naive provider.
 *
 * WHY A ROUTE, not Storybook: zero new toolchain; the journey/visual
 * suites can reach it; the primitives render exactly as they ship.
 *
 * HIDDEN BY CONTRACT (owner call 11.2): shipped in the release build
 * as a lazy chunk, UNLINKED from any nav, `<meta name="robots"
 * content="noindex">` while mounted (set here, removed on leave), and
 * never in any sitemap (none exists; the noindex belt-and-braces the
 * owner asked for — "not found/indexed").
 *
 * SECTIONS BY GLOB (the fixture strategy, §4.1):
 * `import.meta.glob('./styleguide/sections/*.vue')` — a new primitive
 * adds a section file and never edits this view (parallel lanes stay
 * disjoint; L9 pins the pairing).
 *
 * URL STATE (§4.1): the open section (`?s=`), theme (`?sg-theme=`),
 * parity scale (`.tor-type-v1`, `?sg-scale=`) and the 390px frame
 * (`?sg-frame=`) are QUERY — written by spreading `route.query`
 * (never a bare query object), so deep links are shareable, the
 * visual suite is deterministic without setup clicks, and S-N's flags
 * journey has replace-on-step writers it owns. The ENTITY_CARDS
 * provide is the FIXTURE registry with latency/failure toggles
 * (cardRegistry.ts); S3's real registry lands in main.ts.
 */
import { computed, onBeforeUnmount, onMounted, provide, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { reapplyTheme, useTheme, writeThemeAttribute } from '@/composables/useTheme'
import { ENTITY_CARDS } from '@/components/ui/entityCards'
import { fixtureCardRegistry } from './styleguide/cardRegistry'

const route = useRoute()
const router = useRouter()
const { resolved } = useTheme()

provide(ENTITY_CARDS, fixtureCardRegistry())

/** the sections, by filename key — a new primitive adds a file, never
 *  an edit here (the glob is the registry) */
const sections = import.meta.glob('./styleguide/sections/*.vue', { eager: true }) as Record<
  string,
  { default: unknown }
>
const sectionDefs = Object.keys(sections)
  .map((path) => {
    const file = path.split('/').pop()!
    return { id: file.replace(/\.vue$/, ''), comp: sections[path]!.default }
  })
  .sort((a, b) => a.id.localeCompare(b.id))

const openId = computed(() => {
  const q = String(route.query.s ?? '')
  return sectionDefs.some((s) => s.id === q) ? q : (sectionDefs[0]?.id ?? '')
})
const openComp = computed(() => sectionDefs.find((s) => s.id === openId.value)?.comp)
const theme = computed(() => (String(route.query['sg-theme'] ?? '') === 'dark' ? 'dark' : String(route.query['sg-theme'] ?? '') === 'light' ? 'light' : null))
const scale = computed(() => String(route.query['sg-scale'] ?? '') === '1')
const frame = computed(() => String(route.query['sg-frame'] ?? '') === '390')

/** THE writer law (§4.1): spread route.query — never a bare object
 *  (later writers would erase earlier flags; S-N's zen survives).
 *  Values may be `undefined` to REMOVE a key: `null` would leave a
 *  bare `?sg-scale` key in the URL (the opus-review minor). */
function writeQuery(patch: Record<string, string | undefined>): void {
  void router.replace({ query: { ...route.query, ...patch } })
}

function openSection(id: string): void {
  writeQuery({ s: id })
}
function setTheme(next: 'light' | 'dark'): void {
  writeQuery({ 'sg-theme': next })
}
function toggleScale(): void {
  writeQuery({ 'sg-scale': scale.value ? undefined : '1' })
}
function toggleFrame(): void {
  writeQuery({ 'sg-frame': frame.value ? undefined : '390' })
}

// the query DRIVES the theme (deep links are deterministic); absent —
// the app's resolved scheme stands. TRANSIENT + UNSAVED (the
// opus-review fix round): `?sg-theme=` must NEVER go through
// `useTheme().set` — that persists the ACCOUNT preference, so a
// shared link or the visual suite running as a real account would
// mutate the reader's saved theme. The scheme is written straight to
// the document root through the same no-motion-frame helper the app
// uses (tokens.css/brand.css scope the vars to `:root[data-theme]`,
// so a subtree attribute cannot re-declare them — the transient
// document-root write is the scoped mechanism that actually works,
// and it saves nothing). On leave — or when the param goes away —
// `reapplyTheme()` re-asserts the app's own scheme.
watch(
  theme,
  (t) => {
    if (t) writeThemeAttribute(document.documentElement, t)
    else reapplyTheme()
  },
  { immediate: true },
)
onBeforeUnmount(() => reapplyTheme())

// NOINDEX while mounted (owner call 11.2); on leave the PRIOR content
// is restored (or the meta we created is removed) — never a blind
// 'index' (the opus-review minor)
let robots: HTMLMetaElement | null = null
let robotsPrior: string | null = null
onMounted(() => {
  robots = document.querySelector('meta[name="robots"]')
  if (robots) {
    robotsPrior = robots.content
    robots.content = 'noindex'
  } else {
    robots = document.createElement('meta')
    robots.name = 'robots'
    robots.content = 'noindex'
    document.head.appendChild(robots)
  }
})
onBeforeUnmount(() => {
  if (!robots) return
  if (robotsPrior !== null) robots.content = robotsPrior
  else robots.remove()
  robots = null
})

const themeLabel = computed(() => `Theme: ${theme.value ?? resolved.value}`)
</script>

<template>
  <div
    class="sg"
    :class="{ 'sg-390': frame }"
    data-testid="styleguide"
  >
    <header class="sg-head">
      <span class="tor-eyebrow">Testorama styleguide</span>
      <span class="sg-note">living fixtures · pure data · no API</span>
      <div class="sg-toggles">
        <button
          class="tor-btn ghost small"
          type="button"
          data-testid="sg-theme-toggle"
          :aria-pressed="theme === 'dark'"
          @click="setTheme(theme === 'dark' ? 'light' : 'dark')"
        >
          {{ themeLabel }}
        </button>
        <button
          class="tor-btn ghost small"
          type="button"
          data-testid="sg-scale-toggle"
          :aria-pressed="scale"
          @click="toggleScale()"
        >
          .tor-type-v1
        </button>
        <button
          class="tor-btn ghost small"
          type="button"
          data-testid="sg-frame-toggle"
          :aria-pressed="frame"
          @click="toggleFrame()"
        >
          390px
        </button>
      </div>
    </header>

    <div class="sg-body">
      <nav
        class="sg-rail"
        aria-label="Styleguide sections"
      >
        <button
          v-for="s in sectionDefs"
          :key="s.id"
          class="sg-rail-btn"
          :class="{ 'tor-row-on': s.id === openId }"
          type="button"
          :data-testid="`sg-nav-${s.id}`"
          :aria-current="s.id === openId ? 'true' : undefined"
          @click="openSection(s.id)"
        >
          {{ s.id }}
        </button>
      </nav>
      <main
        class="sg-main"
        :class="{ 'tor-type-v1': scale }"
      >
        <component
          :is="openComp"
          :key="openId"
        />
      </main>
    </div>
  </div>
</template>

<style scoped>
.sg {
  display: flex;
  flex-direction: column;
  min-height: 100%;
  background: var(--color-bg-canvas);
}
.sg-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-subtle);
}
.sg-note {
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.sg-toggles {
  margin-inline-start: auto;
  display: flex;
  gap: var(--tor-space-2);
}
.sg-body {
  display: flex;
  flex: 1;
  min-height: 0;
}
.sg-rail {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--tor-space-3);
  width: 200px;
  flex: none;
  border-inline-end: 1px solid var(--color-border-subtle);
  overflow-y: auto;
}
.sg-rail-btn {
  border: 0;
  background: none;
  text-align: start;
  padding: 0 var(--tor-space-2);
  height: var(--tor-row-height);
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.sg-rail-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.sg-main {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
  padding: var(--tor-space-4) var(--tor-space-6);
}
/* the 390px frame: the mobile class, framed — content reflows inside
 * the real breakpoints without shrinking the shell */
.sg-390 .sg-main {
  max-width: 390px;
  border-inline-end: 1px solid var(--color-border-default);
}
</style>
