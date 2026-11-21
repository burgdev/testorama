# web-ui-shell Specification (delta: add-design-system)

## ADDED Requirements

### Requirement: Component tiers

The web UI SHALL organize components in tiers (tokens, `.tor-*` CSS
laws, `components/ui/` primitives, domain composites, views). A
primitive under `components/ui/` SHALL NOT import from `@/api`,
`@/stores`, `@/views` or a domain component directory.

#### Scenario: A primitive imports a store

- **WHEN** a file under `web/src/components/ui/` imports from `@/stores`
- **THEN** `designSystemLaw.spec.ts` fails, naming the file and the law

### Requirement: One entity id rendering

Every entity id shown to readers SHALL render through `TorEntityId`
(DOM) or `shortId()` from `lib/entityId.ts` (text), as the display
prefix plus the last 7 characters of the id body, uppercase and
monospace. The prefix is muted and the tail is primary ink. The full
id is carried in `title`. The id is never truncated, and no other
file SHALL format an id.

#### Scenario: A run id in a defect run row

- **WHEN** a run row renders `run_01M6VZA2NM02VB4BP69STV7QT7`
- **THEN** it shows `RUN-STV7QT7` with the full id in `title`

#### Scenario: A front cut is introduced

- **WHEN** a component renders `resultId.slice(0, 8)`
- **THEN** the law gate fails (L2)

#### Scenario: A foreign id

- **WHEN** `TorEntityId kind="defect"` receives an id without the `dfc_` prefix
- **THEN** it renders the raw string as plain text, with no chip, card or copy styling

### Requirement: Entity id actions

`TorEntityId` SHALL support exactly one activation per element: none,
link, copy, or card. In card mode, hover on a fine pointer SHALL show a
non-modal preview after 300ms. Click, tap, Enter, Space or ArrowDown
SHALL open the card as a dialog with focus inside. Esc SHALL close it
and return focus to the id. Only one card is open at a time, and the
interactive hit area SHALL be at least 24px.

#### Scenario: Touch opens the card

- **WHEN** a user taps a defect id chip on a touch device
- **THEN** the defect card opens with its title, state, a copy button
  and an "Open in Defects" link, and tapping outside closes it

#### Scenario: Keyboard

- **WHEN** a keyboard user focuses a card id and presses Enter, then Esc
- **THEN** the card opens with focus inside, then closes with focus back on the id

### Requirement: Per-entity cards behind one frame

Entity cards SHALL be per-kind components (defect, run, case,
suggestion, link). They are rendered inside one shared frame that owns
the header, copy, loading, failure and "Open" footer, and they are
loaded lazily from an injected registry. A failed fetch SHALL show
"`<Noun>` unavailable (pruned or hidden)" with the short id and no
Open link.

#### Scenario: Hover sweep

- **WHEN** a user hovers ten run ids in a list and returns to the first
- **THEN** the first card renders from cache without a second fetch

### Requirement: One copy behavior

Copy-to-clipboard SHALL go through `lib/clipboard.ts`, which falls
back when `navigator.clipboard` is unavailable (insecure context).
Success and failure SHALL be announced in a polite live region,
without a layout shift and without a toast.

#### Scenario: Plain-http deployment

- **WHEN** Testorama is served over http on a LAN and the user copies a token
- **THEN** the text is copied through the fallback and "Copied" is announced

### Requirement: The style guide

`web/STYLEGUIDE.md` SHALL document every `ui/` primitive. A `/styleguide`
route SHALL render every primitive in every state from fixtures (no
API), with theme, report-parity-scale and 390px toggles. The law gate
SHALL fail when a primitive lacks either entry.

#### Scenario: New primitive without docs

- **WHEN** `ui/TorFoo.vue` is added without a STYLEGUIDE.md section
- **THEN** the law gate fails (L9)

### Requirement: Design-system law gate with ratchet

`web/tests/designSystemLaw.spec.ts` SHALL enforce the laws in
DESIGN.md §4.3 (L1 to L20). Each law has an allowlist of known
violators. The test SHALL fail when an unlisted file violates a law,
and also when a listed file no longer violates (the list only
shrinks). At closeout every list SHALL be empty.

#### Scenario: A migrated file stays listed

- **WHEN** a zone lane removes the last raw clipboard call from a file still on the L3 allowlist
- **THEN** the gate fails until the entry is removed

### Requirement: Visual language

App chrome SHALL follow DESIGN.md §5: panes are flat (border, no
shadow) and shadows mark floating layers only; spring marks live state
only; font weights are 400/500/600 with 600 for headings and titles;
tracking comes from tokens; one halo focus ring; dense rows without
zebra stripes. Status hues, the `.tor-type-v1` scale and the embedded
viewer SHALL NOT change.

