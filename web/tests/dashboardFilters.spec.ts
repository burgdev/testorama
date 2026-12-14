/**
 * dashboardFilters spec (add-dashboard-refactoring §4, slice C): the
 * layered composition — pinned AND quick AND ad-hoc AND widget filter,
 * the time-range mapping, the per-widget opt-outs, and the CANNOT-WIDEN
 * contract (design 7 risk: "a composed filter can't widen the boundary
 * — it extends the existing scenario").
 */
import { describe, expect, it } from 'vitest'
import {
  andCompose,
  composeWidgetQuery,
  defaultSelection,
  deviatesFromDefault,
  MILESTONE_FILTER_KEY,
  MILESTONE_TOKEN_OPTIONS,
  presetRange,
  selectionFromQuery,
  varRsql,
  type FilterSelection,
} from '@/lib/dashboardFilters'
import { fromRsqlChains, isChip, isGroup, tokenToRsql } from '@/lib/rsql'
import type { DashboardDoc, Widget } from '@/api/types'

const mkDoc = (filters: DashboardDoc['filters']): DashboardDoc => ({
  version: 2,
  name: 'T',
  widgets: [],
  filters,
})

const mkWidget = (over: Partial<Widget> = {}): Widget => ({
  id: 'w1',
  type: 'counts-bar',
  title: 'Counts',
  gridPos: { x: 0, y: 0, w: 8, h: 5 },
  query: { source: 'runs', groupBy: 'verdict', ...over.query },
  ...over,
})

describe('andCompose — pure AND of layers (never a cross-layer OR)', () => {
  it('joins non-empty layers with ; (each unconditionally parenthesized) and drops empties', () => {
    expect(andCompose(['a==1', '', 'b==2', undefined])).toBe('(a==1);(b==2)')
    expect(andCompose([])).toBe('')
  })

  it('parenthesizes EVERY layer (the unconditional law — no heuristic to get wrong)', () => {
    const out = andCompose(['verdict==failed,verdict==broken', 'lifecycle==finished'])
    expect(out).toBe('(verdict==failed,verdict==broken);(lifecycle==finished)')
    // and it PARSES with the groups INTACT: the OR layer stays one
    // bracketed token (a structured group in the fix-filter-blocks
    // model) and the single-predicate layer splices to a bare chip —
    // every layer is ONE term, the whole composition is a SINGLE
    // and-chain, and no layer ever splits into a cross-layer OR
    const chains = fromRsqlChains(out)
    expect(chains).toHaveLength(1)
    expect(chains[0]).toHaveLength(2)
    expect(isGroup(chains[0]![0]!)).toBe(true)
    expect(tokenToRsql(chains[0]![0]!)).toBe('(verdict==failed,verdict==broken)')
    expect(chains[0]![1]).toMatchObject({ key: 'lifecycle', op: '==', value: 'finished' })
    // the counterfactual: UNparenthesized, `a,b;c` splits on the top-level
    // , — the OR flips the AND (exactly what parenthesization prevents)
    expect(fromRsqlChains('verdict==failed,verdict==broken;lifecycle==finished')).toHaveLength(2)
  })

  it('layers with UNBALANCED parens ride verbatim (for the server per-widget 400 slot)', () => {
    expect(andCompose(['verdict==failed', 'x==)oops'])).toBe('(verdict==failed);x==)oops')
  })
})

