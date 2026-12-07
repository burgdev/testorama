/**
 * FX-1: the Opus sweep's CRITICAL/header findings on the defect view
 * (openspec add-defect-view-refactoring, the sweep verdict appended to
 * tasks.md; the fix wave's spec delta "The defect header fits every
 * verified width"):
 *
 *   C1 the Change-state path popover opens RIGHTWARD from the summary
 *      (left: 0) and clamps to the .dview container — never past the
 *      pane's left edge where the pane's overflow cut it (the
 *      path-teaching surface was unreadable at 1440)
 *   C2 the state pill never clips its own word (the base pill rule is
 *      span-qualified so the shared `.info-data > *` chrome cannot
 *      strip its padding/min-width — the cascade fight that shaved
 *      "Open" to "Ope") and the Open pill pairs the solid salmon fill
 *      with the report's white on-bg word (dark measured 2.6:1 before)
 *   C3 whole FACTS wrap below ~1200px (every fact nowrap, row-gap 4,
 *      dots hidden under a 520px container), the title wears the
 *      report's 2-line clamp, and the tab strip's overflow carries FADE
 *      MASKS keyed to its scroll state (the chrome scrolls, the masks
 *      are the affordance)
 *   M5 the lifecycle track's exit label never truncates and no false
 *      connector hangs under New; the track caps at ~560px
 *   M9 the defect title is an h2 heading (R10): a stray click NEVER
 *      starts editing — the pencil button and the r key are the only
 *      rename entries, and both seed the draft from the current title
 *
 * jsdom cannot lay out (the defectsFrameV3 precedent), so the geometry
 * laws gate as source scans against the SFC bytes + mounted structural
 * asserts; the live bbox verification at 1440/1180/980 ran against the
 * dev server in the lane evidence (the sweep report's ask).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routeState = reactive({
  params: { project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
const routerReplace = vi.fn()
const routerPush = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: routerReplace, push: routerPush }),
}))

import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import DefectView from '@/components/defects/DefectView.vue'
import DefectHeader from '@/components/defects/DefectHeader.vue'
import DefectLifecycleTrack from '@/components/defects/DefectLifecycleTrack.vue'
import type { Mute } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

/** source text of a component (vitest stubs SFC styles — read the
 *  bytes straight off disk, the scrollLaw.spec/defectsFrameV3
 *  precedent) */
function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}
const HeaderRaw = src('../src/components/defects/DefectHeader.vue')
// S3 moved the glyph to components/entity/ (the defects-path file is
// the re-export shim until S7 deletes it) — the CSS laws read the
// component's real home
const GlyphRaw = src('../src/components/entity/DefectStatusGlyph.vue')
const TrackRaw = src('../src/components/defects/DefectLifecycleTrack.vue')
const ViewRaw = src('../src/components/defects/DefectView.vue')

/** one CSS rule body off the source (fails loudly when the selector
 *  moves — the laws must stay addressable) */
function rule(source: string, selector: string): string {
  const idx = source.indexOf(selector)
  if (idx < 0) throw new Error(`selector not found: ${selector}`)
  const open = source.indexOf('{', idx)
  const close = source.indexOf('}', open)
  return source.slice(open + 1, close)
}

const now = Date.now()

function defect(over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id: 'd2',
    projectId: 'p1',
    title: 'login 500s on the firefox checkout path when the session cookie expires mid-flow',
    state: 'known',
    category: 'product',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 4,
    lastOccurrenceAt: now - 20_000,
    caseCount: 2,
    ...over,
  } as SignatureDefect
}

function detailBody(d: SignatureDefect) {
  return {
    data: {
      defect: d,
      links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
      occurrences: [] as unknown[],
      mutes: [] as Mute[],
      resolutionPolicy: {
        policy: { mode: 'occurrence', n: 3, withinDays: 0 },
        source: 'project',
        fields: {},
      },
    },
  }
}

beforeEach(() => {
  apiMock.mockReset()
  routerReplace.mockReset()
  routerPush.mockReset()
  routeState.params = { project: 'p1' }
  routeState.query = {}
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string | number> }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/[^/]+$/.test(path) && method === 'GET') return Promise.resolve(detailBody(defect()))
    if (/\/defects\/[^/]+\/timeline$/.test(path)) return Promise.resolve({ data: [] })
    if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
    if (/\/results\/[^/]+\/document$/.test(path))
      return Promise.resolve({ error: { message: 'expected 200, got 500', trace: 'at app.ts:42' } })
    return Promise.resolve({ data: {}, page: { total: 0 } })
  })
})

afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

const RouterLinkStub = {
  props: ['to'],
  template: '<a :href="typeof to === \'string\' ? to : \'#\'" :data-to="JSON.stringify(to)"><slot /></a>',
}

