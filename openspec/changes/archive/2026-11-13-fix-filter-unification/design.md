# Design: fix-filter-unification (one filter, every surface)

Status: UX ruling (claude-opus-5-5, 2026-11-13), for the owner to accept
or amend. References: `DESIGN.md` (tokens, radius, motion, copy laws),
`PRODUCT.md` ("Ask anything": RSQL over every dimension), the impeccable
skill (states, motion, a11y). Every number below is a token or is
derived from tokens. New tokens are layer-3 aliases in
`web/src/styles/tokens.css`, recorded in DESIGN.md before code.

## 0. Findings that shape the ruling

1. **The height bug, measured from the stylesheet** (FilterBuilder.vue
   1745-1842; body is 15px with line-height 1.5; buttons get no global
   font reset):

   | Item | Font | Box | Rendered height |
   |---|---|---|---|
   | `.add-btn`, `.bar-btn`, `.fb-input` | n/a | `height: 24px` | **24.0** |
   | `.chip.value` | 13px x 1.5 = 19.5 | +2+2 pad, +1+1 border | **25.5** |
   | `.chip.field` | `font: inherit` resets the 13px to **15px** x 1.5 = 22.5 | +2+2 pad, no border | **26.5** |
   | `.conn` (and/or) | UA button font (system face, not Plex), 12px, `line-height: normal` ~1.2, italic | +1+1 pad, no border | **~16.5** |

   That gives four heights on one line. The connector is about 10px shorter
   than the chips, and it is the only item that renders in the UA system
   font. The field chip also pushes the bar to 26.5+6+2 = **34.5px**, so
   the bar is not even `--tor-control-h` (32). The root cause is that
   heights come from the line box (font size x line-height + padding), not
   from a declared height.
2. **"Settings-defined" already exists server-side, in two places:**
   label kinds (`label_kinds`, non-hidden rows, drafts flagged) and
   property keys (`property_keys`, PropertyTypeRegistry). `filter_groups`
   is the saved-filter FOLDER list, not a field registry. Built-in fields
   (verdict, lifecycle, ...) are the schema and are always offered.
3. **Real prefixes vs virtual groups.** Some keys really carry a dotted
   prefix: `label.*`, `build.*`, `executor.*`, `milestone.*`, `testrun.*`
   (result context). Built-ins (`verdict`, `created`) and
   environment.properties keys (`os`, `browser`) are bare. The server's
   `resolveTestRun` treats ANY unknown key as a property. An invented
   `run.verdict` would therefore silently match nothing instead of
   failing. **Ruling: namespaces are a picker grouping. The token always
   shows the true RSQL key. A real prefix is dimmed, and no fake prefix
   is ever invented.**
4. **Labels on testrun lists are not a server dimension.** In testrun
   context `label.x` falls back to a property named `label.x`. The current
   builder offers Labels there anyway, which is a silent-empty trap. This
   ruling hides it (matrix §5).
5. Saved filters already carry `scope: personal | group | project` and a
   **per-viewer** `favorite` flag. Quick favorites need no new storage
   for the personal half.

## 1. Component anatomy

