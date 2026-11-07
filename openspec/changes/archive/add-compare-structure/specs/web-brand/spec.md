# web-brand Specification (delta)

## ADDED Requirements

### Requirement: Diff mark token (--tor-diff-*)

"Changed" on a compare surface is a DATA MARK, not a status: the
changed chips, one-sided/status-changed row tints, +/− gutter glyphs,
renamed-step tokens and the "content changed" strip count SHALL read
one dedicated golden-amber token set — `--tor-diff-text`,
`--tor-diff-bg-subtle`, `--tor-diff-border` — defined in
`brand.css` for both themes (light `#8a5a06`, dark `#facc15`, with
oklab mixes), documented in DESIGN.md first (the token is a design
decision before it is code).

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
