# Navigation: open, back, close — the ladder

The full contract is DESIGN.md §7 of `add-design-system` (the change
that introduced this chapter); this file is the everyday reference.

## The three verbs

Every "open" is exactly one of:

| Verb | When | Mechanism | Back |
|---|---|---|---|
| **Navigate** | another entity's home (a run's report, a defect's page) | route path change, `router.push` | returns to where you were — filters, selection and scroll restored |
| **Select** | an item within this page's list (master-detail) | URL query/hash; **push** when leaving the overview, **replace** when stepping | returns to the overview, in one step, however many items you stepped through |
| **Layer** | something on top of the page (peek, dialog, fullscreen, zen) | the layer stack; URL-backed when shareable | closes the top layer and stays on the page |

`composables/useSelectionRoute.ts` owns the Select law; every
master-detail surface (report, defects, cases, compare) uses it.

## The overview is a destination

In a master-detail surface, **nothing selected = the overview state**:
the base URL without the selection parameter. It is shareable,
bookmarkable, and what Back from a selection lands on. The detail
header always shows the way back (an "Overview" link on desktop, the
sheet's `← Back` on compact). On desktop Esc inside the pane moves
focus to the selected row (a pane is not a layer); on compact Esc and
Back close the sheet to the overview.

## The ladder

Pick the LOWEST rung that fits — how long, does the user need the
surrounding context, must they finish or decide first?

| Rung | For | Engine |
|---|---|---|
| 1 Peek | a glance (entity card, menus, pickers) | `TorPopover` |
| 2 Inline expand | detail that belongs inside the list | `TorCollapsible` / row expand |
| 3 Pane / sheet | scanning items (master-detail) | split pane ≥1024; `TorSheet` below |
| 4 Dialog | acting: a form, an irreversible confirmation | `TorDialog` |
| 5 Fullscreen | one artifact in the whole viewport, or a window over the page where the host asks and there is room | `TorFullscreen` + `useOverlayRoute` (`?fs=`) |
| 6 Zen | a whole surface without app chrome | `useZen()` + the shell |

Confirm in place before a dialog (the inline ask for local,
visible consequences). No modal as a first thought: a dialog never
shows read-only content. Fullscreen is for an artifact; zen is for a
surface. The attachment's window from 1024 up is the fullscreen rung
drawn in a window, not a dialog: it is URL state and for reading, and the
two rules on dialogs above are the act dialog's alone
([TorFullscreen](TorFullscreen.md), the windowed form).

## The URL law

A state belongs in the URL when a reader would **share it** or expect
**Back to undo it**: selections, tabs, the overview state, filters,
`?fs=` artifact states, zen (`?zen=1`), the embed contracts
(`?nav=0` on the report, `?embed=1` anywhere). It does NOT: peeks,
dialogs (a shared link must never open a half-filled form — Back
still closes them), inline expands. `lib/chromeFlags.ts` owns the
chrome-flag table (`chromeOf`, `CHROME_FLAGS`, `withFlags`,
`ZEN_ROUTES`); every query writer keeps the session flags
(`withFlags(route, patch)` — never a bare query object).

## Esc and Back

- **Esc** closes the top layer only (one capture-phase owner,
  `ui/layers.ts`). One exception, and it is an opt-in: a text entry
  wearing `data-tor-esc-self` keeps its first Esc while it holds a
  value (`TorInput` clears itself; `TorCodeEditor` steps focus out),
  then the next Esc reaches the stack. A raw `<input>` holds nothing
  — its Esc closes the layer, or asks a dirty one. Zen exits on Esc
  when no layer is above it.
- **Back** closes one layer per press (the stack intercepts the
  traversal, cancels the URL, and the revert lands); URL-backed
  layers close through the navigation itself. The double-Back race:
  two Backs 30ms apart close exactly two layers.
- **Forward** never intercepts a clean stack; a dirty layer blocks it
  with the inline ask and never auto-replays (the replay waits for
  settle, then `router.go(delta)` with the ORIGINAL delta).
- **The first-entry rule**: a deep link (`?fs=`, `?zen=1`, a
  selection) landing as the tab's first entry seeds a base entry —
  Back lands on the overview state, a second Back leaves.
- **The dirty guard**: Esc/Back/Forward/push/backdrop on a layer with
  unsaved input asks inline ("Discard changes?"), never a native
  confirm; the input is never silently discarded. `TorDialog` and
  `TorSheet` both carry it. A Discard closes through the replayed
  traversal when a Back over a URL-backed layer or a blocked Forward
  owed it (`dirtyAskReplayOwed`), and through the owner otherwise.

## Zen

`?zen=1` on a zen-capable surface (plus the legacy `?nav=0` aliases
on boards and defect-detail, read in place, never rewritten). Enter:
the toolbar button, `f`, a pushed URL. Exit: the pill, `f`, Esc (no
layer above), Back. The chrome hides through the `.shell.is-zen`
class — the surface never remounts, so selection, tabs, filters and
scroll survive. Not browser fullscreen. Not sticky across sessions.

## The keys

`?` help (generated) · `/` focus the filter · `f` zen · `g` + a
letter to go to a place · `Ctrl/Cmd+K` reserved. See
[keys](keys.md).
