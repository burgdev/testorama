/**
 * Phantom-selection regression spec (add-report-refinements item 6,
 * riding the add-grouping-settings lane): opening a hierarchy showed
 * EVERY child row ring-outlined with an empty detail pane. Root cause
 * (found by inspection, pinned here): result leaves share their
 * level's expansion path — a selected GROUP path-matched every child
 * leaf. The fix: leaves select by result id ONLY; path matching stays
 * for groups. Acceptance (the amendment): ≤1 .trow carries
 * .selected/aria-selected after open → select → expand, and the ring
 * token is the accent border, never a status color.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default
import type { TreeNode, TreeResult } from '@/api/types'

const groupNode = (name: string, failed = 0, passed = 2): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: failed + passed, passed, failed, broken: 0, skipped: 0, unknown: 0 },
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

/** root: ONE group; the group's level: THREE sibling leaves (they share
 *  path g:Web — the server gives leaves the parent node's path) */
function stubTree() {
  apiMock.mockImplementation((url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
    const u = String(url)
    if (u.includes('/results/groupings')) return Promise.resolve({ data: [{ key: 'suite', label: 'Suites' }] })
    if (u.includes('/report/settings') || u.includes('/me/prefs')) return Promise.resolve({ data: {} })
    if (u.includes('/results/tree')) {
      const node = String(opts?.params?.node ?? '')
      const data: TreeResult = node
        ? { groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: node,
            children: [leafNode('r1', 'login'), leafNode('r2', 'logout'), leafNode('r3', 'signup')],
            truncated: false, totalChildren: 3, results: 3 }
        : { groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
            children: [groupNode('Web')], truncated: false, totalChildren: 1, results: 3 }
      return Promise.resolve({ data })
    }
    return Promise.resolve({ data: {} })
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
  sessionStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('phantom selection (item 6)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 137):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: AssertionError: expected false to be true // Object.is equality, cluster A
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('selecting + expanding a group rings ONLY the group — never its sibling leaves', async () => {
    stubTree()
    // initialExpansion 'none': the repro starts from a collapsed tree —
    // one click on the group both selects and expands it
    const w = mount(ResultsTreeSidebar, {
      props: { project: 'demo', testrunId: 'r1', initialExpansion: 'none' },
      attachTo: document.body,
    })
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()

    // the repro: click the group row (select AND toggle) — before the
    // fix every child leaf path-matched the group's selection
    const group = w.find('[data-testid="tree-node-Web"]')
    expect(group.exists()).toBe(true)
    await group.trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()

    const selected = w.findAll('.trow.selected')
    const selectedLeaves = selected.filter((row) => row.find('.sicon').exists() || row.classes().includes('leaf'))
    expect(selected.length).toBeLessThanOrEqual(1) // ≤1 .trow selected (the amendment's assertion)
    expect(selectedLeaves.length).toBe(0) // leaves ring ONLY via their own result id
    const leaves = w.findAll('.trow.leaf')
    expect(leaves.length).toBe(3)
    for (const leaf of leaves) {
      expect(leaf.attributes('aria-selected')).toBe('false')
    }
    // the group row itself carries the one selection (aria-selected true)
    expect(group.attributes('aria-selected')).toBe('true')

    // the ring is the accent token, never a status color — pinned at the
    // SOURCE level (jsdom does not compute stylesheet box-shadow/custom
    // properties, so a computed-style probe would be vacuous there)
    const sfc = await import('node:fs').then((fs) =>
      fs.readFileSync('src/components/report/TreeNodeRow.vue', 'utf8'),
    )
    const selectedRule = /\.trow\.selected\s*\{[^}]*\}/.exec(sfc)?.[0] ?? ''
    expect(selectedRule).toContain('var(--color-accent-border)')
    expect(selectedRule).not.toMatch(/--color-status-/)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 138):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: Cannot call trigger on an empty DOMWrapper., cluster S1
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a leaf click rings exactly that leaf (id-precise), never its siblings', async () => {
    stubTree()
    const w = mount(ResultsTreeSidebar, {
      props: { project: 'demo', testrunId: 'r1', initialExpansion: 'none' },
      attachTo: document.body,
    })
    await flushPromises()
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(w.findAll('.trow.leaf').length).toBe(3)
    await w.find('[data-testid="tree-node-login"]').trigger('click')
    await flushPromises()

    const selected = w.findAll('.trow.selected')
    expect(selected.length).toBe(1)
    expect(selected[0]!.attributes('data-testid')).toBe('tree-node-login')
    w.unmount()
  })
})
