# web-brand Specification

## Purpose
TBD - created by archiving change add-web-brand. Update Purpose after archive.
## Requirements
### Requirement: Brand token set v2 and component redesign
The web UI SHALL adopt the v2 brand tokens (teal ramp, elevation/border/radius/
shadow/motion scales, both themes) and the component direction (dot+label
status, segmented counter bars, underline tabs, dark nav rail, per-pane scroll)
from the design direction document, honoring the keep-list.

#### Scenario: Broken is reddish, failed stays red
- **WHEN** a broken and a failed result sit side by side in any view
- **THEN** both read as reddish-family but are distinguishable by lightness AND
  carry their label — never hue alone

