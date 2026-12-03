/**
 * auditFixCluster3 (openspec fix-audit-cluster-3, task 9): the
 * standing suite's pin for the audit's third fix cluster — the
 * sonnet loop's confirmed class, pinned as SOURCE + UNIT (the house
 * auditFixCluster1 pattern: vitest scans the .vue sources for the
 * landed law's grammar; the chart builders are exercised directly).
 * The MEASURED side lives in the sweep's manifest + the composites.
 *
 * POSITIVE pins (the rule must EXIST), not ratchets — deleting or
 * mutating a landed law fails here. Each pin cites its finding id
 * (SONNET-FINDINGS-WAVE1-REVERIFIED.md).
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { countsBarOption, TILE_MAX_H, tileBudget, verdictTrendOption } from '@/lib/dashboardCharts'

const src = (p: string) => readFileSync(join(import.meta.dirname, '..', p), 'utf8')

// ── findings 1-2: THE P0 DIALOG COLLAPSE ─────────────────────────────────

describe('the dialog body floor (findings 1-2)', () => {
  it('TorDialog: the desktop body is content-sized — flex-basis AUTO, never the collapse-to-padding 0', () => {
    const css = src('src/components/ui/TorDialog.vue')
    // the P0 mechanism: `1 1 0` in the max-height-capped (indefinite-height)
    // desktop panel left grow nothing to distribute and the body computed
    // to its 24px padding at 820/1440 (390 was fine only because compact
    // sets a definite 100dvh)
    expect(css).toMatch(/\.tor-dlg-body\s*{[^}]*flex:\s*1 1 auto;[^}]*min-height:\s*0;[^}]*overflow-y:\s*auto/s)
  })
})

// ── findings 3-4: THE EMPTY SHEETS + THE SCRIM ───────────────────────────

describe('the sheet body floor + the scrim (findings 3-4)', () => {
  it('TorSheet: the body is content-sized (flex-basis AUTO) — the bottom menu sheet never collapses to 0px', () => {
    const css = src('src/components/ui/TorSheet.vue')
    expect(css).toMatch(/\.tor-sheet-body\s*{[^}]*flex:\s*1 1 auto;[^}]*min-height:\s*0/s)
  })

  it('TorSheet: the bottom menu sheet caps at the viewport and the BODY owns the scroll (payloads ride flex-none)', () => {
    const css = src('src/components/ui/TorSheet.vue')
    expect(css).toMatch(/\.tor-sheet-menu\s*{[^}]*max-height:\s*min\(85dvh,\s*calc\(100dvh - var\(--tor-space-4\)\)\)/s)
    expect(css).toMatch(/\.tor-sheet-menu \.tor-sheet-body\s*{[^}]*overflow-y:\s*auto/s)
    expect(css).toMatch(/\.tor-sheet-menu \.tor-sheet-body > :deep\(\*\)\s*{[^}]*flex:\s*none/s)
    // the side placement's payload still fills and owns its own scroll
    expect(css).toMatch(/\.tor-sheet-side \.tor-sheet-body > :deep\(\*\)\s*{[^}]*flex:\s*1 1 0;[^}]*min-height:\s*0/s)
  })

  it('the scrim dims in BOTH themes: the light 30% pin + the dark 55% step (30% over the near-black canvas read as transparent)', () => {
    const css = src('src/components/ui/TorSheet.vue')
    const block = css.slice(css.indexOf('.n-drawer-container .n-drawer-mask'))
    expect(block).toMatch(/\.n-drawer-container \.n-drawer-mask\s*{[^}]*background:\s*rgba\(0, 0, 0, 0\.3\)/s)
    expect(css).toMatch(/:root\[data-theme='dark'\] \.n-drawer-container \.n-drawer-mask\s*{[^}]*background:\s*rgba\(0, 0, 0, 0\.55\)/s)
  })
})

// ── findings 6-7: THE POPOVER ANCHORS ────────────────────────────────────

describe('the popover anchors land on their triggers (findings 6-7)', () => {
  it('CasesView: the grouping menu is TorPopover CONTENT — the hand-rolled absolute placement stays retired', () => {
    const css = src('src/views/CasesView.vue')
    const block = css.slice(css.indexOf('.groupsel-pop {'), css.indexOf('.groupsel-pop {') + 400)
    expect(block).not.toContain('position: absolute')
    expect(block).toMatch(/display:\s*flex;\s*flex-direction:\s*column/)
  })

  it('HistoryKeyPicker: bottom-START (vueuc never demotes it — the panel lands under its own trigger at every width)', () => {
    expect(src('src/components/report/HistoryKeyPicker.vue')).toContain('placement="bottom-start"')
  })
})

// ── finding 8: THE FILTER-HELP 390 ───────────────────────────────────────

describe('the filter-help examples fold at operator boundaries (finding 8)', () => {
  it('FilterHelpDialog: <wbr> segments at RSQL boundaries — no mid-token hard clip', () => {
    const vue = src('src/components/FilterHelpDialog.vue')
    expect(vue).toContain('const EXAMPLE_SEG = /([,;()])/')
    expect(vue).toMatch(/<wbr><\/template>/)
  })

  it('FilterHelpDialog: FIXED table budgets (anywhere collapses min-content — the column starvation mechanism)', () => {
    const css = src('src/components/FilterHelpDialog.vue')
    expect(css).toMatch(/\.ops\s*{[^}]*table-layout:\s*fixed/s)
    expect(css).toMatch(/\.ops tr > :nth-child\(3\)\s*{[^}]*width:\s*46%/s)
    // break-word (NOT anywhere): the guard must not participate in intrinsic sizing
    expect(css).toMatch(/\.ops code\.example\s*{[^}]*overflow-wrap:\s*break-word/s)
  })
})

// ── findings 9-10: THE TILE BUDGET + THE EDIT-BAR ────────────────────────

describe('the tile budget (findings 9-10)', () => {
  /** the trend fixture the tile tests plot (createdAt feeds the date
   * labels — runLabels' Intl formatters throw on Invalid Date) */
  const trendPoints = (n: number) =>
    Array.from({ length: n }, (_, i) => ({
      testrunId: `r${i}`,
      label: `nightly regression #${i}`,
      name: `nightly regression #${i}`,
      createdAt: 1_700_000_000_000 + i * 86_400_000,
      counts: { passed: 3, failed: 1 },
    }))

  it('the budget flag: compact tier or a small measured body', () => {
    expect(TILE_MAX_H).toBe(260)
    expect(tileBudget({ compact: true })).toBe(true)
    expect(tileBudget({ heightPx: 162 })).toBe(true) // the measured board tile body
    expect(tileBudget({ heightPx: 600 })).toBe(false) // the widget route renders full-height
    expect(tileBudget({})).toBe(false)
  })

  it('a tile-sized trend takes the flat-label budget and drops the natural legend', () => {
    const tile = verdictTrendOption(trendPoints(6) as never, { widthPx: 234, heightPx: 162 })
    const axis = tile.xAxis as unknown as { axisLabel: { rotate: number } }
    expect(axis.axisLabel.rotate).toBe(0)
    expect(tile.legend).toBeUndefined()
    // the tooltip (the legend's information) stays
    expect((tile.tooltip as { trigger: string }).trigger).toBe('axis')
  })

  it('a full-height chart keeps the rotation escalation + the legend; a forced show wins at tile size', () => {
    const full = verdictTrendOption(trendPoints(6) as never, { widthPx: 234, heightPx: 600 })
    expect([45, 90]).toContain((full.xAxis as unknown as { axisLabel: { rotate: number } }).axisLabel.rotate)
    expect(full.legend).toBeDefined()
    const forced = verdictTrendOption(trendPoints(6) as never, { widthPx: 234, heightPx: 162, display: { legend: 'show' } })
    expect(forced.legend).toBeDefined()
  })

  it('the grouped bar builder rides the same budget', () => {
    const tile = countsBarOption(
      { buckets: Array.from({ length: 6 }, (_, i) => ({ key: `branch-${i}`, counts: { passed: 2 } })) } as never,
      { widthPx: 200, heightPx: 162 },
    )
    // pi-lens-ignore: typescript:2352
    const axisLabel = (tile.xAxis as { axisLabel?: Record<string, unknown> } | undefined)?.axisLabel
    expect(axisLabel?.rotate).toBe(0)
  })

  it('DashboardGridEditor: the narrow-tile edit bar drops title+grip, centers the actions (no "P." sliver)', () => {
    const vue = src('src/components/dashboards/DashboardGridEditor.vue')
    expect(vue).toContain('const EDIT_BAR_MIN = 180')
    expect(vue).toMatch(/:class="\{ narrow: isNarrowItem\(item\) \}"/)
    expect(vue).toMatch(/\.edit-bar\.narrow\)\s*{\s*justify-content:\s*center/s)
    expect(vue).toMatch(/\.edit-bar\.narrow\) \.grip,\s*\n:deep\(\.vgl-item \.edit-bar\.narrow\) \.edit-title\s*{\s*display:\s*none/s)
  })
})

// ── finding 11: THE 12PX FLOOR ───────────────────────────────────────────

describe('the fn subtitles read the 12px floor (finding 11, L13)', () => {
  it('CasesView: the row subtitle reads --tor-text-min; the caret is a TorIcon chevron-down at the 12px rung (no typed glyph)', () => {
    const css = src('src/views/CasesView.vue')
    expect(css).toMatch(/\.crow-sub\s*{[^}]*font-size:\s*var\(--tor-text-min\)/s)
    // the caret: a wrapper span holding the registry's chevron-down at the 12 rung
    expect(css).toMatch(/<span[^>]*class="groupsel-caret"[^>]*>\s*<TorIcon[^>]*name="chevron-down"[^>]*:size="12"[^>]*\/>\s*<\/span>/)
    // ...and the wrapper never types a glyph below the floor
    const wrap = css.match(/\.groupsel-caret\s*{([^}]*)}/s)?.[1] ?? ''
    expect(wrap).not.toMatch(/font-size:\s*(?!var\(--tor-text-min\))/)
  })
})
