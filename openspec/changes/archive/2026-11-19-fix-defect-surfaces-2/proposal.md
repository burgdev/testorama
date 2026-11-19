# The defect surfaces, corrected (the owner's re-read + the Opus brief)

## Why (the owner, 2026-11-19, verbatim)

"Defects was miss understood. The defects shown in a test details do
not need the test runs on the right. Just add as title with a
collapsed list. Maybe also add it to the history as badge [(BUG ICON)
dfc_01M7TM] use short defect id), on click show defect tooltip (create
a defect tooltip component). On the other hand I want a list of tests
with the defect in the main defect tab for a test run. No drop down
menu, just a list with all defects (confirmed and suggestion) with
same or similar filters as in the main defect view. When I select a
defect show the defect details on the right, including a list with all
tests in this test run (under test run tab)."

And the short-id decision (verbatim): "yes, use collision-safe DFC- +
last-7 like the runs. This is actually the default format for our ULID
when displayed somewhere (add it to the agent.md file)" — now AGENTS.md
rule 9 (the ULID display law).

## The corrected design (the Opus brief, validated)

### A) The test detail's Defects tab — COMPACT
- The run-history rail is REMOVED entirely (it duplicated the History
  tab next door): loadHistory/openHistoryRow and their template go.
- Two collapsed lists under headings: Defects (n) and Suggestions (n)
  (the existing report/CollapsibleSection): rows = DefectStatusGlyph +
  short id (DFC-2S4RW67) + title + n×; expanding shows state, category,
  the consequence sentence, the inline actions (Confirm stays visible
  on collapsed suggestion rows — one click; the tier law unchanged),
  and "Open in Defects".
- "Sample failure" drops (the Summary tab owns that error);
  "Tests with this defect" drops (moves to the run-level tab).

### B) The history badge — on the History tab rows
- Each history row (ComposedResultDetail's historyRunRows, one per
  test run) carries the defect badge: bug icon + DFC-short id; click
  opens the reusable DefectTooltip (glyph, title, state, occurrence
  count, the deep link); full id in the title attribute.
- DATA: the case-results response items gain defects?: {id,state}[] —
  one batched defect_occurrences WHERE result_id IN (...) query
  (ix_occurrences_result covers it) in internal/query; the OpenAPI
  schema updated. Suggestions in a later round (would need the
  per-result join on the queue).

### C) The run's Defects tab — the main view's shape
- No dropdown: delete report/DefectPicker.vue and the report view's
  occurrence walk, membership law, defectTestsCache, and the duplicate
  suggestions markup (~1907-2060, ~3674-3900).
- A flat list: defects occurring in this run (the hidden non-removable
  testrun== scope) + this run's pending suggestions via
  buildUnifiedRows(defects, queue, []); the same chips and defaults as
  the main Defects view (Open/Closed/Suggested; no Muted) + the
  defects-context TorFilter; suggestions in the blue clock state.
- Selecting a defect shows the FULL DefectView — at the SAME right-pane
  location where a test's detail renders (the owner, mid-lane: 'Defect
  details needs to be at the same location the test details are (defect
  in test runs). Use same style for the buttons as in the defect view.
  You probably can use the same component(s)..') — including the tests
  in this testrun (the run-scoped occurrence list). The action buttons
  reuse the main defect view's own components (the reference screenshot:
  _work/defect-ux-2/2-defect-view-buttons.png).

### D) The two-line rows + the run tab's bulk actions (the owner,
mid-lane, verbatim): "I think it is better to use two lines for
defects (in all lists with defects), you can show information better.
In a testrun I should also be able to merge, delete and mute defects
(with checkboxes, same as with the main defect view)."

- EVERY defect list row goes two-line: line 1 the identity (glyph +
  short id + title), line 2 the supporting facts (state, occurrences,
  last-seen, category per surface) — the main registry, the run tab,
  the compact tab, any picker.
- The run's Defects tab carries the bulk actions — merge, delete,
  mute — with checkbox selection EXACTLY as the main defect view does
  it (its own components and rules reused; the suggestion-vs-defect
  applicability follows the main view's rules).

### E) The owner's third refinement (verbatim, mid-lane)

- "Dont use collapsed list for defects, just show the full (flat)
  list, usually a test does not have too many defects. If more than
  10 defects show filters (same as in other defects lists)."
- "The tooltip should float. Use same tooltip as in the history tab.
  In the tooltip the long ID is shown, always use the short ULID for
  anything shown in the ui."
- "Why can I only edit the signature for confirmed defects and not
  suggested?" — investigate; fix the asymmetry or explain it.
- "The defect tab only shows when I click (should be loaded when
  opened). Also in the history I dont see the defect tabs (only when
  opened)" — the defect data + badges load eagerly with the detail/
  history, not on first tab open.
- "Hierarchy buttons are wrong order, Suites is lowest level, needs
  to be last. And also update the toggle, e.g. when I manually close
  everything." — the rail order coarse-to-fine ending at Suites; the
  marks re-derive on manual expand/collapse.

## Capabilities

ui-shell: the test's defect surface is compact (collapsed lists), the
history rows carry the DFC badge with the reusable tooltip, and the
run's Defects tab mirrors the main defects view with the run-scoped
tests list.


## Mid-flight owner refinements (2026-11-19, verbatim)

1. "Defect details needs to be at the same location the test details
   are (defect in test runs). Use same style for the buttons as in the
   defect view. You probably can use the same component(s).."
   → the run tab's detail rides the report's right detail plane; the
   full DefectView (its own buttons/tabs) mounts there.

2. "I think it is better to use two lines for defects (in all lists
   with defects), you can show information better. In a testrun I
   should also be able to merge, delete and mute defects (with
   checkboxes, same as with the main defect view)."
   → two-line rows in every defect list (line 1: glyph + DFC short id
   + title; line 2: state · occurrences · last-seen · category); the
   run tab mounts the main view's own RegistryLane (checkboxes + the
   bulk bar; "delete" = the registry's invalid transition — there is
   no hard-delete endpoint); the bulk handlers live in ONE composable
   (useRegistryBulk) shared by both views.

3. a) "no collapsed lists… the FULL FLAT list of the test's defects +
   suggestions (a test rarely has many). Only when >10 defects: show
   the filters, same as the other defect lists."
   b) "the SHORT ULID for anything shown in the UI… the long id only
   in title attributes" (the tooltip's id line reads DFC-<last 7>).
   c) "Why can I only edit the signature for confirmed defects and
   not suggested?" — investigated: the pattern store is defect-scoped
   (PatternEditor requires a defect id; save/preview/absorb all key
   on it; a suggestion's regexes are client-generated, nothing stored
   exists to edit). Reported to the owner; the symmetric fix is a
   confirm-with-pattern follow-up (edit on the suggestion → confirm
   applies the pattern to the created defect).
   d) EAGER LOAD: the defect data loads when the test detail opens
   (the tab badge immediate); the history badges render with the
   history.
   e) THE HIERARCHY RAIL: Suites (the all-open position) LAST,
   coarse-to-fine; the marks RE-DERIVE from the actual open set
   (manually closing everything clears them).
