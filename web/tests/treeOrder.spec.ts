/**
 * Run-order truth spec (ux-overhaul P1-9 — the sort DATA BUG):
 *
 * THE BUG: the report's "Run order" (and the tree's leaf order) used
 * ingest `seq`, but `seq` follows the live watcher's UPLOAD BATCH order
 * — a result that finished 3rd can ingest 9th (demo run #20:
 * test_cart_export_csv). The TRUE run-order source is EXECUTION start,
 * which is exactly what the vendored awesome report's synthesizer pins
 * (internal/reports/synthesize.go orderedLatest: start asc, stop asc,
 * seq tiebreak) — the oracle shows test_cart_export_csv 3rd.
 *
 * These tests pin, on the AUDIT fixture — demo run #20's exact 16
 * result files, committed under web/tests/fixtures/allure-results-run20:
 *   1. the observed ingest-seq order really displaces cart_export
 *      (7th, not 3rd) — the bug, pinned so it can never silently
 *      return as "the data was always fine";
 *   2. orderLeavesByStart re-derives awesome's order: start asc (stop
 *      asc, server order for ties — orderedLatest semantics) and lands
 *      cart_export 3rd, byte-for-byte the oracle's sequence;
 *   3. the WIRE shape for Run order carries the seq tiebreak
 *      (order=start:asc&order=seq:asc — repeated params);
 *   4. tree leaf rows render the order number and 0s durations
 *      (awesome prints "0s", never a blank cell).
 */
import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { mount, flushPromises } from '@vue/test-utils'
import { orderLeavesByStart } from '@/lib/treeOrder'
import TreeNodeRow from '@/components/report/TreeNodeRow.vue'
import { api } from '@/api/client'
import type { ResultItem, TreeNode } from '@/api/types'

// The fixture is a COMMITTED copy, not the live demo dir: the demo's
// .allure-results (examples/demo/tests/python) is gitignored generated
// state (`just examples python` regenerates it) and DRIFTS with every
// demo run — retries and re-landings append, so a pinned count or a
// fixture-wide order equality broke whenever the demo ran. The
// committed bytes are the drift-proof scope: fresh clones run the pin,
// and demo runs can never perturb it. vitest runs from web/ (the pnpm
// test recipe), so resolve from cwd.
const FIXTURE_DIR = join(process.cwd(), 'tests', 'fixtures', 'allure-results-run20')

interface FixtureResult {
  name: string
  start: number
  stop: number
}

function loadFixture(): FixtureResult[] {
  return readdirSync(FIXTURE_DIR)
    .filter((f) => f.endsWith('-result.json'))
    .map((f) => JSON.parse(readFileSync(join(FIXTURE_DIR, f), 'utf8')) as FixtureResult)
}

/** the OBSERVED ingest-seq order of demo run #20 (queried live from the
 *  server: /results?order=seq:asc) — the live watcher's upload batches
 *  landed these files out of execution order. This is the scrambled
 *  input the tree API ships; reproduced here so the pin needs no live
 *  server. */
const OBSERVED_SEQ_ORDER = [
  'test_login_succeeds',
  'test_search_returns_results',
  'test_checkout_total_is_summed',
  'test_payment_gateway_is_reachable',
  'test_preview_dashboard',
  'test_search_index_is_fresh',
  'test_bar_chart',
  'test_line_chart',
  'test_cart_export_csv',
  'test_login_matrix[chromium-alice]',
  'test_login_matrix[chromium-bob]',
  'test_login_matrix[chromium-carol]',
  'test_login_matrix[firefox-alice]',
  'test_login_matrix[firefox-bob]',
  'test_login_matrix[firefox-carol]',
  'test_pie_chart',
] as const

function leafOf(r: FixtureResult, i: number): TreeNode {
  const result: ResultItem = {
    id: `r-${i}`,
    caseId: `c-${i}`,
    stableKey: `sk-${i}`,
    status: 'passed',
    duration: Math.max(0, r.stop - r.start),
    startMs: r.start,
    stopMs: r.stop,
    retryOf: '',
    isLatest: true,
    flaky: false,
    flakyHint: false,
    seq: i + 1,
    createdAt: r.start,
  }
  return {
    type: 'result',
    key: result.id,
    name: r.name,
    path: `g/${result.id}`,
    counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
    expandable: false,
    result,
  }
}

// The committed audit fixture: run #20's 16 results, byte-for-byte.
const fixture: FixtureResult[] = loadFixture()

