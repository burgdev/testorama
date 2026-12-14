---
name: allure-parity
description: Allure parity for Testorama UI work — the vendored AWESOME report is the parity oracle; @allurereport/web-components is the component library we MUST reuse. Use when building or reviewing report/tree/list/icon/hierarchy surfaces, or when a screenshot-pair comparison with Allure is needed.
---

# Allure parity

The vendored real Allure report (`/testruns/{id}/report/awesome/`) is
**the parity oracle** — parity is measured against awesome's behavior
and anatomy, not against the library's demo pages. The
`@allurereport/web-components` package is **the component library we
MUST consume**: if a component exists, use it (directly or behind a
thin Vue/PreactIsland wrapper) — never re-invent it. Build our own only
when we genuinely need different features or behavior, and say why in
the code. Our design tokens (`web/src/styles/tokens.css`,
`brand.css`) and extra features remain **ours** — parity means "acts
and looks structurally like awesome, wearing our tokens, built from
Allure's own components where they exist."

## The law

1. **Anatomy from awesome, implemented from their components.** Before
   building or reviewing a report surface: study the awesome report on
   the same data (that's the spec), then check
   `@allurereport/web-components` for the pieces (tree items, status
   icons, badges, tabs, attachments viewer) and consume them.
   - Tree rows / hierarchy: their tree item components — chevron size,
     count-pill treatment, status icon placement, marker icons
     (`lineArrowsRefreshCcw1` = retry/flaky family, `lineAlertsNew` =
     new), row height (~36px), indentation rhythm.
   - Unknown levels: their tree builder SKIPS absent/unknown parent
     levels (no "unknown" nodes); results attach to the nearest known
     ancestor. Never synthesize unknown nodes.
   - Tabs/grouping: their tab set + behavior when a group is empty.
   - Status chips: filled badge + bold numeral per status.
   - Attachments: their kind classification is pinned by our conformance
     test that reads the vendored dist (web/tests) — extend, never fork.
2. **Reuse over re-invention (hard rule).** Never hand-roll an existing
   Allure component. Precedent in our code: `PreactIsland` wrapping
   `TreeItemIcon`/`SvgIcon`/`allureIcons`. Custom implementations are
   justified ONLY by different features/behavior — and the wrapper must
   note what differs and why.
3. **Screenshot pairs are the evidence — and they are TRANSIENT.** For
   any hierarchy/tree/tab/icon change: capture ours and awesome on the
   SAME run, same viewport, light+dark. `compare_testorama_awesome`
   exists for test details — extend that pattern; preferred is a simple
   script that always grabs BOTH screenshots per view (no ad-hoc
   single shots). `.parity/` is GITIGNORED — pairs are review-time
   evidence only (regenerable via `just parity-capture`), NEVER
   committed; the durable record is the critic verdict (text) filed
   under the change. Pairs accompany every milestone report.
4. **Critic rounds before ship.** Feed the pairs to a vision critic
   (ours vs theirs, side by side) with the upstream source citations;
   fold P1/P2 findings before the milestone report.
5. **Icons: Allure's exact set** via `@allurereport/web-components/core`
   (`SvgIcon`, `allureIcons`) — never hand-rolled approximations.
6. **What is deliberately ours** (beyond parity, do not "fix" toward
   Allure): our tokens/themes, hide/unhide + verdicts, dashboards,
   ECharts/markdown attachment kinds, settings-driven grouping
   (add-grouping-settings), query/RSQL surfaces.

## Checklist for a parity-sensitive change

- [ ] Studied awesome on the same data + checked web-components for the pieces; cited what you matched
- [ ] Reused Allure components where they exist (wrappers note what differs + why, or none were hand-rolled)
- [ ] Screenshot pairs (ours vs awesome) same run, both themes
- [ ] No "unknown"-labeled nodes anywhere in either tree
- [ ] Icons from allureIcons, sizes per their anatomy
- [ ] Vision critic round on the pairs, findings folded
- [ ] Our tokens only for color/spacing — no upstream CSS values copied
