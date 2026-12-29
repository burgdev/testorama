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
 * THE GATE (redesigned in the E fix round): the first cut keyed on an
 * INTENT_SELECTOR wordlist and the E review proved it weak by
 * mutation — reverting ErrorState .state-icon and CaseChangelogPanel
 * .merror to status-failed-text passed 4/4 (no keyword, no word
 * boundary; one-line rules mis-attributed entirely). The review's
 * design, implemented here: NO heuristic — ANY selector that reads a
 * --color-status-(failed|broken|passed)-* hue fails the build unless
 * it is EXPLICITLY named in one of three ledgers:
 *
 *   STATUS_TRUE       verified status surfaces — the hue carries a
 *                     test-result status, a verdict, or status-
 *                     conditioned data. Named per (file, selector).
 *   PENDING_MIGRATION intent-as-status debt inside never-touch zones
 *                     this round, each with its owner and the intent
 *                     token it should become. Empty is the goal.
 *   ZONE_CONFLICT     whole files owned by other active lanes (their
 *                     status-as-intent sites are ledgered in the
 *                     ux-overhaul E3/E7 ticks). File-level, with the
 *                     per-file hit COUNT pinned: a lane migrating
 *                     sites (count drops) or new debt (count rises)
 *                     must touch this ledger — silence is impossible.
 *
 * The five E-review stragglers (CaseCommentsPanel .catt-miss +
 * .cfile-x:hover, CaseMembersPanel .mremove:hover/:focus-visible,
 * ImportPreviewDialog .op.add/.op.update, CompareResultsView
 * .cmp-banner) were migrated to intent tokens in the same round and
 * are deliberately ABSENT from every ledger: reverting any of them
 * fails this spec.
 *
 * Scope: <style> blocks of .vue files under src/ (the status token
 * DEFINITIONS live in styles/*.css + the package; TS consumers such
 * as statusPalette.ts feed ECharts, not CSS).
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'

const SRC = join(import.meta.dirname, '..', 'src')

/** one status-hue reader: [file (src/-relative), selector, line] */
type Reader = { file: string; selector: string; line: number }

/** the declaration hue gate: failed/broken/passed are the three ramps
 * that double as intent colors; skipped/unknown have no decorative
 * double life and stay out of the gate */
const STATUS_HUE = /--color-status-(failed|passed|broken)-/

/** extract every status-hue reader from one file's text. Handles
 * multi-line AND one-line rules (`sel { decl; }`) — the old parser
 * attributed one-line rules to the previous selector, one of the
 * holes the review's mutation round walked through. */
export function statusHueReaders(rel: string, text: string): Reader[] {
  const out: Reader[] = []
  let selector = ''
  let inStyle = false
  text.split('\n').forEach((line, i) => {
    if (line.includes('<style')) inStyle = true
    if (line.includes('</style>')) inStyle = false
    if (!inStyle) return
    const t = line.trim()
    if (t.startsWith('*') || t.startsWith('/*') || t.startsWith('//')) return
    if (line.includes('{')) selector = line.slice(0, line.indexOf('{')).trim()
    else if (line.includes('}')) selector = ''
    if (STATUS_HUE.test(line)) out.push({ file: rel, selector, line: i + 1 })
  })
  return out
}

function walkVue(dir: string): string[] {
  const out: string[] = []
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) out.push(...walkVue(p))
    else if (name.endsWith('.vue')) out.push(p)
  }
  return out
}

/** the full scan: every status-hue reader in src/ */
function scan(): Reader[] {
  const readers: Reader[] = []
  for (const file of walkVue(SRC)) {
    const rel = 'src/' + file.slice(SRC.length + 1)
    readers.push(...statusHueReaders(rel, readFileSync(file, 'utf8')))
  }
  return readers
}

/** verified status surfaces: the hue carries a test-result status, a
 * verdict, or status-conditioned data. The E review verified the
 * named-by-name entries; every entry carries its reason. A selector
 * leaving the code (rename/removal) must leave this ledger too — the
 * dead-entry test below enforces it. */
