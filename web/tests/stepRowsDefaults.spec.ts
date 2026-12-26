/**
 * The step rows' defaults (openspec improve-test-view-steps-attachments,
 * R7; pins P12 to P17): a step starts closed unless it leads to a failure,
 * one default serves the row, its activation and the stage's subtree
 * control; attachments and a step's own error open a row, parameters alone
 * do not; a closed row says what did not pass below it; a section counts and
 * numbers its own rows.
 *
 * Mounted through ComposedResultDetail: the counter, the numbers and the
 * subtree control live there, the rows in StepRows.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type DOMWrapper } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})
vi.mock('@/api/client', () => ({
  api: vi.fn(),
  apiBlob: vi.fn(async () => new Blob(['abc'], { type: 'text/plain' })),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
const copied = vi.hoisted(() => [] as string[])
vi.mock('@/lib/clipboard', () => ({ copyText: vi.fn(async (text: string) => (copied.push(text), true)) }))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultDetail, ResultItem, ViewerStep } from '@/api/types'
const ComposedResultDetail = (await import('@/components/report/ComposedResultDetail.vue')).default
const apiMock = vi.mocked((await import('@/api/client')).api)

const base: ResultItem = {
  id: 'r', caseId: 'c', stableKey: 'sk', status: 'passed', duration: 5, startMs: 100, stopMs: 105,
  retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 't',
}

const step = (name: string, status = 'passed', steps: ViewerStep[] = [], extra: Partial<ViewerStep> = {}): ViewerStep =>
  ({ stepId: `s-${name}`, name, status, type: 'step', parameters: [], steps, ...extra })
const att = (name: string): ViewerStep =>
  ({ type: 'attachment', name, link: { id: `hash-${name}`, name, contentType: 'text/plain', contentLength: 3 } })

const docOf = (over: Partial<ResultDetail>): ResultDetail => ({
  id: 'r', name: 't', status: 'passed', start: 100, stop: 105, duration: 5,
  labels: [], groupedLabels: {}, steps: [], error: {}, history: [], retries: [], attachments: [], breadcrumbs: [],
  ...over,
} as ResultDetail)

const REPORT = '/spaces/general/projects/demo/testruns/l1/report/'
let mounts = 0
let lastRouter: import('vue-router').Router
async function mountDoc(over: Partial<ResultDetail>, query = '', props: { sideBySide?: boolean } = {}) {
  const id = `r-defaults-${++mounts}`
  const doc = docOf({ id, ...over })
  apiMock.mockImplementation(async (url: string | URL) => {
    const u = String(url)
    if (u.includes('/document')) return doc
    return { data: [] }
  })
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const { routes } = await import('@/router/routes')
  const { createPinia } = await import('pinia')
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(REPORT + query)
  lastRouter = router
  const w = mount(ComposedResultDetail, {
    props: { project: 'demo', testrunId: 'l1', result: { ...base, id, status: doc.status as ResultItem['status'] }, ...props },
    global: { plugins: [createPinia(), router] },
  })
  await flushPromises()
  return w
}

type W = Awaited<ReturnType<typeof mountDoc>>
type Sec = DOMWrapper<Element>
const stage = (w: W, tid: string) => w.find(`[data-testid="${tid}"]`) as unknown as Sec
const nameOf = (x: DOMWrapper<Element>) => x.find('.step-name').text()
const branch = (sec: Sec, name: string) => sec.findAll('details.step').find((d) => nameOf(d) === name)
const isOpen = (sec: Sec, name: string): boolean | null => {
  const d = branch(sec, name)
  return d ? (d.element as HTMLDetailsElement).open : null
}
const activate = async (sec: Sec, name: string) => {
  await branch(sec, name)!.find('summary').trigger('click')
  await flushPromises()
}
const leafNames = (sec: Sec) => sec.findAll('[data-testid="step-leaf"]').map(nameOf)
const counter = (sec: Sec) => sec.find('.steps-head [data-testid="counter"]').text()

beforeEach(() => {
  apiMock.mockReset()
  localStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the step rows start closed unless they lead to a failure (R7)', () => {
  it('P12: the first activation of an untouched passed root step opens it, the next closes it', async () => {
    const w = await mountDoc({ steps: [step('open the cart', 'passed', [step('load')])] })
    const body = stage(w, 'composed-steps')
    expect(isOpen(body, 'open the cart')).toBe(false)
    await activate(body, 'open the cart')
    expect(isOpen(body, 'open the cart')).toBe(true)
    await activate(body, 'open the cart')
    expect(isOpen(body, 'open the cart')).toBe(false)
  })

  it('P13: the path to a failure is open, its passed siblings closed, on arrival', async () => {
    const w = await mountDoc({
      status: 'failed',
      steps: [
        step('passed before', 'passed', [step('inner of before')]),
        step('failed root', 'failed', [
          step('passed sibling', 'passed', [step('inner of sibling')]),
          step('the failing one', 'failed', [step('the leaf that failed', 'failed')]),
        ]),
      ],
    })
    const body = stage(w, 'composed-steps')
    expect(isOpen(body, 'passed before')).toBe(false)
    expect(isOpen(body, 'failed root')).toBe(true)
    expect(isOpen(body, 'passed sibling')).toBe(false)
    expect(isOpen(body, 'the failing one')).toBe(true)
  })

  it('P14: a step with one attachment alone is expandable; one with parameters alone is a leaf with them inline', async () => {
    const w = await mountDoc({
      steps: [
        step('with a shot', 'passed', [att('shot.txt')]),
        step('with parameters', 'passed', [], { parameters: [{ name: 'currency', value: 'CHF' }] }),
      ],
    })
    const body = stage(w, 'composed-steps')
    expect(isOpen(body, 'with a shot')).toBe(false)
    await activate(body, 'with a shot')
    expect(isOpen(body, 'with a shot')).toBe(true)
    expect(branch(body, 'with a shot')!.find('[data-att-id="hash-shot.txt"]').exists()).toBe(true)
    expect(branch(body, 'with parameters')).toBeUndefined()
    const leaf = body.findAll('[data-testid="step-leaf"]').find((l) => nameOf(l) === 'with parameters')!
    expect(leaf.find('.step-params-inline').text()).toBe('currency: CHF')
  })

  it("P15: a childless step's own error opens its row and is readable; the row counts what did not pass, with glyphs", async () => {
    const w = await mountDoc({
      setup: [step('start the browser', 'failed', [], { statusDetails: { message: 'no driver on this host' } })],
      steps: [
        step('checkout', 'passed', [
          step('one broke', 'broken'),
          step('one failed', 'failed'),
          step('deeper', 'passed', [step('skipped below', 'skipped')]),
        ]),
      ],
      status: 'broken',
    })
    const setup = stage(w, 'composed-setup')
    expect(isOpen(setup, 'start the browser')).toBe(true)
    expect(branch(setup, 'start the browser')!.text()).toContain('no driver on this host')

    const body = stage(w, 'composed-steps')
    const head = branch(body, 'checkout')!.find('summary')
    const counts = head.findAll('[data-testid="step-count-status"]')
    expect(counts.map((c) => [c.attributes('data-status'), c.find('.tsc-full').text()])).toEqual([
      ['failed', '1'], ['broken', '1'], ['skipped', '1'],
    ])
    // never by colour alone: each carries the status glyph and says it in words
    for (const c of counts) {
      expect(c.find('.glyph').exists()).toBe(true)
      expect(c.attributes('title')).toContain(c.attributes('data-status'))
    }
    // a step that holds nothing below says nothing
    expect(branch(setup, 'start the browser')!.find('summary').find('[data-testid="step-count-status"]').exists()).toBe(false)
  })

  it('P16: the section counts its own rows and numbers them from 1, attachments included', async () => {
    const nested = (n: string) => step(n, 'passed', [step(`${n}-a`), step(`${n}-b`)])
    const w = await mountDoc({
      status: 'failed',
      steps: [
        nested('one'), nested('two'), nested('three'), nested('four'),
        step('five', 'passed', [step('five-a')]),
        { ...att('first.txt') }, { ...att('second.txt') },
      ],
      attachments: [
        { used: true, link: att('first.txt').link! },
        { used: true, link: att('second.txt').link! },
      ],
      error: { message: 'AssertionError: boom' },
    })
    const body = stage(w, 'composed-steps')
    expect(counter(body)).toBe('8')
    const rows = body.findAll('.steps-body > .rows > .row')
    expect(rows.map((r) => r.find('.step-index, .att-index').text())).toEqual(['1', '2', '3', '4', '5', '6', '7'])
    expect(body.find('.body-error-index').text()).toBe('8')
    // nested rows number from 1 again, inside their parent
    const five = branch(body, 'five')!
    expect(five.findAll('.step-index').map((i) => i.text())).toEqual(['5', '1'])
  })

  it('P17: with a passed first root and a failed second one, the subtree control names and performs the whole cycle', async () => {
    const w = await mountDoc({
      status: 'failed',
      steps: [
        step('passed first', 'passed', [step('inside first', 'passed', [step('leaf first')])]),
        step('failed second', 'failed', [step('inside second', 'failed', [step('leaf second', 'failed')])]),
      ],
    })
    const body = stage(w, 'composed-steps')
    const ghost = () => body.find('[data-testid="stage-subtree-toggle-body"] button')
    const act = async () => {
      await ghost().trigger('click')
      await flushPromises()
    }
    // arrival: the failed path open, the passed root closed: partly open, so ALL is next
    expect(isOpen(body, 'passed first')).toBe(false)
    expect(isOpen(body, 'failed second')).toBe(true)
    expect(ghost().attributes('title')).toBe('Expand all steps in Test body')
    await act()
    expect([isOpen(body, 'passed first'), isOpen(body, 'inside first'), isOpen(body, 'failed second'), isOpen(body, 'inside second')])
      .toEqual([true, true, true, true])
    await act() // all → the first level
    expect([isOpen(body, 'passed first'), isOpen(body, 'inside first'), isOpen(body, 'failed second'), isOpen(body, 'inside second')])
      .toEqual([true, false, true, false])
    await act() // the first level → none (the memory says all)
    expect([isOpen(body, 'passed first'), isOpen(body, 'failed second')]).toEqual([false, false])
    await act() // none → the first level
    expect([isOpen(body, 'passed first'), isOpen(body, 'failed second')]).toEqual([true, true])
    expect(leafNames(body)).toContain('leaf first')
  })
})

describe('an attachment has one place (R3)', () => {
  const file = (name: string, id = `hash-${name}`): ViewerStep =>
    ({ type: 'attachment', name, link: { id, name, contentType: 'text/plain', contentLength: 3 } })
  /** the document as the server writes it: every step attachment repeated
   *  at the end of the body, the result's own among them */
  const doc = (): Partial<ResultDetail> => {
    const shot = () => file('shot.png', 'hash-shot')
    const first = () => file('first-name.txt', 'hash-same')
    const atEnd = [shot(), first(), file('second-name.txt', 'hash-same'), file('own.txt')]
    return {
      setup: [step('start the browser', 'passed', [file('setup.txt')])],
      steps: [
        step('open the cart', 'passed', [shot()]),
        step('export', 'passed', [first()]),
        ...atEnd,
      ],
      teardown: [step('release', 'passed', [file('teardown.txt')])],
      attachments: atEnd.map((a) => ({ used: true, link: a.link! })),
    }
  }
  const names = (sec: Sec) => sec.findAll('.att-name').map((n) => n.text())
  const openTab = async (w: W) => {
    await w.find('[data-testid="detail-tab-attachments"]').trigger('click')
    await flushPromises()
    return stage(w, 'detail-panel-attachments')
  }

  it('P19: a repeated step attachment shows once, at its step; two names over one content show twice', async () => {
    const w = await mountDoc(doc())
    const body = stage(w, 'composed-steps')
    const own = body.findAll('.steps-body > .rows > .row > .att').map((a) => a.find('.att-name').text())
    expect(own).toEqual(['second-name.txt', 'own.txt'])
    expect(names(body).filter((n) => n === 'shot.png')).toHaveLength(1)
    expect(counter(body)).toBe('4')
    w.unmount()
  })

  it('P19: one name over two contents is two attachments: the one no step holds stays', async () => {
    // the server gives every step of one name the first content, and lists both at the end
    const atEnd = [file('screen.png', 'hash-first'), file('screen.png', 'hash-other')]
    const w = await mountDoc({
      steps: [step('open the cart', 'passed', [file('screen.png', 'hash-first')]), ...atEnd],
      attachments: atEnd.map((a) => ({ used: true, link: a.link! })),
    })
    const body = stage(w, 'composed-steps')
    const own = body.findAll('.steps-body > .rows > .row > .att').map((a) => a.attributes('data-att-id'))
    expect(own).toEqual(['hash-other'])
    expect(counter(body)).toBe('2')
    w.unmount()
  })

  it('P19: the tab lists each once per place, in run order, headed by origin', async () => {
    const w = await mountDoc(doc())
    const list = await openTab(w)
    expect(list.findAll('[data-testid="att-origin"]').map((h) => h.text())).toEqual(['Set up', 'Test body', 'Test result', 'Tear down'])
    expect(names(list)).toEqual(['setup.txt', 'shot.png', 'first-name.txt', 'second-name.txt', 'own.txt', 'teardown.txt'])
    w.unmount()
  })

  it('P19: one origin needs no heading', async () => {
    const own = file('own.txt')
    const w = await mountDoc({ steps: [own], attachments: [{ used: true, link: own.link! }] })
    const list = await openTab(w)
    expect(names(list)).toEqual(['own.txt'])
    expect(list.find('[data-testid="att-origin"]').exists()).toBe(false)
    w.unmount()
  })
})

