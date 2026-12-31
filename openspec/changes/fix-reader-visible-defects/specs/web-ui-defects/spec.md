## MODIFIED Requirements

### Requirement: The registry's letters are live the moment the filter bar loses the focus

The Defects keymap (`installDefectsKeys`) SHALL yield to the filter bar
only while the filter bar HAS THE KEYS: the focus sits in the bar or in one
of its panels, or one of its panels or its expand dialog is open. A panel
SHALL count as open until its close begins: from then on, through its exit
fade, it holds the keys only while the focus is still inside it. The bar's editing state
(`TorFilter` `editing`: the overlay grown, the +N hidden) SHALL linger
its 160 ms after the focus leaves it (`scheduleCollapse`: the pointer gap
of a browser that does not focus a button on click, and the +N's last
fit) and SHALL NOT hold the keys: in that grace every binding the overlay
guard (`RegistryLane` `overlayOpen`) gates is live, each under its own
other gate (`j`, `k`, `x`, `X`, `c`, `/`, `z`, `F`, Enter and, with a
subject open, the detail letters). A reader's quick j/k/x after leaving
the bar (Escape in its input, a tap elsewhere, with a panel of the bar open
or with none) must not be dropped. Test runs' live rows SHALL keep pausing on the
lingering `editing`.

#### Scenario: Escape in the filter, then j at once
- **WHEN** a reader presses Escape in the Defects filter bar's input and,
  within 160 ms, `j`
- **THEN** the walk moves to the row after the cursor's row, as if the bar
  had rested, while the bar's own editing state still runs its 160 ms

#### Scenario: a panel or the dialog of the bar keeps the keys
- **WHEN** the focus sits in one of the bar's panels (the picker, the
  condition step, the save form, the named card), whose DOM lies outside
  the bar's root, or the expand dialog is open
- **THEN** the letters yield: the panel or the dialog has the keys

#### Scenario: the grace is no overlay
- **WHEN** the focus has left the bar and no panel or dialog of its own is
  open, inside the 160 ms the bar's editing state still lingers
- **THEN** the lane's overlay guard (`RegistryLane` `overlayOpen`) reads
  false, and Test runs' live rows stay paused until the grace ends

#### Scenario: a tap outside an open panel, then j at once
- **WHEN** the picker of the Defects filter bar is open, the reader taps
  outside the bar and the panel, and presses `j` before the panel's exit
  fade has ended, at 1440 and at 390
- **THEN** the walk moves to the row after the cursor's row; the panel
  counted open to the end of its fade reds the cell

#### Scenario: Escape in a panel, then a letter at once
- **WHEN** the reader presses Escape in the picker's search field, and a
  letter while the panel fades with the focus still in it
- **THEN** no binding of the lane runs: the letter is the field's

#### Scenario: an open panel with the focus on its dead ground
- **WHEN** a panel of the bar is open and the focus sits on no field
- **THEN** the letters yield, as long as its close has not begun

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

A Defects address that carries `?q=` SHALL be read as one term of the bar,
`title~=` with the whole value as its one phrase, joined with `and` to the
address's `?filter=` as a whole. The term SHALL stand in the bar as any term
does and come off as any does; the page SHALL ask the server with the filter
alone. A blank `?q=` SHALL add no term. Reading the address SHALL NOT rewrite
it; the first change of the filter SHALL write `?filter=` and drop `?q=`.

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

#### Scenario: A link with ?q=

- **WHEN** Defects opens with `?q=card form` on a list where one defect's
  title and one suggestion's message hold that phrase
- **THEN** the bar holds one term, title contains "card form", and the list
  shows that defect and that suggestion; the bar left empty reds the cell

#### Scenario: The word comes off

- **WHEN** the reader takes that term off, and then reloads
- **THEN** the whole list stands both times and the address holds neither
  `q` nor `filter`; `q` left in the address reds the cell

#### Scenario: ?q= beside a filter with an or

- **WHEN** the address holds `?q=card` and a filter of two alternatives
- **THEN** a defect is listed only when its title holds "card" and one of the
  two alternatives matches it; the filter joined without its brackets reds
  the test

## ADDED Requirements

### Requirement: The Overview never reads a narrowed list as the whole

While the bar of the Defects page holds a term, or the rows of the Overview were read under one, the Overview SHALL claim no
more of its list of latest defects than that they match: with none it SHALL
read "No open defect matches." ("No closed defect matches." for the closed
ones); it SHALL show no "most recent of" note, with a match or without; and
its "Oldest open" fact SHALL leave, as it does under a refused filter. The
open, closed, suggested and mutes counts SHALL keep reading the project's
whole set. With no term, and rows read without one, the Overview SHALL read as before.

#### Scenario: A filter that matches nothing

- **WHEN** Defects opens on a project with 4 open defects with a filter no
  title matches, at 1440, and at 390 in the Overview's sheet
- **THEN** the Overview reads "Open 4" and "No open defect matches.", and
  neither "No open defects", "most recent of" nor "Oldest open" renders; the
  narrowing ignored reds the cell

#### Scenario: A filter that matches one

- **WHEN** the filter matches one of the 4
- **THEN** the list shows that defect with no "most recent of" note; the note
  hidden at none alone reds the test

#### Scenario: The term just taken off

- **WHEN** the reader takes off the term of a filter that matched nothing, and the new read has not answered
- **THEN** the Overview still reads "No open defect matches.", with no "most recent of" note and no "Oldest open"; the narrowing
  read from the bar alone reds the test
