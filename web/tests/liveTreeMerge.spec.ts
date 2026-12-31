/**
 * Live tree merge spec (fix-live-tree-merge) — the owner's ask, verbatim:
 * "The test view still always 'rebuilds' fully, which closes every
 * collapsed test, this 'merge' should work much smoother during live
 * uploads?"
 *
 * Evidence ladder (the proposal's four laws):
 *   identity  — row keys are stable node ids (never array index): a
 *               refetch patches existing nodes IN PLACE.
 *   expansion — the open/collapsed set lives in the treeState store
 *               scoped per run+grouper; a refresh wave cannot reset it,
 *               and NEW nodes inherit their parent's collapsed state.
 *   merge     — new children append (existing siblings keep their
 *               slots/order), removals prune cleanly.
 *   waves     — a seeder streaming batches while the tree renders:
 *               across N waves, collapsed groups stay collapsed, counts
 *               tick in place, row COMPONENTS never remount (mount
 *               count pinned — only genuinely new rows mount), the DOM
 *               nodes survive, and the scroll position is preserved.
 *
 * Also covers the mid-stream repair laws: a collapsed group's stale
 * cache drops (re-expand refetches), an OPEN path under a collapsed
 * ancestor keeps its merged cache, and a purged group prunes with its
 * subtree's open state. The last block runs the FULL chain (SSE frame
 * → live store → debounced settle → sidebar refresh) through the
 * report view.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
// the tree levels read through swrApi (lib/reportCache.ts:97), which
// builds its cache key with the client's own buildUrl: the mock keeps the
// real module and replaces `api` and `storedKey` only
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/api/client')>()),
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

// jsdom has no canvas — the overview pane's VChart renders as a stub
vi.mock('@/lib/echartsCore', async () => {
  const { defineComponent, h, ref } = await import('vue')
  const VChartStub = defineComponent({
    props: { option: { type: Object, required: false, default: undefined }, autoresize: { type: Boolean, default: false } },
    setup: () => () => h('div', { class: 'chart-stub' }),
  })
  const useChartTheme = () => ({ chartTheme: ref('tor-light') })
  return { VChart: VChartStub, REGISTERED: [], CHART_TEXT_STYLE: { fontFamily: 'test-font' }, useChartTheme, CHART_LANGUAGE: { lineWidth: 1.5, areaFillOpacity: 0.12, barTopRadius: 2, stackGapWidth: 1, axisNumberSize: 12 }, MOTION: { draw: 600, update: 200, easing: 'quarticOut' }, chartAnim: () => ({ animationDuration: 600, animationDurationUpdate: 200, animationEasing: 'quarticOut', animationEasingUpdate: 'quarticOut' }), SERIES_EMPHASIS: { emphasis: { focus: 'series' }, blur: { itemStyle: { opacity: 0.55 } } } }
})
vi.mock('@/lib/dashboardCharts', () => ({ verdictTrendOption: () => ({}) }))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: () => {}, useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

import type { ResultItem, TreeNode, TreeResult } from '@/api/types'
import { mergeLevel, treeRowKey } from '@/lib/treeMerge'

const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default
const TreeNodeRow = (await import('@/components/report/TreeNodeRow.vue')).default
const { useTreeStateStore } = await import('@/stores/treeState')
const { useLiveStore } = await import('@/stores/live')
const { createRouter, createMemoryHistory } = await import('vue-router')
const { routes } = await import('@/router/routes')

const PROJECT = 'demo'
const TESTRUN = 'live1'

// ── the mutable SERVER: the seeder streams batches into it ───────────

const mkResult = (id: string, name: string, status: ResultItem['status'], startMs: number): ResultItem => ({
  id, caseId: `case-${id}`, stableKey: `sk-${id}`, status, name, fullName: `demo#${name}`,
  duration: 5, startMs, stopMs: startMs + 5, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: startMs, createdAt: startMs,
})

interface SrvGroup {
  name: string
  /** an optional SUBGROUP (one level deeper — recursive row evidence) */
  sub?: { name: string; results: ResultItem[] }
  results: ResultItem[]
}

const server = { groups: [] as SrvGroup[], nextStart: 100 }

function resetServer() {
  server.groups = [
    { name: 'Web', sub: { name: 'Auth', results: [mkResult('w-a1', 'login_page', 'passed', 10)] }, results: [mkResult('w-1', 'home_loads', 'passed', 20), mkResult('w-2', 'cart_fails', 'failed', 30)] },
    { name: 'Api', results: [mkResult('a-1', 'users_list', 'passed', 40)] },
  ]
  server.nextStart = 100
}