const STATUS_TRUE: Record<string, Record<string, string>> = {
  'src/components/ui/TorStatusCount.vue': {
    // fix-status-styles (owner round 2026-11-11) + fix-run-totals-design:
    // the count CHIPS — the fill hue IS the count's status (the tree's
    // own glyph + the numeral on top: never hue-alone)
    '.pill.failed': 'count chip fill — the hue names the count',
    '.pill.broken': 'count chip fill — the hue names the count',
    '.pill.passed': 'count chip fill — the hue names the count',
  },
  // the projects-overview verdict ring (owner round 2026-11-09): the
  // arc hue IS the latest run's verdict — status-TRUE by construction
  'src/views/DashboardView.vue': {
    '.pc-ring.v-failed .ring-arc': 'the overview ring: the arc hue names the latest run verdict',
    '.pc-ring.v-broken .ring-arc': 'the overview ring: the arc hue names the latest run verdict',
    '.pc-ring.v-passed .ring-arc': 'the overview ring: the arc hue names the latest run verdict',
  },
  // add-ui-page-anatomy (A1): the run row's triage chips moved whole
  // into runs/RunTriage.vue (the flat table, the grouped list and the
  // narrow two-line row share them); the rules and their reasons
  // followed, the tables keep their pass-rate cell
  'src/components/runs/RunTriage.vue': {
    '.lifecycle-flag':
      'abnormal-end flags (ended?, finishReason, hidden) on a run row: run-state condition',
    '.stag.new-fails': 'review-verified: new-failure staging counts',
  },
  // the narrow two-line run row (below 1024): its pass-rate figure is
  // the tables' td.num.ok in the List's row form: the same reason
  'src/components/runs/RunListRow.vue': {
    '.rl-rate.ok': 'the pass-rate figure on the narrow run row: green carries the run PASS verdict (the tables\' td.num.ok)',
  },
  'src/components/TestRunTable.vue': {
    'td.num.ok': 'review-verified: pass-rate cell — green carries the run PASS verdict',
  },
  // fix-mobile-report (the owner's ask 5): the compact tier's status
  // LETTER — the letter IS the glyph and its hue names the status
  // (never color-alone); the full word rides aria-label
  'src/components/ui/TorStatusLetter.vue': {
    '.s-passed': 'the compact status letter: hue + letter name the result status',
    '.s-broken': 'the compact status letter: hue + letter name the result status',
    '.s-failed': 'the compact status letter: hue + letter name the result status',
  },
  // fix-defect-icon-system §2a.5: DefectTooltip's badge renders
  // DefectStatusGlyph — the tint rides the glyph's OWN classes (this
  // ledger), and the private st-* tone map is deleted (one tone
  // table, one component).
  // fix-defect-icon-system §2c (the owner's 2026-11-22 ruling, written
  // into root DESIGN.md §Color semantics): the Defects nav badge pair
  // carries the defect view's OWN lane colors — the ONE written
  // exception to NavBadge's intent-only law; status-TRUE by
  // construction (the hue IS the lane's state), never color alone (the
  // lane glyph rides in the chip; the link's aria carries the words)
  'src/components/nav/NavBadge.vue': {
    '.nav-badge-dot.defect-open': 'the defect-open lane dot: the fill names the open-defect lane (the owner ruling; corner + aria beside)',
    '.nav-badge-num.defect-open': 'the defect-open lane number: the tinted pair names the open-defect lane (the owner ruling; its order and the divider beside, the link aria in words)',
  },
  'src/components/entity/DefectStatusGlyph.vue': {
    '.glyph.failed': "the defect state's lane glyph and word (New AND Open ride the failed tone — §2a: one lane, one red)",
    '.glyph.passed': "the defect state's lane glyph and word (Closed: fixed)",
    // V3-B (DESIGN-DETAIL-V3 §3.2) + §2a.2: the state pill — the tinted
    // fill IS the state's tone, the report's StatusLabel grammar
    '.statepill.tone-failed': 'V3 state pill: the tinted fill names the defect state (New and Open ride the failed tone)',
    '.statepill.tone-passed': 'V3 state pill: the tinted fill names the defect state (Closed: fixed rides the passed tone)',
  },
  // V3-B (DESIGN-DETAIL-V3 §3.3): the info line's hit/miss dots ride
  // the report's history-dots grammar verbatim — the dot hue IS the
  // run's outcome for this defect
  'src/components/defects/DefectHeader.vue': {
    '.hist-status-failed': 'hit/miss dots: the dot hue names the run outcome (a failure of this defect)',
    '.hist-status-passed': 'hit/miss dots: the dot hue names the run outcome (no failure, linked cases passed)',
  },
  // fix-compare-unified S2 (matrix group-by): the group header's
  // status capsules — the hue names the group's worst status, the
  // status word rides the capsule (never hue alone)
  'src/components/report/compare/ParamVariantTable.vue': {
    ".pvt-cap[data-status='failed']": 'matrix group-by capsule: the hue names the group status (word beside)',
    ".pvt-cap[data-status='broken']": 'matrix group-by capsule: the hue names the group status (word beside)',
    ".pvt-cap[data-status='passed']": 'matrix group-by capsule: the hue names the group status (word beside)',
    // skipped rides the capsule too but stays OUT of this ledger: the
    // gate tracks only failed/passed/broken (skipped has no decorative
    // double life — statusHueReaders' own law)
  },
  // the owner round 2026-11-10 (item 3): the runs tab's match badge —
  // the hue IS the row's match state (matched = this defect's failure
  // family, passed = the case passed), paired with SHAPE (filled /
  // hollow / check) so it is never color alone; 'ran' is the hollow
  // NEUTRAL chip (no status hue, no ledger entry needed)
  'src/components/defects/runs/RunsRow.vue': {
    '.r-match.matched': "match badge: the fill names the row's match state (this defect matched the failure)",
    '.r-match.passed': "match badge: the fill names the row's match state (the case passed in this run)",
  },
  // V3-D (DESIGN-DETAIL-V3 §5.2): the compare picker's quick-pick dots
  // ride the same history-dots grammar (DefectHeader's twin selectors)
  'src/components/defects/compare/DefectComparePicker.vue': {
    '.cpick-dot.tone-failed':
      'quick-pick dots: the hue names the run outcome (a failure of this defect), the header dots\' grammar',
    '.cpick-dot.tone-passed':
      'quick-pick dots: the hue names the run outcome (no failure, linked cases passed), the header dots\' grammar',
  },
  'src/components/defects/RegistryLane.vue': {
    '.chipbtn.open .chipbadge':
      'registry state badges — "the badge IS the color" (open=failed; closed/queue ride skipped/unknown, outside this gate; muted went NEUTRAL in the Opus polish wave, no status hue)',
  },
  'src/components/defects/overview/DefectBars.vue': {
    'rect.link:focus-visible':
      'hover/focus emphasis of the defect bars — the bars ARE failure data (failed chart ramp)',
  },
  // UX-F edits this file concurrently; its selectors are all verified
  // status surfaces — any NEW status-hue selector there fails this
  // spec until it is classified here (that is the law working).
  'src/components/milestones/MilestonesTable.vue': {
    '.seg.failed': 'status segments of the verdict bar',
    '.seg.broken': 'status segments of the verdict bar',
    '.seg.passed': 'status segments of the verdict bar',
  },
  'src/components/report/CompareSection.vue': {
    '.code-label.identical': '"Message (identical)" — the error-diff PASS verdict',
  },
  'src/components/report/ComposedResultDetail.vue': {
    '.hist-status-passed': 'retry-history statuses',
    '.hist-status-failed': 'retry-history statuses',
    '.hist-status-broken': 'retry-history statuses',
    '.body-error.err-failed': 'error-panel body by failure status',
    '.body-error.err-broken': 'error-panel body by failure status',
  },
  // V3-0 (add-defect-view-refactoring): the .err-* entries followed
  // the extraction — the top error block moved VERBATIM into
  // ResultErrorBlock.vue, and the ledger pins per-file selectors
  'src/components/report/ResultErrorBlock.vue': {
    '.err-failed': 'error PANEL colored by the result failure status (documented legit)',
    '.err-broken': 'error PANEL colored by the result failure status (documented legit)',
    '.err-title-failed': 'error-panel title by failure status',
    '.err-title-broken': 'error-panel title by failure status',
  },
  'src/components/report/compare/AttachmentPairView.vue': {
    '.pair-teaser-line.add .pair-teaser-glyph':
      'diff add/del data marks (lane-E decision, E-review passed; report read-only zone)',
    '.pair-teaser-line.del .pair-teaser-glyph':
      'diff add/del data marks (lane-E decision, E-review passed; report read-only zone)',
  },
  'src/components/report/compare/ImageCompare.vue': {
    '.ic-clean': '"pixels identical" — the image-diff PASS verdict',
  },
  'src/components/report/compare/TextCompare.vue': {
    '.tc-chunk.tc-added': 'diff chunk data marks (same family as the pair teasers)',
    '.tc-chunk.tc-removed': 'diff chunk data marks (same family as the pair teasers)',
  },
  'src/views/CompareResultsView.vue': {
    '.cmp-marker.flaky': 'the ⟳ flaky-status marker beside each side status',
  },
  // THE GROUPED GRID (overhaul-grouping): the grouped rows keep their
  // pass-rate cell; their flags and tags are RunTriage's (add-ui-page-
  // anatomy, A1: one chip family for the run row's four forms)
  'src/components/runs/TestRunGroupedList.vue': {
    'td.num.ok': 'review-verified: pass-rate cell — green carries the run PASS verdict',
  },
  // fix-web-red-set row 122 (lane A1): the report's tab strip carries the
  // Defects lane chip: the lane glyph rides inside, the count and the
  // sr word name it, the same grammar as NavBadge's ledgered
  // defect-open pair and the same owner ruling (fix-defect-icon-system
  // §2c, DESIGN.md Color semantics: the Defects lane's own color, never
  // color alone). Landed at 22769b05 (2026-11-24) after this ledger
  'src/components/report/PaneTabStrip.vue': {
    '.rp-tab-lane.defects':
      'the Defects lane chip on the report tab strip: the fill names the defects lane (the owner ruling; the lane glyph rides inside, the count and the sr word beside)',
  },
  // fix-test-mechanics-batch item 0 (the red on the tip since
  // 7952ba49): the styleguide's demo pill is the facts-line state
  // pill's twin — the product renders that pill through TorMetaLine's
  // item slot (DefectHeader.vue) as DefectStatusGlyph's pill variant,
  // whose .statepill.tone-failed paints the same two tokens and is
  // ledgered above; the section's pill shows "Open" — its twin's
  // exact reason
  'src/views/styleguide/sections/TorMetaLine.vue': {
    '.sg-pill':
      "the styleguide's demo of the facts-line state pill (DefectStatusGlyph's .statepill.tone-failed twin, the same tokens): the hue names the shown defect state (Open rides the failed tone)",
  },
}

