# The attachment preview: Back closes it

## Why (the owner, 2026-11-22, verbatim)

"In mobile when i open an attachment i want to use back button to
close it"

Today the attachment preview (AttachmentChip's fullscreen) is a
view-state flag: hardware Back leaves the whole page instead of
closing the artifact. This is the exact bug class the design
system's navigation layer ruled on (the fullscreen rung must be
URL-backed); this change delivers that ruling for the attachment
preview ahead of S-N, using the same mechanism.

## What Changes

1. THE PREVIEW IS URL-BACKED: opening an attachment pushes state
   (the reportHash grammar — `#att=<hash>`, following the existing
   `#<rid>&tab=` precedent); Back pops it and closes the preview;
   the link is shareable/reopens on load. Closing via the X replaces
   (no history litter).
2. THE FULL-SIZE RESULT/TRACE/DESC modals ride the same treatment
   where they share the mechanism cheaply (the same flag family in
   TestRunReportView) — or are noted as S-N scope if they diverge.
3. Mobile: the preview keeps its touch gestures; Esc closes on
   desktop.

## The oracle

E2e at 390: open attachment → Back → the preview closes and the
report stays (same scroll/selection); the URL reopens the preview;
deep-link + Back lands on the report, not off the page.
