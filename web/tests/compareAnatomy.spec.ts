/**
 * The compare family on the page anatomy (add-ui-page-anatomy task 4.D;
 * design 2's two-row TorPaneHeader, design 5's copy rulings, L36's
 * status word): the three Workspace members and the pair header's one
 * named swap, each pinned where it can be read.
 *
 *   CompareModeView     the compare modes (history, matrix, defect): the
 *                       head in the view, "‹ Run report" / "‹ Defects"
 *                       leading, the h1 "Compare" on the title row (never
 *                       "Compare · history": the mode is a tab), the
 *                       controls in the actions slot, the matrix lead's
 *                       heading on the licensed eyebrow
 *   TestRunCompareView  the run-pair page: the h1 "Compare", the BASE and
 *                       CURRENT switches, Swap and the presentation switch
 *                       in actions, no hand title rule
 *   CompareResultsView  the front door's page body: the h1 "Compare", the
 *                       back link leading ("‹ Run report", else "‹ Test
 *                       runs"), the mode as ONE pressed tab, "Results",
 *                       the status chips lowercase
 *   PairHeader          the kept file's one swap: the chips lowercase
 *
 * RED FIRST on the tree before the lane (the source pins read the hand
 * head; the mounts read "Compare results", the "Back" pill and the
 * capitalized chips), GREEN after.
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { parse as parseSfc } from 'vue/compiler-sfc'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})
vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultDetail } from '@/api/types'
const apiMock = vi.mocked((await import('@/api/client')).api)

const SRC = join(import.meta.dirname, '..', 'src')
const src = (p: string): string => readFileSync(join(SRC, p), 'utf8')
const styleBlock = (p: string): string => {
  const t = src(p)
  return t.slice(t.indexOf('<style'), t.indexOf('</style>'))
}
/** the template block alone (the doc comments may quote the retired copy) */
const templateOf = (p: string): string => {
  const t = src(p)
  const from = t.indexOf('\n<template>\n')
  return t.slice(from, t.lastIndexOf('</template>'))
}
/** the actions slot's template text: from its opening to the header's close */
const actionsOf = (p: string): string => {
  const t = src(p)
  const from = t.indexOf('<template #actions>')
  expect(from, `${p}: no actions slot`).toBeGreaterThan(-1)
  return t.slice(from, t.indexOf('</TorPaneHeader>', from))
}

// ── the compare modes: the head in the view ────────────────────────────────────

