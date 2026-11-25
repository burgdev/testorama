# The mobile report regressions (the owner's report, 2026-11-25, verbatim)

"Currently it is worse than before, e.g. tests: What are this button
two left of the 3 dots menu. Many buttons are now two high or worse
icons not centered. E.g. status filter. The order and groupby menu
should move down next to the filter. Filter input design is not good
(2nd image). Why do many buttons have a bg (e.g. three dots menu).
Also back and overview should be redesigned, smaller. Name where back
goes. Animate the header 'collapse/hode' on scroll. Use icons for the
statuses in the step, not letters. 3. There are graphic issues on
scroll down, it jumps between this two states."

## The findings (vision-confirmed on the owner's three screenshots)

1. THE TWO MYSTERY BUTTONS: the flaky/broken filter toggles —
   unlabeled icon-only squares; give them labels or tooltips (they
   ride TorFilter).
2. THE STATUS FILTER'S HEIGHT: the Σ chip renders ~1.8× its
   siblings' height (the selected state's outline inflates the box);
   every chip one height, the selection state reads by fill/border,
   never by size.
3. GROUP/SORT NEXT TO THE FILTER (the owner OVERRIDES E1's ⋯-fold):
   the grouping and sort controls move DOWN next to the filter row as
   compact labeled dropdowns — NOT inside the ⋯ menu (E1's design is
   reverted; the toolbar height comes from the row budget instead).
4. THE FILTER INPUT: the focus ring encloses the fused toolbar (the
   input + the icon row read as one glowing blob); the + tile's
   stepped edge; the icon row's arbitrary spacing. Redesign: the ring
   scopes to the INPUT only; the icons right-align or fold into ⋯;
   the + shares the field's edge.
5. THE BUTTON BACKGROUNDS: the ⋯ menu, Back, Overview, Flaky,
   Defect, Transition all render as filled charcoal slabs — the
   chrome buttons go GHOST (transparent, the hover/active states
   only), matching the compact language the chips already speak.
6. BACK/OVERVIEW REDESIGNED: smaller; Back NAMES ITS DESTINATION
   (the parent: the runs list or the overview); the header collapse
   ANIMATES on scroll (the snap-only fold reads as a jump — the
   owner's finding 3).
7. THE STEPS' STATUSES AS ICONS: the F/P/B/S letters die — the
   status glyph set (the chips' ×/!/✓/− shapes as proper icons, the
   TorIcon registry) in the step rows and the tree rows.
8. THE SCROLL JITTER: the fold jumps between two states (the
   useScrollFold's snap + the range guard fighting the sticky
   elements) — the ~350px dead zone in the owner's third screenshot
   is the folded state's ghost. Root-cause the fold's transition:
   the collapse animates (the 120ms token), the dead zone dies.

## The oracle

The report at 390: every control one height-language; the first test
row within ~40% of the viewport's top; the fold animates smoothly
(recorded on video evidence); the steps carry the icon glyphs; the
filter row reads as ONE clean input.

## The harness round's APP FINDINGS (for this lane — recorded 2026-11-25)

- **AF-1 THE 640px DIALOG CAP HIDES CONTENT**: `.tor-dlg { max-height:
  min(640px, …) }` → body 593px; the filter-help dialog at 820/1440
  has scrollHeight 691 — 98px below the fold (the Built-in fields
  paragraph cut mid-line; the dates + Precedence paragraphs hidden).
  RULING: read-only help dialogs get a taller cap (min(80dvh, 880px))
  with the body scrolling and a visible affordance; forms keep 640.
- **AF-2 THE PREFS BOOT FLIP-FLOP (a real-user bug)**: on first sign-in
  `mirrorBucket(user:…)` empties the store while the store→mode→store
  watcher pair is live → the pre-sign-in `local` theme pick is
  overwritten by `system` AS A PENDING WRITE → rule 1 pushes `system`
  and ignores server truth (a returning user's account `dark` loses).
  FIX: `connect()` swaps the bucket BEFORE the watchers arm, or the
  mirror empties suppress the pending write; a test: sign in with a
  server `dark` → the theme is dark (never `system`), no PUT.
- **AF-3**: the 820 role cells' rail shows wide highlight boxes without
  labels (both themes) — the UI lane's glance.

## The opus rulings at the round-2 approval (2026-11-25; APPROVED live)

- **W7-5 broken's color: THE SALMON STAYS.** Broken and failed are
  clearly distinct by glyph (! vs ×) and hue in both themes; amber is
  a palette change with its own contrast gates — its own change if
  the owner still wants it.
- **P2-1 the Group control differs by width — ALLOWED here, a
  FOLLOW-UP recorded (BLOCKED, not dropped):** at 1440 the report
  pane (~358px, NARROWER than the phone) still shows the full-width
  Suites select + the Parent/Suite/Sub-suite segmented row while 390
  has the compact Group/Sort pair. The per-tier argument is weak;
  bring the 1440 pane onto the compact pair in a follow-up.
- **P2-3 the first row at 47% of the viewport (target ~40%) —
  ACCEPTED for now;** the reclaim needs a header restructure (merge
  the status counts with the Group/Sort row) — a follow-up, never on
  this change.
- **The hit guarantee's known gap:** Naive's `<NRadioButton>` in
  DashboardNewPopover.vue:141 sits outside the source scan — a P2 note.
- **Remaining P2s (non-blocking):** the report's Back/Overview/quick
  pills at 32px vs the cases' 26px (ghost — only spacing shows); the
  cases toolbar's "Flat ▾" (30px) beside "show hidden" (32px) at 1440.
- **NOT this round: the donuts draw a quarter arc at 1440** (Case
  health / Run totals; still broken after 8s; the pre-fix build shows
  it too — possibly headless-only). Its own investigation.
- **TorStatusLetter**: now hostless; kept pending the owner's
  deletion approval (a primitive removal needs sign-off).
