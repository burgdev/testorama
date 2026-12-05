# Tasks: fix-micro-2026-12-05 (the UI half)

THE PIPELINE LAW (AGENTS.md rule 2): this spec is reviewed by opus
BEFORE any implementation is reviewed; the code review (sonnet, by
mutation) and the UI review (opus, on the pairs) run in parallel on
one commit (A10). The lane works in its clone, commits AS THE BOT on
the branch copy and never pushes; the master lands by pathspec.
Commands go through the devtool; `GOFLAGS=-p=4 GOMAXPROCS=4`; one
spec file at a time at two workers; `just lint` once at the end; the
full `just check web` last (the allowed reds: `mobileReportCompact`,
`reportBackNavigation`); the vocabulary gate.

## 1. The spec

- [ ] 1.1 The four artifacts: proposal, design (under 120 lines), this
      list, the three deltas (design-system: L37 and the masks;
      web-ui-defects: the focus laws; web-ui-reports: the legend).
      ORACLE: `openspec validate fix-micro-2026-12-05`.

## 2. The implementation, each item red first

- [ ] 2.1 ITEM 1, the ring: the class off the eight verbs; L37 in
      `designLaw/laws.ts` and `designLaw/scan.ts`; the two registry
      pins read L1 to L25 and L37; the fixtures pair for L37 (it
      flags the pairing in any order and on a multi-line attribute,
      passes the ghost, the danger and the verb without the ring); the
      law's line in `DESIGN.md` and `web/STYLEGUIDE.md`. ORACLE: the
      gate RED on the tree with the law and without the eight edits
      (eight files named), GREEN after; the fixtures green.
- [ ] 2.2 ITEM 2, the create editor: `startCreate` focuses the
      message field, `cancelCreate` returns to New, a landed create
      lands on the created rule's Edit else New
      (`CustomPatternsSection.vue`). ORACLE: `defectsCustomPatterns.spec.ts`
      pins RED first (focus on the body on each path), GREEN after.
- [ ] 2.3 ITEM 3, the delete strip: the pins for Cancel, Escape and a
      confirmed delete; `cancelStrip`'s fallback to the message field
      (`CustomPatternEditor.vue`). ORACLE: the pins RED under the
      mutants (the delete return dropped; `onDeleted`'s focus dropped;
      the fallback dropped), GREEN on the tree.
- [ ] 2.4 ITEM 4, the legend: `RunOverviewView.vue` passes the
      builder's `display.legend = 'hide'` at the compact tier and keys
      the chart by the tier. ORACLE: a pin RED first (the compact tier
      hands the builder no hide mode; a tier flip keeps the chart),
      GREEN after; the pairs at 390.
- [ ] 2.5 ITEM 5, the masks: the two selectors in `SHARED_MASKS`; the
      visual suite before and with the masks; the two `report-*`
      baselines refreshed by grep. ORACLE: the masks pin; the suite's
      two logs (the same two cells fail at the same magnitude, the
      other ten pass); the suite green after the refresh.

## 3. The evidence and the gates

- [ ] 3.1 The pairs: the before binary and the after binary on one
      demo seed (:8681), 1440, 820 and 390, both themes, the clock
      frozen, reduced motion; item 1 with each of the eight verbs
      focused by the keyboard. ORACLE: `$HOME/.tmp-ci/micro-ui-shots/`.
- [ ] 3.2 The gates: each touched spec file alone at two workers;
      `vue-tsc`; the vocabulary gate; `openspec validate`; `just lint`
      once; the full `just check web` last. ORACLE: the logs under
      `$HOME/.tmp-ci/micro-ui-logs/`.
- [ ] 3.3 The report: `_work/briefs/impl-fix-micro-2026-12-05-ui.report.md`
      (the commits, each item with its file:line, test and screenshot
      pair, the web check's line). STOP before the reviews.

## 4. The reviews and the landing (the master's)

- [ ] 4.1 The spec review (opus, two rounds at most, A5).
- [ ] 4.2 The code review (sonnet) and the UI review (opus) in
      parallel on one commit (A10).
- [ ] 4.3 The master lands by pathspec; the committed tree re-checked.
