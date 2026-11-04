## 1. Routing

- [ ] 1.1 Selecting a testrun opens the report directly (overview reachable via nav, not interstitial); new URL shape `/projects/{p}/testruns/{id}/report/#<result-hash>`
- [ ] 1.2 Remove the bare `/testruns/{id}/report/` SPA route (server's awesome viewer route untouched); redirects for old URLs

## 2. Layout

- [ ] 2.1 Left-only header: navigation collapsed into it, Allure nav style; remove the full-width spanning header
- [ ] 2.2 Right panel: full-height details, prev/next top right, big "Select a test" empty state

## 3. Left stack

- [ ] 3.1 Collapsible run-summary sections (test summary, global infos, result, defects, attachments)
- [ ] 3.2 Full-width search/filter with tags in the bar; quick filters: Retry, Flaky, Transition dropdown (no tag chips)
- [ ] 3.3 Status counts row (Total/Failed/Broken/Passed/Skipped); order-by (default run order); hierarchy-selection dropdown (grouping_options-aware)

## 4. Tree + behaviors

- [ ] 4.1 Initial expansion: level 1 always open; auto-open to first failure when one exists
- [ ] 4.2 Hide in a 3-dot menu (no delete), confirmation dialog, navigate to run overview on hide
- [ ] 4.3 History links open the exact same test (stable key) in the target run

## 5. Beyond-Allure views

- [ ] 5.1 Full-size centered dialog (details only, sensible max-width)
- [ ] 5.2 External chrome-free standalone route for one test's details
- [ ] 5.3 Open-in-Allure link; served brand.css kept in sync with web/src/styles/brand.css

## 6. Interactions + motion

- [ ] 6.1 Interaction audit: every control hover/focus/active + keyboard-operable + real state; journey tests pin the critical ones
- [ ] 6.2 Motion per impeccable: expansion, panel/dialog transitions, tree collapse — purposeful, reduced-motion aware

## 7. Verification + ship

- [ ] 6.1 Screenshot pairs (ours vs awesome, same run) per step; impeccable + DESIGN.md + PRODUCT.md throughout; vue-tsc/eslint strict/vitest + journey steps for the new URL law
- [ ] 6.2 Review (glm-5.3 max), fix round, commit, push, demo rebuild, archive