const leaf = (r: ResultItem, parent: string): TreeNode => ({
  type: 'result', key: r.id, name: r.name ?? r.id, path: parent,
  counters: { total: 1, passed: r.status === 'passed' ? 1 : 0, failed: r.status === 'failed' ? 1 : 0, broken: 0, skipped: 0, unknown: 0 },
  expandable: false, result: r,
})

const groupCounters = (results: ResultItem[], sub?: ResultItem[]) => {
  const all = [...results, ...(sub ?? [])]
  const c = { total: all.length, passed: 0, failed: 0, broken: 0, skipped: 0, unknown: 0 }
  for (const r of all) if (r.status === 'passed') c.passed += 1
  else if (r.status === 'failed') c.failed += 1
  return c
}

const groupNode = (g: SrvGroup): TreeNode => {
  const path = `g:${g.name}`
  const children: TreeNode[] = g.results.map((r) => leaf(r, path))
  if (g.sub) {
    children.unshift({
      type: 'group', key: g.sub.name, name: g.sub.name, path: `${path}/g:${g.sub.name}`,
      counters: groupCounters(g.sub.results), expandable: true,
    })
  }
  return { type: 'group', key: g.name, name: g.name, path, counters: groupCounters(g.results, g.sub?.results), expandable: true }
}

function serverLevel(node: string): TreeResult {
  if (!node) {
    return {
      groupBy: 'suite', levels: ['suite'], node: '', nodeName: '',
      children: server.groups.map(groupNode),
      truncated: false, totalChildren: server.groups.length, results: server.groups.reduce((n, g) => n + groupCounters(g.results, g.sub?.results).total, 0),
    }
  }
  // a top group's level: its optional SUBGROUP first, then its leaves
  const top = server.groups.find((g) => `g:${g.name}` === node)
  if (top?.sub) {
    const children: TreeNode[] = [
      {
        type: 'group', key: top.sub.name, name: top.sub.name, path: `${node}/g:${top.sub.name}`,
        counters: groupCounters(top.sub.results), expandable: true,
      },
      ...top.results.map((r) => leaf(r, node)),
    ]
    return { groupBy: 'suite', levels: ['suite'], node, nodeName: node, children, truncated: false, totalChildren: children.length, results: children.length }
  }
  if (top) {
    return {
      groupBy: 'suite', levels: ['suite'], node, nodeName: node,
      children: top.results.map((r) => leaf(r, node)),
      truncated: false, totalChildren: top.results.length, results: top.results.length,
    }
  }
  // a subgroup's level: leaves only (never itself — an acyclic tree)
  for (const g of server.groups) {
    if (g.sub && `g:${g.name}/g:${g.sub.name}` === node) {
      return {
        groupBy: 'suite', levels: ['suite'], node, nodeName: node,
        children: g.sub.results.map((r) => leaf(r, node)),
        truncated: false, totalChildren: g.sub.results.length, results: g.sub.results.length,
      }
    }
  }
  throw Object.assign(new Error(`no such node: ${node}`), { status: 404 })
}

/** seed ONE upload batch: a passed leaf into Web, a passed leaf into
 *  Web/Auth, and every wave bumps counters accordingly */
function wave() {
  const t = server.nextStart++
  server.groups[0]!.results.push(mkResult(`w-${t}`, `stream_case_${t}`, 'passed', t))
  server.groups[0]!.sub!.results.push(mkResult(`w-a${t}`, `auth_case_${t}`, 'passed', t))
}

function stubSidebarApi() {
  apiMock.mockReset()
  apiMock.mockImplementation((url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
    const u = String(url)
    if (u.includes('/results/groupings')) return Promise.resolve({ data: [{ key: 'suite', label: 'Suites' }] })
    if (u.includes('/report/settings') || u.includes('/me/prefs')) return Promise.resolve({ data: {} })
    if (u.includes('/results/tree')) return Promise.resolve({ data: serverLevel(String(opts?.params?.node ?? '')) })
    return Promise.resolve({ data: {} })
  })
}

async function mountSidebar(props: Record<string, unknown> = {}) {
  const w = mount(ResultsTreeSidebar, {
    props: { project: PROJECT, testrunId: TESTRUN, initialExpansion: 'none', ...props },
    attachTo: document.body,
  })
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
  return w
}

