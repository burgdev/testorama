/**
 * TorCopyButton's law tests (add-design-system S2, DESIGN.md §2.3 +
 * §5.2): the layer-aware copy (it is its own anchor), the polite
 * announce ("Copied"/"Copy failed" into #tor-live — no toast), the
 * icon crossfade + width-stable label (both labels in the DOM, one
 * grid cell), the 1600ms revert, and the disabled contract.
 * Plus TorLoadMore + TorMetaLine (the small primitives' laws).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import TorLoadMore from '@/components/ui/TorLoadMore.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import { announce, ensureShellOutlets } from '@/components/ui/layers'

const copyMock = vi.fn(async (_t: string, _a: Element | null) => true)
vi.mock('@/lib/clipboard', () => ({ copyText: (text: string, anchor: Element | null) => copyMock(text, anchor) }))

beforeEach(() => {
  vi.useFakeTimers()
  document.body.innerHTML = '<div id="app"></div>'
  ensureShellOutlets()
  copyMock.mockReset()
  copyMock.mockResolvedValue(true)
})
afterEach(() => {
  vi.useRealTimers()
  document.body.innerHTML = ''
})

function mountCopy(props: Record<string, unknown> = {}) {
  return mount(TorCopyButton, {
    props: { text: 'run_01M6VZA2NM02VB4BP69STV7QT7', ...props },
    attachTo: document.getElementById('app')!,
  })
}

describe('TorCopyButton', () => {
  it('copies with ITSELF as the anchor (the S1 layer rule) and announces "Copied"', async () => {
    const w = mountCopy()
    await w.trigger('click')
    await vi.advanceTimersByTimeAsync(0)
    const [text, anchor] = copyMock.mock.calls[0]!
    expect(text).toBe('run_01M6VZA2NM02VB4BP69STV7QT7')
    expect(anchor).toBe(w.element) // the anchor law — the button knows its layer
    expect(document.getElementById('tor-live')!.textContent).toBe('Copied')
  })

  it('the width-stable label: idle and done labels BOTH live in one grid cell; only opacity moves', async () => {
    const w = mountCopy({ label: 'Copy' })
    const l1 = w.find('.tor-copy-l1')
    const l2 = w.find('.tor-copy-l2')
    expect(l1.text()).toBe('Copy')
    expect(l2.text()).toBe('Copied')
    // the INACTIVE label is aria-hidden (the opus-review fix round):
    // opacity alone leaves both in the a11y tree — "Copy Copied".
    // Vue renders the explicit false as aria-hidden="false" (≡ visible)
    expect(l1.attributes('aria-hidden')).toBe('false')
    expect(l2.attributes('aria-hidden')).toBe('true')
    expect(w.classes('is-done')).toBe(false)
    await w.trigger('click')
    await vi.advanceTimersByTimeAsync(0)
    expect(w.classes('is-done')).toBe(true) // the swap — no layout change
    expect(l1.attributes('aria-hidden')).toBe('true')
    expect(l2.attributes('aria-hidden')).toBe('false')
    expect(w.element.getBoundingClientRect).toBeDefined()
  })

  it('the icon crossfade: copy + check stacked, the state class flips them', async () => {
    const w = mountCopy()
    expect(w.find('.tor-copy-i1').exists()).toBe(true)
    expect(w.find('.tor-copy-i2').exists()).toBe(true)
    await w.trigger('click')
    await vi.advanceTimersByTimeAsync(0)
    expect(w.classes('is-done')).toBe(true)
  })

  it('reverts to idle after 1600ms (§5.2)', async () => {
    const w = mountCopy()
    await w.trigger('click')
    await vi.advanceTimersByTimeAsync(0)
    expect(w.classes('is-done')).toBe(true)
    await vi.advanceTimersByTimeAsync(1600)
    expect(w.classes('is-done')).toBe(false)
  })

  it('a failed copy announces "Copy failed" and shows the fail state', async () => {
    copyMock.mockResolvedValue(false)
    const w = mountCopy()
    await w.trigger('click')
    await vi.advanceTimersByTimeAsync(0)
    expect(w.classes('is-fail')).toBe(true)
    expect(document.getElementById('tor-live')!.textContent).toBe('Copy failed')
  })

  it('empty text disables (nothing to copy); disabled never calls the clipboard', async () => {
    const w = mountCopy({ text: '' })
    expect(w.attributes('disabled')).toBeDefined()
    await w.trigger('click')
    expect(copyMock).not.toHaveBeenCalled()
  })

  it('icon-only: no label cell, an accessible name from the label', () => {
    const w = mountCopy({ iconOnly: true, label: 'Copy id' })
    expect(w.find('.tor-copy-labels').exists()).toBe(false)
    expect(w.attributes('aria-label')).toBe('Copy id')
  })

  it('a custom accessible name wins', () => {
    const w = mountCopy({ iconOnly: true, ariaLabel: 'Copy test run id' })
    expect(w.attributes('aria-label')).toBe('Copy test run id')
  })
})

describe('TorLoadMore', () => {
  it('renders one copy: "Load more" + the mono counter with separators (toLocaleString)', () => {
    const w = mount(TorLoadMore, { props: { shown: 120, total: 4812 } })
    expect(w.get('[data-testid="tor-more"]').text()).toContain('Load more')
    expect(w.get('[data-testid="tor-more-count"]').text()).toBe('120 of 4,812')
  })

  it('loading: the label STAYS and the spinner appears (never a text swap)', async () => {
    const w = mount(TorLoadMore, { props: { shown: 120, total: 4812 } })
    await w.setProps({ loading: true })
    expect(w.get('[data-testid="tor-more"]').text()).toContain('Load more')
    expect(w.find('.tor-more-spin').exists()).toBe(true)
    expect(w.get('[data-testid="tor-more"]').attributes('aria-busy')).toBe('true')
  })

  it('error: "Did not load." + the reason + an inline Retry that emits', async () => {
    const w = mount(TorLoadMore, { props: { shown: 120, total: 4812, error: 'Connection lost.' } })
    expect(w.text()).toContain('Did not load. Connection lost.')
    expect(w.text()).toContain('Retry')
    await w.get('[data-testid="tor-more-retry"]').trigger('click')
    expect(w.emitted('retry')).toHaveLength(1)
  })

  it('done: the footer is gone', () => {
    const w = mount(TorLoadMore, { props: { shown: 4812, total: 4812 } })
    expect(w.find('[data-testid="tor-more"]').exists()).toBe(false)
  })

  it('clicking Load more emits load-more', async () => {
    const w = mount(TorLoadMore, { props: { shown: 120, total: 4812 } })
    await w.get('[data-testid="tor-more"]').trigger('click')
    expect(w.emitted('load-more')).toHaveLength(1)
  })
})

describe('TorMetaLine', () => {
  it('separators only BETWEEN present items (the dangling-dot bug is impossible)', () => {
    const w = mount(TorMetaLine, { props: { items: ['api', 12, '2m ago'] } })
    expect(w.findAll('.tor-meta-item')).toHaveLength(3)
    expect(w.findAll('.tor-meta-sep')).toHaveLength(2)
    expect(w.text()).toBe('api·12·2m ago')
  })

  it('false/null/undefined/empty drop; one item renders with NO separator', () => {
    const w = mount(TorMetaLine, { props: { items: [false, 'api', null, 12, undefined, '', '2m ago'] } })
    expect(w.findAll('.tor-meta-item')).toHaveLength(3)
    expect(w.findAll('.tor-meta-sep')).toHaveLength(2)
  })

  it('all-absent renders nothing at all', () => {
    const w = mount(TorMetaLine, { props: { items: [null, undefined, false, ''] } })
    expect(w.find('[data-testid="tor-meta"]').exists()).toBe(false)
    expect(w.text()).toBe('')
  })
})

describe('announce (the shared live region helper)', () => {
  it('replaces the node so identical consecutive messages both fire', () => {
    announce('Copied')
    announce('Copied')
    const live = document.getElementById('tor-live')!
    expect(live.textContent).toBe('Copied')
    expect(live.childNodes).toHaveLength(1)
  })
})
