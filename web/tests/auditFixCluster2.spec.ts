/**
 * auditFixCluster2 (openspec fix-audit-cluster-2, task 8): the
 * standing suite's UNIT pin for the audit's second fix cluster — the
 * ruled contrast family (R0-a/b/c/d, S-C3 #2–#10), the hex-fallback
 * bug (#7), the plot role (S-C7) and the non-escalated improvements
 * (I1 the control-fill hue, I2 the compact chart axes, I3 the
 * inline-form merge), pinned as SOURCE (the house designSystemLaw
 * pattern: vitest scans, no plugin code). The MEASURED side lives in
 * the visual tier's axe cells + the sweep's manifest.
 *
 * These are POSITIVE pins (the rule must EXIST and keep its grammar),
 * not ratchets: deleting or mutating a landed law fails here even
 * though nothing "new" was added. Each pin cites its finding id.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { categoryAxisLabel } from '@/lib/dashboardCharts'

const src = (p: string) => readFileSync(join(import.meta.dirname, '..', p), 'utf8')

/** THE RULE READER (fix-micro-2026-12-11 item 1; the first batch's class,
 *  fix-test-mechanics-batch design section 1, the quick rail's shape):
 *  the SFC's style text with its comments gone, walked by balanced
 *  braces into rules; an at-rule's block is walked under its prelude
 *  (`under`, '' at the base), so a rule read here stands where it is
 *  written. A pin binds what it asserts to THE RULE THAT HOLDS IT — the
 *  selector's comma members and the declaration in that rule's body —
 *  never to a regular expression over characters: the old pin matched
 *  the selector list's TEXT up to `{`, and the compare landing
 *  (5f64aaa2) added a third comma part to the rule it pinned; the
 *  product stood, the pin was the stale one. */
function styleRules(file: string): { selector: string; under: string; body: string }[] {
  const sfc = src(file)
  const text = Array.from(sfc.matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g), (m) => m[1])
    .join('\n')
    .replace(/\/\*[\s\S]*?\*\//g, '')
  const out: { selector: string; under: string; body: string }[] = []
  const walk = (t: string, under: string): void => {
    let i = 0
    while (i < t.length) {
      const open = t.indexOf('{', i)
      if (open === -1) break
      const selector = t.slice(i, open).trim()
      let depth = 1
      let j = open + 1
      while (j < t.length && depth > 0) {
        if (t[j] === '{') depth++
        else if (t[j] === '}') depth--
        j++
      }
      const body = t.slice(open + 1, j - 1)
      // an at-rule's block (@media, @container, @supports) holds rules:
      // they stand under its prelude
      if (selector.startsWith('@')) walk(body, `${under}${selector} `)
      else out.push({ selector, under, body })
      i = j
    }
  }
  walk(text, '')
  return out
}

/** a selector list's comma members, each trimmed and its white space folded */
const commaMembers = (selector: string): string[] =>
  selector.split(',').map((m) => m.replace(/\s+/g, ' ').trim())

/** a rule body's declarations as `[property, value]`, each trimmed and its
 *  white space folded */
const declarations = (body: string): [string, string][] =>
  body
    .split(';')
    .map((d) => d.replace(/\s+/g, ' ').trim())
    .filter(Boolean)
    .map((d) => {
      const colon = d.indexOf(':')
      return [d.slice(0, colon).trim(), d.slice(colon + 1).trim()]
    })

// ── R0-a: the muted-on-fill step (every ruled site) ────────────────────

