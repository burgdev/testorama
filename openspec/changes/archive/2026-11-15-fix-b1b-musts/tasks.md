# Tasks

- [x] 1. B1B-01 red + fix: the primary/small classes DEFINED (the app's
      button law — tokens, focus, hover, the design system per DESIGN.md)
      and applied to every user of the class (MilestonesView,
      ReDerivePanel, MilestonesTable row actions, PropertyTypeRegistry);
      show archived becomes a styled toggle, not a native checkbox
      (one shared floor rule in base.css at the consensus tokens — the
      .tor-ghost-chip precedent; scoped copies keep winning on
      specificity. The toggle reads the new shared .tor-check accent
      grammar. Red: tests/buttonLaw.spec.ts + the milestones toggle
      test; green 5/5 + the toggle)
- [x] 2. B1B-02 red + fix: the compare properties diff at 390 renders
      each changed property as two full-width rows (BASE / CURRENT labels)
      — no mid-value truncation; wide layout unchanged
      (CompareSection: @media (max-width: 640px) stack, one column,
      data-side-label row prefixes, overflow-wrap: anywhere; the wide
      three-column grid untouched. Red/green: tests/compareCompact.spec.ts)
- [x] 3. B1B-04: seed the demo with one open + one released milestone
      (the repair/seed pattern); capture the table at both widths
      (web/scripts/demo-seed.sh: Sprint 43 open + Release 1.3 released,
      ci-nightly#3/#1 assigned; idempotent + converging (an unfrozen
      Release takes the PATCH); sweep: milestones-populated-{light,dark}-
      {desktop,mobile} + the named milestones-populated-state entries,
      all scrollWidth PASS)
- [x] 4. B1B-05..08 nices: the empty-table header, the zero-count chips,
      the space-scope empty-state actions + copy, the widget error tokens
      (MilestonesTable thead v-if; TestRunCompareView compact chip
      filter; SettingsView two actions + three rewritten bodies, no
      "space-inheritance"; BoardWidgetView states centered + tokens.
      Red/green: milestones/settingsShell/boardWidgetView/compareCompact
      specs)
- [x] 5. Q6's five-state capture round: cases empty (fresh + filtered),
      storage 403, compare unselected, empty board, milestones with data
      (STATES 11-15 + the manifest-named seeded milestones entry; all
      five verified in-capture, 4 combos each, scrollWidth PASS; the
      board fixture's dead dashboards\? regex repaired — same bug in the
      pre-existing dashboard-empty state #8, fixed and flagged for
      Block 2 coordination)
- [x] 6. Gates: web tests green; the affected surfaces swept (both
      themes, 1440 + 390); copy laws; no new @media widths off the tier
      lines (touched specs green; full suite 2062/2064 with the two
      known load-flaky defects specs passing 75/75 in isolation; eslint
      0 errors; token-lint OK 26 @media on 640/1023; vocab OK; no
      em-dash in UI copy; 196 captures, 0 scrollGate fails, 0 errors)
