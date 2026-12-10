/**
 * THE PAGE HEADER's DESCRIPTION POPOVER PASSES THE ENGINE's SHIFT AND CAPS
 * ITS CONTENT AT THE PHONE TIER (openspec fix-phone-tier-report-and-picker-
 * defects, item 5 / design 5; the design-system mobile panel widths law's
 * edge clause: "a host whose anchor can sit near a side edge SHALL pass the
 * popover engine's `shiftIntoView`; a panel whose content is as wide as the
 * viewport SHALL first be capped by its host to a width grammar, for the
 * shift alone moves the overhang to the other edge").
 *
 * THE FINDING (measured on the tip, cont/item5-audit-panels): the Milestones
 * page's description popover read [-12, 378] at 390, both themes — 390 wide,
 * as wide as the viewport, 12px past the LEFT edge; emulated, the shift
 * alone moved it to [8, 398], past the RIGHT edge, the document widened to
 * 398. THE RULING: the host caps the panel's content to the CARD GRAMMAR at
 * the phone tier (`min(60ch, calc(92vw - 26px))` under the 640 line: the
 * New-dashboard form's own tier rule, the card's padding twice and its border
 * twice named in tokens) and passes the shift ([19, 378] after: 358.8 wide =
 * 92vw, no shift needed, the page 390).
 *
 * jsdom lays nothing out (the header's `descCut` never fires without
 * widths), so the cells read the SOURCE through the house reader's shape: the
 * host's TorPopover tag carries the prop; the phone tier's rule stands under
 * the 640 line and evaluates to at least 90vw at 390 (92vw landed). The
 * journey (audit-phone-panels.e2e.ts) reads the panel's box on the page.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

const src = readFileSync(resolve(process.cwd(), 'src/components/ui/TorPageHeader.vue'), 'utf8')

describe('the description popover: the host passes the shift and caps its content at the phone tier (source cells)', () => {
  it('the host\'s TorPopover carries shift-into-view', () => {
    const tag = /<TorPopover\b[^>]*>/.exec(src)?.[0] ?? ''
    expect(tag, 'the header mounts a TorPopover for the description').toContain('label="Description"')
    expect(tag).toMatch(/\bshift-into-view\b/)
  })

  it('the phone tier\'s rule caps the content under the 640 line, to the card grammar less the card\'s chrome, spelled in tokens', () => {
    const css = [...src.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]!).join('\n')
    /** the wall's own body: from its opening brace to its MATCHING close (a brace count) */
    const wallBody = (at: number): string => {
      let depth = 0
      for (let i = css.indexOf('{', at); i < css.length; i++) {
        if (css[i] === '{') depth += 1
        else if (css[i] === '}') {
          depth -= 1
          if (depth === 0) return css.slice(css.indexOf('{', at) + 1, i)
        }
      }
      return ''
    }
    const wallAt = css.indexOf('@media (max-width: 640px)')
    expect(wallAt, 'a 640 line exists').toBeGreaterThanOrEqual(0)
    const wall = wallBody(wallAt)
    const rule = /\.tor-page-header-desc-full\s*\{([^}]*)\}/.exec(wall)?.[1] ?? ''
    expect(rule, 'the description content\'s cap rides the phone tier\'s wall').toContain('max-width:')
    // the New-dashboard form's own tier arithmetic: 92vw less the card's padding twice and its border twice
    expect(rule).toMatch(/max-width:\s*min\(60ch,\s*calc\(92vw - 2 \* var\(--tor-space-3\) - 2px\)\)/)
    // the one 640 line of the file: the cap is the tier's own rule (the token lint's two tier lines)
    expect((css.match(/@media[^{]*max-width:\s*640px/g) ?? []).length).toBe(1)
    // the desktop measure stands as written, at rest
    const base = /\.tor-page-header-desc-full\s*\{([^}]*)\}/.exec(css.slice(0, wallAt))?.[1] ?? ''
    expect(base).toContain('max-width: 60ch')
  })

  it('the cap evaluates to at least 90vw at 390 (92vw landed): the panel = the content + the card\'s chrome (26px), inside the gutter with room to shift', () => {
    const vw = 390
    const space3 = 12 // tokens.css: --tor-space-3
    const content = Math.min(60 * 7 /* 60ch, a generous ch */, 0.92 * vw - 2 * space3 - 2)
    const panel = content + 2 * space3 + 2
    expect(panel / vw).toBeGreaterThanOrEqual(0.9)
    expect(Math.round(panel * 10) / 10).toBe(358.8) // 92vw at 390
    // a panel that wide fits between the gutters: the shift can always bring it inside
    expect(panel).toBeLessThanOrEqual(vw - 2 * 8)
  })
})
