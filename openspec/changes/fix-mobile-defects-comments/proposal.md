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
4. THE EDITOR RULING (the opus advisor's verdict, 2026-11-21):
   KEEP THE TEXTAREA, FIX ITS CHROME — the mobile complaints are
   the composer's chrome, not the engine; a native textarea IS the
   best mobile input (IME/autocorrect/dictation/handles for
   free). CM6 = a later owner-gated upgrade (the probe stays in
   _work/cm-probe/); TipTap/Milkdown/Lexical REJECTED (round-trip
   normalisation silently mutates markdown intent; WYSIWYG hurts
   precise technical text). THE CONCRETE FIXES (the advisor's
   list, in scope of task 3): the 14px input font → 16px on touch
   (iOS zoom-on-focus — probably the main cause); the toolbar on
   its own compact row with 44px targets under (hover:none); the
   Ctrl+Enter hint hidden on touch + enterkeyhint;
   pointerdown.prevent on tool buttons (the keyboard closes on
   every toolbar tap today!); insertions via setRangeText/
   execCommand (the whole-value rewrite wipes native undo);
   list-continue on Enter (skip when isComposing); field-sizing
   growth; file-rejection feedback (the discarded void); the
   isComposing guard on Ctrl+Enter.

## The oracle

Reproduced both pages at 390×844 (the screenshots' widths) in the
e2e harness: no clipped rows, no under-nav content, tabs scroll
with affordance, replies nested full-width, no mid-label wraps.
Screenshots before/after to _work/.
