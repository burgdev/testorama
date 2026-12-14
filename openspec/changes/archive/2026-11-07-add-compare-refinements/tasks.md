# Tasks

- [ ] 1. Collapsible sections + attachments-collapsed-by-default;
       different-textual pairs show the first diff hunk as a teaser
       (context line + changed lines + "show full diff"); identical
       pairs fetch no bytes; differences first, identical grouped
       last; image differences preview a thumbnail pair
- [ ] 2. Same-vs-different marking (steps, attachments, sections,
       error): muted "= identical" marks, one-dot identical steps,
       auto-collapsed identical subtrees, tinted +/− one-sided rows,
       identical errors once, changed-first sections with the "N
       identical · show" summary, one chevron glyph
- [ ] 3. Side-by-side mode: detail columns only (ReportPane and the
       chain/scroll-sync/rail machinery deleted); the shared compact
       PairHeader carries the pager in both modes; the change list
       stays mounted in both modes (the ONE list)
- [x] 4. Opus UX review of the full compare surface (read-only) —
       findings folded in (opus-review.md; fold-ins in items 1-3 and
       5-9) or specced as the follow-up slice
- [ ] 5. Tests: collapse behavior, default states, preview lines,
       same-marks, the list dedup, no-fetch-for-identical,
       auto-select, the keyboard walk; existing compare specs stay
       green (honestly updated)
- [ ] 6. S5: text pairs render through TextCompare alone (the
       pair|diff segment, its preference and the dead synced scroll
       are gone)
- [ ] 7. S2/D3/D5/D10: compact pair header + tiny-delta hiding, one
       report link, default-base mark on the switcher alone, dead
       code deleted
- [ ] 8. Frictions 1+3: auto-select the first pair on landing; the
       keyboard walk in Diff mode (list j/k, header ←/→)
- [ ] 9. Spec bookkeeping: fold-ins + deferred follow-up slice
       recorded in proposal.md; the step-parameter truth gap recorded
       as a known gap
- [ ] 10. Review (sonnet-5-5), fix round, commit, archive
