---
description: How to run the frontend audit sweep, read its manifest and FINDINGS.md, and route what it finds into fixes — the on-demand recipe, never a gate.
---

# The frontend audit

The frontend audit is how Testorama hunts look-and-feel regressions
across the whole matrix: every route × three widths (390 / 820 /
1440) × both themes × both roles, with every dropdown, dialog and
sheet captured open. The class of bug it exists for — a menu that
renders 73px wide on a phone, a count that collapses to an icon, a
label that fails contrast only in dark theme, a page that scrolls
sideways at 390 — is invisible to unit tests and tedious to check by
hand. The audit finds them systematically, routes each finding into
the normal change pipeline, and pins the fix with a standing suite so
it stays fixed.

The audit runs **on demand and is never a gate**: no lane check,
release flow, or CI job fails or waits on it. It is a recipe you run
when you want fresh evidence.

## Run it

Everything goes through `just`:

| Command | What it does |
| --- | --- |
| `just audit-frontend` | the full matrix (the current demo inventory: 35 route records, 113 triggers, ~840 cells) |
| `just audit-frontend --quick` | the dev loop: light theme, 390 + 1440 only |
| `just audit-frontend --plan` | print the route + trigger inventory, no browser |
| `just audit-frontend --filter testruns` | one route subtree |
| `just audit-frontend --run <id>` | resume / extend an existing run directory (existing screenshots are skipped) |
| `just audit-frontend --phases base,open` | selected phases only |

The recipe starts the demo server if it is not running (the same
`just demo serve` server) and seeds the `examples-huge` scale project
when it is absent — that seed is a one-time multi-minute upload
(inert afterwards). The sweep itself is
`scripts/screenshot-sweep.mjs`; its header documents the full output
contract.

**When the run fails.** The sweep exits non-zero on exactly three
conditions: a trigger found in the source that is neither captured
nor listed skipped-with-reason; a route record that is neither
materialized nor skipped-with-reason; or a cell that errored during
capture. Measurements never fail the run — they are data for the
review loop, not verdicts.

## The run directory

Each run lands under `.review/screens/<run>/` (evidence, not
build output — the directory is committed policy for review rounds):

| File | What it is |
| --- | --- |
| `manifest.json` | the full run record — schema below |
| `inventory.json` | the generated route + trigger inventory (parsed from source at run start) |
| `FINDINGS.md` | the structured findings file (generated skeleton; the review loop grows it) |
| `base-<route>-<theme>-<w>.png` | route cells (populated state) |
| `styleguide-sg-<section>-<theme>-<w>.png` | the `/_styleguide` section cells |
| `open-<key>-<theme>-<w>.png` | trigger-open cells (dropdowns, dialogs, sheets, menus) |
| `hover-<key>-<theme>-<w>.png` | hover previews — desktop widths only, never at 390 |
| `state-<name>-<theme>-<w>.png` | empty / error / not-found / loading fixtures (route-intercepted) |
| `role-<route>-<role>-<theme>-<w>.png` | admin vs non-admin cells |
| `scale-<route>-<theme>-<w>.png` | the `examples-huge` scale cells |
| `focus-<route>-<theme>-390.png` | focus-visible at 390 (first Tab) |

Filenames are flat: trigger keys sanitize `/` → `_` and `@` → `~`.

## The manifest

One JSON record for the whole run:

```json
{
  "run":     { "id": "…", "startedAt": "…", "base": "…", "gitHead": "…" },
  "matrix":  { "viewports": [390, 820, 1440], "themes": ["light","dark"], "roles": ["admin","non-admin"] },
  "cells":   [ /* one per captured screenshot */ ],
  "routes":  { "inventory": [...], "skipped": { "record": "reason" }, "check": "pass" },
  "triggers": { "inventory": [...], "captured": {...}, "skipped": {...},
                "runtimeOnly": [...], "missing": {...}, "check": "pass" }
}
```

Each **cell** carries `id`, `kind` (base / styleguide / open / hover /
state / role / scale / focus), `route`, `path`, `theme`, `viewport`,
and a `measurements` block — the sweep's DOM measurements, so
reviewers never pixel-count by eye:

- `scrollWidth` / `viewportWidth` / `scrollGate` — the sideways-scroll check
- `minFontPx` — the smallest computed font-size on the cell
- `smallInteractive` — interactive boxes under 44px (the coarse-pointer floor)
- `pointer` — the touch-emulation evidence (`coarse` is true only at 390)
- `axeColorContrast` — axe-core color-contrast violations, both themes
- `panelWidthRatio` / `panel` — for open cells: the panel that
  appeared on the click (baseline-diffed) ÷ viewport width
- `axeSkipped` — **why axe did not run on this cell**. A skip is
  recorded honestly and never reads as a clean result: the run header
  counts skips separately, and "contrast NOT verified" is stated
  wherever they exist.

The **triggers** block is the completeness check: every
`TorPopover` / `NSelect` / `TorToolbarMore` / `TorSheet` / `TorDialog`
trigger in `web/src` is keyed by `data-testid` and attributed to its
routes; each must appear under `captured` (with its cell ids) or
`skipped` (with a curated reason — tooltips that never open on touch,
demo-unreachable contexts). `runtimeOnly` lists DOM triggers the
source scan did not predict (informational); `missing` fails the run.

## Reading FINDINGS.md

Findings are structured, one entry per finding, de-duplicated across
route batches into the run's single `FINDINGS.md`:

```text
- **page**: report-external (light, 390px) — base-report-external-light-390.png
  - element: documentElement
  - law: L11-adjacent + L8 (ids per web/tests/designLaw/laws.ts)
  - measurement: scrollWidth 669 > viewport 390
  - file: (runtime — attribute via the review loop)
```

Every category cites its law **ids** explicitly. The canonical
registry is `web/tests/designLaw/laws.ts` (L1–L23); the `-adjacent`
suffix marks a `DESIGN.md` prose rule cited together with its nearest
law. The generator self-checks every cited id against the registry
and fails the run on drift — a citation that names nothing real never
reaches review.

## The review loop

Two models, fixed roles:

1. **The implementation model writes the sweep** (scripts,
   manifest, screenshots) — it never reviews its own output.
2. **The review model reviews the cells in route batches** —
   measurements plus screenshot, looking for what measurements miss:
   gestalt, parity with the vendored Allure report, visual overflow,
   icon-only pills, mixed separators. Each batch's findings land in
   the shared `FINDINGS.md` in the structured format above.
3. **The orchestrator dispatches the batches** and owns the merged
   result; the loop ends when every route batch has been reviewed and
   the findings are de-duplicated.

The review reads measurements first — a contrast number, a
`panelWidthRatio`, a `minFontPx` — and uses the screenshot for what
numbers cannot say.

## Rulings: RULINGS.md

Aggregated findings and improvement proposals go to the UX designer
pass, which rules each one **keep / change / defer**. Every record in
the run's `RULINGS.md` carries: the finding id, the verdict, the why,
and the `DESIGN.md` / `PRODUCT.md` section relied on.

- **change** becomes a spec'd fix change (the ruling's values and
  pins are the spec content),
- **defer** carries forward as BLOCKED with its wording,
- **escalate** marks rulings that change product truth — behavior,
  information architecture, or vocabulary — and waits for the owner.

## From finding to fix (never a side-fix)

Nothing found by the audit is fixed in the audit lane. The pipeline:

1. Findings enter the change's **fix-candidates worklist**
   (`openspec/changes/add-frontend-audit/fix-candidates.md`), one
   S-C id per cluster-able class.
2. Each cluster becomes its **own fix change** — spec, zone map,
   code review, before/after screenshot evidence at both themes and
   all three widths.
3. The fix change lands, then **extends the standing suite** to pin
   what it fixed and deletes its known-list entries.

The standing suite pins **only landed fixes, never known-failing
classes** — a spec that reds the gate on seed day is a bug in the
suite, not coverage. Its tiers and budgets are documented in the
[audit chapter](https://github.com/burgdev/testorama/blob/main/web/STYLEGUIDE.md)
of the web style guide (`web/styleguide/audit.md` in the repository).

## The custom-surface waiver

If the audit or a fix needs a new scoped style or a near-duplicate
component outside `ui/` and the tokens, that is law **L21** territory:
it fails the design-system ratchet unless the code carries a recorded
waiver — `design-law-ok L21: <why>` — and the waiver count is exact
in both directions. A waiver is a ruling, not an escape hatch.
