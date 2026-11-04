# Test strategy: the layered verification battery

## Why

This session shipped UI features that were unreachable (dashboards nav),
wired wrong (grouping tabs vs tree), visually broken by a missing token
(`--tor-space-5`), and served stale (demo binary drift) — none caught by
the existing gates, because every gate is targeted to the touched
packages. The catchup review (run once, manually) found 3 red tests at
HEAD that targeted gates missed for hours. Verification needs layers
that see what unit/targeted tests cannot: user journeys, cross-commit
interaction, visual truth, and build provenance.

## What Changes

Five verification layers, in force order:

1. **Journey tests (E2E, hard gate)**: Playwright against a real server
   (embedded dist, seeded demo data) walking the ~15 user journeys —
   nav reachability of every section, run → report opens directly,
   grouping tabs rebind the tree, dashboards list → create-from-template
   → board renders non-zero KPIs, ECharts attachment renders, hide via
   3-dot menu with confirmation, history link opens the exact same test
   in the other run. **Zero non-2xx fetches** asserted on every page.
2. **Catchup battery (standing commit gate)**: full suite on a clean
   `git archive` of HEAD after every orchestrator commit — never the
   working tree, never targeted-only.
3. **Token lint**: every `var(--tor-*)` referenced in web/ exists in
   tokens.css/brand.css — wired into `just web` gates.
4. **Build badge**: build hash + timestamp visible in the UI (footer or
   settings); stale-serving becomes a glance, not a forensic session.
5. **Automated screenshot pairs** (per the allure-parity skill): after
   demo rebuilds, capture ours-vs-awesome on the same run for the
   canonical views; a board-keeper chore diffs them.

## Capability: verification

### ADDED Requirement: Journey tests gate user reachability

- **WHEN** the journey suite runs against a seeded server and the
  embedded dist
- **THEN** every user journey completes and every page completes with
  zero failed fetches

### ADDED Requirement: Commits verify clean HEAD

- **WHEN** the orchestrator commits a change
- **THEN** the full suite runs against a clean archive of that commit
  before push is considered done

### ADDED Requirement: Design tokens resolve

- **WHEN** the web gate runs
- **THEN** every referenced `var(--tor-*)` token is defined, else fail

## Tasks

- [ ] 1.1 Journey suite + seeded-server harness (rides the demo
      recipe); the 15 journeys + zero-failed-fetches assertion
- [ ] 1.2 Catchup battery as a just recipe (archive → full suite) and
      into the orchestrator commit gate + lane skill
- [ ] 1.3 Token lint script + just web wiring
- [ ] 1.4 Build badge in the UI
- [ ] 1.5 Screenshot-pair automation (ours + awesome per canonical
      view) + board-keeper chore
- [ ] 1.6 Review, fix round, commit, archive