describe(
  'run order: the true source is EXECUTION start (awesome parity) [fixture: just examples python]',
  () => {
  const byName = new Map(fixture.map((r) => [r.name, r]))

  /** server-ordered (seq) leaf list, exactly as the tree API ships it */
  const seqLeaves: TreeNode[] = OBSERVED_SEQ_ORDER.flatMap((name) => {
    const r = byName.get(name)
    return r ? [leafOf(r, OBSERVED_SEQ_ORDER.indexOf(name))] : []
  })

  /** awesome's law (orderedLatest): start asc, stop asc */
  const awesomeOrder = [...fixture].sort((a, b) => (a.start !== b.start ? a.start - b.start : a.stop - b.stop))

  it('the fixture carries the audit case: 16 results incl. test_cart_export_csv', () => {
    expect(fixture.length).toBe(16)
    expect(byName.has('test_cart_export_csv')).toBe(true)
  })

  it('PINS THE BUG: ingest-seq order displaces cart_export (9th run-wide / 7th in its tree group — not 3rd)', () => {
    // the audit's exact citation — if this ever fails, the ingest order
    // changed and the demo pin must be re-recorded, not the assertion.
    // (the audit said “7th”: cart_export's position INSIDE the demo
    // suite tree group, where test_random's bar/line/pie are excluded;
    // run-wide it is 9th — both wrong, awesome shows 3rd)
    expect(seqLeaves[8]!.name).toBe('test_cart_export_csv')
    expect(seqLeaves[2]!.name).not.toBe('test_cart_export_csv')
  })

  it('orderLeavesByStart re-derives the awesome (orderedLatest) sequence', () => {
    const fixed = orderLeavesByStart(seqLeaves)
    expect(fixed.map((n) => n.name)).toEqual(awesomeOrder.map((r) => r.name))
  })

  it('cart_export lands 3rd after the fix — exactly where awesome shows it', () => {
    const fixed = orderLeavesByStart(seqLeaves)
    expect(fixed[2]!.name).toBe('test_cart_export_csv')
  })

  it('group rows keep their slots; only leaves re-order (stable splice-back)', () => {
    const group: TreeNode = {
      type: 'group', key: 'g', name: 'suite', path: 'g',
      counters: { total: 3, passed: 3, failed: 0, broken: 0, skipped: 0, unknown: 0 },
      expandable: true,
    }
    const a = leafOf({ name: 'late', start: 300, stop: 301 }, 0)
    const b = leafOf({ name: 'early', start: 100, stop: 101 }, 1)
    const mixed: TreeNode[] = [group, a, b]
    const fixed = orderLeavesByStart(mixed)
    expect(fixed[0]).toBe(group)
    expect(fixed[1]!.name).toBe('early')
    expect(fixed[2]!.name).toBe('late')
  })

  it('equal starts keep server (seq) order — orderedLatest tiebreak semantics', () => {
    const a = leafOf({ name: 'seq-first', start: 5, stop: 5 }, 0)
    const b = leafOf({ name: 'seq-second', start: 5, stop: 5 }, 1)
    expect(orderLeavesByStart([a, b]).map((n) => n.name)).toEqual(['seq-first', 'seq-second'])
  })
})

describe('run order: the wire request (sort DATA BUG, list side)', () => {
  const realFetch = globalThis.fetch
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn(async () =>
      new Response(JSON.stringify({ data: [] }), { status: 200, headers: { 'Content-Type': 'application/json' } })))
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    globalThis.fetch = realFetch
  })

  it('repeated order params serialize as order=start:asc&order=seq:asc', async () => {
    await api('/api/v1/x', { params: { order: ['start:asc', 'seq:asc'] } })
    const called = (globalThis.fetch as ReturnType<typeof vi.fn>).mock.calls[0]![0] as URL
    expect(called.searchParams.getAll('order')).toEqual(['start:asc', 'seq:asc'])
  })
})

describe('tree leaf rows: order numbers + 0s durations (awesome parity)', () => {
  const leaf = (over: Partial<ResultItem>): TreeNode => {
    const result: ResultItem = {
      id: 'r-x', caseId: 'c-x', stableKey: 'sk-x', status: 'passed',
      duration: 0, startMs: 1, stopMs: 1, retryOf: '', isLatest: true,
      flaky: false, flakyHint: false, seq: 1, createdAt: 1, ...over,
    }
    return {
      type: 'result', key: result.id, name: result.name ?? 'test_x', path: `g/${result.id}`,
      counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
      expandable: false, result,
    }
  }

  it('renders the order number and 0s for an instant (0ms) test', async () => {
    const w = mount(TreeNodeRow, {
      props: {
        node: leaf({ duration: 0 }),
        depth: 0,
        childrenOf: new Map<string, TreeNode[]>(),
        capOf: new Map<string, { loaded: number; total: number; limit: number }>(),
        expanded: new Set<string>(),
        selectedPath: '',
        order: 3,
      },
    })
    await flushPromises()
    expect(w.find('.ord').text()).toBe('3')
    expect(w.find('.dur').text()).toBe('0s')
    w.unmount()
  })

  it('group rows never render an order number', async () => {
    const w = mount(TreeNodeRow, {
      props: {
        node: {
          type: 'group', key: 'g', name: 'suite', path: 'g',
          counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
          expandable: true,
        },
        depth: 0,
        childrenOf: new Map<string, TreeNode[]>(),
        capOf: new Map<string, { loaded: number; total: number; limit: number }>(),
        expanded: new Set<string>(),
        selectedPath: '',
        order: 3,
      },
    })
    await flushPromises()
    expect(w.find('.ord').exists()).toBe(false)
    w.unmount()
  })
})
