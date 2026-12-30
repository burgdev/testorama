# Tasks: fix-ci-split-release-tail

THE LAWS: private clone on branch `fix-ci-split-release-tail` at
`d2f65243`; logs under `~/.tmp-ci/ci-tail-logs/`; never commit, never
push; a private `web/node_modules` in the clone.

## 1. The workflow

- [x] 1.1 `ci.yaml`: `concurrency.cancel-in-progress: true`; the header
  comment states the guard.
- [x] 1.2 `release-e2e` replaced by `journeys` (matrix of four) and
  `e2e-dogfood`.
- [x] 1.3 `ci` needs `web-security`, `journeys`, `e2e-dogfood`; its
  script reads all three.
  EVIDENCE: `prove-aggregator.py` (the job's own script under staged
  results): 92 cases, 0 failures. Mutants each red: `web-security` out
  of `needs`; out of the full loop (6); out of the fast-path loop (2);
  `journeys` out of the push loop (3). The base file reds on
  `web-security`.
- [x] 1.4 `justfile`: `journey *args`; two stale comments.
  `_ci-release-tail`'s commands unchanged.
  EVIDENCE: `just --dry-run journey --shard=2/4` ends in `--shard=2/4`
  under just 1.40.0 (this box) and 1.59.0 (CI's pin); with no argument
  the command is the old one.
- [x] 1.5 `docs.yml` comment, `DEVELOPMENT.md`, the test-strategy page.

## 2. The spec

- [x] 2.1 `ci-release`, "Three-tier verify ladder" MODIFIED.
  EVIDENCE: `build-deltas.py --check --root . --base-rev d2f65243`:
  zero lost words outside 5 declared spans, 2 insertions, 4 new
  scenarios; CHECK PASSED.

## 3. The proof and the gates

- [x] 3.1 The four shards, green, fresh server each (design section 6,
  with the first run's reds).
  EVIDENCE: `shards-summary.log`, `shards-rerun-summary.log`,
  `shard-N.run1.log`, `shard-N.run2.log`. The four `--list` outputs are
  disjoint and their union is the gate's 579 cells in 74 files.
- [x] 3.2 `actionlint` on `ci.yaml` and `docs.yml`: rc 0, with CI's
  flags and with its defaults.
- [x] 3.3 `openspec validate --all --strict`: 30 passed, 0 failed.
- [x] 3.4 `scripts/check-vocabulary.sh`: OK. `./devtool typos`: OK,
  2 findings at the recorded count 2.
- [x] 3.5 `./devtool test . ./cmd/devtool` (the workflow and justfile
  pins), at `-race`.
  EVIDENCE: `devtool-test.json`: ok, `cmd/devtool` 57.751s, exit 0.
- [x] 3.6 The first push run on `main` (the master's): the four shards
  and `e2e-dogfood` green, `ci` green.
  EVIDENCE (ticked 2026-12-30, fix-micro-2026-12-30-docs): `ci.yaml` run
  51694127123, the push of `09771c06`: `journeys (1/4)` to `(4/4)`,
  `e2e, dogfood, viewer-cookie cells` and `ci` all success.
