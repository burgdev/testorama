# web-ui-dashboards Specification (delta)

## MODIFIED Requirements

### Requirement: Quick access is a tab strip
The quick-access set SHALL render as tabs (router-driven anchors with real hrefs) under a `role=tablist` contract: `aria-selected` on the active board only, a roving tabindex, arrow keys moving focus and Enter opening; Alt+ArrowLeft/Right and pointer drag SHALL reorder and persist to the caller's tab list. The default board SHALL carry a muted home glyph and lead; personal boards SHALL carry a muted person glyph (a glyph, never a hue). The active tab SHALL use the nav-active text color, weight 600, and a 2px FULL underline in the intent color (never a side stripe). Tabs beyond the measured width SHALL collapse into a More popover (always present at the wide tier) with a search input, Pinned/Project/Personal sections (name, widget count, pin toggle), and a footer of + New dashboard and Manage dashboards. The More trigger's count SHALL be the number of tabs NOT rendered in the strip: zero or none renders no count and the trigger reads "More" alone; at the narrow tier, where every tab scrolls into view, it SHALL carry no count. The active board's tab SHALL always render in the strip: when its board lies behind the measured prefix, the prefix SHALL yield until the active tab and its ⋯ lie whole inside the scroller (both budgeted beside the More trigger's reserve), and the strip SHALL re-measure when the active board changes. Every board SHALL appear ONCE in the popover and in the compact sheet: a pinned board under Pinned alone, an unpinned board under its scope's section.

