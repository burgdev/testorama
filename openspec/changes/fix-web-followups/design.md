# Design: fix-web-followups

Seven items, each diagnosed read-only in the code on the tree at
`a74d66ad`. Every item states the mechanism, the fix, the pin (what it
asserts) and the mutant that must red it, and the design-system laws it
touches. Test mechanics are the implementer's (A4); the code review
checks them. PROVENANCE: a dead opus lane diagnosed the seven items
and drafted sections 1 to 7; its GLM successor re-ran the scanner over
the corpus, re-read each rule and each call, wrote the deltas and the
tasks, and corrected four points, each marked CORRECTED below.

## 1. The summary sheet loses a selection (`report-sheet-summary-race`)

THE MECHANISM (`views/TestRunReportView.vue`). Below the wide tier the
run-summary sheet is the URL rung `#summary`; the summary-sheet
watcher `watch(selected, ...)` folds it away when a selection arrives,
by REPLACING the hash with `summaryReportHash(false, parsedHash.value)`.
`selectResult` sets `selected` synchronously and calls
`writeReportHash(selectionReportHash(rid, tab), 'push')`, whose
`router.push` resolves later. The watcher's pre-flush runs between: the
route still reads `#summary`, so `parsedHash` has no rid and the
replace writes `''`. The replace is the newer navigation and supersedes
the push; `onHashChange` then sees no rid and clears the selection. The
route trace in the quarantined row reads `#summary -> #ra`, then
`#summary -> ''`. The history is left with two identical bare-report
entries: one hardware Back after the dismissal moves nothing (a dead
step).

THE FIX. The fold is the ROUTE's business, never the ref's. The
`watch(selected)` watcher goes; in its place the summary segment folds
away when the route itself carries a rid AND the summary flag (a
hand-made `#<rid>&summary` link): one replace to the same hash without
the segment. A selection's own canonical write already drops the
segment (`selectionReportHash` never writes it), so a selection under
the sheet writes exactly one entry: its push. THE RULING (history): the
selection PUSHES over the sheet, as every open does (the back law in
`writeReportHash`'s comment: opening a test pushes, Back deselects and
returns to where the reader was). Back from the detail therefore
reopens the run-summary sheet, and a second Back lands on the bare
report; no entry repeats. The wide tier's equivalent (Back from a
detail returns to the overview pane) is the same law.

THE ONE REACHABILITY NOTE. `onOverviewButton` pushes
`summaryReportHash(true, parsedHash)`, which would carry a rid if it
ran with a selection open below wide; the detail sheet's modal mask
covers the button, so it does not run today. The new fold would turn
such a write into a replace of the same rid: not reachable, recorded,
not changed.

THE FOLD'S SHAPE (CORRECTED, a note for the implementer). The fold
reads the ROUTE in the `route.hash` watcher, so it never races a
pending push (the watcher runs only after a navigation settled); the
first watcher run folds and a second run resolves the rid, or the fold
returns before `onHashChange` resolves: either order settles the
detail on `#<rid>`. A deep link beyond the loaded page takes its one
`id==` fetch either way (the `sseq` guard drops a doubled one).

