## 1. Server: settings-driven groupers

- [x] 1.1 Validate `grouping_options` (subset of known groupers, no duplicates, order preserved; honest 400 with the accepted list) + settings-plane row + docs
- [x] 1.2 Tree API serves the effective grouped-by list (settings-derived; virtual projects compose the same way)
- [x] 1.3 Server tests: tab list per setting, default `['suites']`, invalid-value refusals

## 2. Server + web: unknown-level dropping

- [x] 2.1 Unknown-skip in tree building per the vendored Allure source (cite the file+behavior in a code comment); result attaches to nearest known ancestor
- [x] 2.2 Conformance fixture with missing intermediate labels; zero unknown-named nodes across every grouping kind

## 3. Web: tabs from the one source

- [x] 3.1 Remove hard-coded tab arrays; derive tabs from the tree API's list; session-persist the tab choice
- [x] 3.2 Web tests: settings-driven tabs render in order, default Suites-only, no phantom tabs

## 5. The refinements evolution (add-report-refinements items 9 + 6 + 5-ext)

- [x] 5.1 Vocabulary evolution: `files` dropped from grouping_options (server vocab, honest 400, Report defaults editor, docs)
- [x] 5.2 Flat: pinned first in the hierarchy dropdown, always offered, selectable (the report's flat list mode; no tree fetch under it)
- [x] 5.3 Hide-all: empty grouping_options = only Flat (absent = the Suites default; effective list serves [] verbatim)
- [x] 5.4 Remember-last DURABLE on the user-pref plane (grouping_last; flat/tabs/custom labels; hidden-remembered → first visible)
- [x] 5.5 Phantom selection (item 6): leaves select by result id only — a selected group never rings its child leaves; regression spec (≤1 .trow selected, ring never a status token)
- [x] 5.6 Mixed same-level trees (item 5 extension): the conformance fixture pins suite folder + bare results at the SAME level (Allure builder cited)

## 4. Verification + ship

- [x] 4.1 Screenshot pair (ours vs vendored-awesome, same run) proving no unknown nodes in both — attach to the milestone report
- [x] 4.2 Hierarchy parity deep-dive per .agents/skills/allure-parity/SKILL.md: tree anatomy reviewed against the vendored source (chevrons, pills, icons, spacing, indentation), findings folded or speced
- [ ] 4.3 Review (glm-5.3 max), fix round if demanded, commit by strict pathspec, push, demo rebuild, archive
