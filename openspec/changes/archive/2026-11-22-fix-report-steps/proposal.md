# The steps view: collapsible stages, per-step durations, the fixture fade, the header parity

## Why (the owner's report, 2026-11-22, verbatim + the screenshot analysis)

"Add the preference link also in the right menu, above Settings."
"Test run improvements:
* How do you decide what steps are extended when I open a test run?
* I cannot collcapse setup, test run and teardown (main steps). also duration is not shown. (check allure report, there we have this).
* I think per default setup and teardown should be collapsed.
* E.g. in pytest I see every setup for each test, also when i is a class fixture and only was done in the first step, do we have this information in the files? I think it is good to see all, but it should be marked different when not actually run in this test (e.g. faded, maybe even enable/disable this). But this is only possible if we have this infor in the data. How does this work?
* Add the run icon to the header run duration. On mobile only show Test run duration. It might be even better to just show a duration icon (e.g. clock) and then all three values, (D) 20 ms * 12s * 2ms The setup and teardown durations faded, the main bold.
* Hide Severity text on mobile.
* In allure I see this subtitle: Copy to clipboard github.com/burgdev/testorama/internal/profile.TestAdminCanReassignACoupon in our report I see Report/Preferences. We should show the same as allure
* The test runs generator should have some tests which much more step hiearchies (e.g. up to 10 levels) and some much larger setup and teardowns (also with many steps and some with multiple levels)."

The screenshot confirms: all three stages forced-expanded, no stage/step durations
(one exception), no chevrons on steps with children, misaligned indent columns,
unlabeled header timing chips, and the breadcrumb showing module context
("Report / Preferences") where Allure shows the full-name copy chip.

## What Changes

1. THE STAGES COLLAPSE: Set up / Test body / Tear down are collapsible
   (chevron + count + the stage duration); DEFAULT: setup and teardown
   collapsed, the test body expanded. The expansion rule (the owner's
   question) becomes deterministic and documented: a node is expanded
   iff it is the test body OR it contains the first failed/broken step
   (Allure's behavior — verify against the vendored report).
2. PER-STEP DURATIONS: every step row shows its duration (from
   start/stop in the data; the 0-length display rule); steps with
   children show the subtree total when collapsed.
3. THE FIXTURE FADE (the data question answered): allure2's pytest
   adapter writes each fixture's REAL start/stop into every test's
   beforeStages — a class/session fixture re-listed per test carries
   its one-time timestamps. DETECTION: a stage whose time window lies
   entirely before this result's own start (outside the result's
   window) was NOT re-run in this test → render faded + a "ran in an
   earlier test / shared fixture" note; a toggle hides them entirely.
   Verify the invariant against real allure2 output (the generator +
   the examples) before shipping; if a fixture carries no timestamps,
   no fade (honest).
4. THE HEADER DURATION: the clock/run icon + the three values
   "(setup) 20ms · (body) 12s · (teardown) 2ms" — setup/teardown
   faded, the body bold; mobile shows the body duration only. Hide the
   Severity text on mobile (the chip keeps its color/icon).
