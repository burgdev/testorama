# The audit's fix candidates — the L1-L20 ratchet bridge (task 4)

THE RULE (tasks.md task 9, the spec's law): every finding below is a
LAW VIOLATION found by the sweep (and, where noted, by the standing
suite's own cells) that gets its own FIX CHANGE through the pipeline —
spec'd, zone-mapped, reviewed, before/after evidence at both themes
and all three widths. **Nothing is ever side-fixed from the audit
lane.** The standing suite pins ONLY what a fix change lands; when a
candidate's fix lands, its lane extends the pinning specs and deletes
the matching known-list entries.

## S-C8 — the run's Defects tab aria vs the two-number badge (label-content-name-mismatch, NEW, unmasked by the fix lane's fresh-seed gate run)

- element: `#pane-tab-defects` (TestRunReportView's pane tab)
- law: L7-adjacent + WCAG 2.5.3 (label-content-name-mismatch, serious)
- measurement: the tab's two-number badge (fix-mobile-parity-2's
  landed grammar, the owner's report 3) shows BOTH numbers
  ("Defects 2 · N") while `aria-label="Defects: 2 suggestions"`
  carries only the suggestions half — the visible defects number is
  not part of the accessible name. Seed-state dependent: it fires
  only when the run carries defects AND suggestions (the aged dev
  DB hid it; the canonical fresh seed shows it on ci-nightly#1).
- standing-gated: key-report-light's known entry (owner: this
  pipeline); the fix change makes the aria sentence carry BOTH
  numbers (or drops the label and lets the visible text name the
  tab) and deletes the entry.

Sources: the smoke run's FINDINGS.md
(.review/screens/smoke-9255f74c/FINDINGS.md — canonical L-ids per
web/tests/designLaw/laws.ts) + one live finding made by the standing
suite's own journey cell (S-C1). Ordered by severity class.

## BLOCKED — the two undelivered standing-suite items (the opus fix
round's accounting; the owner's wording carried verbatim, never
dropped — each unpins only when its owning fix change lands)

1. THE OVERFLOW-UNIFORMITY UNIT SPEC — the owner's directive (the
   proposal's standing-suite law, verbatim): "The unit specs: the
   responsive-ladder figure law, the dropdown width laws, the badge
   grammar, the fold composable, the overflow uniformity — vitest, in
   just check." BLOCKED because there is no LANDED uniform-overflow
   law to pin yet: the class is still finding-shaped (S-C2's sideways
   scroll on the vendored-viewer routes + the long-text fixtures the
   sweep surfaced) — per task 9's rule ("the specs pin only LANDED
   fixes, never known-failing") the spec ships WITH S-C2's fix
   change, which owns the zone and lands the rule these tests then
   pin.
2. THE ≥90vw-PANEL E2E — the owner's directive (verbatim): "The e2e
   journeys: the matrix cells that regression-matter (dropdown open
   at 390px asserts ≥ 90vw panel; the pills at the compact rung; the
   dark-theme contrast pairs) — Playwright, in the journey tier."
   BLOCKED on S-C4: the panels that would carry the assertion
   (dashboard-switcher at 38vw, new-dashboard-start at 84vw) are the
   KNOWN-FAILING population — the cell would red the gate on seed
   day. It ships with S-C4's fix change (the content-sized-grammar
   panels like the switcher are already pinned: floor measured in the
   journey cell, props pinned at unit level; the spec's scenario
   names both grammars).

## S-C1 — the switcher menu's 90vw CEILING does not render (NEW, found by the standing suite)

- element: `.tor-switcher-menu` (App.vue's project switcher menu)
- law: L16-adjacent (panel width) + L11-adjacent (overflow)
- measurement: the menuProps WIDTH key `min(90vw, max-content)` does
  not survive Naive's own style binding — the rendered panel's inline
  style carries ONLY the `min-width: 240px` half. With a long-named
  project the menu measures **859px on a 390px viewport** (content-
  sized, unclamped). The floor half IS landed and pinned
  (journey cell 1 + dashboardCrumb.spec.ts).
- reproduction: create a project with a >60-char name on any seed,
  open the breadcrumb switcher at 390.
- fix shape (for the fix change to rule): an unscoped CSS rule
  (`.tor-switcher-menu { width: min(90vw, max-content); }`) instead of
  the menuProps style key — the class already rides the panel.
- NOTE (demo state): the probe project
  `audit-cell-switcher-1795520973334-…` is stuck in the DEMO database
  — the HTTP API has no project-delete (only the admin space-unassign
  route). DB-level cleanup or a DEMO_FORCE re-seed removes it; it is
  inert otherwise. BLOCKED on an owner call.

## S-C2 — horizontal overflow on the vendored-viewer routes (the page scrolls sideways at 390)

- element: documentElement — report-external (light AND dark, 390):
  scrollWidth 669 > 390; report-compare (light AND dark, 390):
  scrollWidth 396 > 390
- law: L11-adjacent + L8
- fix: contain the vendored viewer's page (the same contain:paint
  class the lists surfaces got in the fable Block 0 lane).

## S-C3 — the contrast debt (axe color-contrast, serious)

All measured by the sweep on the demo; the first three are now
standing-gated by the axe cells (audit-*-light scans + known entries
— a fix change deletes its entry when it lands):

1. the vendored viewer iframe's time label
   (`.styles_item-info-time__fWpPK`, report-compare, BOTH themes, all
   widths) — L7-adjacent. Plus the same iframe's unnamed layout
   toggles (button-name ×2) and the bare shell's unlabeled run-picker
   input (label ×1) — surfaced by the standing cell.
2. `.pvt-c-dur` (compare-matrix durations, light, all widths) —
   L7-adjacent.
3. `.badge` (settings-global-links count badges, BOTH themes) —
   L7-adjacent.
4. `.bt-label` (compare-history/matrix/defect, dark, all widths) —
   L7-adjacent.
5. `.tgp-value` (the group-by picker's unset value, light: board,
   board-edit, testruns, landing; 4.0:1 on the token tint) —
   L7-adjacent; S6b's zone.
6. `.addrow-lbl` (settings-global-variables, light) — L7-adjacent.
7. `button[data-testid="pref-reset"]` (preferences-connection, both
   themes) — L7-adjacent.
8. `.mode.on > .mode-hint` (settings-project-general, light) —
   L7-adjacent.
9. `button[data-mode="occurrence"]` (settings-global-defects, dark),
   `button[data-qual="off"]` (settings-global-labels, dark) —
   L7-adjacent.
10. `.quiet-toggle` (cases, dark) — L7-adjacent; S5's zone (already
    known-listed in the visual tier).
