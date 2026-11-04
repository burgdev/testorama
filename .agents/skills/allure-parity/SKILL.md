---
name: allure-parity
description: Allure parity for Testorama UI work — the vendored @allurereport/web-components source is the behavioral oracle; our tokens are ours. Use when building or reviewing report/tree/list/icon/hierarchy surfaces, or when a screenshot-pair comparison with Allure is needed.
---

# Allure parity

The vendored real Allure viewer (`node_modules/@allurereport/web-components`,
served at `/testruns/{id}/report/awesome/`) is **the oracle for behavior
and anatomy**. Our design tokens (`web/src/styles/tokens.css`,
`brand.css`), surfaces and extra features are **ours** — parity means
"acts and looks structurally like Allure, wearing our tokens," never
"copies their CSS."

## The law

1. **Anatomy from their source, not memory.** Before building or
   reviewing a report surface, read the corresponding upstream files.
   Known map (verify paths exist at your version, cite what you used):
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
2. **Screenshot pairs are the evidence.** For any hierarchy/tree/tab/
   icon change: capture ours (`/testruns/{id}?view=report` and the
   detail tree) and theirs (`/testruns/{id}/report/awesome/#` suitable
   view) on the SAME run, same viewport, light+dark. Pair every claim.
   `compare_testorama_awesome` exists for test details — extend the
   pattern to hierarchy; a simple script that always grabs both
   screenshots per view is acceptable and preferred over ad-hoc shots.
3. **Critic rounds before ship.** Feed the pairs to a vision critic
   (ours vs theirs, side by side) with the upstream source citations;
   fold P1/P2 findings before the milestone report.
4. **Icons: Allure's exact set** via `@allurereport/web-components/core`
   (`SvgIcon`, `allureIcons`) — never hand-rolled approximations.
5. **What is deliberately ours** (beyond parity, do not "fix" toward
   Allure): our tokens/themes, hide/unhide + verdicts, dashboards,
   ECharts/markdown attachment kinds, settings-driven grouping
   (add-grouping-settings), query/RSQL surfaces.

## Checklist for a parity-sensitive change

- [ ] Read + cite the upstream files you matched against
- [ ] Screenshot pairs (ours vs awesome) same run, both themes
- [ ] No "unknown"-labeled nodes anywhere in either tree
- [ ] Icons from allureIcons, sizes per their anatomy
- [ ] Vision critic round on the pairs, findings folded
- [ ] Our tokens only for color/spacing — no upstream CSS values copied
