## ADDED Requirements

### Requirement: The styleguide's 390 frame measures the section at a phone page's width, whole

The `/_styleguide` route's section rail SHALL become a top strip of one row
above the section at the compact tier (`@media (max-width: 640px)`).
The strip SHALL keep the same section buttons, their `sg-nav-*` testids and
the `?s=` writer. It SHALL scroll sideways, never wrap, and keep the active
button in view. Each button SHALL carry the coarse-pointer hit floor and the
inset focus ring. At that tier the section SHALL take the full width of a
routed page's content: `.sg-main` adds no inline padding of its own inside
the shell's compact gutter.

In the visual suite's 390 pass, the viewport height SHALL be fitted to each
section before its shot, so that the content pane holds the whole section
and the shell's bottom bar sits below it. The pass SHALL assert the frame
before every shot. The desktop rail, the desktop pass and its baselines
SHALL be unchanged.

The 26 `styleguide-*-390-*` baselines SHALL be re-taken once on this frame.
Every re-taken image SHALL be read by eye against its section, and every
difference from the old image SHALL be explained by the frame alone.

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

- **WHEN** a section taller than the pane at 844 px is shot in the 390 pass
- **THEN** after the fit, the pane does not overflow, the section's bottom
  lies at or above the bottom bar's top, and the image shows no bar pixels
  and no blank band below the content

#### Scenario: The active section stays in view in the strip

- **WHEN** a section whose button lies past the strip's visible width opens
  by deep link at 390 (TorSection, TorPopover)
- **THEN** the active button's box lies inside the strip's box; deleting the
  scroll-into-view call fails this assertion

#### Scenario: Desktop is untouched

- **WHEN** the desktop pass runs on the tree with this change
- **THEN** all 26 desktop styleguide baselines pass byte-identical, and the
  flags journey's `sg-nav-*` clicks still open their sections

#### Scenario: The re-take is read, not blessed

- **WHEN** the 26 390 baselines are re-taken
- **THEN** each image is 366 px wide, ends with its section's last element
  shown whole, and shows the five `TorEntityIdCard` ids whole (prefix and
  full tail). Any difference that is not the frame's stops the re-take for
  that image and is named for the master