describe('composeWidgetQuery — the layers apply per widget (§4.2)', () => {
  const doc = mkDoc({
    pinned: 'lifecycle==finished',
    vars: [
      { key: 'label.platform', label: 'Platform', default: 'im910' },
      { key: 'branch', label: 'Branch', multi: true },
    ],
  })

  it('composes pinned + quick defaults + widget filter as CONJUNCTS', () => {
    const widget = mkWidget({ query: { source: 'runs', groupBy: 'verdict', filters: 'verdict==failed' } })
    const sel = defaultSelection(doc) // label.platform = im910 (its default)
    const q = composeWidgetQuery(widget, doc, sel)
    expect(q.filters).toBe('(lifecycle==finished);(label.platform==im910);(verdict==failed)')
  })

  it('viewer selections override defaults: multi vars render as =in=()', () => {
    const widget = mkWidget()
    const q = composeWidgetQuery(widget, doc, {
      vars: { 'label.platform': ['im910'], branch: ['main', 'release'] },
      adhoc: '',
    })
    expect(q.filters).toBe('(lifecycle==finished);(label.platform==im910);(branch=in=(main,release))')
  })

  it('the ad-hoc layer composes between quick filters and the widget filter', () => {
    const widget = mkWidget({ query: { source: 'runs', groupBy: 'verdict', filters: 'x==1' } })
    const q = composeWidgetQuery(widget, doc, { vars: {}, adhoc: 'y==2' })
    expect(q.filters).toBe('(lifecycle==finished);(y==2);(x==1)')
  })

  it('per-widget opt-outs drop exactly the opted layers; pinned NEVER drops', () => {
    const widget = mkWidget({
      query: {
        source: 'runs',
        groupBy: 'verdict',
        filters: 'x==1',
        ignoreDashboardFilters: ['vars', 'adhoc', 'time'],
      },
    })
    const q = composeWidgetQuery(widget, doc, {
      vars: { branch: ['main'] },
      adhoc: 'y==2',
      from: 1000,
      to: 2000,
    })
    // pinned stays (it defines the board); vars/adhoc dropped; window untouched
    expect(q.filters).toBe('(lifecycle==finished);(x==1)')
    expect(q.window?.from).toBeUndefined()
    expect(q.window?.to).toBeUndefined()
  })

  it('the time layer INTERSECTS the widget window (narrow-only: from = max, to = min)', () => {
    // a 7-day widget under a 90-day board STAYS 7 days (review
    // should-fix 7: the old override semantics widened the widget)
    const now = Date.now()
    const widgetFrom = now - 7 * 24 * 3600_000
    const widget = mkWidget({
      query: { source: 'runs', groupBy: 'verdict', window: { limit: 30, from: widgetFrom, to: now } },
    })
    const boardFrom = now - 90 * 24 * 3600_000
    const q = composeWidgetQuery(widget, doc, { vars: {}, adhoc: '', from: boardFrom, to: now })
    expect(q.window?.from).toBe(widgetFrom) // max(90d ago, 7d ago) = 7d ago
    expect(q.window?.to).toBe(now)
    expect(q.window?.limit).toBe(30) // the rest of the window survives
  })

  it('a widget with NO own window takes the dashboard range as-is', () => {
    const widget = mkWidget({ query: { source: 'runs', groupBy: 'verdict', window: { limit: 30 } } })
    const q = composeWidgetQuery(widget, doc, { vars: {}, adhoc: '', from: 111, to: 222 })
    expect(q.window).toEqual({ limit: 30, from: 111, to: 222 })
  })

  it('an EMPTY intersection collapses to a zero-width instant inside the WIDGET window', () => {
    // widget [500, 900]; dashboard [1000, 2000] → disjoint: the honest
    // empty population collapses at the WIDGET'S OWN bound (900) — the
    // naive to=from landed at 1000, outside the widget's declared window
    const widget = mkWidget({
      query: { source: 'runs', groupBy: 'verdict', window: { from: 500, to: 900 } },
    })
    const q = composeWidgetQuery(widget, doc, { vars: {}, adhoc: '', from: 1000, to: 2000 })
    expect(q.window?.from).toBe(900)
    expect(q.window?.to).toBe(900)
  })

  it('metric-source widgets join the TIME layer only (the server takes dims, not RSQL)', () => {
    const widget = mkWidget({ type: 'metric-line', query: { source: 'metrics', metric: 'duration_ms' } })
    const q = composeWidgetQuery(widget, doc, { vars: { branch: ['main'] }, adhoc: 'y==2', from: 5 })
    expect(q.filters).toBeUndefined()
    expect(q.window?.from).toBe(5)
  })

  it('opting out of time keeps the widget own window even when a range is active', () => {
    const widget = mkWidget({
      query: { source: 'runs', groupBy: 'verdict', window: { from: 9, limit: 5 }, ignoreDashboardFilters: ['time'] },
    })
    const q = composeWidgetQuery(widget, doc, { vars: {}, adhoc: '', from: 111, to: 222 })
    expect(q.window).toEqual({ from: 9, limit: 5 })
  })
})