The tablist SHALL own tabs and nothing else. At the wide and narrow tiers the strip row (the element the suites know as `dashboard-tabs`) SHALL carry no role; the tablist SHALL be a list element carrying the strip's name and the explicit `role=tablist` whose entries are presentational wrappers holding exactly one tab each; the scroller (the measured prefix's container, the narrow scroll-fade's scroller) SHALL NOT be a list element and SHALL NOT carry a role; the right cluster (refresh cadence, fullscreen, the More trigger, Edit) SHALL be a sibling of the scroller, outside the tablist. The active tab's ⋯ (its context menu's trigger) SHALL render outside the tablist, as the tablist's sibling, positioned after the active tab by the flex order (its box unchanged: 1 px after the active tab), so that every tab's nearest role ancestor is the tablist and no control but a tab lies under it. The active tab's underline SHALL span the tab alone (it ends at the tab's right edge; the ⋯ is a separate control). At the compact tier ON A BOARD ROUTE the chip strip SHALL render the active board's chip first (`aria-selected`, the roving tabindex's stop, its marks kept), then the other tabs in strip order as far as the row fits beside the More trigger, the rest behind More and counted; off a board route every chip renders and scrolls. The chip strip (a `role=tablist` whose children are tabs) and its More trigger (a sibling of the tablist) SHALL keep their shape. The compact More trigger's accessible name SHALL contain its visible text ("More", and the count when one renders) both closed and open. An axe scan of the strip SHALL report zero serious or critical violations at the wide, narrow and compact tiers on a board route.

#### Scenario: The tab context menu
- **WHEN** the caller right-clicks a tab (or opens the ⋯ on the active tab)
- **THEN** the menu offers Set as my default, Set as project default (maintainers, project boards), Unpin, Duplicate, Publish to project (maintainers, personal), Make a personal copy (project boards), Open fullscreen, and Copy link

#### Scenario: The tablist owns tabs only
- **WHEN** a board renders at the wide or narrow tier
- **THEN** the strip row carries no role; the element with `role=tablist` lies inside it and holds, through presentational wrappers, only tabs; no button lies under it; the refresh cadence, fullscreen, More and Edit controls and the scroller lie outside it

#### Scenario: Every tab's tablist is its nearest role ancestor
- **WHEN** the reader walks up from any tab, skipping presentational wrappers and role-less elements (a role is read as the accessibility tree reads it: the explicit attribute, else the implicit role; a bare `ul` is a `list`, never skipped)
- **THEN** the first role met is `tablist`, and no `ul` or `ol` inside the strip lacks an explicit role

#### Scenario: The ⋯ stays on the active tab, outside the tablist
- **WHEN** a board renders in view mode at the wide or narrow tier
- **THEN** exactly one ⋯ renders, the active board's, outside the tablist, 1 px after the active tab and on its line; arrows, Home and End, Enter, Alt+arrows and the drag reorder behave as before; the collapse law (the measured prefix, the active tab always kept) is unchanged

#### Scenario: The count is the hidden count
- **WHEN** a project has five boards and the wide strip fits three of them
- **THEN** the trigger reads "More 2"; when every tab fits, or at the narrow tier, it reads "More" with no count, and its accessible name follows its visible text

#### Scenario: The active tab behind More is budgeted
- **WHEN** six boards render at 1024px, 1150px and 1280px with the active board the last in strip order or the one before it, with short names and again with long ones
- **THEN** the active tab and its ⋯ lie whole inside the scroller at every width, the scroller clips nothing, and the trigger reads "More N" with N the boards not rendered (or "More" alone when every tab fits); a pick from the popover re-measures the strip for the new active tab

#### Scenario: The ⋯ is budgeted wherever the active tab sits
- **WHEN** the active board is the prefix's last member on a wide strip that fits it (seven short names at 1150px, seven long names at 1440px)
- **THEN** the active tab and its ⋯ lie whole inside the scroller, the ⋯'s right edge answers `elementFromPoint` with the ⋯ itself, and the trigger reads the hidden count

#### Scenario: The active tab on a direct load at the narrow tier
- **WHEN** a viewer lands on the last of six long-named boards at 900px, 820px or 700px by a direct load, a reload or an in-app entry
- **THEN** the scroller rests with the active tab whole inside it

#### Scenario: One entry per board
- **WHEN** the active board is pinned and personal and the viewer opens More
- **THEN** the board appears under Pinned alone; the Personal section lists only the unpinned personal boards

#### Scenario: The active chip at 390
- **WHEN** a board of a three-board project renders at the compact tier and the row fits one chip beside More
- **THEN** that chip is the active board's (`aria-selected="true"`, the tab order's stop), the trigger reads "More 2", and the sheet still lists every board (the active one marked) with its pin toggle and the active board's verbs; an axe scan of the strip at 390 reports zero serious or critical violations

#### Scenario: The compact More trigger's name holds its visible text
- **WHEN** the compact tier renders the More trigger on a board with chips behind it, and again with none
- **THEN** its accessible name contains its visible text — "More N" with N the hidden chips, closed ("open the dashboard tools") and open ("close the dashboard tools"), and "More" alone when none hide — and an axe scan of the strip at 390 reports zero serious or critical violations

#### Scenario: The gate is clean on the board
- **WHEN** the a11y gate scans a board at 1440 light
- **THEN** `aria-required-children`, `aria-required-parent` and `list` report nothing on the strip, and the known list gains no entry

### Requirement: The fullscreen board (derived bare, ?nav=0)
A board in zen (`?zen=1`; the legacy `?nav=0` read in place as the alias) SHALL render inside the full shell with the app chrome hidden and with ONE header logic: the tab strip reduced to its tablist (no cadence, no fullscreen, no Edit, no active-tab ⋯; the More trigger only while tabs are hidden), and the slim 40px board bar carrying the active filter summary as READ-ONLY chips (pinned + selected quick values + ad-hoc + time range), a "last updated" stamp with a live dot while auto-refresh runs, and on the right browser fullscreen (`requestFullscreen`, aria-labeled and state-reflecting) but NO Exit of its own: the shell's Exit zen pill SHALL be the one exit. Above 640px the strip's row and the bar SHALL keep the pill's top-right corner free (a reserve the width of the pill's box plus its inset); at 640px and below no reserve is made (the pill sits bottom right). The board's name SHALL print in ONE of the two rows: the active tab names it where the strip renders, the bar where it does not. `&tv=1` SHALL drop the tab strip entirely (the board bar is the only chrome), set `--tor-dash-scale: 1.25` on the board root (widget text, KPI values, and ECharts fontSize multiply, the canvas side in code), hide every interactive affordance (the widget menus), and auto-hide the bar after 3s of no pointer movement (transform/opacity only, 0ms under reduced motion; any movement or keyboard focus brings it back).

#### Scenario: Zen keeps the tabs and one exit
- **WHEN** a board renders at `?zen=1` at 1024px or wider
- **THEN** the strip shows its tabs (and "More" only while tabs are hidden), no cadence, fullscreen, Edit or ⋯; the bar shows the filter chips, the stamp and browser fullscreen, no Exit; the pill overlaps no control; the board's name prints once

#### Scenario: TV mode scales for the room
- **WHEN** the board carries ?zen=1&tv=1
- **THEN** no strip renders, the bar names the board and auto-hides after 3s idle (returning on pointer movement, staying while focused), the board root carries --tor-dash-scale 1.25, and the widget menus are gone

#### Scenario: The bar reserves the pill's corner
- **WHEN** a board renders in zen at 1440px and the viewer measures the bar's last control and the pill
- **THEN** the control's right edge lies left of the pill's left edge; at 390px the bar makes no such reserve

#### Scenario: An old fullscreen board link
- **WHEN** a wall screen opens a board URL with ?nav=0&tv=1
- **THEN** the board renders in zen at the TV scale with no strip, and the exit pill is available

### Requirement: Focus in place and the single-widget embed
The widget `⋯` menu SHALL offer **View larger** (view mode; never in TV mode or on a solo surface), pushing `?focus=<wid>`, that widget rendering across the full board area with the filter bar still active (a route state, never a modal), and Esc or Back returns (a visible exit rides the focus bar; an Esc-only exit is an a11y hole). It SHALL also offer **Copy embed code**, building the same-origin iframe snippet for the widget's standalone page. The standalone route `/projects/:p/dashboards/:id/widgets/:wid` (name `board-widget`, meta.bare) SHALL render ONE widget edge to edge (fetching ONLY that widget) and SHALL name it ONCE: the optional title bar (`?title=0` hides it) carries the title and the widget card's own title yields. When the page is the top document (`window.self === window.top`) the title bar SHALL start with a link reading "‹ <board name>" to the board carrying the page's own filter params and `focus=<wid>` (never `title` nor `theme`); inside a frame the link SHALL NOT render. The page SHALL inherit the board's URL filter grammar (`?v.*`, `?filter`, `?from`/`?to`, the same client-side composition; the server boundary still ANDs on top) and the refresh cadence, and `?theme=light|dark` SHALL force the scheme while the surface is open (restoring the viewer's mode on leave). The tab-strip fullscreen controls (the ⛶ button and the context-menu item) SHALL navigate to the board's zen.

#### Scenario: The widget route inherits the filters
- **WHEN** the widget URL carries ?v.label.platform=im910&filter=env==prod
- **THEN** the single widget request composes (pinned);(quick);(ad-hoc) exactly as the board would, and only that widget is fetched

#### Scenario: The widget page names its widget once and offers its way back
- **WHEN** a viewer opens the standalone widget page as a tab of its own
- **THEN** one title prints (the bar's), and the bar starts with a link to the board at `?focus=<wid>`

#### Scenario: The way back reaches the coarse floor
- **WHEN** the page renders at 390px under a coarse pointer
- **THEN** the link's hit area sweeps 44px tall from `elementFromPoint` (the title bar grows to host the band), and a tap below the link's text returns to the board; under a fine pointer the bar keeps its height

#### Scenario: An embed carries no way back
- **WHEN** the same page renders inside a same-origin iframe
- **THEN** the title bar prints no link to the board

#### Scenario: Focus returns
- **WHEN** a focused widget receives Esc (not consumed by an open menu) or the focus bar's exit, or Back
- **THEN** the full board renders again with no refetch (the data never left)

### Requirement: Labels tell neighbours apart
When the run titles of a trend's axis share a longest common prefix longer than 12 characters, the Auto run label SHALL be the text after it, with a common suffix dropped too, both cuts at word boundaries (the prefix ends before a whole word, the suffix begins at one), so "Synthetic scale fixture (4000 results), run 1/10 (series daily)" reads "run 1/10"; when the shared prefix holds no space (one-token labels such as run references), the prefix cut SHALL fall at its last `-`, `_`, `/` or `:` instead, while the suffix cut keeps the whitespace law; when a cut would leave any label empty the titles stay. THE OUTLIER GUARD: when the whole set's common prefix is 12 characters or less, ONE title SHALL be set aside and the rest stripped by their own common prefix when it exceeds 12 characters and the rest are two or more; the set-aside title SHALL keep its whole title (truncated at the slot, whole in the tooltip); with two unlike titles every title stays. The label SHALL still be truncated at the measured slot, and in the title-and-date composition the title row is the stripped label; the full title SHALL ride the axis tooltip and the run-link strip. A grouped axis SHALL apply the same law within each level-1 band. An explicit author run-label mode SHALL still win.

#### Scenario: Ten runs named alike
- **WHEN** ten runs titled "Synthetic scale fixture (4000 results), run N/10 (series daily)" render their verdict trend on Auto
- **THEN** the labels read "run 1/10" to "run 10/10"

#### Scenario: One run named unlike its neighbours
- **WHEN** the same ten runs render beside one titled "Nightly regression 30/30"
- **THEN** the ten still read "run 1/10" to "run 10/10", and the nightly run's label and tooltip carry its whole title

#### Scenario: Two unlike titles keep every title
- **WHEN** the set holds two titles that share nothing with the rest
- **THEN** every label is its whole title

#### Scenario: One-token references read their tails
- **WHEN** a grouped trend's leaves are the run references "huge-4000-20261203204444-r1", "huge-4000-20261203211502-r1" and "huge-4000-20261204080011-r1" on Auto
- **THEN** the labels read "20261203204444-r1", "20261203211502-r1" and "20261204080011-r1"

#### Scenario: Distinct titles keep theirs
- **WHEN** the titles share no prefix longer than 12 characters, nor does any set of them minus one
- **THEN** the Auto labels are the titles, as before

### Requirement: The KPI states its moment in the house grammar
A KPI tile's as-of line SHALL read the scope and the relative time of the value's run, "Latest run · 10h ago" (`relTime`), never a bare `toLocaleString()` and never the absolute time in the line; the house absolute time (`absTime`) SHALL ride the line's `title`. With no run behind the value (`createdAt` 0) the line SHALL be empty and carry no title. A KPI count SHALL print through `toLocaleString()` with the `.tor-nums` class ("4,000", never "4000"); a ratio keeps one decimal and its percent sign.

#### Scenario: The as-of line
- **WHEN** a KPI tile describes a run created (`createdAt`, the field the subline reads) at 21:10:53 on 3 December 2026, ten hours earlier, in an en-US locale
- **THEN** its as-of line reads "Latest run · 10h ago" and its title reads "Dec 03, 2026, 09:10 PM"

#### Scenario: The count
- **WHEN** a KPI tile's value is 4000
- **THEN** it prints "4,000"

## ADDED Requirements

### Requirement: The widget's marks take a row by tile width
A chart widget's header marks ("Ignores time range", "grouped by …", "your view: …") SHALL sit inline with the title while the tile's inline size is 480px or more (the shrink budget and the title's floor as before), and SHALL take their own row under the title, whole, under 480px: the tile is a named size container and the switch is a container query (the compact tier's mark row's grammar), never a media breakpoint. The full text SHALL ride each mark's `title` at every size.

#### Scenario: Three marks on a six-column tile
- **WHEN** a tile 292px wide carries "Ignores time range", "grouped by verdict › env.os" and "your view: Lines"
- **THEN** the three marks print whole on a row under the title, and the tools keep their place on the title's line

#### Scenario: Two marks on a full row
- **WHEN** a tile 1170px wide carries two marks
- **THEN** they sit inline after the title, untruncated

### Requirement: A grouped value reads through its anatomy
Where a dashboard or the Test runs list renders a grouping level's value in DOM (the table form's key cell, the group head's label), a `verdict` level's value SHALL print the status dot and the lowercase palette word (`TorStatusLabel`'s grammar, L36), never a bold mono value; any other level's value SHALL print as text. The helper `groupValueStatus(levelKey, value)` SHALL answer the palette word for a verdict level's value and null for every other level. In the table form below 640px, when the last level's value appears on more than one row, the key cell SHALL carry a second, muted line naming the levels above it joined `›`; a value unique in the table SHALL carry no second line; the cell's `title` SHALL keep the whole path.

#### Scenario: A verdict level in the table
- **WHEN** a grouped verdict trend renders as a table with the verdict as a level
- **THEN** each verdict cell shows the status dot and the word (failed, passed, unstable, no results), and a lifecycle level's cells show plain text

#### Scenario: A verdict level on the Test runs list
- **WHEN** the Test runs list groups by `verdict`
- **THEN** each group head prints the dot and the word at the wide table and at the compact row, and a lifecycle level's heads print plain text

#### Scenario: The compact table tells repeating keys apart
- **WHEN** the compact table groups by `platform › verdict` and "failed" appears on several rows
- **THEN** each of those cells carries a second line naming the platform, and a verdict appearing once carries none

### Requirement: The builder names a tile once
In edit mode the grid's preview tiles SHALL render no title row of their own: each tile's edit bar (its grip, its name and its configure, duplicate and remove verbs) is the tile's one name, and the preview shows the widget's body only. View mode SHALL render the title row as before. The edit bar's narrow-tile law (no title below `EDIT_BAR_MIN`, the identity riding the gridcell's aria-label) SHALL be unchanged.

#### Scenario: Edit mode
- **WHEN** a board with five titled widgets renders in edit mode at 1440px
- **THEN** each tile prints its title once, in the edit bar, and no preview header prints it again

### Requirement: Manage spans the page
The dashboards manage page SHALL take the content column's full width under the strip (no cap on its root), so the header's primary action ("New dashboard") ends at the strip's right edge, the List anatomy's law; its template picker SHALL keep a 920px frame (three across at 1440). The landing keeps its empty state's 920px frame. The template chips SHALL wear the registered `plus` glyph through `TorIcon`, never a text "+": Manage's template row and the picker card's count line alike.

#### Scenario: Manage at 1440
- **WHEN** the manage page renders at 1440px with the strip above it
- **THEN** the New dashboard button's right edge aligns with the strip's rightmost control's, and each template chip starts with the plus glyph

#### Scenario: The picker keeps its frame in both pages
- **WHEN** the manage page or the landing renders its template picker at 1440px
- **THEN** the cards lay three across inside a 920px frame, and no card or chip prints a text "+"
