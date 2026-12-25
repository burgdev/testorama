# Proposal: fix-micro-2026-12-25

A13's micro of Dec 25: the day's config, test, comment and docs fixes in
one change, each queued by a review or a landing. One spec-as-list, one
lane that also implements, one review, one landing. No product logic, no
file under `web/src`, no migration; no UI review owed (A18: no pixel
moves).

## Why

1. **The token lint's SIGPIPE race** (the lander's report of
   fix-notice-copy-pair-flake, "Reds on the way" 1).
   `scripts/token-lint.sh` asked `printf … | grep -qxF` under `pipefail`:
   grep leaves at its match, printf may die of SIGPIPE, and a defined
   token read as MISSING (2 of 20,000 runs).
2. **Two gofmt-dirty files on `main`**: `internal/db/ingestplans.go` and
   `internal/db/upgrade_00068_test.go`. Nothing reddened: CI's `fmt`
   rewrites and never compares.
3. **The journey cells' clocks** (the code review of
   fix-notice-state-keyboard-shield, O2; the review of
   fix-shield-scroll-lock-release, Q1 and O1).
   `expectClosedAndReturned` read the scroll lock once after a fixed
   wait; the house-laws cell bounded the reduced-motion exit by elapsed
   time (115 and 127 ms read on busy boxes for an 80 ms step).
4. **`just visual` and `just journey` refuse a symlinked
   `web/node_modules`**, which every lane has.
5. **The stop timeout**: a stop can take 49 s, so `docker stop -t 50`
   leaves 1 s; the backup example gave no `-t` at all.

## What changes

1. The membership test reads a here-string. Pin:
   `cmd/devtool/token_lint_test.go`, deterministic (a definitions list
   many pipe buffers long).
2. `gofmt -w` on the two files, byte for byte. Pin:
   `TestGofmtCleanTree` (`cmd/devtool/gofmt_tree_test.go`).
3. The lock read is polled. The exit is pinned on the delay the shell's
   close REQUESTS (`setTimeout(finishClose, …)` asked for 80), not on
   elapsed time; the elapsed figure is logged. The recorder is installed,
   and its installation awaited, BEFORE Escape is pressed: the old cell
   sent both together, and on a loaded box the key was handled first.
4. `journey` and `visual` accept a symlinked modules directory and then
   SKIP the install. See "The ruling to check".
5. `-t 60` in the backup example and in the stop-bound sentence of
   `docs-site/docs/self-hosting/database-storage.md`, and in the upgrade
   page's stop command (`docs-site/docs/self-hosting/upgrade.md`).

## The ruling to check (item 4)

The brief asked for a directory check that follows the link, "nothing
else". The check alone is not safe: the refusal exists because both
recipes then run `pnpm install`, which through a link can remove or
rewrite the shared install (fix-micro-2026-12-12, item 2). So the lane
also skips the install when `web/node_modules` is a symlink. The other
installing recipes keep their refusal unchanged.

A linked install is run as it is: a lockfile moved on the branch is not
installed, and the run uses what the link holds.

Not calling `pnpm install` is not enough by itself: pnpm's
`verifyDepsBeforeRun` makes `pnpm exec` install, and the current pnpm
documentation names `install` as its default (the pinned 10.28.2 leaves
it unset). Both `exec` lines therefore turn the check off.

## Spec deltas

- `ci-release`: "Three-tier verify ladder" modified (item 4); added "The
  Go files are gofmt-clean" (item 2) and "The token lint answers the same
  on every run" (item 1).
- `journey-battery`: "A journey waits on a stable fact" modified (item 3).
- `server-ops`: "Every production stop path closes its server" modified
  (item 5).

## Returned, not absorbed

- `scripts/check-org-scope.sh`, `scripts/verify-release.sh` and
  `scripts/ci/helm-chart.sh` also pipe `printf` into `grep -q` (item 1's
  race class; their inputs are small).
