# design-system Specification (delta)

## ADDED Requirements

### Requirement: One path, one stroke, one ladder, one glyph per concept

Every icon SHALL render through `TorIcon` (the `allureIcons.*` and
`lucide-vue-next` imports SHALL appear only in `ui/TorIcon.vue`); every
line glyph SHALL draw a fixed 1.5px non-scaling stroke at full opacity
(filled marks exempt — a muted look comes from a colour token, never
from the SVG's own opacity); icon sizes SHALL sit on the 12/14/16/20/24
ladder; every literal icon name SHALL resolve in the registry; and one
concept SHALL have one glyph (Allure wins where it has the concept and
the surface is report-shaped or the concept is Allure's; Lucide carries
the rest; a pair is one source unless measured equal).

#### Scenario: The rail reads at one weight in both themes

- **WHEN** the main rail renders Dashboards, Runs and Cases at the
  ladder size in light and dark
- **THEN** the three glyphs draw the same 1.5px stroke at full opacity
  (no glyph reads greyed out beside its neighbours)

#### Scenario: A bypass is caught

- **WHEN** a component imports `allureIcons.` or `lucide-vue-next`
  outside `ui/TorIcon.vue`
- **THEN** the design-system law gate fails naming the file

#### Scenario: A dot fallback is caught

- **WHEN** a literal `<TorIcon name>` does not resolve in the registry
- **THEN** the design-system law gate fails naming the name and site