/** intent-as-status debt in never-touch zones this round: named per
 * selector with owner + the intent token it should become. Each entry
 * is a filed follow-up, not an approval. */
const PENDING_MIGRATION: Record<string, Record<string, string>> = {
  'src/components/report/MetadataSection.vue': {
    '.meta-kv-copy.copied':
      'copy-success tint riding the passed CHART ramp — action feedback is intent (owner: report lane; should be --color-intent-success-text)',
  },
}

/** files owned by other active lanes, with their status-hue hit counts
 * pinned (see the E3/E7 ledger ticks in the ux-overhaul tasks.md).
 * Files leave this list as their owning lanes migrate them; the pinned
 * counts make any drift — fix OR new debt — a deliberate ledger edit. */
const ZONE_CONFLICT: Record<string, number> = {
  'src/components/analytics/LastRunsStrip.vue': 1,
  'src/components/analytics/MilestoneSourcesCard.vue': 2,
  'src/components/dashboards/BoardWidgetView.vue': 1,
  'src/components/dashboards/DashboardFilterBar.vue': 1,
  'src/components/dashboards/DashboardGridEditor.vue': 2,
  'src/components/dashboards/DashboardRuntime.vue': 3,
  'src/components/dashboards/DashboardSettingsPanel.vue': 10,
  'src/components/dashboards/WidgetRenderer.vue': 1,
  // read-only report view: its status-TRUE surfaces (.rp-btn.danger
  // — review-verified) ride the same file-level exemption as its
  // ledgered intent sites. The .rp-badge.failed/.broken/.passed
  // variants (6 hits) moved to src/styles/detail-chrome.css (the
  // shared scoped chrome, V3-0 follow-up micro-lane) — styles/*.css
  // sits outside this .vue scan by design (that dir is token
  // definitions; detail-chrome.css is the one consumer rules file
  // there, flagged in the follow-up lane report).
  // fix-one-shell C2: 14 → 13 — the boot error became the shared
  // ResourceState (neutral copy, no status hue; its 2 reads went away)
  // add-message-search: 13 → 16 — the report search bar's message
  // chips (.rp-tagchip.is-message bg/border/text) were status-TRUE
  // usage (a failure-message filter reads as the failed lane).
  // fix-filter-round-2: the search bar became TorFilter (run-results
  // context) and the message chips became standard value chips —
  // 16 → 12, riding this file's pinned count.
  'src/views/TestRunReportView.vue': 12,
  // fix-case-view: 3 → 2 — the redesign dropped the flaky micro-bar
  // (the flaky% moved into the row's meta line, plain text); the stale
  // badge keeps its two status reads (the not-seen window reads as the
  // failure family, the pre-redesign posture)
  'src/views/CasesView.vue': 2, // .row-badge.stale text + border
  'src/views/DashboardsManage.vue': 6,
  'src/views/DashboardBoardView.vue': 1,
  'src/components/defects/tabs/LinksTab.vue': 1, // .lks-err (the add-bar failure line — the IssuesTab carryover)
  'src/components/defects/compare/CaseRunGroups.vue': 7,
  // fix-web-red-set row 122 (lane A1's reading, 2026-11-30): the
  // preferences foundation (01082288) landed after this ledger with
  // status-hue readers the gate never saw under quarantine's first
  // error line. The files are lane F's (add-ui-page-anatomy, wave 4:
  // preferences/**): whether the connection state chips and the
  // test-connection line are status-TRUE (a state the hue names) or
  // intent debt (the token each should become) is F's classification,
  // made when its lane touches the files; the pin makes any drift a
  // deliberate edit. The ok line (.field-ok, the field's validation
  // success) reads as intent by the audit major #9's own words
  'src/components/preferences/ConnectionDataSection.vue': 5,
  'src/components/preferences/ProfilePasswordSection.vue': 1,
}

