/**
 * ResultViewerPane spec (openspec add-ui-refactor): the single-test
 * surface IS the wrapped viewer on its native single-test route — the
 * hand-built pane retires. The container-level toolbar (D0.2) carries
 * identity + chrome; link-mode testruns render the external link card,
 * never a viewer (spec 06).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const ResultViewerPane = (await import('@/components/report/ResultViewerPane.vue')).default
import type { ResultItem } from '@/api/types'

const result: ResultItem = {
  id: 'r2a1072eb744ab', caseId: 'case-9', stableKey: 'sk', status: 'failed',
  duration: 5, startMs: 100, stopMs: 105, retryOf: '', isLatest: true,
  flaky: false, flakyHint: false, seq: 1, createdAt: 100, name: 'test_login_succeeds',
}

function mountPane(props: Record<string, unknown> = {}) {
  return mount(ResultViewerPane, {
    props: {
      project: 'demo',
      testrunId: 'l1a62ea4e3a23c1d172b96ec6',
      result,
      reportMode: 'embedded',
      ...props,
    },
  })
}

beforeEach(() => {
  document.body.innerHTML = ''
})
afterEach(() => vi.restoreAllMocks())

describe('ResultViewerPane (one viewer, single-test route)', () => {
  it('renders the wrapped viewer at the per-result mount, deep-linked to its native single-test route', () => {
    const w = mountPane()
    const frame = w.find('[data-testid="report-viewer"] iframe')
    expect(frame.exists()).toBe(true)
    expect(frame.attributes('src')).toBe(
      '/testruns/l1a62ea4e3a23c1d172b96ec6/results/r2a1072eb744ab/report/#r2a1072eb744ab',
    )
    // identity chrome (D0.2): the toolbar names the test
    expect(w.find('[data-testid="result-viewer-pane"]').text()).toContain('test_login_succeeds')
    w.unmount()
  })

  it('the hand-built pane is retired: no tab bar, no custom steps/facts widgets', () => {
    const w = mountPane()
    expect(w.find('[role="tablist"]').exists()).toBe(false)
    expect(w.findComponent({ name: 'StepTree' }).exists()).toBe(false)
    expect(w.html()).not.toContain('Overview')
    w.unmount()
  })

  it('expand emits the dialog target: deep-linked viewer src + standalone external link', () => {
    const w = mountPane()
    w.find('[data-testid="pane-expand"]').trigger('click')
    const emitted = w.emitted('expand')
    expect(emitted).toHaveLength(1)
    expect(emitted![0][0]).toEqual({
      src: '/testruns/l1a62ea4e3a23c1d172b96ec6/results/r2a1072eb744ab/report/#r2a1072eb744ab',
      title: 'test_login_succeeds',
      externalHref: '/testruns/l1a62ea4e3a23c1d172b96ec6/results/r2a1072eb744ab/report/',
    })
    w.unmount()
  })

  it('close emits; the standalone link opens the single-test report in a new tab', async () => {
    const w = mountPane()
    const standalone = w.findAll('a').find((a) => a.attributes('target') === '_blank')
    expect(standalone?.attributes('href')).toBe(
      '/testruns/l1a62ea4e3a23c1d172b96ec6/results/r2a1072eb744ab/report/',
    )
    expect(standalone?.attributes('rel')).toContain('noopener')
    await w.find('[data-testid="result-pane-close"]').trigger('click')
    expect(w.emitted('close')).toHaveLength(1)
    w.unmount()
  })

  it('link-mode testruns render the external card — never an embedded viewer', () => {
    const w = mountPane({ reportMode: 'link', externalUrl: 'https://ci.example.org/r/1' })
    expect(w.find('[data-testid="result-pane-link-card"]').exists()).toBe(true)
    expect(w.find('iframe').exists()).toBe(false)
    const a = w.find('[data-testid="result-pane-link-card"] a')
    expect(a.attributes('href')).toBe('https://ci.example.org/r/1')
    expect(a.attributes('target')).toBe('_blank')
    w.unmount()
  })
})
