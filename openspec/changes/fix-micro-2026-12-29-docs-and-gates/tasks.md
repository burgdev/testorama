# Tasks: fix-micro-2026-12-29-docs-and-gates

Clone `~/.tmp-ci/micro-1229` at `38eb4627`; logs
`~/.tmp-ci/micro-1229-logs/`; the lane never commits.

- [x] 1. `enterProject`'s comment.
- [x] 2. The two right-anchor comments and the `web-ui-shell` delta.
- [x] 3. `lane-worker`: the listening pid.
- [x] 4. The vocabulary gate and its cells. (red gatecells-red-base.log, green gatecells-green.log, mutant-no-others.log, mutant-no-exclude-standard.log)
- [x] 5. The own-server wait and its cells. (red gatecells-red-base.log, green gatecells-green.log, mutant-no-bound.log, mutant-stranger-reread.log)
- [x] 6. The two workflows, their pin, the two pages, the two deltas. (triggers-red-base.log, triggers-green.log; actionlint in land-check.log)
- [x] 7. A20 in `AGENTS.md`.
- [x] 8. The grace period: chart, page, version, pin. (grace-red-base.log, grace-green.log, helm-chart.log)
- [x] 9. The pipes, the pnpm line, one docs line, the visual block. (pipe-red-base.log, pipe-green.log, pnpm-red-base.log, pnpm-green.log, visual-serial-base.log, visual-serial-tip.log)
- [x] 10. The gates: `openspec validate --strict`, vocabulary, typos, the
  type check, land-check, `dev lint`. (openspec.log, vocabulary.log, typos.log, web-types.log, land-check.log, dev-lint.log)
