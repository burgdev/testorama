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
verbatim. The design is `design.md` (eight sections). THE RULINGS the
master names in the brief before the lane opens (design §8): the
brief's "client" (the UI image), the `appVersion` rewrite's home (the
recipe), Helm's pin.

## 1. The chart (`deploy/helm/testorama/`, `deploy/helm/values.production.yaml`)

- [ ] 1.1 `Chart.yaml` and `values.yaml` (design §2): the keys and
  defaults exactly as the design lists them; every comment cites the
  handbook page that owns the knob (Configuration, Authentication,
  Upgrade, Kubernetes); `appVersion: "v0.1.0-alpha.3"`, `version:
  0.1.0`, no `dependencies`. Evidence: `helm show chart`, `helm show
  values` under the logs dir.
- [ ] 1.2 `_helpers.tpl`, `deployment.yaml`, `service.yaml`: the page's
  pod spec; `serve` then `--no-migrate` while `migrations.enabled`; the
  env in the proposal's order from the values, `extraEnv` last; the
  strategy with its `fail`; the Service with the port named `http` and
  no `sessionAffinity`. Evidence: `helm template` default and at
  `--set replicaCount=2` (`--no-migrate` present, `replicas: 2`, no
  affinity key).
- [ ] 1.3 `migrate-job.yaml`: the Upgrade page's Job under the three
  hook annotations, `backoffLimit: 0`, `restartPolicy: Never`, the
  Deployment's image, `args: ["migrate"]`, `TESTORAMA_DB` alone.
- [ ] 1.4 `ingress.yaml`, `pdb.yaml`, `ui-deployment.yaml`,
  `ui-service.yaml`: the stub routes to the UI's Service when the UI is
  on; the PDB (`policy/v1`) takes one of its two keys or fails; the UI
  Deployment as the page's second one (uid 101, 8080, the two
  `emptyDir`s, `proxy` mode, the server's Service as upstream, the
  server's resolved tag unless `ui.image.tag`).
- [ ] 1.5 `deploy/helm/values.production.yaml`: the reported shape under
  the handbook's example hostnames (design §2), no image tag. Evidence:
  `helm template -f` renders; the reads of P8 hold.
- [ ] 1.6 The chart's mutants M1 to M8, M10, M11, M16, M17 applied one
  at a time and reverted; each red line recorded under the logs dir.

## 2. The gate

- [ ] 2.1 `scripts/ci/helm-chart.sh` (design §3): the four lints and
  renders, the reads of P2, P3, P8 and "no `kind: Secret`", `die` naming
  the render and the fact, `bash -n` clean. Evidence: the lane's run rc 0
  with this box's Helm (`/usr/local/bin/helm`, v3.19.0); the mutants'
  reds from 1.6 as the script reports them; a run with `PATH` stripped
  of `helm` fails naming it.
- [ ] 2.2 `.github/workflows/ci.yaml`: the `helm` job (its five laws:
  no `if`, no `needs`, no job-level `env:`, `defaults.run.shell: bash`,
  `timeout-minutes: 10`), the pinned install step (v3.19.0, the digest),
  the script step; the aggregator's `needs`, `RES_HELM` and its first
  loop. Evidence: actionlint v1.7.12 (`-shellcheck='' -pyflakes=''`)
  rc 0 over every workflow; M12, M13 red (M13 by actionlint first).
- [ ] 2.3 `.github/workflows/release.yml`: `tag-guard`'s appVersion
  step after its checkout (design §3). Evidence: actionlint rc 0; M14
  red by 2.4.
- [ ] 2.4 `cmd/devtool/helm_chart_test.go`: P4 (the letter), P5 (the
  job), P6 (the guard), P7 (the recipe's text). Evidence: `./devtool
  test 'TestHelmChart' cmd/devtool` green; M9 to M11, M12 to M15, M17,
  M20 red, each alone, then reverted.
- [ ] 2.5 `justfile`'s `_release-cut`: the guarded rewrite and the `git
  add` before `Release <tag>` is committed; the doc comment's list names
  the step. Evidence: the static read (P7); the review reads the lines;
  no release is cut by the lane.

## 3. The docs

- [ ] 3.1 `docs-site/docs/self-hosting/kubernetes.md`: the first
  sentence and `## With Helm` (design §4), the Secrets table, the page's
  one tag value, no hostname of the reported deployment.
- [ ] 3.2 `DEVELOPMENT.md`: "What it does" gains the rewrite step; the
  release job table's `tag-guard` row names the check.
- [ ] 3.3 The docs gates on the lane's build (`just docs build`, the
  site's private install): the strict build green; `just docs
  mobile-check --pages /self-hosting/kubernetes/` and `just docs
  hit-check --pages /self-hosting/kubernetes/` green (`--json` under the
  logs dir); the evidence pair (before from `main`'s build, after from
  the lane's; 390 and 1440; light and dark) under the logs dir for the
  UI review. Evidence: the logs; M18 (the section removed) and M19 (a
  Copy button under the floor) red, reverted.
- [ ] 3.4 `bash scripts/check-vocabulary.sh` and the same grep over the
  change's untracked files; `./devtool typos`; `dev lint` once, at the
  end.

## 4. The handoff

- [ ] 4.1 The handoff report (the lane-worker skill): per task, what
  landed with evidence; the files-touched list COMPLETE (the master's
  pathspec); the mutants' red lines; the zone conflicts flagged (the
  `justfile`, `ci.yaml`, `release.yml` are shared files: their hunks
  named); what the spec was silent on and the lane's decision; the
  measured Helm digest and version.
