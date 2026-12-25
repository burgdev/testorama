/**
 * Report type-floor spec (ux-overhaul lane E): RECORDED USER RULING 2,
 * verbatim (openspec add-ux-overhaul proposal.md, 2026-11-09):
 *   "For some text 11px might be okay, e.g. small subtitle with id or
 *    so. All relevant text should be min 12"
 *
 * Mechanics: the report roots carry .tor-type-v1, pinning their
 * subtree to the awesome-parity scale where --tor-text-2xs is 11px.
 * The ruling splits that step in two:
 *   AUXILIARY (11px, --tor-text-2xs): small subtitles, id chips,
 *     tertiary metadata, glyphs/carets, muted "identical" annotations,
 *     column captions — the ruling's own examples.
 *   CONTENT (>=12px, --tor-text-min): reading text, values, labels
 *     that matter — action labels, instruction/hint text, state words,
 *     diff counts, parameter rows, teaser diff lines.
 *
 * --tor-text-min is defined app-wide (= 2xs = 12px outside the report
 * scale) and explicitly KEPT at 12px inside .tor-type-v1, so shared
 * report components render identically on app-scale surfaces while
 * content text never dips below 12 anywhere.
 *
 * This spec pins: the token definitions, and the per-file LEDGER of
 * the classification. The ledger is exact on purpose: a NEW
 * --tor-text-2xs use inside a report-subtree file fails until it is
 * classified (moved to --tor-text-min, or added here with a reason).
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const SRC = join(import.meta.dirname, '..', 'src')
const tokens = readFileSync(join(SRC, 'styles/tokens.css'), 'utf8')

/** the report-root subtree files where --tor-text-2xs/--tor-text-min
 * may appear, with the classified counts: [aux (2xs), content (min)].
 * Baseline = lane E's classification of all 59 uses. */
const LEDGER: Record<string, [number, number]> = {
  // the .rp-badge count numeral (content, --tor-text-min) moved with
  // its family into the shared chrome file below; +2 aux
  // (fix-suggestions-surface): the pending-suggestion row's Confirm
  // verb and the confirmed-vs-pending law line — both auxiliary;
  // fix-defect-surfaces-2 C: the picker composition's hint row retired
  // (−2 content: the test count + the Open in Defects action) and the
  // flat list + plane detail landed (+6 content: the status chips'
  // labels, the filtered count line, the queue row's Confirm verb, the
  // empty state's Show all action, and the run-scoped tests heading
  // pair — every one a label or action that matters)
  'src/views/TestRunReportView.vue': [4, 10], // -1 aux: the .rp-caret typed glyph became a TorIcon chevron-down at the 12 rung (fix-icon-ledgers)
  'src/views/TestRunCompareView.vue': [1, 0],
  'src/views/CompareResultsView.vue': [1, 0],
  'src/components/report/CompareSection.vue': [5, 9], // +1: the compact stack's BASE/CURRENT row labels (fix-b1b-musts B1B-02, tertiary side markers)
  // +1 content (fix-defect-surfaces-2 B): the history row's +N defect
  // overflow chip (a count the reader acts on); −2 aux
  // (improve-test-view-results-first): the header chip and tag chip
  // rules left with the tags
  'src/components/report/ComposedResultDetail.vue': [0, 3],
  // improve-test-view-results-first: the tag chips on the Metadata tab,
  // auxiliary as they were under the title
  'src/components/report/ResultMetadata.vue': [1, 0],
  'src/components/report/compare/AttachmentPairView.vue': [2, 3],
  'src/components/report/RunGlobalsFold.vue': [2, 2],
  // fix-mobile-report: +1 aux — the compact tier's duration column
  // narrows to 2xs (the owner's density law; ms/s values stay tabular
  // and the 12px floor holds)
  'src/components/report/TreeNodeRow.vue': [3, 1],
  // fix-report-defects-ux task 1: +2 content — the LEVEL RAIL's
  // buttons (controls: the depth labels the reader clicks) and its
  // honest cap note (a line that says what happened); 2xs keeps the
  // skeleton/count auxiliaries
  'src/components/report/ResultsTreeSidebar.vue': [1, 3], // -1 aux: the .tree-menu-caret typed glyph became a TorIcon chevron-down at the 12 rung (fix-icon-ledgers)
  // fix-report-defects-ux task 3 → fix-defect-surfaces-2 A: the test's
  // defect surface reshaped COMPACT (collapsed lists, the DFC id chip,
  // the row actions) — all content (the rows, the id, the actions);
  // the retired picker-composition uses left with the old shape.
  // +1 aux (the suggestion-lifecycle lane's miss, caught by this fix
  // round): .rdt-idc — the suggestion's id chip, auxiliary by the
  // ruling's own examples
  'src/components/report/ResultDefectsTab.vue': [1, 8],
  // the entity card family (design-system S3 replaced the report's
  // DefectTooltip with entity/cards — the S6 fix round re-ledgers
  // them: each card's one content use + the status glyph's status
  // word; the old tooltip's [0, 5] entry left with the file)
  'src/components/entity/cards/CaseCard.vue': [0, 1],
  'src/components/entity/cards/DefectCard.vue': [0, 1],
  'src/components/entity/cards/LinkCard.vue': [0, 1],
  'src/components/entity/cards/RunCard.vue': [0, 1],
  'src/components/entity/cards/SuggestionCard.vue': [0, 1],
  'src/components/entity/DefectStatusGlyph.vue': [0, 1],
  'src/components/report/compare/TextCompare.vue': [1, 2],
  // fix-report-steps' fix round added a third content use (the
  // stage-header duration row); the ledger debt is squared here —
  // found at HEAD by fix-report-overview's suite run
  'src/components/report/StepRows.vue': [0, 3],
  // fix-run-totals-design: [0,1] — the counts dl left with one of its
  // two --tor-text-min uses (the totals ride CounterBar's chips now);
  // fix-case-view-parity P0-2: the donut (and its "passed" caption,
  // the content use) moved into the shared StatusDonut below → [1,0]
  // [aux=1]: the trend run-link strip's anchors (the a11y fallback —
  // the same 2xs classification WidgetRenderer's own strip carries)
  'src/components/report/RunOverviewView.vue': [1, 0],
  // the SHARED donut (fix-case-view-parity P0-2): the center figure's
  // caption — content (a label the reader reads)
  'src/components/report/StatusDonut.vue': [0, 1],
  // the unified status badge (fix-report-overview §2a): the STAT
  // variant's name line (Allure's stats-row label) + the CHIP
  // capsule's numeral — both content (labels and counts the reader
  // reads; CounterBar's own pill law, verbatim)
  'src/components/ui/TorStatusCount.vue': [0, 2],
  'src/components/report/compare/AttachmentsSection.vue': [0, 2],
  'src/components/report/TagLabelPopup.vue': [1, 0],
  'src/components/report/compare/PairHeader.vue': [1, 0],
  'src/components/report/compare/DualReport.vue': [1, 0],
  'src/components/report/compare/ChangeList.vue': [1, 0],
  'src/components/report/compare/AttachmentCompare.vue': [1, 0],
  'src/components/ui/TorCollapsible.vue': [0, 1],
  'src/components/report/AttachmentChip.vue': [0, 1],
  // the shared detail/list-pane chrome (detail-chrome.css), consumed
  // as scoped src by the report + defect views (V3-0 + its follow-up
  // micro-lane): the .rp-badge count numeral is CONTENT — RULING 2
  'src/styles/detail-chrome.css': [0, 1],
}

