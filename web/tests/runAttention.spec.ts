/**
 * RunAttention (openspec improve-run-view R6, R7): a run's failed and
 * broken tests, named. Pins P6 to P9 at the component's own seam: the
 * read it asks for, the rows it draws, the links it writes, and what it
 * does when the read fails. The journey (run-view.e2e.ts) reads the same
 * card on a real server.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { ResultItem, TestRunDetail } from '@/api/types'
import RunAttention from '@/components/report/RunAttention.vue'

vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  api: vi.fn(),
}))
const apiMock = vi.mocked((await import('@/api/client')).api)

const AT = '/spaces/general/projects/demo/testruns/run-1/report'
/** the card reads a path, a query and a hash: the app's own table would make
 *  the first cell load the whole report view */
const routes = [{ path: '/:all(.*)*', component: { template: '<div />' } }]

const testrun = (failed: number, broken: number, over: Partial<TestRunDetail> = {}): TestRunDetail => ({
  id: 'run-1', projectId: 'demo', lifecycle: 'finished', verdict: 'failed',
  createdAt: 1, startedAt: 1, endedAt: 2, resultSeq: 1,
  counters: { passed: 5, failed, broken, skipped: 0, unknown: 0, total: 5 + failed + broken, flaky: 0 },
  properties: {},
  ...over,
})

const row = (n: number, over: Partial<ResultItem> = {}): ResultItem => ({
  id: `r${n}`, caseId: `case-${n}`, stableKey: `sk-${n}`, name: `test ${n}`, status: 'failed',
  duration: 1, startMs: n, stopMs: n + 1, retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: n, createdAt: n,
  ...over,
})

function answer(rows: ResultItem[]) {
  apiMock.mockImplementation(async () => ({ data: rows }))
}

async function mountCard(host: TestRunDetail | null, opts: { at?: string; rows?: number } = {}) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(opts.at ?? AT)
  const w = mount(RunAttention, {
    props: { project: 'demo', testrunId: 'run-1', testrun: host, rows: opts.rows ?? 5, headingLevel: 3 as const },
    global: { plugins: [router] },
    attachTo: document.body,
  })
  await flushPromises()
  return { w, router }
}

const rowsOf = (w: Awaited<ReturnType<typeof mountCard>>['w']) => w.findAll('[data-testid="run-attention-row"]')
const asked = (i = 0) => apiMock.mock.calls[i] as unknown as [string, { params: Record<string, unknown>; cache?: string }]

beforeEach(() => {
  apiMock.mockReset()
  answer([row(1), row(2), row(3), row(4), row(5), row(6), row(7)])
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the read', () => {
  it('asks for the final attempts that failed or broke, in run order, fifty at most', async () => {
    const { w } = await mountCard(testrun(5, 2))
    expect(apiMock).toHaveBeenCalledTimes(1)
    const [url, options] = asked()
    expect(url).toBe('/api/v1/projects/demo/testruns/run-1/results')
    expect(options.params).toEqual({
      filter: 'latest==true;status=in=(failed,broken)',
      order: ['start:asc', 'seq:asc'],
      limit: 50,
    })
    w.unmount()
  })

  it('takes the session’s show=hidden along: a hidden run’s results answer 404 without it', async () => {
    const { w } = await mountCard(testrun(1, 0), { at: `${AT}?show=hidden` })
    expect(asked()[1].params.show).toBe('hidden')
    w.unmount()
  })

  it('a run whose counters show no failure needs no read and renders nothing', async () => {
    const { w } = await mountCard(testrun(0, 0))
    expect(apiMock).not.toHaveBeenCalled()
    expect(w.find('[data-testid="run-attention"]').exists()).toBe(false)
    w.unmount()
  })

  it('a host still holding another run is not read from', async () => {
    const { w } = await mountCard(testrun(3, 0, { id: 'run-0' }))
    expect(apiMock).not.toHaveBeenCalled()
    w.unmount()
  })

  it('a live run’s counts move: the list is read again, past the held copy', async () => {
    const { w } = await mountCard(testrun(1, 0, { lifecycle: 'live' }))
    expect(asked(0)[1].cache).toBeUndefined()
    await w.setProps({ testrun: testrun(2, 0, { lifecycle: 'live' }) })
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(2)
    expect(asked(1)[1].cache).toBe('no-store')
    // a new object with the same counts is no news
    await w.setProps({ testrun: testrun(2, 0, { lifecycle: 'live' }) })
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(2)
    w.unmount()
  })
})

