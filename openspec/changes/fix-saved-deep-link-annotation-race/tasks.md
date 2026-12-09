# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". This spec is reviewed by opus (round 1;
re-check rounds on sonnet, A5 and A6) BEFORE any implementation; the
code review (sonnet: product code, a watch; by mutation, A9) and the UI
review (opus, the token and the named card on a live server in both
themes at 1440 and 390, A10) run in parallel on one commit; a fix-first
verdict gets one fix round to the same implementer (A7); implementers
never commit: the master lands by strict pathspec, then the committed
tree is re-checked. Commands go through the devtool (`just dev ...`),
never raw `npm` or `pnpm`; the web unit slice runs by hand in the
lane-worker law's form; `dev lint` ONCE, at the end; never two
compile-heavy gates at once in the lane. Symbols, not line numbers (A4);
the test mechanics are the implementer's. ONE FINDING in the bar's zone,
five zones (design 8); THE HOST'S RESOLVER, THE CHIPS AND THE PICKER DO
NOT MOVE. THE CUT: this change's one MODIFIED block is the main spec's
block at `0790feef` (unchanged at `6509470b`) plus its additions (one
law paragraph before the scenarios, five scenarios at the block's end;
cut by a script from the main spec's own bytes: its 23 lines kept, none
dropped). THE WORLD every before and after reads (design 1.1): the
lane's own server on its private port, the demo seed, two saved filters
made through the public API with ONE expression (A created first, the
link's target B second: the server lists A before B), the filterless
deep link `?saved=<B>` on the Test runs list, the URL's history read
through a `replaceState` hook installed before the page's scripts, the
token and the card read after a settle, a Rename on the card captured as
the PUT's URL and confirmed through the API.

## 1. The before, on the tip

- [x] 1.1 The journey's cells (design 4, pins 8 to 11), written first
      and run on the tip. ORACLE: RED on every cell: the URL the page
      wore reads `saved=<B>`, then no annotation, then `saved=<A>` (the
      forced losing order and the natural order alike); the token and
      the card read A's name; the Rename PUT carries A's id.
      (THE MEASURE, this spec lane, on the tip `3df2d320` built and
      served on the lane's private port 8939: 64 loads, both themes at
      1440 and 390: the same-text world 24 of 24 losing loads wrong (16
      natural, 8 forced), 8 of 8 winning loads right; the records under
      `~/.tmp-ci/sdr-spec-logs/`: `measure-race.summary.txt`,
      `measure-race.rows.jsonl`, `shots/`.)
- [x] 1.2 The unit cells (design 4, pins 1 to 6) and the view cell (pin
      7), written first and run on the tip. ORACLE: RED on pins 1 to 5
      and 7 as each states (an emission before the list answers, an
      emission after it that adds an id); pin 6 green on its last read
      and red on its count (three emissions, one expected, in a harness
      that feeds each emission back into `saved` as the page does, design
      4's preamble; two with a static prop); GREEN on the tip and staying
      green: "a DEAD annotation degrades to plain tokens" (its last
      emission `['']`), "a matching saved filter renders as ONE named
      token", "x on the named token removes its group and its annotation"
      (on the fix green once the x's filter reaches the bar: design 4's
      preamble), the combine law's `['sf-1']`, the view's "?saved= is
      bound" (its final route) and "THE MIRROR LAW".
- [x] 1.3 The BEFORE pair on the lane's own server (design 4, THE UI
      pair): the token at rest and the open card at 1440 in both themes
      and at 390 (the token behind `+N` where it rests there), beside
      this spec lane's `shots/same-text-*` (the card on A's name).

## 2. Z1: the bar (`web/src/components/filter/TorFilter.vue`)