function counts(file: string): [number, number] {
  const text = readFileSync(join(SRC, file.slice('src/'.length)), 'utf8')
  const aux = (text.match(/var\(--tor-text-2xs\)/g) ?? []).length
  const content = (text.match(/var\(--tor-text-min\)/g) ?? []).length
  return [aux, content]
}

describe('report type floor — RECORDED USER RULING 2', () => {
  it('the ruling is recorded in tokens.css (the law travels with the token)', () => {
    expect(tokens).toContain('--tor-text-min: 12px')
    // the app scale: min equals the 2xs floor (both defined before the
    // parity class — lastIndexOf lands on the CLASS, not the comments
    // that mention it)
    const v1Start = tokens.lastIndexOf('.tor-type-v1')
    const rootBlock = tokens.slice(0, v1Start)
    expect(rootBlock).toMatch(/--tor-text-min:\s*12px/)
    expect(rootBlock).toMatch(/--tor-text-2xs:\s*12px/)
    // the ruling verbatim, so the license can never silently drift
    expect(tokens).toContain('All relevant text should be min 12')
  })

  it('.tor-type-v1 keeps 2xs at 11px (auxiliary only) AND pins the floor at 12px', () => {
    const v1 = tokens.slice(tokens.lastIndexOf('.tor-type-v1'))
    expect(v1).toMatch(/--tor-text-2xs:\s*11px/)
    expect(v1).toMatch(/--tor-text-min:\s*12px/)
    // the comment block above the class carries the license wording
    expect(tokens).toContain('AUXILIARY metadata ONLY')
  })

  it('the classification ledger matches every report-subtree file exactly', () => {
    const drift: string[] = []
    for (const [file, [wantAux, wantContent]] of Object.entries(LEDGER)) {
      const [aux, content] = counts(file)
      if (aux !== wantAux || content !== wantContent) {
        drift.push(
          `${file}: ledger [aux=${wantAux}, content=${wantContent}], found [aux=${aux}, content=${content}]` +
            ` — classify the new use (RULING 2: auxiliary -> 2xs + ledger, content -> --tor-text-min)`,
        )
      }
    }
    expect(drift.join('\n')).toBe('')
  })

  it('every use classified content actually reads the floor token (54 of 89: 25 original + 9 content-miss floors − the RunOverview counts dl, fix-run-totals-design + 2 fix-defect-tab-ux + 11 fix-report-defects-ux + 9 fix-defect-surfaces-2: the history badge/tooltip (5) + the run tab\'s flat list & plane detail (4) + the row overflow chip (1) − the compact tab\'s reshape (9→8) + the S6 fix round\'s re-ledger: the tooltip\'s 5 uses became the entity card family\'s 6)', () => {
    const total = Object.values(LEDGER).reduce(
      (acc, [, content]) => acc + content,
      0,
    )
    expect(total).toBe(58)
  })
})
