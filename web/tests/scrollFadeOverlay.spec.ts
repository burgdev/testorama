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
 *
 * THE PAGE ANATOMY (openspec add-ui-page-anatomy, lane A1, task 2.A1):
 * Test runs, the List master, LEFT the scroll-fade family: below 1024
 * its table is two-line TorListRow rows (D4 / R-U6), its right-edge
 * overlay, its pinned identity column and the scroll-fade composable
 * are retired; the spec pins the retirement. Milestones (lane A1b) left
 * it by the same law in the same wave; Storage (F) keeps the overlay
 * until its lane, which removes its entry here in its own commit (the
 * straddler's one owner at a time: A1 took Test runs and Milestones
 * out of the list by their causes, A1b edited no line here).
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'

const read = (p: string) => readFileSync(`${import.meta.dirname}/../src/${p}`, 'utf8')

const SCROLL_TABLES = [
  'views/StorageView.vue',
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

describe('B0R2-02 retired on the List master (add-ui-page-anatomy task 2.A1): Test runs no longer scrolls a table below 1024', () => {
  it('components/TestRunTable.vue ships no overlay, no mask and no pinned column: the narrow tier is two-line rows', () => {
    const css = read('components/TestRunTable.vue')
    expect(css).not.toMatch(/\[data-fade='right'\]::after/)
    expect(css).not.toMatch(/linear-gradient\(to right, transparent, var\(--color-bg-canvas\)\)/)
    expect(css).not.toMatch(/:data-fade=/)
    expect(css).not.toMatch(/mask-image/)
    expect(css).not.toMatch(/\.pin\b/)
    expect(css).not.toMatch(/useScrollFades/)
    // the wide tier keeps the semantic table and its wrap scroller (the
    // law holds from 1024 up, where seven nowrap columns may overflow)
    expect(css).toMatch(/data-testid="testrun-table"/)
    expect(css).toMatch(/\.tablewrap\s*\{[^}]*overflow-x: auto/)
    // the narrow tier's rows are the primitive's two-line form
    expect(css).toMatch(/RunListRow/)
    expect(css).toMatch(/as="tr"/)
  })

  it('components/milestones/MilestonesTable.vue ships no overlay, no mask and no pinned column either (lane A1b, the same wave): the narrow tier is two-line rows', () => {
    const css = read('components/milestones/MilestonesTable.vue')
    expect(css).not.toMatch(/\[data-fade='right'\]::after/)
    expect(css).not.toMatch(/linear-gradient\(to right, transparent, var\(--color-bg-canvas\)\)/)
    expect(css).not.toMatch(/:data-fade=/)
    expect(css).not.toMatch(/mask-image/)
    expect(css).not.toMatch(/\.pin\b/)
    expect(css).not.toMatch(/useScrollFades/)
    // the narrow tier's rows are the primitive's two-line form (A1b's
    // table mounts TorListRow directly: no RunListRow wrapper)
    expect(css).toMatch(/TorListRow/)
  })
})
