# design-system Specification (delta)

## ADDED Requirements

### Requirement: The frontend audit harness

The platform SHALL carry a standing frontend audit: a full-matrix
screenshot sweep (every route × mobile/desktop × light/dark × the
open states of every dropdown, dialog, sheet, and filter), generated
by the implementation model and reviewed by the review model against
the design laws; its findings SHALL be structured and routed through
the change pipeline. A standing suite SHALL pin the found invariants
(unit specs in the lane gate, e2e journeys, axe cells) and SHALL be
reviewed by the senior review model BEFORE its first run. The
look-and-feel SHALL harmonize: duplicate styles and near-identical
components merge into tokens and shared primitives (a new custom
surface needs a recorded waiver); design improvements SHALL be ruled
by the UX designer and recorded, never silently drifted.

#### Scenario: The sweep runs the full matrix

- **WHEN** the audit recipe runs against the demo dataset
- **THEN** every route renders in both viewports and both themes
  with its dropdowns and overlays captured open, into a run directory

#### Scenario: The review model finds the class

- **WHEN** a screenshot shows a law violation (a 73px dropdown, an
  icon-only pill, a mixed overflow, a contrast pair failing in dark)
- **THEN** the finding lands structured with evidence and routes
  through the pipeline as a fix change

#### Scenario: The suite pins the invariant

- **WHEN** a fixed class regresses (a dropdown under 90vw on mobile,
  a dropped count at the compact rung)
- **THEN** the standing suite fails in the lane gate

#### Scenario: The suite is reviewed before it runs

- **WHEN** the standing suite is written
- **THEN** the senior review model reviews its coverage, its
  can-fail strength, and its runtime budget before the first run
  counts
