# Wave-6 findings (the last opens + the roles; the dark-role attribution)

## THE DARK-ROLE VERDICT: THE HARNESS'S PIN GAP (not an app bug)
The sweep pins the legacy localStorage keys (theme / testorama.theme)
but the app reads bootPrefValue from the owner's pref bucket; the role
fixture switches the owner to user:usr_audit_probe whose bucket is
empty → theme falls back to system → light in headless Chromium. THE
FIX (harness-only): page.emulateMedia({colorScheme: theme}) in the
role cells (or seed the probe owner's bucket in the init script).
SIDE-EFFECT CHECK: the first-sync adopt could push the pinned theme to
the REAL server's /me/prefs — verify the sweep never mutates the demo
account's prefs.

## High
- W6-1: A BLACK FILL in the light theme only (keyboard-help's
  "Occurrences per run" bar; the defect rows' right blocks at 820
  light; the "Latest open defects" row) — red in dark, BLACK in
  light: an unresolved token or a hardcoded #000. A REAL APP BUG.
- W6-2: THE DIALOG COLLAPSE — THE TIMING PROBE'S VERDICT: NOT REAL.
  The live probe (filter-help + keyboard-help at 820/1440): the body
  at full height (593px) and full opacity from the FIRST measurement;
  only the mask animates (280-300ms) and the sweep waits 450ms. THE
  COMPOSITE's CROPPING is the suspect (the wave-4 PNGs re-look: the
  screenshot-composite's layout, not the dialog). Also: 593px exactly
  on both dialogs = a max-height cap? Compare scrollHeight.

## Medium
- W6-3: the project-switcher popover OVERFLOWS the right edge at 820
  (the long name clipped, not ellipsised; the selected row's check
  missing at 820 — present at 390/1440).
- W6-4: the "show archived" checkbox ~28px blank square at 390
  (normal at 820+) — the W2-6/W4-4 class CONFIRMED.
- W6-5: the milestone create form overflows at 390 (the Ends date cut).
