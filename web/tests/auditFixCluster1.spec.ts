/**
 * auditFixCluster1 (openspec fix-audit-cluster-1, task 7): the
 * standing suite's UNIT pin for the audit's first fix cluster — the
 * landed laws of S-C2/S-C4/S-C5 pinned as SOURCE (the house
 * designSystemLaw pattern: vitest scans, no plugin code; the MEASURED
 * side lives in the journey tier's audit-cells.e2e.ts and the sweep's
 * own manifest).
 *
 * These are POSITIVE pins (the rule must EXIST and keep its grammar),
 * not ratchets: deleting or mutating a landed law fails here even
 * though nothing "new" was added. Each pin cites its finding id.
 */
import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

const src = (p: string) => readFileSync(join(import.meta.dirname, '..', p), 'utf8')

describe('S-C2 — the overflow uniformity (the 390 cells never scroll sideways)', () => {
  it('TracebackView: the message island shrinks inside the toggle button (the pre scrolls itself)', () => {
    const css = src('src/components/report/TracebackView.vue')
    expect(css).toContain('.tbv-message-btn :deep(.preact-island)')
    expect(css).toMatch(/\.tbv-message-btn :deep\(\.preact-island\)\s*{\s*min-width:\s*0/)
  })

  it('ReportCompareView: both head texts shrink (min-width 0), each keeping its ellipsis', () => {
    const css = src('src/views/ReportCompareView.vue')
    expect(css).toMatch(/\.cmp-title\s*{[^}]*min-width:\s*0[^}]*text-overflow:\s*ellipsis/s)
    expect(css).toMatch(/\.cmp-note\s*{[^}]*min-width:\s*0/s)
  })
})

describe('S-C4 — the panel width laws (the two grammars of the width-law ruling)', () => {
  it('the dashboard switcher menu: content-sized, the 240px floor + the 90vw ceiling (max-width, the clamp that renders)', () => {
    const css = src('src/App.vue')
    expect(css).toMatch(/\.tor-dswitch-menu\s*{[^}]*min-width:\s*240px;[^}]*max-width:\s*90vw/s)
    // the NSelect drops the trigger-width copy
    expect(css).toContain(':consistent-menu-width="false"')
  })

  it('the project switcher menu: the class-route clamp (S-C1\'s fix shape — the menuProps width key never rendered)', () => {
    const css = src('src/App.vue')
    expect(css).toMatch(/\.tor-switcher-menu\s*{[^}]*min-width:\s*240px;[^}]*max-width:\s*90vw/s)
    // the mobile cap (vueuc's select follower has no horizontal shift)
    expect(css).toMatch(/@media \(max-width:\s*640px\)\s*{[^}]*\.tor-switcher-menu\s*{[^}]*max-width:\s*min\(300px,\s*calc\(100vw - 90px\)\)/s)
  })

  it('the new-dashboard popover: the ≥90vw form-panel law at the ≤640 tier, 300px density above it', () => {
    const css = src('src/components/dashboards/DashboardNewPopover.vue')
    // fix-a11y-floors-and-popovers: the popover rides TorPopover, whose .tor-pop
    // is the panel's box (12px padding + 1px border a side); the law rides the
    // form's own width — the PANEL is the 92vw below 640 (the form is that less
    // the card's chrome), the 300px density above it (the raw Naive popover's
    // 92vw rule is gone)
    //
    // fix-journey-preexisting-reds (D-A): THE TIER IS ITS OWN RULE. The L38
    // migration wrote ONE rule, min(300px, calc(92vw - 26px)), and this pin
    // asserted its text — but a min() of the two widths is the desktop width
    // on every phone wider than 354px, so the panel measured 83.6vw at 390
    // while this pin read green (a red on a leg hid a red on the law). Two
    // rules now: the form's 300px, and the tier's own media block setting the
    // form to the 92vw less the card's chrome (the token's 12px twice and the
    // 1px border twice). The mutants both red here: the inverted min() restored
    // (m2a) and the tier's media dropped (m2b). The measured side is the
    // journey cell (audit-cells' popover cell).
    expect(css).toMatch(/\.new-pop\s*{[^}]*width:\s*300px/s)
    expect(css).toMatch(/@media \(max-width:\s*640px\)\s*{[^}]*\.new-pop\s*{[^}]*width:\s*calc\(92vw - 2 \* var\(--tor-space-3\) - 2px\)/s)
    expect(css).not.toMatch(/min\(300px,\s*calc\(92vw/)
    // the migration's raw 26px (the card's chrome written as a literal) is
    // gone: the padding is the token's, the border the 1px
    expect(css).not.toMatch(/26px/)
    expect(css).not.toMatch(/\.n-popover\.new-dash-pop/)
  })

  it('the start-from select menu: content-sized (floor 240, ceiling 90vw), consistent-menu-width off', () => {
    const css = src('src/components/dashboards/DashboardNewPopover.vue')
    expect(css).toContain(':consistent-menu-width="false"')
    expect(css).toMatch(/\.tor-ndstart-menu\s*{[^}]*min-width:\s*240px;[^}]*max-width:\s*90vw/s)
  })
})

