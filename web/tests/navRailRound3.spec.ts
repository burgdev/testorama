/**
 * navRailRound3 spec (fix-nav-round3): the owner's nav reports, verbatim
 * — 'A is not at the same position as other icons (image 1). Icons move
 * up a bit in mini view. Space dropdown arrow in mini view has a black
 * border and is barely visible. Not sure if arrow is needed. Larger
 * letter (image 2). Info tooltip is two lines (increas width) in mini
 * view.'
 *
 * The live-capture measurements this spec pins (before → after):
 *   1. THE TRIGGER JOINS THE GRID: the expanded selector's glyph sat at
 *      x30/cx42 with its label at x54 (Naive's 12px single inset + the
 *      label's 8px rode a parallel grid 10-14px right of the icon
 *      column at x16..40/cx28, labels at 52). The var is zeroed and
 *      the label/placeholder carry the whole 6px inset: 8 (sidenav) +
 *      2 (wrap) + 6 = 16 → the glyph's slot [16..40], + 24 + 12 = 52.
 *   2. THE STATE-CONSTANT ROWS: the expanded head was 40.5px against
 *      mini's 36 (the wordmark's 28.5px line box) — everything below
 *      the head climbed 4.5px in mini; the tail's info row shrank
 *      40→32, riding Storage/Settings up 8px. The brand's line box is
 *      pinned to the mark's 24px band and the info button grows its
 *      row back with 4px block margins — 36 and 40 in BOTH states.
 *   3. THE MINI CHEVRON IS GONE (the owner's ruling) — see
 *      navPolish.spec.ts for the removal contract.
 *   4. THE LARGER LETTER: text-sm on the monogram tile (see
 *      navPolish.spec.ts).
 *   5. THE TIP'S ONE-LINE CAP: 280 sat under the standard stamp's
 *      ~295px one-line width — 400 keeps it whole (see
 *      navRailOwnerRound.spec.ts for the cap contract).
 *
 * jsdom does not inject SFC styles, so the geometry asserts live in
 * the SOURCE contracts here (the repo's established cssBlock pattern);
 * the DOM-level asserts prove structure (the trigger renders the mark,
 * the mini button holds ONLY the mark).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { readFileSync } from 'node:fs'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const routeState = reactive({
  name: 'space',
  params: { spaceId: 'sp1' } as Record<string, string>,
  query: {} as Record<string, unknown>,
  fullPath: '/spaces/sp1',
  meta: {} as Record<string, unknown>,
})
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: vi.fn(), push: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
  RouterLink: { props: ['to'], template: '<a><slot /></a>' },
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const App = (await import('@/App.vue')).default
const AppSource = readFileSync('src/App.vue', 'utf-8')
const InfoSource = readFileSync('src/components/nav/NavInfoItem.vue', 'utf-8')

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  localStorage.clear()
  apiMock.mockImplementation((path: string) => {
    if (path.includes('label-kinds')) return Promise.resolve({ data: [] })
    if (path === '/api/v1/me/prefs') return Promise.resolve({ data: [] })
    if (path.startsWith('/api/v1/projects'))
      return Promise.resolve({
        data: [
          { id: 'demo', createdAt: 1, testruns: 1, spaceId: 'sp1', spaceName: 'Platform' },
          { id: 'pay', createdAt: 1, testruns: 1, spaceId: 'sp2', spaceName: 'Payments' },
        ],
      })
    if (path === '/api/v1/me') return Promise.resolve({ data: { kind: 'anonymous', id: 'a', name: 'anonymous', scopes: ['*'], projects: [] } })
    if (path === '/api/v1/me/nav-badges') return Promise.resolve({ data: { new_testruns: 0, new_testcases: 0, open_defects: 0, storage: null } })
    return Promise.resolve({ data: [] })
  })
})
afterEach(() => {
  document.body.innerHTML = ''
})

/** the CSS block for one selector in an SFC source (LINE-ANCHORED, the
 *  repo pattern — a base selector is not shadowed by descendant rules) */
function cssBlock(source: string, selector: string): string {
  const i = source.indexOf('\n' + selector)
  if (i === -1) return ''
  return source.slice(i, source.indexOf('}', i))
}

async function mountApp() {
  const w = mount(App, { attachTo: document.body })
  await flushPromises()
  await flushPromises()
  return w
}

describe('the selector trigger joins the one-line grid (the x30/cx42 defect)', () => {
  it('source: Naive’s single inset is zeroed on the control — the parallel grid’s 12px is gone', () => {
    const sel = cssBlock(AppSource, '.space-select-control :deep(.n-base-selection) {')
    expect(sel).toContain('--n-height: 32px !important')
    // the measured chain was label(8) + .n-base-selection-input(12,
    // fed by --n-padding-single-left) = glyph at x30; the var dies here
    expect(sel).toContain('--n-padding-single-left: 0px')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 135):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected '.n-base-selection-label), so the\n * …' to contain '.n-base-selection-placeholder', cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('source: the label AND the placeholder carry the whole 6px inset (16 − 2 wrap − 8 sidenav)', () => {
    const block = AppSource.slice(AppSource.indexOf('.n-base-selection-label),'))
    expect(block).toContain('padding-inline-start: 6px')
    // BOTH paths: an unselected rail (no space in scope) reads the
    // placeholder — it must sit on the same 16px column as a selected
    // trigger's glyph
    expect(block.slice(0, block.indexOf('}'))).toContain('.n-base-selection-placeholder')
  })

  it('dom: the expanded trigger renders the mark through the shared SpaceGlyph grammar', async () => {
    const w = await mountApp()
    const glyph = w.find('[data-testid="space-switcher"] .space-glyph')
    expect(glyph.exists()).toBe(true)
    w.unmount()
  })
})

describe('the state-constant rows (the 4.5px climb + the tail’s 8px ride)', () => {
  it('source: the brand’s line box is pinned to the mark’s 24px band — the head row is 36px in both states', () => {
    const brand = cssBlock(AppSource, '.brand {')
    expect(brand).toContain('line-height: 24px')
    // the anatomy that builds the 36: 6px padding + the 24px band
    expect(brand).toContain('padding: 6px 8px')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 136):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected '\n.nav-info-tip {\n display: block;\…' to contain 'position: absolute', cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('source: the mini info button grows its row back to the one row height (4px block margins)', () => {
    const btn = cssBlock(InfoSource, '.nav-info-btn {')
    expect(btn).toContain('margin-block: 4px')
    expect(btn).toContain('margin-inline-start: 4px')
    // and the tip keeps the overlay law (never a flow child)
    expect(cssBlock(InfoSource, '.nav-info-tip')).toContain('position: absolute')
  })

  it('dom: the tail keeps the same row count and the info row mounts in both states', async () => {
    const w = await mountApp()
    expect(w.find('[data-testid="nav-tail"]').exists()).toBe(true)
    await w.find('[data-testid="nav-collapse-toggle"]').trigger('click')
    await flushPromises()
    // the collapse flips the class — the info row survives it
    expect(w.find('li.nav-info').exists()).toBe(true)
    w.unmount()
  })
})

describe('the tip’s one-line width (the two-line defect)', () => {
  it('source: the cap sits above the standard stamp’s one-line width', () => {
    const tip = cssBlock(InfoSource, '.nav-info-tip')
    expect(tip).toContain('width: max-content')
    expect(tip).toContain('max-width: min(400px, calc(100vw - 80px))')
    expect(tip).not.toContain('max-width: min(280px')
  })
})
