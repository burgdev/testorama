# web-ui-reports Specification (delta)

## ADDED Requirements

### Requirement: The Defects tab's id prefix steps on the row's fills

The Defects tab's id prefix SHALL step to `--color-text-secondary` on
the row's three fills: in `ResultDefectsTab.vue` the id mounted on a
defect's row and on the suggestion's row (`.rdt-idc`) steps through ONE
rule whose parts stand in this order, `.rdt-row:hover .tor-eid`,
`.rdt-row:focus-visible .tor-eid`, `.rdt-row.sel .tor-eid`
(design-system: "An entity id's prefix steps on every fill that reaches
it"), at least 4.5:1 in each theme: 6.07:1 light and 5.62:1 dark on the
hover and the keyboard-focus fill over `.rp-right`, 6.69 and 7.75 on the
selected fill (the muted tier read 4.52, 4.52, 4.98 and 6.24: over AA
by a hair, muted on a fill against the law's letter). `.rdt-idc` SHALL
keep its `font-size` (the report scale's recorded exception for ids)
and declare no `color` (the root's tier is the primitive's). At rest
the prefix stays muted: 5.75:1 light and 7.72:1 dark.

#### Scenario: Hovered, keyboard-focused and selected

- **WHEN** a defect's row of the Defects tab is hovered on a fine
  pointer, focused by the keyboard, or selected (expanded), in either
  theme
- **THEN** the row's id prefix reads `--color-text-secondary` on that
  fill (about 6.07:1 light and 5.62:1 dark on the first two, 6.69 and
  7.75 on the third), and with the pointer away and nothing selected it
  reads `--color-text-muted` as before

#### Scenario: The gate measures the three fills

- **WHEN** `statusContrast.spec.ts` runs its sites list for the id's
  prefix
- **THEN** the three parts are each measured over `.rp-right`'s surface
  (the hover and the focus on the control hover fill, the selected row
  on the accent fill) at least 4.5:1 in both themes, the shape cell
  reads the three parts in their order, and with a part dropped its
  cell and the shape cell fail
