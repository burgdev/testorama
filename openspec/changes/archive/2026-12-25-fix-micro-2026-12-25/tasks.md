# Tasks: fix-micro-2026-12-25

Clone `~/.tmp-ci/micro-1225` at `14bdbdf5`; logs
`~/.tmp-ci/micro-1225-logs/`; the lane never commits.

- [x] 1. Token lint: the here-string; `TestTokenLintReadsADefinedTokenAsDefined`
  red at the base, green after; 200 of 200 runs green.
- [x] 2. gofmt on the two files; `TestGofmtCleanTree` red at the base
  naming both, green after.
- [x] 3. Journey cells: the lock polled; the requested delay pinned;
  green fresh, under late frames on two cores, and on loaded cores; the
  held lock, a 120 ms exit and an instant exit each red.
- [x] 4. `journey` and `visual` on a symlinked `web/node_modules`, no
  install; the viewer-cookie recipe's header comment brought up to date.
- [x] 5. The two `-t 60` lines.
- [x] 6. Deltas assembled and checked; `openspec validate --strict`;
  vocabulary; typos; `dev lint`.
