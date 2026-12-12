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
 *
 * THE TWO TIERS of the rail (fix-styleguide-390-frame, design D1):
 * above 640 it is the 200px column beside the section; at the compact
 * tier (≤640, L8) the SAME buttons become ONE ROW above the section —
 * a strip that scrolls sideways and never wraps — with the same
 * `sg-nav-*` testids, the same `?s=` writer and the same `aria-current`,
 * so the flags journey and a deep link work at both tiers. The active
 * button is scrolled into the strip's view (on mount, on each section
 * change and once more after the font swap, which moves the buttons),
 * and so is a button that takes KEYBOARD FOCUS (the fix round, UI review
 * P1-1): the browser's own focus scroll leaves a partly visible button
 * partly hidden.
 *
 * THE HEAD at the compact tier (the fix round, UI review P1-2; design
 * D7): the one desktop row cannot hold the eyebrow, the note and three
 * toggles in 366px — the labels broke INSIDE their pills and the note
 * was crushed into a five-line sliver. At 640 and below the rows wrap,
 * the note takes its own line and a label never breaks (the CSS block
 * at the end of the style, cited there).
 *
 * THE WIDTH RULE (design D3): at the compact tier `.sg-main` adds no
 * inline padding, cap or rule of its own — the shell's 12px gutter is
 * the page gutter, so a section is exactly as wide as a routed page's
 * content (366px at a 390 viewport; the old 24px inset made 318, a
 * width no page has). The `sg-frame` flag's 390px cap and rule are
 * DESKTOP-ONLY: they preview a column inside the desktop tiers, a
 * known limit (its media queries stay desktop) that this leaves alone.
 */
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { reapplyTheme, useTheme, writeThemeAttribute } from '@/composables/useTheme'
import { ENTITY_CARDS } from '@/components/ui/entityCards'
import { COMPACT_MAX } from '@/lib/viewport'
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

/** THE ACTIVE BUTTON KEEPS IN VIEW (design D1): at the compact tier the
 *  rail is a sideways scroller narrower than its 36 buttons, so the
 *  open section's button is scrolled into its view — on mount, on each
 *  `openId` change and once more after the fonts are ready (the swap
 *  re-measures every label, so the first scroll can land short). Both
 *  axes `nearest`: the strip is already in the pane's view vertically,
 *  so the pane itself never moves (design, Risks). COMPACT ONLY: above
 *  640 the rail is a 1320px column that is NOT a scroller (the page
 *  scrolls), and a `nearest` scroll there would move the pane on load to
 *  a button far down it, taking a deep-linked section's top out of view
 *  — the desktop tier's behaviour stays what it was (measured on the
 *  tree before this guard: the pane at scrollTop 159 for TorSection).
 *  The breakpoint is the house constant (lib/viewport: no surface
 *  re-invents one), read the way DetectorEditor reads NARROW_MAX.
 *  jsdom (the unit specs) has neither `scrollIntoView` nor
 *  `document.fonts`: guarded, the house way (RunSwitcher). */
const rail = ref<HTMLElement | null>(null)

/** scroll one rail button whole into the strip's view, compact only */
function revealInStrip(el: HTMLElement | null | undefined): void {
  if (typeof window === 'undefined' || !window.matchMedia(`(max-width: ${COMPACT_MAX}px)`).matches) return
  if (el && typeof el.scrollIntoView === 'function') {
    el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
  }
}

function revealActive(): void {
  revealInStrip(rail.value?.querySelector<HTMLElement>('[aria-current="true"]'))
}

/** THE FOCUSED BUTTON TOO (the fix round, UI review P1-1): Chromium does
 *  not scroll a PARTLY visible focused element into view, and the reveal
 *  above runs only when the section changes — so a Tab along the strip
 *  left 11 of 36 stops partly hidden (TorStatusLetter showed 9 of its
 *  114px: no label, a sliver of ring). The same scroll on `focusin`
 *  (it bubbles; `focus` does not), behind the same guard. */
function revealFocused(event: FocusEvent): void {
  revealInStrip(event.target instanceof HTMLElement ? event.target : null)
}

onMounted(() => {
  revealActive()
  if ('fonts' in document) void document.fonts.ready.then(revealActive)
})
watch(openId, revealActive, { flush: 'post' })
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
        ref="rail"
        class="sg-rail"
        aria-label="Styleguide sections"
        @focusin="revealFocused"
      >
        <button
          v-for="s in sectionDefs"
          :key="s.id"
          class="sg-rail-btn tor-hit tor-ring-inset"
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
@media (hover: hover) {
  .sg-rail-btn:hover {
    background: var(--color-control-bg-hover);
    color: var(--color-text-primary);
  }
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

/* THE COMPACT TIER (≤640, L8; fix-styleguide-390-frame, design D1):
 * the rail becomes ONE ROW above the section. It never wraps and
 * scrolls sideways; its block padding (--tor-space-3) hosts the
 * .tor-hit inset (a 44px hit on a 34px row reaches 5px past it) because
 * a horizontal scroller clips what overflows vertically; its inline
 * padding is 0, so the first button aligns with the section's edge
 * (the gutter is the pane's). The buttons keep their size and their
 * labels on one line. The inline-end rule becomes a bottom rule. */
@media (max-width: 640px) {
  .sg-body {
    flex-direction: column;
  }
  .sg-rail {
    flex-direction: row;
    flex-wrap: nowrap;
    width: auto;
    padding: var(--tor-space-3) 0;
    border-inline-end: 0;
    border-bottom: 1px solid var(--color-border-subtle);
    overflow-x: auto;
    overflow-y: hidden;
  }
  .sg-rail-btn {
    flex: none;
    white-space: nowrap;
  }
  /* THE WIDTH RULE (design D3): the section is as wide as a routed
   * page's content — the shell's compact gutter is the page gutter, so
   * .sg-main adds no inline padding of its own (366px at a 390), and
   * the sg-frame flag's desktop cap and rule are dropped: the compact
   * tier IS the frame (they would cut every image to 365 with a stray
   * rule at its right edge). */
  .sg-main {
    padding: var(--tor-space-3) 0;
  }
  .sg-390 .sg-main {
    max-width: none;
    border-inline-end: 0;
  }
  /* THE HEAD at the compact tier (the fix round, UI review P1-2; design
   * D7). The desktop row held the eyebrow, the note and three toggles
   * side by side; in 366px it crushed the note into a five-line sliver
   * and broke every toggle's label INSIDE its pill. Three rules: the
   * rows wrap (an 8px row gap keeps the head short); the note takes its
   * own line; a toggle's label never breaks. The toggles keep their auto
   * inline start margin, so on their own row they sit at the end. */
  .sg-head {
    flex-wrap: wrap;
    row-gap: var(--tor-space-2);
  }
  .sg-note {
    flex-basis: 100%;
  }
  .sg-toggles .tor-btn {
    white-space: nowrap;
  }
}
</style>
