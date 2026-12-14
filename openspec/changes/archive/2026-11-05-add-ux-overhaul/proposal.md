# Overall webpage improvement, UX-designer-led (Claude Opus)

## Why

The user ordered: after the report redesign and test strategy land, do
an overall improvement of the webpage with HEAVY help from the UX
designer (Claude Opus). This change defines the method; the concrete
findings become spec deltas and tasks as the audit produces them.

## What Changes

- **Phase 1 — Opus audit (Claude Opus lane, read-only):** a full-site
  screenshot walk on the demo (projects overview, runs list, cases,
  defects, dashboards, settings planes, login/whoami, notifications,
  report surfaces — post-redesign) reviewed against DESIGN.md,
  PRODUCT.md, the impeccable skill, and allure-parity where Allure is
  the reference. The audit ALSO checks interaction correctness (hover/focus/active,
  keyboard, state-reflecting controls) and motion (impeccable-skill
  animation wherever it aids understanding — missing or gratuitous).
  Deliverable: a prioritized P1/P2/P3 findings list,
  every item with the exact view, what's wrong, and a concrete
  token/component-level fix. The findings ARE this change's spec deltas.
- **Phase 2 — batches:** each accepted finding batch runs as a web-zone
  lane (glm-5.3) with an Opus critic round on before/after screenshot
  pairs before each milestone — heavy designer involvement, not a
  one-shot review.
- **Non-goals:** re-deciding what add-report-redesign is rebuilding;
  backend behavior changes (UI-only unless a finding demands a small
  API fix — then speced separately).

## Capability: web-ux

### ADDED Requirement: Designer-led improvement loop

- **WHEN** phase 1 completes
- **THEN** every P1/P2 finding is a ticked-able task in this change with
  an attached before/after screenshot pair and an Opus critic verdict

## Tasks

- [ ] 1.1 Opus audit walk + prioritized findings (becomes 2.x tasks)
- [ ] 1.2 Findings triage with the user (accept/defer per batch)
- [ ] 2.x (created per accepted finding batch)
- [ ] 3.1 Final Opus pass: full-site after-walk, ship verdict
- [ ] 3.2 Review, commit, archive
