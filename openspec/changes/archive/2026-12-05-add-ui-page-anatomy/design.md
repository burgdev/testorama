# add-ui-page-anatomy: the design document

Design authority: the opus UX audit, the design consultant's six
rulings and the opus advisor's frame (the three records the proposal
names), read under the law (AGENTS.md rules 1 to 9, the
testorama-design skill, DESIGN.md, PRODUCT.md, `web/STYLEGUIDE.md`,
the design-system laws L1 to L25, the archived `zones.md`, the
allure-parity skill). This document decides; the lanes follow it. The
pixels were read for this spec from the sheets
`.review/sheets-ui-consistency-1/` (list-1 and list-2 at 1440 light
and 390 light, list-1 at 820 light, detail-1, detail-2, detail-3,
board-1, settings-1, settings-2, list-3, list-4, all at 1440 light)
and the cells the records cite.

## 0. Where the audit and the rulings differ, and the laws' numbers

**The rulings rule** (they are later and they read the dark and the
820 sheets). The places this design follows them against the audit,
once:

| Subject | The audit | The rulings (followed here) |
|---|---|---|
| `TorListRow` | a row anatomy "status · id · title · meta · counts · actions" | a SLOT container with no fixed order; the defect row's id-first, title-second order is the owner's (`RegistryRow.vue`, "OWNER RULING 2") |
| the narrow line | 820 (and `<820` in the header contract) | 1023: L8 and the token lint allow 640 and 1023 only, and the owner's D2 made 1023 the line where shell and panes change posture together |
| the narrow form of rows | "at 390 it is the card form" | the hairline two-line row (as Cases at 390), not a bordered card; the Cards view (`TestRunCard`) is unaffected |
| the Board | the title above the tabs (the `nav` slot) | the tabs stay ABOVE the title (the strip is the section's navigation and stays mounted across board switches); three things in order (design 1) |
| lane E | the report among the workspace lanes | thin and last: four swaps gated on pixel equality, or E drops out |
| lane B | the UI work | begins with the Go `title` field (a sub-zone), so B lands the one bar directly |
| D10 | `TorPaneHeader` with the back slot and the mode as tabs, the `CompareFilterBar` named among the filters | the same header, and the `CompareFilterBar` is NOT a `TorFilter` grammar (it filters pairs by transition): kept, not unified |
| D11 | headers plus the row grammar and the save model | F does the headers and, by the spec review's ruling, Storage's and Space's bodies (design 1); the row-grammar re-skin stays cut and deferred as it was (design 10); the save model is RULED autosave (the owner's "Autosave", 2026-12-02: Settings saves as Preferences does, every change persisting at once, no pending state, no Save button over a section's standing settings while a form opened by an explicit act that commits one entity whole keeps its labelled commit; design 10) and built by lane F's letter, task 4.F |
| D9 | Milestones, Storage, Space | kept for all three |
| the laws | L21 to L30 | plus one for ruling 4 (the status word) |
| the defect filter's words | the rulings fold the bare words into `title~=`, which under today's `filterRows` (`DefectsView.vue:295` to `:297`) removes every suggestion and mute row under any non-empty filter | the words keep the client text pass over suggestions and mutes; only a term on a field other than `title` removes those kinds (the opus review of record, item 1: design 5's placeholder row, the web-ui-defects delta, task 2.B). The pass reads the committed `title~=` chips' values, never the raw text: the bar's `rawGrammar` (`TorFilter.vue:1083`) maps a bare word to a real `title~=` chip before the host sees it, so the rule is the term's field, not the word's origin (the opus re-review 6, F1: a letter on bare words alone would have hidden the suggestions and mutes again). Each word is its own term on the client too: the old pass matched the whole string as one phrase (`DefectsView.vue:285`), and one bar means one law for its words |
| the compare shell's letter | the main spec reads "ONE shell SHALL renders" (`openspec/specs/web-ui-compare/spec.md:222`) | the delta's MODIFIED block carries "ONE shell SHALL render", which the archive writes over the main spec (the review's nit) |

**The laws' numbers.** The records number the new laws L21 to L31.
L21 to L25 are TAKEN in `web/tests/designLaw/laws.ts` (L21 the
muted-on-fill law, L22 the text-opacity ban, L23 the var() hex-fallback
ban, L24 the one icon path, L25 the icon ladder), and `laws.ts`
records the precedent for exactly this case: the icon laws were
drafted L21 and L22 before the audit's second cluster took those ids,
and "the laws are the same, the numbers are the next free ones so no
ratchet record moves". So the anatomy's laws are **L26 to L36**:

| Record | Landed | Law |
|---|---|---|
| L21 | L26 | one header per migrated routed view |
| L22 | L27 | no hand page-title rule outside `ui/` |
| L23 | L28 | a `TorFilter` sits inside `TorFilterBar` |
| L24 | L29 | at most one `TorFilter` per `TorFilterBar` |
| L25 | L30 | list rows are `TorListRow` |
| L26 | L31 | a `TorDetailHeader` passes its entity id |
| L27 | L32 | section headings are `TorSection` |
| L28 | L33 | at most one `TorToolbarMore` per header |
| L29 | L34 | the count line comes from the header's `count` prop |
| L30 | L35 | one `TorEmptyState` per pane, no prose empty paragraphs |
| L31 (added) | L36 | the status word's case |
| the first landing's rulings | the spec left eight props open and lane P's step 1 filled them | ruled by the master at P1's first landing (design 2's closing paragraph; the three requirements' bodies), the opus reviews to confirm before the step lands |

No `known/<slice>.json` record moves: the new laws take no known
entries at all (design 3).

## 1. The anatomy (DESIGN.md gains this as its "Page anatomy" section)

The page anatomy is the written answer to "the same": four
archetypes, each a fixed set of `ui/` primitives in a fixed order, so
that parity is a checklist on screenshots. The tokens are DESIGN.md's;
the primitives are T2 under `web/src/components/ui/`; which surface is
which archetype is the table at the end.

**List (full page).** `TorPageHeader` (h1 `--tor-text-xl`/600/
`--tor-tracking-tight`; the count "n noun" in `--tor-text-sm`
secondary; the primary action in the accent at the right, then
`TorToolbarMore`; the actions wrap under the title below 1024) →
`TorFilterBar` (the search row 32px, `--tor-filter-gap`; search →
quick → status) → the body (a table at 1024 and up, `TorListRow`
two-line rows below 1024; never a sideways-scrolled table; a
virtualized table keeps its window below 1024: the same `useVirtualList`
drives a `<ul>` of two-line rows with the tier's height as its
`estimate`, design 2) → `TorNewItemsPill` (top) and `TorLoadMore`
(bottom). States: `TorSkeleton` rows, `TorEmptyState` (one per page;
the count line stays and reads "0 noun"), `TorErrorState`. Master:
Test runs. Members: Milestones, Projects, Dashboards-manage, the
dashboards landing when a project has no board (the zero-row List
whose empty state is the create flow, design 9), Storage, Space.
Storage's and Space's BODIES are List bodies too (the spec
review's ruling, item 5): Storage's per-project table (`<tr v-for>`
in a card, `StorageView.vue:312`, today with a sticky first column
and a scroll fade) renders as `TorListRow as="tr"` at 1024 and up and
as the two-line form below 1024, its sticky column and fade retired
as for any List table (R-U6 forbids the sideways-scrolled table on
every List); Space's member list (`<li v-for class="member">`,
`SpaceView.vue:228`) renders as `TorListRow`. So L30 and R-U6 hold
for both with no exemption, and lane F migrates them (the files are
already F's). Chosen over "Storage and Space leave the List
membership for the body laws" because an exemption per view is one
more list to keep honest, and the sticky table at 390 is the very
drift R-U6 retires.

**Workspace (split).** Left pane: `TorPaneHeader` level 1 in TWO
rows (the top row: the back link or the Overview verb, the live dot,
⤢ and ⋮ in `actions`; the title row beneath: the page h1 at
`--tor-text-md`/600 with its count) → `TorFilterBar` (Cases' Group by
control rides `quick` and its "Show hidden" toggle the top row:
design 2) → the `TorListRow` tree or list (two-line at every tier,
the host's line form: design 2). `TorSplitDivider`.
Right pane: `TorPaneHeader` level 2 (an h2 at the same rule, never
larger than level 1, never repeating the left pane's title or count)
→ the detail. Below 1024 the right pane is a `TorSheet`; it never
stacks into the list's scroll. In the compare modes the level-1 header
leads the split (the back slot, the title "Compare", the mode switch
as tabs; the base trigger, Swap and the presentation switch in the
actions slot) and the left pane is the mode's rail. Master: the
report's left pane (the parity oracle). Members: Cases, Defects, the
compare modes (history, matrix, defect; the run-pair compare).

**Detail.** `TorDetailHeader` (the back link "‹ <Parent page name>"
(the plural for an entity list: "‹ Test runs", "‹ Test cases"; the
page's own name otherwise: "‹ Run report"); h1 xl, or h2 md when it
sits in a pane; `TorEntityId` with the full id in
`title` (rule 7); `TorStatusChip` compact inline after the title;
`TorMetaLine`; actions = one primary and `TorToolbarMore`) → tabs
(the count badge after the label) → `TorSection` blocks (sentence-case
heading, count, aside action; a card only where the section is a
unit). Master: case detail, once D6 and D7 are paid. Members: defect
detail (in the registry's right pane), case metrics.

**Board.** The tab strip (`DashboardTabs`) stays mounted above
everything, as any navigation sits above content: a per-board h1
above a persistent strip would duplicate the active tab's label.
Then `TorPageHeader` (the board's name; "Shared with project" as the
meta; "n widgets · updated …" as the count/meta; NOTHING ELSE: the
header carries the title, the meta and the count only, with no
`actions` slot, because the ONE primary Edit stays the strip's (the
delta's scenario "One Edit button, in the strip", the consultant's
"Keep "More" and Edit where it is", task 3.C; the opus review of
record, item 2); NO `TorToolbarMore` of its own: the strip's
active-tab menu covers every verb the title-row menu had) →
`TorFilterBar` (the
`DashboardFilterBar`, which carries the view's `TorFilter`, inside it
as the search row; Group by at the search row's right end: the bar is
one row (the delta's letter; the board has no quick row of its own)
→ the widget grid
(one card frame, radius 10). Master: the board (the only one). The
order of the work is design 6's lane C.

**Settings.** `TorPageHeader` carries the PAGE name ("Settings",
"Preferences"); the scope switch (Settings only) sits under it; then
the sub-nav (its group labels wear the muted caps form today, by size
and tracking, as hand copies of it: Preferences' rail through its own
`.rail-eyebrow` rule, `PreferencesView.vue:178`, which F moves onto
the licensed `.tor-eyebrow` (item 3 of the re-review); Settings'
`.nav-group`, `SettingsView.vue:390` and `:412` with its rule at
`:861`, passes L32 by its form and STAYS, no task moves it (the fourth
review, item 2: `.tor-eyebrow` is worn today only by `App.vue:1338`
and the styleguide)) and the topic column. The TOPIC's heading is a `TorPaneHeader` level 2 (an h2
at `--tor-text-md`/600, the contract design 2 already has): today it
is an h1 xl (`.topic-header h1`, `PreferencesView.vue:130`) or an h2
(`GlobalSettingsSection.vue:120`), visibly above the row-group labels
on settings-1 and settings-2, and a `TorSection` h3 at sm/600 would
flatten it to their size (the spec review, item 5). The ladder on both
pages is then page h1 xl, topic h2 md, section h3 sm. The
SUB-sections inside a topic are `TorSection`: Settings' h3s as they
are, and Preferences' row-group headings (today `h2` at md/600,
`preferences/{Appearance,ConnectionData,Defaults}Section.vue:119`) by
a heading swap only (the element and its rule; the rows keep their
grammar and spacing). The row grammar (label + hint on the left,
control on the right, a rule between rows) is Preferences' and is NOT
re-skinned onto Settings in this change. The save model is ruled, not
deferred: Settings autosaves (the owner's "Autosave", 2026-12-02;
design 10; task 4.F).
Master: Preferences for the row grammar, Settings for the header
placement.

| Surface | Archetype |
|---|---|
| Test runs (`testruns`), Milestones, Projects (`dashboard`, `DashboardView.vue`), Dashboards-manage, the dashboards landing with no boards (`dashboards`, `DashboardsLanding.vue`), Storage, Space | List |
| The report (`testrun-report`), Cases (`cases`), Defects (`defects`, `defect-detail`), compare (`testrun-compare`, `compare-mode`, `compare-results`, `compare-entry`) | Workspace |
| Case detail (`case-detail`, full page), defect detail (the registry's right pane), case metrics (`case-metrics`) | Detail |
| The board (`board`), board edit (`board-edit`) | Board |
| Settings (`settings`), Preferences (`preferences`) | Settings |

The report is a Workspace member for its pane head and filter bar
only; its internals keep Allure parity (section 9).

## 2. The primitives' contracts (zone P; T2, the `Tor` prefix, scoped `tor-<name>-*`)

Every primitive: `ui/` imports only (`vue`, `naive-ui`, `RouterLink`
and `RouteLocationRaw` from `vue-router`, `@/lib/*`, `@/styles/*`,
`@/components/ui/*`: L5); tokens only, no raw value (the token lint,
`fontSizeLint`); the global focus ring (L14); the motion tokens and
reduced motion (L10 to L12); the breakpoints 640 and 1023 only (L8);
a `/_styleguide` section and a chapter (L9); a component test under
`web/tests/ui/` with the styleguide's fixtures; both themes in the
visual suite. The extraction threshold (three uses) is met by the
audit's parity matrix for every one of the six.

**`TorPageHeader`** (List, Board, Settings).

| | |
|---|---|
| props | `title: string`; `count?: { n: number; noun: string }` (renders "n noun" through ONE pluralize helper, `pluralize(n, noun)` in `web/src/lib/plural.ts`, new in P (`ui/` may import only `@/lib/*`, L5, and no helper exists today: every surface pluralizes inline): "7 test runs", "1 milestone", "0 test runs"); `meta?: MetaLineItem[]` (a `TorMetaLine` pass-through); `level: 1 \| 2 = 1` (h1 by default; Lists, the Board and Settings render 1) |
| slots | `nav` (above the title: the Board's tab strip); `actions` (the primary action first, then `TorToolbarMore`; right-aligned; wraps under the title below 1024); `description` (one line, ellipsized; the rest behind a `?` `TorPopover`) |
| owns | the h1 rule `--tor-text-xl`/600/`--tor-tracking-tight`; the count in `--tor-text-sm` on `--color-text-secondary` with `.tor-nums`; the spacing below the header (one spacing token from the ladder, named in the chapter) |
| renders | a `<header>` with exactly one h1; no `TorToolbarMore` of its own (the slot brings it) |

**`TorPaneHeader`** (the Workspace variant; also the Settings family's
topic heading at level 2, design 1).

| | |
|---|---|
| props | `title: string`; `level: 1 \| 2` (1 the left pane, the page h1; 2 the right pane, an h2); `count?: { n, noun }` (level 2 never repeats level 1's count); `back?: { label: string; to: RouteLocationRaw }` (a `RouterLink` reading "‹ label", the compare modes' "‹ Run report"); `live?: boolean` (the one `TorLiveDot`) |
| slots | `nav` (the top row's LEFT, after the `back` link: the surface's own verb, a button and not a route; the report's and Cases' Overview button, `TestRunReportView.vue:3292`, `CasesView.vue:891`); `actions` (the top row's RIGHT, after the live dot: ⤢ or zen, the help trigger, the mode tabs, the base trigger, Swap, the presentation switch, the Show hidden toggle, then at most one `TorToolbarMore`, L33) |
| rows | AT LEVEL 1 THE HEADER IS TWO ROWS, the master's (`TestRunReportView.vue:3265`'s `rp-headrow` over `:3414`'s `rp-titleblock`; Cases' `CasesView.vue:884`'s `headrow` over its `titleblock` at `:1000`): the TOP row holds `back` and `nav` at the left, a spacer, the one `TorLiveDot` and `actions` at the right; the TITLE row beneath holds the h1 with its `count` and meta. An empty `nav` renders nothing. At level 2 the header is the one title row (an empty top row renders nothing). WHERE CASES' TWO CONTROLS GO: "Flat" is the Group by control (Flat, By package), so it LEAVES the pane head for the `TorFilterBar`'s `quick` slot at every tier, reading "Group by: Flat" or "Group by: By package" (design 5; the Board's Group by sits there too, design 1); "Show hidden" is the toggle (design 5: sentence case, one `aria-pressed` shape), so it stays on the TOP row in `actions` beside the live dot at the wide tiers (today's `CasesView.vue:977`) and is the one item of the top row's `TorToolbarMore` at the compact tier (today's `toolbarMore`, `:767`). Chosen over the `quick` slot for the toggle because the List master keeps its own "Show hidden" in the header's toolbar (task 2.A1) and a role-gated toggle at the end of a sideways-scrolling quick row would be the one control a phone hides. DEFECTS ADOPTS THE TWO ROWS (task 2.B): `RegistryLane.vue:748`'s one-row `rl-headrow` (h1, spacer, live dot, zen, help, ⋯) becomes the top row (the live dot, zen, help and the one `TorToolbarMore`, leading with nothing: Defects has no back link and no Overview verb today and gains none) over the title row ("Defects", the count "4 defects · 2 open · 2 suggested"), so the h1 sits at the master's y and glance question 1 passes across the three Workspaces. The compare modes fill the same two rows (the back link and `actions` on the top row, the h1 and its count on the title row; the opus review of record, item 4) |
| owns | `--tor-text-md`/600/1.3 (the fix-one-shell D3 ruling) on both levels; the level-2 rule is the same size, never larger |

**`TorDetailHeader`** (Detail).

| | |
|---|---|
| props | `title: string`; `id?: string` with `kind?: EntityKind` (renders a `TorEntityId` `variant="chip"` with the full id in `title`: rule 7; when `id` is absent the header renders no id, and L31 decides whether that is lawful); `status?: { key: TorStatusKey }` (a compact `TorStatusChip` inline after the title, the lowercase palette word: L36); `back?: { label, to }` ("‹ Test cases", "‹ Defects"); `level: 1 \| 2 = 1` (2 in a pane: the defect detail's R10 law) |
| slots | `meta` (a `TorMetaLine`), `actions` (one primary, then `TorToolbarMore`), `tabs` (the tab strip with the count badge after the label) |
| owns | xl/600/tight at level 1, md/600 at level 2; the inline chip's gap |

**`TorFilterBar`** (List and Workspace).

| | |
|---|---|
| slots | `search` (EXACTLY one `TorFilter`: L29); `quick` (the quick chips: `TorFilterQuickChips` or the surface's quick row); `status` (`TorStatusCounts`) |
| owns | the search row at `--tor-control-h` 32 with `--tor-filter-gap`; the order search → quick → status (the report's `rp-controls` order); an empty slot renders no row; below 1024 the rows wrap per the filter geometry (`--tor-filter-line`) |
| renders | a `<div role="search">` around the search row; the quick and status rows as siblings under it |

**`TorListRow`** (List, Workspace; a slot container, no fixed order,
no fixed line form).

| | |
|---|---|
| slots | `status`, `id`, `title`, `meta`, `counts`, `actions`: the HOST decides the order AND the line form, assigning each slot to line 1 or line 2 (the chapter names the binding: a `line` mark on the slot's content, fixed by P and shown in the styleguide); a row of one line or of two is the host's choice at every tier. The Workspace rows are two-line at every tier by their own assignment: the defect row puts `id` first and `title` on line 2; the case row puts `status`, the index and `title` on line 1 and `meta` (the `fn:` line) with the counts on line 2 |
| props | `selected?: boolean` (the shared `.tor-row-on` band and the 2px inset accent in `--tor-row-accent`: the test-selection law); `href?: RouteLocationRaw` (the row is the link; ids inside are `action="none"`); `dense?: boolean`; `as: 'li' \| 'tr' = 'li'` (`as="tr"` renders the slots as `td` cells, so a table keeps its `<tr>` semantics while the cells are the same slots: L30; it is the List tables' one-line row at 1024 and up, and below 1024 a List table's body becomes the two-line `as="li"` form: the tier switch below) |
| owns | BOTH HEIGHTS, stated in the chapter: (1) the ONE-LINE height, `--tor-row-height`, for `as="tr"` in a List table at 1024 and up: 34px at the root (`tokens.css:125`; 32px inside `.tor-type-v1`, the report's pre-bump scale, `:460`; dense reads the compact height token, if the ladder has one, else the same height), with Test runs' table passing 35 today, the token plus the hairline (`TestRunTable.vue:191`); (2) the TWO-LINE heights: the primitive's own two-line form is the Cases row's geometry, `min-height` 36px with a measured pitch of 38px (`CasesView.vue:1910`, `:402`, `:406`'s `estimate`), so Test runs' and Milestones' narrow tier are "the same two-line rows Test cases uses" (confirmation 6); a Workspace host whose two lines are taller is taller through a primitive-owned two-line variant that the chapter names, and never by a `min-height` of its own: L30's CSS arm forbids redeclaring `--tor-row-height` and declaring `.tor-row-on` outside `ui/`, anywhere in the reach (the arm is reach-wide; only the structural arm reads the row files), and the defect row's two `min-height` rules move onto the variant with task 2.B's grep as their gate. The defect row reads 52px above 640 and 44px at 640 and below today (`RegistryRow.vue:577`, `:880`; the 44px is the owner's ask 9), its id-chip line over its title line. THE TIER SWITCH IS THE LIST TABLES' ONLY: below 1024 a List table's body renders as the two-line form (status, title and meta on the first line, counts and chips on the second; hairline separators, `--color-border-subtle`; no horizontal scroll), and a Workspace row never switches, its line form being its host's. The meta and id slots read `--tor-text-min` (the content floor). Both are stated so a virtualized host passes the tier's value as `useVirtualList`'s `estimate` and the measured rows replace it: Test runs' table keeps its window below 1024 (the same `useVirtualList` drives a `<ul>` of two-line rows from a second call with the narrow tier's `estimate`, the tier's body mounted alone so the two measurement caches never mix; `lib/virtualList.ts` is untouched; 2.A1). Ruled against "below 1024 the list is not virtualized" because the fetch-all window is `add-web-scale`'s reason and a phone has the smallest DOM budget |
| renders | hover = background only, no zebra; a11y: the row's accessible name separates its parts (the registry's treeitem law) |

**`TorSection`** (Detail; Settings: the sub-sections inside a topic).

| | |
|---|---|
| props | `title: string` (sentence case); `count?: number \| { n, noun }` (a muted `.tor-nums` badge after the label, the tabs' grammar; `0` renders nothing, which retires the stray "0" of D14); `card?: boolean = false` (a card frame only where the section is a unit) |
| slots | `aside` (the action), default (the body) |
| owns | ONE heading case: an h3 at `--tor-text-sm`/600, sentence case, never uppercased in the source; the rule between sections |

THE FIRST LANDING'S RULINGS (lane P's step 1, 2026-11-30). The spec left
eight props open and the lane filled them; the master rules each here,
and the opus UI review and code review confirm before the step lands.
(1) `TorPaneHeader` takes `meta`: its rows text and task 2.B read count
and meta, the props table alone omitted it. (2) Its `level` is REQUIRED:
a pane header has no natural level. (3) At level 2 a set live dot sits
in the title row, one row staying one. (4) `TorFilterBar` takes `label`,
the `role="search"` landmark's name. (5) In development the bar echoes
L29 by counting the filter roots in its search slot and warns naming the
law. (6) `TorListRow`'s line mark is the `lines` recipe, one or two
arrays of slot names in visual order, a slot left out following on line
1. (7) The row carries `variant="tall"` (the defect row's 52px and 44px
at 640 and below, the chapter's variant, re-review 6's item), `separated`
(the narrow List hairline), and under `as="tr"` a default slot for a
table whose columns exceed the six names (Test runs' seven). (8)
`MetaLineItem` is exported from `TorPageHeader.vue` (L5 reads only
`ui/`). A ninth reading is ledgered, not ruled: `TorStatusKey`
(`TorStatusCount.vue:37`) lacks `unstable` and `no-results`, which a run
detail's verdict can be.

THE SECOND STEP'S RULINGS (lane P's step 2, the laws, 2026-11-30). The
lane built the eleven scans red-first and met eight places the spec left
open; the master rules each here, and the opus code review confirms
before the step lands. (F1) `KEPT_FILES` gains
`web/src/components/filter/TorFilter.vue`: NotFoundView's zone is S6b
today, so `filter/**` is its reach, and the primitive renders itself; the
`ui/` exception's own reason applies. (F2) `L28_LICENSED_FILES` holds a
third, PENDING entry, `DashboardFilterBar.vue:429`, until lane C's wrapper
wraps it; lane C removes it in that commit (task 3.C's letter), and
the fix round's check keeps the bridge honest: a licensed file whose
PENDING entry remains must still hold a loose `TorFilter`, so the day
lane C wraps it the check goes red and names the entry (F-3; its
check reads the licensed file's content under a synthetic path no
licence names, `web/src/__licence_lifted__/`, a test-internal device
that never touches a real file, ruled in by the master at the fix
round). (F3)
`TorStatusChip` reads whatever it receives as the palette's key, a
capitalized word lowercased, an unknown status keeping its raw string:
ruled into the step as the primitives zone's own file, L36's component
test demanding it; the fill class and `data-status` follow the same
key, TESTED since the code review's fix round (F-1: the reviewer's
mutant `:class="status"` had passed every spec). (F4) L26's
"TorResourceState alone" is read strictly: nothing outside the state's
wrapper chain, one at a time; under a bare count three views would pass
today on an error-branch state, and they do not. (F5, AMENDED by the
opus code review of record, which objected to the rule as built)
`missingSince` passes a RENAME only when the gone path's file is gone
too: one path gone, one added and the gone path's file absent. A gone
path whose file still exists beside one added is a swap, named, never
a rename; the first build read any swap as a rename, and the reviewer
proved a dropped view passing beside an added one (the step's fix
round, F-2).
(F7) The design's L27 count of 21 is the twenty the gate finds plus the
licensed `.focus-title`. (F8) `reachOf` reports a listed view with no
zones block, and a `rows` path outside its reach, as gate failures.

THE THIRD STEP'S RULINGS (lane P's step 3, D1, 2026-11-30). The lane
made the three edits atomically and met four places beyond them; the
master rules each here, and the opus UI review and code review confirm
before the step lands. (1) `torFilterSavedPatch.spec.ts` is DELETED with
the shell's filter it mounted; its two laws, the coalescer's, are
re-pinned by name in the new `runsFilterBar.spec.ts`. (2)
`sidebarChrome.spec.ts`'s test that pinned the compact `.torf` rule
(`:233` to `:254`) is retargeted to pin its absence; the file's two
annotated rows, lane U's of fix-web-red-set, are untouched, and lane U
is told so in its task. (3) The two new specs, `runsFilterBar.spec.ts`
and the journey `ds-runs-filter.e2e.ts`, pass to A1 with the view.
(4) Two stale comments in `TestRunsView.vue` (`:96`, `:453`) still name
the top-bar filter: A1's, with the rest of the file. Ledgered, not ruled:
`TorFilter.vue`'s immediate annotation watcher runs before `loadSaved()`
resolves, so a `?filter=&saved=` deep link costs two extra replaces at
load, the end state right (the primitive's owner); the keyViews
baselines drift with the seed and the stamp on every run; the runs
baselines moved three percent with the relocation and are refreshed
with their diffs.


## 3. The laws (L26 to L36) and `MIGRATED_VIEWS`

**The mechanism.** The laws L26 to L36 are keyed to a list that only
grows, so the violator lists stay EMPTY (AGENTS.md rule 9: the ratchet
lists are empty and stay empty) and no view is ever listed as a
violator. The gate as it exists iterates `LAW_IDS` in a shrink-only
loop (`designSystemLaw.spec.ts:337`: corpus-wide violations against
the `known/<slice>.json` lists, summed waivers at `:366`) and its
SEED mode writes the violators into those lists; the anatomy laws are
therefore wired in BESIDE that loop, never into it (the spec review,
item 2):

- `web/tests/designLaw/migratedViews.ts` exports `MIGRATED_VIEWS:
  readonly { path: string; rows: readonly string[] }[]` (repo-relative
  paths of routed view files on the anatomy, each entry with `rows`,
  the files that render its list rows: L30's structural arm reads
  them and no other law does), `ANATOMY_EXEMPT: readonly { path: string; reason: string
  }[]` (the deliberate non-pages, design 9) and `KEPT_FILES: readonly
  { path: string; reason: string }[]`: the files inside a zone that no
  anatomy law reads, each with its reason. `KEPT_FILES` names the
  Allure parity internals by file (`web/src/components/report/`
  `{TreeNodeRow,StepRows,ComposedResultDetail,AttachmentChip,ResultErrorBlock,TracebackView,TagLabelPopup,ReportViewer,ReportDetailBody,StatusDonut,PaneTabStrip,RunSwitcher,ResultsTreeSidebar,RunGlobalsFold,LangIcon,HistoryKeyPicker,DescriptionSection,MetadataSection,CompareSection}.vue`:
  the awesome report's own anatomy, AGENTS.md rule 6), the report's
  `ResultDefectsTab.vue` (its tab-internal `TorFilter` at `:349`) and
  `RunOverviewView.vue` (its `.ov-title` overview title, an h2 at xl:
  E's named swaps in both files are tasks, not law findings), and the
  ruling's keep `web/src/components/defects/compare/CompareFilterBar.vue`
  (design 9). A lane adds its views to `MIGRATED_VIEWS` in the SAME
  commit that puts them on the anatomy.
- `laws.ts` exports `ANATOMY_LAW_IDS` (L26 to L36) beside `LAW_IDS`,
  and `LAW_IDS` stays L1 to L25: the ratchet loop never iterates the
  anatomy laws, so no unmigrated view turns the gate red on day one
  and no `known/<slice>.json` is ever written for them. A separate
  `describe` ("the anatomy laws, scoped to the migrated views") builds
  the reach corpus, `reachOf(MIGRATED_VIEWS, zones.md)` minus
  `KEPT_FILES`, and asserts zero violations per law: a migrated view
  that violates fails naming the file and the law, with no list to
  land on. SEED skips them (it writes nothing for L26 to L36).
- The reach of a law: a migrated view's own file plus every
  `web/src/components/**` file its zone's block in `zones.md` names
  (`ui/` excepted: the primitives are the law's source), minus
  `KEPT_FILES`. A zone's component files are scanned once any view of
  that zone is migrated. A file outside the reach (another zone's, or
  a kept file) is never scanned by this view's migration, so no lane
  is failed by a neighbour's file or by the parity oracle.
- No waivers: the anatomy block asserts `waivedCountOf(law, reach) ===
  0` for every law of `ANATOMY_LAW_IDS`. The house waiver
  (`design-law-ok L<n>: <reason>`) is summed from per-slice records,
  which these laws forbid, so a `design-law-ok L28` comment fails by
  construction.
- The list only grows, by a NAMED mechanism (a unit test cannot see
  history by itself). The BASE is the branch the lanes land on: `@{u}`
  when set, else the constant `origin/design-testorama-allure-architecture`;
  never `origin/main`, which sits at the Initial commit (`a1ec62be`,
  1450 commits behind this branch when the spec was written), a base
  where `migratedViews.ts`, `designLaw/` and `zones.md` do not exist,
  so a read there throws and the check would print skipped for the
  change's whole life (the re-review, item 1). The reason is recorded
  beside the constant. Two reads, one comparison: the base text by one
  `git show <base>:web/tests/designLaw/migratedViews.ts` through its
  own injectable reader (`trackedPlusS2Untracked()` is a
  module-private `execFileSync` with its cwd hard-wired to the repo,
  and is not reused), and the comparison as a pure exported function,
  `missingSince(baseText, workingText)` in `web/tests/designLaw/scan.ts`:
  both texts parsed as the list, returning the base paths the working
  list lacks. P unit-tests it with injected lists (a shrunk list names
  the path; a grown, an equal and a renamed list return nothing). The
  gate prints skipped, NEVER green, where the base cannot be read (a
  shallow clone or the `git archive` of task 6) or the list is absent
  at the base (P's own gate: its base predates the file), and the
  closeout equality below still holds. A rename is a removal and an
  addition in one commit, with its reason in the message (the
  addition may land first). The real-base oracle runs FIRST in lane
  A1's gate (task 2.A1: the first lane whose base holds the list).
  Chosen over dropping the pre-closeout check because a removal would
  otherwise surface only at task 5, as a missing view.
- The closeout block pins that no `known/<slice>.json` carries an
  entry for L26 to L36 (the lists are empty and stay empty), and
  asserts the `MIGRATED_VIEWS` paths plus the `ANATOMY_EXEMPT` paths
  equal the set of PAGE VIEWS: every `web/src/views/*.vue` file plus every
  routed component outside `views/`, DERIVED from
  `web/src/router/routes.ts` (its `import(...)` paths matching
  `@/(?!views)`: today `components/dashboards/BoardWidgetView.vue`),
  so a new routed non-view cannot escape both lists; each in exactly
  one list. (The set is a directory listing plus the routes' imports,
  not the routes alone: `CompareResultsView.vue` is a view file the
  compare front door renders as its page body without a route of its
  own, and it must be covered like any other.) Until task 5 this
  assertion is the change's open task, printed as the list of the
  views still missing; it is never a ratchet.
- Every law has a two-sided fixture test in
  `designSystemLaw.fixtures.spec.ts` (a planted violation fails, a
  look-alike passes), proven in node before it gates anyone, the way
  L2's grammar was. P writes the scan grammars; the fixtures pin their
  reach and their licensed sets; a grammar that over- or under-matches
  is a P defect. The licensed sites BY FILE are L27's one
  (`DashboardRuntime.vue`'s `.focus-title`), L28's two pickers, L32's
  seven (the four compare label files, the two `.origin-chip` files
  and the report's view file) and L36's plane chip; the scoped reach
  is L30's `rows`, which L35's file prong shares.
- Red first: each law's oracle is a planted violation in a SCRATCH
  COPY (never the tree) that must turn `designSystemLaw.spec.ts` red,
  recorded, before the law is accepted.

**The laws** (the requirement text is in `specs/design-system/spec.md`;
here the scan's shape):

| Law | The law | The scan's shape (P fixes the grammar) |
|---|---|---|
| L26 | every migrated routed view renders exactly one of `TorPageHeader`, `TorPaneHeader level 1`, `TorDetailHeader level 1`, `TorResourceState` as its page header | a count of the header tags at level 1 over the REACH (the view file AND its zone's components, minus `KEPT_FILES`): `TorPageHeader`; `TorPaneHeader` and `TorDetailHeader` without `level="2"` or `:level="2"`; exactly one, or none when `TorResourceState` is the view's one page header; anything else is the violation. The h1s of Defects and the compare modes live in `RegistryLane.vue:751` and `CompareShell.vue:202`, so a count over the view file alone reads 0 today and after the migration (the spec review, item 3) |
| L27 | no `font-size: var(--tor-text-(xl\|md))` together with `font-weight: 600` on an `h1` selector or a title-named class (`.title*`, and `.*-title`: `.ov-title`, `.rl-title`, `.csh-title`, `.cv-title`) outside `ui/` | the CSS block reader (L21's) on the reach's style blocks. The bare `h2` is NOT in the grammar: Preferences' row-group headings are `h2` at md/600 (`preferences/{Appearance,ConnectionData,Defaults}Section.vue:119`) and the report's `.ov-title` (`RunOverviewView.vue:423`) is a kept file; the title-named classes catch the ten `.title` hand copies, `.topic-header h1`, `DashboardsLanding.vue:160`'s `.empty-title` (the zero-board landing's h1, the eleventh hand copy: retired by C's migration of the landing, task 3.C, design 9), the report's own `.rp-title` (`TestRunReportView.vue:5249`, md/600, the pane head's h1: retired by E's first swap) and CaseOverview's `.ov-title` at xl (D2, A2's red-first oracle). The `.*-title` arm also matches three NON-PAGE titles, each named (the re-review, item 4): `PreferencesView.vue:169`'s `.rail-title` (md/600, the rail's copy of the page name: RETIRED by F, the h1 names the page and a second "Preferences" is the duplicate the anatomy removes), `MetricHistoryPanel.vue:533`'s `.plot-title` (an h3 at md/600: C moves it onto `TorSection`, task 3.C) and `components/dashboards/DashboardRuntime.vue:410`'s `.focus-title` (the single-widget focus mode's own title, a widget's name: LICENSED by file in the fixture, because the rule is right for it and it is no page's title). THE INVENTORY, twenty-one rules in the reach by the fourth review's grep, sixteen named above and five more the `.*-title` arm catches at md/600, each retired by a NAMED header swap: B `RegistryLane.vue:1773`'s `.rl-title` (the registry's pane head, onto `TorPaneHeader` level 1: 2.B); A2 `CasesView.vue:1610`'s `.title` (the pane head, onto `TorPaneHeader` level 1: 3.A2) and `CaseMetricsView.vue:115`'s `.cm-title` (with its kicker: 3.A2); D `CompareShell.vue:358`'s `.csh-title` and `TestRunCompareView.vue:1159`'s `.cv-title` (onto `TorPaneHeader` level 1: 4.D). By lane: A1 `TestRunsView.vue:1332`; A1b `MilestonesView.vue:355`; A2 four in all: the three above plus `CaseDetailView.vue:861`; B the one; C `DashboardBoardView.vue:712`, `DashboardView.vue:753`, `DashboardsManage.vue:384`, `DashboardsLanding.vue:160`, `.plot-title` and the licensed `.focus-title`; D the two; F `SettingsView.vue:786`, `StorageView.vue:373`, `SpaceView.vue:291`, `.topic-header h1` and `.rail-title`; E `.rp-title`. Each lane's red-first oracle for L27 is its task's (2.B, 3.A2, 3.C, 4.D, 4.E added by the fourth review: B, C, D and E had L27 findings and no oracle) |
| L28 | a `TorFilter` in a migrated view's reach sits inside a `TorFilterBar` | the template tag-stack walk (L21's template arm): a `<TorFilter` with no `<TorFilterBar` ancestor. The licensed sites, by file: `components/dashboards/DashboardSettingsPanel.vue:151` and `WidgetConfigPanel.vue:186` (the edit surface's pickers, design 9); `App.vue` is no exception (P removes its filter); `CompareFilterBar.vue` and `ResultDefectsTab.vue` are kept files |
| L29 | at most one `TorFilter` per `TorFilterBar` | the same walk, a count per bar |
| L30 | list rows in the reach are `TorListRow` (any `as`); a hand row root is the violation, and no file outside `ui/` redeclares `--tor-row-height` or declares `.tor-row-on`, anywhere in the reach (the CSS arm), and no host file sets its rows' height by a rule of its own (the defect row's two `min-height` rules move onto the primitive's variant, task 2.B's grep their gate) | STRUCTURAL, because today's hand rows share no class. THE INVENTORY, thirteen native row tags in the nine rows files by the fourth review's grep, every one a named task's: A1 `TestRunTable.vue:439`'s window `<tr class="row">` and `:394`'s group `<tr class="grow">`, and `runs/TestRunGroupedList.vue:254`'s `<tr>` per visible row (all onto `TorListRow as="tr"`, the group row dense with the group as its title: 2.A1); A1b `MilestonesTable.vue:691`'s nested case `<tr>` (dense, with the milestone rows: 2.A1b); A2 `CasesView.vue:1199` and `:1285` (classless `<li>` in the flat and the tree window; `crow` at `:1205` is the inner button: 3.A2); C `DashboardView.vue:606`'s Projects `<tr>` and `:429`'s card `<li class="pcard">`, `DashboardsManage.vue:204`'s and `:284`'s `<li class="row">` (3.C); F `StorageView.vue:312`'s classless `<tr>`, `SpaceView.vue:225`'s `<li class="member">` and `:201`'s roll-up `<li>` (4.F, the roll-up below). B's `RegistryLane.vue` holds none: its rows are `RegistryRow` components (`:1487`, `:1517`, `:1537`, `:1689`) whose root is `RegistryRow.vue:356`'s `<li class="row">`, and the swap onto `TorListRow` is 2.B's task (D5), the law reading the file only for a native tag (2.B's planted `<li v-for>`). The STRUCTURAL arm reads ONLY the row files the view's entry names (`rows`, the first bullet): a native `<tr>`, `<li>`, `<a>` or `<RouterLink>` carrying `v-for` in one of those files whose nearest list container is a `tbody`, `ul`, `ol`, `[role=list]`, `[role=tree]`, `[role=treegrid]` or `[role=table]`, not inside a `TorListRow`, is the violation; a `<thead>`'s `<tr>` (no `v-for`) and the virtual window's spacer `<tbody>`s are not rows. Scoped because the same element in the reach is also a combobox option (`milestones/MilestoneCombobox.vue:286`, `DashboardFilterBar.vue:322`), a tab of the strip's own (`DashboardTabs.vue:706`), a palette tile (`WidgetPalette.vue:64`), a comment or a chip (`cases/CaseCommentsPanel.vue:369`, `defects/tabs/SignatureTab.vue:621`), a form row, a sub-nav item (`SettingsView.vue:394`) or a settings member (`settings/SpacesSection.vue:405`, in F's reach though no F task touches it): about seventy non-row sites in the zones to migrate, red on every landing with no lawful way off (the re-review, item 2). ONE non-row site sits inside a rows file, where the file scoping cannot pass it: Space's per-verdict roll-up (`<li v-for class="roll">` in `<ul class="agg-rollup">`, `SpaceView.vue:201`: counters, not rows), which lane F takes off the `<ul>`/`<li>` grammar (task 4.F; found by the third fix round's self-check). The NINE ROW FILES, by view: Test runs names `components/TestRunTable.vue` and `components/runs/TestRunGroupedList.vue`; Milestones `components/milestones/MilestonesTable.vue`; Defects `components/defects/RegistryLane.vue`; Cases, Projects (`DashboardView.vue`), Dashboards-manage, Storage and Space each name their own view file; the compare views, the Detail views, the board, the Settings family and the report name none (`rows: []`; the compare rail is not among the nine). The CSS arm stays REACH-WIDE: `--tor-row-height` redefined, or a `.tor-row-on` declaration, outside `ui/`, anywhere in the reach. `report/TreeNodeRow.vue` is the exempt parity oracle (a kept file) |
| L31 | a `TorDetailHeader` whose subject has an entity id passes `id` (and `kind`) | a `<TorDetailHeader` with neither `:id=` nor `id=` nor a waiver |
| L32 | section headings in a detail body are `TorSection`; no `text-transform: uppercase` outside the licensed set and outside `ui/` | `text-transform:\s*uppercase` in the reach's style blocks, MINUS the licensed set the fixture pins, BY FORM or BY FILE. By form: a `.tor-eyebrow` selector; a `th` or `[role=columnheader]` selector (`TestRunTable.vue`'s VERDICT, TESTRUN and TRIAGE heads, visible on `list-1-light-390`); the strip's More menu's group headings (`DashboardTabs.vue:1516`); a label at `--tor-text-2xs` or `--tor-text-xs` with `--tor-tracking-caps` (the `settings/GlobalSettingsSection.vue:333` form, widened from 2xs alone): the fixture keys the form on SIZE and TRACKING, never on the text colour (`.cmv-pdelta-title` is secondary and `AttachmentCompare.vue:162` declares no colour, and both are passes; the fourth review's first note). By file: the four compare label files `report/compare/{AttachmentPairView,AttachmentsSection,ChangeList,TextCompare}.vue` (five uppercase rules at `--tor-text-min`, the pair anatomy's own; the four files' other four rules pass by their form; D's reach and NOT kept, so the license lives in the fixture and not in `KEPT_FILES`: a kept file is read by no anatomy law, and D migrates these under L26, L27 and L33); the two `.origin-chip` files `analytics/MilestoneSourcesCard.vue` and `settings/RequirementsSourcesSection.vue` (an origin badge, not a section heading: 2xs, muted and uppercase with no caps tracking, so the form does not pass it; C's and F's reach, and neither lane has a reason to touch a badge; the third review, item 1); and the report's view file `views/TestRunReportView.vue` (its own two rules at `--tor-text-min` with caps tracking: `.rp-rtests-h`, the "Tests in this test run" heading at `:5849`, and `.rp-defect-state` at `:5470`, a rule no element wears today; the report's internals, which E's four swaps and pixel gate leave alone, design 9; found by the third fix round's self-check, not by the review). Without the set the reach's 30 files (39 rules) would fail on landing (the whole of web/src: 42 files, 62 rules). The four hand copies of the muted form PASS the scan by their form; the move onto `.tor-eyebrow` is the lanes' task for the four the re-reviews named: `cases/CaseMembersPanel.vue:311`'s `.owner-label` (A2), `analytics/LastRunsStrip.vue:308`'s `.title` (C), `CompareModeView.vue:2077`'s `.cmv-pdelta-title` (D) and `PreferencesView.vue:178`'s `.rail-eyebrow` (F: the rail does not use `.tor-eyebrow` today; the re-review, item 3). The form's other copies pass and STAY (the fourth review, item 2: "so one source remains" struck): 26 blocks in the reach pass by size and tracking alone (30 with the four `th` rules, which the `th` arm licenses first), so 22 remain after the four moves; six of those are a lane's task by other words (A2's four `.card-title` copies, `CaseChangelogPanel.vue:318`, `CaseCommentsPanel.vue:689`, `CaseDescriptionCard.vue:441` and `CaseDetailView.vue:1037`, with `CaseMetricsView.vue:111`'s `.cm-kicker`, D7: 3.A2; F's `StorageView.vue:484`'s `.stat-label`: 4.F); the other 16 are chips, control and column labels and Settings' `.nav-group` sub-nav group (`SettingsView.vue:861`), in no task and lawful by their form |
| L33 | at most one `TorToolbarMore` per header, and none rendered as a sibling of a header in the same title row | the tag-stack walk: a count inside each `Tor*Header`; a `<TorToolbarMore` whose parent is a view's root or header row beside a `Tor*Header` |
| L34 | the count line of a migrated view comes from its header's `count` prop | a hand count line in the VIEW file's style blocks only: a `.subtitle`, `.page-subtitle` or `.page-count` class. The `-count` suffix is dropped (every badge count: `.tab-count`, `.rl-count`, `.rs-count`, `.retry-count`, `.lt-group-count`) and so is the `.tor-nums` plus noun arm (every row meta line, "1 run, 5d ago"). The oracle plants the RULE in the view's style block, never a template element: the grammar reads style blocks (the re-review, item 8) |
| L35 | at most one `TorEmptyState` per PANE ROOT in the reach; no prose empty paragraph standing as a pane's empty state | a count of the `<TorEmptyState` tags RENDERED per pane root (the nearest ancestor carrying the pane's `role="region"` or `role="group"`, or its `data-testid`, else the file's root template), never per file: tags in mutually exclusive `v-if`, `v-else-if` or `v-else` branches count ONCE (the law says render; the fourth review's item 1, the master's ruling). `report/compare/DualReport.vue` holds two panes' states under four `data-testid` roots (`:167` and `:177` under `pane-counterpart-base` and `pane-empty-base`, `:210` and `:220` under the current side's), and `MetricHistoryPanel.vue` two under ONE root, in exclusive branches: `section[data-testid=metric-history-panel]`'s own `v-if` chain at `:336` and the `v-else` branch's at `:435`, with no closer root (its six `data-testid`s sit on the controls, not on ancestors of the plot). Both pass today; the panel is one of 1.2's look-alikes beside the pair view (the fixture carries it), and the file is otherwise untouched (3.C touches its `.plot-title` only). The prose arm is STRUCTURAL, like L30, and reads a `<p>` whose class names empty, none or nothing by its tag and its `class` attribute, also when the attribute sits on a later line (of the 49 sites today 5 carry `class` on the `<p` line: a line regex over `<p class="` finds only those; the fourth review's count by the substring grammar). The reading is PINNED: the `<p>` carries a `class` attribute whose value names empty, none or nothing; a `<p>` with no `class` attribute at all is NOT read (the other reading would land green too: 7 such `<p>` in the zones today, D 3 and F 4, none in a rows file, none a root's only child element in the source). TWO PRONGS. Prong 1, BY FILE: in the files the view's `rows` names (the five Lists name their own view file) any such `<p>` is the violation. Prong 2, SOLE CONTENT, anywhere in the reach: a such `<p>` that is the pane root's only child element (the hand empty state as one wrapped paragraph) is the violation. A view file that is not a rows file is read by prong 2 only, so its paragraphs beside standing siblings are a lane's task, never a finding (the third review, item 2: the reach-wide regex hit about 25 such sites in seven lanes). Neither prong reads a `<p>` that carries `aria-busy` (a loading line) or that sits inside a popover, a sheet or a dialog (a menu's, a picker's or a preview's "nothing here"). THE SITES TODAY, per lane. RETIRED by a named task: A1b `MilestonesView.vue:318` (the page's "No milestones yet" paragraph: out of both prongs, A1b's task as the List's state) and `milestones/UnassignedRunsLane.vue:80` (the lane's empty branch beside its hint, skeleton and error state: out of both prongs, A1b's task); B `defects/RegistryLane.vue:1378` (prong 1: a loading line without `aria-busy`, given the loading grammar or a `TorSkeleton`), `RegistryLane.vue:1462` (prong 1: D12's paragraph, onto `TorEmptyState`) and `defects/tabs/LinksTab.vue:432` (prong 2: the `links-empty` root's sole content, onto `TorEmptyState` with its `data-testid` kept); A2 `cases/CaseLinksTab.vue:343` (prong 2: the `case-links-empty` root's sole content, onto `TorEmptyState` with its `data-testid` kept); C `DashboardsManage.vue:173` (prong 1: the hand empty section's hint, the section onto `TorEmptyState` with the template picker as its body, the landing's twin). OUT OF THE ARM: A2 `cases/CaseDescriptionCard.vue:394` and `CaseDetailView.vue:671` (a card's empty line beside the card's own title row and skeleton); B `defects/compare/CaseRunGroups.vue:421` (beside the group's rows), `DefectComparePicker.vue:197` (`aria-busy`) and `:204` (beside the picker's head, its list and its link); C `dashboards/DashboardGridEditor.vue:562` (the edit surface's hint beside the grid), `DashboardTabs.vue:842` (inside the More popover) and `:1009` (inside its sheet), `DashboardsLanding.vue:110` and `:119` (the create flow's hint and its "or" line beside the picker, no `v-if`: item 3's migration keeps them as the body's copy); D `report/compare/AttachmentCompare.vue:58` and `ChangeList.vue:176` (the pair view's beside the pair; the list's under `div.clist-body` whose other child element is the `<section v-for>` at `:189`, rendering nothing when the list is empty: the scan counts the root's child ELEMENTS in the template source, not the rendered nodes, so the paragraph is no sole content; a look-alike in 1.2; the compare rail is not a rows file); F `settings/DetectionPolicyActiveTypes.vue:419` (beside its heading, its list and a second line), `ImportPreviewDialog.vue:81` (inside the dialog, beside the tables) and `ReportDefaultsForm.vue:486` and `:533` (beside the Add button and the field); E all eight `.rp-none` notes, `TestRunReportView.vue:4164` (`aria-busy`), `:4171`, `:4202` and `:4425` (the two cap notes, `resultsTotal > results.length` and the defect fetch cap: out of both prongs), `:4308`, `:4544`, `:4792` and `:4798` (the report's own section notes beside standing siblings, under `rows: []`): E stays four swaps. Thirty-one sites in the reach (the fourth review's count; the earlier round named 29); the other 18 sit outside every reach (`components/{detectors,filter,markdown}/**`, the styleguide's fixture and the kept report files) |
| L36 | a status word is capitalized only at the two named parity sites (`TorStatusCount`'s labels and `ComposedResultDetail`'s result-status line); everywhere else it is the lowercase palette word | the CSS arm ONLY: ANY `text-transform:\s*capitalize` in the reach, outside the two files by name and outside `ui/` (the scan cannot tell a status selector, so the grammar is the property alone; the tree has exactly three such blocks today: the report's two kept sites named below, and `settings/ImportPreviewDialog.vue:225`'s `.plane-chip`, F's reach, LICENSED BY FILE as a non-status label, a plane's name: chosen over giving it to F because the capitalize is right for a plane's name and F has no reason to touch the import preview; the re-review, item 5). No JS arm: `charAt(0).toUpperCase()` cannot tell a status from a category label (`defects/registryRows.ts:234`, `RegistryLane.vue:276` and `:954`), a sentence-case title (`registryRows.ts:365`, `defects/runs/RunsRow.vue:170`: "Failed result with no message", sentence case by law) or an id (`customPatterns.ts:338`). `TorStatusChip` owns the lowercase: it maps whatever it receives to the palette's word, pinned by one component test (`web/tests/ui/torStatusChip.spec.ts`, new, P's) |

The reports' own parity sites are named so the law never bites the
oracle: `web/src/components/ui/TorStatusCount.vue` (the `LABELS` map)
and `web/src/components/report/ComposedResultDetail.vue` (the TrStatus
`statusLabel`). `RunOverviewView.vue:436` (`.ov-verdict`) and
`ResultDefectsTab.vue:615` (`.rdt-chip`) are the report's two
capitalize sites lane E retires as named tasks when the report
migrates (both files are kept, outside the reach); E's red-first
oracle for L36 is therefore a planted `capitalize` in a scratch copy
of `TestRunReportView.vue`.
`CompareResultsView.vue:234` (`capStatus`) and
`report/compare/PairHeader.vue:52` are D's.

## 4. The masters

- **List: Test runs.** Its header is already a title, a count, one
  toolbar and a `TorToolbarMore`. Two things move away from it: the
  filter (D1, in P) and the narrow form (D4, in A1).
- **Workspace: the report's left pane.** Cases and Defects already
  cite it (`CasesView.vue:996` "P1-3", `RegistryLane.vue:855` "R6 …
  in the report's order"). It carries the parity oracle.
- **Detail: case detail.** The cleanest full-page detail (the title,
  the inline chip, the meta, the tabs, ⋮). It owes D6 and D7 before it
  is the oracle (A2).
- **Board: the dashboard board.** The only board.
- **Settings: Preferences** for the row grammar, **Settings** for the
  header placement.

## 5. The copy rulings (law in the delta)

| Concept | Seen | Ruled |
|---|---|---|
| empty title | "No testruns yet" (`TestRunsView.vue:1178`), "No cases yet", "No defects yet", "No metrics extracted" | "No test runs yet", "No test cases yet", "No defects yet": UI copy writes "test run(s)" and "test case(s)" in two words, sentence case; `testrun`/`testcase` stay the code and URL vocabulary |
| count line | "7 test runs", "42 cases", "2 open · 2 suggested", "2 milestones · verdicts…", "4 projects" | "42 test cases", "4 defects · 2 open · 2 suggested": the total first, then the breakdown, through the header's `count` prop |
| hidden | "Show hidden" (runs), "show hidden"/"showing hidden" (cases), "show archived" (milestones) | "Show hidden", "Show archived": sentence case, one toggle shape (`aria-pressed`) |
| grouping | "Group by nothing" (runs, board), "Flat ▾" (cases), "Group by None" (defects) | "Group by: None" |
| quick filters | "Failures · Retry · Flaky" (report), "failing · flaky · muted" (cases) | a quick filter is a BUTTON LABEL, sentence case ("Flaky", "Muted"; the report's words where the concept is shared: "Failures"). It is not a status word, so L36's lowercase set does not list it (the spec review, item 6: Cases' `failing, flaky, muted` cannot be both) |
| back | "← Back to the run report", "‹ Projects", "‹ Defects", none | "‹ <Parent page name>": the plural for an entity list ("‹ Test runs", "‹ Test cases"), the page's own name otherwise ("‹ Run report") |
| more menu | "⋮", "More ▾ 1" | "⋮" (`TorToolbarMore`); the tabs law's "More" trigger stays on the strip (it always exists) |
| compare title | "Compare", "Compare · history", "Compare results" | "Compare"; the mode is a tab |
| the Defects bar's placeholder | "Search defects, messages, test cases…" (the text bar, `RegistryLane.vue:866`) and "Filter defects: status, category, test c…" (the structured bar, `:888`) | ONE placeholder, in the Cases form ("Search cases: words, milestone:v1.2, owner:u-alice"), that keeps today's promise: the words match titles, messages and test cases, the tokens the defect fields; never titles alone (the opus review of record, item 1) |
| status word case | "Failed" (the report chip, the count capsules) against "failed"/"passed" elsewhere | L36: Allure's word in the count capsules, the stat labels and the report's result-status line; the lowercase palette word everywhere else, owned by `TorStatusChip` (it maps whatever it receives to the palette's word) |
| the em dash | five copy strings carry an em dash: `CaseDetailView`'s "Unhide lives in the ⋮ menu" note (`:523`), three in `StorageView` (the subtitle "rollup, every figure" at `:147`, the refresh error template `:129`, the `:title` of the as-of stamp at `:157`; the last two the audit missed, the spec review found them) and the Preferences topic sentence "Theme, density and motion, how Testorama looks to you" (`:43`, the dash shown as a comma here) | a colon or a full stop (DESIGN.md's copy law, L6); the oracle is a grep over the `<template>` blocks and the string literals with the comment lines removed (4.F) |
| the Milestones description | "Track milestones across releases. Each milestone freezes verdicts at r…" (130 characters, clamped by `TorPageHeader` to one line of 72ch at every width, its second sentence behind the help trigger) | "Group test runs into releases and iterations; verdicts freeze at release." (73 characters, whole on one line at 820 and 1440; at 390 the clamp and the trigger are the guard doing its job): the opus UI review of A1b's round 1, P1-4 |
| the Test runs header word | "TESTRUN" (the wide column header and the narrow strip) | "Test run", the two-word copy law (the opus UI review of A1's round 1, P1-4); the narrow strip itself is retired for ONE sort control |
| the narrow sort | a strip of uppercase tracked labels on a canvas band, styled like the table's head, nothing below it lining up, 26 px buttons, no current sort shown at the default order | ONE control at `--tor-control-h` (32 measured), sentence case ("Sort: Created ↓"), opening a `TorPopover` menu of SIX keys (the five plus Created, the default order `created:desc` having been unnamed and unreachable before) and a direction pair; the direction an ARROW glyph, never the caret chevrons: the opus UI review of A1's rounds 1 and 2, P1-3 and the P2 |

WAVE TWO'S LANDING RULINGS (2026-12-01, the master's, from the opus UI
reviews of record): the List chapter's SECOND measured pitch, Test runs'
narrow two-line rows at 41.89 px against Cases' 38 (the chip's line
against a text line; the DEFAULT variant kept, no host height, the
window's estimate 42), the tall variant not ruled (52 px rows read
taller than Cases); the narrow row's title keeps a MINIMUM readable
width (`calc(var(--tor-text-xs) * 8)`, 104 px), the counts group moving
to its own right-aligned line when it cannot fit beside it, and a row
carrying two triage chips and a four-segment bar may run to 85 px at
390 by that rule (the chips' words kept: status is never shown by colour
alone); the Milestones narrow recipe reads [[title, status, meta],
[counts]] so every name starts at one x; the Milestones row menu is ONE
surface, TorPopover's, its content in TorToolbarMore's grammar; the
defect header's exception is design 9's.

## 6. The zone map (who owns which file when)

The map updates the archived `zones.md`
(`openspec/changes/archive/2026-11-24-add-design-system/zones.md`),
which `just check-design-zones` reads; P writes it in task 1 and the
checker's orphan rule holds (no file silently ownerless). The rules
of that file apply: lanes of one wave share no file; the master lands
by strict pathspec; a lane that needs a file outside its zone routes
the request to its owner and waits.

| Zone | Lane | Files |
|---|---|---|
| P | 1, alone first | `web/src/components/ui/{TorPageHeader,TorPaneHeader,TorDetailHeader,TorFilterBar,TorListRow,TorSection}.vue`; `web/src/views/styleguide/sections/{TorPageHeader,TorPaneHeader,TorDetailHeader,TorFilterBar,TorListRow,TorSection}.vue`; `web/styleguide/{TorPageHeader,TorPaneHeader,TorDetailHeader,TorFilterBar,TorListRow,TorSection}.md`; `web/STYLEGUIDE.md`; `web/tests/designLaw/{laws,scan}.ts`, `web/tests/designLaw/migratedViews.ts`, `web/tests/designSystemLaw.spec.ts`, `web/tests/designSystemLaw.fixtures.spec.ts`; `web/tests/ui/tor{PageHeader,PaneHeader,DetailHeader,FilterBar,ListRow,Section}.spec.ts`; `web/tests/ui/torStatusChip.spec.ts` (new: L36's one component test, the chip maps a capitalized input to the palette's lowercase word); `web/src/lib/plural.ts` (new: `pluralize(n, noun)`, the ONE helper the headers' `count` reads; `ui/` may import only `@/lib/*`, L5, and no helper exists today, every surface pluralizes inline); `web/tests/visual/styleguide.vis.ts` (its `SECTIONS` list, the deterministic registry, gains the six names); root `DESIGN.md`; `web/src/App.vue` (the topbar filter removed); `web/src/router/routes.ts` (the `:92` comment; `meta.filterable` retired); `web/src/views/TestRunsView.vue` (ONE commit in P: the `TorFilterBar` mount with the four bindings, nothing else; the file passes to A1 after); `web/src/components/ui/TorFullscreen.vue` (the `:334` reading cap, the fold of `fix-fullscreen-echarts`); `web/tests/journey/attachments.e2e.ts` (the quarantine lifts itself); `openspec/changes/archive/2026-11-24-add-design-system/zones.md`; `scripts/check-design-zones.sh` (the `--wave <zones>` mode, task 1.6); `scripts/ui-sheets.mjs`, `justfile` (the `audit-sheets` recipe); the shell views nobody owned, no work unless named: `web/src/views/{AppLanding,LoginView,NotFoundView,ProjectHomeRedirect,ProjectSpaceRedirect,BareAttachmentView,ReportExternalView}.vue` |
| A1 | 2, beside A1b and B | `web/src/views/TestRunsView.vue`; `web/src/components/{TestRunTable,TestRunCard}.vue` (the root of `components/`, A1's); `web/src/components/runs/**`; `web/src/composables/useStickyColumns.ts` (removed when no table keeps it: only `TestRunTable.vue` reads it today); their specs under `web/tests/`, the three STRADDLERS among them A1's by name, since they name both A1's and A1b's files and both lanes retire the pin and the fade in them: `scrollFadeOverlay.spec.ts`, `listsScrollTables.spec.ts` and `intentTokenMigration.spec.ts` (which names D's files too); A1b and D route their requests in them to A1 (the re-review, item 6) |
| A1b | 2, beside A1 and B | `web/src/views/MilestonesView.vue`; `web/src/components/milestones/**`; their specs under `web/tests/` minus the three straddlers A1 names (A1b routes its requests in them to A1) |
| B | 2, beside A1 and A1b | `web/src/views/DefectsView.vue`; `web/src/components/defects/**` (including `compare/**` and `ResultDefectLinks.vue`, which is B's and shared: A2 and E route requests to B); `web/src/composables/{useDefectsRoute,useRegistryBulk}.ts`; and the Go sub-zone, FIRST in the lane: `internal/query/fields.go`, `internal/query/compile.go` (the `kText` kind, its case in `compileCmp` and `compileTextCmp`), `internal/triage/defects.go`, and the test files by name `internal/query/defects_test.go` and `internal/triage/defects_test.go` (`fix-load-class-reds` holds the three `fts_*` files only, so the two sets are disjoint) |
| A2 | 3, beside C | `web/src/views/{CasesView,CaseDetailView,CaseMetricsView}.vue`; `web/src/components/case/**`; `web/src/components/cases/**` |
| C | 3, beside A2 | `web/src/views/{DashboardView,DashboardBoardView,DashboardsManage,DashboardsLanding}.vue`; `web/src/components/dashboards/**` (including `BoardWidgetView.vue`, the routed embed); `web/src/components/analytics/**`; `web/src/components/{MetricHistoryPanel,MetricPlot,MetricSparkline}.vue` (the root `Metric*` family, C's with the panel; A2, B, E and F import the panel and route requests to C) |
| D | 4, beside F and E | `web/src/views/{CompareModeView,CompareEntryView,TestRunCompareView,CompareResultsView}.vue` (`CompareResultsView` has no route of its own: the front door renders it as its page body; `CompareEntryView` is the exempt door, D touches it only if the door's own status line needs the copy); `web/src/components/report/compare/**` (carved out of `report/`: it serves D's views); no spec of its own among the straddlers: `intentTokenMigration.spec.ts` is A1's and `auditFixCluster2.spec.ts` is F's, and D routes its requests in them to their owners |
| F | 4, beside D and E | `web/src/views/{SettingsView,PreferencesView,StorageView,SpaceView}.vue` (`StorageView.vue` was in the dashboards bucket; `SpaceView.vue` is P's by the audit and moves to F here for D9, once); `web/src/components/settings/**`, `web/src/components/preferences/**` for the header work and the row-group headings' swap (design 1); Storage's and Space's bodies (design 1's ruling); `web/tests/auditFixCluster2.spec.ts` (the wave's straddler: it names D's files 6 times and F's 13; F owns it, D routes its requests in it to F); the save-model specs (the autosave ruling, design 10; task 4.F), by file: `detectionPolicyForm.spec.ts`, `detectionPolicyPlugins.spec.ts`, `detectionPolicyModel.spec.ts`, `settingsLinkTypes.spec.ts`, `settingsProjectPlane.spec.ts`, `resolutionPolicyForm.spec.ts`, `settingsAdminPlane.spec.ts` (its `var-save-base_url` pin at `:122` only), `caseDescription.spec.ts` (its `cvl-save` pins at `:378`, `:387`, `:423`, `:445` only: the file also covers A2's `CaseDescriptionCard` and `CaseChangelogPanel`, and A2 lands in wave 3, before F, so the file has one owner when F edits it) and the `journey/settings-*.e2e.ts` journeys; the new `requirementsConfigForm.spec.ts` is F's; `groupingSettings.spec.ts` is E's (fix-web-red-set's map; E runs beside F in wave 4) and F routes its Save-tabs request at `:410` to E |
| E | 4, thin, gated | `web/src/views/TestRunReportView.vue`; `web/src/components/report/**` minus `compare/**` (so `RunOverviewView.vue` and `ResultDefectsTab.vue`: kept files whose two capitalize sites E retires as named tasks) |

Corrections against the earlier maps, with the reason: the root
`components/TestRunTable.vue`, `TestRunCard.vue` and the `Metric*`
family sit outside the `runs/` and `cases/` globs (S5's bucket named
`Metric*` and the two tables; this map gives them an anatomy zone);
`CaseDetailView.vue` and `CaseMetricsView.vue` go to A2 so all
`Case*.vue` sit in one zone (`CasesView` embeds `CaseDetailView`
through its `embedded` prop); `components/report/compare/**` goes to
D (`CompareShell` and the pair components serve D's views, not the
report's; the `CompareFilterBar` stays in `components/defects/compare/`,
B's directory, edited by no lane and a kept file, design 3); the
Projects list (`DashboardView.vue`, route `dashboard`),
`DashboardsManage.vue` and the dashboards landing (`DashboardsLanding.vue`,
route `dashboards`: a page when the project has no board, design 9)
are C's against the LIST anatomy;
`StorageView.vue` leaves the dashboards bucket for F; `SpaceView.vue`
is assigned to F once (D9 for Storage and Space is one fix); the
exempt shell views stay P's as the shell owner, and the exempt compare
door (`CompareEntryView`) is D's. A1 is split into Test runs (A1) and
Milestones (A1b): `TestRunTable.vue` is a virtualized semantic
`<table>` whose narrow form is a `<ul>` off the same window (design 2),
a rebuild of its own, and Milestones is a plain table; the two lanes
are file-disjoint and read two sheet rows (list-1 L and list-2 R),
both beside B. The map has nine zones: P and eight lanes.

Shared files by the rules: `web/tests/designLaw/migratedViews.ts`
(a lane adds its views, each with its `rows`: one small diff per lane,
landed in order); a spec under `web/tests/` that names two lanes'
files has ONE owner, named in the rows (the `--wave` check intersects
`web/src` globs and cannot see these);
`web/tests/visual/__screenshots__/` (each lane refreshes its own
baselines by pathspec); `openspec/changes/archive/.../zones.md` (P
writes it once; a later correction is a spec update, never a silent
edit); `web/STYLEGUIDE.md` (P only; the lanes add no chapter).

## 7. The lane order and the evidence plan

**The order** (the rulings' R1, A1 split by the spec review): P alone;
then A1 beside A1b beside B; then A2 beside C; then D beside F beside
E; then the cross-surface pass. Wave two runs three lanes (A1 and A1b
are light web lanes; B carries the Go sub-zone, so the two-heavy-lane
rule holds); wave three runs two; wave four runs its three because
they are file-disjoint and E is thin (four swaps) and gated: the
master may also run it as D beside F, then E alone. The lanes start
after `quarantine-web-red-set` has landed (each lane carries its
zone's red specs, so no spec file has two owners). Web lanes are
light; a Go lane may take the second heavy slot.

**The clone rule.** A lane works in its own clone (a `git worktree` or
a clone under `$TMPDIR`), never in the shared checkout, and its sweep
runs there against ITS OWN demo instance: `DEMO_PORT=<unused port>
just demo` in the clone (the product demo data; the sweep seeds the
scale fixture itself when a filtered run needs it), then
`DEMO_PORT=<the same> just audit-frontend --run <lane-id> --filter
<route> --phases base,open,state,role`. Never a demo recipe from the
worktree (its `.demo/` is the live demo's state); never the live demo
on 8670 for a write (a seed, a re-seed). The after evidence is that
run's cells and the sheets `scripts/ui-sheets.mjs <lane-id>`
regenerates from them (`just audit-sheets <lane-id>`).

**Before and after.** Before is `ui-consistency-1` (the full matrix,
the live demo, the sheets). After is the lane's filtered sweep: light
and dark, 390, 820 and 1440, both roles (`--phases base,open,state,role`),
the base cells for every route of the zone and the open cells for its
triggers. The lane's report pairs each after sheet with the before
sheet of the same group and names the cells; the UI review reads the
pairs. Both themes and 390 are the minimum for any mobile-affecting
change (the design skill's pair evidence); here every lane changes
390, so every lane shoots all three widths.

| Lane | Sweep filters | Sheets and cells that prove it |
|---|---|---|
| P | `styleguide`, `testruns` (the D1 mount), every route base-only as a smoke check | the styleguide cells of the six primitives in both themes at 390 and 1440; `list-1-light-390` and `list-1-light-820` L (the top bar back to one row, the filter in the page); nothing else may change pixels |
| A1 | `testruns`, `testruns-empty`, `testruns-loading` | list-1 (L), `list-1-light-390`, `list-1-light-820`, `state-testruns-empty-empty-*`, `state-testruns-loading-loading-*` |
| A1b | `milestones` | list-2 (R), `base-milestones-light-390`, `base-milestones-light-820`, both themes |
| B | `defects`, `defect-detail`, `registry-empty`, `defects-outage` | list-2 (L), detail-2 (L), `list-2-light-390` L (the sheet, not the stack), `state-registry-empty-empty-light-390`, `state-defects-outage-error-*` |
| A2 | `cases`, `case-detail`, `case-metrics`, `cases-empty` | list-1 (R), detail-1 (R), board-2 (L), `state-cases-empty-empty-*` |
| C | `dashboards`, `board`, `board-edit`, `board-widget`, `projects`, `dashboards-manage` | board-1, list-3, detail-3 (L), shell-1 (the landing with a board and project-home stay pixel-identical to board-1), the landing with no board (a state cell the sweep does not shoot today: the lane's run adds it, recorded) |
| D | `compare` (the run-pair page), `compare-entry`, `compare-history`, `compare-matrix`, `compare-defect` (the sweep's cell names) | detail-2 (R), list-4 (R), board-2 (R); the entry cell (not in a sheet at the before: the lane's run adds it, recorded) |
| F | `settings`, `preferences`, `storage`, `space` | settings-1, settings-2, list-4 (L), shell-2 (R); `base-storage-light-390` (the two-line rows, no sideways scroll) |
| E | `report`, `report-compare` | detail-1 (L) and the Allure parity pair (`just parity-capture`), the after pixel-equal to the before at 1440, 820 and 390 in both themes |

**The glance test** (the final review's, per sheet row; each yes/no,
all must be yes, and a question a row is not asked is not a no; the
audit's seven with question 5 reworded by the rulings and question 7
scoped by the opus review of record, plus the eighth it added):

1. Does the title sit at the same y on every surface of the archetype
   (±4px)?
2. Is the count directly under it, in the same form?
3. Are the actions at the right, with exactly one ⋮?
4. Is the filter the first row under the header, with one search field?
5. Do the rows wear the same slots and the same height law? (The
   order inside the slots and the line form are each surface's
   recorded ruling.)
6. At 390: two-line rows or a sheet, with no sideways-scrolled table?
7. In a list-selection split (the Cases and Defects overviews): is the
   right pane title no larger than the left? (Not asked of the report's
   row: its overview title is a kept parity site, design 9.)
8. Is the status word in its anatomy's case (Allure's capitalized
   word in the count capsules and the stat labels; the lowercase
   palette word on every other chip, pill and row; a quick filter a
   sentence-case button label), and does the copy read "test runs" and
   "test cases" in two words, in sentence case, with no em dash? Read
   by eye on the sheets: L36's scan is CSS only and no law reads a
   JavaScript string. (The kept parity sites are excepted: design 9.)

The role cells: a maintenance verb the role hides (Cases' "Show hidden"
is the server's role-gated view; the project verbs on the Lists) is
read on BOTH roles' cells (the sweep's `role` phase shoots admin and
non-admin), never on the admin's alone.

Plus the manifest checks per after cell against its before cell:
`minFontPx` not below the before reading (and ≥12 outside
`.tor-type-v1`), no new `smallInteractive` box, no new axe contrast
failure, `scrollGate` pass where the before passed.

**The visual baselines.** The suite (`just visual`, against the
clone's journey server on an unused `JOURNEY_PORT`) fails where a
lane moved pixels on purpose: the lane keeps the diff images
(`_work/visual-artifacts/`) in its report, then runs `just visual
update`, and the refreshed baselines land by pathspec with that
evidence. Never a refresh without its diff images; never in CI.

## 8. The review tiers per lane

- **Implementation:** the ux-designer model (glm-5.4 with vision),
  in the clone, with the before sheets open beside the after as it
  works.
- **The code review:** fresh context, by mutation (each fix or law
  gets its mutant: delete the line, the test or the gate goes red).
  Sonnet for the lanes; opus for P (the law grammars, the gate
  mechanics, the zone map) and for C's third step (it reverses
  add-dashboard-refactoring section 4.1: a ruling recorded with the
  why).
- **The UI review:** on the before and after sheets of the lane's
  groups (design 7), by OPUS, BEFORE the lane lands (AGENTS.md rule 2:
  UX work gets the opus UI review, and the quota is back). The fallback
  with vision may PRE-READ the pairs while the lane works (glm-5.4 with
  vision) and sonnet may re-check the cells after each fix; neither
  stands in for the opus verdict, and no lane lands with its opus UI
  review owed. PAID on the record: the audit's owed opus re-check of
  the dark sheets and the 820 cells, read by the opus spec review of
  2026-11-29 (`list-1-dark-1440`, `list-1-light-390`,
  `list-2-light-1440`, `detail-1-light-1440`, `board-1-dark-390`,
  `settings-1-dark-820`): the same placement and type as light, no
  token drift, P a primitives change.
- **The closeout:** opus reads the regenerated sheets of all thirteen
  groups (the committed tree's full sweep) and answers the eight
  glance questions per row in writing (question 7 on the
  list-selection rows, question 8 by eye, the admin-only actions on
  both roles' cells: design 7); a "no" is a fix round for the
  owning zone, not a waiver. This pass is the gate the change
  archives behind.
- **Fix-first verdicts** get a fix round; implementers never commit;
  the master lands by strict pathspec and re-checks the committed
  tree (AGENTS.md rule 2).

## 9. The deliberately not unified (with the reason)

- **The report's internals**: the tree rows, the status letters, the
  `.tor-type-v1` sizes, `ComposedResultDetail` keep Allure parity
  (AGENTS.md rule 6; the allure-parity skill: anatomy from awesome,
  built from their components). Only the report's pane head and
  filter bar adopt `TorPaneHeader` and `TorFilterBar`, and only if
  their pixels stay equal to the before (lane E's gate), recorded as
  a ruling. These files are `KEPT_FILES` (design 3): no anatomy law
  reads them. Two more kept sites of the right-pane law (the spec
  review, item 10c): `report/compare/PairHeader.vue` (the pair's own
  header, not a `TorPaneHeader` level 2; D does not touch it, it
  swaps only `:52`'s capitalizing) and the report's overview title,
  a PARITY RULING (the opus review of record, item 5):
  `RunOverviewView.vue`'s `.ov-title` is an h2 at xl that on
  `detail-1-light-1440` (L) reads "Error panel showcase", larger than
  the md h1 and repeating it; the requirement scopes the right-pane
  law to the list-selection panes (the Cases and Defects overviews)
  so the two never contradict, and glance question 7 is asked of
  those rows only. The keep is a CLAIM of parity, and lane E SHALL
  check it against the awesome pair (`.parity/awesome-light.png`,
  `.parity/awesome-dark.png`, task 4.E) and write which it is: the
  spec's own reading of the light oracle is ONE title (the run's name
  over a single column) and no overview pane, so the title is most
  likely OUR addition, as the verdict pill was (R-U4's site). An
  addition is recorded as a ruling (kept under E's pixel gate in this
  change; its size is a later change's, with E's finding), never as
  parity and never as silent drift (AGENTS.md rule 6).
- **The defect header** (`components/defects/DefectHeader.vue`): task
  2.B's letter said "onto `TorDetailHeader` level 2"; PAID AS A
  RECORDED EXCEPTION for this landing, the swap carried to after A2
  (the opus UI review of record, 2026-11-30,
  `_work/briefs/ui-review-anatomy-b.round1.md`, ruling 3; landed
  2026-12-01). The why, four reasons: `TorDetailHeader` has no master
  consumer yet (the styleguide only; case detail adopts it in A2), and
  swapping a member before the master settles the primitive's shape
  shapes it twice; the defect's status is the lifecycle glyph pill
  (New / Open / Fixed, verifying / Closed: fixed / Closed: not a
  defect, `DEFECT_STATE_GLYPH`, DESIGN.md:772), product truth that
  `TorStatusChip`'s L36 result palette would drop or render raw; the
  header's close is selection state through `useDefectsRoute`'s
  push/replace grammar (hardware Back and Esc close it), which a
  `RouterLink` back would break by pushing a history entry; and the
  id leads the title, the row's id-first order (D5), where the
  primitive puts the id after the title. The visual letter is met as
  it stands: an h2 at md / 600 / 1.3 (`DefectHeader.vue:991`) and the
  DFC- chip with the full id (D6 paid at `:509`). What the primitive
  must grow before the swap, A2's or a later change's: a `back` that
  is a button (an emitted close), a `status` slot for the glyph pill,
  the id before the title.
- **`CompareFilterBar`** (`components/defects/compare/CompareFilterBar.vue`,
  B's directory by the glob, imported by `TestRunCompareView`): it
  filters pairs by transition class, not a `TorFilter` grammar; D
  gives it the `TorPaneHeader` above it and leaves it, and no lane
  edits it. A kept file (design 3).
- **The edit surface's pickers**:
  `components/dashboards/DashboardSettingsPanel.vue:151` and
  `WidgetConfigPanel.vue:186` carry a `TorFilter` each (a settings
  panel's search and a widget picker, on `board-edit`): they are not
  a page's filter, so they are L28's licensed sites by file and C
  wraps neither (the wrapper would put a search row's grammar onto a
  panel's field); the board's own filter, `DashboardFilterBar.vue:429`,
  does sit inside a `TorFilterBar` (C's step 3; both view and edit
  modes, the wrapper in the component's own template).
- **The compare front door** (`compare-results`, `CompareEntryView`): a
  pure URL mapping onto the shell (`router.replace`), or the host of
  `CompareResultsView` whose header it inherits; the page it hosts is
  D's to migrate, the door itself is exempt.
- **`report-compare`** (the parity lab, its own bare chrome),
  **`login`** (a bare card by design, `meta.bare`), **`not-found`**
  (`TorResourceState` has its own grammar, fix-one-shell D4; it counts
  as a header for L26 and migrates trivially), **the styleguide** (a
  dev surface), **the bare mounts** (`report-external`,
  `bare-attachment`; `?nav=0` and `?embed=1`), **the resolvers**
  (`landing`, `project-home`, `project-space-redirect`,
  `report-legacy`: a redirect and nothing else), **the dashboards
  shell** (a nested router-view host; its children carry the page),
  **`board-widget`** (the single-widget embed): none is a product page
  in the anatomy's sense. They are `ANATOMY_EXEMPT`, each with its
  reason, and the closeout counts them.
- **The dashboards `''` child is NOT a resolver** (the third review,
  item 3; ruled by the master: C migrates it). `DashboardsLanding.vue`
  (route `dashboards`) replaces onto the board only when the project
  has one; with none it STAYS and renders a page: `h1.empty-title`
  "Dashboards" at the page-title rule (`:160`, xl/600/tight: the
  eleventh hand copy, L27's finding until C retires it), "No
  dashboards yet" and the template picker (`:101` to `:123`). The
  exemption's reason ("Opening…" or an error line, no page) was false:
  those are the page's loading and error branches. Lane C puts it on
  the List anatomy (task 3.C): `TorPageHeader` with the title
  "Dashboards" and the count "0 dashboards" through `count`; the
  template picker as the body, under a `TorEmptyState` ("No dashboards
  yet", today's hint as its `hint`, the "or" line with
  `DashboardNewPopover` after it); the loading and error branches keep
  their lines. It joins `MIGRATED_VIEWS` with `rows: []` (it renders
  no rows), never `ANATOMY_EXEMPT`.
- **Landing and project-home** redirect onto the default board
  (`shell-1` is pixel-identical to `board-1`); the dashboards `''`
  child does the same when a board exists, and is the zero-row List
  when none does.

## 10. Rulings and deferrals, with the reason

- **Lane D's seven rulings (the opus UI review of record, round 1,
  2026-12-03):** R1 the compare head lives in the three views, not in
  `CompareShell` (L26 counts headers over the shared `report/compare/**`
  glob, so a head in the shell read as two for views that never mount
  it): zone P's next touch gives `reachOf` the import graph or
  `zones.md` lines for the three views. R2 the compare filter chips read
  Allure's capitalized status word ("Failed 2 · Broken 1 · Passed 12 ·
  Skipped 1", L36's count-capsule arm), not design 5's quick-filter row.
  R3 BaseTrigger's `.bt-label` is a CONTROL label (S-C3 #4), not an R12
  head: DROPPED from M6's list, never a standing `it.fails`. R4
  "Compare whole runs" is a route in `nav`, where the contract says nav
  holds a button. R5 the defect mode's back link reads "‹ Defects". R6
  the front door's "Results" tab is within the law (12px the floor,
  28px the shell's own segment height); the closeout's "no new box"
  check rules the six `compare-entry` cells knowingly. R7 (zone P) at
  820 and 390 the wrapped controls push the h1 70 to 95px below its
  1440 place: a closeout question. Also on the closeout list: a
  `tor-btn` icon-only variant for the four 26px controls (`base.css`'s
  owner); `seed-variants.sh` folded into `seed-journey.sh`; the light
  contrast of `.pvt-c-param.differs` (4.37:1) for the `--tor-diff-*`
  token's owner. THE REPORT VIEW'S SIX INTERIM RULES for zone P
  (landed by fix-report-anatomy; removal owner zone P), in
  `TestRunReportView.vue`: a. `.rp-panehead :deep(.tor-pane-header-title)`
  margin 4 and, compact, 2 on one line; b.
  `.rp-panehead :deep(.tor-pane-header-titlerow)` the three fold
  rules; c. `:deep(.tor-pane-header-top)` 44 px, 0/4, gap 4; d.
  `:deep(.tor-pane-header-verb)` 32 px, 2/8; e. the compact title sm
  on one line, 2 px under; f. `.rp-controls :deep(.tor-filter-bar)`
  gap 4. THE LAW L1's REGEX (its owner's): it requires a literal `(`
  before `RUN-`, so only `(RUN-${` reds: a hand-built id string
  elsewhere stays green.

- The Board's filter bar under the header (reverses add-dashboard-refactoring §4.1, the bar directly under the tabs): the why is the 390 cell (the title was the third row, sharing its line with the scope chip and the menu, truncated for a long name); the bar stays ONE row (the delta's letter), so the wide tiers pay nothing; the archived §4.1 is not edited, the delta supersedes it at archive. (lane C, step 3; the opus UI review of record's R1, 2026-12-02.)

- **The save model of Settings against Preferences** (D11's second
  half): RULED, no longer deferred. Asked whether Settings should
  save by an explicit Save per section or by autosave, the owner said
  "Autosave" (2026-12-02; the owner's word, verbatim). Settings saves
  as Preferences does: every change persists at once, with no pending
  state (no dirty or unsaved note, no Discard) and no Save button
  over a section's standing settings. The law governs those; a form
  opened by an explicit act (Add, Edit, Rename, an upload) that
  commits one entity whole keeps its labelled commit, as Preferences'
  API key entry does (`pref-api-key-save`, `ConnectionDataSection.vue:123`:
  the spec review of 2026-12-02, item 2, ruled the keep here so the
  ruling is the change's, never the lane's to write). The write's
  rules (the same review, item 3): a select or a toggle writes on its
  change, as Preferences' do; a text field commits on change (blur or
  Enter), never per keystroke, so no half-typed pattern is stored; a
  value that fails the client's check is never written (the error
  shows at the field and the last saved value stands); a write the
  server refuses shows its error at the field and the field keeps the
  user's text. A standing setting's write is silent on success, as
  Preferences' selects and toggles are (`DefaultsSection.vue` writes
  without a toast): the per-write success toast goes with the Save
  button, and the journeys that pin it assert the write instead. Two
  acts are not drafts and stay: DetectionPolicyForm's "Stop
  overriding" (the DELETE of a key) and ReportDefaultsForm's pick of
  Manual, which is itself a change and persists on the switch (the
  `manualDraft` flag and its "flips back if left unsaved" go). Every
  section draft is converted red-first: its spec asserts the write on
  commit and that the Save, dirty and Discard testids are gone, and
  fails on today's tree before the edit. The section drafts and the
  specs that pin them are lane F's to convert (task 4.F names them;
  design 6's row F names the spec files). History, in
  one clause: until that word the subject sat here as deferred for
  want of the owner's words, carried with the CONSULTANT's cut
  sentence (the rulings' R1; the spec review's item 8: the sentence
  was the consultant's, never the owner's), which this ruling
  retires.
- **The Settings row-grammar re-skin**: F does the headers, the
  row-group headings' swap and Storage's and Space's bodies (design
  1); the row grammar is Preferences' master and Settings' rows are
  not re-skinned onto it in this change (a lane of its own if the
  owner wants it).
- **The route rename** `dashboard` to `projects`: 17 source files and
  13 test files, no pixel change, and those are the files parallel
  lanes must not share; a later mechanical change, if ever (R-U5).

## 11. The risks, and what would change the plan

- **R1, the size risk.** If the owner reads "same" as the same layout,
  the change doubles (A1 becomes a rebuild of Test runs as a split,
  or Cases as a table, reversing fix-case-view-parity and section
  7.2). Mitigation: confirmation 1 in the proposal; the slots are
  unified, the layouts kept.
- **The pixel gate on E.** If the report's pane head or filter bar
  cannot be swapped pixel-equal at 1440, 820 and 390 in both themes,
  E drops out: the report stays the reference the primitives were cut
  from, `TestRunReportView.vue` joins `ANATOMY_EXEMPT` with that
  reason, recorded in the archive notes (never silently), and the
  tree, the status letters, `.tor-type-v1` and `ComposedResultDetail`
  are not touched either way.
- **Token drift in dark or 820.** The consultant found none, and the
  opus review of record read the dark sheets and the 820 cells and
  found none either; if a
  lane's after sheets show spacing or control-height drift the audit
  did not see, P is re-opened as a token-law change first and the
  structure laws second (the audit's "what would change my mind").
- **A law's reach flags a shared file.** The reach is the zone's own
  files minus the kept files (design 3), so this happens only on a
  real shared file (`ResultDefectLinks.vue`, `MetricHistoryPanel.vue`):
  the lane routes the request to the owner and waits; it never edits
  the file. A parity file is never flagged: it is kept, by name.
- **The red set.** If `quarantine-web-red-set` has not landed, the
  lanes cannot carry their red specs and wait; if more than about 30
  percent of the quarantined reds turn out to be product reds in a
  UI zone, the fix lanes collide with these (the advisor's Q13
  caveat) and the master re-plans the order.
- **The 1023 line.** A 1024px tablet reads tables (the preference
  applies from 1024); the two-line rows end at 1023. Recorded, not a
  risk to mitigate.
- **The sweep's own gaps** (the trigger completeness check with its
  31 failures; the two 390 overflow cells of the report's
  quick-transition popover): harness and report-owner items, ledgered
  in `FINDINGS.md`; a lane is not blocked by them and reports the same
  check honestly.
- **The status-word law bites more than the report.** The compare
  views' `capStatus` and `PairHeader` (D's) and the report's Defects
  tab chip (E's) retire their capitalization when their zones
  migrate; the count capsules keep Allure's word. The owner is
  informed (confirmation 4).
- **What would change the plan:** the owner's answer to confirmation
  1 (one layout: a rebuild); a token drift found in dark or 820; E's
  gate; the red set's product-red share; a lane whose after sheet
  fails a glance question twice (the master re-plans that zone as a
  redesign under the impeccable skill, not a third fix round).