describe('the rows', () => {
  it('the number is the counters’: failed plus broken of all tests', async () => {
    const { w } = await mountCard(testrun(5, 2))
    expect(w.find('[data-testid="run-attention-count"]').text()).toBe('7 of 12 tests')
    expect(w.find('h3').text()).toBe('Needs attention')
    w.unmount()
  })

  it('shows its rows in the answer’s order, "Show all" reveals the rest and takes focus to the first of them', async () => {
    // run order that is neither the names' order nor the statuses'
    const order = ['golf', 'bravo', 'foxtrot', 'alpha', 'echo', 'delta', 'charlie']
    answer(order.map((name, i) => row(i + 1, { name, status: i % 2 ? 'broken' : 'failed' })))
    const { w } = await mountCard(testrun(5, 2))
    expect(rowsOf(w).map((r) => r.find('.attn-name').text())).toEqual(
      ['failed golf', 'broken bravo', 'failed foxtrot', 'broken alpha', 'failed echo'],
    )
    const all = w.find('[data-testid="run-attention-all"]')
    expect(all.text()).toBe('Show all (7)')
    await all.trigger('click')
    await flushPromises()
    expect(rowsOf(w)).toHaveLength(7)
    expect(document.activeElement).toBe(rowsOf(w)[5]!.element)
    expect(w.find('[data-testid="run-attention-all"]').exists()).toBe(false)
    expect(apiMock).toHaveBeenCalledTimes(1)
    w.unmount()
  })

  it('beyond fifty the Failures filter is named as the full list', async () => {
    answer(Array.from({ length: 50 }, (_, i) => row(i + 1)))
    const { w } = await mountCard(testrun(548, 0))
    expect(w.find('[data-testid="run-attention-capped"]').exists()).toBe(false)
    await w.find('[data-testid="run-attention-all"]').trigger('click')
    expect(w.find('[data-testid="run-attention-capped"]').text()).toBe('Only the first 50 are listed here. The Failures filter lists all 548.')
    w.unmount()
  })

  it('the message is its first non-empty line, as text, without colour codes; no message, the name alone', async () => {
    answer([
      row(1, { message: '\n  \n\u001b[31m<img src=x onerror=alert(1)> broke</img>\u001b[0m\n    at a.ts:1' }),
      row(2, { message: '' }),
      row(3),
    ])
    const { w } = await mountCard(testrun(3, 0))
    const [first, second, third] = rowsOf(w)
    expect(first!.find('[data-testid="run-attention-message"]').text()).toBe('<img src=x onerror=alert(1)> broke</img>')
    expect(w.find('img').exists()).toBe(false)
    expect(second!.find('[data-testid="run-attention-message"]').exists()).toBe(false)
    expect(third!.find('[data-testid="run-attention-message"]').exists()).toBe(false)
    w.unmount()
  })

  it('a row is a real link to the test, the tab segment and the session flags kept', async () => {
    const { w, router } = await mountCard(testrun(1, 0), { at: `${AT}?show=hidden#tab=meta` })
    const link = rowsOf(w)[0]!
    expect(link.element.tagName).toBe('A')
    expect(link.attributes('href')).toBe(`${AT}?show=hidden#r1&tab=meta`)
    const push = vi.spyOn(router, 'push')
    await link.trigger('click')
    await flushPromises()
    expect(push).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.hash).toBe('#r1&tab=meta')
    expect(router.currentRoute.value.query.show).toBe('hidden')
    w.unmount()
  })
})

