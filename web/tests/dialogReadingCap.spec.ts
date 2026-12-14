// AF-1 (fix-mobile-report-regressions): the 640px dialog cap hid 98px of
// the filter-help sheet. READ-ONLY reference dialogs opt into `reading`:
// the cap rises to min(80dvh, 880px) with a scroll-shadow affordance;
// forms keep 640.
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorDialog from '@/components/ui/TorDialog.vue'

const read = (p: string) => readFileSync(join(__dirname, '..', p), 'utf8')

describe('TorDialog reading mode', () => {
  it('the panel wears tor-dlg-reading only when asked', () => {
    document.body.innerHTML = ''
    for (const [reading, expected] of [[true, true], [false, false]] as const) {
      const w = mount(TorDialog, { props: { open: true, title: 'T', reading }, slots: { default: 'x' }, attachTo: document.body })
      expect(!!document.body.querySelector('.tor-dlg-reading')).toBe(expected)
      w.unmount()
      document.body.innerHTML = ''
    }
  })

  it('the cap is 80dvh/880 for reading, 640 for forms, with the scroll-shadow pair', () => {
    const css = read('src/components/ui/TorDialog.vue')
    expect(css).toContain('max-height: min(640px, calc(100dvh - var(--tor-space-8)))')
    expect(css).toMatch(/\.tor-dlg-reading\s*{\s*max-height:\s*min\(80dvh, 880px\)/)
    expect(css).toContain('no-repeat local')
    expect(css).toContain('no-repeat scroll')
  })

  it('the help dialogs are the reading ones', () => {
    expect(read('src/components/FilterHelpDialog.vue')).toContain('<TorDialog transient reading')
    expect(read('src/components/defects/KeyboardHelp.vue')).toContain('<TorDialog transient reading')
  })
})
