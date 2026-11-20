# web-brand Specification

## Purpose
TBD - created by archiving change add-web-brand. Update Purpose after archive.
## Requirements

### Requirement: Brand token set v2 and component redesign

The web UI SHALL adopt the v2 brand tokens (teal ramp, elevation/border/radius/
shadow/motion scales, both themes) and the component direction from the design
direction document, honoring the keep-list. Status presentation (owner round
2026-11-11, fix-status-styles): badges and count clusters wear the AWESOME
filled-capsule grammar — saturated status fill, white numerals/labels, worst
status first — in BOTH themes; the quiet dot+label stays the table-density
presentation.

#### Scenario: Broken is reddish, failed stays red

- **WHEN** a broken and a failed result sit side by side in any view
- **THEN** both read as reddish-family but are distinguishable by lightness AND
  carry their label — never hue alone

#### Scenario: Counts are white-on-fill everywhere they render

- **WHEN** a status count renders in the report tree, the run summary strip,
  the runs list, or a dashboard surface
- **THEN** it is an opaque capsule in the status fill with white numerals
  (total stays neutral), in light AND dark mode
- **AND** the white-on-fill pair measures at least 4.5:1 on the composite
  (the nearest AA-passing step of Allure's own ramp when a raw awesome fill
  misses)

#### Scenario: Count clusters read worst-first

- **WHEN** several statuses share a cluster (tree bar, counter runs, summary)
- **THEN** the order is failed, broken, passed, skipped, unknown — failures
  never buried behind green

#### Scenario: The active tree row carries its status accent

- **WHEN** a tree row (leaf or group) is selected
- **THEN** it reads as a subtle lighter fill plus a thin accent line on the
  left edge colored by the row's own status (worst status for groups), with
  the row text unchanged

#### Scenario: Color is never the only signal

- **WHEN** any status surface renders (capsule, disc icon, verdict pill)
- **THEN** a label, glyph, or count rides along — fill plus white text is
  redundancy, never hue alone




### Requirement: Diff mark token (--tor-diff-*)
"Changed" on a compare surface is a DATA MARK, not a status: the changed chips, one-sided/status-changed row tints, +/− gutter glyphs, renamed-step tokens and the "content changed" strip count SHALL read
one dedicated golden-amber token set — `--tor-diff-text`, `--tor-diff-bg-subtle`, `--tor-
diff-border` — defined in `brand.css` for both themes (light `#8a5a06`, dark `#facc15`, with
oklab mixes), documented in DESIGN.md first (the token is a design decision before it is
code).

Rationale: the marks used to borrow `--color-status-broken-*`
(salmon after the v2 override) — a "3 changed" chip beside real
broken tests read as broken. The diff amber sits one step yellower
than the unstable/flaky amber (`--tor-status-unstable-*`) so a
changed chip never reads as a flaky verdict either.


#### Scenario: changed is not broken

- **WHEN** a compare list holds real broken tests and a changed-count
  chip beside them
- **THEN** the chip reads the diff amber and the broken statuses keep
  the status hues — the two are distinguishable at a glance (and the
  chip carries its text label, never hue alone)

#### Scenario: both themes carry the token

- **WHEN** the theme switches light ↔ dark
- **THEN** every diff mark follows `--tor-diff-*` per theme; no
  compare surface hard-codes a diff hue