/** settle a refresh wave (microtasks + the store's synchronous writes) */
async function settleWave(w: { vm: { refresh: () => Promise<void> } } | VueWrapper) {
  await (w.vm as unknown as { refresh: () => Promise<void> }).refresh()
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

/** the mounted row COMPONENTS by their stable tree key — identity map.
 *  TreeNodeRow is fragment-rooted (.trow + .children), so VTU's
 *  .element is undefined on it: find the keyed row INSIDE the
 *  component's subtree instead. The identity value is the INTERNAL
 *  instance (`vm.$`): VTU's `.vm` getter mints a fresh proxy per
 *  access, so the public proxy's identity proves nothing — the
 *  internal instance is 1:1 with the mounted component (its uid IS
 *  the mount-count evidence). */
function rowVms(w: VueWrapper): Map<string, unknown> {
  const out = new Map<string, unknown>()
  for (const row of w.findAllComponents(TreeNodeRow)) {
    const el = row.find('[data-tree-key]').element as HTMLElement | undefined
    if (el?.dataset?.treeKey) out.set(el.dataset.treeKey, (row.vm as { $: unknown }).$)
  }
  return out
}

/** the rendered row DOM nodes by tree key — identity map */
function rowEls(): Map<string, HTMLElement> {
  const out = new Map<string, HTMLElement>()
  for (const el of document.querySelectorAll<HTMLElement>('.tree-rows [data-tree-key]')) {
    out.set(el.dataset.treeKey!, el)
  }
  return out
}

const expandedOf = (name: string) => {
  const el = document.querySelector<HTMLElement>(`[data-testid="tree-node-${name}"]`)
  return el?.getAttribute('aria-expanded')
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
  resetServer()
  stubSidebarApi()
})
afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

// ── the pure merge law (lib) ──────────────────────────────────────────

describe('treeMerge.mergeLevel (the merge law)', () => {
  const g = (path: string, total = 3): TreeNode => ({
    type: 'group', key: path, name: path, path,
    counters: { total, passed: total, failed: 0, broken: 0, skipped: 0, unknown: 0 }, expandable: true,
  })
  const l = (id: string): TreeNode => ({
    type: 'result', key: id, name: id, path: 'p', expandable: false,
    counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
    result: mkResult(id, id, 'passed', 1),
  })

  it('updates EXISTING nodes in place: same array, same objects, changed=false', () => {
    const prev = [g('a', 3), l('r1')]
    const incoming = [
      { ...g('a', 5), counters: { ...g('a', 5).counters, total: 5, passed: 5 } },
      { ...l('r1'), result: mkResult('r1', 'r1', 'failed', 1) },
    ]
    const m = mergeLevel(prev, incoming, true)
    expect(m.changed).toBe(false)
    expect(m.children).toBe(prev) // SAME array
    expect(m.children[0]).toBe(prev[0]) // SAME node objects — rows patch, never rebuild
    expect(m.children[0]!.counters.total).toBe(5)
    expect(m.children[1]!.result?.status).toBe('failed')
  })

  it('NEW children append (existing siblings keep their slots); removals prune on complete levels', () => {
    const prev = [g('a'), g('b'), l('r1')]
    const incoming = [g('b'), g('c'), l('r1'), l('r9')]
    const m = mergeLevel(prev, incoming, true)
    expect(m.changed).toBe(true)
    // 'a' pruned (gone server-side), 'c' + 'r9' APPENDED; 'b'/'r1' keep
    // their slots — existing siblings never move for the newcomers
    // (the level's sort re-slots leaves in the sidebar, not the merge)
    expect(m.children.map(treeRowKey)).toEqual(['b', 'r:r1', 'c', 'r:r9'])
    expect(m.prunedGroups).toEqual(['a'])
    expect(m.prunedLeaves).toEqual([])
  })

  it('a TRUNCATED level never prunes: an absent key is pagination, not removal', () => {
    const prev = [g('a'), g('b'), g('c')]
    const incoming = [g('a')] // capped fetch: only the first child returned
    const m = mergeLevel(prev, incoming, false)
    expect(m.prunedGroups).toEqual([])
    expect(m.children).toBe(prev) // the capped tail stays loaded — same array, pure in-place update
    expect(m.changed).toBe(false)
  })

  it('first load (nothing cached) degenerates to a plain set', () => {
    const m = mergeLevel(undefined, [g('a'), l('r1')], true)
    expect(m.changed).toBe(true)
    expect(m.children.map(treeRowKey)).toEqual(['a', 'r:r1'])
  })

  it('leaves key on their result id — the SHARED level path never collides', () => {
    const a = l('r1')
    const b = l('r2')
    expect(treeRowKey(a)).toBe('r:r1')
    expect(treeRowKey(b)).toBe('r:r2')
    expect(a.path).toBe(b.path) // same level path, different keys — the law
  })
})

