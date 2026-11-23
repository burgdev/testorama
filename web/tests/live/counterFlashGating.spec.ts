/**
 * TorCounterBar flash gating (add-design-system S-L, §6.2/§8.5): the
 * counts pulse on CHANGE ONLY — never on first paint. A row mounting
 * with a stale nonzero live sequence stays quiet; every value after
 * mount flashes (the keyed remount replays consecutive changes).
 */
import { describe, expect, it } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import TorCounterBar from '@/components/ui/TorCounterBar.vue'

const COUNTS = { total: 10, passed: 7, failed: 2, broken: 1, skipped: 0, unknown: 0, flaky: 0 }

/** the flashing span (keyed on the flash prop) */
function nums(w: VueWrapper<InstanceType<typeof TorCounterBar>>) {
  return w.get('.nums')
}

describe('TorCounterBar flash on change only (never first paint)', () => {
  it('mounts QUIET at flash 0 (first paint never pulses)', () => {
    const w = mount(TorCounterBar, { props: { counts: COUNTS, flash: 0 } })
    expect(nums(w).classes()).not.toContain('flash')
  })

  it('mounts QUIET even with a STALE nonzero sequence (a remount mid-burst is not a change)', () => {
    const w = mount(TorCounterBar, { props: { counts: COUNTS, flash: 7 } })
    expect(nums(w).classes()).not.toContain('flash')
    // …and the row still pulses on the NEXT change
    return w.setProps({ flash: 8 } as never).then(() => {
      expect(nums(w).classes()).toContain('flash')
    })
  })

  it('a real change after mount flashes', async () => {
    const w = mount(TorCounterBar, { props: { counts: COUNTS, flash: 0 } })
    await w.setProps({ flash: 1 } as never)
    expect(nums(w).classes()).toContain('flash')
  })

  it('consecutive changes REPLAY the pulse (the keyed remount)', async () => {
    const w = mount(TorCounterBar, { props: { counts: COUNTS, flash: 1 } })
    await w.setProps({ flash: 2 } as never)
    expect(nums(w).classes()).toContain('flash')
    const el1 = nums(w).element
    await w.setProps({ flash: 3 } as never)
    const el2 = nums(w).element
    expect(el2).not.toBe(el1) // keyed: a fresh node so the animation restarts
    expect(nums(w).classes()).toContain('flash')
  })

  it('fresh counts alone never flash (a new page of data is not motion)', async () => {
    const w = mount(TorCounterBar, { props: { counts: COUNTS, flash: 0 } })
    await w.setProps({ counts: { ...COUNTS, failed: 3 } } as never)
    expect(nums(w).classes()).not.toContain('flash')
  })
})
