## 1. The generator (scripts/docs-screenshots.mjs)

- [x] 1.1 Shot table: one entry per guide surface, stable names, content waits on the surface's own testids, entity discovery via the public API (run/case/defect/board/space/avantgarde), skip + manifest record when the demo lacks the data
- [x] 1.2 Both-theme capture (fresh context per theme, BOTH localStorage keys — B1A-01), fonts-ready + settle window, 1440×900 viewport, no fullPage, scrollWidth recorded
- [x] 1.3 `--ensure` mode: fragments + freshness note only (no browser, no web/node_modules) — real captures where the PNGs exist, the committed placeholder pair elsewhere
- [x] 1.4 Committed placeholder pair (docs/assets/img/shot-placeholder-{light,dark}.svg)

## 2. The docs theme

- [x] 2.1 Fragments ride Zensical's `#only-light`/`#only-dark` image mechanism
- [x] 2.2 `docs/assets/shots.css`: the `figure.shot` chrome (DESIGN.md radius, theme-aware border + shadow, quiet caption) wired through `extra_css`

## 3. The wiring

- [x] 3.1 `just docs screenshots` — demo server + demo seed + capture + fragments, idempotent
- [x] 3.2 `_docs-screenshots-ensure` as a `_docs-build`/`_docs-serve` dependency (fresh clone builds strict-green on placeholders)
- [x] 3.3 Captures gitignored (`docs/assets/screenshots/`, `docs/_docs-shots/`); stable names; freshness note fragment

## 4. The pages

- [x] 4.1 docs/index.md — the projects-overview hero
- [x] 4.2 guides/index.md — the freshness note
- [x] 4.3 guides/testruns.md — runs list hero, the report, the at-scale report, milestones
- [x] 4.4 guides/compare.md — diff mode, side-by-side mode
- [x] 4.5 guides/testcases.md — cases list hero, case detail
- [x] 4.6 guides/defects.md — registry hero, defect detail
- [x] 4.7 guides/dashboards.md — board hero, the builder
- [x] 4.8 guides/requirements.md — requirement sources (settings)
- [x] 4.9 guides/notifications.md — notification settings
- [x] 4.10 guides/projects-settings.md — settings hero, spaces admin, the space landing

## 5. Gates

- [x] 5.1 `just docs build` strict-clean with the real pairs embedded
- [x] 5.2 Generator idempotent (re-run `--ensure` → byte-identical fragments; full capture re-run → same stable names)
- [x] 5.3 Vocabulary gate: the banned word not introduced (chromium.launch() is the Playwright API, same as the committed screenshot-sweep.mjs)
