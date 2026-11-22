# web-ui-shell Specification (delta: add-design-system)

## ADDED Requirements

### Requirement: Component tiers

The web UI SHALL organize components in tiers (tokens, `.tor-*` CSS
laws, `components/ui/` primitives, domain composites, views). A
primitive under `components/ui/` SHALL NOT import from `@/api`,
`@/stores`, `@/views`, `@/router` or a domain component directory. From
`vue-router` it MAY import only `RouterLink` and the `RouteLocationRaw`
type, and it uses `TorIcon` for glyphs. The layer stack SHALL be bound
to the router from outside `ui/` (`installLayers(router)`, called in
`main.ts`).

#### Scenario: A primitive imports a store

- **WHEN** a file under `web/src/components/ui/` imports from `@/stores`
- **THEN** `designSystemLaw.spec.ts` fails, naming the file and the law

#### Scenario: A primitive imports the router instance

- **WHEN** a file under `web/src/components/ui/` imports `@/router` or `useRouter` from `vue-router`
- **THEN** the law gate fails (L5)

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
and return focus to the id. The hover preview SHALL start only for a
pointer event whose `pointerType` is `mouse`. Opening a popover SHALL
close its open siblings (same parent layer), while a popover opened
from inside an open layer nests above it. The interactive hit area
SHALL be at least 24px on fine pointers and at least 44px on coarse
pointers, without changing the visual size.

#### Scenario: Touch opens the card

- **WHEN** a user taps a defect id chip on a touch device
- **THEN** the defect card opens with its title, state, a copy button
  and an "Open in Defects" link, and tapping outside closes it

#### Scenario: Keyboard

- **WHEN** a keyboard user focuses a card id and presses Enter, then Esc
- **THEN** the card opens with focus inside, then closes with focus back on the id

#### Scenario: Sweeping a list of card ids

- **WHEN** a card is pinned on one run id and the user opens the card of the next run id in the same list
- **THEN** the first card closes and the second opens

#### Scenario: Touch on a hybrid laptop

- **WHEN** a user on a touchscreen laptop taps a card id
- **THEN** no hover preview starts and the tap pins the card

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

#### Scenario: Copy inside a dialog over plain http

- **WHEN** the mint-token dialog is open over http and the user copies the new token
- **THEN** the fallback's temporary textarea mounts inside the dialog's layer (not in the inert background), the copy succeeds, focus returns to the copy button, and "Copied" is announced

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
violators, kept per owning slice in `web/tests/designLaw/known/<slice>.json`
— one file per slice, the phase-E zones and the foundation slices
alike (`known/S3.json`, `known/S-N.json`, `known/S-L.json`), each
listed in its own slice's zone block in `zones.md`; there is no
shared foundation file.
The test SHALL fail when an unlisted file violates a law, and also when
a listed file no longer violates (the list only shrinks). A legitimate
match SHALL carry an inline `design-law-ok L<n>: <reason>` waiver, and
each zone's `known/<slice>.json` SHALL carry that zone's exact
per-law waiver counts (a `"waivers"` key), which the gate sums per law
and checks exactly; the gate SHALL fail on any difference, and the
spec file itself SHALL hold no waiver totals. Every law SHALL have a
fixture test that proves it flags a violation and passes a look-alike.
At closeout every list SHALL be empty.

#### Scenario: A migrated file stays listed

- **WHEN** a zone lane removes the last raw clipboard call from a file still on the L3 allowlist
- **THEN** the gate fails until the entry is removed

#### Scenario: A look-alike is not a front cut

- **WHEN** a file contains `valid.slice(0, 3)` or `grid.slice(0, 2)`
- **THEN** L2 does not flag it, while `resultId.slice(0, 8)`, `row.caseId?.slice(0, 10)`, `caseId.value.slice(0, 10)`, `(suggestion.defectId || '').slice(0, 10)` and `s.defectId!.slice(0, 10)` are flagged

#### Scenario: An unannounced waiver

- **WHEN** a lane adds a `design-law-ok L2:` comment without changing the L2 waiver count
- **THEN** the gate fails, naming the law and the expected count

### Requirement: Visual language

App chrome SHALL follow DESIGN.md §5: panes are flat (border, no
shadow) and shadows mark floating layers only; spring marks live state
only; font weights are 400/500/600 with 600 for headings and titles;
tracking comes from tokens; one focus ring (the global outline,
1px wide at a 2px offset, rows and tabs inset 1px — candidate D,
DESIGN.md §5.1.7); dense rows without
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
master-detail surface SHALL be the overview state, at its own URL. One
layer stack SHALL own Esc, Back, focus return and background
containment (`inert`). Esc and Back close the top layer only. The stack's capture-phase Esc listener SHALL call `preventDefault()` when it consumes an Esc, so bubbling handlers that respect `defaultPrevented` (the board's `exitBare`) do not act on the same key.

