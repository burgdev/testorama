# design-system, the delta of simplify-testcase-page

## MODIFIED Requirements

### Requirement: TorSection

`ui/TorSection.vue` SHALL render a section with one heading case: an
h3 at `--tor-text-sm`/600, sentence case, never uppercased in the
source. It SHALL take props `title`, `count` (a muted `.tor-nums`
badge after the label; `0` renders nothing) and `card` (false by
default: a card frame only where the section is a unit), and slots
`aside` (the action) and the body.

#### Scenario: The stray count retires

- **WHEN** `ResultDefectLinks.vue` renders its section through
  `TorSection` with no linked defects
- **THEN** the heading reads "Latest failure in ci-nightly#1" with no
  "0" after it

#### Scenario: No uppercase section heading

- **WHEN** case detail renders its sections after its lane
- **THEN** "Description" and "Runs" render as sentence-case `TorSection`
  headings, and no section heading carries `text-transform: uppercase`
  (the strip's "Last 3 runs" is a label inside Runs, in the licensed
  `.tor-eyebrow` form of L32)
