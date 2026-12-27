/**
 * The windowed report tree (openspec improve-web-performance, rulings R1,
 * R2 and R5). The counts that need a layout are cells of the journey gate
 * (web-performance.e2e.ts); here stand the ones that need none: a browser's
 * world is staged by giving the viewport a height and every element a box,
 * and nothing in it scrolls, so the tree is windowed from its top.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  api: (...a: unknown[]) => apiMock(...a),
}))

const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default
import type { TreeNode, TreeResult } from '@/api/types'

const group = (name: string, path = name): TreeNode => ({
  type: 'group', key: name, name, path,
  counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const leaf = (id: string, path: string): TreeNode => ({
  type: 'result', key: id, name: id, path,
  counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
  expandable: false,
  result: {
    id, caseId: `case-${id}`, stableKey: id, status: 'passed', duration: 5,
    startMs: Number(id.replace(/\D/g, '')), stopMs: Number(id.replace(/\D/g, '')) + 5,
    retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 1, name: id,
  },
})

/** the tree API over a map of node path to its level's children */
function stubLevels(levels: Record<string, TreeNode[]>, total: Record<string, number> = {}) {
  apiMock.mockImplementation((url: string | URL, opts?: { params?: Record<string, string | undefined> }) => {
    const u = String(url)
    if (u.includes('/results/groupings')) return Promise.resolve({ data: [{ key: 'suite', label: 'Suites' }] })
    if (u.includes('/results/tree')) {
      const node = String(opts?.params?.node ?? '')
      const children = (levels[node] ?? []).map((n) => ({ ...n }))
      const data: TreeResult = {
        groupBy: 'suite', levels: ['suite'], node, nodeName: node, children,
        truncated: false, totalChildren: total[node] ?? children.length, results: 1,
      }
      return Promise.resolve({ data })
    }
    return Promise.resolve({ data: {} })
  })
}

const settle = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

let wrapper: VueWrapper | null = null
async function mountTree(mode: 'none' | 'level-1' | 'first-failure' = 'level-1') {
  wrapper = mount(ResultsTreeSidebar, {
    props: { project: 'demo', testrunId: 'run', initialExpansion: mode },
    attachTo: document.body,
  })
  await settle()
  return wrapper
}

const rows = () => [...document.querySelectorAll<HTMLElement>('.tree-rows .trow')]
const row = (name: string) => document.querySelector<HTMLElement>(`[data-testid="tree-node-${name}"]`)!
const padHeight = () =>
  [...document.querySelectorAll<HTMLElement>('.tree-rows .tree-pad')].reduce((sum, p) => sum + parseFloat(p.style.height || '0'), 0)

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  sessionStorage.clear()
  // the browser's world: a viewport with a height, a box for every element
  vi.spyOn(document.documentElement, 'clientHeight', 'get').mockReturnValue(900)
  vi.spyOn(Element.prototype, 'getClientRects').mockReturnValue([{}] as unknown as DOMRectList)
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

const leaves = (n: number, path: string) => Array.from({ length: n }, (_, i) => leaf(`t${String(i + 1).padStart(3, '0')}`, path))