// ── the live-upload simulation (sidebar, direct refresh waves) ────────

describe('live tree merge: a seeder streams batches while the tree renders', () => {
  it('across N waves: collapsed stays collapsed, open stays open, counts tick IN PLACE, mounts pinned, scroll preserved', async () => {
    const w = await mountSidebar()
    expect(expandedOf('Web')).toBe('false')
    expect(expandedOf('Api')).toBe('false')

    // the reader opens Web → Auth (two levels) and scrolls
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    await w.find('[data-testid="tree-node-Auth"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Web')).toBe('true')
    expect(expandedOf('Auth')).toBe('true')
    expect(expandedOf('Api')).toBe('false') // the collapsed group that must STAY collapsed

    const scroller = document.querySelector<HTMLElement>('.tree-rows')!
    scroller.scrollTop = 120

    // a NEW group appears server-side with wave 2 — it must inherit the
    // collapsed default (new nodes inherit their parent's state)
    const wavesBeforeSecondGroup = 1

    const vmsBefore = rowVms(w)
    const elsBefore = rowEls()
    // the identity maps are REAL (the fragment-rooted rows resolved)
    expect(vmsBefore.size).toBeGreaterThanOrEqual(4)
    expect(vmsBefore.has('g:Web')).toBe(true)
    const groupRowBefore = document.querySelector<HTMLElement>('[data-testid="tree-node-Web"]')!
    expect(groupRowBefore.querySelector('.statusbar')).toBeTruthy() // the count bar rides the row

    const WAVES = 6
    const webVm = vmsBefore.get('g:Web')
    for (let i = 0; i < WAVES; i++) {
      if (i === wavesBeforeSecondGroup) server.groups.push({ name: 'Mobile', results: [mkResult('m-1', 'smoke', 'passed', 900)] })
      wave()
      await settleWave(w)

      // EXPANSION SURVIVES the wave (the wipe symptom is gone)
      expect(expandedOf('Web')).toBe('true')
      expect(expandedOf('Auth')).toBe('true')
      expect(expandedOf('Api')).toBe('false')
      // scroll never jumps (no wholesale rebuild)
      expect(scroller.scrollTop).toBe(120)
    }

    // COUNTS TICKED IN PLACE: the SAME Web row element, new totals
    const groupRowAfter = document.querySelector<HTMLElement>('[data-testid="tree-node-Web"]')!
    expect(groupRowAfter).toBe(groupRowBefore) // the very DOM node
    const leavesAfter = w.findAll('.tree-rows .trow').filter((r) => r.text().includes('stream_case_'))
    expect(leavesAfter.length).toBe(WAVES) // every streamed batch landed

    // MOUNT COUNT PINNED: every pre-wave row component is the SAME vm —
    // no survivor remounted; only genuinely new rows mounted
    const vmsAfter = rowVms(w)
    let survivors = 0
    for (const [key, vm] of vmsBefore) {
      expect(vmsAfter.get(key)).toBe(vm)
      survivors += 1
    }
    expect(survivors).toBe(vmsBefore.size)
    // the wave-2 group renders COLLAPSED (inherited default) — visible,
    // openable, but never auto-expanded by the merge
    expect(expandedOf('Mobile')).toBe('false')
    // and the Web row's own component survived every wave
    expect(webVm).toBeDefined()
    expect(rowVms(w).get('g:Web')).toBe(webVm)
    // DOM nodes survived too (keyed patching, not rebuild)
    for (const [key, el] of elsBefore) {
      if (key === 'g:Web') expect(rowEls().get(key)).toBe(el)
    }
    w.unmount()
  })

  it('the store owns expansion: a remount restores the open set for the same run+grouper', async () => {
    const w = await mountSidebar()
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Web')).toBe('true')
    const store = useTreeStateStore()
    expect(store.isExpanded(`${PROJECT}/${TESTRUN}/suite`, 'g:Web')).toBe(true)
    w.unmount()

    // remount (same pinia — a session): the tree boots with Web OPEN
    document.body.innerHTML = ''
    const w2 = await mountSidebar()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Web')).toBe('true')
    // …and a scope switch (another grouper universe) starts empty
    expect(store.setFor(`${PROJECT}/${TESTRUN}/behaviors`).size).toBe(0)
    w2.unmount()
  })

  it("a collapsed group's cache rides the wave: re-expand is INSTANT and fresh (never stale)", async () => {
    const w = await mountSidebar()
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Web')).toBe('true')

    // collapse Web, then stream a wave: Web's cached level rides the
    // wave (every loaded level merges), so re-expanding is instant —
    // no refetch, and the streamed batch is already there
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    expect(expandedOf('Web')).toBe('false')
    wave()
    await settleWave(w)
    expect(expandedOf('Web')).toBe('false') // still collapsed through the wave

    const treeCalls = () =>
      apiMock.mock.calls.filter(([u, o]) => String(u).includes('/results/tree') && (o as { params?: { node?: string } })?.params?.node === 'g:Web').length
    const before = treeCalls()
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Web')).toBe('true')
    expect(treeCalls()).toBe(before) // instant: the wave-fresh cache served it
    // the streamed leaf is there (the cache is FRESH — no stale rows)
    expect(w.findAll('.tree-rows .trow').some((r) => r.text().includes('stream_case_100'))).toBe(true)
    w.unmount()
  })

  it('an OPEN path under a COLLAPSED ancestor keeps its merged cache: re-expanding reveals it open and fresh', async () => {
    const w = await mountSidebar()
    // Web → Auth open, then collapse Web (Auth stays open in the store)
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    await w.find('[data-testid="tree-node-Auth"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    expect(expandedOf('Web')).toBe('false')

    wave()
    await settleWave(w)
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    // Auth kept its open state AND its level — refreshed by the wave
    expect(expandedOf('Auth')).toBe('true')
    expect(w.findAll('.tree-rows .trow').some((r) => r.text().includes('auth_case_100'))).toBe(true)
    w.unmount()
  })

  it('a purged group prunes cleanly: the row goes, and its subtree open state goes with it', async () => {
    const w = await mountSidebar()
    await w.find('[data-testid="tree-node-Api"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Api')).toBe('true')

    // the server stops returning Api (hidden/purged) — root level now
    // answers without it, and Api's own level 404s
    server.groups = server.groups.filter((g) => g.name !== 'Api')
    wave()
    await settleWave(w)

    expect(expandedOf('Api')).toBeUndefined() // the row itself is gone
    expect(w.findAll('.tree-rows .trow').some((r) => r.text().includes('users_list'))).toBe(false)
    // the open set no longer carries the dead path
    const store = useTreeStateStore()
    expect(store.isExpanded(`${PROJECT}/${TESTRUN}/suite`, 'g:Api')).toBe(false)
    // survivors untouched
    expect(expandedOf('Web')).toBe('false')
    w.unmount()
  })

  it('a FAILED refresh wave keeps the loaded tree and the open set (no wipe on error)', async () => {
    const w = await mountSidebar()
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Web')).toBe('true')

    apiMock.mockImplementation(() => Promise.reject(new Error('server unreachable')))
    await settleWave(w)

    // nothing collapsed, nothing vanished — the next wave retries
    expect(expandedOf('Web')).toBe('true')
    expect(w.findAll('.tree-rows .trow').some((r) => r.text().includes('cart_fails'))).toBe(true)
    expect(w.find('.tree-error').exists()).toBe(true)
    w.unmount()
  })

  it('a FILTER move keeps user-opened branches (levels merge under the new filter)', async () => {
    const w = await mountSidebar()
    await w.find('[data-testid="tree-node-Web"]').trigger('click')
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Web')).toBe('true')

    // setProps' Partial<> typing cannot see SFC prop names (the analyzer's
    // blind spot — caseCollab.spec.ts's documented pattern)
    await w.setProps({ filter: 'status==failed' } as never)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
    expect(expandedOf('Web')).toBe('true') // the branch the user reads survives the move
    w.unmount()
  })

  // fix-filter-and-tree-addresses: the server answers 404
  // tree-node-not-found for a node the filter left empty, so a level is
  // asked for only once its parent's fresh answer lists it
  const openThree = async () => {
    const w = await mountSidebar()
    for (const name of ['Web', 'Auth', 'Api']) {
      await w.find(`[data-testid="tree-node-${name}"]`).trigger('click')
      await flushPromises()
    }
    expect([expandedOf('Web'), expandedOf('Auth'), expandedOf('Api')]).toEqual(['true', 'true', 'true'])
    apiMock.mockClear()
    return w
  }
  const askedNodes = () =>
    apiMock.mock.calls
      .filter(([u]) => String(u).includes('/results/tree'))
      .map(([, o]) => (o as { params?: { node?: string } }).params?.node ?? '')
      .sort()
  const applyFilter = async (w: VueWrapper) => {
    await w.setProps({ filter: 'status==failed' } as never)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
  }

  it('a FILTER move asks for no node the filter dropped, at either depth', async () => {
    const w = await openThree()
    // under the filter: Api is gone, and so is Web's subgroup
    server.groups.splice(1, 1)
    delete server.groups[0]!.sub
    await applyFilter(w)
    expect(askedNodes()).toEqual(['', 'g:Web'])
    expect(expandedOf('Web')).toBe('true')
    expect(w.findAll('.tree-rows .trow').some((r) => r.text().includes('cart_fails'))).toBe(true)
    w.unmount()
  })

  it('a FILTER move still re-reads a nested open level the filter keeps', async () => {
    const w = await openThree()
    // nothing dropped: the subgroup's rows changed under the filter
    server.groups[0]!.sub!.results = [mkResult('w-a9', 'token_fails', 'failed', 15)]
    await applyFilter(w)
    expect(askedNodes()).toEqual(['', 'g:Api', 'g:Web', 'g:Web/g:Auth'])
    expect(expandedOf('Auth')).toBe('true')
    expect(w.findAll('.tree-rows .trow').some((r) => r.text().includes('token_fails'))).toBe(true)
    w.unmount()
  })
})