describe('the CANNOT-WIDEN contract (design 7 risk)', () => {
  // The server ANDs the caller's standing-filter boundary ON TOP of
  // whatever the client composes (internal/query: filterAST composes
  // boundary AND request filter). The property to hold client-side:
  // whatever the layers do, the composed filter is a pure CONJUNCTION
  // that always KEEPS the pinned layer and the widget's own filter —
  // so the effective population is a subset of each layer's, and a
  // subset of the boundary's when the server ANDs it on top.

  /** a toy predicate over runs, mirroring the RSQL semantics the layers use */
  interface ToyRun { lifecycle: string; platform: string; verdict: string; branch: string }
  const RUNS: ToyRun[] = [
    { lifecycle: 'finished', platform: 'im910', verdict: 'failed', branch: 'main' },
    { lifecycle: 'finished', platform: 'im910', verdict: 'passed', branch: 'release' },
    { lifecycle: 'running', platform: 'px5', verdict: 'passed', branch: 'main' },
    { lifecycle: 'finished', platform: 'px5', verdict: 'broken', branch: 'dev' },
  ]
  const evalRsql = (rsql: string): Set<ToyRun> => {
    // THE REAL GRAMMAR (review should-fix 6): expr := andExpr (',' andExpr)*
    // with ; binding tighter inside; a parenthesized group is ONE term.
    // Evaluation: split TOP-LEVEL ',' (OR branches); within a branch,
    // split top-level ';' (AND conjuncts); a conjunct is either a
    // parenthesized or-group or a simple ==/in= term.
    const run = RUNS // (closure capture for the term evaluator)
    void run
    const termOk = (run: ToyRun, term: string) => {
      const inM = /^([\w.]+)=in=\(([^)]*)\)$/.exec(term.trim())
      const eqM = /^([\w.]+)==([^;(),]+)$/.exec(term.trim())
      const rec = run as unknown as Record<string, string>
      if (inM) return inM[2].split(',').map((v) => v.trim()).includes(rec[inM[1]])
      if (eqM) return rec[eqM[1]] === eqM[2].trim()
      return false
    }
    const splitTop = (s: string, sep: string): string[] => {
      const out: string[] = []
      let depth = 0
      let start = 0
      for (let i = 0; i < s.length; i++) {
        if (s[i] === '(') depth++
        else if (s[i] === ')') depth--
        else if (s[i] === sep && depth === 0) {
          out.push(s.slice(start, i))
          start = i + 1
        }
      }
      out.push(s.slice(start))
      return out.filter((p) => p.trim() !== '')
    }
    const conjunctOk = (run: ToyRun, c: string): boolean => {
      const t = c.trim()
      if (t.startsWith('(') && t.endsWith(')')) {
        return splitTop(t.slice(1, -1), ',').some((o) => conjunctOk(run, o))
      }
      return termOk(run, t)
    }
    const out = new Set<ToyRun>()
    for (const r of RUNS) {
      const orBranches = splitTop(rsql, ',')
      if (orBranches.some((branch) => splitTop(branch, ';').every((c) => conjunctOk(r, c)))) out.add(r)
    }
    return out
  }

  it('ANY viewer selection keeps the composed population a subset of the boundary', () => {
    // the caller's boundary (server-side): finished runs on im910 ONLY
    const boundary = 'lifecycle==finished;label.platform==im910'
    const doc = mkDoc({ pinned: 'label.platform==im910' })
    const widget = mkWidget({ query: { source: 'runs', groupBy: 'verdict' } })

    // exhaustive over the toy selection space: every combination of
    // quick values, ad-hoc filters (including ones that CONTRADICT the
    // boundary — narrowing to empty, never widening), and layers with
    // their own OR groups — none may widen
    const platformValues = [[], ['im910'], ['px5'], ['im910', 'px5']]
    const adhocs = [
      '',
      'verdict==failed',
      'lifecycle==running',
      'label.platform==px5',
      'verdict==failed,verdict==broken', // an OR-group layer
      'branch==main;verdict==passed', // a multi-term layer
    ]
    for (const vars of platformValues) {
      for (const adhoc of adhocs) {
        const q = composeWidgetQuery(widget, doc, { vars: { 'label.platform': vars }, adhoc })
        // REAL-GRAMMAR structure: the composed filter parses to exactly
        // ONE or-branch — a pure AND of layers (no cross-layer OR flip)
        if (q.filters) expect(fromRsqlChains(q.filters)).toHaveLength(1)
        const boundaryPop = evalRsql(boundary)
        const composedPop = evalRsql(`${boundary};${q.filters ?? ''}`)
        if (composedPop.size > boundaryPop.size) {
          throw new Error(`widened: vars=${vars} adhoc=${adhoc} filter=${q.filters}`)
        }
        // and it can never ESCAPE the boundary population (subset, not just size)
        for (const run of composedPop) expect(boundaryPop.has(run)).toBe(true)
      }
    }
  })

  it('a widget CANNOT opt out of the pinned layer, and its own filter is never dropped', () => {
    const doc = mkDoc({ pinned: 'lifecycle==finished' })
    const widget = mkWidget({
      query: { source: 'runs', groupBy: 'verdict', filters: 'verdict==failed', ignoreDashboardFilters: ['vars', 'adhoc', 'time'] },
    })
    const q = composeWidgetQuery(widget, doc, { vars: { x: ['y'] }, adhoc: 'z==1', from: 1, to: 2 })
    expect(q.filters).toContain('lifecycle==finished') // pinned survives every opt-out
    expect(q.filters).toContain('verdict==failed') // the widget's own filter survives
  })

  it('layers carrying OR groups stay parenthesized: the AND cannot flip into an OR', () => {
    const doc = mkDoc({ pinned: 'verdict==failed,verdict==broken' })
    const widget = mkWidget({ query: { source: 'runs', groupBy: 'verdict', filters: 'lifecycle==finished' } })
    const q = composeWidgetQuery(widget, doc, { vars: {}, adhoc: '' })
    // (a,b);(c) parses as (a OR b) AND c — the OR layer stays ONE
    // bracketed GROUP term (structured in the fix-filter-blocks
    // model) beside the lifecycle layer; a run satisfying only
    // `verdict==broken` (not finished) stays excluded
    const chains = fromRsqlChains(q.filters!)
    expect(chains).toHaveLength(1)
    expect(chains[0]!.some((t) => isGroup(t) && tokenToRsql(t).includes('verdict'))).toBe(true)
    expect(chains[0]!.some((t) => isChip(t) && t.key === 'lifecycle')).toBe(true)
  })
})