One component, `TorFilter` (FilterBuilder's successor), plus one
satellite, `TorFilterQuickChips`. SavedFiltersMenu, the
CompareFilterBar input, and the ad-hoc search inputs retire into these.

```
TorFilter (layout="bar", at rest: exactly one line, 32px)
+--------------------------------------------------------------------------------+
| [* Linux nightly (me)] and [label.platform =][linux][x] or [verdict =][failed] [+3] [+] Add filter...  [save][expand][?] |
+--------------------------------------------------------------------------------+
  named token               connector  field chip   value chip                overflow add input              actions

TorFilterQuickChips (outside the input, page toolbar or dashboard bar)
  [Linux] [Windows] [Failed on main (me)] [Nightly] ... [More 14 v]
```

### 1.1 New tokens (layer 3, tokens.css)

```css
:root {
  --tor-filter-token-h: 24px;          /* EVERY inline item in the bar */
  --tor-filter-gap: var(--tor-space-1);/* 4px, both axes */
  --tor-filter-pad-y: 3px;             /* 24 + 3+3 + 1+1 border = 32 = --tor-control-h */
  --tor-filter-pad-x: 6px;
  --tor-filter-line: calc(var(--tor-filter-token-h) + var(--tor-filter-gap)); /* 28px per extra line */
  --tor-filter-lines-max: 3;           /* bar layout, while editing */
  --tor-filter-max-h: calc(var(--tor-control-h) + (var(--tor-filter-lines-max) - 1) * var(--tor-filter-line)); /* 88px */
  --tor-filter-max-w: 560px;           /* host-overridable */
  --tor-filter-chip-max-w: 240px;      /* text ellipsis inside any chip */
  --tor-filter-quick-h: 28px;          /* standalone quick chips: a 28px target in a 32px row */
  --tor-filter-picker-w: 480px;        /* two-pane picker; 152 nav + 328 list */
  --tor-filter-picker-nav-w: 152px;
  --tor-filter-picker-row-h: var(--tor-control-h); /* 32px rows */
  --tor-filter-picker-max-h: 420px;
  --tor-filter-dialog-w: 640px;
}
```

### 1.2 The bar (`layout="bar"`)

* Box: `min-height: var(--tor-control-h)`, `padding: var(--tor-filter-pad-y)
  var(--tor-filter-pad-x)`, `gap: var(--tor-filter-gap)`, 1px
  `--color-border-default`, `--tor-radius-control`, `--color-bg-raised`,
  `align-items: center`.
* Order: named tokens, then field/value pairs with connectors, then the
  overflow counter, `+`, the input (flex 1, `min-width: 96px` at rest and
  140px while editing), and actions.
* **Actions: Save, Expand, Help** (24x24, `--color-icon-muted`). The
  power-mode toggle moves into the dialog (§2.3). Typing raw RSQL in the
  input still works, as today.

### 1.3 Tokens (one height law)

Every direct child of the bar is `height: var(--tor-filter-token-h);
box-sizing: border-box; line-height: 1; flex: none; font: inherit;`.
Text sizes are set after the `font: inherit` reset, never before it.
This fixes the field-chip bug.

| Token | Font | Fill / border | Padding | Notes |
|---|---|---|---|---|
| **Field chip** `[label.platform =]` | `--tor-text-xs` (13) | `--color-control-bg-hover`, **1px transparent border** (reserves the same box as bordered chips) | `0 6px 0 8px` | real prefix `label.` in `--color-text-muted`, key in `--color-text-primary`; op glyph mono `--tor-text-2xs` (12) muted; ellipsis at `--tor-filter-chip-max-w` |
| **Value chip** `[linux x]` | 13 | `--color-accent-bg-subtle` / `--color-accent-border` / `--color-intent-primary-text` | `0 2px 0 8px` | the x is a 20x20 hit area with TorIcon `x` 11 (the literal "x" glyphs in no-value/any-value become TorIcon too) |
| **Empty value** `any value` / `no value` | 13 | `--color-control-bg` / `--color-border-subtle`, muted text | same | |
| **Raw chip** | mono 13 | `--tor-chip-bg` / `--tor-chip-border` | same | unparsed RSQL, kept verbatim |
| **Connector** `and` / `or` | **13, weight 500, roman (no italic), Plex via `font: inherit`** | `and`: transparent 1px border, `--color-text-muted`. `or`: **1px `--color-border-default` border**, `--color-text-secondary` | `0 6px` | OR is a structural break, so it gets the stronger box. The difference is word + border, never color alone |
| **Next connector** | 13 | 1px **dashed** `--color-border-default` | `0 6px` | unchanged meaning |
| **Named token** (§3) | 13, name weight 600 | `--color-bg-overlay`, 1px `--color-border-strong` | `0 2px 0 6px` | |
| **Overflow counter** `+3` | 13, tabular-nums | `--color-control-bg`, 1px `--color-border-subtle` | `0 8px` | rest state only |

Hover: chips and connectors take `--color-row-bg-hover`. Connector hover
also adds a solid `--color-border-strong` border.
Focus-visible: `outline: 2px solid var(--color-focus-ring);
outline-offset: 1px` on every token. The current `-1px` offset paints
inside a 24px box and disappears on accent fills.

**Gate** (part of the change's tests): a component test that, for every
token type in both themes and in `.tor-type-v1`, asserts
`getBoundingClientRect().height === 24` and the bar `=== 32` with one
line. Any drift fails CI, so the bug cannot return quietly.

## 2. Multi-line ruling (owner question 1)

**Ruling: one line at rest, grow in an overlay while editing (cap 3
lines, then internal scroll), and an explicit Expand dialog for big
queries.** Each of the three options the owner listed has its place.
Each applies in exactly one state.

### 2.1 Rest (not focused, no popover open): one line, 32px, never wraps

* Tokens that do not fit collapse behind the **`+N` overflow counter**
  (measured with a ResizeObserver, the same approach as the dashboard
  tab strip). Hidden tokens are removed from the end; named tokens are
  hidden last.
* No horizontal scroll. A scrolled bar hides state with no affordance
  and fights trackpad page gestures. The counter tells the truth: "3
  more conditions are active".
* `+N` has `aria-label="3 more conditions, show all"`. Clicking it
  focuses the bar, which enters 2.2.
* The page layout never moves. The topbar stays at 48px, and tables do
  not jump when a chip is added.

### 2.2 Editing (focus-within, or any picker/condition popover open): grows down as an overlay

* The host slot keeps a 32px placeholder. The editing bar is
  `position: absolute; inset-inline: 0; top: 0`, `z-index: 40` (below
  the 41 popover layer), `--color-bg-overlay`, `--tor-shadow-md`, and a
  `--color-border-strong` border. It wraps freely.
* Height grows by one `--tor-filter-line` (28px) per row up to
  `--tor-filter-max-h` (88px = 3 lines). Beyond that the token area
  scrolls vertically (`overflow-y: auto`, thin 8px scrollbar). The input
  row stays pinned to the bottom line with `position: sticky; bottom:
  0`, so the place you type never scrolls away.
* Motion: reveal with `clip-path: inset(0 0 calc(100% -
  var(--tor-control-h)) 0)` going to `inset(0)` over
  `--tor-motion-fast` (120ms) `--tor-ease-out`. This is clip only, never
  `height` (no animated layout). Reduced motion: the tokens are already
  0ms, so the reveal is instant.
* Leaving (blur with no popover open, or Esc twice) collapses back to
  2.1 instantly. The collapse has no animation because the user's
  attention has already moved on.

### 2.3 Expand dialog (opt-in, never automatic)

* Opened by the **Expand** action (`maximize` icon, 24px) or
  `Ctrl/Cmd+Shift+F` while the bar has focus. It is never opened
  automatically. DESIGN.md's ban on modal-as-first-thought holds: the
  dialog is the escape hatch for long OR-heavy queries.
* Dialog: `--tor-filter-dialog-w` (640) wide, `max-height: 80vh`,
  `--tor-radius-popover` (8), `--tor-shadow-overlay`, focus trap
  (`useFocusTrap`).
* Body, top to bottom:
  1. The same `TorFilter` in `layout="block"`, uncapped.
  2. The **RSQL lane**: a multi-line mono `--tor-text-sm` (14) textarea,
     3 to 10 rows auto, two-way synced with the tokens. This replaces
     the old in-bar power mode. Parse errors show inline under the lane
     (§6).
* Header: "Filter test runs" (the context noun). Footer: Help (link),
  **Cancel**, **Apply** (primary). `Ctrl/Cmd+Enter` applies and Esc
  cancels. The dialog edits a DRAFT. The bar applies live, but the
  dialog does not, because complex edits should not refetch the table
  on every keystroke.

### 2.4 Block layout (`layout="block"`, side panels and forms)

WidgetConfigPanel and DashboardSettingsPanel embed the filter in a
form, where reflow is expected. Tokens wrap in-flow up to 5 lines
(`calc(32px + 4 * 28px)` = 144px), then scroll. There is no overlay and
no `+N`.

## 3. Favorites and templates as names (owner question 4)

### 3.1 The named token

```
[ bookmark(12)  Linux nightly  person(12)  x ]   24px
```

* Leading **bookmark** glyph (12, muted): it marks a saved filter, so it
  never reads as a field.
* **Name**: `--tor-text-xs`, weight 600, `--color-text-primary`,
  ellipsis at `--tor-filter-chip-max-w`.
* **Scope glyph** (trailing, muted, 12). This follows the dashboards'
  "marks are glyphs, never hue" law:
  personal = person glyph, group = people glyph, **project = no glyph**
  (the shared default reads plain, like project boards).
  `title`/aria include the scope in words: "Linux nightly, personal
  filter".
* **Edited mark**: if the expression was changed from the saved
  definition, `edited` appears after the name (`--tor-text-2xs`,
  `--color-text-muted`, no italic).
* x removes it from the query.

### 3.2 Semantics: the name is a lens, the expression is the truth

* The URL keeps the **full expanded RSQL** in `?filter=`, plus
  `?saved=<id>[,<id>]` as annotations. TestRunsView already patches
  `{filter, saved}` in one navigation.
* The bar collapses a top-level AND-term (whole query, or one
  parenthesized group `(...)`) into a named token when its normalized
  RSQL equals an annotated saved filter's `filter`. Annotated ids win
  over unannotated matches. If the saved filter was deleted or changed,
  the link still works and degrades to plain tokens. Shared URLs never
  break.
* Applying a favorite adds `(<expr>)` with the context connector (§4.3)
  and its id annotation.

### 3.3 The named card (click the name)

A popover (`--tor-radius-popover`, 360px wide, focus-trapped) shows:

* Name, scope line ("Project filter, by Tobias Burgherr", no em dash),
  and the read-only mono RSQL.
* **Edit expression**: an embedded `TorFilter layout="block"` on a
  draft. Changes preview live in the list. Then:
  - **Update "Linux nightly"**, which needs write permission on that scope
  - **Save as new...**
  - **Revert**
* **Rename**, **Scope** (segmented Personal / Group / Project; options
  you cannot use are disabled with a reason, for example "Needs
  maintainer access to share with the project", following the dashboards
  permission model), **Show as quick filter** toggle (= the per-viewer
  `favorite`), **Remove from query**.

### 3.4 Save flow (bar Save action)

Popover: Name (required), Scope segmented (default Personal), Folder
(existing filter_groups), "Show as quick filter" checkbox (default on).
After Save, the expression tokens are replaced in place by the named
token, using a 120ms opacity crossfade. The disabled Save title becomes
"Build a query first to save it". This also removes the current em
dash.

## 4. Quick favorites outside the input (owner question 2)

### 4.1 Placement (density vs reach)

| Surface | Where | Why |
|---|---|---|
| **Test runs** | Page toolbar row under the topbar, left-aligned. It replaces the SavedFiltersMenu slot | one click from the table, never inside the 560px bar |
| **Cases** | same as Test runs | same pattern, same muscle memory |
| **Dashboards (board)** | Inside DashboardFilterBar's 40px row, after pinned + quick-dropdown chips, before "+ Filter", behind a 1px x 16px `--color-border-subtle` divider | one filter row per board, no second row |
| Dashboard TV (`?tv=1`) | hidden | kiosk, no interaction |
| Compare views | The existing toggle chips (CompareFilterBar's Allure Counter islands) ARE quick chips: `TorFilterQuickChips` with a `count` slot | parity: Counter reused, not reinvented |
| Everything else | none | favorites stay reachable in the picker's Saved group |

### 4.2 Anatomy and states

* Chip: `height: var(--tor-filter-quick-h)` (28), `padding: 0 10px`,
  `--tor-radius-control` (6, never pill. Pill is for status capsules
  and toggles only), `--tor-text-sm` (14), 1px `--color-border-default`,
  `--color-bg-raised`. Scope glyph trailing as in §3.1. Gap
  `--tor-space-2`.
* **Pressed** (its expression is active in the query): `aria-pressed="true"`,
  `--color-accent-bg-subtle` fill, `--color-accent-border`, text
  `--color-nav-item-text-active`, plus a leading 12px check glyph. The
  check means it is never color alone. Fill transition 120ms.
* **Count** (optional, compare and dashboards): Allure Counter island
  trailing.
* **Visible count**: up to **6** (the same cap as dashboard quick
  menus), further limited by measured width. The rest goes into a
  **More** popover whose count is the total. The More popover is
  searchable, with sections Personal / Group / Project, a pin toggle per
  row, and the footer "Manage saved filters" (settings). It follows the
  dashboards More grammar.
* **Which ones**: project quick list first, then the viewer's favorites,
  de-duplicated. The project quick list is an ordered `string[]` of ids
  (at most 6) in project settings under `quick_filters.<context>`,
  maintainers only, using the `dashboard_tabs` KV pattern. Viewer
  favorites use the existing per-viewer flag.

### 4.3 Combining (the "platform linux and windows" case)

* Clicking an unpressed chip adds its named token. **Connector rule:**
  if the new expression references exactly the same key set as an
  already-active named token (both are only `label.platform` or only
  `os`), they join with **or**. Otherwise they join with **and**. The
  result is always visible as a connector pill in the bar, and one click
  toggles it. Linux plus Windows therefore gives "Linux or Windows", not
  an empty AND.
* Clicking a pressed chip removes its named token and annotation.
* Keyboard: the row is a toolbar (`role="toolbar"`, roving tabindex;
  arrow keys move; Space/Enter toggles).

## 5. Context-awareness: the per-surface matrix (owner question 5)

### 5.1 Namespace inventory (picker groups, in this order)

| Group | Keys (true RSQL) | Source / registry |
|---|---|---|
| **Saved** | named filters + templates for this context | saved_filters (scope + favorite) |
| **Status** | `verdict`, `flaky`, `known_fails`, `new_fails`, `passed` ... `total`, `success_ratio` | built-in testrun |
| **Run** | `lifecycle`, `created`, `start`, `finished`, `title`, `group`, `external_ref`, `id` | built-in testrun |
| **Milestone** | `milestone`, `milestone.status`, `milestone.isnull` | built-in |
| **Build** | `build.name`, `build.order`, `build.url` | executor.json properties, registered in property_keys |
| **Executor** | `executor.name`, `executor.type` | executor.json properties |
| **Env** | environment.properties + CLI/API properties **present in property_keys** (bare keys: `os`, `browser`) | property_keys registry |
| **Label** | `label.<kind>`, non-hidden label_kinds (drafts tagged `draft`) | label_kinds registry |
| **Result** | `status`, `name`, `full_name`, `duration`, `start`, `stop`, `retry`, `flaky`, `flaky_hint`, `latest` | built-in result |
| **Text** | `message`, `trace` (full-text) | built-in result |
| **Case** | `current_status`, `muted`, `flaky`, `runs`, `first_seen`, `last_seen`, `id`, `stable_key`, `key_kind`, `name`, `full_name` | built-in case |
| **People** | `owner`, `reviewer`, `watcher`, `member`, `comment` | case collaboration |

Only keys from these lists are offered. A property seen at ingest but
not registered in property_keys is **not** offered. If such a key is
typed raw, the server stays the parser of record and the token renders.
Its field chip gets a trailing muted `?` glyph and the title "Not
defined in project settings".

In result context (case history), testrun groups use their real
`testrun.` prefix (`testrun.build.name`). The prefix is dimmed like
any real prefix.

### 5.2 Matrix (`context` prop -> groups)

| Surface | `context` | Saved | Status | Run | Milestone | Build | Executor | Env | Label | Result | Text | Case | People |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Test runs | `testruns` | Y | Y | Y | Y | Y | Y | Y | - (4) | - | - | - | - |
| Dashboards board bar, widget config, dashboard settings (testrun source) | `dashboard` | Y | Y | Y | Y | Y | Y | Y | - | - | - | - | - |
| ... same, widget with results source | `dashboard-results` | Y | - | - | Y | Y | Y | Y | Y | Y | Y | - | - |
| Cases | `cases` | Y | - | - | Y (case) | - | - | - | - | - | - | Y | Y |
| Case detail (history across runs) | `case-history` | Y | - | - | Y | Y | Y | Y | - (constant per case) | Y | Y | - | - |
| Inside a testrun (report results filter) | `run-results` | Y | - | - | - | - | - | - | Y | Y | Y | - | - |
| Report tree history filter | `run-history` | - | - | - | Y | Y | Y | Y | - | Y (status) | - | - | - |
| Run compare / defect compare | `compare` | - | - | - | - | - | - | - | Y | Y | - | - | - |
| Defects, Milestones, Space, Dashboards manage | `mode="text"` | name/text search in the same 32px shell (search glyph, input, clear); quick chips where the surface has toggles (Milestones: Open / Released / Archived). RSQL mode arrives when the server exposes the entity's fields |

"Inside a testrun, properties are constant" is the owner's example. That
is the `run-results` row: no Status, Run, Milestone, Build, Executor or
Env. (4) Labels on testrun lists need a server "any result with label"
predicate. Until that exists they are hidden, not offered as a
silent-empty trap. This is a recorded follow-up.

**API.** `<TorFilter v-model:filter context="testruns" :saved="ids"
layout="bar|block" mode="rsql|text" />`. The context table lives in one
module, `web/src/lib/filterContexts.ts`. No component infers context
from `route.name` (that is the current `onCases` hack).

## 6. Grouped picker (owner question 3)

**Ruling: a two-pane picker.** The left pane is the namespace nav and
the right pane is the fields of the selected group. While you type, it
becomes one sectioned result list across all groups. This is "select it
from the group" at rest, with type-ahead that never makes you pick a
group first. It replaces today's two-step drill (step 0 groups, then
step 1 fields), which hides the fields behind a click and loses your
place.

```
+-- 480px ---------------------------------------------------+
| [search: "plat"                                          ] |  32px, --tor-text-sm
+-----------------+------------------------------------------+
| Saved        2  | LABEL                                  1 |  sticky section header
| Status       0  |  label.platform    Platform     enum     |  32px rows
| Env          1  | ENV                                    1 |
| Label        1  |  platform_ver      Platform ver  text    |
| Build        0  |                                          |
+-----------------+------------------------------------------+
  152px nav (counts = matches; 0 dims, stays visible)
```

* **Nav rows**: 32px, `--tor-text-sm`, count right-aligned and tabular.
  Active = `--color-nav-item-bg-active` + `--color-nav-item-text-active`,
  the same as the app nav. While searching, zero-match groups dim to
  `--color-text-muted` and are skipped by the keyboard.
* **Field rows**: 32px. Key in mono `--tor-text-xs` (real prefix muted),
  display name `--tor-text-sm` secondary, type tag (`text / number /
  date / enum / bool`) `--tor-text-2xs` muted. Active row =
  `--color-control-bg-hover`. Draft label kinds carry a `draft` tag.
* **Section headers** (search mode, or Saved at rest): `--tor-text-2xs`
  uppercase, 0.06em tracking, `--color-text-muted`, `position: sticky`.
* **Type-ahead.** Matches go across all groups. Ranking: key prefix
  match, then display-name prefix match, then substring. Typing a group
  prefix that ends in `.` (`label.`, `env.`, `build.`) **scopes** to that
  group: the nav selects it and the rest filters inside it. Backspace
  over the dot clears the scope. `env.` is a picker shortcut only and is
  never written into RSQL (§0.3).
* **Keyboard.** Focus starts in search. Up/Down move through field rows
  (crossing sections). `Ctrl+Up/Down` or `PageUp/PageDown` switch group.
  Enter picks the field and replaces the right pane with the **value
  step** (breadcrumb "<- label.platform", value search, checkbox values,
  op submenu, No value). Backspace on an empty value search goes back.
  Esc clears the scope first, then closes.
* **ARIA.** The search is `role="combobox"` controlling a
  `role="listbox"` with `role="group"` sections (`aria-labelledby` =
  header). The nav is a list of buttons with `aria-controls` pointing at
  the listbox.
* **Narrow** (popover would exceed `100vw - 48px`, or `layout="block"`
  in side panels): a single column. The nav becomes a horizontal
  scroll strip of 24px group chips above the list. The behavior is
  otherwise the same.
* Motion: the popover enters with opacity plus `translateY(4px -> 0)`
  over 120ms, and the pane switch crossfades over 120ms. Never
  height.

## 7. Interaction states (the whole component)

| State | Bar | Tokens / other |
|---|---|---|
| Empty, rest | `--color-border-default`; placeholder "Filter test runs" (context noun) | |
| **Active filter**, rest | border `--color-accent-border` (the one accent mark that says the list is filtered; under 10% of the surface) | `+N` if overflowing |
| Hover | border `--color-border-strong` | token hovers per §1.3 |
| **Focus / editing** | overlay (§2.2), border `--color-border-strong`, `--tor-shadow-md`; the filterEdit store pauses live table patches (existing contract) | input placeholder "Add field or saved filter..." |
| Keyboard focus on a token | `2px --color-focus-ring`, offset 1px | Backspace on empty input focuses the last token. Backspace again removes it. Left/Right walk the tokens |
| **Error** (server 400 / parse) | border `--color-intent-danger-border` **plus** an inline line under the bar (overlay) with the warning icon and text: what happened + what to do: "Unknown field labl.os. Pick a field from the list or fix the spelling." | the offending token: dashed `--color-intent-danger-border`, warning glyph 12 (never color alone); the list keeps the last good result, marked stale with RefreshStaleNote |
| Read-only (dashboard pinned) | n/a | lock glyph, muted, no x (existing pinned-chip grammar) |
| Disabled action | 40% opacity is banned for meaning: disabled actions keep a `title` reason | |

Copy laws: no em dashes anywhere in UI strings (fixes the current
save-title). Fragments over sentences in chips. Everything is at least
12px (`--tor-text-min`), including the op glyph and type tags.

## 8. How the laws apply (checklist for the lane)

* **DESIGN.md tokens**: only `--color-*` / `--tor-*` from §1.1 and the
  existing set. No raw px font sizes (`tor/no-raw-font-size`). Radius 6
  for chips (never pill). Popover 8. Shadows md/overlay.
* **Motion**: 120ms ease-out-quart; clip-path/opacity/transform only;
  `prefers-reduced-motion` zeroes via the existing token override.
* **A11y**: AA pairs in both themes (accent-subtle + primary-text is
  already measured). Status never color-alone (connectors are words,
  pressed has a check, errors have a glyph). Full keyboard flow per §6/§7.
* **Allure parity**: compare toggle chips keep the Allure Counter island.
  Inside the composed report (`.tor-type-v1`) the token height stays 24
  and only the text tokens shrink. The awesome tree's own search and
  status toggles are untouched (oracle surface).
* **Vocabulary**: testrun/testcase everywhere.
* **Bans**: no side-stripe accents, no modal-first (the dialog is opt-in),
  no nested cards (the named card is a popover, not a card in a card).

## 9. Visual verification (owner: "verify and test all this visually")

Screenshot set, light + dark, reviewed by a vision-capable reviewer:

1. Bar at rest: empty / 2 tokens / overflow `+N` / named token, on Test
   runs, Cases, Case detail, report results, dashboard bar.
2. Height proof: one line with field, value, empty, raw, and, or, next,
   named, `+N`, `+`, input, all on a 24px baseline grid overlay.
3. Editing overlay at 1, 3 and 5 lines (scroll), with the topbar
   unmoved.
4. Picker at rest (Label group), searching "plat", scoped `label.`,
   value step, and narrow variant.
5. Named card (view, edit, permission-disabled scope). Save popover.
6. Quick chips: rest, pressed, Linux + Windows giving `or`, More
   popover, in dark.
7. Error state with an offending token.
8. Expand dialog with the synced RSQL lane.
9. Text-mode shell on Defects / Milestones.
10. Compare bar pair (ours vs awesome) per allure-parity.

## 10. Recorded follow-ups (not in this ruling's scope)

* Server: an "any result with label" predicate on testrun lists, which
  unlocks Label in `testruns` and `dashboard`.
* Server: a `GET /fields?context=` endpoint returning the §5 groups
  from the registries, so the client table in `filterContexts.ts`
  becomes a fallback only.
* Server: defect/milestone RSQL fields, moving those surfaces from
  text mode to rsql.
* Project setting `quick_filters.<context>` (§4.2) shape validation,
  the same as `dashboard_tabs`.