describe('S-C5 — the coarse-pointer floor (44px on the element\'s own box)', () => {
  it('base.css carries the floor: FIELDS and LIST ROWS at 44px min-height under (pointer: coarse) — the button family takes the .tor-hit inset instead', () => {
    // fix-mobile-report-regressions task 0: the blanket own-box floor
    // doubled every inline control at 390 (the 44px slab leak); the
    // button family extends its HIT area, never its box
    const css = src('src/styles/base.css')
    const block = css.slice(css.indexOf('@media (pointer: coarse)'))
    expect(block).toContain("input:not([type='checkbox']):not([type='radio'])")
    expect(block).toMatch(/:is\(input:not\(\[type='checkbox'\]\):not\(\[type='radio'\]\), select, textarea, \[role='combobox'\]/)
    expect(block).toMatch(/\[role='option'\]\)\s*{\s*min-height:\s*44px;\s*}/s)
    expect(block).not.toMatch(/:is\(button, /)
    expect(css).toMatch(/\.tor-hit::before\s*{[^}]*inset:\s*calc\(50% - 22px\) 0/s)
    // fix round (P1-1): checkboxes/radios and the Naive select keep a
    // COMPACT painted box — the 44px floor is the HIT area (.tor-hit
    // label / the select's ::before), never the box
    expect(block).not.toMatch(/input\[type='checkbox'\][^{]*{[^}]*width:\s*44px/s)
    expect(block).not.toMatch(/\.n-base-selection\s*{[^}]*min-height:\s*44px/s)
    expect(block).toMatch(/\.n-base-selection::before\s*{[^}]*inset:\s*calc\(50% - 22px\) 0/s)
  })

  it('THE HIT GUARANTEE: every checkbox/radio input sits inside a label that wears tor-hit (the 44px hit rides the label)', () => {
    const files = readdirSync(join(import.meta.dirname, '..', 'src'), { recursive: true, encoding: 'utf8' })
      .filter((f) => f.endsWith('.vue'))
    const strays: string[] = []
    for (const f of files) {
      const text = readFileSync(join(import.meta.dirname, '..', 'src', f), 'utf8')
      for (const m of text.matchAll(/<input\b(?:(?!>)[\s\S])*?type="(?:checkbox|radio)"/g)) {
        const at = m.index ?? 0
        const open = text.lastIndexOf('<label', at)
        const close = text.lastIndexOf('</label>', at)
        const tag = open === -1 || close > open ? '' : text.slice(open, text.indexOf('>', open) + 1)
        if (!/\btor-hit\b/.test(tag)) strays.push(`${f}:${text.slice(0, at).split('\n').length}`)
      }
    }
    expect(strays).toEqual([])
  })

  it('the inline-link lifts: the measured inline families became inline-block (the floor can size block boxes)', () => {
    expect(src('src/components/dashboards/WidgetRenderer.vue')).toMatch(/\.wrunlinks a\s*{[^}]*display:\s*inline-block/s)
    expect(src('src/components/report/RunOverviewView.vue')).toMatch(/\.trend-runlinks a\s*{[^}]*display:\s*inline-block/s)
    expect(src('src/views/SettingsView.vue')).toMatch(/\.about dd a\s*{[^}]*display:\s*inline-block/s)
    // re-homed (add-project-git-link): .rp-commit shares the build chip's rule
    expect(src('src/views/TestRunReportView.vue')).toMatch(/\.rp-build,\s*\.rp-commit\s*{[^}]*display:\s*inline-block/s)
    expect(src('src/components/preferences/MyTokens.vue')).toMatch(/\.mcp-hint a\s*{[^}]*display:\s*inline-block/s)
  })

  it('the filter bar takes the icon-only floor: TorFilter.vue carries the coarse rule for its add and its three actions (fix-journey-preexisting-reds, D-B)', () => {
    // THE ICON-ONLY RULE IS GENERAL (STYLEGUIDE "A11y floors"; design-system
    // "The coarse-pointer floor reaches the named sites"): a trigger with no
    // visible text stands 44 wide under (pointer: coarse) with its height
    // kept, on any surface. The filter bar's + and its Save / Expand / Help
    // wear .tor-hit, whose band reaches up and down only — never sideways
    // into an adjacent inline target — so without the rule they hit 24x44 on
    // a phone. TorToolbarMore.vue's shape for the same rule: the box takes
    // the width, a fine pointer is untouched (the rule sits under the media).
    // Both mutants red here: the rule dropped (m3a) and min-width written
    // min-height (m3b: the box would grow tall, never wide). The measured
    // side is the journey sweep (audit-cells' coarse-floor cell) and the
    // visual cell's row (coarseFloor.vis.ts).
    const css = src('src/components/filter/TorFilter.vue')
    const at = css.indexOf('@media (pointer: coarse)')
    expect(at, 'TorFilter.vue carries a (pointer: coarse) block').toBeGreaterThan(0)
    expect(css.slice(at)).toMatch(/\.tok\.add,\s*\.torf-action\s*{\s*min-width:\s*44px;\s*}/)
  })
})
