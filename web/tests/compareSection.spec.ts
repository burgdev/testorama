/**
 * CompareSection spec (openspec add-result-compare; restyled
 * add-report-v3 C2 — the item-1 disclosure anatomy):
 *   - the header is a REAL disclosure: chevron + title + count chip,
 *     aria-expanded flips, the fold hides the body
 *   - identical sections (present content, nothing changed) render as
 *     the COLLAPSED one-line state and EXPAND to both sides (the C4
 *     critic's F1 seam — body-first, never a dead static line)
 *   - steps: all THREE stage groups render (setup / test body /
 *     teardown) with left-only/right-only flags when a stage exists on
 *     one side — under the caller's side labels
 *   - steps: duplicate step names pair by ordered occurrence
 *     (name#seq ancestry keys), never last-wins
 *   - steps: REAL collapse — stage toggle + per-subtree caret flip
 *     aria-expanded, hide descendants, and a collapsed parent with a
 *     changed descendant shows the changed-inside count
 *   - steps: the changed-only filter keeps ancestors (parent context),
 *     so no changed row is orphaned
 *   - error: changedCount's error case — one side errored, the other
 *     did not → "1 changed"; identical messages read as identical
 *   - attachments are NOT a diff type anymore (C2): both compare
 *     surfaces compose C1's AttachmentCompare — the legacy att-row
 *     list was a second, divergent surface (parity law: one surface)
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

describe('CompareSection — the C2 disclosure anatomy', () => {
  it('identical sections render as the collapsed one-line state and EXPAND to both sides', async () => {
    const left = baseDoc({ labels: [{ name: 'env', value: 'staging' }], parameters: [{ name: 'browser', value: 'chromium' }] })
    const right = baseDoc({ labels: [{ name: 'env', value: 'staging' }], parameters: [{ name: 'browser', value: 'chromium' }] })
    const w = mount(CompareSection, {
      props: { title: 'Properties', left, right, diffType: 'properties' },
    })
    // present + identical → the collapsed line state (not hidden: the
    // non-empty-only law renders it; identical is not absence)
    const toggle = w.find('[data-testid="sec-toggle-properties"]')
    expect(toggle.exists()).toBe(true)
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(w.find('.sec-same').text()).toContain('identical')
    expect(w.find('.sec-changed').exists()).toBe(false)
    // body-first: expanding reveals BOTH sides' values (the F1 seam)
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(w.findAll('.prop-chip').length).toBeGreaterThanOrEqual(2)
    expect(w.text()).toContain('staging')
    w.unmount()
  })

  it('a closed fold is unreachable: inert while collapsed, the region id never dangles', async () => {
    const left = baseDoc({ labels: [{ name: 'env', value: 'staging' }] })
    const right = baseDoc({ labels: [{ name: 'env', value: 'staging' }] })
    const w = mount(CompareSection, {
      props: { title: 'Properties', left, right, diffType: 'properties' },
    })
    const toggle = w.find('[data-testid="sec-toggle-properties"]')
    const fold = w.find('.sec-fold')
    // the fold is ALWAYS the aria-controls target — id + role never
    // unbind while closed (a dangling reference is its own defect)
    const foldId = fold.attributes('id')
    expect(foldId).toBeTruthy()
    expect(toggle.attributes('aria-controls')).toBe(foldId)
    expect(fold.attributes('role')).toBe('region')
    // CLOSED → inert (0fr + opacity alone left the body in the tab
    // order and the a11y tree; inert takes it out of both — the
    // attribute is the jsdom-assertable half of the contract, the
    // visibility:hidden CSS is the other)
    const inertWhileClosed =
      fold.element.hasAttribute('inert') || (fold.element as HTMLElement).inert === true
    expect(inertWhileClosed).toBe(true)
    await toggle.trigger('click')
    const fold2 = w.find('.sec-fold')
    expect(fold2.element.hasAttribute('inert')).toBe(false)
    expect((fold2.element as HTMLElement).inert).not.toBe(true)
    // and the filter never renders over a collapsed body
    w.unmount()

    const w2 = mount(CompareSection, {
      props: {
        title: 'Properties',
        left: baseDoc({ labels: [{ name: 'env', value: 'a' }, { name: 'severity', value: 'critical' }] }),
        right: baseDoc({ labels: [{ name: 'env', value: 'b' }, { name: 'severity', value: 'critical' }] }),
        diffType: 'properties',
      },
    })
    // open + filterable (1 changed of 2 rows) → the S4 summary row
    // shows; a CLOSED section with the same content unmounts it (never
    // a dead control over a hidden body)
    expect(w2.find('[data-testid="sec-summary"]').exists()).toBe(true)
    await w2.find('[data-testid="sec-toggle-properties"]').trigger('click')
    expect(w2.find('[data-testid="sec-summary"]').exists()).toBe(false)
    w2.unmount()
  })

  it('differing sections open per default with the changed-count chip', () => {
    const left = baseDoc({ labels: [{ name: 'env', value: 'staging' }] })
    const right = baseDoc({ labels: [{ name: 'env', value: 'prod' }] })
    const w = mount(CompareSection, {
      props: { title: 'Properties', left, right, diffType: 'properties' },
    })
    expect(w.find('[data-testid="sec-toggle-properties"]').attributes('aria-expanded')).toBe('true')
    expect(w.find('.sec-changed').text()).toBe('1 changed')
    w.unmount()
  })

  it('carries the caller\'s side labels into column headers and one-sided stage flags', () => {
    const left = baseDoc({ setup: [step('dashboard_session', 'passed')], steps: [step('open cart', 'passed')] })
    const right = baseDoc({ steps: [step('open cart', 'passed')] })
    const w = mount(CompareSection, {
      props: { title: 'Steps', left, right, diffType: 'steps', sideLabels: ['Base', 'Current'] },
    })
    expect(w.find('[data-testid="stage-head-setup"]').text()).toContain('base only')
    w.unmount()

    const w2 = mount(CompareSection, {
      props: {
        title: 'Properties',
        left: baseDoc({ labels: [{ name: 'env', value: 'a' }] }),
        right: baseDoc({ labels: [{ name: 'env', value: 'b' }] }),
        diffType: 'properties',
        sideLabels: ['Base', 'Current'],
      },
    })
    const headers = w2.findAll('.prop-header').map((h) => h.text())
    expect(headers).toContain('Base')
    expect(headers).toContain('Current')
    w2.unmount()
  })

  it('renders values as the quiet chip grid (the item-1 kv anatomy), tinting changed cells', () => {
    const w = mount(CompareSection, {
      props: {
        title: 'Properties',
        left: baseDoc({ labels: [{ name: 'env', value: 'staging' }] }),
        right: baseDoc({ labels: [{ name: 'env', value: 'prod' }] }),
        diffType: 'properties',
      },
    })
    const chips = w.findAll('.prop-chip')
    expect(chips.length).toBe(2)
    expect(chips[0]!.text()).toBe('staging')
    expect(chips[1]!.text()).toBe('prod')
    // the changed CELL carries the tint (the chips stay quiet)
    expect(chips[0]!.element.parentElement!.classList).toContain('changed')
    w.unmount()
  })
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

  it('pairs duplicate step names by ordered occurrence, not last-wins', async () => {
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
    // sections open changed-first: show the identical rows first
    await w.find('[data-testid="sec-summary"]').trigger('click')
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

  it('S4: sections open CHANGED-FIRST; the summary row shows/hides the identical rows', async () => {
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
    // the changed row and its ancestor survive by DEFAULT (changed-first)
    expect(rowByKey(w, 'steps/outer#0/inner-b#0')).toBeTruthy()
    const outer = rowByKey(w, 'steps/outer#0')
    expect(outer).toBeTruthy()
    expect(outer!.classes()).toContain('has-changed-child')
    // the identical siblings wait behind the summary row (2 hidden)
    expect(rowByKey(w, 'steps/unrelated#0')).toBeUndefined()
    const summary = w.find('[data-testid="sec-summary"]')
    expect(summary.text()).toBe('2 identical steps · show')
    await summary.trigger('click')
    await flushPromises()
    expect(rowByKey(w, 'steps/unrelated#0')).toBeTruthy()
    expect(w.find('[data-testid="sec-summary"]').text()).toBe('2 identical steps · hide')
    w.unmount()
  })

  it('identical step rows render ONE muted dot, never two status pills', async () => {
    const left = baseDoc({ steps: [step('open cart', 'passed'), step('close cart', 'passed')] })
    const right = baseDoc({ steps: [step('open cart', 'passed'), step('close cart', 'failed')] })
    const w = mount(CompareSection, {
      props: { title: 'Steps', left, right, diffType: 'steps' },
    })
    // show all first (changed-first is the default view)
    await w.find('[data-testid="sec-summary"]').trigger('click')
    const sameRow = rowByKey(w, 'steps/open cart#0')
    expect(sameRow!.classes()).toContain('same')
    expect(sameRow!.findAll('.step-dot')).toHaveLength(1)
    expect(sameRow!.findAll('.step-status')).toHaveLength(0)
    // the changed row keeps BOTH labels
    const changedRow = rowByKey(w, 'steps/close cart#0')
    expect(changedRow!.findAll('.step-status')).toHaveLength(2)
    w.unmount()
  })

  it('a one-sided step row carries the full tint + the gap glyph (never the em dash alone)', () => {
    const left = baseDoc({ steps: [step('only here', 'passed'), step('shared', 'passed')] })
    const right = baseDoc({ steps: [step('shared', 'passed')] })
    const w = mount(CompareSection, {
      props: { title: 'Steps', left, right, diffType: 'steps' },
    })
    const row = rowByKey(w, 'steps/only here#0')
    expect(row!.classes()).toContain('only-left')
    expect(row!.find('.step-gap').text()).toBe('−')
    expect(getComputedStyle(row!.element).opacity).toBe('') // never the old 50% dim
    w.unmount()
  })

  it('a fully identical subtree auto-collapses behind its quiet count', async () => {
    const mkSteps = () => [
      step('outer', 'passed', [step('inner-a', 'passed'), step('inner-b', 'passed')]),
      step('the change', 'passed'),
    ]
    const w = mount(CompareSection, {
      props: {
        title: 'Steps',
        left: baseDoc({ steps: mkSteps() }),
        right: baseDoc({ steps: [mkSteps()[0]!, { ...mkSteps()[1]!, status: 'failed' }] }),
        diffType: 'steps',
      },
    })
    // the auto-collapse lives in the show-all view
    await w.find('[data-testid="sec-summary"]').trigger('click')
    const caret = w.find('[data-testid="step-caret-steps/outer#0"]')
    expect(caret.attributes('aria-expanded')).toBe('false')
    expect(rowByKey(w, 'steps/outer#0/inner-a#0')).toBeUndefined()
    const row = rowByKey(w, 'steps/outer#0')
    expect(row!.find('.step-samecount').text()).toBe('2 identical steps')
    w.unmount()
  })

  it('an unchanged stage group carries the quiet identical mark', () => {
    const left = baseDoc({ setup: [step('dashboard_session', 'passed')], steps: [step('open cart', 'passed')] })
    const right = baseDoc({ setup: [step('dashboard_session', 'passed')], steps: [step('open cart', 'failed')] })
    const w = mount(CompareSection, {
      props: { title: 'Steps', left, right, diffType: 'steps' },
    })
    expect(w.find('[data-testid="stage-head-setup"]').text()).toContain('= identical')
    expect(w.find('[data-testid="stage-head-steps"]').text()).not.toContain('= identical')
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
    expect(w2.find('.sec-same').text()).toBe('= identical')
    // identical content renders ONCE: "same on both sides", a single
    // traceback spanning both columns (never the same text twice)
    expect(w2.text()).toContain('same on both sides')
    expect(w2.find('[data-testid="cmp-err-both"]').exists()).toBe(true)
    expect(w2.find('[data-testid="cmp-err-left"]').exists()).toBe(false)
    expect(w2.find('[data-testid="cmp-err-right"]').exists()).toBe(false)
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

describe('CompareSection — properties diff', () => {
  it('flags changed values and one-sided keys (one-sided keeps the tint + glyph)', () => {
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

    // one-sided: the present cell keeps the tint and carries the +/−
    // gutter glyph; a difference is never dimmed (the old .dim died)
    const w2 = mount(CompareSection, {
      props: {
        title: 'Properties',
        left: baseDoc({ labels: [{ name: 'thread', value: 'pid-1' }] }),
        right: baseDoc({}),
        diffType: 'properties',
      },
    })
    const cell = w2.find('.prop-val.left')
    expect(cell.classes()).toContain('changed')
    expect(cell.classes()).not.toContain('dim')
    expect(cell.find('.prop-mark').text()).toBe('−')
    w2.unmount()
  })
})