#### Scenario: A pane in dark mode

- **WHEN** a pane renders in dark mode
- **THEN** it has a 1px border and the top edge highlight and no drop shadow, while an open popover above it has the overlay shadow

### Requirement: Motion system

All transitions and animations SHALL use the motion tokens of DESIGN.md
§6.1 and animate only transform and opacity (plus color properties for
feedback). Route changes, initial list renders, polling refreshes, KPI
values, theme switches, focus rings and splitter drags SHALL NOT
animate. Under `prefers-reduced-motion: reduce`, movement and scale go
to zero, fades shorten to 80ms, and ambient animations stop, with a
static equivalent.

#### Scenario: Reduced motion opens a card

- **WHEN** reduced motion is on and a user opens an entity card
- **THEN** the card appears with an 80ms opacity fade and no scale or translate

#### Scenario: A background refresh

- **WHEN** a polling refresh adds rows to the testruns table
- **THEN** the rows appear without motion and only the changed count flashes once

#### Scenario: Frame budget

- **WHEN** the journey perf probe opens a card, sorts the runs table and expands a defect row at 4x CPU throttle
- **THEN** no frame in the animation windows exceeds 16.7ms due to style, layout or paint

### Requirement: Open, back and close

Opening SHALL be one of three verbs: navigate (route change, push),
select (URL selection; push when leaving the overview, replace when
stepping), or layer (the layer stack). Nothing selected in a
master-detail surface SHALL be the overview, at its own URL. One
layer stack SHALL own Esc, Back, focus return and background
containment (`inert`). Esc and Back close the top layer only, and Back
never leaves the page while a layer is open.

#### Scenario: Back on a phone with a traceback fullscreen

- **WHEN** a user on a phone opens a result, opens its traceback fullscreen, then presses hardware Back twice
- **THEN** the first Back closes the fullscreen and the second returns to the report overview, without leaving the report

#### Scenario: Nested Esc

- **WHEN** an entity card is open inside a compact detail sheet inside zen
- **THEN** three Esc presses close the card, then the sheet (to the overview), then exit zen, in that order

#### Scenario: Shared fullscreen link

- **WHEN** a user copies the URL while a traceback is fullscreen and a colleague opens it
- **THEN** the report opens with that result selected and its traceback fullscreen

### Requirement: The presentation ladder

Surfaces SHALL use the lowest fitting rung: peek (popover), inline
expand, pane/sheet, dialog (acting only), fullscreen (one artifact),
zen (a whole surface without app chrome). Each rung follows the contract table in
DESIGN.md §7.5. Dialogs SHALL NOT be URL state, and SHALL NOT show
read-only content (short page help excepted). Local, visible
consequences SHALL be confirmed inline, and `window.confirm`, `alert`
and `prompt` are banned.

#### Scenario: Unsaved dialog

- **WHEN** a user presses Back in a dialog with unsaved input
- **THEN** an inline "Discard changes?" ask appears inside the dialog and nothing closes until they answer

### Requirement: Zen mode

Zen SHALL be `?zen=1` on the same route. It hides the app chrome
(side nav, top bar, bottom bar, toasts queued), keeps the surface's
filters and tabs reachable, and is entered by the toolbar button or
`f`. It is exited by the exit pill, Esc (with no layer open), `f` or
Back. Entering and exiting SHALL NOT remount the surface. `?nav=0`
SHALL remain the embed contract only.

#### Scenario: Zen keeps state

- **WHEN** a user with a filtered defects list, a selected defect and a scrolled list enters and then exits zen
- **THEN** the filter, the selection, the tab and the scroll position are unchanged

### Requirement: Live updates never move content under the user

Live events SHALL be handled as in DESIGN.md §8.5. Visible items
update in place without a toast. New list items go behind a "N new ·
Show" pill unless the user is at the top of a time-sorted list and
not hovering it. The open entity never overwrites unsaved edits.
Off-screen events toast at most once per 5 seconds, coalesced.

#### Scenario: A run arrives while scrolling

- **WHEN** a new testrun arrives while the user is scrolled down the runs list
- **THEN** no row moves, and a "1 new testrun · Show" pill appears at the list top

### Requirement: Visual and accessibility gates

The `web/tests/visual/` suite SHALL compare `/styleguide` sections and
the six key views against baselines (both themes, desktop and 390px).
Baselines refresh only through a deliberate `just visual update` that
is reviewed. axe-core SHALL report zero serious or critical
violations on the same set.

#### Scenario: An unreviewed visual change

- **WHEN** a lane changes a token and the defects view renders differently
- **THEN** `just visual` fails with a diff image until the lane refreshes the baseline and the review approves it