describe('the report tree mounts a window of rows (R1)', () => {
  it('a level of 200 leaves mounts fewer than 100 rows, the spacers standing for the rest', async () => {
    stubLevels({ '': [group('Web')], Web: leaves(200, 'Web') }, { Web: 220 })
    await mountTree()
    expect(rows().length).toBeGreaterThan(10)
    expect(rows().length).toBeLessThan(100)
    // 201 rows and the load-more row, 36 px each: mounted and stood for
    const more = document.querySelectorAll('.tree-rows .load-more-row').length
    expect(padHeight() + (rows().length + more) * 36).toBe(202 * 36)
  })

  it('the levels are one flat list: no nested group, rows direct children of the tree', async () => {
    stubLevels({ '': [group('Web')], Web: leaves(3, 'Web') })
    await mountTree()
    const tree = document.querySelector('.tree-rows')!
    expect(tree.querySelector('[role="group"]')).toBeNull()
    expect(rows().map((r) => r.parentElement === tree)).toEqual([true, true, true, true])
  })

  it('P4: level, position and set size are read against the loaded level, never the mounted rows', async () => {
    stubLevels({ '': [group('Web'), group('Api')], Web: leaves(200, 'Web') })
    await mountTree('none')
    row('Web').click()
    await settle()
    expect(rows().length).toBeLessThan(100)
    const at = (name: string) =>
      ['aria-level', 'aria-posinset', 'aria-setsize'].map((a) => row(name).getAttribute(a))
    expect(at('Web')).toEqual(['1', '1', '2'])
    expect(at('t010')).toEqual(['2', '10', '200'])
  })

  it('P7: a leaf is numbered among its level\'s leaves; a group is not a leaf', async () => {
    stubLevels({
      '': [group('Web')],
      Web: [group('One', 'Web/One'), leaf('t001', 'Web'), group('Two', 'Web/Two'), leaf('t002', 'Web'), leaf('t003', 'Web')],
      'Web/One': [leaf('t004', 'Web/One'), leaf('t005', 'Web/One')],
    })
    await mountTree('none')
    row('Web').click()
    await settle()
    row('One').click()
    await settle()
    const numbers = rows()
      .filter((r) => r.classList.contains('leaf'))
      .map((r) => `${r.dataset.treeKey}=${r.querySelector('.ord')?.textContent}`)
    expect(numbers).toEqual(['r:t004=1', 'r:t005=2', 'r:t001=1', 'r:t002=2', 'r:t003=3'])
  })

  it('P9: only the rows the reader\'s own expand brings reveal', async () => {
    const levels = { '': [group('Web'), group('Api')], Web: leaves(3, 'Web'), Api: [leaf('t900', 'Api')] }
    stubLevels(levels)
    const w = await mountTree()
    const revealing = () => [...document.querySelectorAll<HTMLElement>('.tree-rows .tor-tree-reveal')].map((r) => r.dataset.treeKey)
    expect(revealing(), 'the arrival\'s own expansion moves nothing').toEqual([])

    // a live wave brings a row into an open group: no motion
    levels.Web = leaves(4, 'Web')
    await (w.vm as unknown as { refresh: () => Promise<void> }).refresh()
    await settle()
    expect(row('t004')).toBeTruthy()
    expect(revealing()).toEqual([])

    row('Api').click() // fold
    await settle()
    row('Api').click() // the reader's expand
    await settle()
    expect(revealing()).toEqual(['r:t900'])
  })

  it('P9: a reveal that has played, or was cut short, leaves its row', async () => {
    stubLevels({ '': [group('Web')], Web: leaves(3, 'Web') }, { Web: 5 })
    await mountTree('none')
    row('Web').click()
    await settle()
    const revealing = () => [...document.querySelectorAll<HTMLElement>('.tree-rows .tor-tree-reveal')]
    expect(revealing().length, 'three leaves and the load-more row').toBe(4)

    // an animation inside a row is not the row's
    for (const el of revealing()) el.firstElementChild!.dispatchEvent(new Event('animationend', { bubbles: true }))
    await settle()
    expect(revealing().length).toBe(4)

    const [first, second, third, more] = revealing()
    for (const el of [first!, second!, more!]) el.dispatchEvent(new Event('animationend'))
    third!.dispatchEvent(new Event('animationcancel'))
    await settle()
    expect(revealing()).toEqual([])
  })
})

describe('the tree decides how far to open from its own counts (fix-loading-states R7)', () => {
  it('U1: a run without failures, asked for its first failure, opens level 1 only', async () => {
    stubLevels({
      '': [group('Web'), group('Api')],
      Web: [group('Login', 'Web/Login'), leaf('t001', 'Web')],
      'Web/Login': [leaf('t002', 'Web/Login')],
      Api: [group('Users', 'Api/Users')],
    })
    await mountTree('first-failure')
    expect(rows().map((r) => [r.dataset.treeKey, r.getAttribute('aria-expanded')])).toEqual([
      ['Web', 'true'],
      ['Web/Login', 'false'],
      ['r:t001', null],
      ['Api', 'true'],
      ['Api/Users', 'false'],
    ])
  })
})

describe('the live dot\'s ring repaints nothing (R5, P11)', () => {
  const css = readFileSync(join(import.meta.dirname, '..', 'src', 'styles', 'base.css'), 'utf8')

  it('the pulse names transform and opacity only', () => {
    const at = css.indexOf('@keyframes tor-pulse')
    expect(at).toBeGreaterThan(-1)
    let depth = 0
    let end = css.indexOf('{', at)
    for (; end < css.length; end++) {
      if (css[end] === '{') depth++
      else if (css[end] === '}' && --depth === 0) break
    }
    const body = css.slice(css.indexOf('{', at) + 1, end)
    const named = [...body.matchAll(/(?:^|[;{])\s*([a-z-]+)\s*:/g)].map((m) => m[1])
    expect(named.length).toBeGreaterThan(1)
    expect([...new Set(named)].sort()).toEqual(['opacity', 'transform'])
  })
})
