# Tasks: add-helm-chart

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `7edf5920`); the shared worktree READ-ONLY
(`git --no-optional-locks`); logs under `~/.tmp-ci/helm-logs/`;
`TMPDIR=~/.tmp-ci`; `/usr/lib/go-1.27/bin` first on `PATH`; every Go
test through `./devtool test '<Focus>' '<pkg>'` under
`scripts/compile-slot.sh`; `dev lint` ONCE, at the very end; no
`pnpm install` through a symlinked `web/node_modules` (the docs site's
own install, `just _docs-install`, is the private one the docs gates
need); private ports, never 8670 or 49231; no test tag is ever pushed.
A4: the specs state what a pin holds and which mutants red; the
mechanics are the implementer's. The user's item 13 is in the proposal,
verbatim. The design is `design.md` (eight sections). THE MASTER's
RULINGS (design §8): the brief's "client" is the CI job image — the
chart does NOT deploy it (nor the UI image: the chart deploys the server
image alone); `appVersion` is bumped by hand at each cut, beside the
handbook's pinned tag, and the tag guard checks it (the recipe is not
touched); Helm's pin may be re-pinned within the v3 line.

All paths below are under `~/.tmp-ci/helm-logs/impl/` unless a longer
path is given.

## 1. The chart (`deploy/helm/testorama/`, `deploy/helm/values.production.yaml`)

- [x] 1.1 `Chart.yaml` and `values.yaml` (design §2): the keys and
  defaults exactly as the design lists them; every comment cites the
  handbook page that owns the knob (Configuration, Authentication,
  Upgrade, Kubernetes); `appVersion: "v0.1.0-alpha.3"`, `version:
  0.1.0`, no `dependencies`. Evidence: `helm-show-chart.txt`,
  `helm-show-values.txt` (both rc 0, v3.19.0); the lint green in
  `helm-chart-green-fixround.log`.
- [x] 1.2 `_helpers.tpl`, `deployment.yaml`, `service.yaml`: the page's
  pod spec; `serve` then `--no-migrate` while `migrations.enabled`; the
  env in the proposal's order from the values, `extraEnv` last; the
  strategy with its `fail`; the Service with the port named `http` and
  no `sessionAffinity`. Evidence: `render-pins-default.yaml`,
  `render-pins-two.yaml` (`--no-migrate` present, `replicas: 2`, no
  affinity key — the P3 holds lines in `helm-chart-green-fixround.log`).
- [x] 1.3 `migrate-job.yaml`: the Upgrade page's Job under the three
  hook annotations, `backoffLimit: 0`, `restartPolicy: Never`, the
  Deployment's image, `args: ["migrate"]`, `TESTORAMA_DB` alone.
  Evidence: the P2 holds lines in `helm-chart-green-fixround.log`; the
  Job block of `render-pins-default.yaml`. Fix round (D1): the pod
  template carries `app.kubernetes.io/component: migrate`, no label the
  Service selects — see task 2.1's pair read.
- [x] 1.4 `ingress.yaml`, `pdb.yaml`: the stub routes to the server's
  Service; the PDB (`policy/v1`) takes one of its two keys or fails. No
  UI Deployment and no `ui.*` value (the master's ruling). Evidence:
  `render-fail-cases.log` (enabled Ingress without a host rc 1 naming
  the fail; PDB neither key rc 1; PDB both keys rc 1); the production
  render carries both objects (`render-pins-production.yaml`).
- [x] 1.5 `deploy/helm/values.production.yaml`: the reported shape under
  the handbook's example hostnames (design §2), no image tag. Evidence:
  `render-pins-production.yaml`; the P8 holds lines in
  `helm-chart-green-fixround.log`.
- [x] 1.6 The chart's mutants M1 to M8, M10, M11, M16, M17 applied one
  at a time and reverted; each red line recorded under the logs dir.
  Evidence: `mutants-chart.log`. HONEST NOTE (the review's O3): the
  round-1 M6 run shows rc 0 — the affinity mutation was left in the tree
  during the following runs, so the M6 line is not a red and the M11
  line reds on the leftover, not its subject; the fix round re-ran M6
  clean (`mutant-M6-clean.log` rc 1, four `::error::` no-affinity lines;
  the static read too, `mutant-M6-static.log`) and M11's subject red
  stands in `mutants-chart.log`'s static section (the script reds are
  superseded by the clean M6 log).
  CORRECTION (the fix round): M11's subject red lives in
  `mutants-wf.log` (the static read: `helm_chart_test.go:180`
  deployment.yaml lacks TESTORAMA_ADDR at the reachable address), not
  in `mutants-chart.log`.

## 2. The gate

- [x] 2.1 `scripts/ci/helm-chart.sh` (design §3): the four lints and
  renders, the reads of P2, P3, P8 and "no `kind: Secret`", `die` naming
  the render and the fact, `bash -n` clean. Evidence:
  `helm-chart-green-final.log` (round 1, rc 0) and
  `helm-chart-green-fixround.log` (fix round, rc 0, 58 holds — 55 plus
  the three P10 pair reads); the mutants' reds from 1.6;
  `mutant-M23-helm-off-path.log` (the run with `helm` off `PATH` fails
  naming it); `shellcheck-helm-chart.log` rc 0. Fix round: the pair read
  (no_selector_pair) holds on default/production/two in
  `helm-chart-green-fixround.log`; its mutant M24 reds
  (`mutant-M24-pair.log` rc 1, three `::error::` pair lines).
- [x] 2.2 `.github/workflows/ci.yaml`: the `helm` job (its five laws:
  no `if`, no `needs`, no job-level `env:`, `defaults.run.shell: bash`,
  `timeout-minutes: 10`), the pinned install step (v3.19.0, the digest),
  the script step; the aggregator's `needs`, `RES_HELM` and its first
  loop. Evidence: `actionlint-green-final.log` (actionlint v1.7.12,
  `-shellcheck='' -pyflakes=''`, rc 0 over every workflow); M12, M13 red
  (M13 by actionlint first) in `mutants-wf.log`; the digest re-verified
  live in `helm-digest.txt`.
- [x] 2.3 `.github/workflows/release.yml`: `tag-guard`'s appVersion
  step after its checkout (design §3). Evidence:
  `actionlint-green-final.log` rc 0; M14 red in `m14-red.log`
  (`tag-guard's steps lack the appVersion step`).
- [x] 2.4 `cmd/devtool/helm_chart_test.go`: P4 (the letter), P5 (the
  job), P6 (the guard). Evidence: `./devtool test 'TestHelmChart'
  './cmd/devtool'` green (`devtool-test-green-final.log` round 1;
  `devtool-test-green-fixround.log` fix round); M9 to M14, M17, M20
  red, each alone, then reverted (`mutants-wf.log`, `m14-red.log`);
  fix round: M24's static red (`mutant-M24-static.log`, the pod
  template carries the selector labels), M6's static red
  (`mutant-M6-static.log`).

