# The entity card

The peek rung of the presentation ladder: one id, one card. Hovering
an id previews its entity (300ms in, 150ms out — a mouse pointer
only, decided per event), a click pins the card with focus inside,
ArrowDown pins + focuses from ANY open state (the popover's `pin`
slot action — a preview is already open, so the v-model alone is a
no-op there), Esc closes and returns focus. A preview never takes
focus — and never GIVES it back: closing a preview leaves focus
exactly where it was (a mouse sweep across a page of badges must not
land focus on the last one). The card replaces `DefectTooltip`
(§3.7's rewrite) and generalizes it to every citable kind.

## When to use it

`<TorEntityId kind="defect" :id :state action="card" variant="chip"
glyph :project />` — the citation surface where a reader wants "what
is this?" without leaving the list. The decided adoption set (§3.7):
the defect ids in a result's history and defects tab, the run id in
defect run rows and the compare base picker, the suggestion lineage
ids. Everything inside an already-navigating row stays `none`; link
ids get `copy`.

## The contract (§3.5)

- **The frame** (`components/entity/EntityCard.vue`) owns the
  anatomy: header (kind glyph + the short id chip + Copy id), body
  slot, the `Open in <place>` footer — and the three states: the
  loading skeleton, the failed state "`<Noun>` unavailable (pruned or
  hidden)" + the short id + Copy id (no Open link; the target would
  404) + the wire pair's STATE when the caller knows it (DefectCard
  threads TorEntityId's `state` — the old tooltip's "DFC-… · <state>"
  pairing, restored by the fix round), and the width
  (`--tor-card-w`, viewport-clamped).
- **A card** (`cards/DefectCard.vue` …) receives `{ id, project,
  data }`, calls `useEntityFetch` itself, hands `{ loading, error }`
  to the frame and its facts through the slot, and computes the open
  route. It never positions itself, never handles Esc or focus —
  TorPopover under TorEntityId owns all of that.
- **The registry** (`components/entity/registry.ts`, `EntityCardKind`
  = defect, run, case, suggestion, link) maps each kind to a LAZY
  card (`defineAsyncComponent`) — a page that never opens a card
  never loads card code. `result` and `caseRevision` have no card:
  `action="card"` on them falls back to copy. The registry is
  PROVIDED at app root (`main.ts`), never imported by `ui/` (the
  tier law): TorEntityId receives it through the `ENTITY_CARDS`
  injection; without a provider (unit mounts) the card degrades to
  copy. The styleguide provides S2's fixture registry (the latency
  and failure toggles) instead.
- Adding a kind = one card file + one registry line (+ a fetcher
  entry in `useEntityFetch.ts`).

## The fetch (useEntityFetch)

`(kind, id, project) → { data, loading, error }`, seq-guarded (a
slow stale answer never lands over a fresh one) with a 50-entry /
60s LRU so a hover sweep down a list never refetches. Failures do
not cache: the next open retries. A `data` prop on the card
short-circuits the fetch (the contract's `data` — the fixture and
test path).

**The link ruling (S3):** the wire has NO single-link endpoint —
links are listed per owner (defect/case extlinks). The registry
carries the LinkCard (url host, tracker state, added by · when) but
its fetcher rejects, so a link card would render the failed state;
no zone opens one (§3.7 gives link ids `copy`). When the wire grows
a single-link GET, the registry line and fetcher entry land
together.

**The hidden-entity ruling (the fix round):** every card fetch that
CAN address a hidden entity passes `show=hidden` — the case list
(CaseDetailView's own pattern) and, since the fix round, the run
detail (the detail endpoint's own maintainer gate:
`routes_query.go` role-checks the flag, so a reader sees exactly
what they always saw, while a maintainer peeking at a hidden run
gets the card instead of the failed state). A HIDDEN run's open
route carries `?show=hidden` — TestRunReportView's own law (it
loads hidden runs only under that flag; without it the opened tree
404s). The query rides the route only for hidden runs.

**The tab-carry ruling (the fix round):** DefectTooltip's open link
forwarded the current route's `?tab` into the defect view. Dropped,
deliberately: a REPORT tab name (history, defects, …) is not a
DEFECT tab name (overview, runs, occurrences, links) — the forwarded
value never selected a real tab, it only smuggled a foreign word
into the defect view's URL. Cards link entities, not view state.

**The label ruling (the fix round):** the panel is
`aria-label="<Noun> details"`, not §3.4's `aria-labelledby` to the
card title. The label rides TorPopover's `label` prop (one wiring
for every popover consumer); the title lives INSIDE the lazy card,
and threading its element id across the async boundary buys nothing
over naming the panel after the noun. The deviation is recorded
here, not silent.

**The trigger-glyph ruling (the fix round):** the card trigger
shows the KIND glyph toned by the pair's state (§3.3 — the bug icon
colored by `stateTone`), not DefectTooltip's state-shaped glyph
(§2a.5's circle grammar). One glyph per kind is the entity-id law
(the glyph says WHAT the id is; the tone says how it stands), and
the state's SHAPE still rides the card's pill. Recorded over §2a.5,
not silent drift.

**The styleguide ruling (the fix round, §4.1):** the fixture
registry's binder renders the REAL cards fed by wire-shaped
fixtures (`fixtures.ts`'s `FIXTURE_CARD_ENTITIES`, through the card
contract's `data` short-circuit — no fetch) and the REAL frame's
loading/failed states under the latency/failure toggles, so the
frame, the five cards and the `--tor-card-w` rule keep their visual
baseline in `/_styleguide`. S2's stub `FixtureCard` still serves the
Motion and TorPopover section demos. The run/link fixture stamps
sit in relTime's deep year bucket ("2y ago"), so the coarse bucket
never flaps between shots.

## Do / don't

- **Do**: pass `:project` — without it (or without a provider) the
  card degrades to copy, never a broken popover.
- **Do**: give the trigger the wire `state` — it tones the glyph
  before the fetch lands.
- **Don't**: nest interactive ids inside a card body — the
  suggestion card's candidate defect is `action="none"` (§3.4: one
  open per level).
- **Don't**: fetch inside a card body yourself — `useEntityFetch`
  is the one path (the LRU is shared module state).
- **Don't**: hand-roll a second card surface; a new kind extends the
  registry, nothing else.

The defect aliases ride this slice: kind=defect keeps
`defect-badge-<id>` on the trigger and `defect-tooltip` /
`defect-tooltip-open` on the card (DefectTooltip's testids, so the
journeys keep passing); slice 7 deletes them — the scheme becomes
`entity-card` / `entity-card-open` and `entity-id-<kind>-<id>`
everywhere.