- [x] 2.1 THE UNLOADED STATE (design 3.1): `savedFilters` is null until
      the project's list has answered; every reader that only iterates
      (`namedCandidates`, the picker's `saved-filters` prop) reads a
      coalesced array, so `TorFilterPicker`'s contract (an array) holds.
- [x] 2.2 LAW A (design 3.1): the annotation watch's getter carries the
      loaded flag and its callback returns at once while unloaded; the
      filterless guard stays as it is (a filterless link keeps its
      annotation until its RSQL lands, list or no list).
- [x] 2.3 LAW B (design 3.2): the emission is the annotated ids that
      still cover, in the annotation's own order; never the live set.
      `addSavedFilter`, the two save flows and the chips' toggle keep
      their own emissions (the additions).
- [x] 2.4 THE FAILURE (design 3.1): `loadSaved`'s catch keeps what the
      ref holds (no `[]`): an unanswered list is no verdict.
- [x] 2.5 The comment at the watch names both laws and cites this
      change; the header's "§3 named tokens" bullet gains the law's one
      line (the URL's annotation is the link's).

## 3. Z2, Z3, Z4: the pins

- [x] 3.1 The unit cells (pins 1 to 6) green on the fix, in
      `web/tests/torFilter.spec.ts` beside "named tokens (§3)"; the mock
      gains a list the cell holds (a promise it answers or fails when it
      chooses); `sf-9` is `sf-1`'s twin (`os==linux`, "Linux twin"),
      listed before it. The six existing annotation cells stay green (the
      x cell's `['']` is the subtraction's once the x's filter reaches the
      bar: design 4's preamble).
- [x] 3.2 The view cell (pin 7) green in `web/tests/runsFilterBar.spec.ts`:
      the mock answers the view's `/filters` call (the first, issued in
      setup) and holds the bar's (the second); the cell reads `replace`
      for a query lacking `saved` (never) and the final route; the
      header's sentence "drops an annotation whose filter no longer
      covers the query (then re-asserts one that does)" is corrected to
      the law (nothing is dropped before the list answers; the watch
      only subtracts).
- [x] 3.3 The journey (pins 8 to 11) green: `web/tests/journey/saved-deep-link-annotation.e2e.ts`,
      each cell at 1440 and at 390 in both themes; the forced order's
      guard (the `?filter=` read while the hold is on) fails the cell as
      inconclusive, never as a pass; at 390 the token is tapped out from
      behind `+N` when it rests there, the fact stated; the filters are
      removed through the API at the end.
- [x] 3.4 THE MUTANTS, by hand on Z1's file, the tree always restored
      (A9's form): M1 (Law A's early return dropped) reds pins 1, 2, 4,
      5 and 7 and the journeys 8 to 11 (the URL loses the id); M2
      (`namedCandidates`' annotated-first order dropped) reds pin 2's
      token and the journeys 8 to 11; M3 (Law B dropped) reds pins 3 and
      4 (the journeys keep their id under Law A: no occasion); M5 (the
      failure read as an empty list) reds pin 5; M6 (any
      dead id drops the whole annotation) reds pin 6. Each run's log
      under the lane's logs directory.

## 4. The gates, the pair, the handoff

- [x] 4.1 The lane's fast checks in their order (build and vue-tsc, the
      focused unit slice, the journey with one worker); `dev lint` ONCE,
      at the end. THE WEB GATES the master's committed-tree check reads
      at the landing (the lane-worker law): `bash scripts/token-lint.sh`
      and the LAW specs by file (`glyphLaw.spec.ts`,
      `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`); no CSS or
      token change is expected (say so in the handoff if the tree shows
      none).
- [x] 4.2 THE UI PAIR, after (the testorama-design skill, tier sonnet
      for the component's state, opus for the surface): the token at
      rest and the open card on B's name at 1440 in both themes and at
      390, beside 1.3's before; localStorage cleared; fresh timestamps.
- [x] 4.3 The handoff (the lane-worker law): per task what landed with
      evidence (test tails, the journey's cells, the mutants' reds);
      the files-touched list COMPLETE (the five zones); zone conflicts
      flagged; pre-existing failings attributed with proof (an A/B on
      the archived HEAD); what the spec was silent on and the decision
      taken, recorded for the review.
