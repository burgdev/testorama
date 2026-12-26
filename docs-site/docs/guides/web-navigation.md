---
description: How opening, Back and Esc work everywhere — the ladder, zen, keyboard keys, shareable fullscreen links, and what the URL flags mean.
---

# Web navigation: open, Back, Esc

Every screen in Testorama follows one navigation model. Once you know
the ladder, you know how every dialog, sheet and fullscreen behaves —
on the keyboard and on a phone.

## The three ways things open

| What you do | What happens | What Back does |
|---|---|---|
| Open a run's report, a defect, a case | **Navigate** — you go to that entity's page | returns you to where you were, filters and scroll intact |
| Pick a row in a list (results tree, defect registry, cases) | **Select** — the choice lands in the URL | returns to the list in **one step**, however many rows you stepped through |
| Peek at something on top (a card, a dialog, a fullscreen view) | **Layer** — it opens over the page | closes the top layer and **stays on the page** |

The important consequence: **Back never loses your place.** Opening
ten results in a row still costs one Back to get back to the overview.

## The ladder

Surfaces pick the lowest rung that fits:

1. **Peek** — hover or click an id for a card (seconds)
2. **Inline expand** — detail that belongs inside the list
3. **Pane / sheet** — the master-detail split; on a phone the detail is a full-screen sheet with a `← Back`
4. **Dialog** — acting: a form, an irreversible confirmation
5. **Fullscreen** — one artifact in the whole viewport (a long traceback, an attachment)
6. **Zen** — a whole surface without app chrome

### Esc and Back

- **Esc** closes the top layer. Press it again for the next one down.
- A text field with a value consumes the first Esc to clear itself —
  Esc never yanks focus out from under your typing.
- **Back** closes one layer per press. A dialog is closed by Back even
  though it is never in the URL; a sheet or a fullscreen closes because
  its state leaves the URL.
- If a layer holds **unsaved input**, closing it (Esc, Back, a click
  away) asks inline: *Discard changes?* — nothing is ever thrown away
  silently, and the browser's own popup is never used.

### Shareable fullscreen links

Fullscreen views put their state in the URL — `?fs=trace:RUN…` — so
"look at this trace" is a link you can paste. Following one and
pressing Back lands on the page the artifact came from, not outside
the app.

## Tab titles

Every screen names itself in the browser tab, so two runs open side by
side, and the entries of your history, can be told apart. The title
reads the page first, then the project, then Testorama:

| You are on | The tab says |
|---|---|
| the test runs of the project `demo` | Test runs · demo · Testorama |
| a run | Nightly #141 · demo · Testorama |
| a test in that run | api/login · Nightly #141 · demo · Testorama |
| your preferences | Appearance · Preferences · Testorama |

Until a name has loaded, the title shows the short id (`RUN-…`,
`CASE-…`) or the page's noun.

An address that matches no page says so, and links the projects and a
second way out: the project you visited last, or your start page.

## Zen

Zen hides the app chrome (side navigation, top bar) so a surface —
the report, the defects registry, a dashboard, compare — gets the
whole screen. The page itself is untouched: your selection, open
tabs, filters and scroll position all survive.

- **Enter**: the *Zen* toolbar button, the `f` key, or a `?zen=1` link
- **Exit**: the *Exit zen* pill (top right), `f` again, Esc (when
  nothing is layered above), or Back
- Not sticky: a fresh visit always starts with the chrome on

Dashboard wall screens have used `?nav=0` for this for a long time —
those links keep working forever (they are read as zen); new ones can
spell it `?zen=1`. The TV scale stays its own flag: `?zen=1&tv=1`.

While you are in zen, notifications wait: background toasts ("3
testruns finished") queue instead of interrupting and replay once
you exit zen.

## Live updates while you read (rolling out)

> The pieces below arrive surface by surface (the runs list and the
> defects registry first). If your instance doesn't show one yet, it
> is on the way.

Lists that update in the background never move under you:

- **Things changing on screen** update in place — a running testrun's
  counts tick, a finishing run's status capsule crossfades. No popup,
  no scroll jump.
- **New rows** (a testrun that just started, a fresh defect) never
  shift the list while you are scrolled into it. They collect in a
  **"3 new testruns · Show" pill** pinned at the top of the list;
  clicking it inserts them and scrolls you to where they landed.
  Scrolling back to the top does not reveal them on its own — the
  reveal is always your click. While you sit at the very top of a
  list (and are not hovering it), new rows appear directly with a
  one-time highlight.
- **The open entity**: if a defect you have open changes underneath
  you, the page updates in place with a quiet "Updated just now ·
  Show changes" line in its header. If you were **editing** when it
  changed, nothing is overwritten: an inline "This defect changed.
  Reload · Keep editing" banner asks which version you want.

A small dot next to a surface's title says whether live updates flow:
the green dot pulses while they do, and turns muted with
"Live updates paused, retrying" while the connection recovers (the
page keeps working — you see the last loaded data, and a refresh
note offers to fetch it now).

## The user menu

When you are signed in, the control beside the theme toggle shows
your name and nothing else. A long name is cut at its end; the whole
name is in its tooltip and at the head of the menu. It sits at the
top right, and on a phone at the bottom of the **More** sheet.

Opening it shows, in order:

1. **Who you are**: your name, your email (if the account has one)
   and your roles.
2. **Preferences**, then **Settings**. Settings is there only if you
   may change some settings.
3. **Sign out**, below a separator.

Sessions and access tokens are in Preferences, under *Account*.

From the keyboard, Enter or Space opens the menu on its first item;
Down and Up on the closed control open it at the first and the last.
Inside, Up and Down move between items, Home and End jump to the
ends, Tab leaves the menu for the next control, and Esc closes it and
puts you back on your name. On a phone that Esc closes the menu
alone, and the **More** sheet stays open.

## Keyboard keys

| Key | Action |
|---|---|
| `?` | keyboard help (generated from the live key registry) |
| `/` | focus the filter |
| `f` | enter or exit zen |
| `g` then `r` | go to test runs |
| `g` then `d` | go to defects |
| `g` then `c` | go to test cases |
| `g` then `b` | go to dashboards |
| `g` then `m` | go to milestones |

Single-letter keys never fire while you are typing in a field. Screen
keys (like `j`/`k` row stepping, or `z` undo on defects) are listed in
each screen's guide and in the `?` sheet.

## The URL flags

| Flag | Meaning |
|---|---|
| `?zen=1` | zen on a zen-capable surface (the report, defects, a board, compare) |
| `?nav=0` | on the report: the **embed** contract (external iframes) — on boards and defect pages it is read as zen (the old spelling, kept working) |
| `?embed=1` | bare embed on any route (for iframes) |
| `?fs=<kind>:<key>` | the fullscreen artifact (a shareable link) |
| `?tv=1` | the dashboard TV scale |
| `#<result-id>` | the selected result in a report |
| `?tab=`, `?q=`, `?filter=` | tabs and filters — always in the URL so views can be shared |

## Ids you can copy

Entity ids are shown with their kind prefix and a short tail —
`RUN-2S4RW67`, `DFC-…`, `CASE-…` — and every one carries a copy
button; the full id is in the tooltip. Pasting a full id into the
search (or a link) resolves it.
