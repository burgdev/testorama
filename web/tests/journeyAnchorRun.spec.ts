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
 * run. Mutant (the change's M2): the helper returning the first run
 * regardless of its results reds the first three.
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
    expect(err.message).toContain('none of the 3 listed testruns has results')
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
})
