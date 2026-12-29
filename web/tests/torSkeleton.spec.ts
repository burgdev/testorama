/**
 * THE PLACEHOLDER (openspec fix-loading-states, U2 and U3).
 *
 * U2 (R3): `TorSkeleton` draws the shape of what comes, how many rows
 * stand is the host's constant (eight by default, whatever total the
 * host already holds), the table shape takes the rows form below 1024
 * by CSS alone, and the blocks are hidden beside the word "Loading…" in
 * a busy region that is not live.
 *
 * U3 (R4): `.tor-shimmer` carries the one fill, no wearer sets a fill of
 * its own (a scoped fill would beat the class) and base.css stills the
 * loop under reduced motion.
 */
import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync, readdirSync } from 'node:fs'
import { join, relative } from 'node:path'
import TorSkeleton from '../src/components/ui/TorSkeleton.vue'
import type { TorSkeletonShape } from '../src/components/ui/torSkeleton.types'

const apiMock = vi.fn()
vi.mock('@/api/client', async () => {
  const { apiBlob, buildUrl } = await vi.importActual<typeof import('@/api/client')>('@/api/client')
  return {
    buildUrl,
    api: (...a: unknown[]) => apiMock(...a),
    apiBlob,
    storedKey: () => '',
    storeKey: () => {},
    downloadUrl: vi.fn(),
    ApiError: class extends Error {},
  }
})
const { default: CasesView } = await import('@/views/CasesView.vue')
const { createRouter, createMemoryHistory } = await import('vue-router')

const SRC = join(import.meta.dirname, '..', 'src')
const read = (...path: string[]) => readFileSync(join(SRC, ...path), 'utf8')

const SHAPES: TorSkeletonShape[] = ['table', 'rows', 'detail', 'lines', 'board', 'cards']

/** the body of the first block that opens with `head`, braces matched */
function blockAt(css: string, head: string): string {
  const at = css.indexOf(head)
  expect(at, `the block "${head}"`).toBeGreaterThanOrEqual(0)
  const open = css.indexOf('{', at)
  let depth = 0
  for (let i = open; i < css.length; i++) {
    if (css[i] === '{') depth++
    if (css[i] === '}' && --depth === 0) return css.slice(open + 1, i)
  }
  throw new Error(`unclosed block: ${head}`)
}

/** every innermost rule: its selectors and its declarations */
const rules = (css: string) =>
  [...css.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({
    selectors: m[1].split(',').map((s) => s.trim()),
    body: m[2],
  }))

