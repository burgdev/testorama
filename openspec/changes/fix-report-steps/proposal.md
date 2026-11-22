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
