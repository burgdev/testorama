# Docs screenshots: theme-paired captures of the live demo on every guide page

## Why

The user-facing guides describe surfaces the reader has never seen:
defects, dashboards, the report, milestones, spaces. Words carry the
behavior; a picture carries the shape. The owner's request (verbatim):
"Add screenshots to the docu (auto generated, light and dark theme,
based on docu theme). This is for the user facing docu, e.g. defects,
dashboard and so on .."

Screenshots rot, so they must be GENERATED, never hand-tended PNGs:
every pair is captured from the live demo by one command, follows the
docs site's own light/dark toggle, and rebuilds clean on a fresh
clone (placeholders there, real captures wherever the demo ran).

## What Changes

- `scripts/docs-screenshots.mjs`: the generator. Discovers demo
  entities through the public API (nothing pinned), captures every
  guide surface in BOTH themes (the B1A-01 law: both localStorage
  keys set per context) from the login-free demo at
  127.0.0.1:8670, writes stable-name PNGs under gitignored
  `docs/assets/screenshots/`, and emits `docs/_docs-shots/` fragments
  (one per shot: the light image `#only-light`, the dark one
  `#only-dark`, plus a freshness note) — the changelog/schema
  generated-fragment pattern.
- Wiring: `just docs screenshots` regenerates (demo server + seed +
  capture); `_docs-screenshots-ensure` runs as a `_docs-build` /
  `_docs-serve` dependency so the site always resolves — real PNGs
  where they exist, the committed placeholder pair elsewhere. A fresh
  clone builds strict-green without any captures.
- Pages: every user-facing guide carries its pairs — the hero shot
  under the page intro plus step shots where a feature is described
  (testruns list/report/at-scale/milestones, compare diff + dual,
  cases list + detail, defects registry + detail, dashboard + builder,
  requirement sources, notification settings, settings general +
  spaces + the space landing). The docs front door gets the projects
  overview; the guides index carries the freshness note.
- Styling: `docs/assets/shots.css` — the `figure.shot` chrome
  (DESIGN.md radius scale, theme-aware border + shadow, quiet
  caption), riding Zensical's native `#only-light`/`#only-dark`
  theme-fragment mechanism.

## Capabilities

### New Capabilities
- `docs-screenshots`: generated, theme-paired screenshots embedded in
  the guide pages through the docs theme's own mechanism
