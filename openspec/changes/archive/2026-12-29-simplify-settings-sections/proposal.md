# Proposal: simplify-settings-sections

## Why

THE OWNER'S WORD (2026-12-28, 12:40, verbatim): "Settings as claude recommand". It approves
every recommendation of the section list written that day
(`~/.tmp-ci/master/records/settings-sections-proposal-opus-1228.md`): the order, the labels,
the merges, the removal of the Space scope, sections a scope cannot change hidden, the word
"Global" kept, and the phone strip that fades and follows, on Preferences too. The order
behind it (2026-12-25, verbatim): "Do complete ux review, mobile and desktop. Try to simplify
if possible, more modern."

The review's finding is UX27, "Settings reads like a manual". Seen on `main` `5e887e68` with
lot 1b of `fix-loading-states`, at 1440, 820 and 390:

- **18 of 36 pages change nothing.** The same 12 sections stand at three scopes. All 12 of the
  Space scope, three at Global and three at Project only say where to go.
- **The names do not match the pages.** "Links" opens Repository at one scope and Link types
  at the other; "Requirements" opens "Traceability sources". Seven labels change.
- **The strip hides the open section.** At 390 it is 1,120 px of entries in a 366 px strip,
  with no fade, and it never moves: with Virtual projects open its entry stands at 1,014 px,
  off the screen. At 820 the entries wrap onto lines, 106 px tall.
- **The switch forgets the project.** With "mobile" open, Global and then Project opens
  "demo", the first project of the list: the next edit goes to the wrong project.

## What changes

- **EACH SCOPE LISTS WHAT IT CAN CHANGE** (R1, R2): nine sections for a project, nine for
  Global, in one fixed order. No page is empty but for a server without projects.
- **A SECTION IS NAMED BY WHAT IT HOLDS** (R3): seven labels change, Reports and Server are new.
- **MERGES** (R4): Repository and Export / import in General; Report defaults and Metrics
  extraction in Reports; Runtime settings, Export / import and About in Server.
- **TWO SCOPES** (R5): Project, then Global. A space is edited under Global, Spaces.
- **OLD ADDRESSES OPEN THE RIGHT SECTION** (R6), and the switch keeps the project (R7).
- **THE STRIP** (R9): one line below 1024, a fade while there is more, the open section in
  view. Preferences' strip does the same.

## Two lots

| Lot | What | Files |
|---|---|---|
| 1 | the list, the switch, the addresses, the words, the docs | 31 |
| 2 | the strip on Settings and Preferences | 8 |

Lot 1 stands without lot 2. The change stays open until lot 2 lands. Lot 1 is over thirty files
and is not split again: the list, the merges, the addresses and the switch are one rule (a merge
without its old address loses a bookmark), and the rest are the tests and guides that name the
old places.

## What does not change

No setting, stored key, API route, role, permission or export format. Every form writes where
it writes today, and who may write is decided where it is today. The path stays `/settings`;
the section names inside the address stay, and two are added (`reports`, `server`).

## Impact

- Specs: `web-ui-settings` (4 added, 4 modified, one of them renamed), `web-ui-shell`
  (1 added, 1 modified), `design-system` (2 modified), `config` (1 modified). Nothing is
  removed: no requirement describes the page's Space scope.
- Order: after lot 1b of `fix-loading-states` and after `fix-version-label-scope-view`
  (queued). With lot 3 of `fix-touch-floors`, whichever is ready first (`design.md`, "Order").
- Size: NOT the small class (A20). It moves no migration, route, field, permission or format,
  but it adds two sections and lot 1 is 31 files, against ten.
- Review: the full UI form (A18).
