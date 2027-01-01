# The Testorama web style guide

The normative text for Testorama's web UI components: the tier model,
the decision rules, one chapter per primitive, the patterns, and the
laws (copy, motion, a11y floors, navigation). It lives next to the
code it governs; the token **values** are never retyped here — root
`DESIGN.md` is the token and visual truth, this file is the
**which-component-to-reach-for** truth. The living route
`/_styleguide` renders every primitive in every state from pure
fixtures (unlinked, noindex — owner call 11.2).

Laws are enforced by the ratchet gate `web/tests/designSystemLaw.spec.ts`
(L1–L23, §4.3): a file not on a known list fails, a listed file that no
longer violates fails, and inline waivers
(`design-law-ok L<n>: reason`) are counted exactly per owning slice in
`web/tests/designLaw/known/<slice>.json`. Since S7 the migration is DONE:
every known list is empty and pinned empty by the gate's closeout block —
a new violation fails with no list to land on, and no waiver stands (S6b's
L4 retired with the filter card's routing through the popover engine,
whose one outside listener closes the card now). The
audit's second cluster (fix-audit-cluster-2) added L21–L23 (the
muted-on-fill law, the text-opacity ban, the var() hex-fallback ban);
the debt they landed with is CLOSED too (fix-web-followups): every
L21/L22 list is empty, with no allowance and no new waiver. See the
gate's closeout block and the [audit chapter](styleguide/audit.md) for
the laws, the grammar lines (G1, L21's same-element state rule; G2,
L22's letterless glyph; G3, the template arm's reading of the classes a
`:class` binding states; G4, a fill rule's conditional comma part excluded
alone; G5, the step-up on an ancestor's fill; G6, the reader's true lines;
G7, L21's cross-file arm; G8, L39's style blocks; L21's per-part muted
rule key; and L21's narrowed own-background surface check (7a) — each with
its fixture pair), the waiver licence and the standing
suite's tiers. A CHILD COMPONENT's own muted word under a host's fill is
read mechanically by G7 (fix-contrast-gate-mechanics): the step-up stands
in the FILL's own file and reaches the child's root, which carries the
word's ink (design-system, "An entity id's prefix steps on every fill that
reaches it"), never a list and never a waiver. The anatomy's laws (add-ui-page-anatomy, L26 to L36) run BESIDE that loop,
never in it: scoped to the migrated views (`designLaw/migratedViews.ts`,
a list that only grows), over each migrated view's reach (its own file
and its zone's components, minus the kept files), with zero violations,
no known entries and no waivers: one header per migrated routed view
(L26), no hand page-title rule outside `ui/` (L27), every `TorFilter`
inside a `TorFilterBar` (L28) and at most one per bar (L29), list rows
are `TorListRow` and no host sets a row's height (L30), a
`TorDetailHeader` passes its entity id (L31), section headings are
`TorSection` (L32), at most one `TorToolbarMore` per header (L33), the
count line comes from the header's `count` prop (L34), one
`TorEmptyState` per pane and no prose empty paragraph (L35), and the
status word is the lowercase palette word outside the two named parity
sites (L36). L37 (fix-micro-2026-12-05) sits inside the ratchet loop with L1 to L25,
corpus-wide: a filled `tor-btn primary` never pairs with
`.tor-ring-inset` (the inset ring is the ring colour inside a fill of
the same colour; the global halo is a filled verb's ring). L38 (fix-a11y-floors-and-popovers) sits in the same loop: an `NPopover` tag in a `.vue` file outside `components/ui/` is a violation, one per tag (one popover engine, so `ui/TorPopover`'s keyboard contract reaches every popover); its known lists are empty, with no waiver. L39 (fix-phone-tier-report-and-picker-defects) sits in the same loop: a rule, or any other text, outside every block of a `.vue` file under `web/src` is a violation, named by the file and the text's first line (a comment is not text; the SFC compiler drops top-level text in silence, so a rule after the last style block never reaches the built CSS); the remedy is the move inside a style block, the values unchanged, and its known lists are empty, with no waiver.

## The tier model (one direction of dependency)

| Tier | What | Where |
|---|---|---|
| T0 tokens | values, no markup | `styles/tokens.css`, `brand.css`, `lib/statusPalette.ts` |
| T1 CSS laws | `.tor-*` classes styling NATIVE elements | `styles/base.css` |
| T2 primitives | domain-free markup + behavior + a11y | `components/ui/Tor*.vue` |
| T3 composites | know an entity: fetch, route, domain copy | `components/<domain>/` |
| T4 views | pages | `views/` |

A tier imports only from tiers below it. `ui/` never imports from
`@/api`, `@/stores`, `@/views`, `@/router` or `@/components/<domain>`
(L5): from `vue-router` it may import **only** the `RouterLink`
component and the `RouteLocationRaw` type; `TorIcon` is the one glyph
source. `ui/layers.ts` is **router-free** — the router binding
(`composables/useLayerRouter.ts`, installed from `main.ts`) is the only
bridge.

**T1 vs T2 decision rule.** "A native element that must look a certain
way" is a `.tor-*` class in `base.css` with a law test. Anything that
owns **markup structure, behavior, or a11y wiring** is a `ui/`
component. The CSS law layer is the floor primitives are built on, not
a replacement.

**The extraction threshold.** A primitive exists only when the same
intent appears **3 or more times** with evidence. Section headers and
tables do not clear it; they wait for a third real use.

**Naming.** `ui/` primitives carry the `Tor` prefix; scoped classes are
`tor-<name>-*`; never a bare `tor-` class that collides with T1.

## The primitives (chapters)

