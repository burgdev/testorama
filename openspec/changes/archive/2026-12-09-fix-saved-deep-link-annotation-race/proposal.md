# Fix the saved deep link's annotation race: the annotation is the link's

## Why

ONE FINDING (P1), MEASURED BY THE NAMED CARD'S IMPLEMENTER on 2026-12-09
(`~/.tmp-ci/nck-impl-logs/probe-race.cjs` and its `.out`: six of six
loads), AND MEASURED HERE ON THE TIP (`3df2d320`; the zones' product
files byte-identical at `0790feef`). THE FINDING, verbatim: "a filterless
`?saved=<id>` deep link loses its annotation when the filter bar's saved
list lands after the RSQL; the token is then re-annotated with the first
saved filter that shares its text (six of six loads with two same-text
filters ended on the other's id). The named card's Rename, scope and
favorite actions save against whichever filter the race re-annotated."

THE MEASURE (design 1; the lane's clone, the tip built and served on its
private port 8939, the demo seed, saved filters made through the public
API, Playwright's Chromium). The world: two saved filters with ONE
expression, A and B; the deep link `?saved=<B>` with no `?filter=`.

- THE WINDOW, in every theme at 1440 and at 390 alike (64 loads, design
  1.2): the host fetches the list in its setup to resolve the link; the
  bar fetches the same list in its `onMounted`, 38 to 52 ms later (its
  chunk is lazy); the two answers arrive 2 to 3 ms apart. The host's
  continuation (its RSQL into the route, then the re-render) takes the
  thread for 35 to 45 ms, so the bar's list resolves 31 to 37 ms AFTER
  the route carries the RSQL. The bar's annotation watch, run on the new
  filter with its list still empty, emits the drop 18 to 59 ms after the
  RSQL lands; the bar's list lands; with no annotated id left, the first
  saved filter in list order that covers the query is promoted, and the
  URL wears the other id 6 to 28 ms after the drop.
- WHICH LANDING WINS: on loopback the host's, always (16 of 16 natural
  loads drop; the nck probe's 6 of 6; this lane's four natural-order
  traces). With the bar's list held 400 ms (the losing order forced) 8 of
  8 drop; with the host's held (the winning order forced) 8 of 8 keep the
  id and emit nothing at all. The bar wins only when its list is in memory
  before the host's RSQL reaches the route.
- WHAT THE USER SEES: the token and the card read "A" (the first same-text
  filter); the right name "B" shows only briefly (19 ms in design 2's
  trace) while the drop is already queued behind it. At 390 the token
  rests behind the bar's `+N` chip; a tap on the chip reveals the wrong
  name.
- WHAT A SAVE WRITES: Rename on the card PUTs A's id; so do scope and
  favorite (design 1.4). On the forced winning order every PUT carries B's
  id.
- WITH DISTINCT TEXTS (C other expression, B): the end state is right (B
  alone shares the text), but the URL still travels without its annotation
  for 5 to 382 ms, in two extra navigations that each make the quick chips
  refetch the list (five list loads per link instead of three).

A SECOND DOOR INTO THE SAME DROP, found by the cousin worlds (design 1.5)
and traced (design 2.4): a link that arrives WITH its query
(`?filter=<expr>&saved=<B>`) is dropped in the bar's own SETUP, the watch
being `immediate` and no list existing yet: no race, 4 of 4 worlds
(`filtered-link-B`, `filtered-link-A`, `dead-sibling` and `bare-text`: each
substitutes or promotes). With ONE same-text filter the promotion brings the
same id back and the two navigations pass unseen; with two, the wrong filter
is named and written.

## What Changes

- **THE LAW (design 3): THE ANNOTATION IS THE LINK'S.** Two clauses,
  one watch, the bar's zone:
  - **A. NOTHING IS DROPPED BEFORE THE LIST ANSWERS.** The bar SHALL
    NOT remove a `?saved=` id while the project's saved list has not
    answered (an unloaded list is not an empty one; a list the API does
    not answer is no verdict, and every annotation stays). Once
    answered, an id leaves only when the filter it names no longer
    covers the query: the shared-link law below, unchanged.
  - **B. THE WATCH ONLY SUBTRACTS.** The bar SHALL NOT add an id to
    `?saved=` on its own: an annotation enters by applying or saving a
    filter, or by the link itself. A saved filter whose text equals the
    query without an annotation MAY still lend its name to the token
    (the archived design's lens, §3.2); the URL is not rewritten for it.
- **The fix (design 3): `TorFilter.vue` alone.** The list's unloaded
  state (`savedFilters` null until the project's list answers;
  `loadSaved`'s failure keeps what it has), the watch's early return
  while unloaded (A), and its result cut to the annotated ids that still
  cover (B). THE HOST'S RESOLVER, THE CHIPS, THE COMBINE LAW and the
  shared-link scenario do not move.
- **The pins (design 4):** eight unit cells on the bar (the mount door,
  the race door with a same-text sibling listed first, the bare query,
  the dead annotation beside a sibling, the unanswered list, the
  two-annotation subtraction, the fold's letter, the emission's
  order), one view cell (the host's resolver answered, the bar's list
  held), four journey cells
  (the losing order forced, the save from the card, the link that
  arrives with its query, the natural order) at 1440 and 390 in both
  themes.
- **The mutants:** the list-answered guard dropped; the annotated-first
  order dropped; the addition kept; the failed load read as an empty
  list; the subtraction widened to the whole annotation; the kept ids
  in the tokens' order. Each is named by its pin (design 4).
- **Spec:** ONE MODIFIED requirement (below), cut by a script from the
  current main spec's own bytes at `0790feef` (the file unchanged at
  `6509470b`, the worktree's HEAD at the commit): "Named saved filters" as
  it stands, plus one law paragraph and five scenarios. The block the
  brief names as the day's hot one ("One filter component, every
  surface": four of today's archives modified it, and
  `fix-pickers-combobox-laws`' open delta edits it) is NOT touched.
- **Docs:** none falsified (no doc under `web/`, `DESIGN.md` or
  `PRODUCT.md` names `?saved=` or the annotation); one spec-file header
  sentence that describes the drop-and-reassert is corrected in its own
  zone (design 8).
- **No host, chip, store, wire, grammar, migration, token or CSS
  change.** Not breaking: an annotated link keeps its id in every order.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-query-builder`: ONE requirement, MODIFIED.
  - "Named saved filters": the requirement AS THE MAIN SPEC READS IT
    (byte for byte this change's base) plus THE LAW (A and B above) and
    five scenarios: "A filterless deep link beside a same-text filter",
    "The link that arrives with its query", "The saved list does not
    answer", "A query equal to a saved filter, unannotated" and "A dead
    annotation beside a same-text filter", each naming its mutant.
- NOT MODIFIED, and why: "One filter component, every surface" (the
  hot block: four archives of 2026-12-09 modified it and
  `fix-pickers-combobox-laws`' open delta edits it; the annotation law
  is not its text); web-ui-shell "Filterable test run list" (the host's
  resolver keeps its contract: the id resolves to the RSQL); the
  design-system, api-query and auth-tenancy blocks that mention saved
  filters (wire and tenancy do not move).

## Impact

- **Code (by symbol; design 8):** Z1 `web/src/components/filter/TorFilter.vue`
  (`savedFilters`, `loadSaved`, `namedCandidates`, the watch on
  `activeAnnotations`, the picker's `saved-filters` binding): the fix.
  Z2 `web/tests/torFilter.spec.ts` (beside "named tokens (§3)"): the
  unit cells. Z3 `web/tests/runsFilterBar.spec.ts`: one cell and its
  header's reassert sentence. Z4 `web/tests/journey/saved-deep-link-annotation.e2e.ts`:
  new. Z5 the spec block, through this change's delta.
- **Read only (design 8, the zones named after reading):** THE BAR'S
  HOST `web/src/views/TestRunsView.vue` (`savedId`, the `savedDefs`
  resolver, `onQuickPatch`); `web/src/views/CasesView.vue` (the other
  host, no resolver); THE CHIPS `TorFilterQuickChips.vue` (`allFilters`,
  `load`). THE SAVED LIST'S STORE DOES NOT EXIST: no store or composable
  under `web/src/stores/` or `web/src/composables/` fetches the list
  (`filterEdit.ts` holds the editing flag alone); three readers fetch it
  independently on the Test runs page.
- **Pins and mutants (design 4):** eleven pins; the mutants that red
  them named per pin.
- **Docs:** rule 5 is met by the block; no other line is falsified.
- **Found on the way, flagged to the master, NOT absorbed (design 6):**
  the token behind `+N` at 390 for a long name; three readers and five
  list loads per deep link (a shared store is a refactor of its own);
  `CasesView` carries no resolver (the two hosts are asymmetric: there
  a filterless `?saved=` never resolves, and the guard keeps it,
  unread); the token worn `edited` on a deep link, which the archived
  change's design 6 already flagged (not re-measured here).
- **The order:** none: no open change edits this block
  (`fix-pickers-combobox-laws`' delta does not mention it).

## Deferred

NONE of this change's own. Design 6's findings are the master's to
queue, each with its measure.
