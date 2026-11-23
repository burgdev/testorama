/**
 * TorLiveDot spec (add-design-system S-L, §8.5): the ONE dot and its
 * connection states — spring pulse (the shared carrier) only when
 * live, muted static marks for connecting/reconnecting/polling,
 * nothing at idle. The reduced-motion word is carried in the DOM.
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'

describe('TorLiveDot', () => {
  it('idle renders NOTHING (no connection owned)', () => {
    const w = mount(TorLiveDot, { props: { state: 'idle' } })
    expect(w.find('[data-testid="tor-live-dot"]').exists()).toBe(false)
    // the v-if false root leaves a single comment placeholder
    expect(w.html()).not.toContain('tor-livedot')
  })

  it('live: the shared ambient carrier (spring pulse) + the Live label', () => {
    const w = mount(TorLiveDot, { props: { state: 'live' } })
    const root = w.get('[data-testid="tor-live-dot"]')
    expect(root.attributes('data-state')).toBe('live')
    expect(root.attributes('role')).toBe('img')
    expect(root.attributes('aria-label')).toBe('Live')
    expect(root.attributes('title')).toBe('Live')
    // the pulse rides base.css's .tor-live-dot carrier — no private keyframe
    expect(w.get('.tor-livedot-dot').classes()).toContain('tor-live-dot')
  })

  it('connecting: a MUTED STATIC dot (no pulse, no promise)', () => {
    const w = mount(TorLiveDot, { props: { state: 'connecting' } })
    const dot = w.get('.tor-livedot-dot')
    expect(dot.classes()).not.toContain('tor-live-dot')
    expect(dot.classes()).toContain('is-muted')
    expect(w.get('[data-testid="tor-live-dot"]').attributes('aria-label')).toBe('Connecting live updates')
  })

  it('reconnecting and polling share the §8.5 sentence: "Live updates paused, retrying"', () => {
    for (const state of ['reconnecting', 'polling'] as const) {
      const w = mount(TorLiveDot, { props: { state } })
      const root = w.get('[data-testid="tor-live-dot"]')
      expect(root.attributes('data-state')).toBe(state)
      expect(root.attributes('aria-label')).toBe('Live updates paused, retrying')
      expect(w.get('.tor-livedot-dot').classes()).toContain('is-muted')
    }
  })

  it('the state word rides in the DOM for reduced motion (live / paused)', () => {
    const a = mount(TorLiveDot, { props: { state: 'live' } })
    expect(a.get('.tor-livedot-word').text()).toBe('live')
    const b = mount(TorLiveDot, { props: { state: 'polling' } })
    expect(b.get('.tor-livedot-word').text()).toBe('paused')
  })

  it('a label override wins (a host naming its surface)', () => {
    const w = mount(TorLiveDot, { props: { state: 'live', label: 'Board live' } })
    expect(w.get('[data-testid="tor-live-dot"]').attributes('aria-label')).toBe('Board live')
  })

  it('a testid override wins', () => {
    const w = mount(TorLiveDot, { props: { state: 'live', testid: 'runs-live-dot' } })
    expect(w.find('[data-testid="runs-live-dot"]').exists()).toBe(true)
    expect(w.find('[data-testid="tor-live-dot"]').exists()).toBe(false)
  })

  it('no scoped keyframes: the pulse is base.css\'s alone (L12)', () => {
    const w = mount(TorLiveDot, { props: { state: 'live' } })
    const styles = [...document.querySelectorAll('style')].map((s) => s.textContent ?? '').join('\n')
    w.unmount()
    expect(styles).not.toContain('@keyframes')
  })
})
