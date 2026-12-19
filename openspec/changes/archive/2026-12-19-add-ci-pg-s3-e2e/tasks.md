# Tasks: add-ci-pg-s3-e2e

CI, one storage test and one devtool pin: no file under `web/src/`
changes (A18: no pixel moves; the proof is the empty diff under
`web/src`; the code review alone). The implementer never commits; the
master lands by strict pathspec and re-checks the committed tree. This
change lands AFTER `fix-pg-s3-blockers` (design 8). The master's rulings
of the spec review's round 1 are settled in design R1–R14.

## 1. The spec (rounds 1 and 2 — DONE in the tree, uncommitted)

- [x] 1. The change dir: `proposal.md` (the user's item 3 verbatim; no
      deployment hostname), `design.md` (the facts of section 1 measured
      on `main` `a65e02b2`; the rulings R1-R14; the script's, the job's
      and the guard's shape; the absorbed move's acceptance; the cost),
      this file.
- [x] 2. ONE delta in `ci-release`: one MODIFIED requirement (`Three-tier
      verify ladder`, three declared spans, pure additions, lost words 0)
      and two ADDED requirements, true additions — `Postgres + S3 end to
      end in CI` and `Docker-gated suites never skip silently` —
      assembled by `build-deltas.py` under the lane's logs dir;
      `--check --root` rc 0.
- [x] 3. The gates: `openspec validate add-ci-pg-s3-e2e --strict`
      green; the design 400 lines or fewer; `bash
      scripts/check-vocabulary.sh` green and the L-word absent from the
      untracked change dir; the typos count green; no line-number
      citation.
- [x] 4. The evidence kept under `/home/tobias/.tmp-ci/ci-e2e-logs/`:
      the four CI job logs (runs `50311680203` green and `50225469344`
      failed), the skip probe, the image pulls and Garage's start
      (`containers/`), the P0 probe (`probe/p0-probe-4.log`).
- [x] 5. Round 1's cures: D1–D9 in the design and the delta, F1–F5
      folded verbatim with their greps (the round-1 record).

## 2. The script `scripts/ci/e2e-pg-s3.sh` (the implementation pass — DONE)