## 3. The docs

- [x] 3.1 `docs-site/docs/self-hosting/kubernetes.md`: the first
  sentence and `## With Helm` (design §4), the Secrets table, the page's
  one tag value, no hostname of the reported deployment. Evidence: the
  section in the landing commit `f8b5571d` (reviewed at `5e1291d8`, no
  change in the fix round); `docs-build-after.log`; the P9 greps hold in
  `mutants-docs.log`'s M18 section (their round-1 red proves the reads).
- [x] 3.2 `DEVELOPMENT.md`: the release job table's `tag-guard` row names
  the check and the duty it enforces (design §4); "What it does" is
  untouched — the recipe is not touched. Evidence: the one-row diff in
  the landing commit `f8b5571d` (justfile diff empty — the review
  record §1 re-measured it at `5e1291d8`).
- [x] 3.3 The docs gates on the lane's build (`just docs build`, the
  site's private install): the strict build green; `just docs
  mobile-check --pages /self-hosting/kubernetes/` and `just docs
  hit-check --pages /self-hosting/kubernetes/` green (`--json` under the
  logs dir); the evidence pair (ONE recipe, `just docs mobile-check
  --pages /self-hosting/kubernetes/ --widths 390,1440 --shots <dir>
  --themes light,dark --json <file>`; the before built at the change's
  base on `main` (`7edf5920`), the after at the tip; light and dark)
  under the logs dir for the UI review, each side's log naming its
  commit and its manifest every shot's sha256. Evidence: the logs —
  `docs-build-after.log`, `mobile-check-after.{log,json}`,
  `hit-check-after.{log,json}`, `pair/{before,after}/`; M18 (the
  section removed) and M19 (a Copy button under the floor) red,
  reverted (`mutants-docs.log`, `docs-build-m19.log`,
  `hit-check-m19.{log,json}`). The fix round re-rendered the chart
  (D1) but the page is unchanged — no docs re-run owed (the master's
  ruling: re-run if the page changes; it does not).
- [x] 3.4 `bash scripts/check-vocabulary.sh` and the same grep over the
  change's untracked files; `./devtool typos`; `dev lint` once, at the
  end. Evidence: `vocabulary.log` (rc 0), `typos.log` (rc 0),
  `dev-lint.log` (run once at the end of round 1; its one finding,
  staticcheck QF1001, cured; the master's commit formatted the test
  file — gofmt clean at the tip per the review record §7). The fix
  round runs `dev lint` once more, at its end.

## 4. The handoff

- [x] 4.1 The handoff report (the lane-worker skill): per task, what
  landed with evidence; the files-touched list COMPLETE (the master's
  pathspec); the mutants' red lines; the zone conflicts flagged (the
  `ci.yaml`, `release.yml` are shared files: their hunks named); what
  the spec was silent on and the lane's decision; the
  measured Helm digest and version. Evidence: the report delivered
  in-conversation at round 1's end (recorded in the master's ledger,
  beat 46; the review record §6 rules on its decisions and §1 notes it
  is not on disk — the fix round's report cites the on-disk logs
  instead); the digest and version in `helm-digest.txt`.
