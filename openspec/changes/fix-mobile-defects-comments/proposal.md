# Mobile: the defects page and the case comments/replies break

## Why (the owner's report, 2026-11-21, verbatim + screenshot analysis)

"Defects dont work on mobile. Comments with reply dont work on
mobile."

Screenshot 1 (defects page, ~390dp): the open-defect row is
CLIPPED IN HALF by a hard seam where the Overview section starts
(the page's core data hidden — a container height/stacking bug);
the status-tab row (Total/Open/Closed/Suggested/Dismissed)
overflows the viewport with the Dismissed tab cut mid-word and NO
scroll affordance; list content slides UNDER the fixed bottom nav
(no bottom padding); the Overview stats line ends in a dangling
"·" (a conditionally-rendered item with the separator on the
wrong side); the occurrences chart renders no axis/value labels.

Screenshot 2 (case view, comments): a reply renders as a
SIDE-BY-SIDE column (flex-row instead of column/indent) — the
reply card is clipped at the viewport edge, its reply button and
collapse chevron missing, the parent's timestamp wraps mid-phrase;
the composer footer wraps ("attach (0/5)" breaks lines, the hint
reads "markdown · Ctrl+Enter / posts"); the hint references
Ctrl+Enter on a touch device.

## What Changes (web only)

1. THE DEFECTS PAGE at mobile width: the clipped defect row (the
   container height/stacking bug), the tab row (scrollable with
   affordance per the touch-scroll law), bottom-nav padding
   (safe-area incl.), the dangling separator, the chart labels.
2. THE COMMENT THREAD: replies nest under their parent (one
   level, the GitLab-style indentation) as full-width rows on
   mobile — never side-by-side columns; the reply card's controls
   (reply/collapse/edit) present at mobile width.
3. THE COMPOSER at mobile: no mid-label wraps, a touch-honest
   submit hint (Ctrl+Enter only where a keyboard is present).
4. THE EDITOR ASSESSMENT (owner question, recorded): the editor is
   hand-rolled (textarea+toolbar) over the dependency-free
   renderer; this change fixes the layout, and the proposal
   records the owner's library question for the next UX decision.

## The oracle

Reproduced both pages at 390×844 (the screenshots' widths) in the
e2e harness: no clipped rows, no under-nav content, tabs scroll
with affordance, replies nested full-width, no mid-label wraps.
Screenshots before/after to _work/.
