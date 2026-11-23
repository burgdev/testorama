/**
 * RefreshStaleNote states (add-design-system S-L, §8.5): the inline
 * strip's three sentences — `failed` (the original copy, unchanged
 * for its three existing consumers), `reconnecting` ("Live updates
 * paused, retrying", the quiet neutral variant) and `conflict` (L.5,
 * the unsaved-edit banner: "This defect changed while you were
 * editing. Reload · Keep editing").
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'

const SUBJECT = 'testrun list'

describe('RefreshStaleNote (three states)', () => {
  it('failed (the default): the original copy + Retry, byte-identical contract for the existing consumers', async () => {
    const w = mount(RefreshStaleNote, { props: { subject: SUBJECT, reason: 'socket hang up' } })
    expect(w.get('[data-testid="stale-note"]').attributes('data-variant')).toBe('failed')
    expect(w.get('.stale-note-text').text()).toBe(
      'Could not refresh testrun list: socket hang up. Showing the last loaded data.',
    )
    expect(w.get('[data-testid="stale-note-retry"]').text()).toContain('Retry')
    await w.get('[data-testid="stale-note-retry"]').trigger('click')
    expect(w.emitted('retry')).toHaveLength(1)
    expect(w.emitted('reload')).toBeUndefined()
  })

  it('the failed variant keeps role=status (polite — never an assertive interrupt)', () => {
    const w = mount(RefreshStaleNote, { props: { subject: SUBJECT, reason: 'x' } })
    expect(w.get('[data-testid="stale-note"]').attributes('role')).toBe('status')
  })

  it('reconnecting: "Live updates paused, retrying" + the stale-data hint + Refresh now', async () => {
    const w = mount(RefreshStaleNote, { props: { variant: 'reconnecting', subject: SUBJECT } })
    expect(w.get('[data-testid="stale-note"]').attributes('data-variant')).toBe('reconnecting')
    expect(w.get('.stale-note-text').text()).toBe(
      'Live updates paused, retrying. Showing the last loaded data.',
    )
    const btn = w.get('[data-testid="stale-note-retry"]')
    expect(btn.text()).toContain('Refresh now')
    await btn.trigger('click')
    expect(w.emitted('retry')).toHaveLength(1)
    // the quiet variant carries the NEUTRAL border (an interruption is
    // expected, not an error — the warning tint stays reserved)
    expect(w.get('[data-testid="stale-note"]').classes()).toContain('quiet')
  })

  it('conflict (L.5): "This defect changed while you were editing" + Reload · Keep editing', async () => {
    const w = mount(RefreshStaleNote, { props: { variant: 'conflict', subject: 'defect' } })
    expect(w.get('.stale-note-text').text()).toContain('This defect changed while you were editing.')
    expect(w.get('.stale-note-text').text()).toContain('Your edits are kept until you choose.')
    const reload = w.get('[data-testid="stale-note-reload"]')
    const keep = w.get('[data-testid="stale-note-keep-editing"]')
    expect(reload.text()).toBe('Reload')
    expect(keep.text()).toBe('Keep editing')
    await reload.trigger('click')
    await keep.trigger('click')
    expect(w.emitted('reload')).toHaveLength(1)
    expect(w.emitted('keep-editing')).toHaveLength(1)
    // the conflict pair replaces the retry button entirely
    expect(w.find('[data-testid="stale-note-retry"]').exists()).toBe(false)
  })

  it('the conflict variant is polite too (the banner sits where the user is working)', () => {
    const w = mount(RefreshStaleNote, { props: { variant: 'conflict', subject: 'defect' } })
    expect(w.get('[data-testid="stale-note"]').attributes('role')).toBe('status')
    expect(w.get('[data-testid="stale-note"]').classes()).not.toContain('quiet')
  })
})
