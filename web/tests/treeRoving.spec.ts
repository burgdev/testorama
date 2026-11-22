/**
 * Tree roving tabindex spec (ux-overhaul lane F, the overlay half of
 * major #10): the results tree is role=tree and owns exactly ONE tab
 * stop — before the fix every row was tabindex=0 (a large run meant
 * hundreds of Tab presses) and role=treeitem rows had no role=tree
 * parent at all.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', async (importOriginal) => ({
  // keep the REAL buildUrl (the report cache mints its key with it —
  // fix-report-overview item 6); only api is mocked
  ...(await importOriginal<object>()),
  api: (...a: unknown[]) => apiMock(...a),
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default
const TreeNodeRow = (await import('@/components/report/TreeNodeRow.vue')).default
import type { TreeNode, TreeResult } from '@/api/types'

const groupNode = (name: string): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: 3, passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const leafNode = (id: string, name: string): TreeNode => ({
  type: 'result', key: id, name, path: 'g:Web',
  counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
  expandable: false,
  result: {
    id, caseId: `case-${id}`, stableKey: 'sk', status: 'passed', duration: 5, startMs: 1, stopMs: 6,
    retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 1, name,
  },
})

function stubTree() {
  apiMock.mockImplementation((url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
    const u = String(url)
    if (u.includes('/results/groupings')) return Promise.resolve({ data: [{ key: 'suite', label: 'Suites' }] })
    if (u.includes('/report/settings') || u.includes('/me/prefs')) return Promise.resolve({ data: {} })
    if (u.includes('/results/tree')) {
      const node = String(opts?.params?.node ?? '')
      const data: TreeResult = node
        ? { groupBy: 'suite', levels: ['suite'], node, nodeName: node,
            children: [leafNode('r1', 'login'), leafNode('r2', 'logout'), leafNode('r3', 'signup')],
            truncated: false, totalChildren: 3, results: 3 }
        : { groupBy: 'suite', levels: ['suite'], node: '', nodeName: '',
            children: [groupNode('Web'), groupNode('Api')], truncated: false, totalChildren: 2, results: 3 }
      return Promise.resolve({ data })
    }
    return Promise.resolve({ data: {} })
  })
}

async function mountTree() {
  const w = mount(ResultsTreeSidebar, {
    props: { project: 'demo', testrunId: 'r1', initialExpansion: 'none' },
    attachTo: document.body,
  })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return w
}

const tabstops = () =>
  Array.from(document.querySelectorAll<HTMLElement>('.tree-rows .trow')).filter((el) => el.tabIndex === 0)

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('tree roving tabindex (audit #10)', () => {
  it('the rows list is a role=tree (treeitems finally have their parent)', async () => {
    stubTree()
    const w = await mountTree()
    const ul = w.find('.tree-rows')
    expect(ul.attributes('role')).toBe('tree')
    expect(ul.attributes('aria-label')).toContain('Results grouped by')
    expect(w.findAll('.trow [role="treeitem"], .trow').length).toBeGreaterThan(0)
  })

  it('exactly ONE row is a tab stop: the first root before any interaction', async () => {
    stubTree()
    const w = await mountTree()
    const rows = w.findAll('.tree-rows .trow')
    expect(rows.length).toBe(2) // two collapsed root groups
    const stops = tabstops()
    expect(stops).toHaveLength(1)
    expect(stops[0]!.dataset.treeKey).toBe('g:Web')
    // every other row is -1
    expect(document.querySelectorAll('.tree-rows .trow[tabindex="-1"]').length).toBe(1)
  })

  it('focus moves the tab stop (roving): focusin on the second root makes IT the stop', async () => {
    stubTree()
    const w = await mountTree()
    const api = w.findAll('.tree-rows .trow')[1]!.element as HTMLElement
    api.focus()
    await flushPromises()
    const stops = tabstops()
    expect(stops).toHaveLength(1)
    expect(stops[0]).toBe(api)
  })

  it('selection is the pre-focus fallback: selecting a leaf puts the stop on it', async () => {
    stubTree()
    const w = await mountTree()
    // expand the group (click selects + toggles the branch)
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // the click focused the group row: roving sits there
    expect(tabstops()).toHaveLength(1)

    // click a leaf: selection + focus land on the leaf row
    const leaf = w.find('[data-testid="tree-node-login"]')
    await leaf.trigger('click')
    await flushPromises()
    const stops = tabstops()
    expect(stops).toHaveLength(1)
    expect(stops[0]!.dataset.treeKey).toBe('r:r1')
    expect(stops[0]!.classList.contains('selected')).toBe(true)
  })

  it('aria-level rides every row (depth-aware treeitems)', async () => {
    stubTree()
    const w = await mountTree()
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    const root = w.find('[data-testid="tree-node-Web"]')
    const leaf = w.find('[data-testid="tree-node-login"]')
    expect(root.attributes('aria-level')).toBe('1')
    expect(leaf.attributes('aria-level')).toBe('2')
  })

  it('fix-round minor #8: the FLAT list (no rovingKey) carries NO aria-level — a constant 1 on every row is hierarchy noise', () => {
    const leaf: TreeNode = {
      type: 'result', key: 'r1', name: 'login', path: 'flat',
      counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
      expandable: false,
      result: {
        id: 'r1', caseId: 'c1', stableKey: 'sk', status: 'passed', duration: 5, startMs: 1, stopMs: 6,
        retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 1, name: 'login',
      },
    }
    const mountRow = (props: Record<string, unknown>) =>
      mount(TreeNodeRow, {
        props: { node: leaf, depth: 0, childrenOf: new Map(), capOf: new Map(), expanded: new Set<string>(), selectedPath: '', ...props },
        attachTo: document.body,
      })

    // flat (rovingKey absent): the attribute strips entirely
    const flat = mountRow({})
    expect(flat.find('.trow').attributes('aria-level')).toBeUndefined()

    // tree (rovingKey present): depth-aware level stays
    const tree = mountRow({ rovingKey: 'r:r1' })
    expect(tree.find('.trow').attributes('aria-level')).toBe('1')
  })
})