| Primitive | Chapter | Replaces |
|---|---|---|
| `ui/TorEntityId.vue` | [TorEntityId](styleguide/TorEntityId.md) | the ~45 id render sites, 10 class names |
| `ui/TorPopover.vue` | [TorPopover](styleguide/TorPopover.md) | the 18 hand-rolled popovers |
| `ui/TorCopyButton.vue` | [TorCopyButton](styleguide/TorCopyButton.md) | the 11 direct clipboard calls |
| `ui/TorLoadMore.vue` | [TorLoadMore](styleguide/TorLoadMore.md) | the 20 pager footers |
| `ui/TorMetaLine.vue` | [TorMetaLine](styleguide/TorMetaLine.md) | the "·" fact lines (the separator rides the fact it follows: a wrapped line never starts on a dot; `{ key }` rich items through the `item` slot) |
| `.tor-empty-note` (T1, `base.css`) | [TorMetaLine's empty-note section](styleguide/TorMetaLine.md) | the ~68 inline empties |
| `ui/TorDialog.vue` | [TorDialog](styleguide/TorDialog.md) | the act rung — the NModal dialogs (the zones migrate, §7.8) |
| `ui/TorSheet.vue` | [TorSheet](styleguide/TorSheet.md) | the drawer rung — right (master-detail) + bottom (menu) placements on the layer stack, with the dirty guard; its title is the host's to give (a sheet may carry none: the payload's own heading is the title); the `DetailSheet` shim is gone (S7) |
| `ui/TorInput.vue` | [TorInput](styleguide/TorInput.md) | the one text field — the field the layer stack's Esc exception holds for (a filled field clears on the first Esc; the layer stays) |
| `ui/TorFullscreen.vue` | [TorFullscreen](styleguide/TorFullscreen.md) | the four view-flag fullscreens (S6 migrates them onto `?fs=`) |
| `ui/TorZenPill.vue` | [TorZenPill](styleguide/TorZenPill.md) | zen's one explicit exit (with `useZen`) |
| `ui/TorNewItemsPill.vue` | [TorNewItemsPill](styleguide/TorNewItemsPill.md) | §8.5's new-items law (with `useLiveList` — arrivals never shift rows) |
| `ui/TorLiveDot.vue` | [TorLiveDot](styleguide/TorLiveDot.md) | the ONE live connection dot (states of `stores/live.ts`'s `conn`) |
| `ui/TorIcon.vue` | [TorIcon](styleguide/TorIcon.md) | the one icon path (every glyph in the app: two sources behind one registry, one stroke, the 12/14/16/20/24 ladder — the ~140 direct `allureIcons.*` bypasses and the nine hand-picked sizes) |
| `ui/TorEmptyState.vue` | [TorEmptyState](styleguide/TorEmptyState.md) | the page state ladder's EMPTY rung; `block` (off by default) lets the body span the state's width for a create flow in the slot (the dashboards landing) |
| `ui/TorErrorState.vue` | [TorErrorState](styleguide/TorErrorState.md) | the page state ladder's ERROR rung |
| `ui/TorResourceState.vue` | [TorResourceState](styleguide/TorResourceState.md) | the page state ladder's TOP rung — absent/errored resource pages |
| `ui/TorSkeleton.vue` | [TorSkeleton](styleguide/TorSkeleton.md) | the page state ladder's LOADING rung: a placeholder in the shape of what comes (the `.tor-shimmer` carrier) |
| `ui/TorStatusChip.vue` | [TorStatusChip](styleguide/TorStatusChip.md) | the filled status capsule (word inside) |
| `ui/TorStatusLabel.vue` | [TorStatusLabel](styleguide/TorStatusLabel.md) | the quiet status word (tone, no fill) |
| `ui/TorStatusLetter.vue` | [TorStatusLetter](styleguide/TorStatusLetter.md) | the compact tier's status glyph (letter + hue + aria word) |
| `ui/TorCounterBar.vue` | [TorCounterBar](styleguide/TorCounterBar.md) | the run totals row (counts group + flaky + the live flash) |
| `ui/TorStatusCounts.vue` | [TorStatusCounts](styleguide/TorStatusCounts.md) | the counts row (chip/stat variants, the name ladder) |
| `ui/TorStatusCount.vue` | [TorStatusCount](styleguide/TorStatusCount.md) | ONE status chip (the row's atom; slotted hosts) |
| `ui/TorToolbarMore.vue` | [TorToolbarMore](styleguide/TorToolbarMore.md) | the compact toolbar's ⋯ secondary actions (on TorPopover) |
| `ui/TorSplitDivider.vue` | [TorSplitDivider](styleguide/TorSplitDivider.md) | the one split separator (keyboard-resizable panes) |
| `ui/TorCollapsible.vue` | [TorCollapsible](styleguide/TorCollapsible.md) | the one fold (titled, count badge, inert when closed) |
| `ui/TorInlineForm.vue` | [TorInlineForm](styleguide/TorInlineForm.md) | the one inline-form well (audit I3: the duplicated `.form/.f/.in/em` family, muted-on-fill and opacity-hint debt closed at the root) |
| `ui/TorCodeEditor.vue` | [TorCodeEditor](styleguide/TorCodeEditor.md) | the one code editor (CodeMirror 6 over untrusted text: parsed and linted, never evaluated in the browser; the JS detector authoring GUI's field) |
| `ui/TorPageHeader.vue` | [TorPageHeader](styleguide/TorPageHeader.md) | the page title rule (the List master's header: the h1, the count line through one pluralize helper, the actions, the one-line description) |
| `ui/TorPaneHeader.vue` | [TorPaneHeader](styleguide/TorPaneHeader.md) | the pane heads' title rules (the two-row Workspace head at level 1, one wrapping row below 1024; the level-2 pane and Settings topic heading; `size="xl"` reads the List's page-h1 rule at level 1 — Defects', the one host) |
| `ui/TorDetailHeader.vue` | [TorDetailHeader](styleguide/TorDetailHeader.md) | the detail heads (the back link, the title, the id chip, the status chip, the meta line, the tabs) |
| `ui/TorFilterBar.vue` | [TorFilterBar](styleguide/TorFilterBar.md) | the hand filter rows (search, quick, status in the report's order; one `TorFilter` per bar) |
| `ui/TorListRow.vue` | [TorListRow](styleguide/TorListRow.md) | the thirteen native row tags of the nine row files (a slot container: the host's order, the host's lines, both heights stated; `hang`, off by default, makes the parts line 1 leads with a column spanning both lines, so line 2 starts under the title; `separated` draws the List's hairline — the registry's rows wear it with the host's `--tor-space-1` block inset, unify-defects-runs-look design 2) |
| `ui/TorSection.vue` | [TorSection](styleguide/TorSection.md) | the uppercase eyebrow section cards (one heading case, the count badge, the rule between sections) |

The layer stack (`ui/layers.ts`) and the router binding
(`composables/useLayerRouter.ts`) are documented in the
[navigation chapter](styleguide/navigation.md) — they are
infrastructure, not composites. The key registry (`ui/keys.ts`) has
its own [chapter](styleguide/keys.md); the URL/overlay composables
(`useSelectionRoute`, `useOverlayRoute`, `useZen`) live in the
navigation chapter with their laws. The frontend audit's standing
suite has its own [audit chapter](styleguide/audit.md). New primitives arrive with their
`/_styleguide` section file and their chapter (L9): a new primitive
adds files and edits no shared one.

## Patterns (compositions, not components)

- **The page state ladder**: `TorResourceState` > `TorErrorState` >
  `TorSkeleton` > `TorEmptyState` > `.tor-empty-note`. The note is
  the rung BELOW a page state: a quiet fact inside a panel, never an
  action, never a centered pane.
- **Loading** (openspec fix-loading-states): nothing is said before it
  is read (no count, no "0", no "No … yet"; a failed first read is the
  error state, never a zero). The head stands from the first frame: its
  count line is held by the header's `counting`, and held empty by
  `unread` when that read fails; a status pill's number
  by `TorStatusCount` without a `count`, a comparison's filter chip by
  `CompareFilterBar` without a `count` (a short block, the name "Failed,
  loading", no click; `unread` once the read has failed: the block's
  place stays held, empty), the rows by
  `TorSkeleton` in the shape of what comes. One class, `.tor-shimmer`, owns a
  placeholder's fill and loop. A second read keeps what stands. A part
  waits for its own read only: a slow card holds its own box and the
  page around it is drawn. Where a part is too small for a shape it shows
  one line, a verb and its object in sentence case ended by `…`, on an
  `aria-busy` element or under one that waits for the same part, busy only while
  it waits, without a live dot.
  **The report's head on a run switch** (openspec
  fix-late-answers-and-order, item 3) waits as at a first load: whatever
  names the run reads the run of the address alone (`currentRun`), never
  the former run's detail kept for the no-flicker law, so until the new
  run's read lands the head shows its short id alone: no verdict chip, no
  lifecycle word or live dot, no fact line (its room held), no hidden,
  pinned or finished-by tag, no build or commit chip, no milestone control;
  the actions menu offers no Keep forever, Hide or Unhide verb and opens
  no dialog of the former run; the Meta tab shows its skeleton and says
  nothing; the external report's card, menu entry and links stand down (the
  status read is asked again for the new run). A switch whose read fails is
  the error state, never the former run. Under the same law a number that
  sums two reads waits for both (the report's defect pager states no
  position until both feeds have landed or failed, its place held and both
  verbs still), and a failed read is the error state with Retry, or one
  note with Retry under the rows that did land, never an empty state.
- **The list row**: `.tor-row-on` for activation, hover = background
  only, hairline separators, no zebra. A row that navigates carries
  `action="none"` ids inside it (the row is the link).
- **The inline confirmation** (`DismissSuggestionAsk` shape): local,
  visible consequences confirm in place; a dialog is for global,
  off-screen or irreversible ones. `window.confirm`, `alert` and
  `prompt` are banned (L18).
- **The control looks** (live, off solid, off dimmed, off chosen; what grey means): DESIGN.md's "Control looks" section; the shared rules dress a control, its component needs no off rule of its own.
- **The pager**: `TorLoadMore` — one copy everywhere.
- **A long list is windowed** (`lib/virtualList.ts`): it mounts the rows
  in view and stands a spacer for the rest, in every state a reader can
  reach (before its scroller is known, and while a filter hides it). What
  that asks of the list: its keyboard walks the list's own rows, never the
  mounted ones; the focused row and the tab stop stay mounted; `aria-level`,
  `aria-posinset` and `aria-setsize` are read against the loaded level;
  a row's measured height is kept by its key; a row that lands above the
  reader never moves them; a motion that marks an arrival belongs to the
  reader's own act, never to a row the scroll mounts. The browser's find
  no longer sees a row out of view, so the surface offers a search.
- **A heavy part loads late and holds its place** (`lib/latePart.ts`,
  `components/late/`): the chart engine, the Markdown renderer, the Defects
  tab's views and the metric history are asked for when something draws them,
  never with the route. The part's box stands before its code arrives (a
  chart's reserved room, a document's shape, a pane's skeleton; no live dot,
  which says live), so the landing moves no row under it; a fetch that fails
  shows the error with Retry in that box. A new heavy part goes through
  `latePart`; a static import of one puts it back on every route that imports
  its host, and the performance gate's budgets red on it.
- **A view's own files are asked for with the document**
  (`scripts/early-request.ts`): the build reads the addresses off the
  router's table and each view's files off its own graph, so a new route
  needs nothing said. A route record names its view as
  `() => import('…')`; a form the step cannot read fails the build. A part
  loaded late is not asked for early.
- **The fact line**: `TorMetaLine` — a typed "·" is a violation. The separator rides inside the fact it follows and the `wbr` comes after it (`styleguide/TorMetaLine.md`): a wrapped line never starts with a dot, and a host that hides an item hides its `.tor-meta-fact` (through `:deep`), never the content alone.
- **The split**: `TorSplitDivider` (the one split; S7 relocated it
  from `report/`).
- **The page anatomy** (add-ui-page-anatomy; DESIGN.md's "Page anatomy"
  section): four archetypes, each a fixed order of these primitives, so
  parity is a checklist on a screenshot. **List**: `TorPageHeader` →
  `TorFilterBar` → the body (a table at 1024 and up, `TorListRow`
  two-line rows below 1024) → the states of the ladder above. **Workspace**:
  `TorPaneHeader` level 1 (two rows) → `TorFilterBar` → the `TorListRow`
  list, `TorSplitDivider`, `TorPaneHeader` level 2 → the detail (a
  `TorSheet` below 1024). **Detail**: `TorDetailHeader` → the tabs →
  `TorSection` blocks. **Board**: the tab strip → `TorPageHeader` (no
  actions: the one Edit is the strip's) → `TorFilterBar` → the grid.
  **Settings**: `TorPageHeader` (the page name) → the scope switch → the
  sub-nav → `TorPaneHeader` level 2 (the topic) → `TorSection`
  sub-sections. Below 1024 the sub-nav is the strip (openspec
  simplify-settings-sections, R9): one line that scrolls sideways and never
  wraps, an edge fading only while more entries lie behind it
  (`composables/useScrollFades`, which watches the entries that come and
  go), and the open section's entry brought whole and clear of the fade by
  `composables/useStripReveal`, the one composable the report's
  `PaneTabStrip` and Preferences' rail (at 640 and below) share: only the
  strip moves, at once, never the page. A strip whose every entry is a tab
  stop states `scroll-padding-inline: var(--tor-space-6)`, and the composable
  brings an entry focused by the keyboard that far in. The entries stay navigation
  (buttons in Settings, links in Preferences, the open one
  `aria-current="page"`, inside a named `nav`), never the tab role. The
  count line comes from the header's `count` prop
  (the total first, then the breakdown); the status word is the
  lowercase palette word on every chip; the copy reads "test runs" and
  "test cases" in two words.
- **The grouping levels** (improve-dashboards design 1;
  `filter/TorGroupLevels.vue`): every surface that groups test runs by
  a dimension renders it through this one primitive in its
  `TorFilterBar` quick slot — the `rows` glyph and the word, up to
  three level chips joined by a muted `›` (a 24px `--tor-filter-token-h`
  token, the control radius, TWO SIBLING buttons: the pick in mono and
  an `x`; never a nested button), the `+` always rendered (at three
  levels "Grouping gallery"), the starred quick chips (`--tor-filter-quick-h`,
  at most three, from 1024 up). A chip's picker is `TorGroupByPicker`
  in `mode="replace"` (dimensions only); the `+` is `mode="add"` (the
  gallery, Recent and the star). Alt+Left/Right reorders the focused
  chip; no drag. The pick, remove and add buttons wear `.tor-hit`, and
  under a coarse pointer stand in boxes of at least 44 by 44 by the
  primitive's own rule (never a host's copy); the chip's box takes the
  floor with them (44 tall: nothing a chip contains paints outside it)
  wherever the host's row gives no band of its own, and a host whose row
  already gives a 44px band round a control-height line passes `band`
  (the registry's strip): there the chip takes the floor too, filling
  the row's band, and only the add keeps the host's height
  (fix-grouping-control-and-defect-head, F1). THE FOCUS RETURNS WITH THE
  WRITE (the same change, F3 and N1): a re-pick lands it back on the
  re-picked chip's pick button once the levels change (after its "No
  grouping" row, on the chip before it, else the add button); the remove
  button lands it on the chip now at the removed slot, else the chip
  before it, else the add button; an add that reaches a host
  vocabulary's ceiling, on the new chip's pick button; each return is
  armed only by a write that changes the levels, and disarms once it
  fires. THE
  HOST VOCABULARY (unify-defects-runs-look, design 5, Q2): a surface
  whose dimensions are not run dimensions passes `groups` (its own
  vocabulary) and `maxLevels` (its ceiling) — the control then reads no
  run registry, lists the host's dimensions and "No grouping" alone (no
  Favorites, Recent or Templates), fetches no preset, writes no
  `grouping_recent`, and renders the add button only UNDER the ceiling;
  the compact tier keeps its None chip and drops the add button's word
  alone. Defects passes Status, Category, Test case at three levels;
  Cases passes Test case: Package at one.
  THE DIMENSION NAMES READ IN SENTENCE CASE (improve-dashboards-2
  R6.1): `dimLabel` answers "Verdict", "Lifecycle", "Run ref"; a
  registry's display name stays its own. THE PICKER OPENS UNDER ITS
  TRIGGER (R6.3): `placement="bottom-start"`, flipping at the
  viewport's edge — never over the sidebar. A PICKER ROW SAYS A THING
  ONCE (R6.2): the name, then the key in mono ONLY for a registry field
  (a property path a viewer may type: `env.os`), then the kind; a
  built-in's key column goes ("Verdict", never "verdict verdict"). THE
  PICKER'S ROW KEEPS ITS NAME (fix-grouping-control-and-defect-head,
  F7): the note yields with an ellipsis by design, inside the row; on a
  row's fill its quiet text reads secondary (L21); the listbox's options
  are the row buttons, the list items presentational; under a coarse
  pointer its options stand 44 tall (the global floor on the role)
  (fix-group-by-picker-a11y). THE PICKER'S BODY FILLS ITS CARD: the
  content eats the card's padding and takes the padding box whole (no
  width under the negative margin: a percentage pins it to the content
  box, 24 px narrow and hugging the left border). EVERY ROW IS ITS OWN
  TARGET AT TOUCH: the options through the role, the gallery's and the
  nav's rows through the picker's own coarse rule (the box floor, never
  a hit inset between stacked rows)
  (fix-group-by-picker-body-inset). A
  VERDICT LEVEL'S VALUE PRINTS THROUGH THE STATUS ANATOMY (R6.4):
  `groupValueStatus(levelKey, value)` answers the palette word for a
  `verdict` level's value, and a surface that renders the value in DOM
  (the table form's key cell, the Test runs list's group head) prints
  the dot and the lowercase word through `TorStatusLabel`, never the
  mono key; the compact table's key carries its parent levels as a
  second, muted line when the value repeats (R6.5). ON CANVAS THE LABEL
  WEARS THE SAME MARK (improve-stacked-bars-axis-mark, 2026-12-08): a
  chart form that prints a `verdict` level's own value as a label — the
  counts bar's axis labels, flat and under levels; the nested axis's
  band words and leaf labels, beside the verdict's own part in a joined
  leaf — draws the house's status dot before the word through a
  rich-text fragment with its own box and no glyph (`lib/dashboardCharts.ts`'s
  `markedLabel`): 8px, in the status TEXT token of the scheme
  (`--color-status-<word>-text`, unstable `--tor-status-unstable-text`;
  never a chart fill), `no-results` the house's hollow muted ring (a
  1.5px stroke in `--color-text-muted`, NO fill key: the engine doubles
  a filled box's stroke); the word stays the bare word. The compact
  table's second line wears the same dot before a verdict level's part
  (`.tor-status-dot` in the verdict's class, `aria-hidden`, one
  `--tor-space-1` gap) while the line stays the muted line it is: the
  second line is its own label, so a verdict part keeps its dot beside
  a muted key cell, and a reserved part among ITS levels mutes the line
  whole. A pie's legend swatch is already its verdict's mark (the
  slice's fill) and carries no second one.
- **The no value group head** (add-no-value-groups;
  `runs/TestRunGroupedList.vue`): the head of the group on the reserved
  key (the empty string) reads "no value" in `--color-text-muted` at the
  wide cell and the compact row, last among its siblings; the raw key
  stays on `data-group`, `aria-controls` and the test ids. On a PROPERTY
  level a real `button.gnarrow` beside the toggle narrows the list with
  `(key=='',key=isnull=true)`; a label level's head and a column level's
  carry no link. The dashboards' table form mutes the same key cell
  (`td.novalue`). Never a status dot, a status word or a categorical fill.
- **The chart form switch** (improve-dashboards design 3;
  `dashboards/WidgetRenderer.vue`): wherever a widget's `...` menu
  renders, a 24px icon trigger beside it (the registered `chart-form`
  glyph — Lucide's combined chart, one glyph for every form, never an
  entity's or a widget type's mark — and a chevron, label "Chart form:
  <form>") opens a `TorPopover`
  `kind="menu"` of the family's forms as text rows (`menuitemradio`,
  the current one checked, roving focus); a pick autosaves the
  `chart_forms` preference at once and the widget morphs. THE TRIGGER
  IS VISIBLE AT REST AT EVERY TIER (improve-dashboards-2 R3.1, Q3), its
  `title` equal to its label; the `...` menu keeps its own reveal (hover
  and focus-within from 1024, always visible below). The title row's
  marks take their own row under 480 px of tile inline size (R3.2: the
  tile is a named container, `widget-tile`; at 480 and up the marks sit
  inline). No icon per form. A widget whose form differs from its
  document's wears the muted mark "your view: <form>".

## A status has two forms

Where a test status or a verdict stands decides its form. There is no third.

| Where | Form | Component |
|---|---|---|
| a row of a list or a table (a first-class status column included) | the dot and the word, no fill, no border | `TorStatusLabel` |
| the head of a page, a pane or a card | the filled pill | `TorStatusChip` |

- A verdict with its own words keeps them (`label`): a milestone's "new
  failed" and "known fail", its lock beside it when frozen.
- Nothing measured is no status: "no case data" takes the neutral hollow mark
  of "no results", never a status colour.
- Not under this rule: the report's tree (Allure's status icon), a count pill,
  a chart mark, a lifecycle word, a triage chip, a match tag, a defect's glyph.
- Two rows still wear the pill and move in their own change
  (`refine-compare-row-statuses`): the pattern editor's preview and the report
  comparison's list. `intentTokenMigration.spec.ts` names every mount of the
  pill.

## The plugin state chips (the detection policy)

A plugin type's row states one of seven facts about the plugin that
serves it (openspec add-detector-plugin-protocol, design section 2.1).
The chip is a **bordered badge** in the intent family of its state with
the **word always inside**: status is never color alone. One anatomy
lives in `components/settings/DetectionPolicyStateChip.vue`; the Active
types rows, the Matching type's state line, the Suggestions rows and the
inherited values' provenance line all wear it, so it cannot drift
between them. It is the settings family's own part (it knows the
plugin-state vocabulary), not a `ui/` primitive: the extraction
threshold is not met outside this family.

