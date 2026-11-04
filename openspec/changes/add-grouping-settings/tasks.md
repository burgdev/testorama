## 1. Server: settings-driven groupers

- [ ] 1.1 Validate `grouping_options` (subset of known groupers, no duplicates, order preserved; honest 400 with the accepted list) + settings-plane row + docs
- [ ] 1.2 Tree API serves the effective grouped-by list (settings-derived; virtual projects compose the same way)
- [ ] 1.3 Server tests: tab list per setting, default `["suites"]`, invalid-value refusals

## 2. Server + web: unknown-level dropping

- [ ] 2.1 Unknown-skip in tree building per the vendored Allure source (cite the file+behavior in a code comment); result attaches to nearest known ancestor
- [ ] 2.2 Conformance fixture with missing intermediate labels; zero unknown-named nodes across every grouping kind

## 3. Web: tabs from the one source

- [ ] 3.1 Remove hard-coded tab arrays; derive tabs from the tree API's list; session-persist the tab choice
- [ ] 3.2 Web tests: settings-driven tabs render in order, default Suites-only, no phantom tabs

## 4. Verification + ship

- [ ] 4.1 Screenshot pair (ours vs vendored-awesome, same run) proving no unknown nodes in both — attach to the milestone report
- [ ] 4.2 Hierarchy parity deep-dive per .agents/skills/allure-parity/SKILL.md: tree anatomy reviewed against the vendored source (chevrons, pills, icons, spacing, indentation), findings folded or speced
- [ ] 4.3 Review (glm-5.3 max), fix round if demanded, commit by strict pathspec, push, demo rebuild, archive
