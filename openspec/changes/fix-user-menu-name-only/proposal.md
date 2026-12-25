# Show only the name in the user menu, and repair the menu

## Why

The owner's order of Dec 25, verbatim: "Improve user drop down (top
tight). Show only name." ("top tight" reads as the top right.)

Read at `main` `cd7ff0ad` and measured in a browser on the built web UI
with a staged signed-in profile (design, "The measured state"):

- The trigger shows three things: the initials ("AL"), the display name
  and a chevron. They run together as "ALAda Lovelace".
- The trigger has no house style. Its rules (`.user-chip`, `.avatar`,
  `.chip-name`) stayed in `App.vue`'s scoped sheet when the markup moved
  to `IdentityCluster.vue` on 2026-11-20, so they match nothing. It
  paints as the browser's own grey button, and a long name is never cut
  (347 px wide at 1440, two lines at 390).
- The menu holds the name and a roles summary flush against its left
  edge, then Preferences, Settings and Sign out in one undivided list.
  The email appears nowhere in it.
- The menu tells assistive technology nothing: the trigger carries no
  `aria-haspopup` or `aria-expanded`, the panel no role. Tab leaves it
  open behind the focus. At 390 one Escape closes the whole More sheet.

## What Changes

1. **The trigger shows the display name and nothing else**: no initials,
   avatar, chevron, email, handle or role. One line, cut at the end.
2. **The house style comes back**: the trigger's rules move into
   `IdentityCluster.vue`, where they match again. The three other states
   of the same chip (API key, anonymous, Sign in) use the same rules, so
   their paint is restored too; their content and behaviour do not move.
3. **The menu has three parts**: who you are (name, email, roles), then
   Preferences and Settings, then Sign out alone under a separator.
4. **The menu runs on `TorPopover`** (`kind="menu"`), the house's one
   popover engine: roles, arrow keys, Tab and Escape follow the popover
   keyboard contract, inside the More sheet as well.
5. **The docs**: `web-navigation.md` gains a short section on the menu.

## What does not change

- Theme stays the toggle beside the trigger. The project and space
  selectors, Sessions and Access tokens stay where they are. None of
  them is in the menu today and none is added (design, R4).
- The name's source: the display name, else the login handle.
- The server, the API, the routes, the rail and the More sheet's rows.

## Capabilities

- `web-ui-shell`: two ADDED requirements. No requirement in
  `openspec/specs/` describes the identity trigger or its menu today, so
  nothing is MODIFIED.

## Impact

Ten files outside `openspec/`, no new component, no new dependency. The
zone map is in the design. The 14 key-view baselines that show the
anonymous chip move by 872 px each against a tolerance of 1,296. Measured:
11 of them are red at the base already (queued as
`fix-micro-2026-12-25-visual-baselines`), `projects-overview (dark)` turns
red with this change and is retaken at its landing, and the two board
views pass.