describe('R0-a — muted text steps to secondary on fills (S-C3 #2–#6, #8, #10)', () => {
  // fix-test-mechanics-batch-2 item 4: each row is read by its parsed
  // rule at the base (styleRules / commaMembers / declarations), never
  // by a regular expression over the file's text.
  const STEPS_TO_SECONDARY: { file: string; selector: string; decls: [string, string][] }[] = [
    { file: 'src/components/report/compare/ParamVariantTable.vue', selector: '.pvt-c-dur', decls: [['color', 'var(--color-text-secondary)']] },
    // the variant labels' step-up rule (hover, target, base) is the parsed
    // cell after the loop (fix-micro-2026-12-11 item 1): a selector list
    // is READ, never matched as text
    { file: 'src/components/report/compare/BaseTrigger.vue', selector: '.bt-label', decls: [['color', 'var(--color-text-secondary)']] },
    { file: 'src/components/settings/LinkTypesEditor.vue', selector: '.badge', decls: [['color', 'var(--color-text-secondary)']] },
    { file: 'src/components/settings/MetricsSettingsForm.vue', selector: '.mode-hint', decls: [['color', 'var(--color-text-secondary)']] },
    { file: 'src/components/settings/TemplateVarsEditor.vue', selector: '.addrow-lbl', decls: [['color', 'var(--color-text-secondary)']] },
    { file: 'src/components/filter/TorGroupByPicker.vue', selector: '.tgp-value.none', decls: [['color', 'var(--color-text-secondary)']] },
    {
      file: 'src/views/CasesView.vue',
      selector: '.quiet-toggle',
      decls: [
        ['background', 'var(--color-control-bg)'],
        ['color', 'var(--color-text-secondary)'],
      ],
    },
  ]
  for (const { file, selector, decls } of STEPS_TO_SECONDARY) {
    it(`${file.split('/').pop()}: the fill-tier text reads secondary`, () => {
      const rules = styleRules(file).filter(
        (r) => r.under === '' && commaMembers(r.selector).includes(selector),
      )
      expect(rules.map((r) => r.selector), `${file}: ${selector} rule, at the base`).toHaveLength(1)
      const got = declarations(rules[0].body)
      for (const decl of decls) {
        expect(got, `${file}: ${selector} declarations`).toContainEqual(decl)
      }
    })
  }

  // fix-l21-muted-words-on-class-fills (L21 at a site the landed scanner
  // cannot see: the row's fill arrives through a :class binding) and
  // fix-compare-base-row-tint-contrast (the third part): the variant
  // labels step on the hover, the target row and the base row, ONE rule
  // at the base, read by its parse (styleRules). A fourth part added
  // later does not stale this pin; a part dropped, the token swapped or
  // the rule moved under a media does.
  it('ParamVariantTable.vue: the fill-tier text reads secondary', () => {
    const STEP_UP = [
      '.pvt-row:hover .pvt-label',
      '.pvt-row.target .pvt-label',
      '.pvt-row.base .pvt-label',
    ]
    const rules = styleRules('src/components/report/compare/ParamVariantTable.vue').filter(
      (r) => r.under === '' && STEP_UP.every((part) => commaMembers(r.selector).includes(part)),
    )
    expect(rules.map((r) => r.selector), 'the step-up rule, at the base').toHaveLength(1)
    expect(declarations(rules[0].body), 'the step-up rule: its declarations').toContainEqual([
      'color',
      'var(--color-text-secondary)',
    ])
  })

  it('S-C3 #4: the BaseTrigger meta takes the weight step (secondary 400 beside the label 500)', () => {
    const css = src('src/components/report/compare/BaseTrigger.vue')
    expect(css).toMatch(/\.bt-meta\s*{[^}]*color:\s*var\(--color-text-secondary\);[^}]*font-weight:\s*400/s)
    expect(css).toMatch(/\.bt-label\s*{[^}]*font-weight:\s*500/s)
  })

  it('S-C3 #2 (dark half): .pvt-base reads the ACTIVE accent token (R0-d rides it)', () => {
    expect(src('src/components/report/compare/ParamVariantTable.vue')).toMatch(
      /\.pvt-base\s*{[^}]*background:\s*var\(--color-accent-bg-subtle\);[^}]*color:\s*var\(--color-nav-item-text-active\)/s,
    )
  })
})

// ── R0-b: the opacity deaths ────────────────────────────────────────────

describe('R0-b — quieter text picks a token, never opacity', () => {
  it('S-C3 #11: the .f em opacity hints are GONE (the forms merged onto TorInlineForm)', () => {
    expect(src('src/components/preferences/NotificationsSection.vue')).not.toContain('.f em')
    expect(src('src/components/analytics/MilestoneSourcesCard.vue')).not.toContain('.f em')
    expect(src('src/components/settings/RequirementsSourcesSection.vue')).not.toContain('.f em')
    expect(src('src/components/settings/GlobalRequirementsSources.vue')).not.toContain('.f em')
  })

  it('the diff context line reads the muted TOKEN (the law-caught site beyond the ruling list)', () => {
    expect(src('src/components/report/compare/AttachmentPairView.vue')).not.toMatch(/\.pair-teaser-line\.ctx\s*{[^}]*opacity/s)
    expect(src('src/components/report/compare/AttachmentPairView.vue')).toMatch(
      /\.pair-teaser-line\.ctx \.pair-teaser-text\s*{[^}]*color:\s*var\(--color-text-muted\)/s,
    )
  })
})

// ── S-C3 #7: the hex-fallback bug ───────────────────────────────────────