describe('status hues never carry UI intent (explicit-allowlist gate)', () => {
  it('every --color-status-* reader is explicitly ledgered (status-TRUE, pending, or zone-conflict)', () => {
    const offenders = scan().filter(
      (r) =>
        !(STATUS_TRUE[r.file]?.[r.selector] ?? false) &&
        !(PENDING_MIGRATION[r.file]?.[r.selector] ?? false) &&
        !(r.file in ZONE_CONFLICT),
    )
    expect(
      offenders.map((o) => `${o.file}:${o.line} [${o.selector}]`),
      [
        'a selector reads a status hue without a ledger entry.',
        'If it carries a test-result status/verdict/status-conditioned',
        'data: add it to STATUS_TRUE with a reason. If it is UI intent',
        '(error/danger/success/warning/destructive/decorative): migrate',
        'it to --color-intent-* — do NOT allowlist it.',
        ...offenders.map((o) => `${o.file}:${o.line} [${o.selector}]`),
      ].join('\n'),
    ).toEqual([])
  })

  it('no dead ledger entries: every allowlisted selector still exists, every conflict count is exact', () => {
    const found = scan()
    const foundSelectors = new Set(found.map((r) => `${r.file}||${r.selector}`))
    const stale: string[] = []
    for (const [file, sels] of Object.entries(STATUS_TRUE))
      for (const sel of Object.keys(sels))
        if (!foundSelectors.has(`${file}||${sel}`))
          stale.push(`STATUS_TRUE ${file} [${sel}] no longer reads a status hue — remove the entry`)
    for (const [file, sels] of Object.entries(PENDING_MIGRATION))
      for (const sel of Object.keys(sels))
        if (!foundSelectors.has(`${file}||${sel}`))
          stale.push(`PENDING_MIGRATION ${file} [${sel}] no longer reads a status hue — migrated? remove the entry`)
    for (const [file, want] of Object.entries(ZONE_CONFLICT)) {
      const got = found.filter((r) => r.file === file).length
      if (got === 0) stale.push(`ZONE_CONFLICT ${file} has no status-hue readers — remove the entry`)
      else if (got !== want)
        stale.push(`ZONE_CONFLICT ${file}: ledger pins ${want} hits, found ${got} — update the pin with the migration`)
    }
    expect(stale.join('\n')).toBe('')
  })

  it('the reader catches the review\u2019s proving mutations (incl. one-line rules)', () => {
    const fixture = [
      '<template><i class="state-icon" /></template>',
      '<style scoped>',
      '.err-wrap .state-icon {',
      '  color: var(--color-status-failed-text);',
      '}',
      '.merror { color: var(--color-status-failed-text); }',
      '.verdict-cell.failed {',
      '  color: var(--color-status-failed-text);',
      '}',
      '/* .comment-status-failed { color: var(--color-status-failed-text); } */',
      '</style>',
    ].join('\n')
    const readers = statusHueReaders('src/fixture/Fixture.vue', fixture)
    // every mutation the review ran, captured — including the one-line
    // rule the old parser mis-attributed to the previous selector
    expect(readers.map((r) => r.selector)).toEqual([
      '.err-wrap .state-icon',
      '.merror',
      '.verdict-cell.failed',
    ])
    // template lines and comments are never readers
    expect(readers.every((r) => r.line > 2 && r.line < 10)).toBe(true)
  })
})