describe('it can fail alone', () => {
  it('an empty answer while the counts show failures is said, never a standing Loading', async () => {
    answer([])
    const { w } = await mountCard(testrun(7, 0))
    expect(w.text()).toContain('The failed tests are not listed')
    expect(w.text()).not.toContain('Loading')
    w.unmount()
  })

  it('a count that fell to none and rose again is read anew: Loading until it answers', async () => {
    const live = (failed: number) => testrun(failed, 0, { lifecycle: 'live' })
    const { w } = await mountCard(live(1))
    await w.setProps({ testrun: live(0) })
    apiMock.mockImplementation(() => new Promise(() => {}))
    await w.setProps({ testrun: live(1) })
    await flushPromises()
    expect(w.text()).toContain('Loading the failed tests')
    expect(w.text()).not.toContain('not listed')
    w.unmount()
  })

  it('a Retry that answers an empty list takes focus to the line that says so', async () => {
    apiMock.mockImplementation(async () => {
      throw Object.assign(new Error('the store is busy'), { status: 503 })
    })
    const { w } = await mountCard(testrun(2, 0))
    answer([])
    const retry = w.find<HTMLButtonElement>('[data-testid="run-attention-retry"]')
    retry.element.focus()
    await retry.trigger('click')
    await flushPromises()
    const said = w.find('.attn-state')
    expect(said.text()).toContain('The failed tests are not listed')
    expect(document.activeElement).toBe(said.element)
    w.unmount()
  })

  it('a Retry that fails again over rows still listed keeps focus on Retry', async () => {
    const live = (failed: number) => testrun(failed, 0, { lifecycle: 'live' })
    answer([row(1)])
    const { w } = await mountCard(live(1))
    apiMock.mockImplementation(async () => {
      throw Object.assign(new Error('the store is busy'), { status: 503 })
    })
    await w.setProps({ testrun: live(2) })
    await flushPromises()
    const retry = w.find<HTMLButtonElement>('[data-testid="run-attention-retry"]')
    retry.element.focus()
    await retry.trigger('click')
    await flushPromises()
    expect(rowsOf(w)).toHaveLength(1)
    expect(document.activeElement).toBe(w.find('[data-testid="run-attention-retry"]').element)
    w.unmount()
  })

  it('says what failed and offers Retry, which reads again', async () => {
    apiMock.mockImplementation(async () => {
      throw Object.assign(new Error('the store is busy'), { status: 503 })
    })
    const { w } = await mountCard(testrun(2, 0))
    expect(w.find('[role="alert"]').text()).toContain('The failed tests could not be loaded')
    expect(rowsOf(w)).toHaveLength(0)
    answer([row(1), row(2)])
    await w.find('[data-testid="run-attention-retry"]').trigger('click')
    await flushPromises()
    expect(rowsOf(w)).toHaveLength(2)
    expect(w.find('[role="alert"]').exists()).toBe(false)
    w.unmount()
  })

  it('Retry leaves with its press: focus moves to the new Retry, or to the first row it read', async () => {
    apiMock.mockImplementation(async () => {
      throw Object.assign(new Error('the store is busy'), { status: 503 })
    })
    const { w } = await mountCard(testrun(2, 0))
    const retry = () => w.find<HTMLButtonElement>('[data-testid="run-attention-retry"]')
    const press = async () => {
      retry().element.focus()
      await retry().trigger('click')
      await flushPromises()
    }
    await press()
    expect(document.activeElement, 'the read failed again').toBe(retry().element)
    answer([row(1), row(2)])
    await press()
    expect(document.activeElement, 'the read answered').toBe(rowsOf(w)[0]!.element)
    w.unmount()
  })

  it('Retry that reads an empty list takes focus to the sentence that says so', async () => {
    apiMock.mockImplementation(async () => {
      throw Object.assign(new Error('the store is busy'), { status: 503 })
    })
    const { w } = await mountCard(testrun(2, 0))
    const retry = w.find<HTMLButtonElement>('[data-testid="run-attention-retry"]')
    answer([])
    retry.element.focus()
    await retry.trigger('click')
    await flushPromises()
    const said = w.find('.attn-state')
    expect(said.text()).toContain('The failed tests are not listed')
    expect(document.activeElement).toBe(said.element)
    w.unmount()
  })

  it('a reader who moved on while Retry read keeps their place', async () => {
    apiMock.mockImplementation(async () => {
      throw Object.assign(new Error('the store is busy'), { status: 503 })
    })
    const { w } = await mountCard(testrun(2, 0))
    const field = document.body.appendChild(document.createElement('input'))
    const retry = w.find<HTMLButtonElement>('[data-testid="run-attention-retry"]')
    answer([row(1), row(2)])
    retry.element.focus()
    const pressed = retry.trigger('click')
    field.focus()
    await pressed
    await flushPromises()
    expect(rowsOf(w)).toHaveLength(2)
    expect(document.activeElement).toBe(field)
    field.remove()
    w.unmount()
  })
})

describe('the held rows (openspec fix-loading-states, R6)', () => {
  it('hold: two lines a row, three at most, in a busy section; none of it once they land', async () => {
    let release!: () => void
    const gate = new Promise<void>((r) => (release = r))
    apiMock.mockImplementation(async () => {
      await gate
      return { data: [] }
    })
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push(`/spaces/general/projects/demo/testruns/run-1/report`)
    const w = mount(RunAttention, {
      props: { project: 'demo', testrunId: 'run-1', testrun: testrun(5, 2), rows: 3, headingLevel: 2, hold: true },
      global: { plugins: [router] },
    })
    await flushPromises()
    const held = w.findAll('.attn-held')
    expect(held).toHaveLength(3)
    for (const row of held) {
      expect(row.findAll('.attn-block.name')).toHaveLength(1)
      expect(row.findAll('.attn-block.msg')).toHaveLength(1)
    }
    expect(w.attributes('aria-busy')).toBe('true')
    release()
    await flushPromises()
    expect(w.findAll('.attn-held')).toHaveLength(0)
    expect(w.attributes('aria-busy')).toBeUndefined()
    w.unmount()
  })
})