The Back guard SHALL detect a history traversal by the
`history.state.position` delta inside `beforeEach`, and SHALL return
its verdict synchronously (no `await` before a `false`). A Back
traversal with a non-URL-backed layer on top SHALL close that one
layer and cancel the navigation. A Forward traversal SHALL NOT be
intercepted while the stack is clean: non-URL layers close and the
navigation proceeds; a dirty top layer SHALL block a Forward traversal
with the same inline "Discard changes?" ask as a push, and a cancelled
traversal SHALL NOT be auto-replayed (on "Discard" the layer closes
and the app replays it: the replay waits for `isSettling() === false`,
then calls `router.go(delta)` with the cancelled traversal's original
delta, never a `push`). A guard registered before the layer guard
SHALL NOT await beyond a microtask, and a surface with a dirty state
SHALL register it on its layer's dirty contract instead of keeping
an `onBeforeRouteLeave` guard. The `afterEach` hook SHALL update the stable
position and close transient layers **only for confirmed navigations**
(`failure === undefined`); a cancelled navigation runs it with the
failure set and changes nothing. A second Back that
arrives before the first revert has settled SHALL close one more layer
(vue-router's relative reverts are safe because traversals process in
arrival order, not because the reverts are absolute). When the app
boots on a URL that carries a URL-backed layer or a
selection, it SHALL first replace the entry with the base URL and then
push the deep link, so that Back reaches the overview state; an alias
URL (`?nav=0`) is never rewritten — the base entry is bookkeeping
beneath it, and the address bar keeps the alias. Back SHALL
NOT leave the page while a layer is open, unless the page is the tab's
first in-app entry and the top layer is not URL-backed (a stated
limit). In that case a dirty layer SHALL arm the browser's
`beforeunload` prompt.

#### Scenario: Back on a phone with a traceback fullscreen

- **WHEN** a user on a phone opens a result, opens its traceback fullscreen, then presses hardware Back twice
- **THEN** the first Back closes the fullscreen and the second returns to the report overview, without leaving the report

#### Scenario: Nested Esc

- **WHEN** an entity card is open inside a compact detail sheet inside zen
- **THEN** three Esc presses close the card, then the sheet (to the overview), then exit zen, in that order

#### Scenario: Shared fullscreen link

- **WHEN** a user copies the URL while a traceback is fullscreen and a colleague opens it in a new tab
- **THEN** the report opens with that result selected and its traceback fullscreen, the first Back closes the fullscreen to the report, and only a later Back leaves the app

#### Scenario: Double Back

- **WHEN** three non-URL layers are open and the user presses Back twice within 30ms
- **THEN** exactly the top two layers close, the URL and the history length are unchanged, and the surface is not remounted

#### Scenario: Forward with a card open

- **WHEN** a card is open and the user presses Forward to a page they came back from
- **THEN** the card closes and the forward navigation happens

#### Scenario: Forward with unsaved input

- **WHEN** a dialog with unsaved input is the top layer and the user presses Forward
- **THEN** the inline "Discard changes?" ask appears, nothing closes and nothing navigates until they answer; on "Discard" the dialog closes and the app replays the traversal, on "Keep editing" nothing moves

#### Scenario: Dialog on the first entry

- **WHEN** a user lands on the defects page from a bookmark, opens the issue composer, types, and presses Back
- **THEN** the browser's leave prompt appears, because the in-app guard cannot intercept the first entry

### Requirement: Modal containment

Modal layers SHALL be contained by `inert` alone. Naive's focus trap
and auto-focus SHALL be off in every wrapper. While a modal layer is
open, every child of `body` except the top modal layer's container,
the non-modal layer containers above it, the toast outlet and the live
region SHALL be inert, including the containers of lower modal
layers. A popover opened from inside a modal layer SHALL render inside
that layer's container. Toasts and the live region SHALL stay outside
the inert set.

#### Scenario: A picker inside a dialog

- **WHEN** a user opens a select popover inside a TorDialog
- **THEN** the popover renders inside the dialog's layer container, its options are focusable and clickable, and Esc closes only the popover

#### Scenario: Nested dialogs

- **WHEN** a dialog opens a second dialog
- **THEN** the first dialog is inert while the second is open, and it becomes interactive again with focus back on its opener when the second closes

#### Scenario: A toast while a dialog is open

- **WHEN** an action inside an open dialog fires a "Saved" toast
- **THEN** the toast is visible and announced, and Tab stays inside the dialog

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
Back. Entering and exiting SHALL NOT remount the surface. Zen SHALL be
a class on the full shell and SHALL NEVER be an input to App.vue's
embed branch. `?nav=0` SHALL remain the embed contract on the report.
On a dashboard board, and as `?nav=0&full=1` on a defect, it SHALL be
read in place as an alias of zen (no redirect). `?embed=1` SHALL remain
the bare mode on every route. Every query writer SHALL keep the session
flags (`zen`, `tv`, `fs`, `embed`, `nav`, `navcol`, `show`).

#### Scenario: Zen keeps state

- **WHEN** a user with a filtered defects list, a selected defect and a scrolled list enters and then exits zen
- **THEN** the filter, the selection, the tab and the scroll position are unchanged

#### Scenario: No remount

- **WHEN** the journey toggles zen through the exit pill, `f`, Esc and Back, and re-enters with a pushed `?zen=1` — on the styleguide harness in S-N, on the real board (`?nav=0`) and real defect (`?nav=0&full=1`) surfaces S-N's own commit moves out of the embed branch, and again on each zen surface (defects, report, compare, board) in its zone lane's journey
- **THEN** the surface root and `<main>` still carry the identity marks set before the toggles (a remount would build fresh nodes), and where a `data-tor-mount` counter exists — the harness, the zone lanes' real roots — it is unchanged

#### Scenario: An old fullscreen board link

- **WHEN** a wall screen opens a board URL with `?nav=0&tv=1`
- **THEN** the board renders in zen at the TV scale, inside the full shell, with the exit pill available

#### Scenario: Flags survive selection and filters

- **WHEN** a user in zen opens a fullscreen, closes it, and then steps every query writer the surface offers — the harness's section and toggles on the styleguide, the selection with `j`, a filter and a tab on the real surfaces
- **THEN** `zen=1` is still in the URL after each step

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