5. THE SUBTITLE PARITY: the breadcrumb shows Allure's pattern — the
   full-name chip with copy-to-clipboard (the test's full id), not the
   module-context "Report / Preferences".
6. THE GENERATOR: deeper hierarchies (up to 10 levels), larger
   setup/teardowns (many steps, multiple levels), first-only shared
   fixtures (class/session scope re-listed with their one-time
   timestamps) so the fade and the deep-collapse are testable at scale.
7. THE PREFERENCES LINK: the right/user menu gains Preferences above
   Settings (the settings redesign's ruling, landed early).

## The oracle

Side-by-side screenshots vs the vendored Allure report (the parity
law): stage collapse, durations, the copy-chip subtitle; the fade
demoed on the generator's shared fixtures; mobile 390 pairs.

## Sequencing note

The focus-ring sweep owns report-component outline rules this round;
this lane dispatches after it lands (the zone hand-over).

## The verified answers + rulings (implementation, 2026-11-22)

Measured in the vendored dist (`internal/reports/vendor/awesome`),
read from the minified source; the real-data checks ran against the
demo suite's actual allure-pytest output:

1. THE VENDORED DEFAULT (measured): the awesome report opens ALL
   THREE stages — Set up/Tear down read `!collapsedTrees.has(id)`
   (localStorage-persisted user toggles, no failure awareness), the
   body follows `expand_failed_only`. Collapsed-by-default setup and
   teardown is therefore the OWNER'S RULING (an improvement, not
   parity), recorded here.
2. THE EXPANSION RULE (documented, deterministic): a stage starts
   expanded iff it is the test body OR it contains the FIRST
   failed/broken step in document order (setup → body → teardown; the
   body's own error item counts as a body failure). No failure → the
   plain defaults hold. A broken fixture (setup failure) must reveal
   itself — that is the rule's reason.
3. THE DURATION FORMAT (extracted from the vendored dist formatter):
   undefined → `unknown`; < 0.5ms → `0s` (the 0-length rule); else
   the first nonzero unit + the next smaller one, space-joined
   (`12s 340ms`, `1m 30s`, `2h 0m`, `500ms`). The units are
   d (⌊ms/864e5⌋), h (⌊ms/36e5⌋ % 24), m (%60), s (%60), ms
   (round %1e3) — a 25h run reads `1d 1h`, never `25h` (the fix
   round closed the port's missing day unit + hour wrap;
   web/tests/formatDuration.spec.ts pins it). Ported verbatim as
   `allureDuration` (web/src/lib/format.ts); the step rows, stage
   headers and the header duration row all read it.
4. THE STAGE-SPAN METRIC (a ruling): stage duration = the WINDOW
   span (max stop − min start over the subtree), never a recursive
   duration sum — nested children sit inside the parent's window and
   summing double-counts them. Untimed stages render no value
   (honest). FIX ROUND, a second ruling on top: SHARED stage roots
   are excluded from the span — always, regardless of the eye
   toggle. A shared stage's one-time window is another result's
   cost, not this result's stage cost (the specimen's teardown span
   read ~168ms when its real teardown was ~1ms — the fleet_session
   window polluted it); the toggle is a VISIBILITY choice over the
   rows, never a redefinition of the stage's own cost.
5. THE FADE DETECTION — the naive window rule REFUTED, the honest
   rule shipped (the spec mandated verifying against real output,
   and the verification changed the design): real allure-pytest
   writes EVERY fixture stage's one-time start/stop, and
   function-scoped fixtures run only ADJACENT to the result window
   (setup ends ms before the result's start; teardown starts ms
   after its stop) — so "window outside the result" alone over-marks
   per-test fixtures. The honest discriminator is CROSS-RESULT: a
   session/class fixture's stage window is re-listed VERBATIM by ≥2
   results of the run, while a function fixture's window differs per
   result. The SYNTHESIS marks such nodes `shared: true`; the client
   renders the flag. Untimed stages are never marked. The per-result
   doc keeps the marking (the run-wide index is shared into the
   derived snapshot). FIX ROUND refinements, all three review
   must-fixes: (a) the witness test counts DISTINCT results, not
   occurrences — one result listing its window twice is one witness;
   (b) the window's OWNER never fades — the earliest-starting witness
   for a before window (the run's first test, whose setup ended just
   before its own start: fleet_session [702,703] vs result-start 705
   in the real data), the latest-stopping witness for an after
   window; (c) the window resolution covers the NESTED time object
   (`time:{start,stop}`, stepTimes' precedence — nested wins,
   top-level fills) — stages timed that way used to render durations
   but never enter the index. The index decode is the TYPED
   window-only carrier (stagedCarrier), never map[string]any:
   BenchmarkBuildSharedStageIndex4000 measured the full-map decode at
   ~175ms/93.5MB/1.34M-allocs per 4000-result pass vs ~113ms/45.5MB/
   90k-allocs typed (encoding/json still tokenizes the payload — the
   remaining cost — but never materializes the nested bodies).
6. COLLAPSED SUBTREE TOTALS (a ruling): a collapsed parent row shows
   the subtree window total; an expanded parent shows its own
   duration (the vendored pane always shows the step's own duration —
   always-subtree would hide the per-step truth the owner asked for).
7. THE HEADER COMPOSITE: one clock icon + three values, setup and
   teardown faded, the body bold; the plain bold total stays for docs
   without any stage timing (classic arrays). Mobile (≤640) trims to
   the body value; the severity label hides (the colored icon chip
   stays) — the owner's mobile rulings.
