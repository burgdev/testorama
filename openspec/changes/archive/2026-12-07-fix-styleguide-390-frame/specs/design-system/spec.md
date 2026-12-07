## ADDED Requirements

### Requirement: The styleguide's 390 frame measures the section at a phone page's width, whole

The `/_styleguide` route's section rail SHALL become a top strip of one row
above the section at the compact tier (`@media (max-width: 640px)`).
The strip SHALL keep the same section buttons, their `sg-nav-*` testids and
the `?s=` writer. It SHALL scroll sideways, never wrap, and keep the active
button in view, and a keyboard-focused button whole in view the same way.
Each button SHALL carry the coarse-pointer hit floor and the
inset focus ring. At that tier the section SHALL take the full width of a
routed page's content: `.sg-main` adds no inline padding, cap or rule of
its own inside the shell's compact gutter (the `sg-frame` flag's cap and
rule are desktop-only). The route's own
head SHALL fit the compact tier: its rows may wrap, and no toggle's label
SHALL break inside its pill.

In the visual suite, the viewport height SHALL be fitted to each section
before its shot, at 390 and at desktop, so that the content pane holds the
whole section and the shell's bottom bar (compact only) sits below it. The
390 pass SHALL assert the frame before every shot; the desktop pass SHALL
assert the whole section. The desktop rail SHALL be unchanged.

The 26 `styleguide-*-390-*` baselines and the eight clipped desktop ones
(TorSection, TorDetailHeader, TorListRow and TorPaneHeader, light and dark)
SHALL be re-taken once; the other 18 desktop baselines SHALL stay
byte-identical. Every re-taken image SHALL be read by eye against its
section, and every difference from the old image SHALL be explained by the
frame alone or by a change of the same wave already landed, named with its
commit.

#### Scenario: A 390 section is as wide as a phone page's content

- **WHEN** a listed section opens at a 390×844 viewport with
  `?sg-frame=390`
- **THEN** the section's width equals the content pane's content-box width
  (366 px), within 1 px, and the section buttons sit in one row above it

#### Scenario: The rail beside the column cannot pass again

- **WHEN** the compact block is deleted, or `.sg-main` keeps its inline
  padding at the compact tier
- **THEN** the 390 pass fails its width assertion before any screenshot
  compares (117 px or 318 px against 366 px)

#### Scenario: The whole section, with no bar over it

- **WHEN** a section taller than the pane is shot in the 390 pass (844 px)
  or in the desktop pass (900 px)
- **THEN** after the fit, the pane does not overflow, the section's bottom
  lies at or above the bottom bar's top (390) or the pane's bottom
  (desktop), and the image shows no bar pixels and no blank band below the
  content

#### Scenario: The active section stays in view in the strip

- **WHEN** a section whose button lies past the strip's visible width opens
  by deep link at 390 (TorSection, TorPopover)
- **THEN** the active button's box lies inside the strip's box; deleting the
  scroll-into-view call fails this assertion

#### Scenario: A keyboard-focused button is seen whole

- **WHEN** the reader Tabs from the head onto the strip and along all its
  buttons at a 390×844 viewport
- **THEN** every focused button lies whole inside the strip's box, within
  1 px; deleting the view's focus reveal fails this (11 of 36 stops partly
  hidden)

#### Scenario: The head fits the compact tier

- **WHEN** the route opens at a 390×844 viewport in either theme
- **THEN** the head's rows wrap, the note stands on its own line, and every
  toggle's label stays on one line inside its pill

#### Scenario: The desktop rail is untouched; the clipped eight are made whole

- **WHEN** the desktop pass runs on the tree with this change
- **THEN** the 18 desktop styleguide baselines that fit the pane pass
  byte-identical, the eight taller than the pane are re-taken at the same
  size with their last element shown whole, and the flags journey's
  `sg-nav-*` clicks still open their sections

#### Scenario: The re-take is read, not blessed

- **WHEN** the 34 baselines are re-taken
- **THEN** each 390 image is 366 px wide and each desktop one 924 px, each
  ends with its section's last element
  shown whole, and shows the five `TorEntityIdCard` ids whole (prefix and
  full tail). Any difference that is not the frame's stops the re-take for
  that image and is named for the master
