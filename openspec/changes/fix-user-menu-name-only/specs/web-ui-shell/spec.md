# web-ui-shell Specification (delta)

## ADDED Requirements

### Requirement: The identity trigger shows only the name

For a signed-in user the shell's identity trigger SHALL show the user's
display name and nothing else: no initials, avatar, icon, email, login
handle beside the name, role or organization. With an empty display name it
SHALL show the login handle, and never the email or an id. The trigger's
accessible name SHALL be the text it shows, and its `title` SHALL hold the
whole name.

The name SHALL stay on one line and be cut at its end with an ellipsis: at
most 160px wide from 641 up; at 640 and below, where the trigger sits in the
bottom bar's More sheet, at most the room its row leaves beside the theme
toggle.

The identity chip SHALL paint with the house's control style in all four of
its states (signed in, API key, anonymous, signed out), the rules living with
the component that renders the chip. On a coarse pointer the signed-in
trigger's hit area SHALL be at least 44px tall. The content and the target of
the other three states SHALL NOT change.

#### Scenario: The trigger is the name

- **WHEN** a user whose display name is "Ada Lovelace" is signed in, at 1440
  or in the More sheet at 390, in either theme
- **THEN** the trigger's whole text is "Ada Lovelace", it holds no icon, and
  its accessible name is "Ada Lovelace"

#### Scenario: No display name

- **WHEN** the signed-in user has an empty display name, the login `ada` and
  the email `ada.l@example.test`
- **THEN** the trigger reads "ada"

#### Scenario: A long name

- **WHEN** the display name is wider than the room its trigger has, at 1440
  and at 390
- **THEN** the name stays on one line and ends in an ellipsis, no wider than
  160px at 1440 and inside its row at 390, the page no wider than its
  viewport, and the `title` holds the whole name

#### Scenario: The house style reaches the chip

- **WHEN** the chip renders signed in, with an API key, anonymous, or signed
  out (the Sign in door, read while the first profile request is held)
- **THEN** its computed border is 1px solid in the state's token colour and
  its height 28px, never the browser's own button style

### Requirement: The identity menu groups who, where to and sign out

The signed-in trigger SHALL open one menu, in this order:

1. A head that is not an item: the name in full, the email, and the roles
   summary in sentence case. Without an email its line SHALL be absent.
2. Preferences, then Settings. Settings SHALL be present only for a principal
   with a settings write capability, and SHALL open the project the shell
   acts on.
3. A separator, then Sign out, last.

The menu SHALL NOT repeat a control that has its own home in the shell: the
theme toggle beside the trigger, the project select in the trail, the space
selector in the rail. Sessions and access tokens SHALL stay in Preferences.

The menu SHALL render through `ui/TorPopover` with `kind="menu"` and keep the
popover keyboard contract at every tier. Its accessible name SHALL say who is
signed in: "Signed in as", the name and, when there is one, the email. Opening
it SHALL move focus to the first item; Down on the trigger SHALL open it at
the first item and Up at the last. The Down and Up arrows SHALL walk the items,
Home and End SHALL go to the first and the last, and Tab from an item SHALL
close the menu and land on the control after the trigger. Escape SHALL close
the menu alone and return focus to the trigger, also inside the More sheet.

The menu SHALL be a dropdown at every width, at least 240px and at most the
smaller of 320px and 90vw wide, inside the viewport at the 8px gutter. A long
name or email SHALL wrap in the head. On a coarse pointer each item SHALL be
at least 44px tall.

#### Scenario: An administrator opens the menu

- **WHEN** a signed-in administrator with an email opens the menu
- **THEN** the head shows the name, the email and "Admin · all projects", the
  items read Preferences, Settings, Sign out in that order, and one separator
  stands before Sign out

#### Scenario: A viewer opens the menu

- **WHEN** a signed-in user without a settings write capability and without an
  email opens the menu
- **THEN** the items read Preferences, Sign out, the head has no email line,
  and the menu's accessible name ends with the user's name

#### Scenario: Escape inside the More sheet

- **WHEN** the menu is open from the More sheet at 390 and the reader presses
  Escape
- **THEN** the menu closes, the sheet stays open and focus is on the trigger;
  a second Escape closes the sheet

#### Scenario: The keyboard walks the menu

- **WHEN** a keyboard reader opens the menu at 1440 and presses Down, End,
  Home and Tab
- **THEN** focus moves to the second item, the last and the first, then the
  menu closes with focus on the theme toggle

#### Scenario: The trigger's arrows open the menu

- **WHEN** focus is on the trigger, the menu is closed and the reader presses
  Up
- **THEN** the menu opens with focus on Sign out, and Home moves it to
  Preferences

#### Scenario: The menu on a phone

- **WHEN** the menu opens at 390 with touch, with a long name and email, in
  either theme
- **THEN** its box lies inside the viewport at the 8px gutter, every item is
  at least 44px tall, the name and the email are readable whole, the page is
  no wider than its viewport, and an axe scan of the menu reports no serious
  or critical violation