describe('TorSkeleton: the shape of what comes (U2)', () => {
  it('table: six columns under a head row, eight rows', () => {
    const w = mount(TorSkeleton)
    expect(w.attributes('data-shape')).toBe('table')
    const body = w.findAll('.skel-table .skel-row:not(.head)')
    expect(body).toHaveLength(8)
    expect(body[0].findAll('.skel-block')).toHaveLength(6)
    expect(w.findAll('.skel-table .skel-row.head')).toHaveLength(1)
  })

  it('rows: a mark and two lines a row, no head', () => {
    const w = mount(TorSkeleton, { props: { shape: 'rows' } })
    const body = w.findAll('.skel-rows .skel-row')
    expect(body).toHaveLength(8)
    expect(body[0].findAll('.skel-block')).toHaveLength(3)
    expect(w.find('.head').exists()).toBe(false)
  })

  it('detail: a title, a line of facts, three sections of lines', () => {
    const w = mount(TorSkeleton, { props: { shape: 'detail' } })
    expect(w.findAll('.skel-detail > .skel-block')).toHaveLength(2)
    expect(w.findAll('.skel-detail > .skel-section')).toHaveLength(3)
    expect(w.findAll('.skel-section')[0].findAll('.skel-block').length).toBeGreaterThan(1)
  })

  it('lines: text lines, as many as the host says', () => {
    expect(mount(TorSkeleton, { props: { shape: 'lines' } }).findAll('.skel-lines > .skel-block')).toHaveLength(8)
    expect(mount(TorSkeleton, { props: { shape: 'lines', rows: 6 } }).findAll('.skel-lines > .skel-block')).toHaveLength(6)
  })

  it('board: a title and four cards', () => {
    const w = mount(TorSkeleton, { props: { shape: 'board' } })
    expect(w.findAll('.skel-board > .skel-title')).toHaveLength(1)
    expect(w.findAll('.skel-board .skel-card')).toHaveLength(4)
  })

  it('board, its head drawn elsewhere: the four cards without a title', () => {
    const w = mount(TorSkeleton, { props: { shape: 'board', titled: false } })
    expect(w.findAll('.skel-title')).toHaveLength(0)
    expect(w.findAll('.skel-board .skel-card')).toHaveLength(4)
    expect(w.attributes('aria-busy')).toBe('true')
  })

  it('cards: a frame a card with three bars, eight cards, as many as the host says', () => {
    const w = mount(TorSkeleton, { props: { shape: 'cards' } })
    const cards = w.findAll('.skel-cards > .skel-row')
    expect(cards).toHaveLength(8)
    expect(cards[0].findAll('.skel-block.skel-bar')).toHaveLength(3)
    expect(mount(TorSkeleton, { props: { shape: 'cards', rows: 4 } }).findAll('.skel-cards > .skel-row')).toHaveLength(4)
  })

  it.each(SHAPES)('%s: the blocks are hidden, the word is there, the region is busy and not live', (shape) => {
    const w = mount(TorSkeleton, { props: { shape } })
    expect(w.attributes('aria-busy')).toBe('true')
    expect(w.find('.skel').attributes('aria-hidden')).toBe('true')
    const word = w.find('.tor-sr')
    expect(word.text()).toBe('Loading…')
    expect(word.element.closest('[aria-hidden="true"]'), 'the word is not inside the hidden block').toBeNull()
    expect(w.html()).not.toMatch(/aria-live|role="status"/)
    // every drawn block waits on the one carrier class
    const blocks = w.findAll('.skel-block, .skel-card')
    expect(blocks.length).toBeGreaterThan(0)
    for (const b of blocks) expect(b.classes()).toContain('tor-shimmer')
  })

  it('below 1024 the table draws the rows form, by CSS alone', () => {
    const narrow = blockAt(read('components', 'ui', 'TorSkeleton.vue'), '@media (max-width: 1023px)')
    const of = (selector: string) =>
      rules(narrow)
        .filter((r) => r.selectors.includes(selector))
        .map((r) => r.body)
        .join(';')
    expect(of('.skel-table .skel-row')).toContain('grid-template-columns: 14px minmax(0, 1fr)')
    expect(of('.skel-table .skel-row.head')).toContain('display: none')
    expect(of('.skel-table .skel-row > :nth-child(n + 4)')).toContain('display: none')
  })

  it('Test cases, its list held, a project of 37: eight rows stand', async () => {
    apiMock.mockReset()
    apiMock.mockImplementation(async (path: string) => {
      const p = String(path)
      if (p.endsWith('/testcases/counters')) {
        return { data: { total: 37, failed: 3, broken: 0, passed: 34, skipped: 0, unknown: 0, flaky: 0 } }
      }
      if (p.endsWith('/testcases')) return new Promise(() => {})
      return { data: [] }
    })
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/spaces/general/projects/:project/cases', name: 'cases', component: CasesView }],
    })
    await router.push('/spaces/general/projects/demo/cases')
    await router.isReady()
    const w = mount(CasesView, { attachTo: document.body, global: { plugins: [pinia, router] } })
    await flushPromises()
    // the host holds the total …
    expect(w.text()).toContain('37')
    // … and its placeholder does not read it
    expect(w.findAll('.skel-rows .skel-row')).toHaveLength(8)
    w.unmount()
  })

  it('the spec walks the union itself: a shape added to the type reds here until it is listed, and then draws a block above', () => {
    expect(read('components', 'ui', 'torSkeleton.types.ts')).toMatch(/TorSkeletonShape = 'table' \| 'rows' \| 'detail' \| 'lines' \| 'board' \| 'cards'\s*$/m)
    expect([...SHAPES].sort()).toEqual(['board', 'cards', 'detail', 'lines', 'rows', 'table'])
  })
})