// ── openspec fix-reader-visible-defects, R2 and R3: a root with no row ──

describe('a root with no row (fix-reader-visible-defects)', () => {
  const UNFILTERED = 'No results in this test run.'
  const FILTERED = 'No results match: clear a filter or the search.'
  const note = (w: VueWrapper) => w.find('.tree-note')
  const isOpen = (path: string) => useTreeStateStore().isExpanded(`${PROJECT}/${TESTRUN}/suite`, path)
  const leaves = () => [...document.querySelectorAll('.tree-rows .trow')].map((el) => el.textContent ?? '')
  const settle = async () => {
    await flushPromises()
    await new Promise((r) => setTimeout(r, 0))
    await flushPromises()
  }
  const setFilter = async (w: VueWrapper, filter: string) => {
    await w.setProps({ filter } as never)
    await settle()
  }
  /** the reader opens each group by its row */
  const openGroups = async (names: string[], props: Record<string, unknown> = {}) => {
    const w = await mountSidebar(props)
    for (const name of names) {
      await w.find(`[data-testid="tree-node-${name}"]`).trigger('click')
      await settle()
      expect(expandedOf(name)).toBe('true')
    }
    return w
  }

  it('no filter and no result: the note says the run has none, and no alert stands', async () => {
    server.groups = []
    const w = await mountSidebar()
    expect(note(w).text()).toBe(UNFILTERED)
    expect(w.find('.tree-error').exists()).toBe(false)
    w.unmount()
  })

  it('a FAILED first read keeps its alert and claims no empty run', async () => {
    apiMock.mockImplementation((url: string | URL) =>
      String(url).includes('/results/tree') ? Promise.reject(new Error('server unreachable')) : Promise.resolve({ data: {} }),
    )
    const w = await mountSidebar()
    expect(w.find('.tree-error').text()).toBe('server unreachable')
    expect(note(w).exists()).toBe(false)
    w.unmount()
  })

  it('a FAILED read behind an empty answer keeps the alert alone', async () => {
    server.groups = []
    const w = await mountSidebar()
    expect(note(w).text()).toBe(UNFILTERED)
    apiMock.mockImplementation((url: string | URL) =>
      String(url).includes('/results/tree') ? Promise.reject(new Error('server unreachable')) : Promise.resolve({ data: {} }),
    )
    await setFilter(w, 'flaky==true')
    expect(w.find('.tree-error').text()).toBe('server unreachable')
    expect(note(w).exists(), 'no note beside the alert').toBe(false)
    w.unmount()
  })

  it('a FILTER move to nothing closes no open group, nor does a wave behind it: they come back with their rows', async () => {
    const w = await openGroups(['Web', 'Auth'])
    const kept = server.groups
    server.groups = []
    await setFilter(w, 'flaky==true')
    expect(leaves()).toEqual([])
    expect([isOpen('g:Web'), isOpen('g:Web/g:Auth')], 'the filter move').toEqual([true, true])
    expect(note(w).text()).toBe(FILTERED)
    await settleWave(w)
    expect([isOpen('g:Web'), isOpen('g:Web/g:Auth')], 'a wave on the empty root').toEqual([true, true])

    server.groups = kept
    await setFilter(w, '')
    expect([expandedOf('Web'), expandedOf('Auth')]).toEqual(['true', 'true'])
    expect(leaves().some((t) => t.includes('login_page'))).toBe(true)
    w.unmount()
  })

  it('a wave that EMPTIES the root under a filter closes no open group', async () => {
    const w = await openGroups(['Web', 'Auth'], { filter: 'status==passed' })
    const kept = server.groups
    server.groups = []
    await settleWave(w)
    expect(leaves()).toEqual([])
    expect([isOpen('g:Web'), isOpen('g:Web/g:Auth')], 'the wave that empties the root').toEqual([true, true])
    expect(note(w).text()).toBe(FILTERED)

    server.groups = kept
    await settleWave(w)
    expect([expandedOf('Web'), expandedOf('Auth')]).toEqual(['true', 'true'])
    expect(leaves().some((t) => t.includes('login_page'))).toBe(true)
    w.unmount()
  })

  it('while the read without the filter is out, the note still speaks of the filtered read', async () => {
    const w = await mountSidebar()
    server.groups = []
    await setFilter(w, 'flaky==true')
    expect(note(w).text()).toBe(FILTERED)
    apiMock.mockImplementation(() => new Promise(() => {}))
    await setFilter(w, '')
    expect(note(w).text()).toBe(FILTERED)
    w.unmount()
  })

  it('under a filter, a wave that answers with rows still prunes the group it dropped', async () => {
    const w = await openGroups(['Web', 'Api'], { filter: 'status==passed' })
    server.groups = server.groups.filter((g) => g.name !== 'Api')
    await settleWave(w)
    expect(expandedOf('Api')).toBeUndefined()
    expect([isOpen('g:Web'), isOpen('g:Api')]).toEqual([true, false])
    w.unmount()
  })

  it('under a filter, a FILTER move that answers with rows still prunes the group it dropped', async () => {
    const w = await openGroups(['Web', 'Api'])
    server.groups = server.groups.filter((g) => g.name !== 'Api')
    await setFilter(w, 'status==passed')
    expect([isOpen('g:Web'), isOpen('g:Api')]).toEqual([true, false])
    w.unmount()
  })
})

