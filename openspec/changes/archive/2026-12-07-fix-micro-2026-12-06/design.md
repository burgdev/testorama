# Design: fix-micro-2026-12-06 (the daily micro)

One lane, twelve items; the eleventh (the baselines) is the master's hand, and
items 12 and 13 came after the one review (a comment fold, the shim's props type
landed on three proofs); item 14 came after them (the SFCs' named exports into
sibling modules: the rule, the inventory and the proofs are its proposal line).
Each item is its proposal line; the rulings and the oracles are here.
The owner's ruling A13 (2026-12-03) is the law of the change: comment,
doc, citation and config fixes, one lane, one review, one landing.

## Context

THE LANE works in its clone, commits as the bot, never pushes; commands
through the devtool; `dev lint` ONCE, at the end; vitest by hand passes
`--maxWorkers=2` (the lane-worker law). TWO BINARIES serve items 1 to
3: a fresh clone carries no bridge file (`web/distembed_gen.go` is
`web/.gitignore`'s), so its server tests compile WITHOUT the bundle.
That is the UNBUILT reading, taken first; then one `dev build` embeds
the bundle and the same tests give the BUILT reading. The helper's law
(fix-server-red-set-2's design, THE LAW): a test that reads the built
product skips, by a named reason, when its binary was compiled without
it, and never when compiled with it; TestMain counts the skips when the
bundle is absent and fails the binary on one when it is embedded.

IN FLIGHT at drafting: `improve-dashboards` (its fix round 2),
`unify-defects-runs-anatomy`, `fix-dashboards-tabs-a11y`. None names a
zone of this change (their design zone tables and deltas, read). The
archived `fix-web-followups` is cited by two of them as the landed B2:
item 5 edits that record's oracle WORDING only.

## Goals / Non-Goals

**Goals:** every reader-facing remedy names a recipe that exists; no
assert of the server package drops without a word; the counted road carries the four shell-reading tests the design names, while `requireWebBundle`'s own gate (its CI fatal and its local skip alike) and `TestWireCompressionStaticAsset`'s discovery skip stay as they are (Q1, RULED: the letter; both the ledger's);
the merge wording (code and spec) says what the pin made true; the
archived oracle names a command that runs; the main specs carry the
lifecycle requirement; the four owed pins exist; the devtool binary is
ignored; the styleguide group's two pre-existing reds are diagnosed and
refreshed once, by rule.

**Non-Goals:** any product behaviour; the field name `detached` and the
triage row's note string; the 390 styleguide frame's width; the helper's
law as a main-spec
requirement (the proposal's list).

## Decisions

### 1. The remedy string, and the gate (item 1)

`just web build` is the entry: the `web` dispatcher's default arm runs
`_web-build`, which holds the compile slot around its steps. Four
remedy strings (the notice's `<code>`, `TestUIShell`'s pin,
`requireWebBundle`'s `t.Fatal` and `t.Skip`) and nine comments that
name the command. RED FIRST on the UNBUILT reading: the pin reads
`just web build` while the page still reads the old, and the not-built
branch reds at "lacks build guidance"; the page corrected, green. The
generated bridge file's header keeps Go's generated-file form (`//
Code generated ... DO NOT EDIT.`). THE GATE: `git grep -n "just
web-build" -- . ':(exclude)openspec'` prints nothing (`openspec/`'s
ledger and archives quote the defect as history).

### 2. The routing matrix: its own shell-reading test (item 2)

THREE ROADS. (a) `skipWithoutBundle` on the whole matrix: rejected. It
would silence, in a node-less tree, every assert that holds of the
notice page as of the shell (the base path equals the style path by
bytes, the reserved `compare` 404s, the awesome root's nonce contract,
the unknown-style 404s). (b) A named drop, a `t.Log` in the unbuilt
branch: rejected. Logged is neither counted nor guarded:
`shellSkipCheck` cannot see it, and a mutant deleting the assert leaves
no trace in a quiet run. (c) RULED: the `#app` assert is a shell-reading
test of its own on the helper's road. Unbuilt: the matrix PASSES on its
both-mode asserts and the new test SKIPS, counted, `web-dist-not-
embedded`, naming `just web build`; built: both pass, and a skip fails
the binary. The matrix reads no `web.Built()` after the change. Default
name `TestReportStyleTestoramaRootIsTheSPADocument` (the implementer's
to rename; the report says so). THE READING: the four shell-reading
tests of the package by name (`TestSecurityUserContentCSPExtras`,
`TestUIShell`, `TestUIStorageDeepLink`, the new one), unbuilt: four
skip lines by the named reason and the counts' line reads
`shell-reading skips 4`; built: four passes, no skip, an empty clause.
MUTANTS: the style root serving another document while built (the
notice, or the vendored app) reds the new test on the BUILT binary;
the helper's call replaced by a bare `t.Skip` drops the unbuilt count
to 3. An assert deleted leaves the test vacuous and reds nothing: the
review reads that in the diff.

### 3. The export road (item 3)

`skipWithoutBundle` is unexported in `package server`
(`it_security_usercontent_test.go`); `it_ui_test.go` and
`it_report_styles_test.go` are `package server_test`. They reach it by
the road `export_test.go` already carries for the counters and the
checks (`EnvBootCounts`, `ShellSkipCheck`): one more name,
`SkipWithoutBundle`. `TestUIShell`'s four notice asserts stay BEFORE
the call: a failing one still fails the test (Go reports FAIL over
SKIP). `requireWebBundle` keeps its CI fatal: under CI the bundle is
required, and the helper always skips. Its local skip stays its own (Q1, RULED at the review: the letter; the counts' line reads four).

### 4. The merge wording, to the pin's law (item 4)

THE LAW, one sentence: every occurrence the void loads PINS to the
survivor outright, whatever the broadening's reason; nothing re-enters
matching or triage; the source's shape is claimed for the survivor in
the registry, so a later failure of it attaches to the survivor. The
void loads the VISIBLE occurrences (`r.hidden = 0`, no hidden run): the
comment says so in a clause rather than over-claim (the hidden ones are
the ledger's item). The starting texts are appendix A. The two MODIFIED
blocks were built from the main spec by script and differ in three
phrases (appendix A's last part); the reviewer re-diffs them.

### 5. The by-hand form (item 5)

Eight sites, one file. The form per site: the vitest slice by hand, the
spec file named. The mapping: `reportDetailSheet`, `reportHeadSubRow`,
`defectsCustomPatterns`, `reportV3List`, `defectsFrameV3` to
`tests/<name>.spec.ts`; `designSystemLaw` and `designSystemLaw.fixtures`
to their two files; `TorPopover` to `tests/ui/TorPopover.spec.ts` (the
task's own PINS line names it). One provenance note at the file's head
(appendix B); the Go oracle in the same file stays.

### 6. The devtool binary (item 6)

`.gitignore`'s "stray runtime artifacts" block: a two-line reason and
`/devtool`. GATE: `git check-ignore -v devtool` names the line; a
worktree holding the binary reads clean in `git status --short`.

### 7. The lifecycle requirement (item 7); P2c (item 8); the mask (item 9)

(7) ADDED, the archived delta byte for byte; the archive step places it
(the tool appends a requirement at the main spec's end, where the two
latest landings stand). Its two
scenarios are pinned on the tree: `TestMergePinsEverySourceOccurrence`'s
last leg (the source's shape, failing again, attaches to the survivor;
no suggestion minted) and `defectsSuggestionLifecycle.spec.ts` (the
ask). The lane cites both in its report; no code moves.

(8) THE CODE IS RIGHT; THE PINS ARE OWED. P2b covers the all-shared
shape on Set up alone. THREE LEGS join it: (1) an ALL-SHARED Tear down
(every expandable node shared): under "hide fixtures" no step row and
no ghost, and the ghost is back with the fixtures; (2) a Set up of ONE
SHARED NESTED STEP and one plain leaf: the leaf renders, no ghost; (3)
the same shape on Tear down. THE FOUR MUTANTS, each with the leg that
reds it: Set up's guard on the unfiltered list (P2b, and leg 2); Tear
down's guard on the unfiltered list (leg 1; survives P2b today); Set
up's guard as `visibleSetupSteps.length > 0` (leg 2); Tear down's as
`visibleTeardownSteps.length > 0` (leg 3). "Both guards as
`visible*.length > 0`" reds on legs 2 and 3. The mechanics (one pin or
three) are the implementer's, checked in the code review by mutation.

(9) THE PIN reads the `<mask>` element of a mounted ring:
`maskUnits="userSpaceOnUse"`, `x="0"`, `y="0"`, `width="100"`,
`height="100"`, on a ring with slices and on the empty ring (the
`<defs>` render in both). MUTANTS: the height halved; the width halved;
`maskUnits` removed (its default, objectBoundingBox, would read the
region as a hundred times the box). jsdom lays nothing out: the pin is
an attribute read, as P2's is; the pixel proof is the landed change's.

### 8. Item 10: THE NOTE for `fix-dashboards-tabs-a11y`

For that change's master, to read at its fix round or its landing
(`DashboardTabs.vue` is its zone): `scrollActiveIntoView` computes
`left = active.offsetLeft - el.offsetLeft`. `.dtab-slot` carries
`position: relative`, so a tab's `offsetParent` is its own slot and its
`offsetLeft` is its offset inside that slot (about 0); the narrow
scroller's `offsetLeft` is read in the scroller's own offsetParent.
The difference is not the tab's offset in the scroller: by the numbers
it is about minus the scroller's page offset, the first disjunct (`left
< el.scrollLeft`) then holds at any scroll position, and the scroller
is sent to 0 on every route change and tier entry, the strip snapping
back to its start with the active tab possibly out of view. DERIVED,
NOT RUN: confirm it on that change's tree at 390. PRE-EXISTING (the
narrow scroller of the mobile law R4); it SURVIVES that change's R1
restructure (the `div` scroller wrapping the box-less `ul`: the slot
keeps its box and its position). The compact chips strip reads one
frame (its chips are the scroller's direct children, the scroller
unpositioned) and is not touched. THE LAWFUL FORM reads one frame:
`active.getBoundingClientRect().left -
el.getBoundingClientRect().left + el.scrollLeft`. A logic fix with a
pin (a mocked geometry at the unit tier, red first on the tip),
outside A13's class: that change's fix round by steer, or a one-item
change once it lands.

### 9. The styleguide baselines: diagnosed, then the master's hand (item 11)

THE EVIDENCE. READ: all four `TorEntityId` baselines were last written
at `37f8b113` (2026-11-22); the `detector` kind entered `FIXTURE_IDS`
at `1c04a93a` (2026-11-26); the section's first row is one
`TorEntityId` per entry; the committed DESKTOP baseline shows seven ids
in that row and the 390 one seven lines (both read by eye). OBSERVED:
an earlier lane's visual run (2026-12-03, the tree at `8f24edf8`) left
the light 390 pair under
`~/.tmp-ci/anat-d-base/_work/visual-artifacts/`: the actual 117 by
1341, the expected 117 by 1317, the first row reading eight ids, and
the diff's counted pixels beginning at the eighth line (`DET-
JS7K3Y2`) and covering all below it; above it, sub-threshold noise
alone. THE RULING: a STALE BASELINE. The eighth id is one line more at
390 (24 px: the row's line box and its gap); at desktop it joins the
row, and its pixels stay under `maxDiffPixelRatio: 0.001`, which is
why only the 390 pair reads red. The desktop pair differs too (the
appended id): the master refreshes whatever the composed tree's run
marks, each by its diff image. `TorEntityIdCard`: MISSING, four files
(`SECTIONS` since `22bc2f92`; never a PNG on any ref; the same run's
actual is 924 by 402 at light desktop).

THE HANDS. `dev visual` is the whole suite with no filter: a heavy
gate, the quiet window's. THE LANE writes no png and runs no visual
gate. THE MASTER, in the quiet window at the composed tree, runs it
once, reads the diff images (the `TorEntityId` 390 pair must show the
observed shape: counted pixels from the eighth line down and none
above; else the refresh is refused and the item returns BLOCKED with
the diff), reads the four new card cells (the card section, both
themes, both frames), and commits the six in the landing, named in its
message. A refresh without a diff image fails the review (P14's rule).

## Risks / Trade-offs

- [A MODIFIED block drifts from the main spec] -> built by script from
  it; the diff is the three phrases of appendix A; the reviewer re-diffs.
- [The new test doubles an assert] -> it is the matrix's assert MOVED:
  the matrix loses its conditional in the same commit.
- [The counts' line moves] -> the unbuilt count is four, not one; the
  committed-tree battery builds the bundle, so its clause stays empty.
- [A baseline refreshed for a wrong reason] -> the composed tree's
  diff image is read against the observed shape; a counted pixel above
  the first row's eighth line is BLOCKED, the diff in the record.
- [Item 4 cites a test by name] -> the name is stable since `6f655c72`;
  a later rename is a grep, and the comment is re-read at the review.

## Open Questions

- Q1 (item 3), RULED at the review: THE LETTER. `requireWebBundle`
  keeps its own local skip, uncounted; its two messages alone are
  corrected. Why not the recommended call: the whole truth is not
  reached by it. A FIFTH uncounted shell-reading skip stands beside it,
  `TestWireCompressionStaticAsset` (`internal/server/
  it_compression_test.go`): unbuilt, the notice carries no hashed asset
  and it skips "no hashed asset referenced in the shell (bundle shape
  changed)", a reason naming a shape change and not the absence. Three
  oracles are written for four, and a sound gate (it never skips when
  built) hides nothing. Both are the ledger's: one `skipWithoutBundle(t)`
  before each; the count would then read eight.
- Q2 (item 1): the gate over all thirteen sites (recommended: one grep
  at zero), or the four remedy strings alone with the nine comments
  left to the ledger? Default: thirteen.
- Q3 (item 5): the provenance as one head note (default), or a
  parenthesis at each of the eight sites?

## Appendix A: the starting texts (item 4)

`MergeDefects`' head comment, replacing the block whole:

    // MergeDefects is the ATOMIC merge (design §1.3 #16, finding 8): in ONE
    // transaction, (1) the target's pattern broadens to claim both shapes
    // (an override; the suggestions it covers resolve and attach), (2) the
        // source voids (the no-resurrection gate: `match_source` flips to
    // override, no custom row is written): every occurrence the void
    // loads, the visible match-kind ones (a hidden one stays on the voided
    // source, a ledgered gap), PINS to the target outright, whatever the
    // reason - nothing re-enters matching (voidDefectForMergeTx;
    // TestMergePinsEverySourceOccurrence) - the source's suggest-role
    // claims release, its fingerprint stays unclaimed, and its shape is
    // claimed for the target in the registry, so a later failure of that
    // shape attaches to the target, (3) optionally the source invalidates.
    // Any failure rolls the whole merge back.
    //
    // The reason field carries the honest non-broadened outcomes:
    // opposite-wildcards (no single pair can cover both shapes),
    // target-patternless (the target has no effective pattern - a
    // signature-less computed defect - so there is nothing to broaden; the
    // union is not representable ON the target), already-covered (the
    // target's pair is unchanged) and pattern-conflict (the merged pair is
    // another defect's active custom: the broaden skips, the merge holds).
    // All still void the source and move its occurrences to the target. An
    // INVALID target refuses 409 before any write: nothing can ever
    // attach to a voided defect.

`DefectMergeResult`'s two comments: `Detached` reads "source
occurrences moved to the survivor (pinned; none re-enters triage)";
`Reason`'s list gains `pattern-conflict` before "(when not broadened)".
THE SPEC'S THREE PHRASES: the bulk MERGE body's "occurrences re-enter
and attach to the survivor" reads "its occurrences pinned to the
survivor"; the pattern web surface's Merge bullet reads "void the
source's pattern: its occurrences pin to the target outright, whatever
the broadening's reason, and never re-enter matching; its abandoned
fingerprint stays unclaimed per the no-resurrection rule, and its shape
is claimed for the target in the fingerprint registry"; its scenario's
THEN reads "A's pattern is voided and A's occurrences pin to B
outright, whatever the broadening's reason, and A's abandoned
fingerprint stays unclaimed".

## Appendix B: the archived tasks' head note (item 5)

    > Oracle wording corrected by `fix-micro-2026-12-06` (2026-12-06):
    > the web oracles below first read `dev test <Focus> web`, which is
    > Go's `testf` with `web` for a package (that Go package carries no
    > test: a vacuous pass); the web vitest takes no file filter through
    > the devtool. Each now names the by-hand focused form the lane-worker
    > law has, `cd web && pnpm run test <spec files> --maxWorkers=2`
    > (`test` is `vitest run`). The readings the lane reported stand.