/** the full detail through DefectView (the mounted-header grammar) */
async function mountDetail() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(DefectView, {
    props: {
      project: 'p1',
      defectId: 'd2',
      rows: [],
      full: false,
      pagerText: '1 / 1',
      pagerIndex: 0,
      rowCount: 1,
    },
    global: {
      plugins: [pinia],
      components: { RouterLink: RouterLinkStub },
    },
    attachTo: document.body,
  })
  await flushPromises()
  await flushPromises()
  return w
}

/** the header alone (rename mechanics need no feed) */
async function mountHeader(extra: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(DefectHeader, {
    props: {
      project: 'p1',
      kind: 'defect',
      defect: defect(),
      muteCount: 0,
      policySummary: null,
      renameHint: 0,
      trackerNames: [],
      ...extra,
    },
    global: { plugins: [pinia], components: { RouterLink: RouterLinkStub } },
    attachTo: document.body,
  })
  await flushPromises()
  return w
}

// ══ C1: the path popover opens rightward, clamped to the pane ═══════

describe('the C1 popover anchor (FX review must-fix pin)', () => {
  it('the popover anchors to the ACTION ROW (offset 0), never the summary: .dactions is the positioned context and .state-menu is static', async () => {
    const src = await import('fs').then((f) => f.readFileSync('src/components/defects/DefectHeader.vue', 'utf8'))
    // the positioning context: the action row carries position: relative
    expect(src).toMatch(/\.dactions\s*\{[^}]*position:\s*relative/s)
    // the menu must NOT capture the anchor
    expect(src).toMatch(/\.dmenu\.state-menu\s*\{[^}]*position:\s*static/s)
    // the clamp is cqw-based (measured from the .dview container)
    expect(src).toMatch(/\.state-pop\s*\{[^}]*width:\s*min\(400px,\s*calc\(100cqw\s*-\s*32px\)\)/s)
  })
})

describe('C1: the Change-state popover', () => {
  it('anchors at the summary\'s left edge (left: 0), never right-aligned', () => {
    const pop = rule(HeaderRaw, '.state-pop {')
    expect(pop).toContain('left: 0')
    expect(pop).not.toContain('right: 0')
  })

  it('clamps its width to the .dview container (cqw), not the viewport', () => {
    const pop = rule(HeaderRaw, '.state-pop {')
    expect(pop).toContain('min(400px, calc(100cqw - 32px))')
    expect(pop).not.toContain('100vw')
  })

  it('mounts as the role=menu popover under the summary', async () => {
    const w = await mountDetail()
    const menu = w.find('[data-testid="change-state-menu"]')
    expect(menu.exists()).toBe(true)
    menu.element.setAttribute('open', '')
    await flushPromises()
    const pop = menu.find('.state-pop')
    expect(pop.exists()).toBe(true)
    expect(pop.attributes('role')).toBe('menu')
    w.unmount()
  })
})

// ══ C2: the pill never clips its word; the fill stays the report's ══

describe('C2: the state pill', () => {
  it('the base rule is span-qualified so the shared .info-data chrome cannot strip it', () => {
    // the cascade fight: `.info-data > *` (padding:0, min-width:0)
    // matches the pill at equal specificity and ships later in the
    // bundle — only a more specific selector holds the pill's own box
    const base = rule(GlyphRaw, 'span.statepill {')
    expect(base).toContain('flex-shrink: 0')
    expect(base).toContain('min-width: max-content')
    expect(base).toContain('padding: 2px 10px 2px 3px')
  })

  it('every tone reads the TINTED pair: -bg-subtle fill, -text word (fix-status-contrast M1)', () => {
    // the solid -bg/-on-bg fills measured 4.49 (broken/Open), 3.74
    // (failed/New) and 2.96 (unknown/Suggested) light, 2.58 dark — the
    // UX audit's M1 moved every status chip to the tinted grammar
    // (-bg-subtle + -text, the run header's verdict pill precedent)
    for (const tone of ['tone-failed', 'tone-passed', 'tone-skipped', 'tone-unknown']) {
      const r = rule(GlyphRaw, `.statepill.${tone} {`)
      expect(r).toMatch(/--sp-bg: var\(--color-status-[\w-]+-bg-subtle\)/)
      expect(r).toMatch(/--sp-fg: var\(--color-status-[\w-]+-text\)/)
    }
  })

  it('the Open pill rides the FAILED pair (fix-defect-icon-system §2a: the Open lane is one lane with one red)', () => {
    // known moved from broken to failed — the registry's Open chip, the
    // nav badge and the pill print the SAME red; salmon broken keeps its
    // single meaning, the Allure result status (so no .tone-broken rule
    // exists at all any more)
    const r = rule(GlyphRaw, '.statepill.tone-failed {')
    expect(r).toContain('--sp-bg: var(--color-status-failed-bg-subtle)')
    expect(r).toContain('--sp-fg: var(--color-status-failed-text)')
    expect(GlyphRaw).not.toContain('.statepill.tone-broken')
    expect(GlyphRaw).not.toContain('.glyph.broken')
  })

  it('every pill is the tinted pair — the two solid inverted variants are gone (§2a.2)', () => {
    // unstable reads its own --tor-status tinted pair (the token exists,
    // brand.css), muted the registry Muted chip's neutral pair
    const u = rule(GlyphRaw, '.statepill.tone-unstable {')
    expect(u).toContain('--sp-bg: var(--tor-status-unstable-bg-subtle)')
    expect(u).toContain('--sp-fg: var(--tor-status-unstable-text)')
    const m = rule(GlyphRaw, '.statepill.tone-muted {')
    expect(m).toContain('--sp-bg: var(--color-control-bg)')
    expect(m).toContain('--sp-fg: var(--color-text-secondary)')
  })

  it('renders the whole word inside the info line (no truncation attributes)', async () => {
    const w = await mountDetail()
    const pill = w.find('[data-testid="state-pill"]')
    expect(pill.attributes('data-state')).toBe('known')
    expect(pill.find('.pill-word').text()).toBe('Open')
    const word = pill.find('.pill-word').element as HTMLElement
    expect(word.style.textOverflow).toBe('')
    expect(word.classList.contains('truncated')).toBe(false)
    w.unmount()
  })
})

