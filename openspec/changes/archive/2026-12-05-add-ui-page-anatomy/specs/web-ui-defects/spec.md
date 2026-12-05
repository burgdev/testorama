# web-ui-defects Specification (delta)

## MODIFIED Requirements

### Requirement: The defects registry filters structurally

The defects registry SHALL carry ONE `TorFilter` inside its
`TorFilterBar` (openspec add-ui-page-anatomy, R-U3): words and
structured tokens in the same bar, as in the report and Cases. The
text-mode search bar SHALL be removed. The one bar SHALL keep BOTH the
owner asked for on 2026-11-16, verbatim: "We need both, search and
filter, e.g. only defects from one test run"
(`openspec/changes/archive/2026-11-16-fix-defects-surfaces/proposal.md`).
The words are the search: free words SHALL match titles exactly as the
old `?q=` search did (each bare word its own `title~=` term, joined
with `and`; each `title LIKE '%word%'` on the server under the same
predicate `?q=` applies per dialect: the host's `rawGrammar` maps each
bare word to its own term, as the report's hook does, never to a
phrase), and while every term of the filter is a `title~=` term (a
bare word's mapping or a typed `title~=`) the client text pass SHALL
stay over the suggestion and the mute rows, each term's value its own
word (today's
`rowSearchText`, `registryRows.ts:302`, as `DefectsView.vue:283` to
`:287` runs it): a suggestion by its message, its trace and its case, a
mute by its case and its reason, each word its own term joined with
`and`, so a word never removes a suggestion or a mute. The tokens are
the filter: structured tokens SHALL keep the closed defect grammar
(status, category, testcase, testrun and the new title field),
including a test-run dimension listing only one run's defects, and a
term on any field other than `title` SHALL remove the suggestion and
the mute rows (they are not defects and cannot match the grammar),
with no client text pass left to run. The host reads the committed
terms' fields and never the raw text, which the bar's `rawGrammar`
(`TorFilter.vue:1083`) has already turned into `title~=` chips. The bar's one placeholder SHALL name what the words
match (titles, messages and test cases) and SHALL NOT promise titles
alone. `?q=` SHALL keep its behaviour on the wire.

#### Scenario: Only defects from one test run

- **WHEN** the owner filters the registry to a specific testrun
- **THEN** only defects with occurrences in that run are listed

#### Scenario: Free words match titles

- **WHEN** the owner types `card form` into the registry's one filter
- **THEN** the filter reads `title~=card and title~=form` and the list
  narrows to the defects whose title contains both words, in any
  position ("card form", "form card", "card validation form"), never
  the phrase alone

#### Scenario: Bare words keep the suggestions and the mutes

- **WHEN** the registry's one filter holds `card` and nothing else, a
  suggestion's message contains "card" and a mute's reason contains
  "card"
- **THEN** the list shows the defects whose title contains "card"
  beside that suggestion and that mute, and when a term on another
  field (the status, open) is added to the bar the suggestion and the mute
  leave the list and only the open defects whose title contains "card"
  remain

#### Scenario: One bar

- **WHEN** the registry renders at any width
- **THEN** exactly one `TorFilter` sits in its `TorFilterBar` (L29),
  and no second text field renders above or below it

### Requirement: Registry polish (the Opus sweep's M10 + m1-m11 wave)

The registry and overview surfaces SHALL teach row kind, stay honest
under polish, and keep selection neutral:

- **Kind suffix chip (M10).** Every SUGGESTION row in the list
  anatomy SHALL render its kind ("fingerprint suggestion", "merge
  candidate", "scope suggestion", "verify suggestion") as an
  auxiliary suffix chip at the licensed 11px step, ALWAYS rendered
  (never a collision-only heuristic: a title-prefix twin can sit on
  the next page or arrive with the next reload, and suggestions are
  exactly the rows whose kind must be known before confirming).
  Defect and mute rows SHALL NOT carry the chip (their kind mark is
  the state glyph and its word). The list row's treeitem accessible
  name SHALL separate its parts (state word, title, kind, count) so
  it never reads as one run-together string.
- **The overview plot (m1).** The aggregate occurrences-per-run plot
  SHALL cap each rendered bar at ~24px (the strip's width composes
  min(100%, n x (cap + gap)px)), keep the theme-damped failed token
  for fills, and carry exactly ONE short caption sentence naming the
  counted set and the runs-that-fired evidence rule.
- **The latest rows (m2).** A latest-defect row's sparkline SHALL sit
  inside the row, right-aligned next to its meta line (one cluster
  with the occurrence/case/seen facts), never detached at the pane's
  far edge.
- **The facts line (m3).** The overview's counts SHALL render as ONE
  inline facts line (each fact still its own click target selecting
  the chip it counts), never a grid of identical stat cards.
- **The Muted badge (m4).** The Muted chip's badge SHALL be neutral
  (control surface tokens); muted is a suppression, never a status
  hue, and a whole-set 0 dims with its disabled chip.
- **The chip row (m5).** Under the squeezed filter cluster the Total
  chip SHALL drop its word (badge only) so the chip row never wraps
  a lone "Muted 0" onto a second line; the button's accessible name
  SHALL keep the word.
- **The Sort trigger (m6).** The sort trigger SHALL always show its
  "Sort: <key>" text (with the direction icon) at every pane width;
  it SHALL NOT collapse to an icon-only trigger (wide viewports have
  narrow split panes exactly where the label is needed).
- **The ? sheet grid (m7).** The keyboard sheet's sections SHALL
  share ONE fixed-first-track grid template so every section's
  description column aligns.
- **Closes-when select (m9).** The Closes-when override select SHALL
  bind the empty string to its own "Use project default" option (a
  defect on the project default never shows a placeholder) and SHALL
  carry a real "Pick a rule" placeholder, never the component
  library's default.
- **The sheet below 1024 (m10, amended by openspec add-ui-page-anatomy,
  R-U1).** Below 1024 (the compact and narrow tiers) a FRESH selection
  from the registry SHALL open the detail as the `TorSheet` over the
  list, as the compact tier already does; the one-column stack SHALL
  NOT render, and no scroll-into-view of a stacked detail pane SHALL
  fire. Row-to-row switches inside the open sheet SHALL NOT re-open
  it. At 1024 and up the split stands and no scroll fires.
- **Selection neutrality (m11).** A selected row's label SHALL stay
  the neutral primary text under hover and focus in both anatomies
  (the link hue is a spring green on dark, and a green label on a
  selected failed row reads "passed"); the band + inset ring + 600
  weight remain the selection's only marks.

#### Scenario: the suggestion twin is distinguishable at a glance

- **WHEN** a suggestion and a defect share a title prefix in flat
  mode
- **THEN** the suggestion row shows its kind chip ("fingerprint
  suggestion") beside the title while the defect row shows its state
  glyph alone, and both rows' treeitem names read separated
  ("Suggested, <title>, fingerprint suggestion, 9x" vs "New, <title>,
  2x")

#### Scenario: selecting a row below 1024

- **WHEN** the viewport is below 1024 (390 or 820) and a registry row
  is selected (no prior selection)
- **THEN** the detail opens as the `TorSheet` over the list; a later
  row-to-row switch keeps the sheet open without re-animating it;
  closing it returns to the list at its scroll position; at 1024 and
  up the split renders and no scroll fires
