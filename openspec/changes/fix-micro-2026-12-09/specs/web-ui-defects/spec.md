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
`rowSearchText`, `registryRows.ts`, as `DefectsView.vue`
runs it): a suggestion by its message, its trace and its case, a
mute by its case and its reason, each word its own term joined with
`and`, so a word never removes a suggestion or a mute. The tokens are
the filter: structured tokens SHALL keep the closed defect grammar
(status, category, testcase, testrun and the new title field),
including a test-run dimension listing only one run's defects, and a
term on any field other than `title` SHALL remove the suggestion and
the mute rows (they are not defects and cannot match the grammar),
with no client text pass left to run. The host reads the committed
terms' fields and never the raw text, which the bar's `rawGrammar`
(`TorFilter.vue`) has already turned into `title~=` chips. The bar's one placeholder SHALL name what the words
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
