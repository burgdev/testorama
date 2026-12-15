/**
 * The anchor choice's own contract (openspec fix-micro-2026-12-15-c,
 * item 2): `firstRunWithResults` (tests/journey/helpers.ts) chooses a
 * testrun by what the cells NEED — results — never by position.
 *
 * The red it closes: the push CI of main `8d772194` (the Tier-3 tail,
 * run 49609719309) failed `product-follow-ups-batch-3.e2e.ts` inside its
 * setup — 1 failed, 6 did not run — on `expect(results.length)
 * .toBeGreaterThan(0)` receiving 0: after ~494 journeys on one seed the
 * twenty newest runs were all journey-made, none titled "nightly", and
 * the fallback `runs[0]` was a run that never received a result. Alone
 * on a fresh seed the "nightly" preference hid it.
 *
 * The table: an empty newest run is skipped; a "nightly" run with
 * results wins over an earlier run with results; all empty throws the
 * named error; the listing's order is preserved inside each group (the
 * preferred first, then the rest) and the results listing runs once per
 * run; with a need (the compare cell's: a result whose case shows a
 * second result across runs) a run whose results are all first attempts
 * is passed over and the serving RESULT is the answer, a "nightly" run
 * with a serving result wins, no run serving throws the named error
 * unless the setup states its precondition — taken once, after every
 * run was read, and untaken when a listed run serves.
 * run. Mutant (the change's M2): the helper returning the first run
 * regardless of its results reds eleven of the fourteen cells (the three
 * greens are the case-matching row, whose position 0 is the nightly
 * answer; the error-class row; and the untaken-precondition row, whose
 * position 0 is the serving answer). Mutant M4 (the acceptance back to
 * "has results") reds the four need cells below; mutant M5 (the stated
 * precondition removed) reds the stated-precondition cell.
 */
import { describe, expect, it, vi } from 'vitest'
import { firstRunWithResults, NoRunWithResultsError, type AnchorRun } from './journey/helpers'

const run = (id: string, title?: string): AnchorRun => ({ id, title })

/** a results listing answering by run id; every call recorded in order */
function listing(resultsOf: Record<string, unknown[]>) {
  const calls: string[] = []
  const listResults = vi.fn(async (r: AnchorRun) => {
    calls.push(r.id)
    return resultsOf[r.id] ?? []
  })
  return { listResults, calls }
}