describe('selectionFromQuery / deviatesFromDefault / presetRange (§4.1)', () => {
  const doc = mkDoc({
    pinned: 'lifecycle==finished',
    vars: [{ key: 'label.platform', label: 'Platform', default: 'im910', multi: true }],
    time: { preset: '7d' },
  })

  it('defaults apply (var default + rolling preset); the URL overrides', () => {
    const def = selectionFromQuery({}, doc)
    expect(def.vars['label.platform']).toEqual(['im910'])
    expect(def.from).toBeGreaterThan(Date.now() - 8 * 24 * 3600_000)
    const fromUrl = selectionFromQuery({ 'v.label.platform': 'px5,im910', filter: 'x==1', from: '100', to: '200' }, doc)
    expect(fromUrl.vars['label.platform']).toEqual(['px5', 'im910'])
    expect(fromUrl.adhoc).toBe('x==1')
    expect(fromUrl.from).toBe(100)
    expect(fromUrl.to).toBe(200)
  })

  it('an explicitly CLEARED var (v.key=) is a deviation from its default', () => {
    const cleared = selectionFromQuery({ 'v.label.platform': '' }, doc)
    expect(cleared.vars['label.platform']).toEqual([])
    expect(deviatesFromDefault(cleared, doc)).toBe(true)
  })

  it('Reset shows only on deviation: defaults do not deviate, ad-hoc and URL windows do', () => {
    expect(deviatesFromDefault(selectionFromQuery({}, doc), doc)).toBe(false)
    expect(deviatesFromDefault(selectionFromQuery({ filter: 'x==1' }, doc), doc)).toBe(true)
    expect(deviatesFromDefault(selectionFromQuery({ from: '1' }, doc), doc)).toBe(true)
  })

  it('presetRange: 24h/7d/30d/90d roll at read time; all/undefined = no window', () => {
    expect(presetRange('all')).toBeUndefined()
    expect(presetRange(undefined)).toBeUndefined()
    const p = presetRange('30d')!
    expect(p.to! - p.from!).toBe(30 * 24 * 3600_000)
    expect(p.to).toBeGreaterThan(Date.now() - 60_000)
  })

  it('varRsql: single ==, multi/multi-value =in=, values quoted (single quotes)', () => {
    expect(varRsql({ key: 'branch' }, ['main'])).toBe('branch==main')
    expect(varRsql({ key: 'branch', multi: true }, ['main', 'release'])).toBe('branch=in=(main,release)')
    expect(varRsql({ key: 'branch' }, ['a b'])).toBe("branch=='a b'")
  })
})

