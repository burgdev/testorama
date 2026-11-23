# Mobile parity 2: the switcher width, the status numbers, the run's defect counts, the scroll hide

## Why (the owner, 2026-11-23, verbatim, four reports)

1. "Project dropdown on mobile too small" — the project switcher's
   panel collapses to ~73 CSS px on a phone (18% of screen width);
   every project name truncates to "de…"/"ex…"/"su…"/"Su…" — the
   switcher cannot do its one job. "All projects" wraps to two lines
   while the project rows ellipsize (inconsistent overflow).
2. "No statis number for example huge on mobile. Demo has it, also
   testruns" — on the Test cases page of examples-huge (10k cases),
   only the Σ pill keeps its number ("10k"); the failed/broken/
   passed/skipped pills render ICON-ONLY (the responsive squeeze
   drops the counts). The demo project and the testruns page show
   the numbers — find the divergence and fix the cases page.
3. "Testrun for example huge shows only 2 defects, no suggestions.
   Should have a lot of suggestions..show both numbers .. (similiar
   to navigation)" — the run page's Defects tab label shows ONE
   number ("Defects 2"); the owner wants BOTH numbers on the surface,
   defects AND suggestions, the same two-number grammar the
   navigation badges already use (Open + Suggestions). AND the data
   itself: a 4000-result failed run with only 2 defects and 0
   run-scoped suggestions is wrong — the remaining ~3,977 unattached
   failures should have produced suggestions (investigate: the
   seeding pass on huge runs — lag, cap, or never ran for the
   fixture; the run-scoped count vs the project's suggestions).
4. "Defect scroll down needs to hide header on mobile as well, same
   as tests" — the defects list's mobile chrome (the header block)
   must collapse on scroll-down exactly like the tests list already
   does (the same auto-hide affordance, both surfaces one law).

## What changes

1. THE SWITCHER WIDTH: the project switcher panel (the RunSwitcher
   popover family / the breadcrumb switcher on mobile) gets a mobile
   width law: `width: min(90vw, max-content)` with a sensible min —
   names render fully or clip at 90vw, never at two characters; the
   overflow behavior is uniform across rows (ellipsis everywhere,
   never mixed wrap); row touch targets ≥ 44px.
2. THE STATUS NUMBERS: the status pills keep their counts at every
   viewport (the number is the point of the pill); the responsive
   ladder may shrink the pill, drop the label, but NEVER the count;
   fix the cases page's divergence from the runs page (grep the
   @media rules + the pill component's narrow-mode class).
3. THE RUN'S DEFECT COUNTS: the run page's Defects tab (and the
   defects surfaces' run-scoped headers) shows BOTH numbers —
   "Defects 2 · 14 suggested" — the nav-badge grammar (Open +
   Suggestions); the data investigation lands as its own finding: the
   seeding pass must produce suggestions for a 4000-failure run (the
   count the owner expects), or the bug is named and fixed wherever
   it lives (the seed job's chunking/priority on huge runs, the
   run-scoped suggestion count's query).
4. THE SCROLL HIDE: the defects list's mobile header collapse rides
   the SAME mechanism the tests list uses (one composable, one law —
   scroll-down hides, scroll-up reveals, the never-shift law kept).
5. (riders from the screenshots) the fixture fmt bug —
   "expected %!d(string=PAID) rows, got %!d(string=FAILED)" is Go's
   %d-vs-string error in the devtool examples generator; fix the
   verb. The "Disr…"/"Attachm…" truncations on the run defects tab
   get the useNameFit ladder treatment if trivially in reach.

## Not changing

The desktop layouts; the nav-badge grammar itself (it is the model,
not the patient); the suggestion engine's product rules (only the
huge-run data path under investigation).
