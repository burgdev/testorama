# Design: fix-user-menu-name-only

## The measured state

Built web UI (the bundle of Dec 24, `web/src` unchanged up to
`cd7ff0ad`), `/api/v1/me` staged as a signed-in administrator, Chromium,
light and dark.

| Read | 1440 | 820 touch | 390 touch (More sheet) |
|---|---|---|---|
| Trigger text | "AL", "Ada Lovelace", chevron | same | same |
| Trigger border | `2px outset` | `2px outset` | `2px outset` |
| Trigger box, "Ada Lovelace" | 125 by 24 | 125 by 24 | 125 by 24 |
| Trigger box, a 47-character name | 347 by 24 | 347 by 24 | 316 by 39, two lines |
| Menu width, "Ada Lovelace" | 117 | 117 | 117 |
| Menu row height | 34 | 34 | 34 |
| Escape in the open menu | closes the menu | not read | closes the whole sheet, focus on More |
| Tab in the open menu | menu stays open, focus on the theme toggle | not read | not read |

The API key and anonymous chips paint the same raw button (30 by 23).
The Sign in chip was not measured: the staged 401 leaves the shell for
the login page.

## Rulings

**R1. The trigger is the display name alone.** The owner's words. The
initials repeat the name and go. The chevron goes too: "only" is read
literally (question Q1). What still says "this opens a menu": the
border, the hover fill, the pointer, and `aria-haspopup="menu"` with
`aria-expanded`. The accessible name is the visible name, with no
`aria-label` that could drift from it.

**R2. One line, cut at the end.** An ellipsis at the end, because people
recognise a name by its start; the middle cut is for ids and paths. At
641 and wider the name takes at most 160 px, the value the dead rule
already held. At 640 and below the trigger sits in its own row of the
More sheet, so it takes the row less the theme toggle; the dead 96 px
cap there dates from when the trigger shared the top bar. The whole name
is in `title` and, for touch, in the menu's head.