describe('opening an attachment never moves the reader (R9)', () => {
  const doc = (): Partial<ResultDetail> => ({
    status: 'failed',
    steps: [step('checkout', 'failed', [att('total.log')])],
    error: { message: 'AssertionError: boom' },
  })
  const selected = (w: W, key: string) => w.find(`[data-testid="detail-tab-${key}"]`).attributes('aria-selected')
  const openRung = async () => {
    await lastRouter.push({ query: { fs: 'att:hash-total.log' } })
    await flushPromises()
  }

  it('P20: fullscreen from a step leaves Results the open tab, with and after the preview', async () => {
    const w = await mountDoc(doc())
    const body = stage(w, 'composed-steps')
    await body.find('[aria-label="Open total.log fullscreen"]').trigger('click')
    await flushPromises()
    expect(lastRouter.currentRoute.value.query.fs).toBe('att:hash-total.log')
    expect(selected(w, 'results')).toBe('true')
    expect(lastRouter.currentRoute.value.query.tab).toBeUndefined()
    // the rung dropped (Escape, the control and Back all come to this)
    await lastRouter.push({ query: {} })
    await flushPromises()
    expect(selected(w, 'results')).toBe('true')
    expect(isOpen(body, 'checkout')).toBe(true)
    w.unmount()
  })

  it('P20: a cold link opens over Attachments, though an open failed step mounts the same row', async () => {
    const w = await mountDoc(doc(), '?fs=att:hash-total.log')
    expect(selected(w, 'attachments')).toBe('true')
    w.unmount()
  })

  it('P20: a rung with no mounted row goes to Attachments (Forward after the step or the section closed)', async () => {
    const w = await mountDoc(doc())
    await activate(stage(w, 'composed-steps'), 'checkout')
    await openRung()
    expect(selected(w, 'attachments')).toBe('true')
    w.unmount()

    const w2 = await mountDoc(doc())
    await w2.find('[data-testid="composed-steps"] .steps-head').trigger('click')
    await flushPromises()
    await openRung()
    expect(selected(w2, 'attachments')).toBe('true')
    w2.unmount()
  })
})