describe('S-C3 #7 — the unbound var(--color-status-*) tokens are rebound', () => {
  it('ConnectionDataSection: danger/passed/broken read the real roles (no raw hex fallbacks)', () => {
    const css = src('src/components/preferences/ConnectionDataSection.vue')
    expect(css).toMatch(/button\.danger\s*{[^}]*color:\s*var\(--color-intent-danger-text\)/s)
    expect(css).toMatch(/\.status-chip\[data-state='synced'\]\s*{[^}]*color:\s*var\(--color-status-passed-text\)/s)
    expect(css).toMatch(/\.status-chip\[data-state='offline'\]\s*{[^}]*color:\s*var\(--color-status-broken-text\)/s)
    expect(css).not.toContain('#c0392b')
  })

  it('ProfilePasswordSection: the field error reads the intent danger token', () => {
    const css = src('src/components/preferences/ProfilePasswordSection.vue')
    expect(css).toMatch(/\.field-error\s*{[^}]*color:\s*var\(--color-intent-danger-text\)/s)
    expect(css).toMatch(/\.field-ok\s*{[^}]*color:\s*var\(--color-status-passed-text\)/s)
    expect(css).not.toContain('#c0392b')
  })
})

// ── R0-d: the nav-active step ───────────────────────────────────────────

