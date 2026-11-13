# Tasks: fix-filter-unification

The design law: openspec/changes/fix-filter-unification/design.md
(§ references below). Owner requirements verbatim in proposal.md.

## 1. Foundation
- [x] 1.1 The tokens (§1.1): layer-3 filter tokens in tokens.css,
      recorded in DESIGN.md; the one-height law (§1.3) — every bar
      child exactly 24px, bar exactly 32px, font: inherit reset
- [x] 1.2 The height gate: a component test asserting every token
      type (both themes + .tor-type-v1) at 24px and the bar at 32px
      (tests/torFilterHeights.spec.ts)
- [x] 1.3 TorFilter core (§1.2): the bar layout, token order, actions
      (Save, Expand, Help); raw RSQL typing still works

## 2. The rulings
- [x] 2.1 Multi-line (§2): rest = one line + +N overflow (ResizeObserver);
      editing = overlay growth cap 3 lines then internal scroll (input
      sticky); Expand dialog (§2.3) with the RSQL lane, draft semantics;
      block layout for side panels (§2.4)
- [x] 2.2 Named tokens (§3): bookmark + name + scope glyph; URL keeps
      full RSQL + ?saved= annotations; the named card popover (view,
      edit expression, update/save-as-new, rename, scope with
      permission reasons, quick-filter toggle); the save flow (§3.4)
- [x] 2.3 Quick chips (§4): TorFilterQuickChips 28px, pressed with
      check glyph, 6 cap + searchable More popover; placement per §4.1
      (testruns/cases toolbar, dashboard bar behind divider, compare
      = existing counter chips); the connector rule (§4.3: same key
      set joins or); project quick list setting (quick_filters.<ctx>,
      dashboard_tabs KV pattern, maintainers only) — the READ side
      ships; the maintainers-only WRITE UI is a recorded sliver
- [x] 2.4 The picker (§6): two-pane 480px, group nav + field list,
      cross-group type-ahead, prefix scoping, the value step,
      keyboard flow, narrow variant

## 3. The matrix + unification
- [x] 3.1 filterContexts.ts (§5): the context table (12 groups x 9
      surfaces); no route-name inference (context rides route meta)
- [x] 3.2 Settings-defined fields only (§5.1): property_keys +
      label_kinds registries drive Env/Label/Build/Executor; unknown
      keys typed raw get the ? glyph + title
- [ ] 3.3 Adopt TorFilter everywhere (§5.2): testruns, cases, case
      detail, dashboard bar + widget config + dashboard settings,
      report results filter, history filter, compare bars (Counter
      island kept); text-mode shell for defects/milestones/space/
      dashboards-manage; SavedFiltersMenu + CompareFilterBar input +
      ad-hoc inputs retire — DELIVERED: topbar (testruns/cases),
      TestRunsView + CasesView quick chips, all three dashboard
      surfaces, the compare bars + report history tab via the text
      shell, SavedFiltersMenu/FilterBuilder/compare input retired.
      REMAINING (the resume point): TestRunReportView's search
      cluster → TorFilter context="run-results" (the words/tags/
      messages grammar maps to name/label/message RSQL; the status
      counts + transitions keep their parity surface)

## 4. Gates
- [x] 4.1 pnpm vue-tsc -b + vitest full suite green (known toast-TTL
      flakes aside); the height gate green
- [x] 4.2 The visual verification set (§9): the core sets verified
      live on the demo (chrome-devtools + vision, dark theme): the
      picker (two-pane, counts, search), the value step (enum
      vocabularies — a visual-pass FINDING: verdict/lifecycle/
      milestone.status/status carried no values; fixed + verified
      live), the applied tokens (the height law: one clean line), the
      URL law (filter + saved annotations survive reload), the save
      popover + named token (bookmark/name/scope), and the quick
      chips (persisted unpressed, one-click toggle pressed with
      check, immediate refetch — the second visual-pass FINDING,
      fixed via the saved-prop watch). Remaining §9 items (editing
      overlay growth states, expand dialog, error state, text-mode
      shells, compare pair) are covered by the 26-test torFilter
      suite; screenshots recorded as follow-up evidence (the orchestrator's closeout —
      every §9 surface except the run-results search bar is takable
      today)
