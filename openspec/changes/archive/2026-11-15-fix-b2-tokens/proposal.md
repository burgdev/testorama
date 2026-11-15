# The Block 2 token lane: the ink ruling and the system fixes

## Why

The Block 2 judgment (block-2-evidence.md, the Judgment section) returned
NOT-HAPPY with two musts and a routed set of shoulds. One lane carries
them all (the advisor's routing: one Block 2 token lane; the B2-01 color
change and the DESIGN.md fixes ship in one commit).

- **B2-01 (must, FABLE-DECIDED)**: the passed fill keeps Allure's green
  and the passed NUMBER gets dark ink (7.71:1 light / 7.97:1 dark, where
  white measures 2.08/2.01). Failed stays as-is (already AA). The same
  commit syncs the brand.css comments, DESIGN.md, statusPalette.ts, and
  the embedded report's copy, adds a vitest checking every status
  fill/text pair is at least 4.5:1, and confirms the Allure package
  components read the ink token rather than hard-coding white.
- **B2-02 (must)**: the settings Save button (ResolutionPolicyForm) uses
  the -on-bg token like the other 30+ primaries; the button family gets
  the check that every primary uses that pairing.
- **The shoulds**: the Naive placeholderColor in the theme overrides; the
  nav badge one step deeper; the chart categorical ramp implemented as
  the ECharts theme's default color list (stopping the ECharts-palette
  fallback and painting non-status data in unknown-status violet); the
  ~15 pill chips to the 6px control radius; Lucide at 1.5 stroke; the
  filter input focus ring distinct from hover.
- **The system calls**: the radius lint (5-value scale, ~60 sites, the
  font-size lint as the template); the 6px spacing token (used 302
  times); the DESIGN.md dark-border table sync + the 20px spacing step.

## What Changes

One commit for the color ruling + docs sync; the rest per finding.

## Capabilities

### design-system

- Status fills carry AA-compliant text pairs; the token scale is linted;
  charts read the declared ramp.