// ══ C3: the header fits every verified width ════════════════════════

describe('C3: the info line, the title, the tab strip', () => {
  it('whole facts wrap: the line wraps with a 4px row gap', () => {
    const info = rule(HeaderRaw, '.dhead-info {')
    expect(info).toContain('flex-wrap: wrap')
    expect(info).toContain('row-gap: 4px')
  })

  it('every fact is nowrap (a wrap moves a whole fact, never a word)', () => {
    expect(rule(HeaderRaw, '.info-link {')).toContain('white-space: nowrap')
    expect(rule(HeaderRaw, '.info-fact {')).toContain('white-space: nowrap')
  })

  it('the dots hide under a 520px detail container (a container query, never viewport media)', () => {
    const at = HeaderRaw.indexOf('@container (max-width: 520px)')
    expect(at).toBeGreaterThanOrEqual(0)
    const q = HeaderRaw.slice(at)
    expect(q).toContain('.dhead-info .info-history')
    expect(q).toContain('display: none')
    expect(HeaderRaw).not.toMatch(/@media\s*\(max-width: 520px\)/)
  })

  it('the title wears the report\'s 2-line clamp (.rp-title), not a 1-line ellipsis', () => {
    const title = rule(HeaderRaw, '.dtitle-main {')
    expect(title).toContain('-webkit-line-clamp: 2')
    expect(title).toContain('-webkit-box-orient: vertical')
    expect(title).not.toContain('text-overflow: ellipsis')
    expect(title).not.toContain('white-space: nowrap')
  })

  it('the tab strip\'s overflow affordance: fade masks keyed to the scroll state', () => {
    // the shared chrome scrolls the strip with its bar hidden; the
    // masks are the affordance that more tabs sit past an edge
    expect(ViewRaw).toContain(`:data-scroll="tabsScroll"`)
    expect(rule(ViewRaw, ".tabs[data-scroll='start'] {")).toContain('mask-image')
    expect(rule(ViewRaw, ".tabs[data-scroll='end'] {")).toContain('mask-image')
    const middle = rule(ViewRaw, ".tabs[data-scroll='middle'] {")
    expect(middle).toContain('mask-composite: intersect')
    // the smooth scroll is motion-safe only
    const motion = ViewRaw.slice(ViewRaw.indexOf('@media (prefers-reduced-motion: no-preference)'))
    expect(motion).toContain('scroll-behavior: smooth')
  })

  it('mounts with every fact rendered and the strip scrollable from mount', async () => {
    const w = await mountDetail()
    const info = w.find('.dhead-info')
    expect(info.findAll('.info-link, .info-fact').length).toBeGreaterThanOrEqual(3)
    const tabs = w.find('[data-testid="defect-view"] .tabs')
    expect(['none', 'start', 'middle', 'end']).toContain(tabs.attributes('data-scroll'))
    w.unmount()
  })
})

// ══ M5: the lifecycle track's exit reads whole, no false branch ═════

