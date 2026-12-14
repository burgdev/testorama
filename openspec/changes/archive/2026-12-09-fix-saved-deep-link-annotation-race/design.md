# Design: fix-saved-deep-link-annotation-race

Basis: the master's brief of 2026-12-09 ("THE FINDING (P1, measured by
the named card's implementer): a filterless `?saved=<id>` deep link
loses its annotation when the filter bar's saved list lands after the
RSQL; the token is then re-annotated with the first saved filter that
shares its text ... The named card's Rename, scope and favorite actions
save against whichever filter the race re-annotated ... Measure first,
on the tip, in both themes at 1440 and 390: the race's window (which
landing wins when), what a user sees, what a save writes, with two
same-text saved filters and with distinct texts. Read the saved list's
loading order and the deep link's parse ... the pins (unit and journey)
and their mutants; the zones"), against HEAD `0790feef` (the cut; the
main spec file unchanged at `6509470b`, the worktree's HEAD at the
commit). THE MEASURE ran on `3df2d320`; the five commits between touch
no file of the zones (`git diff --stat 3df2d320 0790feef --
web/src/components/filter/ web/src/views/TestRunsView.vue
web/tests/torFilter.spec.ts web/tests/runsFilterBar.spec.ts` is empty),
and the requirement block is byte-identical at both. THE RECORD:
`~/.tmp-ci/nck-impl-logs/probe-race.cjs` and `.out`. THE CODE:
`web/src/components/filter/TorFilter.vue` (`annotatedIds`,
`savedFilters`, `namedCandidates`, `coverOf`, `segments`,
`activeAnnotations` and ITS WATCH, `loadSaved`, `addSavedFilter`,
`openNamedCard`, `putFilter`, `commitRename`, `setScope`,
`toggleFavorite`); the bar's host `web/src/views/TestRunsView.vue`
(`savedId`, `onQuickPatch`, `patchQuery`, the `savedDefs` resolver);
`web/src/components/filter/TorFilterQuickChips.vue` (`load`, its
`props.saved` watch); `web/tests/torFilter.spec.ts`,
`web/tests/runsFilterBar.spec.ts`,
`web/tests/journey/named-card-keyboard-walk.e2e.ts`. THE LAWS:
web-ui-query-builder "Named saved filters" and "Templates combine and
render as names"; web-ui-shell "Filterable test run list"; the archived
`fix-filter-unification` design §3.2 ("the name is a lens, the
expression is the truth": annotated ids win over unannotated matches; a
dead annotation degrades to plain tokens); `fix-filter-round-2`'s
combine law. THE MEASURE (the lane-worker and testorama-design rules,
on a clone): `~/.tmp-ci/sdr-spec`, branch `sdr-spec`, the tip built by
`pnpm run build` and the Go build under the compile slot (never the
devtool's or just's web build, no install: `node_modules` linked to the
worktree's, lockfile identical), served by the justfile's
`_journey-serve` shape by hand on 127.0.0.1:8939 with the demo seed
through the public API; the pid recorded and the server stopped by
`scripts/stop-recorded-pid.sh` each time. THE BROWSER: Playwright
1.64.1's Chromium (HeadlessChrome), the only engine installed. The
probes, their outputs and the shots: `~/.tmp-ci/sdr-spec-logs/`
(`measure-race.cjs`, `.out`, `.rows.jsonl`, `.json`,
`measure-race.summary.txt`, `trace-race.cjs` and the `trace-*.out`
files, `cousin-probe.cjs` and `.out`, `shots/`). The clone is clean at
its HEAD; the instrumented and the candidate builds below were never
committed (their patch is kept as `candidate.patch`).

## 1. The defect, measured on the tip

### 1.1 The world

Saved filters made through the public API on the seeded `demo` project:
A "sdr A same text" and B "sdr B same text (the deep link)", both
`status==failed`, scope project; the server lists A before B (creation
order). The page: `/projects/demo/testruns?saved=<B>` with no `?filter=`.
THE MATRIX: two worlds (same text; distinct text: C `status==broken`
beside B), two themes (light, dark: the journeys' storage keys), two
viewports (1440x900; 390x844 with `isMobile` and `hasTouch`), three
orders: NATURAL (no interception, four loads a cell), HOLD-2 (the page's
SECOND list request, the bar's, answered 400 ms late: two loads) and
HOLD-1 (the FIRST, the host's, 400 ms late: two loads). 64 loads; every
name, scope and favorite a PUT changed was restored through the API
before the next load (verified after each scenario: the list empty).

### 1.2 The window, and which landing wins

| order | same text: the URL's `saved` over time | verdict | distinct text |
|---|---|---|---|
| natural (16 loads) | `B` (no filter) > `B` (filter lands) > NONE > `A` | 16 WRONG | `B` > `B` > NONE > `B`: 16 right at the end, the annotation absent for 5 to 25 ms |
| hold-2 (8 loads) | the same; `A` enters when the held list lands | 8 WRONG | the same, absent for 271 to 382 ms |
| hold-1 (8 loads) | `B` > `B`: one navigation, nothing dropped | 8 OK | the same |

The times are the page's own (the `replaceState` hook, stamped against
the navigation), the same-text world: the drop 18 to 59 ms after the
RSQL lands in the natural order and 24 to 41 ms under hold-2; the
re-annotation 6 to 28 ms after the drop in the natural order and 165 to
306 ms under hold-2 (the distinct world: 11 to 53, 5 to 25). The list
was fetched FIVE times in a
losing load (the host, the bar, the chips, then the chips again after
each of the two annotation changes: the initiators read through CDP)
and three times in a winning one.

WHICH LANDING WINS: the host's, on loopback, always (16 of 16 in each
world's natural cells, the finding's 6 of 6, this lane's four
natural-order traces: three on the tip, one on its instrumented twin).
THE WINDOW is not the network's: the two answers arrive 2 to 3 ms
apart. It is the thread's: the host's continuation (its RSQL into the
route and the re-render) holds the main thread for 35 to 45 ms, and the
bar's list resolves 31 to 37 ms after the route carries the RSQL
(design 2). Off loopback two parallel GETs may answer in either order;
the window stands wherever the bar's list resolves inside that span
after the host's answer.

### 1.3 What the user sees

In both themes at 1440 and at 390 alike: at rest the token reads "sdr A
same text" and the card's title the same (the wrong filter's name); the
right name "sdr B ..." shows only briefly (19 ms in design 2's trace:
the token B at 703, A at 722) while the drop is already queued behind
it (`shots/same-text-*-natural.png`: the card on A in each cell). AT 390 the token rests behind the bar's `+N` chip (`+1`; the
probe tapped the chip to read it): the wrong name is one tap away.

### 1.4 What a save writes

Rename on the card: the PUT's URL carries A's id (24 of 24 losing
loads); scope (`{"scope":"group"}`) and favorite (`{"favorite":true}`)
likewise (the first load of each cell: 8 of 8). In the eight winning
loads every PUT carries B's id.

### 1.5 The cousins: the same substitution without the race

| world (1440, light) | the URL's `saved` over time | token, card | Rename PUT |
|---|---|---|---|
| `filtered-link-B`: `?filter=<expr>&saved=<B>` | `B` > `B` > NONE > `A` | A | A |
| `filtered-link-A`: `?filter=<expr>&saved=<A>` | `A` > NONE > `A` | A | A |
| `dead-sibling`: `saved=<deleted X>` | `X` > NONE > `A` | A | A |
| `bare-text`: `?filter=<expr>`, no annotation | NONE > `A` | A | A |

THE SECOND DOOR: a link that arrives WITH its query is dropped in the
bar's own SETUP (design 2.4): no race, every load. THE THIRD: a dead
annotation is not allowed to die; the first same-text filter takes its
place. THE FOURTH: a bare query equal to a saved filter is annotated
with the first of them. With ONE same-text filter the promotion brings
the same id back and nothing shows, save the two navigations and the
chips' two refetches: the view spec's own header says so ("drops an
annotation whose filter no longer covers the query (then re-asserts one
that does)", `runsFilterBar.spec.ts`).

## 2. The cause, on one clock

The watch, `loadSaved` and the mount were logged from a clone-only
instrumented build of the same tree (five log statements: the watch,
`loadSaved`'s start and end, the mount and the unmount; never
committed; `trace-dbg-*.out`), every event stamped on the page's clock.

### 2.1 Two loads of one list

`537 ISSUE #1` the host's resolver (`TestRunsView`, the `savedId`
watch, `immediate`: issued in setup). `589 ISSUE #2` the bar's
`loadSaved` (`onMounted`: 38 to 52 ms later over the traces, its chunk
lazy). `590 ISSUE #3` the chips'. `638`, `640`, `641` the three answers'
headers.

### 2.2 The watch drops what it cannot verify

`658` the host's RSQL is in the route. `664` the bar's watch runs on the
new `props.filter`: `propIds B, active "", list []`: it EMITS `""`. The
guard covers only the filterless moment (`props.filter.trim() === ''`);
the moment between the RSQL and the list is uncovered. `695` the bar's
list resolves; `696` the watch reads `active B`, too late: `703` the
token renders B, right, and `715` the drop's navigation lands.

### 2.3 The candidate loop substitutes, and the watch writes it

`718` with no annotated id left, `namedCandidates` is the bare list in
its order; the first filter whose `coverOf` hits the whole query (A) is
the segment's name, and the watch, reading `propIds ""` against
`active A`, emits A: `731` the URL wears `?saved=<A>`. The loop is the
archived design's lens (§3.2); the write-back is nobody's ruling.

### 2.4 The mount door

The filtered link: `388` the watch's `immediate` run, still in setup
(`mounted` logs at `412`), `propIds B, active "", list []`: it emits
`""` before any request exists. `455` the URL loses the id; `504` the
list lands, `active A`; `516` `?saved=<A>`.

## 3. The ruling: the annotation is the link's

THE LAW, two clauses, in the bar (`TorFilter.vue`'s annotation watch):

### 3.1 Law A: nothing is dropped before the list answers

`savedFilters` is NULL until the project's list has answered (a ref
holding `SavedFilter[] | null`; every reader that only iterates reads a
coalesced array). The watch's getter carries the loaded flag and its
callback returns at once while unloaded. `loadSaved`'s failure keeps
what it has (unloaded stays unloaded; a loaded list stays): an
unanswered list is no verdict. Both doors close: at mount (A returns
before any list exists) and in the race (A returns until the list is
in memory). After the answer the watch judges as before, and the
shared-link scenario keeps its read: a dead annotation still leaves
once the list that says so has landed (pin 4).

### 3.2 Law B: the watch only subtracts

The emission is the annotated ids that still cover, in the
annotation's own order (`annotatedIds` filtered by the live set), never
the live set itself. An id enters `?saved=` by `addSavedFilter`, by the
save flows, by the chips' toggle or by the link: the watch removes, it
never adds. The lens stays: an unannotated match may lend its name to
the token (the archived design's §3.2; "Templates combine and render as
names"); the URL is not rewritten for it, and the named card on such a
token acts on the filter whose name it shows, as it always did.

### 3.3 What stays

The host's resolver (`savedDefs`: the id resolves to the RSQL, the
combine law's guard before the patch); `onQuickPatch`'s coalescer; the
chips (`load`, their `props.saved` watch); `namedCandidates`' order
(annotated first); `coverOf`; the filterless guard (a filterless link
keeps its annotation until its RSQL lands, even after the list); the
dead-annotation unit cell's final read (`['']`).

### 3.4 The candidates, measured

A clone-only sketch of the two laws (`candidate.patch`: the null state,
the early return, the subtraction, the failure that keeps; 18 lines
added, 9 removed in one file) was built and run through THE SAME matrix
and the four cousins: 64 of 64 loads keep the id, and the cousins read
as the laws say (the numbers in section 8). Not committed; the
implementer owns the code. ONE RESIDUAL, stated: on a lens token (no
annotation, a same-text filter named) the card's writes reach the
filter whose name the token shows, as before; the URL no longer claims
it.

### 3.5 The order

None: no open change edits this block, and none edits these files at
HEAD: `fix-journey-preexisting-reds` (archived `6233e700`) LANDED its
one coarse rule in `TorFilter.vue`'s style block (`431666ff`, after
this design's base; the script above it byte-identical), so Z1 is free,
as that change itself ruled the named card's landing;
`fix-pickers-combobox-laws` does not touch the file and runs
`torFilter.spec.ts` as a read-only gate. The neighbour
block ("One filter component, every surface": four archives of the day
and `fix-pickers-combobox-laws`' open delta) is not this change's.

## 4. Pins and the mutants that red them

THE UNIT CELLS (pins 1 to 6, 2b and 6b: `web/tests/torFilter.spec.ts`, beside
"named tokens (§3)"; the mock gains a list the cell holds: a promise it
answers or fails when it chooses; `sf-9` is a twin of `sf-1` (`os==linux`,
"Linux twin") listed before it). ON THE TIP each cell's first read is RED as stated; the six existing annotation cells stay green. THE TIP FIGURES (pin 1's `['sf-1']` after the answer; pin 6's three) and the x cell's place in that list read a harness that feeds each emission back into its prop, as the page binds it through the route; with a static prop the tip ends pin 1 on its mount-time `['']`, counts two on pin 6, and on the fix the x cell ("x on the named token removes its group and its annotation") reads no `update:saved` at all (its `['']` on the tip was the mount-time drop, never the x's), so there the cell sets the x's filter back on the bar before it reads, its assertion unchanged. (M4 is retired — its draft merged into M6; the numbers keep their round-1 ids.)

1. THE MOUNT DOOR. Mount `(os==linux)`, saved `sf-1`, the list held;
   no `update:saved`; the list answers `SAVED`; still none; the token
   "Linux". Tip: `['']` at mount, `['sf-1']` after. MUTANT M1 (Law A's
   early return dropped): red at the first read.
2. THE RACE DOOR, THE SIBLING FIRST. Mount `''`, saved `sf-1`, held;
   `setProps({ filter: 'os==linux' })`; no emission; the list answers
   `[sf-9, sf-1]`; no emission; the token "Linux". Tip: `['']`, then
   `['sf-9']`. M1 red; MUTANT M2 (`namedCandidates`' annotated-first
   order dropped): the token reads "Linux twin".
3. THE BARE QUERY. Mount `os==linux`, no annotation, the list answered:
   the token "Linux" (the lens stays) and no `update:saved` ever. Tip:
   `['sf-1']`. MUTANT M3 (Law B dropped: the live set emitted): red.
4. THE DEAD ANNOTATION BESIDE ITS TWIN. The list `[sf-9, sf-1]` answering after the mount; mount
   `os==linux`, saved `sf-4`: `update:saved` is `[['']]` and nothing
   else. Tip: `['']`, then `['sf-9']`. M3 red (last `['sf-9']`); M1 red.
5. THE UNANSWERED LIST. The list's promise rejects; mount
   `(os==linux)`, saved `sf-1`: no `update:saved`; the plain chips `os`
   and `linux` render, no named token. Tip: `['', '']` (the mount-time
   drop, then the catch's empty list re-firing the watch). MUTANT M5
   (the failure read as an empty list, the tip's catch): `['']`, red.
6. THE SUBTRACTION'S SHAPE. The list answered; mount
   `build.name==nightly;os==linux`, saved `sf-3,sf-1`: one navigation's
   worth, no emission; `setProps({ filter: 'os==linux' })`: exactly
   `[['sf-1']]`. Tip: green on the last read, red on the count (three).
   MUTANT M6 (any dead id drops the whole annotation): `['']`.

THE TWO LETTERS (pins 2b and 6b, added by the code review's fix round;
the same file, at the end of the pins' describe; green on the fix, RED
on the tip as each states):

- 2b, THE FOLD'S LETTER (the requirement's: two annotations naming one
  token keep the one written first in the URL). The list `SAVED` with
  the twin appended (sf-1 listed FIRST); mount `os==linux`, saved
  `sf-9,sf-1`: one `update:saved`, `[['sf-9']]`; the token "Linux
  twin". Tip: `['']`, then `['sf-9']`. M2 red (`['sf-1']`, the token
  "Linux": the list's first kept, and the named card would write to
  the other filter); M6 red (`['']`); M1 red.
- 6b, THE EMISSION'S ORDER (design 3.2: the annotation's own order,
  never the live set's). The list `SAVED`; mount
  `build.name==nightly;os==linux`, saved `sf-1,sf-3` (the tokens read
  Nightly, Linux: an order unlike the URL's): no `update:saved`. Tip:
  `['']`, then `['sf-3,sf-1']`. MUTANT M7 (the kept ids in the tokens'
  order): `['sf-3,sf-1']`, red ALONE; M3 red; M1 red.

THE VIEW CELL (pin 7: `web/tests/runsFilterBar.spec.ts`, one cell; its
header's "then re-asserts" sentence corrected). The list `[TWIN, SF_FAILED]`;
the mock answers the view's `/filters` call (the first: issued in setup)
and HOLDS the bar's (the second); mount `{ saved: 'sf-1' }` with no
filter; settle: the route is `{ filter: 'verdict==failed', saved: 'sf-1' }`
and `replace` was never called with a query lacking `saved`; release;
settle: the same, and still no such call. Tip: RED (a replace whose
query carries the filter and no `saved`, then one with
`saved: 'twin'`). M1 red.

THE JOURNEY CELLS (pins 8 to 11: `web/tests/journey/saved-deep-link-annotation.e2e.ts`,
new; A and B through the public API with one expression; the link
targets the one the API lists SECOND; each cell at 1440 and at 390 in
both themes; the token at 390 tapped out from behind `+N` when it rests
there, the fact stated in the cell).

8. THE LOSING ORDER FORCED. `page.route` holds the page's SECOND list
   GET 400 ms; a guard reads `?filter=` in the URL while the hold is on
   (else the cell is inconclusive and says so); after the settle every
   URL the page wore (the `replaceState` hook) carried `saved=<B>`; the
   token and the card read B. Tip: RED.
9. THE SAVE FROM THE CARD. On 8's world: Rename; the PUT's URL carries
   B; through the API B is renamed and A is not. Tip: RED (A's id).
10. THE LINK WITH ITS QUERY. `?filter=<expr>&saved=<B>`, no hold: the
    URL keeps B; token and card read B. Tip: RED.
11. THE NATURAL ORDER. No hold: the URL keeps B. Tip: RED on loopback
      (32 natural loads across both worlds plus this lane's four
      natural-order traces: each breaks the every-URL read); on the fix
      green in either order.

M1 reds 8 to 11 (the URL loses the id); M2 reds 8 to 11 (the token
names A and the id leaves); M3 reds pins 3, 4 and 6b ALONE: under Law A the
journeys never lose their id, so the addition has no occasion there.
The reviewers run the mutants by hand (A9).
THE UI PAIR: the token and the open card before and after, both themes,
1440 and 390 (`shots/` is the before).

## 5. The kin surfaces, by reading only

`CasesView.vue` carries `savedId` and `onQuickPatch` but NO resolver: a
filterless `?saved=` there never gains its RSQL, the guard keeps the
annotation and no token renders; an annotated link WITH its query walks
the mount door as here (design 1.5), and the fix is the bar's, so it
lands there unbidden. Every other `TorFilter` mount (the run view's
Tests tab, the composed result, the result's defects tab, the compare
bar, the registry lane, the two dashboard panels, the two nested bars)
passes no `saved`: annotated ids are empty, Law B is inert, and before
the list the tip already emitted nothing (`''` against `''`).
`DashboardFilterBar.vue` hosts the chips alone.

## 6. Found on the way, flagged to the master, NOT absorbed

- At 390 a named token with a long name rests behind the bar's `+N`
  chip (measured: `+1` for "sdr B same text (the deep link)"); the
  archived change's design 6 flagged the long expression; a long NAME
  is the same door.
- THREE READERS, FIVE LOADS: the host, the bar and the chips each fetch
  the list; the chips refetch on every `?saved=` change. A store is a
  refactor of three zones: its own change.
- The two hosts are asymmetric (`CasesView` has no resolver).
- The bar keeps its list across a project switch (no project watcher in
  `TorFilter`; the host resets its own `savedDefs`): read, not measured.
- The archived change's design 6: a token worn `edited` on a deep link
  (not re-measured here).

## 7. Not taken (with the why)

- THE HOST PASSES ITS LIST TO THE BAR (a prop): two zones move, the
  chips still fetch, and the bar's own mount door (2.4) stays open on
  every other host.
- A SHARED STORE: three zones; the two laws hold with any number of
  fetches (the candidate measured with three).
- THE BAR RESOLVES THE LINK: the host's resolver retires; a change of
  the host's contract (web-ui-shell "Filterable test run list") and of
  two hosts.
- RULING THE LENS OFF (plain tokens for every unannotated query): it
  changes the archived design's collapse rule and every bare query's
  look; the URL is this finding's harm, the lens is not.
- THE LIST BEFORE THE RESOLVER (holding the host's RSQL until the bar's
  list answers): it couples the host to the bar's private state.

## 8. Zones, docs and the landing order

Z1 `web/src/components/filter/TorFilter.vue` (THE FIX: `savedFilters`,
`loadSaved`, `namedCandidates`, the watch on `activeAnnotations`, the
picker's `saved-filters` binding). Z2 `web/tests/torFilter.spec.ts`.
Z3 `web/tests/runsFilterBar.spec.ts` (one cell; the header sentence).
Z4 `web/tests/journey/saved-deep-link-annotation.e2e.ts` (new). Z5 the
spec block, through this change's delta. READ ONLY: the bar's host
`web/src/views/TestRunsView.vue` (the resolver does not move);
`CasesView.vue`; `TorFilterQuickChips.vue`; `TorFilterPicker.vue` (its
`savedFilters` prop keeps its array). THE SAVED LIST'S STORE (the
brief's zone) DOES NOT EXIST: no store or composable fetches the list.
DOCS: the block is the doc; no line under `web/`, `DESIGN.md` or
`PRODUCT.md` names `?saved=`. THE WEB SURFACES for the landing's gates:
the Test runs list's filter bar (the named token at rest and behind
`+N`, the named card) at 1440 and 390 in both themes; the LAW specs
(`glyphLaw`, `designSystemLaw`, `reportTypeFloor`) and the token lint;
no CSS or token change is expected. The landing order: none.

THE CANDIDATE'S READ (3.4): on the clone-only sketch, the 64-load matrix
reads 64 OK (the same-text world 32 of 32: the URL wears `B` > `B`
alone, three list loads, every PUT on B; the distinct world 32 of 32
with no drop), and the four cousins read: `filtered-link-B` `B` > `B`
(token, card and PUT on B); `filtered-link-A` `A` > `A`; `dead-sibling`
`X` > NONE (the token lends A's name, the URL gains no id);
`bare-text` NONE (the same lens, no id written).

## 9. The review tiers

The spec: opus (round 1; A5, A6). The code: sonnet (product code, a
watch; by mutation, A9: M1 to M6 by hand). The UI: opus (the token and
the card on a live server, both themes, 1440 and 390; A10, in parallel
with the code review on one commit).