describe('firstRunWithResults (the anchor choice by need, never by position)', () => {
  it('skips an empty newest run and takes the next one with results (the CI red)', async () => {
    const { listResults, calls } = listing({ newest: [], second: [{ id: 'r2' }], third: [{ id: 'r3' }] })
    const runs = [run('newest', 'badge journey run'), run('second', 'Journey XSS battery'), run('third', 'Journey charts')]
    const chosen = await firstRunWithResults(runs, listResults)
    expect(chosen.run.id).toBe('second')
    expect(chosen.results).toEqual([{ id: 'r2' }])
    expect(calls, 'the walk stops at the first run with results').toEqual(['newest', 'second'])
  })

  it('lets a "nightly" run with results win over an earlier run with results', async () => {
    const { listResults, calls } = listing({ top: [{ id: 't' }], night: [{ id: 'n1' }, { id: 'n2' }] })
    const runs = [run('top', 'Journey XSS compare counterpart'), run('night', 'Nightly regression #3'), run('older', 'Agent lane: SDK e2e')]
    const chosen = await firstRunWithResults(runs, listResults)
    expect(chosen.run.id).toBe('night')
    expect(chosen.results).toHaveLength(2)
    expect(calls, 'the preferred run is read first, and the walk stops there').toEqual(['night'])
  })

  it('matches "nightly" in any case, as the setup it replaces did', async () => {
    const { listResults } = listing({ a: [{ id: 'a' }], b: [{ id: 'b' }] })
    const runs = [run('a', 'Device farm NIGHTLY #8'), run('b', 'x')]
    expect((await firstRunWithResults(runs, listResults)).run.id).toBe('a')
    const { listResults: again } = listing({ a: [{ id: 'a' }], b: [{ id: 'b' }] })
    expect((await firstRunWithResults([run('a', 'nightLY'), run('b', 'x')], again)).run.id).toBe('a')
  })

  it('keeps the listing order inside each group: the first "nightly" with results, then the first of the rest', async () => {
    const { listResults, calls } = listing({
      n1: [],
      n2: [{ id: 'n2' }],
      n3: [{ id: 'n3' }],
      p1: [{ id: 'p1' }],
      p2: [{ id: 'p2' }],
    })
    // listing order: p1, n1, p2, n2, n3
    const runs = [run('p1', 'plain one'), run('n1', 'nightly empty'), run('p2', 'plain two'), run('n2', 'nightly two'), run('n3', 'nightly three')]
    const chosen = await firstRunWithResults(runs, listResults)
    expect(chosen.run.id, 'the preferred group first, in listing order: n1 is empty, n2 is the first with results').toBe('n2')
    expect(calls).toEqual(['n1', 'n2'])

    // no preferred run with results: the rest, in listing order
    const second = listing({ n1: [], n2: [], p1: [], p2: [{ id: 'p2' }], p3: [{ id: 'p3' }] })
    const rest = [run('p1', 'a'), run('p2', 'b'), run('n1', 'nightly'), run('p3', 'c'), run('n2', 'nightly')]
    expect((await firstRunWithResults(rest, second.listResults)).run.id).toBe('p2')
    expect(second.calls, 'the preferred runs are read first, then the rest from the top').toEqual(['n1', 'n2', 'p1', 'p2'])
  })

  it('lists a run once however many times the walk meets it, and returns the results it read', async () => {
    const { listResults, calls } = listing({ a: [], b: [{ id: 'b1' }, { id: 'b2' }] })
    const runs = [run('a', 'nightly'), run('b', 'nightly too'), run('c', 'nightly as well')]
    const chosen = await firstRunWithResults(runs, listResults)
    expect(chosen.run.id).toBe('b')
    expect(chosen.results.map((r) => (r as { id: string }).id)).toEqual(['b1', 'b2'])
    expect(calls, 'each run read once: b is in the preferred group only').toEqual(['a', 'b'])
    expect(listResults).toHaveBeenCalledTimes(2)
  })

  it('honours a preference of the caller\u2019s', async () => {
    const { listResults } = listing({ a: [{ id: 'a' }], b: [{ id: 'b' }] })
    const runs = [run('a', 'plain'), run('b', 'wanted')]
    expect((await firstRunWithResults(runs, listResults, (r) => r.title === 'wanted')).run.id).toBe('b')
  })

  it('throws the named error when every listed run is empty, naming the walk order', async () => {
    const { listResults } = listing({ a: [], b: [], c: [] })
    const runs = [run('a', 'plain one'), run('b', 'nightly empty'), run('c', 'plain two')]
    const thrown = await firstRunWithResults(runs, listResults).catch((e: unknown) => e)
    expect(thrown, 'a throw, never a silent empty pick').toBeInstanceOf(NoRunWithResultsError)
    const err = thrown as NoRunWithResultsError
    expect(err.name).toBe('NoRunWithResultsError')
    expect(err.tried, 'the preferred first, then the rest').toEqual(['nightly empty', 'plain one', 'plain two'])
    expect(err.message).toContain('none of the 3 listed testruns has a usable result')
    expect(err.message).toContain('nightly empty; plain one; plain two')
  })

  it('throws the named error on an empty listing', async () => {
    const { listResults } = listing({})
    const thrown = await firstRunWithResults([], listResults).catch((e: unknown) => e)
    expect(thrown).toBeInstanceOf(NoRunWithResultsError)
    expect((thrown as NoRunWithResultsError).tried).toEqual([])
    expect(listResults).not.toHaveBeenCalled()
  })

  it('is the class the journey catches by name', () => {
    const err = new NoRunWithResultsError(['x'])
    expect(err).toBeInstanceOf(Error)
    expect(err.name).toBe('NoRunWithResultsError')
  })

  // ── the need: a result must BE something (J7's: its case shows a second
  //    result across runs), and the setup states its precondition when no
  //    listed run serves it (the review's defect 1; mutants M4, M5) ──

  /** a result carrying its own verdict: `second` — its case shows a second
   *  result across runs; the async `serves` stands for the route read */
  type Attempt = { id: string; caseId: string; second: boolean }
  const attempt = (id: string, second: boolean): Attempt => ({ id, caseId: `case-of-${id}`, second })
  function attempts(resultsOf: Record<string, Attempt[]>) {
    const calls: string[] = []
    const listResults = vi.fn(async (r: AnchorRun) => {
      calls.push(r.id)
      return resultsOf[r.id] ?? []
    })
    const verdicts: string[] = []
    const serves = vi.fn(async (_run: AnchorRun, res: Attempt) => {
      verdicts.push(res.id)
      return res.second
    })
    return { listResults, calls, serves, verdicts }
  }

  it('with a need: passes over a run whose results are all first attempts, taking the first run that holds a serving result — and returns THAT result', async () => {
    const { listResults, calls, serves, verdicts } = attempts({
      a: [attempt('r1', false), attempt('r2', false)],
      b: [attempt('r3', false)],
      c: [attempt('r4', false), attempt('r5', true)],
    })
    const runs = [run('a', 'plain one'), run('b', 'plain two'), run('c', 'plain three')]
    const chosen = await firstRunWithResults(runs, listResults, undefined, { serves })
    expect(chosen.run.id).toBe('c')
    expect(chosen.result.id, 'the serving result, not results[0]').toBe('r5')
    expect(chosen.results.map((r) => r.id)).toEqual(['r4', 'r5'])
    expect(verdicts, 'each result asked in listing order, the walk stopping at the first that serves').toEqual(['r1', 'r2', 'r3', 'r4', 'r5'])
    expect(calls, 'each run listed once').toEqual(['a', 'b', 'c'])
  })

  it('with a need: a "nightly" run with a serving result wins over an earlier run with one; a "nightly" run without one is passed over', async () => {
    const first = attempts({ p: [attempt('ps', true)], n1: [attempt('nx', false)], n2: [attempt('ny', true)] })
    const runs = [run('p', 'plain'), run('n1', 'nightly one'), run('n2', 'Nightly two')]
    const chosen = await firstRunWithResults(runs, first.listResults, undefined, { serves: first.serves })
    expect(chosen.run.id, 'the first PREFERRED run holding a serving result').toBe('n2')
    expect(chosen.result.id).toBe('ny')
    expect(first.verdicts, 'the plain run is never asked: the preferred group served the need').toEqual(['nx', 'ny'])

    const second = attempts({ n1: [attempt('nx', false)], p: [attempt('ps', true)] })
    const rest = [run('n1', 'nightly one'), run('p', 'plain')]
    const fallback = await firstRunWithResults(rest, second.listResults, undefined, { serves: second.serves })
    expect(fallback.run.id, 'no preferred run serves: the rest, from the top').toBe('p')
    expect(fallback.result.id).toBe('ps')
    expect(second.verdicts).toEqual(['nx', 'ps'])
  })

  it('with a need and no stated precondition: throws the named error when every run has results but none serves, naming the walk order', async () => {
    const { listResults } = attempts({ a: [attempt('r1', false)], b: [attempt('r2', false)] })
    const runs = [run('a', 'plain one'), run('b', 'nightly')]
    const thrown = await firstRunWithResults(runs, listResults, undefined, { serves: async (_r, res) => res.second }).catch((e: unknown) => e)
    expect(thrown, 'results that serve nothing are no anchor').toBeInstanceOf(NoRunWithResultsError)
    expect((thrown as NoRunWithResultsError).tried).toEqual(['nightly', 'plain one'])
  })

  it('with a need: when no listed run serves it, the setup\u2019s stated precondition is taken — once, after every run was read — and its anchor is the answer', async () => {
    const { listResults, calls } = attempts({ a: [attempt('r1', false)], b: [] })
    const own = run('own', 'pfu3 journey stamp anchor #2')
    const ownResult = attempt('own-r', true)
    const state = vi.fn(async () => ({ run: own, results: [ownResult], result: ownResult }))
    const runs = [run('a', 'plain one'), run('b', 'nightly')]
    const chosen = await firstRunWithResults(runs, listResults, undefined, { serves: async (_r, res) => res.second, state })
    expect(chosen.run.id).toBe('own')
    expect(chosen.result.id).toBe('own-r')
    expect(state).toHaveBeenCalledTimes(1)
    expect(calls, 'every listed run read before the precondition is stated').toEqual(['b', 'a'])
  })

  it('with a need: a listed run that serves keeps the stated precondition untaken', async () => {
    const { listResults } = attempts({ a: [attempt('r1', true)] })
    const state = vi.fn(async () => ({ run: run('own', 'own'), results: [attempt('own-r', true)], result: attempt('own-r', true) }))
    const chosen = await firstRunWithResults([run('a', 'plain one')], listResults, undefined, { serves: async (_r, res) => res.second, state })
    expect(chosen.run.id).toBe('a')
    expect(chosen.result.id).toBe('r1')
    expect(state).not.toHaveBeenCalled()
  })
})