THE PINS (`web/tests/reportDetailSheet.spec.ts`). (a) The quarantined
row "a selection TAKES the sheet over" turns into a plain `it` (its
`it.fails` and its quarantine annotation go; the quarantine check
reads one annotation fewer). (b) New, the history: after that
selection, `router.back()` shows `#summary` with the sheet labelled
"Run overview", and a second `router.back()` shows `''` with the sheet
closed. (c) New, the hand-made link: the report mounted at
`#<rid>&summary` settles on `#<rid>` with the detail in the sheet, by a
replace (the history's length unchanged by the fold).
MUTANTS: the old `watch(selected)` restored (the fold reading the stale
hash) reds (a) at the hash and (b); the fold removed reds (c) only;
the fold written as a push instead of a replace reds (c)'s length.
LAWS: none of L1 to L37 (URL and history behaviour; the add-design-system
design's §7.4 URL law, §7.8's sheet rung).

## 2. The compact frame as a token

THE MECHANISM (`components/milestones/MilestoneCombobox.vue`). The
compact form's flex basis is
`calc(var(--mst-compact-frame) + var(--mst-compact-floor))` with
`--mst-compact-frame: 108.1px`, a value measured live: the trigger's
boxes around the name (border 1 + 1, padding 8 + 8, the tag glyph 12
and its gap 6, the source badge 48.1 and its gap 6, the caret 12 and
its gap 6). Every box but the badge is already a token's value; the
badge's width follows its word, which is why the sum had to be
measured, and a wider badge would wrap the run id (the mechanism the
anatomy spec asked for).

THE FIX (the ui/ owner's ruling: a token in the design system). Two
Layer-3 component tokens in `styles/tokens.css`, beside the filter
geometry: `--tor-milestone-badge-w`, the source badge's fixed inline
size (the wider of "manual" and "source" measured in both themes AND
on both type scales the control renders at: the report's `.tor-type-v1`,
2xs at 11px, where today's 48.1 was measured, and the app scale's 12px,
the unassigned lane's host, where the word is a twelfth wider by
arithmetic, unmeasured; rounded UP to a whole pixel; 49px on the report's
scale alone), which `.mst-src` now takes (border-box, centred, so the
badge IS the token's width);
and `--tor-milestone-compact-frame`, composed with `calc()` from the
ladders: two 1px borders, `2 * var(--tor-space-2)`,
`2 * var(--tor-icon-xs)`, `3 * var(--tor-space-1-5)` and the badge
token (109px today). The component's local `--mst-compact-frame`
declaration goes; the basis reads the token. The floor (59px) stays
the component's: it is the head row's remainder, not a box of the
control. DESIGN.md's geometry chapter gains the milestone line beside
the filter geometry (the frame's parts named); the trigger's own
`gap: 6px` and `padding: 1px 8px` move onto the same tokens, so the
frame and the boxes cannot drift apart.

THE PIN (`web/tests/reportHeadSubRow.spec.ts`, the floor block). The
row-fit inequality (widest chip 78 + gaps 16 + id 80 + frame + floor
at or under 342 at 1440) reads the frame by RESOLVING the token from
`tokens.css` (the calc's terms from their own declarations), never a
literal in the component; a second assertion: the component's CSS
carries no px literal for the frame, and `.mst-src` reads
`--tor-milestone-badge-w`. If the measured badge rounds above 49, the
floor drops by the excess (the inequality holds the line at 342).
MUTANTS: the badge token widened to 60px reds the inequality; a px
literal for the frame put back into the component reds the second
assertion. EVIDENCE: the report head at 1440 and 390, both themes,
the id on one line for every verdict word (the anatomy's E1), and the
unassigned lane's badge on the app scale, its word inside its padding.
LAWS: the token law (testorama-design: no raw values, geometry from
the ladders) and DESIGN's geometry chapter; no L-number scans px
geometry, and L25's icon ladder is read, not moved.

## 3. The micro's queued pins and the refused save

THE SURVIVORS (`components/defects/CustomPatternsSection.vue`;
the fallback review of record,
`_work/briefs/code-review-fix-micro-2026-12-05-ui.round3.md`).
`focusIn(selector, reveal = true)` reveals every return by its
default; four return lines are correct today, but no assertion kills
an explicit `, false` on them (m8's class):

| # | The return | Where | The pin (the reveal: `scrollIntoView` once, `{ block: 'nearest' }`, on the focused element) |
|---|---|---|---|
| a | the landed create's else-New (m8) | `onSaved`, the created branch | a create lands and the re-read list renders no Edit for it: New holds focus, revealed |
| b | the accepted rule's Edit after the LAST proposal's accept | `focusAfterLeave`, its Edit step | the P1-4 test's accept of the group's only proposal: the accepted rule's Edit holds focus, revealed |
| c | the toggle fallback | `focusAfterLeave`, its last step | a lone proposal's confirmed revoke: the section's toggle holds focus, revealed |
| d | `cancelRevoke` | the strip's Cancel and Escape | the P2-8 test's Cancel: the row's Revoke holds focus, revealed |

MUTANTS: `, false` on each of the four lines reds its own pin and no
other; (a) also reds with the else-New branch dropped (the m8 mutant
of record: focus on the body). The pin for (a) reaches the fallback by
the re-read list answering WITHOUT the created row (no Edit renders
for it): the mock's list answer is the implementer's choice.

THE REFUSED SAVE (`components/defects/CustomPatternEditor.vue`, `save`).
A save always comes from an armed strip (`onSaveClick` arms the save
or the breadth strip; the strip's verb holds focus). On the dedup 409
the strip disarms (round 3's P1-2) and its focused verb unmounts:
focus falls to the body (met by the micro's shot run, never fixed).
THE FIX: after the re-render, focus lands on the error's own verb,
"Show the existing pattern", when the refusal named the existing row;
else on the message field. Never the body. The error stays `role=alert`
(it is announced; focus is not needed for that). TIMING: the verb
mounts with `dedupId` in the same tick the strip leaves; the focus
waits one tick (`nextTick`) and reads the verb after it exists (the
verb and the field are never disabled by `saving`). The commit verb is
NOT the landing: it re-runs the gate into the same refusal. The other refusals
keep their owners: not-a-proposal hands focus to the section through
`refresh`, the breadth 409 re-arms its strip (`ConsequenceStrip`
focuses its own verb on mount), a generic failure leaves the strip
armed with its verb focused.
THE PIN (`web/tests/defectsCustomPatterns.spec.ts`): a save confirmed
under the armed strip answers the dedup 409: the "Show the existing
pattern" verb holds focus; with the 409 carrying no row id, the message
field. MUTANT: the new focus call removed reds both (the active
element is the body). LAWS: the focus law (the add-design-system design's
§7.3; the requirement's own "never the body"), no L-number (behaviour, not a scan).

## 4. The ratchet's recorded debt to zero

THE RECORD (`web/tests/designSystemLaw.spec.ts`, `AUDIT_CLUSTER2_DEBT`;
the lists in `web/tests/designLaw/known/{S4,S5,S6,S6b}.json`). L21 (the
muted-on-fill law: `--color-text-muted` lives only on the surface
ramp; on a fill, text steps to `--color-text-secondary`) and L22 (the
text-opacity ban). Each site was read through the scanner
(`LAW_SCANS.L21`, `LAW_SCANS.L22` over the corpus): 21 hits (18 L21,
3 L22), ALL on the 17 entries and none off them (the debt is exactly
these; VERIFIED by the successor lane with the scanner itself, one
probe spec, since deleted).

| Slice, law | File | Hit (rule) | Reading | Disposition |
|---|---|---|---|---|
| S4 L21 | defects/CustomRuleControls.vue | `.crc-segbtn.na` muted on the segment's control fill | MISREAD: `.na` is set only when `standalone`, and `standalone` disables the button (`:disabled="standalone \|\| disabled"`): a disabled state, WCAG-exempt, that the selector does not spell | the selector spelled `.crc-segbtn.na:disabled` (same elements, same pixels) |
| S4 L21 | defects/ResultDefectLinks.vue | `.rdl-meta` inside `.rdl-cand.active` (control-bg-hover, the listbox's active option) | REAL: the meta line reads muted on the active option's fill | `.rdl-meta` to secondary |
| S4 L21 | defects/tabs/SignatureTab.vue | `.split-sub` inside `.split` (accent-bg-subtle) | REAL | to secondary |
| S5 L21 | cases/CaseDescriptionCard.vue | `.dstate` on `.dstate.pinned` (accent fill); `.lkind` inside `.lchip` (control fill) | MIXED: `.dstate` is a MISREAD (`.dstate.pinned` sets its own `--color-intent-primary-text` and wins on that element; the muted base paints only the unfilled state); `.lkind` is REAL | `.lkind` to secondary; the grammar learns G1 below |
| S5 L21 | views/TestRunsView.vue | `.live-pill.paused` on the pill's control fill | REAL | to secondary; the pause reads from the pill's off look and its title (status never colour-alone) |
| S5 L22 | markdown/torMarkdown.css | `.tor-md-imagelink::before` `opacity: 0.7` | MISREAD: the block draws a decorative emoji glyph (`content: '🖼'`, grayscale); `font-size` sizes the glyph, no text is quieted | the grammar learns G2 below |
| S6 L21 | report/ComposedResultDetail.vue | `.tag-chip.more-chip` fill and muted in one block | REAL | to secondary |
| S6 L21 | report/RunSwitcher.vue | `.rs-search` fill and muted in one block | REAL by the grammar: the muted colour reaches the search glyph on the fill (the input sets its own primary) | to secondary; the placeholder rule is outside L21's grammar and unchanged |
| S6 L21 | report/StepRows.vue | `.shared-note` fill and muted in one block | REAL | to secondary |
| S6b L21 | dashboards/BoardBareHeader.vue | `.bchip.pinned` on the chip's control fill | REAL | to secondary; the lock glyph and the dashed border carry "pinned" |
| S6b L21 | dashboards/DashboardFilterBar.vue | `.chip.pinned` on the chip's control fill | REAL | the same |
| S6b L21 | dashboards/DashboardTabs.vue | `.dsheet-note` (one block); `.more-trigger .tor-nums` under the trigger's fill | REAL, both | to secondary, both; the count keeps its smaller size |
| S6b L21 | filter/TorFilter.vue | `.tok.value.emptyword` (one block); `.tok-op` inside `.tok.field` (control-bg-hover) | REAL, both | to secondary, both |
| S6b L21 | filter/TorFilterLane.vue | the same two rules | REAL, both | the same |
| S6b L21 | filter/TorFilterPicker.vue | `.tfp-navchip.dim` on the nav chip's control fill | REAL | to secondary; the chip's zero count carries "dim" |
| S6b L22 | filter/TorFilter.vue | `.tok-xbtn` `opacity: 0.7` with `font: inherit` | MISREAD: the button holds only a `TorIcon` (every instance: remove, ungroup); `font: inherit` is a dead reset on an icon-only button and the only reason the block reads as text | the dead `font: inherit` drops |
| S6b L22 | filter/TorFilterLane.vue | the same | MISREAD, the same | the same |

TOTALS: 13 entries real (fixed at their sites), 4 entries misreads
(CustomRuleControls, torMarkdown.css, the two `.tok-xbtn`), plus one
misread site inside a real entry (CaseDescriptionCard's `.dstate`).

THE GRAMMAR, two narrow lines (`web/tests/designLaw/scan.ts`):
- G1 (L21, the template arm): a muted rule's element is not "inside a
  fill" through a fill rule that sits ON that same element, carries the
  muted rule's primary class plus at least one more class in its last
  compound, and declares its own non-muted `color` (the more specific
  rule's colour wins on that element). A fill rule with no colour of
  its own, or one on an ancestor, still flags, PER PLACEMENT: the map is
  read with the fill rule that placed each class, and ONE placement under
  an ancestor's fill, or under a same-element rule with no colour, keeps
  the hit (the exemption needs EVERY placement through a same-element rule
  with its own colour; a flat set read as "any" passes a muted class the
  template also renders bare under another filled element). CORRECTED, THE
  GUARD: the exemption is WITHDRAWN when any OTHER rule of the file declares
  muted text on a selector whose last compound carries the fill rule's whole
  compound (a later same-specificity rule, or a more specific one, would win
  and paint muted on the fill). The fixture's near shapes: a muted child
  rule under the filled element; a second muted rule on the state rule's
  own compound; the class bare under another filled element.
- G2 (L22): a `::before` or `::after` block whose `content` is a quoted
  string with no letter and no digit draws a glyph, not text: outside
  the text law. CORRECTED: letters and digits of ANY script count
  (`\p{L}` and `\p{N}` under the `u` flag), so prose in a non-Latin
  script never reads as a glyph. A pseudo-element whose content
  carries a word still flags.
Each grammar line gets its fixture pair in
`web/tests/designSystemLaw.fixtures.spec.ts` (the exempt shape clean,
the near shape flagged). MUTANTS: G1 removed reds the gate on
CaseDescriptionCard (no list to land on) and its fixture; G2 removed
reds the gate on torMarkdown.css and its fixture; any one real site
put back to muted reds the gate naming its file.

THE CLOSE. `AUDIT_CLUSTER2_DEBT` is deleted with its comment; the
closeout block's first test reads "every known list is empty" with no
exception (its message no longer names the audit record), and the
"matches the seeded lists exactly" test goes with the record; the four
known files' `L21`/`L22` lists are empty. The waiver test is unchanged
(S6b L4 stays the one standing waiver: no new waiver is added for any
of the 17). `web/STYLEGUIDE.md`'s law paragraph and the audit chapter
(`web/styleguide/audit.md`) say the debt is closed and every list is
empty. THE VISUAL CHECK: the 16 real rules (13 entries) change colour (muted to
secondary, a small step); the keyViews baselines that show them are
refreshed only where the diff is exactly these sites (the UI review
reads each pair). LAWS: L21, L22 and the closeout's emptiness (the
ratchet lists EMPTY, AGENTS.md rule 9).

## 5. The registry's empty copy on a testrun

THE MECHANISM. The report's Defects tab mounts `RegistryLane` (the one
registry, the one-state anatomy); its `emptyState` returns, with no
chip, search, filter, category or override, the project-wide pair
"No defects yet" / "Defects appear when a suggestion is confirmed,
mutes when cases are muted." On a finished clean testrun the "yet"
promises defects to a run that will never get one, and the hint
speaks of the project's registry, not of this run.

THE FIX AND THE COPY (a copy question, the copy proposed). The
registry takes an optional host-given empty copy for its UNFILTERED
state only (the filtered-miss branches stay the registry's own words,
on every host). The Defects page passes nothing: "No defects yet"
stays its copy. The report passes, from `hasFailures`:

| The run | Title | Hint |
|---|---|---|
| nothing failed or broke | No defects in this test run | No failures in this test run. |
| failures, none linked to a defect | No defects in this test run | None of its failures is linked to a defect. |

CORRECTED, the second row's hint: the tab's empty state is reached
only when BOTH of its feeds are empty (the run's defect rows AND its
open suggestions: the lane's rows are their union), so nothing waits
in the queue for these failures; "wait for triage" would promise a
pending suggestion the empty tab disproves. The hint states the fact
the empty tab proves. The clean run's row is decided by the run's
counters (`hasFailures`; the fetch is skipped), so no request is made
for it. A live run with nothing failed yet reads the same pair: true
as of the read, and the tab is live.

Sentence case, no em dash, "test run" in prose (the UI copy's
spelling of the vocabulary), one guidance sentence (TorEmptyState's
law). The footer's "This run in Defects →" stays the act.
THE PINS: `web/tests/reportV3List.spec.ts`'s two clean-run rows read
the first row's pair (title and hint), and a new row reads the second
on a run with failures and an empty defects answer;
`web/tests/defectsFrameV3.spec.ts` keeps "No defects yet" on the
Defects page and its filtered "No matching rows". MUTANTS: the report
not passing the copy reds the report rows; the host copy applied to
the filtered branches reds a new report row (a search with no hit
reads "No matching rows"). LAWS: L35 (one TorEmptyState per pane
root), the copy laws.

## 6. TorPopover warns on a merged trigger listener

THE MECHANISM (the dead tags menu, fixed in fix-web-red-set's zone E).
The trigger slot's `props` carry the primitive's own handlers
(`onClick`; `onPointerenter`, `onPointerleave` and `onClick` in
hover-click). A host writing `v-bind="props"` and its own `@click`
gets both merged by Vue into an array; naive-ui 2.45.3's Popover wraps
the trigger's `onClick` and calls the array as a function: the click
throws before either handler runs, by pointer and by keyboard.
`web/styleguide/TorPopover.md` says "bind the trigger slot props
verbatim": a convention only. No such trigger remains in `web/src`.

THE FIX. In dev builds (`import.meta.env.DEV`, as `TorEntityId` and
`TorFilterBar` already guard; CORRECTED: the flag is read WHEN THE
CHECK RUNS, never at module load, so the pin can stub it), TorPopover
inspects the trigger slot's rendered trigger (the slot's vnode, or the
development-only vnode the trigger element carries; the implementer's
choice) and, when a handler the primitive binds arrives as an
array (a second listener for an event the primitive owns), emits ONE
`console.warn` per instance: it names the event, the cause (the merge
naive-ui calls as a function) and the fix (drop the host listener;
watch the open state, as the tags menu does). The check runs on mount
and after every update of the host's trigger; a warned instance does
not warn again. A disabled popover
binds no handler, so it never warns. Production builds carry no check.
The primitive does not repair the merge silently (a warning is the
ruling: a host's second handler is a defect to see, not to hide).
`web/styleguide/TorPopover.md`'s Do line gains the warning.
THE PINS (`web/tests/ui/TorPopover.spec.ts`): a trigger with
`v-bind="props"` and its own `@click`: one warning naming `click`, even
after re-renders; `v-bind` alone: no warning; the same doubled trigger
with the dev flag stubbed off: no warning; a hover-click trigger with
its own `@pointerenter`: one warning naming it. MUTANTS: the check
removed reds the first and fourth; the check firing on any handler
reds the second; the dev guard dropped reds the third.
LAWS: the popover law (popovers through `ui/`, STYLEGUIDE's
TorPopover chapter); L4's one outside-click engine is untouched; no
scan.

## 7. The UI-paths reader's prose-string edge

THE MECHANISM (`internal/server/it_ui_paths_golden_test.go`).
fix-server-red-set's G1 put one predicate, `pathLiteral`, on what a
path is (the first static text BEGINS with `/api/v1`). Two markers did
not take it: `usesFromTokens`'s forward walk stops at any literal that
merely CONTAINS `/api/v1` ("the next call site owns what follows"),
and `siblingMethodBefore` stops its backward scan the same way. A
prose string quoting a URL inside the call's argument span (a hint, a
note) therefore ends the walk before a `method:` that follows it: the
use reads GET. The contract pin then reports a GET the web never sends
(a false red) or, where the GET exists, never checks the real verb (a
false green). No such shape in `web/src` today (the code review of
record's ledger line; VERIFIED: the four literals under `web/src` that
quote the prefix away from its start (the styleguide demo's `hint`
attribute in `views/styleguide/sections/TorEmptyState.vue`, and three
fixture titles in `views/styleguide/fixtures.ts`, a file with no path
literal) all sit outside every call span, harmless to the walks).

THE RULING: A PIN, because the fix is the predicate the reader already
owns and the cost of the miss is a silent wrong verb. Both markers
stop only at a literal `pathLiteral` accepts.
THE PIN (`TestExtractFromFileSyntheticSources`): (d) a positional call
whose options carry a prose string quoting `/api/v1/...` before
`method: 'POST'` reads POST; (e) a request object with `method:
'POST'`, then a prose field quoting a URL, then `path:` reads POST. The
contract pin reads zero drift and the golden is unchanged.
MUTANTS: the forward marker reverted to `strings.Contains` reds (d);
the backward one reverted reds (e); both green otherwise.

## 8. The zones, the order and the evidence

THE ZONE MAP (one owner per file while this change is in flight):
this change owns `views/TestRunReportView.vue` (the summary block
and the Defects tab's lane mount), `components/milestones/MilestoneCombobox.vue`,
`styles/tokens.css` (the two new tokens), the three defects components
of items 3 and 5, `components/ui/TorPopover.vue`, the 17 debt files'
named declarations, the gate, scanner, fixtures and known files, and
`internal/server/it_ui_paths_golden_test.go`. SHARED with
`improve-dashboards` (its zone table, its design 7): `DashboardFilterBar.vue`
and `TestRunsView.vue` (item 4's one-line colour edits here; it regroups
both), `DESIGN.md` and `web/STYLEGUIDE.md` (other sections of each), and
the `board` and `runs` keyViews baselines. A code file has one owner:
whichever implementation opens first owns it, and if that is
`improve-dashboards`, those two entries' fixes travel to it with the
record's emptiness landing last; the master folds the doc lines at each
landing (A8's class) and refreshes the two baselines once, on the
composed tree. NOT shared: `BoardBareHeader.vue`, `DashboardTabs.vue`
(named untouched by it), `styles/tokens.css` (this change's), `ui/` primitives. The reader file is shared with `fix-server-red-set-2` only
if that change edits it; the master sequences the two landings.

THE ORDER: items 1, 3, 5, 6, 7 are independent; item 2 before any
baseline refresh of the report head; item 4 last among the UI items
(its baselines are refreshed once, after every colour edit).

THE EVIDENCE (testorama-design's process): items 1, 2, 3, 4 and 5 carry
screenshots (desktop 1440 and 390, both themes, localStorage cleared):
1, the Back sequence at 390 (detail, overview sheet, bare report); 2,
the report head for every verdict word; 3, the refused save with the
focused verb; 4, before and after pairs of each real site; 5, the two
Defects-tab states. Items 6 and 7 have no surface.

THE REVIEW TIERS (AGENTS.md rule 2; the owner's ruling of 2026-12-03):
the spec opus; the code sonnet (all seven); the UI opus for items 1,
2, 3, 4 and 5 (navigation, a design-system token, focus, colour, copy),
in parallel with the code review on one commit (A10).
