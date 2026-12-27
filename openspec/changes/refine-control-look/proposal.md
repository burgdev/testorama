# A live control looks live, an off control looks off

## Why

The owner's order of Dec 25, verbatim: "Do complete ux review, mobile and
desktop. Try to simplify if possible, more modern." This is the sixth change of
the queue made from that review. It carries UX19 ("Live controls look disabled")
and UX20 ("Browser default buttons and Arial"). The advisor found both on its
own: "Grey fill then means 'selected' or 'disabled' only."

Measured on `main` `4dda5125`, on the seeded journey world: 49 surfaces at 1440
and 390 in both themes, 6,350 readings of controls on 48 of them (sign in has no
native control there).

- **Live is grey, and so is off.** 32 kinds of live control rest on the grey
  control fill (`#d6dcdd` on the light canvas). A disabled one is the same grey
  at half strength.
- **One pair is the wrong way round.** In the light theme a disabled select is
  `#fafafc`, nearly white, and a live one is grey: the disabled one looks live.
- **Off cannot be read.** Of 132 readings of disabled controls 118 are under
  4.5:1 and 113 under 3:1. The worst is 1.50:1, "Move up" in Settings, Labels.
- **624 readings on those 48 surfaces compute to Arial**, 31 kinds of button.
  Most hold only an icon. The ones a reader sees as text are the switches in
  Preferences, the milestone control on a test run, and "Confirm" in Labels.
- **Two buttons in Settings, Labels are the browser's own**: square, with a 2px
  `outset` border.

## What Changes

1. **Native controls inherit the page's font and ink** (R1).
2. **A live neutral control is the raised surface with a border** (R2), selects
   and text fields included. A select's chevron can be seen (R4).
3. **An off control is grey, without a border, and readable** (R3): at least
   4.5:1. Tabs, icon buttons, menu items and count chips, which have no box of
   their own or carry a count, stay dimmed, at 3:1 or more. A chosen one keeps its
   fill, so a reader without the right to edit still sees the choice.
4. **The two Labels buttons become the house button** (R5).

The change is a few shared rules. No view is edited except the Labels section.

## What does not change

- Sizes: no control's height changed in the prototype. Text that leaves Arial changes
  width: the switches in Preferences by at most 4.5 px, "Unassigned" on a test run
  and "Confirm" in Labels by half a pixel.
- Pressed, selected, hover and focus looks; the filled primary button; the
  destructive button.
- No new token, primitive, route, field or word.

## Capabilities

- `design-system`: three requirements ADDED.
- `web-ui-defects`: one requirement MODIFIED. The defect picker's Attach verb
  states ratios on the grey resting fill, which this change replaces.

## Impact

- Ten files under `web/` and at the root, two of them new tests, plus the visual
  baselines that move (`design.md`, "Zone").
- Not the small class (A20): see `design.md`, "Size".
- The full UI review is owed (A18): controls change on every surface.