**R3. The rules move with the markup.** The `.user-chip` family and
`.chip-name` leave `App.vue` for `IdentityCluster.vue`'s scoped sheet,
values unchanged except R2's, the signed-in chip's left padding (`0 10px 0 3px` becomes `0 10px`: the 3px was the removed avatar's inset) and the added `font-family: inherit`; `.avatar` and the unscoped `.whoami` rules
are deleted or moved with the head. The family is shared by four states,
so all four regain their designed paint. Moving the signed-in part alone
would leave three raw buttons and rules known to be dead (question Q2).
Measured with the rules injected: the anonymous chip becomes 32 by 28
and 872 px of a 1440 by 900 shot change; the visual gate allows 1,296.

**R4. The menu's content and order.**

| Part | Content | Why |
|---|---|---|
| Head, not an item | Name in full, email, roles summary | The trigger no longer has room for identity, so the menu says it whole |
| Items | Preferences, then Settings | The rail's own order; Settings only with a settings write capability, both by earlier rulings |
| Separator, then item | Sign out | It ends the session, so it stands apart; neutral ink, because signing in again undoes it |

Labels are in sentence case, without icons. The email is new here and
its line is omitted when the account has none. The roles summary stays:
no other screen shows it, and it explains a missing Settings item. Its
text takes sentence case ("Maintainer/viewer on 2 projects", "No project
roles"), since the copy laws ban lowercase-only labels.

Considered and not added:

- **Theme**: the toggle stands beside the trigger in every sign-in state
  and Preferences, Appearance has the full choice. The menu exists for
  signed-in users only.
- **Project or space**: the breadcrumb and the rail own both, and the
  project select exists only in project scope by requirement.
- **Sessions and Access tokens**: they are in Preferences under Account,
  one step from the first item. Two more rows work against an order that
  asks for less (question Q3).

Nothing a reader has in the menu today is removed.

**R5. The engine is `TorPopover`, `kind="menu"`.** Naive's dropdown is
lawful (it is outside L38), but it is outside the layer stack, which is
why Escape reaches the sheet, and it sets no roles. The
engine owns open, outside press, Escape and focus return; the host owns
the arrow keys, as `MilestoneRowMenu` does, with two differences. Every
item carries `tabindex="-1"`: a tabbable item keeps Tab inside the panel
until the last one. Down or Up on the trigger opens through the trigger
slot's `pin`, never by setting `open`: there the engine's own focus on
its panel lands after the host's and the arrows die. Down and Up walk the
items, Home and End jump, Down or Up on the trigger opens at the first
or last item, and Tab from any item closes the menu and lands on the
theme toggle. A menu's plain text is skipped by many screen readers, so
the panel's `label` carries the identity: "Signed in as Ada Lovelace,
ada@example.test" (without the email when there is none).

**R6. A dropdown at every width, never a second sheet.** At 390 the menu
opens from inside the More sheet, and the presentation ladder asks for
the lowest rung that fits. Width follows the content-sized grammar of
"The mobile panel widths follow the two grammars": at least 240 px, at
most `min(320px, 90vw)`, so a long name or email wraps in the head. Rows
are 44 px on a coarse pointer (`base.css` already gives `menuitem` that
floor), and the trigger wears `.tor-hit`. The host passes
`shiftIntoView`.

**R7. Motion is the engine's.** `tor-pop` and its reduced-motion form;
no new transition or keyframe.

**R8. The name's source stays `auth.displayName`.** The display name,
else the login handle. There is no third step because none can be
reached: the server requires a login of 3 to 64 characters from
`[a-z0-9_.-]`, so it is never empty and never an email. The email's
local part already serves one step earlier: `OIDCLoginHandle` derives a
new account's login from it when the provider's username is not a
handle. No id is shown, so the ULID display law does not apply.

**R9. Where the full identity is readable.** The menu's head (name,
email, roles) and Preferences, Profile & password (login, display name,
email).

## Zone

| File | Change |
|---|---|
| `web/src/components/nav/IdentityCluster.vue` | trigger, menu, moved rules |
| `web/src/App.vue` | passes identity and items; the dead and `.whoami` rules leave |
| `web/src/stores/auth.ts` | the roles summary's sentence case |
| `web/src/components/nav/SpaceGlyph.vue` | its comments name the removed avatar |
| `web/src/components/nav/BottomBar.vue` | its comment cites the removed `.whoami` rules |
| `web/tests/identityChip.spec.ts` | the unit cells below |
| `web/tests/shellNavOverhaul.spec.ts` | its Settings cell finds the menu through `NDropdown` |
| `web/tests/auth.spec.ts` | the roles summary's pin |
| `web/tests/journey/identity-menu.e2e.ts` | new, the journey cell |
| `docs-site/docs/guides/web-navigation.md` | the menu's section |

The test ids `identity-chip`, `user-chip` and `signin-chip` stay:
`switcher-overflow-tab.e2e.ts`, `compareShell.spec.ts` and
`prefs-after-capture.mjs` read them.

## Acceptance

Unit (`identityChip.spec.ts`, `auth.spec.ts`) pins: the trigger's whole
text is the display name; an empty display name gives the handle; the
head's three lines, and no email line without an email; the items' order
with and without the settings capability; one separator, before Sign
out; the panel's label.

Journey (`identity-menu.e2e.ts`, `/api/v1/me` staged signed in, at 1440
and at 390 with touch, light and dark) pins: the trigger's text; the
computed border and height of the chip in its four states (Sign in read
while the first `/me` is held); a long name on one line within its cap; the
menu's box inside the viewport at the 8 px gutter with the page no
wider; 44 px rows and trigger hit area at 390, by the
`elementFromPoint` walk; the arrow keys, Tab and Escape, with the sheet
still open after Escape at 390; axe on the open menu with no serious or
critical violation.

| Mutant | Reds |
|---|---|
| Initials, chevron or email back in the trigger | the text pins (the chevron: a pin that the trigger holds no `svg`) |
| The handle fallback dropped, or replaced by the email | the empty-display-name cell |
| The rules left in `App.vue`'s scoped sheet | the computed border |
| The name's cap dropped | the long-name cell |
| `NDropdown` back as the engine | Escape at 390, and the roles |
| The items left tabbable (no `tabindex="-1"`) | Tab from the first item: the menu stays open |
| Down or Up on the trigger sets `open` instead of calling `pin` | the item focused on open |
| The Settings gate dropped | the items' order for a viewer |
| Sign out moved up, or the separator dropped | the order and separator pins |
| The email line kept without an email | the no-email cell |

## The evidence pair (A18, the full form)

One recipe, the journey cell, shoots both sides: before at `cd7ff0ad`,
after at the tip. Per side, at 1440 and 390 in light and dark: signed in
at rest, signed in with the menu open, a long name at rest, and the
anonymous and API key chips. That is 20 shots. The cell shoots BEFORE it
asserts, because the base reds. Each side's log names its commit and
every shot's sha256; the UI review also reads axe and the contrast of
the name and the head's three lines.

## Questions, ruled by the master (Dec 25; the owner may reverse)

Q1: the chevron goes. Q2: all four states regain their paint. Q3: no.
Q4: the roles line stays. The questions as asked:

- **Q1.** The chevron goes with the initials ("only name"). Should it
  stay as the sign of a menu? Keeping it is one line and one pin.
- **Q2.** The API key, anonymous and Sign in chips regain their designed
  look with this change. If they must not move, the rules move for the
  signed-in chip alone and the other three stay raw buttons.
- **Q3.** Should Sessions and Access tokens become items of their own?
  The spec says no.
- **Q4.** The roles line stays in the menu's head because nothing else
  shows it. If "only name" covers the menu too, it moves to Preferences,
  Profile & password.

## Returned, not absorbed

While the first `/me` probe is in flight the cluster renders its last
branch, the Sign in door, for every reader. It is a transient of its
own, read from the template and not measured.