11. the open-state spans (settings-global-milestones labels,
    preferences-notifications labels/em, light+dark) — L7-adjacent.

## S-C4 — dropdown panels under 90vw on mobile

- `dashboard-switcher` (landing, 390): panelWidthRatio 0.379 (38vw) —
  L16-adjacent (the mobile panel law).
- `new-dashboard-start` (dashboards-manage, 390): 0.841 (84vw).
- the styleguide demo popovers (sg-torsheet/sg-tordialog, 390):
  0.764 (76vw) — demo surfaces; rule with the designer whether the
  styleguide's own fixtures adopt the 90vw law.

## S-C5 — touch targets under 44px at 390 (coarse pointer)

- the styleguide CHROME (sg-* sections, 32-40 boxes each: the header
  toggles, the section nav) — L14 + L8-adjacent; one styleguide fix
  change covers the shared chrome.
- product surfaces (light 390): landing (4), projects (8), space (3),
  dashboards (4), dashboards-manage (4), board (14), board-edit (14),
  board-widget (7), … the full per-page lists live in FINDINGS.md —
  L14 + L8-adjacent; cluster per zone for the fix changes.

## S-C6 — the trigger keying debt (L9-adjacent, inventory completeness)

28 unkeyed triggers (no data-testid) across the five scanned families
— the full list with file:line lives in FINDINGS.md's "Trigger keying
debt" section (CaseMembersPanel, RunsGroupHeader, OverviewTab,
TorFilter, TorFilterValueStep, TorGroupByPicker, MilestonesTable,
NotificationsSection, ComposedResultDetail, MetadataSection,
FacetMenu, the settings editors, TorEntityId, TorToolbarMore ×3, the
styleguide fixtures). One mechanical fix change keyed by family.

## S-C7 — nested-interactive on the defects bars plot (data-state)

`svg[role=img][data-testid=defect-bars-plot]` containing focusable
`rect[data-testid=defect-bar]` — fires in the visual tier's
key-defects-dark scan whenever the journey DB carries merge-journey
defects (proven pre-existing at HEAD by stash A/B on 2026-11-24). The
plot's zone owns the fix (focus on the svg OR the rects, never both).
