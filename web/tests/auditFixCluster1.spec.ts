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
import { readFileSync } from 'node:fs'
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
    expect(css).toMatch(/@media \(max-width:\s*640px\)\s*{[^}]*\.n-popover\.new-dash-pop\s*{[^}]*width:\s*92vw/s)
    expect(css).toMatch(/width:\s*300px/)
  })

  it('the start-from select menu: content-sized (floor 240, ceiling 90vw), consistent-menu-width off', () => {
    const css = src('src/components/dashboards/DashboardNewPopover.vue')
    expect(css).toContain(':consistent-menu-width="false"')
    expect(css).toMatch(/\.tor-ndstart-menu\s*{[^}]*min-width:\s*240px;[^}]*max-width:\s*90vw/s)
  })
})

describe('S-C5 — the coarse-pointer floor (44px on the element\'s own box)', () => {
  it('base.css carries the floor: the :is() groups at the 44px min-height/min-width under (pointer: coarse)', () => {
    const css = src('src/styles/base.css')
    const block = css.slice(css.indexOf('@media (pointer: coarse)'))
    expect(block).toContain("input:not([type='checkbox']):not([type='radio'])")
    expect(block).toMatch(/:is\(button, summary, select, textarea, a\[href\]/)
    expect(block).toMatch(/\[role='option'\],\s*\[role='combobox'\]\)\s*{\s*min-height:\s*44px;\s*min-width:\s*44px;/s)
    // the native checks scale (padding is ignored at appearance:auto)
    expect(block).toMatch(/:is\(input\[type='checkbox'\], input\[type='radio'\]\)\s*{\s*width:\s*44px;\s*height:\s*44px;/s)
  })

  it('the inline-link lifts: the measured inline families became inline-block (the floor can size block boxes)', () => {
    expect(src('src/components/dashboards/WidgetRenderer.vue')).toMatch(/\.wrunlinks a\s*{[^}]*display:\s*inline-block/s)
    expect(src('src/components/report/RunOverviewView.vue')).toMatch(/\.trend-runlinks a\s*{[^}]*display:\s*inline-block/s)
    expect(src('src/views/SettingsView.vue')).toMatch(/\.about dd a\s*{[^}]*display:\s*inline-block/s)
    expect(src('src/views/TestRunReportView.vue')).toMatch(/\.rp-build\s*{[^}]*display:\s*inline-block/s)
    expect(src('src/components/preferences/MyTokens.vue')).toMatch(/\.mcp-hint a\s*{[^}]*display:\s*inline-block/s)
  })
})