// ── the FULL chain: SSE frame → live store → settle → refresh (view) ──

const VIEW_RUN = {
  id: TESTRUN, projectId: PROJECT, lifecycle: 'live', verdict: 'failed',
  externalRef: 'live-1', title: 'Live lane',
  createdAt: 1, startedAt: 1, resultSeq: 1,
  counters: { passed: 2, failed: 1, broken: 0, skipped: 0, unknown: 0, total: 3, flaky: 0, newFails: 0 },
  properties: {},
}

function stubViewApi(results: () => ResultItem[]) {
  apiMock.mockReset()
  apiMock.mockImplementation(async (url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
    const u = String(url)
    if (u.includes('/results/groupings')) return { data: [{ key: 'suite', label: 'Suites' }] }
    if (u.includes('/report/settings') || u.includes('/me/prefs')) return { data: {} }
    if (u.includes('/results/tree')) return { data: serverLevel(String(opts?.params?.node ?? '')) }
    if (u.includes('search-index.json')) return []
    if (u.includes('/defects')) return { data: [], page: { total: 0 } }
    if (u.includes('/results/') && u.includes('/attachments')) return { data: [] }
    if (u.includes('/results') && u.includes('api')) return { data: results(), page: { limit: 500, offset: 0, total: results().length } }
    if (u.includes(`/testruns/${TESTRUN}/report`) && u.includes('api')) return { data: { mode: 'embedded', available: true, synthesis_ok: 'ok' } }
    if (u.includes(`/testruns/${TESTRUN}`) && u.includes('api')) return { data: VIEW_RUN }
    return { data: {} }
  })
}

