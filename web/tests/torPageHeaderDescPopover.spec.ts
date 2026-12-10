/**
 * THE PAGE HEADER's DESCRIPTION POPOVER PASSES THE ENGINE's SHIFT AND CAPS
 * ITS CONTENT, UNGATED (openspec fix-phone-tier-report-and-picker-defects,
 * item 5 / design 5; the design-system mobile panel widths law's edge
 * clause: "a host whose anchor can sit near a side edge SHALL pass the
 * popover engine's `shiftIntoView`; a panel whose content is as wide as the
 * viewport SHALL first be capped by its host to a width grammar, for the
 * shift alone moves the overhang to the other edge").
 *
 * THE FINDING (measured on the tip, cont/item5-audit-panels): the Milestones
 * page's description popover read [-12, 378] at 390, both themes — 390 wide,
 * as wide as the viewport, 12px past the LEFT edge; emulated, the shift
 * alone moved it to [8, 398], past the RIGHT edge, the document widened to
 * 398. THE RULING: the host caps the panel's content to the CARD GRAMMAR
 * (`min(60ch, calc(92vw - 26px))`: the New-dashboard form's own arithmetic,
 * the card's padding twice and its border twice named in tokens) and passes
 * the shift ([19, 378] after: 358.8 wide = 92vw, no shift needed, the page
 * 390). THE CAP IS UNGATED (fix round 1, the UI review's F1): the landed
 * copy stood under a second `@media (max-width: 640px)` line, which broke
 * the primitive's standing pin (tests/ui/torPageHeader.spec.ts: the house
 * line only); the cap is the NARROWER of the two widths wherever the
 * landed pair applied it (the measure, 480px = 60ch at the popover's text
 * size, sits under the 562.8 the cap reaches at the 640 line; the cap
 * crosses the measure at 550), so the min() rides the base rule and
 * computes the same box at every width — and no pixel moves (measured
 * with long content at 390, 615, 616, 640 and 1440: identical).
 *
 * jsdom lays nothing out (the header's `descCut` never fires without
 * widths), so the cells read the SOURCE through the house reader's shape:
 * the host's TorPopover tag carries the prop; the base rule carries the cap
 * and the file keeps the house's one line; the cap evaluates to at least
 * 90vw at 390 (92vw landed) and equals the landed gated pair's box at the
 * crossover and above. The journey (audit-phone-panels.e2e.ts) reads the
 * panel's box on the page.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

const src = readFileSync(resolve(process.cwd(), 'src/components/ui/TorPageHeader.vue'), 'utf8')
const css = [...src.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]!).join('\n')

describe('the description popover: the host passes the shift and caps its content, ungated (source cells)', () => {
  it('the host\'s TorPopover carries shift-into-view', () => {
    const tag = /<TorPopover\b[^>]*>/.exec(src)?.[0] ?? ''
    expect(tag, 'the header mounts a TorPopover for the description').toContain('label="Description"')
    expect(tag).toMatch(/\bshift-into-view\b/)
  })

  it('the BASE rule carries the cap, UNGATED, to the card grammar less the card\'s chrome, spelled in tokens; the file keeps the house\'s one line (no 640 line: the primitive\'s standing pin)', () => {
    // the primitive's own law (tests/ui/torPageHeader.spec.ts reads the same): the house line only
    const medias = [...css.matchAll(/@media\s*\([^)]*\)/g)].map((m) => m[0])
    expect(medias, 'no second media line: the cap rides no tier').toEqual(['@media (max-width: 1023px)'])
    // the base rule: ONE rule for the content, standing at the sheet's top level (brace depth 0)
    const rules = [...css.matchAll(/\.tor-page-header-desc-full\s*\{([^}]*)\}/g)]
    expect(rules.length, 'one rule for the content: the base rule').toBe(1)
    const before = css.slice(0, rules[0]!.index)
    const depth = (before.match(/\{/g) ?? []).length - (before.match(/\}/g) ?? []).length
    expect(depth, 'the rule stands outside every wall (brace depth 0 at its selector)').toBe(0)
    const body = rules[0]![1]!
    // the New-dashboard form's own arithmetic: 92vw less the card's padding twice and its border twice
    expect(body).toMatch(/max-width:\s*min\(60ch,\s*calc\(92vw - 2 \* var\(--tor-space-3\) - 2px\)\)/)
    expect(body).not.toMatch(/max-width:\s*60ch\s*;/)
  })

  it('the cap evaluates to at least 90vw at 390 (92vw landed) and to the LANDED pair\'s box at EVERY width: the measure sits under the cap\'s value at the 640 line', () => {
    const space3 = 12 // tokens.css: --tor-space-3
    const measure = 480 // 60ch at the popover's text size (8px the ch): as the box reads with long content, 615 to 1440
    const chrome = 2 * space3 + 2
    const cap = (vw: number): number => 0.92 * vw - chrome
    const ungated = (vw: number): number => Math.min(measure, cap(vw)) + chrome
    const landedPair = (vw: number): number => (vw <= 640 ? Math.min(measure, cap(vw)) : measure) + chrome
    // the equivalence's one condition: wherever the landed pair gated no cap (above the line) the cap is already the wider one
    expect(measure).toBeLessThanOrEqual(cap(640))
    expect(measure).toBe(480)
    expect(cap(640)).toBeCloseTo(562.8, 1)
    // at 390: 92vw, inside the gutter
    expect(ungated(390) / 390).toBeGreaterThanOrEqual(0.9)
    expect(Math.round(ungated(390) * 10) / 10).toBe(358.8)
    expect(ungated(390)).toBeLessThanOrEqual(390 - 2 * 8)
    // the same box as the landed gated pair at the crossover (550: the cap crosses the measure there), on both sides of it, at the 640 line and at wide
    expect(cap(549)).toBeLessThan(measure)
    expect(cap(551)).toBeGreaterThan(measure)
    for (const vw of [320, 390, 549, 550, 551, 615, 616, 639, 640, 641, 820, 1024, 1440]) {
      expect(Math.round(ungated(vw) * 100) / 100, `${vw}px: the ungated cap equals the landed gated pair`).toBe(Math.round(landedPair(vw) * 100) / 100)
    }
    // the live reads of the fix round's probe (fix1/F1-box-probe-forced.log): the panel 506 from 615 up (the measure + the chrome), 358.8 at 390
    expect(ungated(615)).toBe(506)
    expect(ungated(640)).toBe(506)
    expect(ungated(1440)).toBe(506)
  })
})
