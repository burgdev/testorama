/**
 * B0R2-02 + B0R2-03 (overhaul-grouping tasks 6-7, the Block-0 round-2
 * musts in this zone), pinned structurally; the live pixel truth rides
 * the lane sweep (.lane-sweep.mjs).
 *
 * B0R2-02 (the fade-direction inversion): at scroll-0 the tables showed
 * NO right-edge fade — the mask keyed the right edge but revealed the
 * pane's OWN background color under the rows, so the sampled pixels
 * stayed flat to the border. The fix: the RIGHT-edge overlay
 * (::after on the wrap, painted OVER the scrolled content) keyed to
 * data-fade. This spec pins that every scroll table SHIPS the overlay
 * rule and retired the mask.
 *
 * B0R2-03 (the one-height law): a ~40px empty band sat above the
 * filter input on every filterable route at compact — the block-layout
 * TorFilter reserved its empty token lane. The fix: the lane renders
 * NOTHING when the bar holds no chips. This spec pins the v-if.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'

const read = (p: string) => readFileSync(`${import.meta.dirname}/../src/${p}`, 'utf8')

const SCROLL_TABLES = [
  'components/TestRunTable.vue',
  'views/CasesView.vue',
  'views/StorageView.vue',
  'components/milestones/MilestonesTable.vue',
]

describe('B0R2-02: the visible right-edge fade on every scroll table', () => {
  for (const file of SCROLL_TABLES) {
    it(`${file}: the overlay ships, keyed to data-fade, inside the narrow media block`, () => {
      const css = read(file)
      // the overlay rule exists, painted OVER content (gradient into the
      // pane color), pointer-transparent
      expect(css).toMatch(/\[data-fade='right'\]::after/)
      expect(css).toMatch(/linear-gradient\(to right, transparent, var\(--color-bg-canvas\)\)/)
      expect(css).toMatch(/pointer-events: none/)
      // ...inside the narrow tier (the scroll posture)
      const media = css.slice(css.indexOf('@media (max-width: 1023px)'))
      expect(media).toMatch(/\[data-fade='right'\]::after/)
      // the invisible mask is RETIRED on these tables (its same-color
      // trap was the defect)
      expect(css).not.toMatch(/\.tscroll\[data-scroll='start'\][^}]*mask-image/)
      // the wrap binds the fade state (Vue side)
      expect(css).toMatch(/:data-fade=/)
    })
  }
})

describe('B0R2-03: the one-height law (no empty chip band at rest)', () => {
  it('the block-layout TorFilter renders NO token lane when the bar is empty', () => {
    const sfc = read('components/filter/TorFilter.vue')
    // the v-if: bar layout keeps the lane (fit() measures it); a block
    // bar with zero chips renders nothing — no reserved band
    expect(sfc).toMatch(/v-if="layout === 'bar' \|\| editing \|\| items\.items\.length"/)
  })
})
