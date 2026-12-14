## Context

The user's third round (6 screenshots; wording is law). The compare
design below is the Opus designer's verdict (full transcript in the
designer lane's activity); the competitive research confirmed no other
devops platform has a per-test content-level compare (Cypress Branch
Review is the closest — polish benchmark; Allure TestOps/ReportPortal/
TestRail are status matrices).

## The compare design (item 9)

One page, two modes: /projects/:p/testruns/:run/compare?base=:baseRun
&mode=diff|dual#:caseId. Default base = previous finished run under
the history policy. Header: both run selectors ARE the item-6
RunSwitcher (role=base|current, exclude props) + ⇄ swap + the delta
strip (each count a filter button). DIFF mode: the resizable split;
left = the change list (tabs Changed/All/Added/Removed; rows grouped
Newly failing → Fixed → Still failing → Content-changed → Unchanged
collapsed; the two-status cell via TreeItemIcon; name + full-ID
subtitle + duration delta; pairing by caseId, stableKey fallback);
right = CompareResultsView's body in the item-1 anatomy (identical
sections collapse to one line; arrows step the list). DUAL mode: two
standard report panes (ReportPane extraction from the 3110-line view —
the big refactor), caseId-LINKED selection (chain toggle), counterpart
empty states, shared grouping/filter/sort while linked, anchor-synced
scroll, <1280px → Base/Current tabs.

## Attachment compare by kind (reuse-first — the parity law)

- ImageDiff IS EXPORTED by web-components (modes actual/expected/diff/
  side-by-side/overlay incl. the slider curtain) → REUSE (relabel
  Base/Current via i18n); canvas pixel-diff util feeds its diff prop
  (unlocks the diff mode for any two screenshots); OnionSkin.vue is
  the ONE custom image mode; ImageCompare.vue wrapper pins
  side-by-side default (upstream lacks initialMode).
- TextCompare.vue rebuilds Allure's TestResultDiff anatomy (unified/
  side-by-side, chars/words/lines — jsdiff, the library Allure uses;
  package.json addition, single-owner); CodeViewer ×2 synced = the
  default text mode; the Error section reuses it.
- Other kinds: side-by-side via the existing per-kind renderers.

## Phases (tasks mirror)

C1 attachment compare (owns package.json) → C2 direct-compare restyle
(same files as C1, sequential) ∥ C3 the run-pairing API (SQL join on
case_id, cursor paging, transition classes, default-base resolution,
adversarial: cross-project 404, hidden respected) → C4 the page+Diff
(needs C2+C3+item-6) → C5 ReportPane extraction (after items 1-8) →
C6 Dual mode → C7 polish+docs+the trailing-slash 404 fix.

## Research answer (competitive)

No platform does per-test content-level compare. Ours uniquely:
framework-agnostic, content-level (steps/error/properties/
attachments-by-kind), image slider/diff/onion (elsewhere only in
visual-testing products), dual-report linked selection, defect-aware
delta, self-hosted.