describe('R0-d — dark nav-item-text-active steps to spring-400 (S-C3 #9)', () => {
  it('brand.css: the dark block binds spring-400, light keeps teal-700, links/rings keep spring-500', () => {
    const css = src('src/styles/brand.css')
    const dark = css.slice(css.indexOf(":root[data-theme='dark']"))
    expect(dark).toMatch(/--color-nav-item-text-active:\s*var\(--tor-spring-400\)/)
    expect(dark).toMatch(/--color-link-text:\s*var\(--tor-spring-500\)/)
    expect(dark).toMatch(/--color-focus-ring:\s*var\(--tor-spring-500\)/)
    const light = css.slice(css.indexOf(":root:not([data-theme='dark'])"))
    expect(light).toMatch(/--color-nav-item-text-active:\s*var\(--tor-teal-700\)/)
  })

  it('the viewer mirror carries the same binding (the SYNC LAW)', () => {
    const css = src('../internal/reports/assets/brand.css')
    // the viewer mirror writes [data-theme=dark] UNQUOTED (the SYNC
    // LAW's own note) — match from the dark block, quote-optional
    const dark = css.slice(css.search(/:root\[data-theme=?["']?dark["']?\]/))
    expect(dark).toMatch(/--color-nav-item-text-active:\s*var\(--tor-spring-400\)/)
  })

  it('the segmented actives read the token (the composite the audit measured at 4.35 dark)', () => {
    expect(src('src/components/settings/ResolutionPolicyForm.vue')).toMatch(
      /\.mode\.on\s*{[^}]*background:\s*var\(--color-nav-item-bg-active\);[^}]*color:\s*var\(--color-nav-item-text-active\)/s,
    )
    expect(src('src/components/settings/CaseVersionLabelForm.vue')).toMatch(
      /\.qual\.on\s*{[^}]*background:\s*var\(--color-nav-item-bg-active\);[^}]*color:\s*var\(--color-nav-item-text-active\)/s,
    )
  })
})

// ── R0-c: the muted nudge + App.vue's seemly mirror ─────────────────────

describe('R0-c — the muted hexes are the ruled steps everywhere they feed', () => {
  it('brand.css + the viewer mirror bind the stepped hexes', () => {
    expect(src('src/styles/brand.css')).toContain('--color-text-muted: #596463')
    expect(src('src/styles/brand.css')).toContain('--color-text-muted: #a2afae')
    const viewer = src('../internal/reports/assets/brand.css')
    expect(viewer).toContain('--color-text-muted: #596463')
    expect(viewer).toContain('--color-text-muted: #a2afae')
  })

  it("App.vue's seemly hex feed (the placeholder seam) follows the nudge", () => {
    const js = src('src/App.vue')
    expect(js).toContain("muted: '#596463'")
    expect(js).toContain("muted: '#a2afae'")
  })
})

// ── I1: the control-fill hue ────────────────────────────────────────────

describe('I1 — the control fills are the neutral text-primary mixes', () => {
  it('brand.css binds the ruled mixes in both theme blocks (the viewer mirror too)', () => {
    const css = src('src/styles/brand.css')
    expect(css).toContain('--color-control-bg: color-mix(in oklab, var(--color-text-primary) 8.3%, transparent)')
    expect(css).toContain('--color-control-bg-hover: color-mix(in oklab, var(--color-text-primary) 12.1%, transparent)')
    expect(css).toContain('--color-control-bg: color-mix(in oklab, var(--color-text-primary) 14%, transparent)')
    expect(css).toContain('--color-control-bg-hover: color-mix(in oklab, var(--color-text-primary) 18.6%, transparent)')
    const viewer = src('../internal/reports/assets/brand.css')
    expect(viewer).toContain('--color-control-bg: color-mix(in oklab, var(--color-text-primary) 8.3%, transparent)')
    expect(viewer).toContain('--color-control-bg: color-mix(in oklab, var(--color-text-primary) 14%, transparent)')
  })
})

// ── I2: the compact chart-axis law ──────────────────────────────────────

describe('I2 — the compact chart-axis law (labels never rotate ≤640)', () => {
  it('compact: rotate 0 whatever the display mode says, slot-capped truncation, sampling', () => {
    const labels = Array.from({ length: 8 }, (_, i) => `run-title-number-${i}`)
    const block = categoryAxisLabel(labels, 360, 'vertical', true)
    expect(block.rotate).toBe(0) // a FORCED vertical mode is overridden at compact
    expect(block.overflow).toBe('truncate')
    expect(block.hideOverlap).toBe(true)
    expect(block.interval).toBe('auto')
    expect(block.width).toBe(Math.floor(360 / 8)) // the measured slot
  })

  it('compact: first-and-last only when even one truncated label cannot fit half a slot', () => {
    const labels = Array.from({ length: 30 }, (_, i) => `label-${i}`)
    const block = categoryAxisLabel(labels, 360, undefined, true)
    expect(block.interval).toBe(29) // n-1 → first + last
    expect(block.rotate).toBe(0)
  })

  it('wide: the 0/45/90 escalation is untouched (the desktop grammar keeps its modes)', () => {
    // 4 labels × (12 chars × 7 + 8) = 368px need: > 200, <= 2.2×200 → 45
    expect(categoryAxisLabel(['aaaaaaaaaaaa', 'bbbbbbbbbbbb', 'cccccccccccc', 'dddddddddddd'], 200).rotate).toBe(45)
    expect(categoryAxisLabel(['a', 'b'], 400, 'vertical').rotate).toBe(90)
  })

  it('the renderer passes the compact tier into the builders', () => {
    const js = src('src/components/dashboards/WidgetRenderer.vue')
    expect(js).toContain('useViewport')
    expect(js).toMatch(/compact:\s*compact\.value/)
  })

  it('the KPI tile drops to its content at compact (the 150px pairing floor owns it)', () => {
    const js = src('src/components/dashboards/DashboardRuntime.vue')
    expect(js).toMatch(/compact\.value\)\s*return w\.type === 'kpi'\s*\?\s*\{\}\s*:\s*\{ height:/s)
  })
})

// ── I3: the one inline-form primitive ───────────────────────────────────

describe('I3 — TorInlineForm owns the well grammar (S-C3 #11 at the root)', () => {
  it('the primitive: raised well + dashed border, secondary labels/hints, the control fill', () => {
    const css = src('src/components/ui/TorInlineForm.vue')
    expect(css).toMatch(/\.tor-iff\s*{[^}]*background:\s*var\(--color-bg-raised\)/s)
    expect(css).toMatch(/border:\s*1px dashed var\(--color-border-default\)/)
    expect(css).toMatch(/:deep\(\.tor-iff-field > span\)\s*{[^}]*color:\s*var\(--color-text-secondary\)[^}]*font-weight:\s*500/s)
    expect(css).toMatch(/:deep\(\.tor-iff-field > span em\)\s*{[^}]*font-weight:\s*400/s)
    expect(css).toMatch(/:deep\(\.tor-iff-in\)\s*{[^}]*background:\s*var\(--color-control-bg\)/s)
    // R0-b: no opacity anywhere in the primitive
    expect(css).not.toMatch(/opacity:\s*0?\.\d/)
  })

  it('the four consumers render it (the duplicated local form blocks are gone)', () => {
    for (const f of [
      'src/components/preferences/NotificationsSection.vue',
      'src/components/analytics/MilestoneSourcesCard.vue',
      'src/components/settings/RequirementsSourcesSection.vue',
      'src/components/settings/GlobalRequirementsSources.vue',
    ]) {
      const vue = src(f)
      expect(vue, f).toContain('<TorInlineForm')
      expect(vue, f).toContain('tor-iff-field')
      expect(vue, f).not.toMatch(/^\.form\s*{/m)
      expect(vue, f).not.toContain('opacity: 0.7')
    }
  })
})

// ── the ride-alongs ─────────────────────────────────────────────────────

describe('the ride-alongs — the meta separator + the sentence-case Back', () => {
  it('the external ref is the meta line FIRST ITEM (the · grammar; no bare abutment)', () => {
    const vue = src('src/views/TestRunReportView.vue')
    expect(vue).not.toMatch(/class="tor-mono rp-ref"\s*>\{\{ run\.externalRef \}\}/)
    expect(vue).toMatch(/run\.externalRef !== run\.title \? String\(run\.externalRef\) : ''/)
  })

  it('back NAMES ITS DESTINATION in sentence case (fix-mobile-report-regressions task 6; never lowercase "back")', () => {
    const vue = src('src/views/TestRunReportView.vue')
    expect(vue).toContain('<span>{{ backLabel }}</span>')
    expect(vue).toContain("'Test runs'")
    expect(vue).not.toContain('<span>back</span>')
  })
})