describe('the compare modes\' head (CompareModeView): the two-row TorPaneHeader, design 2', () => {
  const V = 'views/CompareModeView.vue'

  it('the h1 is TorPaneHeader\'s title row at level 1, "Compare": never "Compare · history" (the mode is a tab)', () => {
    const v = src(V)
    const open = v.indexOf('<TorPaneHeader')
    expect(open).toBeGreaterThan(-1)
    const tag = v.slice(open, v.indexOf('>', open))
    expect(tag).toContain(':level="1"')
    expect(tag).toContain('title="Compare"')
    // design 5's compare-title ruling: the mode's noun leaves the title
    expect(templateOf(V)).not.toContain('Compare · ')
    expect(v).not.toContain('MODE_NOUN')
    expect(templateOf(V)).not.toMatch(/<h1\b/)
  })

  it('the back link is the primitive\'s, reading the parent page\'s name: "‹ Run report", "‹ Defects" in the defect mode', () => {
    const v = src(V)
    expect(v).toContain(`mode.value === 'defect' ? 'Defects' : 'Run report'`)
    expect(v).not.toContain('Back to the defect')
    expect(v).not.toContain('Back to the run report')
    // the primitive renders the link: no hand back link remains
    expect(v).not.toContain('cmp-back')
  })

  it('the controls ride the actions slot, in the master\'s order: zen, the ModeSwitch (the mode as tabs), the base trigger, Swap, the presentation switch', () => {
    const a = actionsOf(V)
    const order = ['data-testid="compare-zen"', '<ModeSwitch', '<BaseTrigger', 'data-testid="cmp-swap"', 'data-testid="cmp-viewmode"'].map((t) => a.indexOf(t))
    for (const i of order) expect(i).toBeGreaterThan(-1)
    expect(order).toEqual([...order].sort((a, b) => a - b))
    // the one live dot is the primitive's; the shell paints no head of its own
    const shell = src('components/report/compare/CompareShell.vue')
    expect(shell).not.toMatch(/<TorPaneHeader\b/)
    expect(shell).not.toMatch(/<h1\b/)
  })

  it('history\'s "Compare whole runs" is a verb of the nav slot (the primitive\'s verb rule)', () => {
    const v = src(V)
    expect(v).toContain('class="cmv-wholetestruns tor-pane-header-verb tor-hit"')
    // no rule of the host's own on it
    expect(styleBlock(V)).not.toContain('.cmv-wholetestruns')
  })

  it('the history and matrix filter chips read Allure\'s word WITH its count: L36\'s count-capsule arm (the tree status filter\'s "Failed 2 · Broken 1 · Passed 12 · Skipped 1"); the lowercase palette word is the result chip\'s, never a filter\'s', () => {
    const v = src(V)
    // the two builders label the status chips through one sentence-case step
    expect(v).toContain('const chipLabel = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)')
    expect(v.match(/label: chipLabel\(s\)/g)).toHaveLength(2)
    expect(v).not.toContain('label: s,')
  })

  it('the shell is the PAGE\'s child under the head, never inside it (the body fills the rest of the frame: a shell nested in the head overflows the 390 viewport)', () => {
    // the template's AST, not a tag count (a count balances when a stray
    // close lands elsewhere): the CompareShell mount\'s parent is the root
    const { descriptor } = parseSfc(src(V), { filename: V })
    type N = { tag?: string; props?: { name: string; value?: { content?: string } }[]; children?: N[]; type: number }
    const root = descriptor.template!.ast as unknown as N
    let shell: N | undefined
    let page: N | undefined
    const walk = (n: N) => {
      if (n.type === 1 && n.tag === 'CompareShell') shell = n
      if (n.type === 1 && n.tag === 'div' && n.props?.some((p) => p.name === 'class' && p.value?.content === 'cmv-page')) page = n
      for (const c of n.children ?? []) walk(c)
    }
    walk(root)
    expect(shell, 'the CompareShell mount').toBeDefined()
    expect(page, 'the page root (.cmv-page)').toBeDefined()
    expect(page!.children!.filter((c) => c.type === 1).map((c) => `${c.tag}:${c.props?.find((p) => p.name === 'class')?.value?.content ?? ''}`)).toEqual([
      'div:cmv-head',
      'CompareShell:',
      'MuteDefectCases:', // the mute dialog, the page's child as it was the shell's
    ])
    // the head holds the header and the filter row alone
    const head = page!.children!.find((c) => c.tag === 'div')!
    expect(head.children!.filter((c) => c.type === 1).map((c) => c.tag)).toEqual(['TorPaneHeader', 'div'])
  })

  it('the matrix lead\'s heading wears the licensed eyebrow: the box is the card\'s, the type the eyebrow\'s (L32)', () => {
    const v = src(V)
    expect(v).toContain('<h3 class="cmv-pdelta-title tor-eyebrow">')
    const style = styleBlock(V)
    const i = style.indexOf('.cmv-pdelta-title {')
    const rule = style.slice(i, style.indexOf('}', i))
    expect(rule).toContain('padding')
    expect(rule).toContain('border-bottom')
    for (const hand of ['font-size', 'font-weight', 'text-transform', 'letter-spacing', 'color:']) {
      expect(rule, `the eyebrow owns the type: no ${hand}`).not.toContain(hand)
    }
  })
})

// ── the run-pair page ──────────────────────────────────────────────────────────

