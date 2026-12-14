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
   attachment pair is DIFFERENT and textual, a teaser of the first
   diff hunk shows inline (one context line + a few changed lines,
   never the full body) with a quiet "show full diff" affordance;
   identical attachment pairs stay collapsed to their row and fetch
   NO bytes until inspected. Different-image pairs preview a small
   thumbnail pair with "Open compare"; differences order first,
   identical attachments group last in one quiet collapsible group.
2. **Same-vs-different marking** (rule: identical = a count or one
   quiet muted mark; a difference gets the hue, the space and the
   first position): identical sections collapse to a muted "=
   identical" line (never green); identical steps render one muted
   dot, fully identical subtrees auto-collapse behind "N identical
   steps"; one-sided rows carry the FULL tint plus a gutter glyph
   (the old 50% dimming reversed); identical errors render once
   with "same on both sides"; sections open changed-first with an
   "N identical · show" summary row; ONE chevron glyph across the
   compare surface.
3. **Side-by-side report mode focus (the review's S3)**: the
   side-by-side mode shows ONLY the test details
   (ComposedResultDetail x2 under a shared compact pair header that
   carries the pager); the compare-mode change list stays mounted
   in BOTH modes — the ONE list. The pane-embedded lists and their
   machinery (chain toggle, shared browser states, scroll sync,
   rail; ~190 lines in DualReport) plus ReportPane/reportPane are
   deleted.
4. **Opus UX review of the full compare surface** (task 4, landed:
   opus-review.md): its fold-in verdicts are items 1-3 plus the
   simplifications below; the structural leftovers are specced as
   the follow-up slice.
5. **Impeccable discipline**: DESIGN.md tokens, the house patterns
   (C2 disclosure grammar for folds - CollapsibleSection's
   visibility+inert law), the WAI-ARIA patterns already in the
   compare work.

### Fold-in simplifications (the review's verdict)

- S2: one compact 3-line pair header shared by both modes; tiny
  duration deltas (0ms, under 50ms, under 10% of base) hide in the
  header and the list rows.
- S5: text pairs render through TextCompare alone (unified
  default) — the pair|diff segment, its persisted preference, the
  dead synced scroll and the ARIA mismatch all go.
- D3: the duplicate "Open report" link drops (the run crumb
  stays).
- D5: the default-base chip drops (the RunSwitcher mark carries
  it).
- D10: dead code deleted (PairDiffPane's unread identical.*
  fields, docTitle, sectionsIdentical + its signatures, duplicate
  CSS).
- Friction 1: the first pair of the active view auto-selects on
  landing (the hash pinned through the router's replace channel).
- Friction 3: keyboard walk in Diff mode (j/k or arrows on the
  list, arrows in the shared pair header).

## Known gap recorded (the review's finding, deferred)

`comparePage.stepSignature` included step parameters while
`CompareSection`'s step diff ignored them — a pair the API flags
"Content changed" could show every section as identical. The
signature helper is deleted with D10; the underlying gap
(per-step parameter changes are not diffed) is recorded here for
the follow-up slice, never silently dropped.

## Sequencing

Opus review dispatched FIRST (read-only, parallel); the
implementation lane started on items 1-3 immediately and folded
the Opus findings into its run (fold-ins landed with this change;
the structural rest is the follow-up slice below).

## Follow-up slice (deferred, NOT dropped - specced separately)

- S1: strip/tab merge (one filter row; changes the filtering
  model, deep links, many specs).
- D4: the shell breadcrumb hiding (app shell zone).
- Fuzzy step pairing (volatile tokens in names split one step into
  removed+added), the per-step parameter diff (the known gap
  above), a volatile-label list (thread/host noise).
- The dedicated diff-hue token (a DESIGN.md change first;
  "changed" chips keep status-broken tints for now).
- `#stableKey` deep-link alias; unifying/retiring the legacy
  CompareResultsView surface.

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
