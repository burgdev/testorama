# Defect view refactoring (Opus-designed)

Status: Proposed (user 2026-11-07). UX design by claude-opus-5-5 (plan
mode) BEFORE implementation; implementation by the pi glm worker lanes.

## Motivation (user, verbatim)

"Do a defect view refactoring as well. Opus UX designer should define
the ui and workflows (how to split, merge, confirm, mute, and so on).
It should be easy and quick to go from defect to test run test detail
or test cases and then to the defects again. See different defects,
compare time (base and a list of all other tests with the same defect
(use compare view, but based on defects) .. And whatever opus advisor
finds useful. Implementation is done by pi glm (worker)."

## Inputs the design builds on

- The delivered defect-pattern-ui primitives (signature popover,
  editable-regex pattern editor, merge/split affordances — landing in
  parallel as add-defect-pattern-ui; the design ABSORBS them, never
  re-invents)
- The archived 2026-11-04 triage-signature-ux workshop (the model:
  fingerprints, overrides, no-resurrection, suggestion confidence
  tiers)
- The three-lane DefectsView (queue/defects/cases) it refactors
- The compare view machinery (TestRunCompareView + the pairing API)
  as the basis for the defect-based compare (base occurrence + all
  other occurrences of the same defect, over time)

## The asks the design must cover (each restated in the design doc)

1. **Workflows defined by Opus**: split, merge, confirm, mute (and
   whatever else the workshop model implies: resolve, reopen, link,
   unlink, pattern override) — states, confirmations, consequences
   visible BEFORE acting.
2. **The navigation loop**: defect → test-run test detail → test
   case → back to defects — fast, preserving context (the return
   lands where you left).
3. **Defect-based compare**: pick a base occurrence, see all other
   tests with the same defect over time (the compare view reused,
   keyed by defect not run-pair) — compare time, diffs, trends.
4. **Opus's own finds**: whatever the design study surfaces.

## Process law

Opus (plan mode, read-only) produces design.md first; implementation
lanes (pi glm) build from it in slices. impeccable + DESIGN.md +
PRODUCT.md are law. The Allure-parity skill applies where report
surfaces are touched.

## Detail v2 rulings (2026-11-09, verbatim)

Owner on the DESIGN-DETAIL-V2 open questions:
- 'q8 always show activity' - the Activity tab is enabled for every
  subject kind; the suggestion/mute event feed is IN scope.
- 'q10 I am open, what opus thinks is best naming' - Signature (the
  designer's recommendation).
- 'All others are good.' - Q1 in-place full width, Q2 pane + session
  memory, Q3 pattern folded into Signature, Q4 mutes same view fewer
  tabs, Q5 suggestions carry no issues, Q6 backend lane accepted,
  Q7 new per-suggestion occurrences endpoint, Q9 confirm transforms
  in place.
- 'Make sure to use proper openspec formats and not just some
  "random" document.' - this delta + specs/defect-view/spec.md carry
  the law; DESIGN-DETAIL-V2.md is the referenced detailed design.
- 'Start implementing ..'

## Detail v2.1 owner round (2026-11-09, verbatim — after seeing the demo)

- 'It stil does not look like a test dedail view, e.g.: [the test
  run report URL] I want the same style: Left a list of defects
  (filterable) and right the details with tabs.'
- 'Also use exactly the same traceback component, no different style.'
- 'Under signature I see big gaps and I have to scroll trough [image]'
- 'Defect header is very confisuing, What does OPEN CLSOED, WATCHING
  CLOSED mean? And below verified and invalid ?? [image]'
- 'Improve this a lot, make it more accesible and better ux flow
  (use ux designer and claude opus advisor).'
- 'The is still no compare mode and filter (like everywhere).'
- 'On the test side I would also like to group tests by defects.'
- 'On a test detail the < back button does not work.'

## V3 advisor round (fable-5-1, 2026-11-09 — adopted corrections)

The design is sound in direction; the following corrections are ADOPTED
into the implementation briefs:
1. V3-0 reduced: extract ResultErrorBlock ONLY as a component; the
   right bar, chips, tabs grammar ship as shared chrome CSS (the report
   bar/tabs are state-coupled; 8-props extraction re-does coupled work).
   Gate: the existing report Playwright specs pass unchanged.
2. The 36px row fit: sparkline hidden below 420px pane width (not 300),
   no 40px count minimum, the per-row state icon DROPS when Group by
   Status is on (the header carries it); a title-slot width assertion
   joins the verification (scroll-pass with 8-char titles is not a pass).
3. Reopen: merge-source invalids show 'Merged into <title>' + link
   (never a reopen that can never match); ONE reopen target verified
   against workflow.ts + the server machine.
4. Q3 resolved: default FLAT with chips; chips drop when Status
   grouping is on (one control per dimension).
5. Q6 DEFERRED: the topbar RSQL is its own next change (field set +
   facets + goldens; collides with V3-E on fields.go). Pane filters
   ship this round; section 10 records what cutting leaves open.
6. V3-E shrunk: defect groups ONLY (the indexed join); the suggestion
   leg is BLOCKED on a stored result fingerprint (N+1 otherwise).
   The merged-defect test becomes 'never appears under the voided
   source' (a merge DETACHES occurrences; no merged_into exists).
7. Zones: DefectView.vue -> V3-B ALONE (V3-A requests a flush class);
   api/types.ts -> V3-E (V3-D consumes after). Keep ?status=, no ?chips.
8. Q8: the DESIGN.md .tor-type-v1 delta must state the reason (parity
   with the report frame by construction, not an awesome oracle);
   KeyboardHelp.vue joins X11; the spec-churn + vision-critics are lanes.
9. Timeline: as-written was a 12h plan; with these cuts, 7-8h with
   four implementers. The 'ux designer and opus advisor' review
   happened (this round + DESIGN-DETAIL-V3).

## Owner round 2026-11-10 (verbatim, the defect runs + the registry chips)

1. "Why do I see passed runs in the defect view? And why so many
   res_xxx ?"
2. "And I want to see the test name (full name) somewhere, it is more
   important than the res_ id .."
3. "It may be okay to see all testruns to decide what this error could
   effect and stuff, but I need clearly to see if it matches the
   signature. Should also be possible to filter: match, bottom match
   (could be the same), no match, no passed .. (something like that)."
4. "When I change the defect filter from Total (100) to Open (1),
   Closed (0) changes to Closed (1) and Suggested (99) to Suggested
   (0). I cannot click on Closed (1). For me it makes no sense that
   this number change when I for example select the open filter?"

DECISIONS: (a) the registry chips show WHOLE-SET counts always (never
filter-relative; a chip is disabled only when its WHOLE-SET count is
zero - an honest empty, not a filter artifact); (b) the runs tab
foregrounds the MATCH dimension: the occurrence wire gains per-row
match state + the case FULL NAME (the res_ id becomes auxiliary);
filter chips over the match dimension per the owner's list (match /
no match / no passed - the wire's honest derivations; "bottom match"
collapses into match unless the anchor distinguishes it).
5. "I think often in history and other stuff retries are shown as
   well. I often just want to see the last and maybe that retries
   where run (icon with a number), or a collapsable list with all
   retries. But retries should not look like normal runs .."

DECISION (c): retries (same case, same run, multiple attempts) never
render as peer rows. The LAST attempt is the row; the retry count
rides as an icon+number affordance; the full attempt list lives in a
collapsible under the row. Applies to the runs tab rows AND the
header history dots (a retried case's run is ONE dot - the newest
attempt's outcome).

## Owner round 3, 2026-11-10 (verbatim - the screenshot was the stale-demo zombie; asks stand)

6. "http://home:8670/projects/demo/defects?status=open,queue should be
   OR, show both."
7. "I also want it grouped by test with the runs below. Actually both
   version could make sense, make it toggle (grouped by test runs or
   tests) .."
8. "Give also more information for the test run. Similar to the history
   I want to see test run properties (the same as in the history view,
   defined in the settings, or added on the fly)."
9. (dashboards) "In the dashboard and everywhere else where we have
   trends I want them linked to the actual test run .."