/** every .vue and .css file under src */
function sources(dir: string = SRC): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    const path = join(dir, e.name)
    return e.isDirectory() ? sources(path) : /\.(vue|css)$/.test(e.name) ? [path] : []
  })
}

const FILLS = /(^|;)\s*background(-color)?\s*:/

describe('.tor-shimmer: one class owns the placeholder (U3)', () => {
  const base = read('styles', 'base.css')

  it('carries the fill, and the loop', () => {
    const own = rules(base).filter((r) => r.selectors.length === 1 && r.selectors[0].endsWith('.tor-shimmer'))
    expect(own).toHaveLength(1)
    expect(own[0].body).toMatch(/background:\s*var\(--color-border-default\);/)
    expect(own[0].body).toMatch(/animation:\s*tor-shimmer /)
  })

  it('is stilled under reduced motion', () => {
    const still = rules(blockAt(base, '@media (prefers-reduced-motion: reduce)')).filter((r) => r.selectors.includes('.tor-shimmer'))
    expect(still.map((r) => r.body).join(';')).toMatch(/animation:\s*none/)
  })

  it('no wearer sets a fill of its own', () => {
    const wearers: string[] = []
    const fills: string[] = []
    for (const file of sources()) {
      const name = relative(SRC, file)
      if (name === join('styles', 'base.css')) continue
      const text = readFileSync(file, 'utf8')
      const style = file.endsWith('.css') ? text : [...text.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]).join('\n')
      // the classes worn beside the carrier, on any element of this file
      const beside = new Set<string>(['tor-shimmer'])
      for (const m of text.matchAll(/(?<![:\w-])class="([^"]*(?<![\w-])tor-shimmer(?![\w-])[^"]*)"/g)) {
        wearers.push(name)
        for (const c of m[1].split(/\s+/)) if (c) beside.add(c)
      }
      for (const rule of rules(style)) {
        if (!FILLS.test(rule.body)) continue
        for (const selector of rule.selectors) {
          // the element the rule paints: the selector's last compound
          const subject = selector.replace(/:deep\(([^)]*)\)/g, '$1').split(/[\s>+~]+/).pop() ?? ''
          if ([...beside].some((c) => new RegExp(`\\.${c}(?![\\w-])`).test(subject))) fills.push(`${name}: ${selector}`)
        }
      }
    }
    expect(wearers.length, 'the scan found the wearers').toBeGreaterThanOrEqual(10)
    expect(fills).toEqual([])
  })

  it('no wearer keeps a private copy of the loop', () => {
    const copies: string[] = []
    for (const file of sources()) {
      const name = relative(SRC, file)
      // base.css holds the carrier; BoardBareHeader's live dot borrows the
      // loop by name, not the class, and keeps its colour (design R4)
      if (name === join('styles', 'base.css') || name.endsWith('BoardBareHeader.vue')) continue
      const text = readFileSync(file, 'utf8')
      const style = file.endsWith('.css') ? text : [...text.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]).join('\n')
      for (const rule of rules(style)) {
        if (/animation[^;]*(?<![\w-])tor-shimmer(?![\w-])/.test(rule.body)) copies.push(`${name}: ${rule.selectors.join(', ')}`)
      }
    }
    expect(copies).toEqual([])
  })

  it('every block of the report’s three placeholders wears the class', () => {
    const report: Array<[string[], RegExp]> = [
      [['views', 'TestRunReportView.vue'], /^rp-skblock$/],
      [['components', 'report', 'ResultsTreeSidebar.vue'], /^tree-skel-block$/],
      [['components', 'report', 'ResultDetailSkeleton.vue'], /^doc-skel-(h|chip|line)$/],
    ]
    for (const [path, block] of report) {
      const blocks = [...read(...path).matchAll(/(?<![:\w-])class="([^"]*)"/g)]
        .map((m) => m[1].split(/\s+/))
        .filter((classes) => classes.some((c) => block.test(c)))
      expect(blocks.length, `${path.at(-1)}: blocks found`).toBeGreaterThan(2)
      expect(blocks.filter((classes) => !classes.includes('tor-shimmer')), path.at(-1)).toEqual([])
    }
  })
})
