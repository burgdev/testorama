# Tasks: fix-ui-polish

- [x] 1. Tree styles revival: the orphaned CSS block (children reveal,
       load-more, reduced-motion chevron, leaf markers) moved back
       inside TreeNodeRow.vue's scoped style block; the four features
       render again (source-scan law + DOM presence,
       web/tests/treeStylesRevival.spec.ts)
- [x] 2. The status word drops from the runs row (the shape-coded icon
       carries it in title/aria; status never color-alone)
- [x] 3. res_ ids move into the expanded panel (full id, mono, titled;
       the row strip stays clean at list level)
- [x] 4. 'attached' gets its own accent class (.r-attached:
       --color-accent-bg-subtle family, never the amber diff mark)
- [x] 5. Branch renders as the first chip under By test name
       (before the run's property chips)
- [x] 6. The summary line reads 'N test runs · N tests' with
       'loaded so far' when a page is still behind the pager
- [x] 7. Expand all / Collapse all quiet buttons on the tool row
       (disabled honestly; act on the visible groups, both groupings)
- [x] 8. The dead vs drops opacity .6 (keeps --color-text-muted, AA)
- [x] 9. Roving keyboard focus: the surface is a role=tree (bands
       level 1, rows level 2), ONE tab stop, ↑/↓ walk, →/←
       expand/collapse, Home/End, Enter opens (band toggles, row
       follows its result link)
- [x] 10. Regressions: the runs family + floors ledger stay green;
        new web/tests/defectsRunsPolish.spec.ts pins items 2-9
- [x] 11. Gates: export TMPDIR=$HOME/.tmp-ci; cd web && pnpm vue-tsc -b
        && pnpm vitest run (full suite, 1881/1881 green)