describe('the run-pair page\'s head (TestRunCompareView): the title row onto the header', () => {
  const V = 'views/TestRunCompareView.vue'

  it('the h1 is TorPaneHeader\'s, "Compare"; no hand title rule remains (L27)', () => {
    const v = src(V)
    const open = v.indexOf('<TorPaneHeader')
    expect(open).toBeGreaterThan(-1)
    const tag = v.slice(open, v.indexOf('>', open))
    expect(tag).toContain(':level="1"')
    expect(tag).toContain('title="Compare"')
    expect(templateOf(V)).not.toMatch(/<h1\b/)
    expect(styleBlock(V)).not.toContain('.cv-title')
  })

  it('the BASE and CURRENT switches, Swap and the Diff | Side by side switch ride the actions slot', () => {
    const a = actionsOf(V)
    for (const t of ['role="base"', 'role="current"', 'data-testid="compare-swap"', 'data-testid="compare-mode"', 'data-testid="compare-zen"']) {
      expect(a, t).toContain(t)
    }
    // the sides' order: Base, Swap, Current, then the presentation switch
    const order = ['role="base"', 'data-testid="compare-swap"', 'role="current"', 'data-testid="compare-mode"'].map((t) => a.indexOf(t))
    expect(order).toEqual([...order].sort((x, y) => x - y))
  })

  it('the zen control carries its RULE: the ghost anatomy at the 26px icon box, the twin of the mode pages\' .cmv-zen and of this page\'s .cv-swap (the class had none: a browser-default button beside the styled Swap)', () => {
    const style = styleBlock(V)
    const i = style.indexOf('.cv-zen {')
    expect(i, 'the .cv-zen rule').toBeGreaterThan(-1)
    const rule = style.slice(i, style.indexOf('}', i))
    for (const decl of ['width: 26px', 'height: 26px', 'border: 1px solid var(--color-border-default)', 'background: var(--color-control-bg)', 'color: var(--color-text-secondary)']) {
      expect(rule, decl).toContain(decl)
    }
    // the pressed state (zen on) and hover step to the accent tint, as the twin
    expect(style).toMatch(/\.cv-zen:hover,\s*\.cv-zen\.on\s*\{/)
  })
})

// ── the front door's page body ─────────────────────────────────────────────────

const doc = (over: Partial<ResultDetail>): ResultDetail => ({
  id: 'rx',
  name: 'test_x',
  fullName: 'test_demo#test_x',
  status: 'passed',
  start: 1793600000000,
  stop: 1793600000500,
  duration: 500,
  labels: [],
  groupedLabels: {},
  parameters: [],
  links: [],
  steps: [],
  setup: [],
  teardown: [],
  error: {},
  history: [],
  retries: [],
  breadcrumbs: [],
  attachments: [],
  testCase: { id: 'case-9', name: 'test_x' },
  ...over,
})
const leftDoc = doc({ id: 'rA', status: 'passed' })
const rightDoc = doc({ id: 'rB', name: 'test_y', status: 'failed', testCase: { id: 'case-10', name: 'test_y' } })

const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')
const CompareResultsView = (await import('@/views/CompareResultsView.vue')).default
const PairHeader = (await import('@/components/report/compare/PairHeader.vue')).default

describe('the front door\'s page body (CompareResultsView): the h1 "Compare", the back link, the Results tab, the chips lowercase', () => {
  async function mountAt(path: string) {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(path)
    const { createPinia } = await import('pinia')
    const w = mount(CompareResultsView, { global: { plugins: [createPinia(), router] } })
    await flushPromises()
    await flushPromises()
    return { w, router }
  }
  beforeEach(() => {
    apiMock.mockReset()
    apiMock.mockImplementation(async (url: string | URL) => {
      const u = typeof url === 'string' ? url : url.toString()
      if (u.includes('/testruns/l1/results/rA/')) return leftDoc
      if (u.includes('/testruns/l1/results/rB/')) return rightDoc
      return { data: [] }
    })
  })
  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('the side cards\' status row WRAPS (the List anatomy\'s narrow rule: a second line, never a sideways overflow; a no-wrap row shrank the time to one word per line across the column divider at 390)', () => {
    const style = styleBlock('views/CompareResultsView.vue')
    const i = style.indexOf('.cmp-status-row {')
    expect(i, 'the .cmp-status-row rule').toBeGreaterThan(-1)
    expect(style.slice(i, style.indexOf('}', i))).toContain('flex-wrap: wrap')
  })

  it('the h1 reads "Compare" on TorPaneHeader\'s title row; the mode is ONE pressed tab, "Results"; the back link "‹ Run report" leads', async () => {
    const { w } = await mountAt('/spaces/general/projects/demo/compare?left=rA&right=rB&run=l1')
    expect(w.find('[data-testid="compare-results"]').exists()).toBe(true)
    const h1 = w.find('h1.tor-pane-header-title')
    expect(h1.exists()).toBe(true)
    expect(h1.text()).toBe('Compare')
    expect(w.findAll('h1')).toHaveLength(1)
    const tabs = w.findAll('[data-testid="cmp-mode-switch"] button')
    expect(tabs).toHaveLength(1)
    expect(tabs[0]!.text()).toBe('Results')
    expect(tabs[0]!.attributes('aria-pressed')).toBe('true')
    expect(tabs[0]!.attributes('data-testid')).toBe('cmp-mode-results')
    const back = w.find('a.tor-pane-header-verb')
    expect(back.text()).toBe('‹Run report')
    expect(back.attributes('aria-label')).toBe('Back to Run report')
    // the back link leads: the top row's first element
    const top = w.find('.tor-pane-header-top')
    expect(top.element.firstElementChild).toBe(back.element)
    w.unmount()
  })

  it('the guidance state (no run context) backs to the runs list: "‹ Test runs"', async () => {
    const { w } = await mountAt('/spaces/general/projects/demo/compare')
    const back = w.find('a.tor-pane-header-verb')
    expect(back.text()).toBe('‹Test runs')
    expect(back.attributes('aria-label')).toBe('Back to Test runs')
    w.unmount()
  })

  it('the status chips read the lowercase palette word (L36): the capitalizing retired', async () => {
    const { w } = await mountAt('/spaces/general/projects/demo/compare?left=rA&right=rB&run=l1')
    const words = w.findAll('.cmp-status-row .preact-island').map((i) => i.text())
    expect(words).toEqual(['passed', 'failed'])
    expect(src('views/CompareResultsView.vue')).not.toContain('capStatus')
    w.unmount()
  })
})

// ── the pair header: the kept file's one swap ──────────────────────────────────

describe('PairHeader: the status chips lowercase (the kept file\'s one swap, L36)', () => {
  it('renders the status word as the palette gives it, on both sides', async () => {
    const w = mount(PairHeader, {
      props: {
        pair: { caseId: 'c', stableKey: 'sk', base: { rid: 'rA', status: 'failed', duration: 10 }, current: { rid: 'rB', status: 'passed', duration: 12 }, transition: 'fixed', changed: true },
        names: new Map(),
      },
    })
    await flushPromises()
    expect(w.findAll('.ph-status .preact-island, .ph-status.preact-island').map((i) => i.text())).toEqual(['failed', 'passed'])
    expect(w.text()).not.toContain('Failed')
    expect(src('components/report/compare/PairHeader.vue')).not.toContain('capStatus')
    w.unmount()
  })
})

// ── fix-l21-muted-words-on-class-fills: the muted-on-fill law (design-system's
// L21) at a site its landed scanner cannot see (the row's fill arrives through a
// :class binding, beyond its template arm). THE SOURCE LAW, the contrast gate's
// `ruleDecl` reading of the file's own style: the step-up names the secondary
// token, the plain rule keeps the muted one ───────────────────────────────────

/** the file's style text: every <style> block, comments blanked (a token
 *  quoted in a comment is never read as a declaration) */
function styleText(rel: string): string {
  return [...readFileSync(join(import.meta.dirname, '..', rel), 'utf8').matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
    .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
    .join('\n')
}

/** the LAST `color` of the rule `selector { … }`: the selector stands alone
 *  or on its own line of a comma group (the first and the last line too); a
 *  later rule of the same selector wins, as in the cascade; null when no rule
 *  of that selector declares the property */
function ruleColor(style: string, selector: string): string | null {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const ruleRe = new RegExp(`(^|[{};\\n])[ \\t]*${esc(selector)}\\s*(,[^{]*)?\\{([^}]*)\\}`, 'g')
  let value: string | null = null
  for (const rule of style.matchAll(ruleRe)) {
    for (const d of rule[3]!.matchAll(/(?:^|[;\n])\s*color\s*:\s*([^;\n]+)/g)) value = d[1]!.trim()
  }
  return value
}

// ── fix-l21-muted-words-on-class-fills: the compare modes' quiet words ──────
// The muted-on-fill law (L21) at sites its landed scanner cannot see: the
// target row's and the chosen row's fills arrive through :class bindings. The
// base mark (number 8 of the design) never renders on a target row (the target
// is never the base): its step-up is the scanner's shape, pinned here by source.
describe('the compare modes step their quiet words on the filled rows (fix-l21-muted-words-on-class-fills, the muted-on-fill law L21)', () => {
  const FILE = 'src/views/CompareModeView.vue'
  const HISTORY_ROW = ['.cmv-basemark', '.cmv-hist-current', '.cmv-hist-meta', '.cmv-dimchip']
  it('the history rail\'s four words and the base menu\'s meta: the step-up selectors each name --color-text-secondary, the hover parts beside the at-rest parts', () => {
    const css = styleText(FILE)
    for (const word of HISTORY_ROW) {
      expect(ruleColor(css, `.cmv-hist-row.target ${word}`), `the target row: ${word}`).toBe('var(--color-text-secondary)')
      expect(ruleColor(css, `.cmv-hist-row:hover ${word}`), `the hovered row: ${word}`).toBe('var(--color-text-secondary)')
    }
    expect(ruleColor(css, '.cmv-baseopt.on .cmv-baseopt-meta'), 'the base menu\'s chosen row').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.cmv-baseopt:hover .cmv-baseopt-meta'), 'the base menu\'s hovered row').toBe('var(--color-text-secondary)')
  })
  it('the five plain rules keep --color-text-muted (licensed on the surface)', () => {
    const css = styleText(FILE)
    for (const word of [...HISTORY_ROW, '.cmv-baseopt-meta']) {
      expect(ruleColor(css, word), `the plain rule ${word}`).toBe('var(--color-text-muted)')
    }
  })
  it('each step-up is ONE rule, every selector leading its own line, the hover parts before the at-rest parts (the scanner change reads the at-rest parts alone)', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')
    expect(raw).toMatch(/^\.cmv-baseopt:hover \.cmv-baseopt-meta,\n\.cmv-baseopt\.on \.cmv-baseopt-meta \{/m)
    // the rule's every line: a `:hover` part (a pseudo-class) or a `.target`
    // part (a class compound), each selector on its own line
    const group = raw.match(/^((?:\.cmv-hist-row(?::hover|\.target) \.cmv-[a-z-]+,\n)+\.cmv-hist-row\.target \.cmv-dimchip \{)/m)
    expect(group, 'the history row\'s grouped rule').not.toBeNull()
    const lines = group![1]!.split('\n').map((l) => l.replace(/[,{]$/, '').trim())
    expect(lines).toEqual([
      '.cmv-hist-row:hover .cmv-basemark',
      '.cmv-hist-row:hover .cmv-hist-current',
      '.cmv-hist-row:hover .cmv-hist-meta',
      '.cmv-hist-row:hover .cmv-dimchip',
      '.cmv-hist-row.target .cmv-basemark',
      '.cmv-hist-row.target .cmv-hist-current',
      '.cmv-hist-row.target .cmv-hist-meta',
      '.cmv-hist-row.target .cmv-dimchip',
    ])
  })

  it('P22 (fix-product-follow-ups-batch-3, item 7): CompareModeView history row keeps Set as base single-line in 78px lead, hides empty .cmv-hist-dims, clips .cmv-hist-main, and wraps compact meta flush under main', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8')
    const tmpl = raw.slice(raw.indexOf('<template>'), raw.lastIndexOf('</template>')).replace(/<!--[\s\S]*?-->/g, '')
    const css = styleText(FILE)

    expect(tmpl, '.cmv-hist-dims renders conditionally when historyDims(h).length > 0').toMatch(
      /<span[^>]*v-if="historyDims\(h\)\.length"[^>]*class="cmv-hist-dims"/,
    )
    expect(css, '.cmv-setbase wears white-space: nowrap').toMatch(/\.cmv-setbase\s*\{[^}]*white-space:\s*nowrap/)
    expect(css, '.cmv-hist-lead widens to 78px').toMatch(/\.cmv-hist-lead\s*\{[^}]*width:\s*78px/)
    expect(css, '.cmv-hist-main clips overflow').toMatch(/\.cmv-hist-main\s*\{[^}]*overflow:\s*hidden/)

    // Compact @media (max-width: 640px) block
    const m = /@media\s*\(max-width:\s*640px\)\s*\{([\s\S]*)\n\}/.exec(css)
    expect(m, 'CompareModeView declares @media (max-width: 640px)').not.toBeNull()
    const compactCss = m![1]!
    expect(compactCss, '.cmv-hist-row wraps with 2px row-gap').toMatch(/\.cmv-hist-row\s*\{[^}]*flex-wrap:\s*wrap/)
    expect(compactCss, '.cmv-hist-row sets row-gap: 2px').toMatch(/\.cmv-hist-row\s*\{[^}]*row-gap:\s*2px/)
    expect(compactCss, '.cmv-hist-main takes flex: 1 1 0').toMatch(/\.cmv-hist-main\s*\{[^}]*flex:\s*1 1 0/)
    expect(compactCss, '.cmv-hist-meta and .cmv-hist-dims wrap to 100% width with 118px left indent').toMatch(
      /\.cmv-hist-meta[\s\S]*?\.cmv-hist-dims\s*\{[^}]*flex-basis:\s*100%[^}]*padding-left:\s*calc\(78px \+ 16px \+ 24px\)/,
    )
    expect(compactCss, '.cmv-hist-dims wraps its chips at compact').toMatch(/\.cmv-hist-dims\s*\{[^}]*flex-wrap:\s*wrap/)
  })
})