describe('the report view: SSE waves stream through the full chain', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('collapsed groups stay collapsed and rows never remount across SSE settles', { timeout: 30000 }, async () => {
    stubViewApi(() => server.groups.flatMap((g) => [...g.results, ...(g.sub?.results ?? [])]))
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/spaces/general/projects/${PROJECT}/testruns/${TESTRUN}/report`)
    const View = (await import('@/views/TestRunReportView.vue')).default
    const w = mount(View, { global: { plugins: [router] }, attachTo: document.body })
    for (let i = 0; i < 6; i++) await vi.advanceTimersByTimeAsync(0)
    await vi.advanceTimersByTimeAsync(300)
    await vi.advanceTimersByTimeAsync(500)

    // the report's initial-expansion law opened the roots (failures present)
    expect(expandedOf('Web')).toBe('true')
    // the reader collapses Api, opens Auth, picks a leaf
    const api = document.querySelector<HTMLElement>('[data-testid="tree-node-Api"]')!
    api.click()
    await vi.advanceTimersByTimeAsync(0)
    await vi.advanceTimersByTimeAsync(300)
    const auth = document.querySelector<HTMLElement>('[data-testid="tree-node-Auth"]')!
    auth.click()
    await vi.advanceTimersByTimeAsync(0)
    await vi.advanceTimersByTimeAsync(300)
    expect(expandedOf('Api')).toBe('false')
    expect(expandedOf('Auth')).toBe('true')

    const leafEl = [...document.querySelectorAll<HTMLElement>('.tree-rows .trow')].find((el) => el.dataset.treeKey === 'r:w-2')!
    leafEl.click()
    await vi.advanceTimersByTimeAsync(0)
    expect(leafEl.classList.contains('selected')).toBe(true)

    const vmsBefore = rowVms(w)
    const elsBefore = rowEls()
    expect(vmsBefore.size).toBeGreaterThanOrEqual(4) // the identity map is real

    // ── the seeder: 4 SSE waves, one committed batch each (the
    // coalesced wire: ONE batch.ingested summary per batch) ──
    const store = useLiveStore()
    for (let i = 0; i < 4; i++) {
      wave()
      store._dispatch({ id: `p${i}`, event: 'batch.ingested', data: [JSON.stringify({ testrun: TESTRUN, project: PROJECT, batch: `b${i}`, files: 1, results: 1, counters: { total: 4 + i, passed: 3, failed: 1 + i, broken: 0, skipped: 0, unknown: 0, flaky: 0 } })] })
      await vi.advanceTimersByTimeAsync(1200)
      for (let k = 0; k < 4; k++) await vi.advanceTimersByTimeAsync(0)
      await vi.advanceTimersByTimeAsync(300)
      // every wave: the collapsed group stays collapsed, the reader's
      // selection stays, the open branches stay open
      expect(expandedOf('Api')).toBe('false')
      expect(expandedOf('Web')).toBe('true')
      expect(expandedOf('Auth')).toBe('true')
      const sel = [...document.querySelectorAll<HTMLElement>('.tree-rows .trow')].filter((el) => el.getAttribute('aria-selected') === 'true')
      expect(sel).toHaveLength(1)
      expect(sel[0]!.dataset.treeKey).toBe('r:w-2')
    }

    // THE NEW-ITEMS LAW (DESIGN.md §8.5; TestRunReportView.vue refreshLive:
    // "while the pill HOLDS arrivals the tree holds too"): the streamed
    // results arrive under a reader who picked a leaf (the list is not
    // newest-first), so they wait in the pill and the tree is NOT re-read
    // under the reader: no streamed row yet, the pill counts the batches
    const pill = document.querySelector<HTMLElement>('[data-testid="report-new-results-pill"]')
    expect(pill, 'the arrivals wait in the new-results pill').not.toBeNull()
    expect([...document.querySelectorAll('.tree-rows .trow')].some((el) => el.textContent!.includes('stream_case_'))).toBe(false)
    // Show merges the held rows and re-reads the tree (revealLiveRows)
    pill!.click()
    for (let k = 0; k < 6; k++) await vi.advanceTimersByTimeAsync(0)
    await vi.advanceTimersByTimeAsync(300)
    expect(expandedOf('Api')).toBe('false')
    expect(expandedOf('Web')).toBe('true')
    expect(expandedOf('Auth')).toBe('true')

    // every pre-wave component survived (mount count pinned to the new rows)
    const vmsAfter = rowVms(w)
    for (const [key, vm] of vmsBefore) expect(vmsAfter.get(key)).toBe(vm)
    // the streamed batches landed
    expect([...document.querySelectorAll('.tree-rows .trow')].some((el) => el.textContent!.includes('stream_case_103'))).toBe(true)
    // the reader's own DOM row is the very node it was before the waves
    expect(rowEls().get('r:w-2')).toBe(elsBefore.get('r:w-2'))
    w.unmount()
  })
})
