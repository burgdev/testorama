# Mobile parity 2: the switcher width, the status numbers, the run's defect counts, the scroll hide

## Why (the owner, 2026-11-23,verbatim, four reports)

1. "Project dropdown on mobile too small" — the project switcher's
   panel collapses to ~73 CSS px on a phone (18% of screen width);
   every project name truncates to "de…"/"ex…"/"su…"/"Su…" — the
   switcher cannot do its one job. "All projects" renders unstyled
   (wraps two lines) while the project rows ellipsize.
2. "No statis number for example huge on mobile. Demo has it, also
   testruns" — on the Test cases page of examples-huge (10k cases),
   only the Σ pill keeps its number ("10k"); the failed/broken/
   passed/skipped pills render ICON-ONLY. The demo project and the
   testruns page show the numbers.
3. "Testrun for example huge shows only 2 defects, no suggestions.
   Should have a lot of suggestions..show both numbers .. (similiar
   to navigation)" — the run page's Defects tab label shows ONE
   number; the owner wants BOTH numbers on the surface, defects AND
   suggestions, the same two-number grammar the navigation badges
   use. AND the data itself: the run shows 2 defects, 0 suggestions —
   the owner expects many.
4. "Defect scroll down needs to hide header on mobile as well, same
   as tests" — the defects list's mobile chrome must collapse on
   scroll like the tests list's.

## What changes (the review-verified mechanisms)

1. THE SWITCHER WIDTH — the switcher is App.vue's Naive `NSelect`
   (App.vue:1057-1080). On compact, `.crumb-project` shrinks
   (`width:auto; min-width:0; flex:0 1 auto`, App.vue:1956) and
   `consistentMenuWidth` defaults true, so the menu copies the ~73px
   trigger width (Select.mjs:771). The fix: `:consistent-menu-width=
   "false"` + a `menu-props` style of `min(90vw, max-content)` with a
   sensible min; uniform row overflow (ellipsis everywhere). Note:
   turning the prop off disables the menu's virtual scroll — fine for
   a project list. **The mixed wrap has its own cause:** an unclosed
   CSS comment at App.vue:2051 swallows the `.switcher-all` rules
   ("All projects" renders as an unstyled button) — close the
   comment. Row touch targets ≥ 44px.
2. THE STATUS NUMBERS — there is no @media rule; the cause is the
   responsive ladder's compact rung: `TorStatusCounts.vue:192` hides
   EVERY `.tsc-full`, and `TorStatusCount.vue:63` only renders
   `.tsc-compact` when `compactCount` differs — which happens only at
   ≥ 10,000 (`lib/format.ts:129`). examples-huge's Σ 10k trips the
   rung; every status under 10k renders icon-only. The fix lives in
   the SHARED component (the ui/ copies S7 is moving): the compact
   rung renders the compact figure whenever the full figure is
   hidden — the count never drops for an icon. The oracle: a unit
   spec on the exact case (Σ ≥ 10k, a status < 10k, rung 2, the
   status figure visible).
3. THE RUN'S DEFECT COUNTS — "Defects 2" today is the SUM of both
   lanes (`paneTabCount`, TestRunReportView.vue:1661) from loaded row
   lengths capped at 60 (`RUN_SUGGESTION_CAP`) — an undercount. The
   two-number badge (defects · suggestions, the nav grammar) uses
   `page.total` of BOTH feeds (the defects feed and
   `triage/queue?testrun=&state=open&kind=fingerprint`'s total,
   TestRunReportView.vue:1899-1908).
4. THE DATA FINDING (reframed by the review) — suggestions are ONE
   PER SIGNATURE (the consumer's product), never per failure: 4000
   failures over ~12 message templates yield O(10–50) signatures
   after NormalizeLine — "a lot" means tens, not ~3,977. The seed job
   seeds detector FACTS, not suggestions (it is not the suspect). The
   oracle is measurable: one query set showing the run's failing
   results, their DISTINCT signatures, which are attached to defects,
   and the open queue rows with `kind=fingerprint` in vs. out (the
   filter is the candidate reason the count reads 0). Any server fix
   lives in `internal/triage` — custom-patterns' zone — so it is
   BLOCKED on that lane (handed over with the finding, never done
   here).
5. THE SCROLL HIDE — the tests list's real law is a POSITION fold:
   fold past 32px, unfold under 8px, a range guard against the
   flip-flop, snap-not-animate (TestRunReportView.vue:1604-1629).
   RegistryLane has a weaker copy (24px, no hysteresis, no range
   guard, folds only `.rl-count`, RegistryLane.vue:447-451). The fix:
   extract the guarded fold into ONE composable used by both; the
   lane's whole head block folds (not just the count line).
6. THE RIDER (the fixture) — the `%!d(string=PAID)` bug is TWO
   INDEPENDENT DRAWS: `fixture.go:562` draws the template index and
   `drawFill` (:1321) draws the fill, so most pairs mismatch. Pairing
   them changes every generated failure message and therefore every
   fixture fingerprint — check `examples_test`/`report_test` for
   pinned outputs before landing. The useNameFit riders on the run
   defects tab stay in scope only if inside the zone.

## Zone map + sequencing (the review's item 7)

THIS change owns: `web/src/App.vue` (the switcher block + the CSS
comment), the shared status components (`ui/TorStatusCount(s).vue` at
their FINAL S7 paths), `TestRunReportView.vue` (the tab badge), the
new fold composable, `DefectsView.vue`/`RegistryLane.vue` (the fold),
`examples/synthetic/gen/` (the fixture pairing), and the named test
files. **S7 has uncommitted import rewrites in every one of the view
files — this lane OPENS ONLY AFTER S7 LANDS** (or item 2 is handed to
S7 wholesale). `internal/triage` is BLOCKED (custom-patterns owns it).

## Not changing

The desktop layouts; the nav-badge grammar (the model, not the
patient); the suggestion engine's product rules (one per signature —
only the run-scoped surfacing and the measured finding).