describe('the milestone quick-filter var (add-analytics-foundations §4)', () => {
  it('the fixed token menu is exactly @current/@previous with product labels', () => {
    expect(MILESTONE_TOKEN_OPTIONS.map((t) => t.value)).toEqual(['@current', '@previous'])
    for (const t of MILESTONE_TOKEN_OPTIONS) {
      expect(t.label.length).toBeGreaterThan(0)
      expect(t.hint.length).toBeGreaterThan(0)
    }
  })

  it('a selected token composes as the bare wire form the server pins (milestone==@current)', () => {
    // quoteValue keeps @-tokens bare — the exact spelling the server's
    // own milestone tests pin (internal/query/milestones_test.go)
    expect(varRsql({ key: MILESTONE_FILTER_KEY }, ['@current'])).toBe('milestone==@current')
    expect(varRsql({ key: MILESTONE_FILTER_KEY, multi: true }, ['@current', '@previous'])).toBe(
      'milestone=in=(@current,@previous)',
    )
  })

  it('the milestone var rides the VAR layer: a conjunct that can only narrow (cannot-widen law)', () => {
    const doc = mkDoc({
      pinned: 'lifecycle==finished',
      vars: [{ key: MILESTONE_FILTER_KEY, multi: true, default: '@current' }],
    })
    const widget = mkWidget({ query: { source: 'runs', groupBy: 'verdict', filters: 'verdict==failed' } })
    const sel: FilterSelection = { vars: { milestone: ['@current', '@previous'] }, adhoc: '' }
    const q = composeWidgetQuery(widget, doc, sel)
    // one AND-chain: pinned ; var ; widget — every layer parenthesized
    expect(q.filters).toBe('(lifecycle==finished);(milestone=in=(@current,@previous));(verdict==failed)')
    // and the whole composition parses as ONE and-chain (never a
    // cross-layer OR — a milestone pick can never WIDEN the widget's
    // own population)
    const chains = fromRsqlChains(q.filters!)
    expect(chains).toHaveLength(1)
    expect(chains[0]).toHaveLength(3)
  })

  it('a milestone var default resolves through the normal default-selection path', () => {
    const doc = mkDoc({ vars: [{ key: MILESTONE_FILTER_KEY, default: '@current' }] })
    const sel = defaultSelection(doc)
    expect(sel.vars[MILESTONE_FILTER_KEY]).toEqual(['@current'])
    // the default does not deviate; a different pick does (Reset)
    expect(deviatesFromDefault(sel, doc)).toBe(false)
    expect(deviatesFromDefault({ ...sel, vars: { ...sel.vars, milestone: ['@previous'] } }, doc)).toBe(true)
  })
})
