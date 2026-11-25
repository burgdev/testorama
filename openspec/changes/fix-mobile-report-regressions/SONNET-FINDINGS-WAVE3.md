# Wave-3 findings (the base bulk; the report view cell-by-cell)

## P0
- W3-1: report-detail 390 — the TAB STRIP COLLIDES (Summary/Defects/
  History/Matrix/Retries/Metrics/Attachments overprint; no scroll/wrap).
- W3-2: report-detail 390 — the header clips the essentials (the test
  name `api/login/ti…`; the Error message truncated while Wrap/code
  buttons dominate).

## P1 (the owner's "worse" — confirmed)
- W3-3: THE 44PX SLAB LEAK: at 390 EVERY control is a 44px grey slab
  (the + inside the search; the Failures/Retry/Flaky/Defect row; Back/
  Overview; the Suites select; the Parent/Suite pills; the stat chips)
  while 820/1440 render the same controls 22-28px ghost pills — THREE
  button languages in one view; the + is the worst (a different-sized
  slab INSIDE its input).
- W3-4: the vertical rhythm — ~480px of chrome before the first test
  row at 390; the fold shows 1 row + ~300px of empty; Sort (≡ ▾) alone
  on its own row with a ~60px gap.
- W3-5: the meta line truncates at 1440 (the nav column ~370px clips
  the duration; 820 fits — 1440 is the regression).
- W3-6: "Attachme…" clipped at 1440.
- W3-7: the right panel ~60% empty at 1440 (the cards end y≈450; 450px
  of nothing) while the nav column is cramped.
- W3-8/9: the LAST-1-RUNS strip (the 100px single-run caption; the
  label wrapping "LAST 1 / RUNS").

## The mixed-language catalog
- W3-10: 1440 top bar — the user button (white square, black border)
  vs the bare settings gear vs the grey project picker: THREE looks.
- W3-11: the + slab vs the bare ⋮ beside it; the unlabeled status dots.
- W3-12: the Error card's outline toggle vs the Wrap slab side by side.
