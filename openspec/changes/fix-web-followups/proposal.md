# Proposal: fix-web-followups

## Why

THE OWNER'S WORDS (2026-12-06, verbatim): "Do all thd follow-ups." and
"I still see many issues." The master's plan routes the web side of the
follow-ups queue (`openspec/FOLLOWUPS.md`, each item opened there by
name) into this one change: seven items, each read in the code before
this spec was written (design 1 to 7 carry the mechanism, the fix, the
pin and its mutant). The proposal and the design were drafted by a
dead opus lane; its GLM successor re-read every claim in the code
(the scanner's own L21/L22 run over the corpus, each rule beside its
fill), wrote the deltas and the tasks, and corrected or completed six
points (design 1, 4, 5 and 6 mark them CORRECTED; 4 and 7 VERIFIED: six marks
in five sections).

## What changes

1. THE SUMMARY SHEET LOSES A SELECTION (`report-sheet-summary-race`).
   Below the wide tier, a leaf picked under the open run-summary sheet
   (`#summary`) loses its selection: `selectResult` sets `selected` at
   once and pushes `#<rid>` later; the summary watcher runs between,
   still reads `#summary` and REPLACES the hash to `''`, superseding
   the push. The history keeps two identical bare-report entries, so
   one hardware Back after the dismissal is a dead step. The fix: the
   summary segment folds away from what the ROUTE says after the
   navigation, never from the `selected` ref; the selection pushes over
   the sheet (Back returns to the overview sheet, a ruling). The
   quarantined row in `web/tests/reportDetailSheet.spec.ts` lifts.
2. THE COMPACT FRAME AS A TOKEN. `MilestoneCombobox.vue`'s
   `--mst-compact-frame: 108.1px` is a measured value (the report head's
   UI review, P2). The ui/ owner's ruling: a token in the design system.
   The frame is composed in `styles/tokens.css` from the space and icon
   ladders plus one new badge-width token; the badge takes that width.
3. THE MICRO'S QUEUED PINS. Four survivors of the class pin in
   `CustomPatternsSection.vue` (each focus return correct today, no
   assertion kills an explicit no-reveal on it): the landed create's
   else-New fallback (m8), the accepted rule's Edit after the last
   proposal's accept, the toggle fallback, and `cancelRevoke`; a pin
   each, with its reveal. And one product fix: a save refused under the
   armed strip (the dedup 409) drops focus to the body; it lands on the
   error's own verb.
4. THE RATCHET'S RECORDED DEBT TO ZERO. `AUDIT_CLUSTER2_DEBT` (17
   L21/L22 entries in S4, S5, S6, S6b, untouched since 2026-12-04):
   the scanner's own L21 and L22 run over the corpus (21 hits, all on
   the 17 entries, nothing off them) and every rule read beside its
   fill (design 4's table). 13 entries are real findings and
   are fixed (muted text on a fill steps to secondary); 4 entries are
   misreads, each resolved by the true spelling or one narrow grammar
   line (an always-disabled state spelled `:disabled`, a dead font
   reset on an icon-only button, a letterless pseudo-element glyph),
   and one misread site inside a real entry (a fill rule that sets its
   own colour over the muted base) teaches the grammar its case. The
   record and the four slices' L21/L22 lists go EMPTY; the closeout
   block pins every known list empty again, with no exception and no
   new waiver.
5. THE REGISTRY'S EMPTY COPY ON A CLEAN TESTRUN. The report's Defects
   tab shows the registry's project-wide "No defects yet" on a run with
   no defect: the "yet" promises defects to a finished run. The tab
   says what is true of THIS run: the registry takes a host-given copy
   for its unfiltered state alone, and the report passes it from the
   run's own facts (design 5's copy).
6. A DEV-MODE WARNING IN TorPopover. A host that binds the trigger slot
   props AND its own listener for an event the primitive owns (the dead
   tags menu: Vue merges the two into an array, naive-ui calls it as a
   function and the click throws before either runs) gets one console
   warning in dev builds, naming the cause and the fix. The convention
   (`web/styleguide/TorPopover.md`'s "bind the trigger slot props
   verbatim") becomes structural.
7. THE UI-PATHS READER'S PROSE-STRING EDGE. A prose string quoting a
   URL inside a call's argument span ends the forward verb walk early
   (the verb reads as the default GET). No such shape exists in
   `web/src` today (the four literals under `web/src` that quote the
   prefix, a styleguide `hint` attribute and three fixture titles, sit
   outside every call span). RULED A PIN: the walk's "next call site" marker uses
   the reader's own path predicate, and a synthetic case pins it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-ui-reports`: the run-summary sheet yields to a selection without
  losing it (item 1); the Defects tab's empty copy on a testrun (item 5).
- `web-ui-defects`: the customs section's focus returns are revealed on
  every path, and a refused save keeps focus off the body (item 3); the
  registry carries a host-given empty copy for its unfiltered state
  (item 5).
- `design-system`: the compact milestone frame is a token (item 2); the
  audit-cluster-2 debt is closed and the known lists are empty with no
  exception (item 4); TorPopover warns on a merged trigger listener
  (item 6).
- `ci-release`: the UI-paths reader's verb walk ends only at a path
  literal (item 7).

## Impact

Web only, plus one Go test file (`internal/server/it_ui_paths_golden_test.go`,
the reader; no product Go). No API, schema or migration change; the
OpenAPI golden is unchanged. Files: `views/TestRunReportView.vue`,
`components/milestones/MilestoneCombobox.vue`, `styles/tokens.css`,
`components/defects/{CustomPatternEditor,RegistryLane}.vue` (the
section's own file is pinned, not edited),
`components/ui/TorPopover.vue`, the 17 debt files (design 4), the
design-law gate, scanner, fixtures and known files
(`web/tests/designSystemLaw.spec.ts`, `web/tests/designLaw/scan.ts`,
`web/tests/designSystemLaw.fixtures.spec.ts`, the four known files),
the focused specs; docs: `DESIGN.md`, `web/STYLEGUIDE.md`,
`web/styleguide/TorPopover.md`, the audit chapter. The quarantine
check reads one annotation fewer (2 to 1). Two files of item 4
(`DashboardFilterBar.vue`, `TestRunsView.vue`), `DESIGN.md`,
`web/STYLEGUIDE.md` and two keyViews baselines are shared with
`improve-dashboards` (design 8's zone map).