| State | Tone | What it means | What the reader does |
|---|---|---|---|
| Running | success | the plugin serves the type | nothing |
| Starting | info | the plugin is starting (transient) | wait |
| Down | warning | the plugin is down or restarting (transient) | wait; tell an operator if it persists |
| Unavailable | warning | the plugin runs but has not answered which detectors it serves (transient) | wait; tell an operator if it persists |
| Disabled | warning | switched off by an operator or by the host (the host breaker, a permanent error); stays off until it is enabled | results are already on the fallback: tell an operator, or change the policy |
| Conflict | danger | another plugin owns the type or its settings key | an operator must fix the setup |
| Unregistered | neutral, dashed | no loaded plugin declares the type | nothing serves the name yet |

- **The tones say what the reader must do.** Info is wait and nothing
  more (starting). Warning is wait, and tell an operator if it persists
  (down, unavailable), or: results are already on the fallback, so tell
  an operator or change the policy (disabled). Danger is a setup an
  operator must fix (conflict). Down and Disabled share a tone and are
  told apart by the word inside the chip.
- **Unregistered is the unset-value grammar.** The neutral badge with a
  DASHED border (the dashed ghost chip's grammar): the type names
  nothing yet. The border style is the second signal beside the word.
- **One row per type.** The policy's unit is the type, so a type several
  plugins declare is ONE row: the owner's (the plugin whose id sorts
  first in byte order, the server's own rule), and its note names the
  other plugins. A `conflict` entry is its own row only when it is the
  type's only entry (a settings-key collision); its note names the
  plugin on the other side when the read carries it.
- **Never unregistered before the read answers.** A typed or stored
  plugin entry is unresolved while the candidates read is pending or
  failed (it says it is being checked); it reads Unregistered only once
  the read is in without it. It stays tickable and removable either
  way, and the form still saves.
- **The note says what happens in ITS OWN FIELD.** The lead names the
  plugin and its state; what follows is the engine's own behavior for
  the field the type sits in, never a guess. As the matching type: a
  transient state parks failures for a while, then the built-in
  fallback; a deterministic one is on the fallback at once (design
  5.4). As a suggestion: the walk SKIPS the entry (it never parks a
  result for a suggest type) and moves on. Tick-only: the type adds
  nothing. A running type has no note.
- **An inherited value states the same.** While a field is on Inherit,
  the provenance line carries the chips of the plugin types it names and
  the notes under it, read-only (no tick, reorder or remove), resolved
  from the same candidates read (`DetectionPolicyInheritedPlugins.vue`
  in the row's two optional slots).
- **Untrusted text stays text.** The plugin's name, description and
  warning are the plugin's own single-line strings: they render through
  interpolation, never markup. The warning shows wherever the type is
  enabled (the tick, the matching type, the suggestion) in the warning
  ink, behind the lead-in "Plugin warning:".
- **The chip's `title`** carries the detector's producer id
  (`<pluginId>/<detectorId>`): the full id, never a cut. It is a hover
  aid and nothing more (it is not announced): the chip's accessible
  name is its word. Plugin ids are not ULIDs, so the short-id law does
  not recast them.
- **No motion of its own.** A chip is a fact and the page does not poll,
  so there is no loop and no entrance: a loop would promise live
  tracking the editor does not do. The family's only motion stays the
  suggestions' FLIP reorder and the focus arrival's flash, both through
  the tokens.
- **The fallback never offers a plugin type**, and a custom pattern is
  never a policy type: the note above the rows states that customs run
  before the policy and outrank it. Its fact line holds one line in
  every state (a count, zero, loading, not loaded), so the form never
  shifts when the read lands.

## A column head has one form

Every table's column head is sentence case at `--tor-text-xs`, weight 500, in
`--color-text-muted`, with no letter-spacing. No capitals, no tracking.

- **The sort control too.** A sortable head's button takes the head's form
  (`font: inherit; color: inherit`, and no `letter-spacing` of its own).
- **It is a rule, not a component.** The padding, the band's background and
  the sort control stay each host's; the host writes these declarations in its
  own `th` rule. Set the weight too: the reset leaves a bare `th` at 400.
- **Section labels are another thing** (`.tor-eyebrow`, `TorSection`) and keep
  their own form.
- **Law L32 holds the case.** A `th` or `[role=columnheader]` rule in
  capitals fails, at a small size with `--tor-tracking-caps` too: no form
  licenses it. The law reads selectors, so it cannot see a head named by a
  class alone.
- Not yet on it: compare's own tables (`ParamVariantTable`'s `.pvt-h`,
  `CompareModeView`'s `.cmv-pdelta-table th`), under the report's type scale.
  The dashboards' table widget (`WidgetRenderer`'s `.wtable th`) joined at
  500 (openspec fix-tables-rest).
- **A number head stands on its cells' side.** A head over right-aligned
  cells is right-aligned too: it takes the cells' class (`num`), and the
  host's `th.num` rule says so. A sortable head's control moves whole: its
  word and its mark end at the values' edge. A head over left-aligned cells
  stays left. In a grouped list a group head's cell of a number column stands
  on the same side as the run rows' cells under it. The wide Defects table's
  Count and Cases heads and Test runs grouped's Duration head wear it
  (openspec fix-tables-rest). Compare's own tables are not under it
  (`ParamVariantTable`'s Duration head stands left over its right-aligned
  cells today).

`journey/table-heads.e2e.ts` reads Test runs, flat and grouped, the projects
table, Storage, the wide Defects table and a dashboard widget in its table
form against the Milestones head; each head's side against its cells' (the
grouped list on a run row and on its group head); and, on the Defects table,
that the Status cell is a table cell ending on its row's line, its glyph on
the row's line (the flex layout lives on a wrapper inside the cell,
`RegistryRow`'s `.dstate-in`: a `td` styled `display: flex` is no cell).

## A list is one tab stop

A list that can run long (Test runs, Test cases) is **one** stop of the Tab
key, whatever it holds. The arrows walk inside it. The walk is
`lib/listWalk.ts`; a list brings its keys and draws its own stops.

| Press | On | Does |
|---|---|---|
| Tab, Shift+Tab | the list | enters on the stop, walks that row's own controls, leaves |
| Up, Down | a row, a group head, a foot's control | the neighbour |
| Home, End | the same | the list's ends |
| Right, Left | a group head | opens, closes (a row does nothing) |
| Enter, Space | a row's open control | opens; with Ctrl, Meta or Shift the press is the browser's |

- **The stop is the row's own open control** (a run's link, a case's open
  button, a head's toggle), never the row: the row takes no `tabindex`. The
  ring is that control's own; on a narrow tier or wherever the control is
  clipped by its box, it draws inside (`.tor-ring-inset`).
- **A row's other controls are stops on the current row alone**: every other
  row's carry `tabindex="-1"`.
- **Where Tab enters**: the stop last focused (kept per list for the visit),
  else its group's head, else the first stop. A stop outside the virtual
  window stays mounted (`useVirtualList`'s `slots`).
- **A walk reaches what is not mounted**: it walks the list's keys, not the
  rows on the screen. A walk to a row outside the window mounts it, scrolls it
  in and focuses it (`focusWalkKey` after `nextTick`).
- **A control that goes on its press hands the focus on**: a group's "Show n
  more", "Show all" and Retry give it to the first run they brought, to the
  group's head while the read runs, and never to the page.
- A short list of a few rows (the Unassigned runs strip) keeps its own stops.

`journey/list-keys.e2e.ts` walks both lists, both tiers.

## The copy laws

- No em dashes in UI copy, with ONE exception: `EMPTY_VALUE` (the
  `—` data mark for an absent value) exists only in `lib/format.ts`
  (L6) and always pairs with the screen-reader word "none".
- **Vocabulary**: "test run" / "test case" / "defect" — the AGENTS.md
  vocabulary law; the banned synonym for "start a run" never appears
  (the gate greps for it).
- **Sentence case** for every label, button, heading, tab, menu item
  and toast ("Load more", "Copy id", "Open in Defects"). Capitals only
  for proper nouns (Testorama, Allure, Jira), entity display prefixes
  (`RUN-`, `DFC-`), and `.tor-eyebrow` (uppercased by CSS, never in
  the source string). Lowercase-only labels are a violation.
- The ellipsis character `…`, never `...`; loading reads "Loading…".
- Errors say what happened and what to do next (`errorText`).
- Counts use `.tor-nums` + `toLocaleString()`; times use `relTime`
  (a coming moment `relTimeUntil`) with the absolute time in `title`;
  ids use `TorEntityId` / `shortId`, nothing else; facts join through
  `TorMetaLine`.
- No toast for copy, ever.

## Motion

120 / 200 / 320ms + draw 600ms + ambient 1600ms, ease-out-quart
entrances, ease-in exits (next-faster duration), `--tor-ease-move`
(expo-out, no overshoot — springs are banned) for spatial moves.
**Transform and opacity only** — never layout (L11); hover previews
300ms in / 150ms out. Reduced motion re-steps every token from one
block: 80ms opacity-only fades, zero draw, ambient off. Every duration
and curve comes from a token (L10); the one shared keyframe set lives
in `base.css` (L12). Motion never appears on route changes, initial
list renders, polling refreshes (only the changed count flashes), KPI
count-ups, theme switches (instant, one no-motion frame), focus rings,
ids or status capsules. See the `/_styleguide` "Motion patterns"
section for the living FLIP / expand / reveal demos.

## A11y floors

- 12px text floor (`--tor-text-min`); the 11px auxiliary licence stays
  scoped to `.tor-type-v1`.
- **24px** interactive hit area on fine pointers (32 controls, 28
  quick chips, 24 via the `::before` inset on 18px chips); a control
  narrower than 24 inside a chip or a row that wears `tor-hit` takes
  the same inset as the component's OWN rule under `@media (pointer: fine)`
  (`position: relative` on the control,
  `::before { content: ''; position: absolute; inset: calc(50% - 12px) }`),
  never outside a media query (a bare component `::before` wins the cascade
  over `.tor-hit::before` and opts the control out of the coarse floor; the
  first: the Settings chip's remove, fix-filter-group-membership-persist);
  **44px on coarse pointers** (`@media (pointer: coarse)`), same
  technique, visual geometry unchanged. Where the pseudo cannot widen
  a control (it is as wide as the control), a trigger narrower than 44
  stands 44 WIDE on a coarse pointer with its height kept: the
  toolbar's ⋯ trigger, the sheet's close and Test runs' refresh
  (unify-defects-runs-anatomy's fix round), and the filter bar's add,
  save and expand actions (save and expand stand only with an applied
  filter; the syntax help is a text verb in the picker's foot, 44 tall
  by its own box: simplify-filter-field) (fix-journey-preexisting-reds:
  at 390 on Defects the then four 44-wide targets cost the input lane 80px,
  so the placeholder clips at rest and a filter of two or more
  conditions keeps its chips behind the +N pill; R1: accepted and
  recorded). Since fix-a11y-floors-and-popovers that is every icon-only square trigger's rule (no visible text: its hit area stands 44 wide as well as 44 tall); a text control keeps its own width. A control that holds a row's line with controls of its own inside it (the grouping chip) opts into the BOX floor under its own coarse rule instead (`min-height: 44px`; `base.css` leaves a roomy control's box to its own coarse rule): its painted box takes the floor because nothing it contains may paint outside it (fix-grouping-control-and-defect-head, F1). A STACKED ROW THAT IS A
  CONTROL takes the box floor, by its role where it has one and by its
  component's own coarse rule where it has none (`min-height: 44px`),
  never `.tor-hit` (a later sibling's band eats the inset); the unified
  filter picker wears the grouping picker's three laws (its fills, its
  options as the row buttons, its floor)
  (fix-group-by-picker-body-inset). A SEARCH'S LISTBOX EXISTS WHILE IT
  OWNS AN OPTION: the list wears its `listbox` role only with a row to
  walk, an empty search leaves it a plain list whose note sits in a
  bare item, the search reads `aria-expanded` true exactly while the
  listbox exists (keeping `aria-controls` on the list's id: the run
  switcher's pair), and a nav row's `aria-controls` is worn exactly
  while the listbox exists (never a listbox without an option, never a
  reference to nothing) (fix-filter-picker-empty-listbox). THE PICKER'S
  SEARCH NAMES ITS CURSOR (`aria-activedescendant` on the selected
  option's id, absent with no row), ITS CURSOR BELONGS TO A ROW (kept
  while listed, else the first listed row, remembered while the list is
  empty), ITS VALUE STEP LANDS FOCUS on its Back button (which speaks its
  field through `#tor-live`), and the picker speaks its empty search and
  its group switches through `#tor-live` (fix-pickers-combobox-laws). Every
  hover affordance has a tap and a keyboard equivalent.
- **The shared controls carry the floor themselves** (fix-touch-floors):
  `.tor-btn` and `.tor-verb` draw `.tor-hit`'s 44px band by selector
  (`base.css`), so a new use needs nothing; no sheet gives either a
  `::before` of its own (`tests/touchFloors.spec.ts`). Any other compact
  control wears `tor-hit`. A clipping box cuts a band: the cut goes on
  an inner label, never on the control that wears it (the section crumb,
  the run's crumb).
- **A box that clips its CHILDREN's bands lets them through**: a
  sideways scroller or an ellipsis cell takes the reach in as
  `padding-block` and gives it back as `margin-block` (the report's
  status row and quick strip, the history's run cell); a segmented
  switch drops its clip under the coarse pointer and its end segments
  carry the corners (`ModeSwitch.vue`, the compare views' two
  switches).
- **A lone glyph is an icon** (`‹`, `›`, `×`): 44 wide as well as tall,
  though it is a text node.
- **The square, `tor-hit-square`**: the band in both directions (44 by
  44) for an icon-only control with nothing to press beside it (the
  theme switch, a dialog's close, the copy icon). Where another control
  stands beside it the icon stands 44 WIDE by its box instead (above),
  or the two part far enough for both squares (the top bar's pair: 16px). A cut
  moves to an inner label under the coarse pointer alone (`App.vue`'s crumbs): a
  fine pointer keeps the control's own cut, so no word it has room for is
  ellipsized.
- **A band never takes a neighbour's tap**: every point inside a
  control's own paint answers to that control. Controls closer than
  their bands reach get MORE ROOM under a coarse pointer, never a
  shorter band (verbs that wrap, rows of one verb each, a row of
  actions over a description button). A control that stands ON a row or
  in a field is no neighbour of it.
- **The wide census wears the band** (openspec fix-touch-rest, R14): the
  Milestones census's status chips, case names and run links wear `tor-hit`
  in the wide table as in the narrow rows, and the chips' lines part by two
  bands' need (`base.css`, under the table's marker class).
- **A settings table that does not fit becomes rows** (openspec
  fix-touch-floors-settings, R1, R2): the List anatomy's two-line rows are
  the list pages' own; a table inside a Settings or Preferences topic stays
  a semantic table and wears `tor-tbl-rows`, base.css's ONE rule, at 640
  and below, and `tor-tbl-rows-early` beside it for the four that do not fit
  below 1024 (Runtime settings, Label kinds, My notifications, My tokens). A row: the
  name (`tor-cell-name`) with ONE verb at its right (`tor-cell-verb`) on
  the first line; then a line for each other column (`tor-cell-fact`): the
  column's word, muted and in the interface's face, in an 88 px lane
  (`data-word`), the whole value beside it, an input taking the lane's
  width; several verbs (`tor-cell-verbs`) on a last line of their own, from
  the left; a confirm question on a full line. THE HEAD ROW IS HIDDEN FROM
  THE EYE ALONE and every role is WRITTEN in the markup (table, rowgroup,
  row, columnheader, cell: a changed display can drop them); the word is
  drawn and never spoken (`attr(data-word) / ''`: a cell's name is its
  value alone). Above the tier the table stays, its rows 45 under a coarse
  pointer. THE LAYOUT FOLLOWS THE WIDTH, THE FLOOR THE POINTER: the rule's
  room stands under `(pointer: coarse)` alone, read through the properties
  the width blocks set. The marker carries the weight alone (it repeats
  itself, as `.tor-row-on` does; `:where(tbody)` adds none): a component's
  scoped `td`, `.rm`, `.acts` and `.confirm-row > td` rules would win else.
  A cell of several chips wraps them in one wrapper (`tor-cell-chips`): a
  second line starts under the first chip, and under a coarse pointer two
  lines of chips that are controls stand 22 px apart, at every width
  (base.css). A verb inside
  the name's line that may wrap under the name carries its own room under
  the coarse pointer (Label kinds' pencil and name).
- **A cut table follows its own room** (openspec fix-settings-small-defects,
  R4 to R6): from 1024 the rail comes back and the pane is narrower than
  at 1023, so the five tables that were cut there (My notifications, My
  tokens, Label kinds, the property keys and a project's Milestone sources)
  take the phone's rows again while the box that holds the table has less
  than 664 px. The opt-in is the container's NAME, `tbl-room` (`container:
  tbl-room / inline-size` on that box: a `TorSection`'s body, Label kinds'
  card, the value types' card (the property keys; the label value types in
  it wear no marker and stay a table), Milestone sources' card in the
  project scope alone; the global table fits there and names none), never a
  new marker. CSS cannot join a
  window's condition with a container's, so the row layout stands a THIRD
  time in `base.css` (`@media (min-width: 1024px)` around
  `@container tbl-room (width < 664px)`), on the same marker, and what
  `MyTokens` and `LabelKindRegistry` add to their own tier rules repeats
  with it; a unit cell holds the blocks equal (`settingsTableRows.spec.ts`).
  The early tier's block of 641 to 1023 (Label kinds' offers beside
  "Hidden") is not repeated: these are the phone's rows, each fact on its
  own line. The window's two lines (640, 1023) stay as they are. In My
  tokens the three dates of the Activity column wrap BETWEEN each other,
  with a gap, at every width (the flow is a wrapping flex box); a date
  breaks inside itself only where its lane is narrower than the date (a
  phone of 320).
- **A row of Defaults follows its section's room** (the same change, R10):
  under 524 px of section the label stands over its control, as at 640 and
  below; from 524 the control column reaches the grouping switch's 300
  ((524 - 24) x 3/5) and the rows stand beside their label, with a mouse as
  under a finger. The layout follows the width, the floor the pointer: no
  row stacks by the pointer alone.
- **An off row is quiet by its ink, never by its opacity** (openspec
  fix-settings-small-defects, R1 to R3): a row of a Settings or Preferences
  table that is off, muted or hidden says so by a word ("Unmute", "Off",
  "hidden") and by its ink, never by `opacity`. The row wears base.css's
  marker `tor-row-off` beside the class its own table reads (`muted`,
  `disabled`, `off`), and its name and its values (the cells `tor-cell-name`
  and `tor-cell-fact`; its order number by Milestone sources' own `.ord`
  rule in every row) take `--color-text-muted`: 5.19:1 or more in either
  theme, under the pointer too. Its verbs, icons and chips keep the ink and
  the ground they have in a
  live row ("Unmute" is as live as "Mute"; a whole row at 0.5 read 2.47:1
  in light). The marker carries the weight alone: it repeats itself, as the
  rows marker does, and outranks the tables' scoped `.meta`, `.scope` and
  `.upd` (no `!important`). Label kinds' hidden kind keeps `dim` and says
  the same ink on its key and its display name, which carry inks of their
  own; the display name is a button, and under the pointer it takes
  `--color-text-secondary` on its hover fill (muted reads 4.09:1 there).
  Kept: the opacity of a row being saved or dragged, which lasts a moment,
  and that of a disabled control. Two chips wear the ink of their fill
  (L21): the filter chip's remove in Filter groups and Label kinds'
  "draft" chip take `--color-text-secondary` (they read 4.50 and 4.36 in
  light); "draft" is told from "default" by its words and its stronger
  border, never by a test status's colour. The confirm strip
  (`ConsequenceStrip`, amber tone) paints an OPAQUE ground,
  `--tor-diff-text` at 10% mixed into `--color-bg-primary`, in place of the
  translucent wash, so its sentence, its own or a host's, reads 4.84:1
  wherever the strip stands (4.38:1 on the page's ground before).
- **Where a box may grow** (the same change, R4): a control keeps its
  painted box, the band grows the hit. Four places in Settings take a
  44 px box because they hold a line with controls or stand in a grid
  without room: the icon picker's icons, a report tab's chip, Link types'
  order pair (side by side, 44 by 28), and its open or closed label with
  its remove verb. An icon-only trigger with something to press beside it
  stands 44 WIDE by its box, its height kept (the tables' Delete and move
  arrows). Two widths move with a layout and are no floor: a text field
  gives or takes width where its line is laid out anew, and a switch's
  segment may widen to keep its label on one line.
- **A row that is a control stands 44 by what answers**: a row wears a
  1px hairline and its stretched link starts inside it, so `TorListRow`
  stands 45 under a coarse pointer (`styleguide/TorListRow.md`); no host
  sets a row's height. A link whose whole row opens the same page owes
  no floor of its own: the row is the target, and only while that row
  stands 44px tall or more (openspec fix-touch-floors-rest, R8: a shorter
  row leaves its link the floor's own debt, and a link that opens another
  page than its row is never exempt).
- **A dropdown's row is a control** (openspec fix-touch-floors-rest):
  under a coarse pointer every `NDropdown` row stands 44 by base.css's one
  rule (no component sizes its own), and a menu taller than half the screen
  scrolls (a menu opens on one side of its anchor). **A sheet opens clear of its own trigger's band**: where the
  popover engine sets a panel closer than the band reaches, the panel takes
  a margin of `--tor-space-2` under a coarse pointer
  (`.tor-pop:has(> .<its content>)`; it stands in place of the engine's own 6px margin, so
  the gap is 8).
- **A condition under a finger** (openspec fix-touch-floors-rest, R6; the
  owner's ruling: removing may take two taps): in the filter bar the name
  and each value are the targets, each with the band (`tor-hit`), a value's
  button filling its chip; the crosses inside a condition's chips and a
  named filter's are not drawn, and the condition's card carries "Remove
  condition", the card's quiet verb, drawn under `@media (pointer: coarse)`
  alone (with a mouse a chip's cross removes in one tap, and the card shows
  no such verb). An unparsed condition has no card and a group none: their
  crosses stay, 44 wide by their box, and so does Ungroup. **The grip's
  rule**: the grips are not drawn in the bar (`display: none`, so they leave
  the accessibility tree there); in the filter's dialog and the other block
  fields they are drawn without a hover, 44 wide, with `touch-action: none`
  (without it the browser takes a finger's drag for a scroll and cancels it
  after one move), and a condition's grip stays on its name's line (its
  parts wrap as one). A group's block puts its verbs on a first line and its
  conditions under them, and a field with a group in it takes six lines and
  a field's height (the lane's decision where the spec was silent: at three
  lines the bar's overlay covers the group's conditions with its input row).
  **The field's room**
  (R7): a field with conditions
  stands 7 px above the resting field and 7 below, so its first line does not
  move, and its lines stand 20 px apart (a chip's band reaches 10 each way):
  46 at one line, 134 at three, no scroll at three in the bar layout; an
  empty field keeps 32, at rest and focused, and clips nothing (the + and
  the input's bands pass through its box).
- **A press on a resting condition moves nothing** (openspec
  fix-touch-rest, R1 to R3): the focus a press gives opens the editing bar,
  whose grips slide every chip 24 px before the release, so on the resting
  bar a primary press on a condition, a named filter or a connector takes no
  focus and the click lands on what was pressed; a card or a value's edit
  then opens the bar. The press still reaches the page (`mousedown` is
  cancelled, never `pointerdown`: an open menu closes, and a field focused
  outside the bar is blurred). Shift selects and opens the bar as before, and
  an open bar is untouched, so a press commits an open value edit.
- The compare base menu stands inside the screen and opens at its mark: the
  current base is in view, only the menu's list scrolls, and rows that arrive
  while it is open move nothing.
- **A tile in the editor shows one verb under a finger** (openspec
  fix-touch-floors-rest, R4): under a coarse pointer a tile's bar in the
  board's editor draws ONE icon verb, 44 by 44 at the bar's right end,
  named "Actions for" and the widget's title, whose menu holds Configure,
  Duplicate and Remove (the rows carry the verbs' test ids); the three
  verbs stand `display: none` there, and the one stands hidden from a
  mouse. BOTH FORMS ARE IN THE MARKUP AND THE POINTER PICKS ONE, so no
  reader hears both and a test id stays in the DOM for the keyboard
  specs. The bar is the drag handle, so the verb takes the BOX floor,
  never the band (a band over the bar would take the handle's own taps);
  the bar stands 44 instead of 32 and the tile keeps its size; the top
  resize handle stops short of the verb (it covered 3px of it); the
  narrow-tile law keeps its threshold, and the verb stands at the right
  end there too. The builder's bar and the two panels' verbs wear the
  band; a select's menu stands its rows 44 by the menu's own class
  (Naive's option rows carry no role, so base.css's dropdown rule cannot
  see them: the new popover's start-from select and the shell's
  switchers are the precedent, `:menu-props` with a class and an unscoped
  coarse rule); a checkbox's line in a panel takes the box floor, as
  every stacked row that is a control does (above), and keeps its label's
  `tor-hit` as every checkbox's does (on a 44 px box the band adds nothing).
- **The guide's words for the wide tier** (the same change, lots 5 and 6;
  R8 and R9): from 1024 up under a coarse pointer a `TorListRow` stands
  45 as a table row and a head that sorts 46, and a link is exempt by its
  row only where that row stands 44px tall or more
  (`styleguide/TorListRow.md`); in Defects the row takes no tap, so its
  title carries the band, its checkbox stands 44 wide and its Status
  cell is a plain cell. The rail's collapse toggle wears the house
  square (`tor-hit-square`, 44 by 44) with the rail expanded; collapsed,
  it stands 3px further right than with a fine pointer, its target
  reaching from x 50 to 94 and y 4 to 48, the topbar's left padding 14px
  wider, no glyph of the rail moving, and the brand beside it answering
  44 wide.
- **A band near an edge hangs from one side**: what a scroll container
  reaches above its first row cannot be scrolled to. Where a centred 44
  would reach out of a scroller, into the row above or under the next
  row's controls, its insets are uneven and still 44, and nothing moves
  to make room (the milestone rows' chevron and menu under 1024, the
  Test cases head's verbs at 640, Select mode's checkbox). Padding the
  first row instead moves the first line out from under its loading
  placeholder. The crumb row, a scroller itself, pads its own box and
  takes the padding back with a margin.
- **A floor stands on the pointer's media, never on a width line**
  (`@media (pointer: coarse)`, never `(max-width: …)`): a width line
  never fires where the tier is wide and the pointer is coarse (an 820
  touch sheet, a 1024 touch plane: the Attachments chip's verbs hit 24 by
  24 there) and fires where the pointer is fine (640 and below with a
  mouse); fix-narrow-tier-overflow moved that chip's floor onto the
  pointer. **An island verb is named through its props**: `title` and
  `'aria-label'` in `island-props` (the package's `IconButton` spreads its
  rest props onto its button; the wrapper carries no `:title` of its own —
  one tooltip). Before fix-narrow-tier-overflow no verb of the
  Attachments chip had a name: axe's `button-name` fired critical on every
  mount.
- Landmarks of one role carry distinct names (the shell's trail reads
  "Breadcrumb", the defect detail's location row "Defect location");
  a flat list's group toggle carries `aria-controls` naming the rows it
  shows, absent while none render, each row id's key part id-safe (the
  reserved key verbatim, any other key percent-encoded).
- Focus ring everywhere: the global 1px/2px outline (candidate D);
  rows and tabs inside scrollers use `.tor-ring-inset` (L14 — no
  component writes its own focus ring); a text input whose frame takes
  the focus colour uses `.tor-ring-framed`, so one ring shows
  (simplify-filter-field); a filled `tor-btn primary`
  never wears it (L37 — the halo is its ring).
- Status never by color alone; every chip/dot carries its label.
- Breakpoints **640** and **1023** only (L8). A pointer query (`(pointer: coarse)`, `(pointer: fine)`) is not a width line: L8 reads width alone.
- i18n and RTL are out of scope: English-only, LTR; primitives use
  logical properties where it costs nothing.

## Navigation and presentation: the three verbs

Every "open" is exactly one of **Navigate / Select / Layer** — decided
by what changes (another entity's home / an item within this page's
list / something on top of this page). The full contract — the URL
law, the presentation ladder (peek, inline, pane/sheet, dialog,
fullscreen, zen) with its per-rung table, Back/Esc semantics and zen
— lives in [the navigation chapter](styleguide/navigation.md); the
[key registry chapter](styleguide/keys.md) carries the §8.3 grammar.
The sections below are the floor's summary.

### The layer stack (S2's floor)

`ui/layers.ts` owns Esc, focus, the inert set and per-layer containers;
`composables/useLayerRouter.ts` binds it to the router through the
synchronous `history.state.position` delta guard (Back closes ONE
non-URL layer; Forward never intercepts a clean stack; a dirty layer
blocks pushes and traversals with its inline ask; a cancelled traversal
is replayed only through `replayBlockedTraversal()` — wait for settle,
then `router.go(delta)`, never a push). **No component handles Esc for
its own layer** (L15); no component builds its own dialog engine (L16)
or containment (L17 — `inert` only, Naive's trap off, popovers
teleported into their layer). **No guard registered before the layer
guard may await beyond a microtask** (the login door is the one
pre-existing, bounded exception). Every popover renders in its OWN
layer container (M3a amended) — a popover nested in a dialog is the
dialog's child, but its panel never teleports into the dialog's
container; a dirty layer survives `closeTransient()` (never silently
discarded), and Back asks a dirty layer first, exactly like Forward. Tab treats a pinned popover as the trigger's next sibling (fix-a11y-floors-and-popovers): Tab from the trigger enters the panel, Tab past the panel's last control continues after the trigger, Shift+Tab from its first control returns to the trigger, and focus leaving the popover closes it.

**Esc in a text field (the filter law, narrowed 2026-11-26).** The
stack's ONE exception holds only for a text entry that opted in with
`data-tor-esc-self` AND holds a value: `TorInput` clears itself,
`TorCodeEditor`'s text steps focus out — the stack leaves that first
Esc alone and the next one closes the layer. Every other target (a raw
`<input>`, a contenteditable without the opt-in, a button) passes Esc
to the stack at once: the old blanket exception assumed every filled
field clears itself, and none did, so Esc in any filled field of any
dialog did nothing. A raw filled field's Esc therefore closes the
layer (or asks a dirty one) — never put the attribute on an entry
that does not handle Esc. (The key registry's own hold for a filled
field — `ui/keys.ts` — is a different question, whether a mode EXIT
may fire from inside a field, and is unchanged.)

**The dirty guard is every layer's.** `TorDialog` and `TorSheet`
carry the same contract: `dirty()` makes Esc, the backdrop, the
sheet's `← Back` / ×, Back and Forward show the inline "Discard
changes?" ask. What a Discard does depends on what owes the close
(`dirtyAskReplayOwed`): a Back over a dirty URL-backed sheet or a
blocked Forward closes it through the replayed traversal (the owner
emits no close of its own); everything else closes through the owner.
