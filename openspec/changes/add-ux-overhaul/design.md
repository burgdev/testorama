## Context

Phase 1 audit delivered (claude-opus-5-5, 23 screenshots S1-S23, both
themes, awesome pairs on run #20; screenshots under the audit agent's
tool-results dir, referenced by ID below). The full findings text is
preserved verbatim in this file's history (git) and summarized as the
2.x tasks; the audit's own "fix these 5 first" defines batch order.

## The audit's P1 (must)

1. Projects overview `.recent` class collision breaks the highlighted
   row (rename to .recent-runs / tr.is-recent).
2. Unstyled native buttons (nav Collapse toggle, My-preferences unset
   cells) — shared reset + ghost-chip vocabulary.
3. Pass rate has three definitions ((passed+skipped)/total vs
   passed/total vs merged FAILED label) — ONE passRate() = passed/total
   (awesome parity), failed/broken labeled separately.
4. Status colors break the DESIGN law: teal donut for passed, amber
   broken-history dots vs salmon badge, red skip reasons, red flaky
   chip — all from --color-status-*/statusPalette; flaky = amber
   unstable token.
5. Tree selects two rows (parent gets aria-selected) — leaf-only select.
6. 3-dot menu keyboard-dead (arrows, close-on-Enter, menuitem roles,
   aria-haspopup/expanded; Hide gets danger styling).
7. Unnamed controls (error-block buttons, six dots all "failed", NSelect
   loading imgs) — aria-labels, dot names, hidden suffix icons.
8. Settings self-contradiction (default_group_by Effective: suite vs
   Report defaults: Packages; mixed control types) — one source, one
   control per column.
9. Report left pane crowded vs awesome (74% viewport before first test;
   chips wrap; Order full-row; sort-order DATA BUG: test_cart_export_csv
   7th vs awesome 3rd; missing order numbers + 0s durations) — awesome
   tab-and-badge segmented control, inline Sort by, one Group by, sort
   fix, numbers+0s.

## P2 highlights

retry/flaky icon collision; error-block side-stripe ban + mid-gray
trace + centered glyph; ligatures change != / == (assertion text!);
full-size nested card; run-overview duplicate breadcrumbs + bare
hide/delete + per-row hide buttons + non-Plex ECharts; runs-list 56px
rows + spelled-out counters + ~1 + lifecycle noise; cases title/hash/
flakiness-triple; defects default tab + watermarks + fingerprint chips +
23x-vs-8; dashboards nested cards + repeated timestamps + Dashboard/
Dashboards + folder icon collision; settings soon-buttons + raw keys +
four theme controls + spaces picker/copy mismatch; em dashes (banned);
"finished finished by explicit"; CollapsibleSection --tor-motion token
MISSING (never animated!) + grid-template-rows layout animation ban;
missing motion: detail crossfade, live-patch flash, tree reveal,
segment slider.

## P3

theme fade mid-frame; hard-coded 120ms; star toast icon; single-project
recent rail; dead arrows + "16 tests".

## Batch order (the audit's verdict)

Batch 1: P1-1, P1-2, P1-9, P1-4+P1-3, error-block+ligatures — biggest
visual impact. Batch 2: P1 5-8. Batch 3: P2 sweep. Batch 4: P3.
