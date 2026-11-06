# Add compare refinements: collapse, same-marks, side-by-side focus, Opus simplification

## Why (user asks, verbatim 2026-11-06)

"Another task in the web ui compare mode. Make section (especially)
attachment collapsible. Attachment should be collapsed per default,
if different and text show maybe a few lines .. Better mark when
they are the same. The report side by side mode should only show
the test details and not the test list. Keep the same test list as
in compare mode. The the full compare modes review by claude opus.
I think it may be simplified a bit and easier to use. Some stuff
are sometimes duplicated. Use impeccable for the design. Improve to
see what is the same (steps, attachment) and what not .. In general
i like the view a lot, it is unique"

Owner affirmation: "In general I like the view a lot, it is unique"
- this is a REFINEMENT pass, never a rewrite.

## What changes

1. **Collapsible sections, attachments collapsed by default**: the
   compare detail's sections (especially attachments) become
   collapsible; attachments COLLAPSED per default. When an
   attachment pair is DIFFERENT and textual, show a few preview
   lines inline (a teaser of the diff, not the full body); identical
   attachments stay collapsed to their row.
2. **Same-vs-different marking**: identical units (steps,
   attachments, sections) get a clear "same" treatment; differences
   stay visually dominant. The goal: scan a pair and instantly see
   WHAT differs - sameness is quiet, difference is loud.
3. **Side-by-side report mode focus**: the ReportPane/Dual mode
   shows ONLY the test detail (no embedded test list); the test
   list stays where compare mode already has it (one list, one
   place - kill the duplication).
4. **Opus UX review of the full compare surface** (claude-opus-5-5,
   read-only): simplification, duplicated affordances, ease-of-use.
   Its findings fold into this change (or a follow-up slice if
   structural).
5. **Impeccable discipline**: DESIGN.md tokens, the house patterns
   (C2 disclosure grammar for folds - CollapsibleSection's
   visibility+inert law), the WAI-ARIA combobox/tabs patterns
   already in the compare work.

## Sequencing

Opus review dispatches FIRST (read-only, parallel); the
implementation lane starts on items 1-3 immediately and folds the
Opus findings into its run (structural simplifications may land as
a second slice if the review says so).

## Zone

web/src/components/report/compare/ (PairDiffPane, DualReport,
ChangeList, comparePage, ImageDiff, TextCompare),
web/src/views/{CompareEntryView,TestRunCompareView}.vue, web/tests/.
NOT: web/src/components/settings/, internal/* (fixes-2 + orgs own
the backend tree).

## Out of scope

- The Allure parity oracle (the vendored report) - compare mode is
  OUR unique surface; parity N/A here (the owner said so)
- Backend changes (if a preview needs an API tweak, REPORT it, do
  not cross zones)
