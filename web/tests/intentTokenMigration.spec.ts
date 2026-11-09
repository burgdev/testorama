/**
 * Status-hue-as-intent migration spec (ux-overhaul lane E, audit
 * major #9): "Status colors only ever mean status — never decorative"
 * (DESIGN.md color semantics). Form errors, danger buttons, success
 * toasts and error/confirm states are UI INTENT and read the
 * --color-intent-* set (the same set the Allure package's own danger/
 * positive buttons use); the status ramps (failed/broken/passed) are
 * reserved for test-result statuses, verdicts and status-conditioned
 * data.
 *
 * This spec is the structural gate: an intent-shaped selector (error/
 * danger/bad/confirm/toast/invalid/stale...) referencing a STATUS hue
 * fails the build unless the file is on the ZONE-CONFLICT allowlist —
 * surfaces owned by other active lanes when lane E ran (the defects
 * v2 lane, the landed dashboards/analytics lanes, and the read-only
 * report/testruns/cases views). Files leave the allowlist as their
 * owning lanes migrate them; an empty allowlist is the goal state.
 *
 * Legitimate status uses (status chips, verdict pills, run dots,
 * error PANELS colored by the result's failure status like
 * .err-failed/.err-broken, pass-rate cells) never match the
 * intent-selector heuristic and are not this spec's business.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'

const SRC = join(import.meta.dirname, '..', 'src')

/** files whose status-as-intent sites belong to OTHER lanes (see the
 * header): every remaining site is ledgered in the ux-overhaul lane E
 * report. As a lane migrates its files, remove them here. */
const ZONE_CONFLICT_ALLOWLIST = [
  'src/components/analytics/LastRunsStrip.vue',
  'src/components/analytics/MilestoneSourcesCard.vue',
  'src/components/dashboards/BoardWidgetView.vue',
  'src/components/dashboards/DashboardFilterBar.vue',
  'src/components/dashboards/DashboardGridEditor.vue',
  'src/components/dashboards/DashboardRuntime.vue',
  'src/components/dashboards/DashboardSettingsPanel.vue',
  'src/components/dashboards/WidgetRenderer.vue',
  'src/views/CasesView.vue',
  'src/views/DashboardsLanding.vue',
  'src/views/DashboardsManage.vue',
  'src/views/DashboardBoardView.vue',
  'src/views/DefectCompareView.vue',
  'src/views/TestRunReportView.vue',
  'src/components/defects/tabs/IssuesTab.vue',
  'src/components/defects/compare/CaseRunGroups.vue',
]

/** selectors that express UI intent, not test-result status */
const INTENT_SELECTOR = /\b(error|danger|invalid|success|warn|confirm|destructive|toast|stale|bad|ok)\b/i
/** and selectors that ARE status surfaces (never flagged) */
const STATUS_SURFACE = /(\bstatus\b|--status|failed|broken|passed|skipped|unknown|verdict|flaky|unstable|severity|chart|seg-|crg-status)/i
/** status-TRUE selectors by name (documented exceptions): the run
 * table's pass-rate cell colors green when the run fully passed — the
 * hue carries the run's PASS VERDICT, i.e. status, not intent */
const STATUS_TRUE = ['td.num.ok']

function walk(dir: string): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walk(p))
    else if (name.endsWith('.vue')) out.push(p)
  }
  return out
}

describe('status hues never carry UI intent', () => {
  it('no intent-shaped selector reads a --color-status-* hue (outside the zone-conflict allowlist)', () => {
    const offenders: string[] = []
    for (const file of walk(SRC)) {
      const rel = file.slice(file.indexOf('src/'))
      const lines = readFileSync(file, 'utf8').split('\n')
      let selector = ''
      let inStyle = false
      lines.forEach((line, i) => {
        if (line.includes('<style')) inStyle = true
        if (line.includes('</style>')) inStyle = false
        if (!inStyle) return
        const t = line.trim()
        if (t.endsWith('{')) {
          selector = t.slice(0, -1)
          return
        }
        if (
          /--color-status-(failed|passed|broken)-/.test(t) &&
          INTENT_SELECTOR.test(selector) &&
          !STATUS_SURFACE.test(selector) &&
          !STATUS_TRUE.includes(selector.trim())
        ) {
          offenders.push(`${rel}:${i + 1}: [${selector}] ${t}`)
        }
      })
    }
    const actionable = offenders.filter((o) => {
      const rel = o.slice(0, o.indexOf(':'))
      return !ZONE_CONFLICT_ALLOWLIST.includes(rel)
    })
    expect(
      actionable,
      [
        'status hues used for UI intent (migrate to --color-intent-*):',
        ...actionable,
        '',
        '(allowlisted zone-conflict files keep their counts in the lane ledger:',
        ...offenders.filter((o) => !actionable.includes(o)),
        ')',
      ].join('\n'),
    ).toEqual([])
  })

  it('the allowlist only names files that exist (dead entries are removed with their lane)', () => {
    for (const rel of ZONE_CONFLICT_ALLOWLIST) {
      expect(() => readFileSync(join(SRC, rel.slice('src/'.length)))).not.toThrow()
    }
  })
})

describe('the four once-undefined CSS vars are defined at the brand seam', () => {
  const brand = readFileSync(join(SRC, 'styles/brand.css'), 'utf8')

  it('brand.css defines the compat aliases (audit major #9: fallback always rendered)', () => {
    expect(brand).toMatch(/--color-border-focus:\s*var\(--color-focus-ring\)/)
    expect(brand).toMatch(/--color-border:\s*var\(--color-border-default\)/)
    expect(brand).toMatch(/--color-danger:\s*var\(--color-intent-danger-text\)/)
  })

  it('no use site still carries a raw fallback literal for them', () => {
    const offenders: string[] = []
    for (const file of walk(SRC)) {
      const text = readFileSync(file, 'utf8')
      if (/var\(--color-(danger|border|border-focus),\s*#/.test(text)) {
        offenders.push(file.slice(file.indexOf('src/')))
      }
    }
    expect(offenders).toEqual([])
  })
})