// U4 (openspec refine-shell-and-tables, R8 and R9): a status in a row is the
// dot and the word (TorStatusLabel); the filled pill (TorStatusChip) is a
// head's. The scan names every mount of the pill and counts them, so a pill
// back in a row host reds, and so does a second one in a head's file.
describe('the filled status pill stands in heads alone (U4)', () => {
  const PILL_MOUNTS: Record<string, number> = {
    // the heads: the test run report's, the detail header's, the two cards'
    'src/views/TestRunReportView.vue': 1,
    'src/components/ui/TorDetailHeader.vue': 1,
    'src/components/entity/cards/RunCard.vue': 1,
    'src/components/entity/cards/CaseCard.vue': 1,
    // RETURNED to the queue (refine-compare-row-statuses): two rows that
    // still wear the pill; each entry leaves with that change
    'src/components/defects/PatternEditor.vue': 1,
    'src/views/ReportCompareView.vue': 1,
    // the styleguide's specimen of the pill itself
    'src/views/styleguide/sections/TorStatusChip.vue': 1,
  }

  const sources = walkVue(SRC).map((file) => ({
    file: 'src/' + file.slice(SRC.length + 1),
    text: readFileSync(file, 'utf8'),
  }))

  it('TorStatusChip is mounted by the named heads and returned rows alone', () => {
    const found: Record<string, number> = {}
    for (const { file, text } of sources) {
      // the primitive's own file paints the class; it mounts nothing
      if (file === 'src/components/ui/TorStatusChip.vue') continue
      const template = text.replace(/<!--[\s\S]*?-->/g, '').replace(/<script[\s\S]*?<\/script>|<style[\s\S]*?<\/style>/g, '')
      // the tag in either case, and the class written by hand
      const mounts = template.match(/<(TorStatusChip|tor-status-chip)(?![\w-])|class="(?:[^"]*\s)?tor-status-chip(?:\s[^"]*)?"/g)
      if (mounts) found[file] = mounts.length
    }
    expect(found).toEqual(PILL_MOUNTS)
  })

  it('no .mst-verdict rule or class remains: the bordered pill is retired', () => {
    expect(sources.filter((s) => /mst-verdict/.test(s.text)).map((s) => s.file)).toEqual([])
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
    for (const file of walkVue(SRC)) {
      const text = readFileSync(file, 'utf8')
      if (/var\(--color-(danger|border|border-focus),\s*#/.test(text)) {
        offenders.push(file.slice(file.indexOf('src/')))
      }
    }
    expect(offenders).toEqual([])
  })
})