The evidence of every tick is under `/home/tobias/.tmp-ci/ci-e2e-logs/`
(the lane's logs dir); the proofs' logs name the script's bytes
(`sha256 09331f34…`).

- [x] 6. The script per design 3 (S0-S10): `set -euo pipefail`, the EXIT
      trap, the port band 8951-8953 asserted free, every credential
      generated per run (R9), Postgres pinned with the initdb args and
      its collation asserted over TCP (the image's initdb runs a
      socket-only server `pg_isready` answers early), Garage pinned with
      its layout, key and bucket asserted (status, layout assign, layout
      apply, key create, bucket create, bucket allow — the layout first:
      every admin operation before it answers `Layout not ready`),
      `serve` started by job control with its pid recorded, its exe and
      listener checked, the banner read as the e2e reader does (the
      address is the first token after `serving on`; `base_url=` admitted
      after `auth=keys`), the admin four, the two `scripts/testo.sh
      upload` legs, the tus leg, the read sweep, the log scan, the
      cleanup. ONE script, run from S0 to S10 with `die` for the rig and
      `fail` for the product (one run reports every defect).
- [x] 7. The fixtures: `scripts/ci/fixtures/allure-tus/000-tus-attachment-result.json`
      (one Allure2 result naming `big-attachment.txt`, generated at run
      time, 64 KiB).
- [x] 8. THE PIN OF THE JOB: `proof-main-red.log` — against `main`
      `a65e02b2`'s binary: rc 1, 12 assertions red, the two P0 defects
      in one log (FAIL 10-11: `GET /api/v1/projects` and the project
      detail answer 500 to the UI's key; the server log carries
      `SQLSTATE 42803`; FAIL 1-6 and 12: the three upload legs die on
      curl 52 / EOF and the log carries 6 `panic serving` lines).
      `proof-cured-green.log` — against `afef8f98`'s binary (a scratch
      clone of the sibling's): rc 0, `green end to end`. The fix round
      (the code review's D3): the tus run's 64 KiB attachment read back
      like the batch leg's — every result, every attachment: status,
      size and sha256 (the expected hash from the generated file), and
      the server's `tus: upload stored … size:65536 hash:…` line; its
      mutants M-S8 (the attachment dropped from the upload) and M-S9
      (the expected hash mutated) red at S8 (`fix1/mutants.log`).
- [x] 9. The mutants of the script (`mutants-script.log`, each a scratch
      copy under `mutants/`, the committed script's sha256 unchanged):
      M-S1 a listener already on 8953 → `port 8953 already has a
      listener` (rc 1); M-S2 Postgres without `--locale=C` → `postgres
      came up with 'en_US.utf8|en_US.utf8|UTF8'` (rc 1); M-S3 the
      write-only key with `projects:read` too → `write key read-back:
      scopes ["results:write","projects:read"]` (rc 1); M-S4 an empty
      token → `the token is empty or short (0 bytes)` (rc 1); M-S5 a
      tus threshold of `0` → `no "via":"tus" event` (rc 1); M-S6 a stray
      `panic serving` line before S9 → `carries 1 'panic serving'
      line(s)` (rc 1); M-S7 a literal 64-hex `rpc_secret` in a scratch
      copy of the tree → gitleaks `leaks found: 1` (rc 1); the real
      change's files under gitleaks: `no leaks found`.

## 3. The guard `scripts/ci/pg-skip-guard.sh` and its pin (DONE)

- [x] 10. The guard per design 5: `--packages <list>` (one argument, the
       leg's packages), `--log <file>` (repeatable),
       `[--test-list <file> --server-shard N --server-shards M --skip-slow
       0|1]`, `--leg`; the skip rule (`docker/<service> unavailable`),
       the gated tests by closure from the `_test.go` sources to a fixed
       point (roots `postgres.Run`, `minio.Run`,
       `testcontainers.GenericContainer`; a method call `x.g(` is a call;
       one-line functions keep their body), the sweep/heavy expectation
       from the leg's list, the server expectation from the battery's own
       partition, a missing list or log named and red under the flag,
       ryuk reported never counted, the summary line. On the tree today:
       `internal/server` 7 gated tests (round 2's seven), every package
       of the design's table as measured.
- [x] 11. THE PIN `cmd/devtool/pg_skip_guard_test.go` (eight cases, the
       devtool's own style; `pin-run5.json`: `ok
       github.com/burgdev/testorama/cmd/devtool 1.346s` at -race under
       the compile slot). The named mutants, each red as named and the
       guard restored byte for byte (`mutants-guard.log`, sha256
       `799b6943…` before and after each): M-GUARD-1 the docker-skip
       match widened to every skip → AnotherWordingReportedGreen red;
       M-GUARD-2 a round-robin off by one → ServerSlice red; M-GUARD-3
       the slow filter from the other event → ServerSlice red; M-GUARD-4
       the missing-file check dropped → MissingLogAndListRed red, the
       zero-container check dropped → ExpectedLegRed and ServerSlice red;
       M-GUARD-5 the closure without its fixed point → ClosureReach red.
       THE FIX ROUND (the code review's D1, D2): the fixtures moved under
       `cmd/devtool/testdata/pg-skip-guard/` and copied into the temp
       repo — never Go text in a `_test.go`, which the line-based reader
       took for code (`cmd/devtool` reported its own pin's tests gated);
       the self-case `TestPGSkipGuardSelfCheckOnTheRealCheckout`
       (`cmd/devtool: no gated test`); the package list read across every
       line (the sweep step hands one package a line; five of six legs
       evaluated their first package alone) with
       `TestPGSkipGuardSweepShapeNewlineSeparated`; `fix1/pin-run-v.log`:
       ten PASS, `ok … 1.281s`. Mutants (`fix1/mutants.log`): M-GUARD-6 a
       fixture re-inlined at column 0 in the pin → the self-case red
       (`gated tests (1): TestLeakGated`); M-GUARD-7 the one-line read
       back → the newline case red (`exit 0, want 1 (every line read)`).

## 4. The S3 conformance suite's move (absorbed, R11 — DONE)

- [x] 12. `internal/storage/s3_minio_test.go` removed,
       `s3_garage_test.go` with `TestS3ConformanceGarage`: the generic
       container over the pinned image, the configuration generated into
       `t.TempDir()` (a fresh 32-byte RPC secret), the CLI flow through
       `Exec` (every failure `t.Fatalf`), `openS3` and `runConformance`
       untouched, the one skip worded `docker/Garage unavailable`.
       Focused gate: `storage-garage-run3.json` — `ok
       github.com/burgdev/testorama/internal/storage 13.375s`. The
       mutant (`bucket allow` with an invalid flag):
       `--- FAIL: TestS3ConformanceGarage` at the `t.Fatalf`
       (`garage bucket allow … exit 1`), 0 SKIP lines; restored byte for
       byte.

## 5. The workflows (DONE)

- [x] 13. `.github/workflows/ci.yaml`: the job `e2e-pg-s3` (`defaults:
       run: shell: bash`, NO job-level `TMPDIR` — the `runner` context
       is step-level only, the fix round of PR #39; the script's default
       resolves the work directory — `timeout-minutes: 15`, the pins
       copied from the workflow's own steps, `persist-credentials: false`,
       the artifact pin
       `cf430e030ddbb5b0abf93d22962f4752f3646cd9`), `ci.needs` extended
       with `RES_E2E_PG_S3`, the fast path accepting `skipped` and a
       full run requiring `success`.
- [x] 14. `.github/workflows/ci.yaml` and `.github/workflows/release.yml`,
       the three Go legs of each: `GOFLAGS: '-v'` and `defaults: run:
       shell: bash`; the sweep and heavy test steps keeping their output
       in a file under `${{ runner.temp }}` through `tee` (R14); the
       guard step (`if: always()`, `PG_SKIP_GUARD=1`) after each — the
       server legs write the recipe's own `go test -list` to a file and
       read the battery's `server-shard-<N-1>.log` with the step's
       shard, shard count and `TESTORAMA_SKIP_SLOW`. Both files parse
       (`yaml.safe_load`: 10 jobs each); no job-level `shell:` key.
- [x] 15. THE NAMED MUTANT of R14 (`mutants-script.log`, `mutants/r14/`):
       a red recipe through the `tee` under the default shell (`bash -e
       {0}`) → the step exits 0, a red leg reads GREEN; under `shell:
       bash` (`bash -eo pipefail {0}`) → exit 1, the recipe's own.
- [x] 16. The comments: one block for the new job (why Garage, why
       script-owned containers, the cost, TMPDIR, the default shell),
       one per guard step (the vocabulary contract, the positive rule,
       the server partition).

## 6. The landing

- [x] 17. The handoff (this pass's report): the files-touched list, the
       two proof logs, the mutants' reds, the measured wall time (the
       cured proof ~100 s locally), `git diff -- web/src` empty.
- [x] 19. THE FIX ROUND OF PR #39 (the file GitHub refused): the job-level
       `env: TMPDIR: ${{ runner.temp }}` removed from `e2e-pg-s3` (run
       `50384710080` started zero jobs); the script's own default is the
       one path. actionlint v1.7.12 (`fix2/actionlint-*.log`): on
       `origin/main`'s seven files 0 findings (rc 0); on the branch before
       the fix 1 (ci.yaml:443), after it 0. ONE step added to `ci-checks`
       — `go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.12`
       then `"$(go env GOPATH)/bin/actionlint"` — and its mutant
       M-ACTIONLINT-1 (the job-level line restored in a scratch copy of
       the tree): rc 1, `context "runner" is not allowed here`
       (`fix2/mutant-M-ACTIONLINT-1.log`); the control on the fixed tree
       rc 0 (`fix2/control-actionlint-fixed-tree.log`). THE SECOND FIX
       ROUND (the runner's red at that step): ubuntu-latest carries
       shellcheck and actionlint runs it when present — five shell
       findings in the run scripts, every one pre-existing on `main`
       (`fix3/actionlint-main-with-shellcheck.log`: build.yml:57 SC2086,
       ci.yaml:72 SC2129, dogfood.yml:52 SC2034, release.yml:316/359
       SC2086 — the "Install goreleaser" steps, at the tip 378/421), none
       in this change's hunks. The step now passes `-shellcheck=''
       -pyflakes=''`. Proven with shellcheck first on the PATH
       (`fix3/`): the step's exact command at the tip rc 0
       (`step-at-tip-with-shellcheck.log`); the mutant with the job-level
       line restored rc 1, the `runner` finding alone
       (`mutant-M-ACTIONLINT-2-with-shellcheck.log`); the control rc 0
       (`control-with-shellcheck.log`).
- [x] 18. The code review (fresh context) at its tier; the fix round in  
  MASTER, Dec 19: done: three rounds in fresh contexts on GLM (the third on GitHub's refusal of a job-level runner context); the fix rounds with the author; merged as PR #39 (8c448f06).
       this same clone (A7).
