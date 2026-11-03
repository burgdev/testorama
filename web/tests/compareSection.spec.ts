/**
 * CompareSection spec (openspec add-result-compare, review fix round):
 * the client-side diff sections over two synthesized docs —
 *   - steps: all THREE stage groups render (setup / test body / teardown)
 *     with left-only/right-only flags when a stage exists on one side
 *   - steps: duplicate step names pair by ordered occurrence (name#seq
 *     ancestry keys), never last-wins
 *   - steps: REAL collapse — stage toggle + per-subtree caret flip
 *     aria-expanded, hide descendants, and a collapsed parent with a
 *     changed descendant shows the changed-inside count
 *   - steps: the changed-only filter keeps ancestors (parent context),
 *     so no changed row is orphaned
 *   - error: changedCount's error case — one side errored, the other
 *     did not → "1 changed"; identical messages read as identical
 *   - attachments: content compare is the link id (the blob content
 *     hash synthesize.go bakes in) — equal ids read identical, unequal
 *     ids read content-differs, and duplicate names pair in order
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ResultDetail, ViewerStep } from '@/api/types'
const CompareSection = (await import('@/components/report/CompareSection.vue')).default

const step = (name: string, status: string, steps: ViewerStep[] = []): ViewerStep =>
  ({ stepId: name + Math.random(), name, status, type: 'step', parameters: [], steps }) as ViewerStep

const baseDoc = (over: Partial<ResultDetail>): ResultDetail => ({
  id: 'r1',
  name: 'test_x',
  fullName: 'test_demo#test_x',
  status: 'passed',
  start: 100, stop: 105, duration: 5,
  labels: [], groupedLabels: {},
  parameters: [], links: [],
  steps: [], setup: [], teardown: [],
  error: {},
  history: [], retries: [], breadcrumbs: [],
  attachments: [],
  ...over,
})

const rowByKey = (w: ReturnType<typeof mount>, key: string) =>
  w.findAll('[data-testid="step-row"]').find((r) => r.attributes('data-key') === key)

afterEach(() => {
  document.body.innerHTML = ''
})

describe('CompareSection — steps diff', () => {
  it('renders all three stage groups, flagging one-sided stages', () => {
    const left = baseDoc({
      setup: [step('dashboard_session', 'passed')],
      steps: [step('open cart', 'passed')],
      teardown: [step('release session', 'passed')],
    })
    const right = baseDoc({
      // right has NO setup, has steps + teardown
      steps: [step('open cart', 'passed')],
      teardown: [step('release session', 'failed')],
    })
    const w = mount(CompareSection, {
      props: { title: 'Steps', left, right, diffType: 'steps' },
    })
    // all three stage groups render (finding: all three stage groups)
    expect(w.find('[data-testid="stage-head-setup"]').exists()).toBe(true)
    expect(w.find('[data-testid="stage-head-steps"]').exists()).toBe(true)
    expect(w.find('[data-testid="stage-head-teardown"]').exists()).toBe(true)
    // labels use the human names
    expect(w.find('[data-testid="stage-head-setup"]').text()).toContain('Set up')
    expect(w.find('[data-testid="stage-head-steps"]').text()).toContain('Test body')
    expect(w.find('[data-testid="stage-head-teardown"]').text()).toContain('Tear down')
    // setup exists only on the left → the stage flag says so
    expect(w.find('[data-testid="stage-head-setup"]').text()).toContain('left only')
    // the changed teardown step tints its row
    const td = rowByKey(w, 'teardown/release session#0')
    expect(td?.classes()).toContain('status-changed')
    w.unmount()
  })

  it('pairs duplicate step names by ordered occurrence, not last-wins', () => {
    const left = baseDoc({
      steps: [step('open', 'passed'), step('open', 'passed'), step('close', 'passed')],
    })
    const right = baseDoc({
      // the SECOND 'open' regressed; the first is untouched
      steps: [step('open', 'passed'), step('open', 'failed'), step('close', 'passed')],
    })
    const w = mount(CompareSection, {
      props: { title: 'Steps', left, right, diffType: 'steps' },
    })
    const first = rowByKey(w, 'steps/open#0')
    const second = rowByKey(w, 'steps/open#1')
    expect(first).toBeTruthy()
    expect(second).toBeTruthy()
    expect(first!.classes()).not.toContain('status-changed')
    expect(second!.classes()).toContain('status-changed')
    // the section counter counts exactly the one regression
    expect(w.find('.sec-changed').text()).toBe('1 changed')
    w.unmount()
  })

  it('collapses stage groups and subtrees with real toggles, aria-expanded, and changed-inside counts', async () => {
    const left = baseDoc({
      steps: [
        step('outer', 'passed', [
          step('inner-a', 'passed'),
          step('inner-b', 'passed'),
        ]),
        step('other', 'passed'),
      ],
    })
    const right = baseDoc({
      steps: [
        step('outer', 'passed', [
          step('inner-a', 'passed'),
          step('inner-b', 'failed'), // the one change, nested
        ]),
        step('other', 'passed'),
      ],
    })
    const w = mount(CompareSection, {
      props: { title: 'Steps', left, right, diffType: 'steps' },
    })
    // --- stage toggle: aria-expanded flips, rows unmount
    const stage = w.find('[data-testid="stage-head-steps"]')
    expect(stage.attributes('aria-expanded')).toBe('true')
    await stage.trigger('click')
    expect(stage.attributes('aria-expanded')).toBe('false')
    expect(rowByKey(w, 'steps/outer#0')).toBeUndefined()
    // collapsed stage still advertises what it hides
    expect(stage.text()).toContain('1 changed')
    await stage.trigger('click')
    expect(rowByKey(w, 'steps/outer#0')).toBeTruthy()

    // --- subtree caret: outer is a parent (children populated) — the
    // caret exists, hides descendants, shows the changed-inside count
    const caret = w.find('[data-testid="step-caret-steps/outer#0"]')
    expect(caret.exists()).toBe(true)
    expect(caret.attributes('aria-expanded')).toBe('true')
    await caret.trigger('click')
    expect(caret.attributes('aria-expanded')).toBe('false')
    expect(rowByKey(w, 'steps/outer#0')).toBeTruthy() // parent stays
    expect(rowByKey(w, 'steps/outer#0/inner-a#0')).toBeUndefined()
    expect(rowByKey(w, 'steps/outer#0/inner-b#0')).toBeUndefined()
    // the badge counts the hidden change
    expect(caret.text()).toContain('1')
    // leaves get NO caret (no children)
    expect(w.find('[data-testid="step-caret-steps/other#0"]').exists()).toBe(false)
    w.unmount()
  })

  it('changed-only filter keeps the ancestor chain (parent context)', async () => {
    const left = baseDoc({
      steps: [
        step('outer', 'passed', [
          step('inner-a', 'passed'),
          step('inner-b', 'passed'),
        ]),
        step('unrelated', 'passed'),
      ],
    })
    const right = baseDoc({
      steps: [
        step('outer', 'passed', [
          step('inner-a', 'passed'),
          step('inner-b', 'failed'),
        ]),
        step('unrelated', 'passed'),
      ],
    })
    const w = mount(CompareSection, {
      props: { title: 'Steps', left, right, diffType: 'steps' },
    })
    await w.find('.sec-filter').trigger('click')
    await flushPromises()
    // the changed row survives
    expect(rowByKey(w, 'steps/outer#0/inner-b#0')).toBeTruthy()
    // its parent survives FOR CONTEXT (has-changed-child rail)
    const outer = rowByKey(w, 'steps/outer#0')
    expect(outer).toBeTruthy()
    expect(outer!.classes()).toContain('has-changed-child')
    // the untouched sibling subtree is filtered out
    expect(rowByKey(w, 'steps/unrelated#0')).toBeUndefined()
    w.unmount()
  })
})

describe('CompareSection — error diff', () => {
  it('counts a one-sided error as 1 changed; identical text reads identical', () => {
    const left = baseDoc({ status: 'failed', error: {} })
    const right = baseDoc({ status: 'failed', error: { message: 'AssertionError: 1 != 2', trace: 'line 42' } })
    const w = mount(CompareSection, {
      props: { title: 'Error', left, right, diffType: 'error' },
    })
    // finding 2: changedCount HAS an error case — one side errored
    expect(w.find('.sec-changed').text()).toBe('1 changed')
    expect(w.text()).toContain('No error (passed/skipped)')
    w.unmount()

    const same = baseDoc({ error: { message: 'boom', trace: 'trace' } })
    const w2 = mount(CompareSection, {
      props: { title: 'Error', left: same, right: baseDoc({ error: { message: 'boom', trace: 'trace' } }), diffType: 'error' },
    })
    expect(w2.find('.sec-same').text()).toBe('identical')
    expect(w2.text()).toContain('(identical)')
    w2.unmount()
  })

  it('counts message and trace changes separately', () => {
    const w = mount(CompareSection, {
      props: {
        title: 'Error',
        left: baseDoc({ error: { message: 'a', trace: 't1' } }),
        right: baseDoc({ error: { message: 'b', trace: 't1' } }),
        diffType: 'error',
      },
    })
    expect(w.find('.sec-changed').text()).toBe('1 changed')
    w.unmount()
  })
})

describe('CompareSection — attachments diff', () => {
  const att = (name: string, id: string) => ({ used: true, link: { id, name, contentType: 'text/plain', contentLength: 10 } })

  it('compares content by the link id (the blob content hash)', () => {
    const w = mount(CompareSection, {
      props: {
        title: 'Attachments',
        left: baseDoc({ attachments: [att('log.txt', 'hash-a'), att('same.png', 'hash-s')] }),
        right: baseDoc({ attachments: [att('log.txt', 'hash-b'), att('same.png', 'hash-s')] }),
        diffType: 'attachments',
      },
    })
    const log = w.find('[data-att="log.txt:0"]')
    expect(log.classes()).toContain('content-changed')
    expect(log.text()).toContain('content differs')
    const same = w.find('[data-att="same.png:0"]')
    expect(same.classes()).not.toContain('content-changed')
    expect(same.text()).toContain('identical')
    w.unmount()
  })

  it('pairs duplicate attachment names in document order and flags one-sided rows', () => {
    const w = mount(CompareSection, {
      props: {
        title: 'Attachments',
        left: baseDoc({ attachments: [att('log.txt', 'h1'), att('log.txt', 'h2')] }),
        right: baseDoc({ attachments: [att('log.txt', 'h1'), att('log.txt', 'h9')] }),
        diffType: 'attachments',
      },
    })
    const first = w.find('[data-att="log.txt:0"]')
    const second = w.find('[data-att="log.txt:1"]')
    expect(first.classes()).not.toContain('content-changed') // h1 == h1
    expect(second.classes()).toContain('content-changed') // h2 != h9

    const w2 = mount(CompareSection, {
      props: {
        title: 'Attachments',
        left: baseDoc({ attachments: [att('only-left.txt', 'h1')] }),
        right: baseDoc({ attachments: [] }),
        diffType: 'attachments',
      },
    })
    expect(w2.find('[data-att="only-left.txt:0"]').classes()).toContain('only-left')
    expect(w2.find('.sec-changed').text()).toBe('1 changed')
    w.unmount()
    w2.unmount()
  })
})

describe('CompareSection — properties diff', () => {
  it('flags changed values and one-sided keys', () => {
    const w = mount(CompareSection, {
      props: {
        title: 'Properties',
        left: baseDoc({ labels: [{ name: 'env', value: 'staging' }], parameters: [{ name: 'browser', value: 'chromium' }] }),
        right: baseDoc({ labels: [{ name: 'env', value: 'prod' }], parameters: [{ name: 'browser', value: 'chromium' }] }),
        diffType: 'properties',
      },
    })
    expect(w.find('.sec-changed').text()).toBe('1 changed')
    expect(w.text()).toContain('env')
    expect(w.text()).toContain('staging')
    expect(w.text()).toContain('prod')
    w.unmount()
  })
})