describe('a step has a link (R8)', () => {
  const doc = (): Partial<ResultDetail> => ({
    steps: [step('pay', 'passed', [step('charge', 'passed', [step('confirm')])])],
    teardown: [step('release', 'passed', [step('close', 'passed', [step('flush the log')])])],
  })
  const marked = (w: W) => w.findAll('li.row[data-linked]')
  const query = () => lastRouter.currentRoute.value.query
  const selected = (w: W, key: string) => w.find(`[data-testid="detail-tab-${key}"]`).attributes('aria-selected')

  it('P18: a link to a nested step opens its stage and every step above it, and marks the row', async () => {
    const w = await mountDoc(doc(), '?step=s-flush%20the%20log')
    expect(selected(w, 'results')).toBe('true')
    const teardown = stage(w, 'composed-teardown')
    expect(isOpen(teardown, 'release')).toBe(true)
    expect(isOpen(teardown, 'close')).toBe(true)
    expect(marked(w)).toHaveLength(1)
    expect(marked(w)[0]!.text()).toContain('flush the log')
    // only the way to the step opens
    expect(isOpen(stage(w, 'composed-steps'), 'pay')).toBe(false)
    expect(query().step).toBe('s-flush the log')
    w.unmount()
  })

  it('P18: a link lands on Results whatever tab its URL names, and a tab the reader selects drops it', async () => {
    const w = await mountDoc(doc(), '?step=s-confirm&tab=history')
    expect(selected(w, 'results')).toBe('true')
    expect(query().tab).toBeUndefined()
    expect(query().step).toBe('s-confirm')
    await w.find('[data-testid="detail-tab-metadata"]').trigger('click')
    await flushPromises()
    expect(query().step).toBeUndefined()
    w.unmount()
  })

  it('P18: an id the result does not carry is removed, with no other change', async () => {
    const w = await mountDoc(doc(), '?step=s-gone&nav=0')
    expect(query().step).toBeUndefined()
    expect(query().nav).toBe('0')
    expect(marked(w)).toHaveLength(0)
    expect(isOpen(stage(w, 'composed-steps'), 'pay')).toBe(false)
    w.unmount()
  })

  it('P18: of two rows with one id the first in run order is the step', async () => {
    const w = await mountDoc({
      setup: [step('first', 'passed', [], { stepId: 'twice' })],
      steps: [step('second', 'passed', [], { stepId: 'twice' })],
    }, '?step=twice')
    expect(marked(w)).toHaveLength(1)
    expect(marked(w)[0]!.text()).toContain('first')
    w.unmount()
  })

  it('P18: every step row offers its link in the report', async () => {
    const w = await mountDoc(doc(), '?nav=0')
    const body = stage(w, 'composed-steps')
    await activate(body, 'pay')
    await activate(body, 'charge')
    const offers = body.findAll('[data-testid="step-link-copy"]')
    expect(offers).toHaveLength(3)
    // beside the row, never inside its one control
    expect(body.find('summary [data-testid="step-link-copy"]').exists()).toBe(false)
    copied.length = 0
    await offers[2]!.find('button').trigger('click')
    await flushPromises()
    const link = new URL(copied[0]!)
    expect(link.pathname).toBe(REPORT)
    expect(link.searchParams.get('step')).toBe('s-confirm')
    expect(link.searchParams.get('nav')).toBe('0')
    expect(link.hash).toBe(`#${w.props('result').id}`)
    w.unmount()
  })

  it('P18: a comparison neither offers nor reads the link', async () => {
    const w = await mountDoc(doc(), '?step=s-confirm', { sideBySide: true })
    expect(w.find('[data-testid="step-link-copy"]').exists()).toBe(false)
    expect(marked(w)).toHaveLength(0)
    expect(query().step).toBe('s-confirm')
    w.unmount()
  })

  it('P18: a link to a hidden shared fixture shows the shared fixtures', async () => {
    const { sharedFixturesHidden } = await import('@/components/report/stepExpansion')
    sharedFixturesHidden.value = true
    const w = await mountDoc({ setup: [step('boot', 'passed', [], { shared: true })] }, '?step=s-boot')
    expect(sharedFixturesHidden.value).toBe(false)
    expect(w.find('li.row[data-linked] .step-name').text()).toBe('boot')
    w.unmount()
  })
})

describe('nothing is fetched before a row is opened (P21)', () => {
  it('P21: an image inside an open failed step is asked for only when its row is opened', async () => {
    const image: ViewerStep = { type: 'attachment', name: 'shot.png', link: { id: 'hash-shot', name: 'shot.png', contentType: 'image/png', contentLength: 9 } }
    const reads = vi.mocked((await import('@/api/client')).apiBlob)
    reads.mockClear()
    const w = await mountDoc({ status: 'failed', steps: [step('checkout', 'failed', [image])] })
    expect(isOpen(stage(w, 'composed-steps'), 'checkout')).toBe(true)
    expect(reads).not.toHaveBeenCalled()
    await stage(w, 'composed-steps').find('[data-testid="att-chip-image"]').trigger('click')
    await flushPromises()
    expect(reads).toHaveBeenCalledTimes(1)
    w.unmount()
  })
})