describe('M5: the lifecycle track', () => {
  it('the track caps at ~560px (a compact path, never sparse dots)', () => {
    expect(rule(TrackRaw, '.ltrack {')).toContain('max-width: 560px')
  })

  it('the exit label never truncates: no max-width, no ellipsis, nowrap', () => {
    expect(rule(TrackRaw, '.ltrack-exit .ltrack-node {')).toContain('max-width: none')
    const word = rule(TrackRaw, '.ltrack-exit .ltrack-word {')
    expect(word).toContain('white-space: nowrap')
    expect(word).not.toContain('ellipsis')
  })

  it('the stem connector is gone (no false exit-only-from-New branch)', () => {
    expect(TrackRaw).not.toContain('ltrack-exit-stem')
  })

  it('below 1024 the track wraps one state a line, words whole, the exit on its own line, no connector (unify-defects-runs-anatomy M13)', () => {
    const at = TrackRaw.indexOf('@media (max-width: 1023px)')
    expect(at).toBeGreaterThan(-1)
    // the media block: from its opening brace to its matching close
    let depth = 0
    let end = TrackRaw.indexOf('{', at)
    for (let i = end; i < TrackRaw.length; i++) {
      if (TrackRaw[i] === '{') depth++
      else if (TrackRaw[i] === '}' && --depth === 0) {
        end = i
        break
      }
    }
    const block = TrackRaw.slice(at, end)
    expect(rule(block, '.ltrack-row {')).toContain('flex-direction: column')
    expect(rule(block, '.ltrack-line {')).toContain('display: none')
    expect(rule(block, '.ltrack-node {')).toContain('max-width: none')
    const word = rule(block, '.ltrack-word {')
    expect(word).toContain('text-overflow: clip')
    expect(word).toContain('overflow: visible')
    // from 1024 the track is the one row: the base rule keeps its row
    expect(rule(TrackRaw, '.ltrack-row {')).not.toContain('column')
  })

  it('mounts the whole exit words, and nothing interactive', async () => {
    const w = mount(DefectLifecycleTrack, { props: { state: 'known' } })
    const exit = w.find('[data-node="invalid"]')
    expect(exit.text()).toBe('Closed: not a defectfrom any state')
    expect(w.find('.ltrack-exit-stem').exists()).toBe(false)
    expect(w.findAll('button, a, [role="button"]').length).toBe(0)
    w.unmount()
  })
})

// ══ M9: the title is a heading; rename is a pencil button or r ══════

describe('M9: the title heading + the rename entries', () => {
  it('the title is an h2 (R10), not a p[role=button]', async () => {
    const w = await mountDetail()
    const title = w.find('[data-testid="defect-title"]')
    expect(title.element.tagName).toBe('H2')
    expect(title.attributes('role')).toBeUndefined()
    expect(title.attributes('tabindex')).toBeUndefined()
    w.unmount()
  })

  it('a stray click on the title NEVER starts editing', async () => {
    const w = await mountHeader()
    await w.find('[data-testid="defect-title"]').trigger('click')
    expect(w.find('[data-testid="defect-title-input"]').exists()).toBe(false)
    w.unmount()
  })

  it('the pencil button opens the rename with the draft seeded', async () => {
    const w = await mountHeader()
    const pencil = w.find('[data-testid="defect-rename"]')
    expect(pencil.exists()).toBe(true)
    expect(pencil.attributes('aria-label')).toBe('Rename this defect')
    await pencil.trigger('click')
    const input = w.find('[data-testid="defect-title-input"]')
    expect(input.exists()).toBe(true)
    expect((input.element as HTMLInputElement).value).toBe(defect().title)
    w.unmount()
  })

  it('the r key (renameHint) opens it too, draft seeded from the title', async () => {
    const w = await mountHeader()
    expect(w.find('[data-testid="defect-title-input"]').exists()).toBe(false)
    await w.setProps({ renameHint: 1 } as never)
    const input = w.find('[data-testid="defect-title-input"]')
    expect(input.exists()).toBe(true)
    // the regression the pencil round caught: the hint path used to
    // mount the editor with an EMPTY draft
    expect((input.element as HTMLInputElement).value).toBe(defect().title)
    w.unmount()
  })

  it('a suggestion title carries no pencil (not renamable)', async () => {
    const w = await mountHeader({
      kind: 'suggestion',
      defect: null,
      suggestion: {
        id: 'sug-1',
        projectId: 'p1',
        kind: 'fingerprint',
        caseId: 'case-1',
        resultId: 'r1',
        category: 'product',
        state: 'open',
        sampleStatus: 'failed',
        sampleMessage: 'expected 200, got 500',
        occurrences: 1,
        firstSeenAt: now,
        lastSeenAt: now,
      } as never,
    })
    expect(w.find('[data-testid="defect-rename"]').exists()).toBe(false)
    w.unmount()
  })
})
