# ci-release Specification (delta)

## ADDED Requirements

### Requirement: The Helm chart is one library-free chart whose defaults are the Kubernetes page
The repository SHALL ship one Helm chart at `deploy/helm/testorama/`
(`Chart.yaml`: `apiVersion: v2`, `name: testorama`, `type: application`,
no `dependencies` — no library, no subchart) and no second deploy
artefact of its class. The chart SHALL NOT be published: no chart
archive on the release (the release check counts the eleven assets it
counts today), no `index.yaml`, no OCI artifact — the install path is a
checkout of the repository at a release tag. A production-shaped values
file SHALL ship beside the chart (`deploy/helm/values.production.yaml`,
outside the packaged directory): the REPORTED DEPLOYMENT'S SHAPE, never
its deployment — Postgres by Secret, a Garage endpoint with
`pathstyle=1`, single sign-on on, `TESTORAMA_AUTH=keys`,
`TESTORAMA_AUTO_CREATE_PROJECTS=false`, two replicas on a ReadWriteMany
claim, a PodDisruptionBudget, an Ingress with nginx's `proxy-buffering`
and `proxy-read-timeout` annotations, a trusted-proxies range — under
the handbook's example hostnames alone, with no image tag pinned (the
chart's `appVersion` is the file's tag).

The chart's defaults SHALL be the Kubernetes page's manifests: the
server Deployment (uid 65532, a read-only root filesystem, the `/tmp`
`emptyDir`, `/data` for `TESTORAMA_TUS_STAGING_DIR`,
`TESTORAMA_ADDR=0.0.0.0:8080`, the `/healthz` and `/readyz` probes on
8080, the `Recreate` strategy, `TESTORAMA_AUTH=keys`, a Postgres URL by
Secret, the page's S3 URL with `pathstyle=1`), the Service (the
image's 8080 as the port named `http`) and the migrate Job. The chart
SHALL render an Ingress stub (`networking.k8s.io/v1`) to the server's
Service, a PodDisruptionBudget (`policy/v1`, off by default) and
`resources`, and SHALL deploy the server image alone — neither the
client image (a CI job image with no Deployment) nor the UI image (that
optional Deployment and its Ingress wiring are returned by name); it
SHALL render
NO Secret, ConfigMap or ServiceAccount, and SHALL manage no Postgres,
no S3 store and no identity provider. Every secret SHALL be a
`secretKeyRef` to a Secret the operator created, named by a value whose
default is the page's name (`testorama-db`/`url`,
`testorama`/`key-pepper`, `testorama-s3`/`access-key-id` and
`secret-access-key`, `testorama-oidc`/`client-id`); the admin token's
and the metrics token's Secrets SHALL have no default and render
nothing while unset.

The migrate Job SHALL be ordered before the Deployment: a `batch/v1`
Job annotated `helm.sh/hook: pre-install,pre-upgrade` (weight `0`,
delete policy `before-hook-creation`) at the Deployment's own image and
tag, `args: ["migrate"]`, `TESTORAMA_DB` from the database Secret and
no other variable, `backoffLimit: 0`, `restartPolicy: Never`. While
migrations are enabled (the default) the Deployment's arguments SHALL
be `serve` then `--no-migrate`; with them disabled the chart SHALL
render no Job and a `serve` that migrates at boot. Every `TESTORAMA_*`
name the templates set SHALL be one the server binary reads — named in
the generated configuration schema (`schemas/config.v1.json`, a
sufficient list, never a complete one) or cited by its reading site
(`TESTORAMA_TUS_STAGING_DIR`, `internal/server/tus.go`) — and the chart
SHALL set no client secret. At
any replica count the Service SHALL carry no `sessionAffinity` and no
affinity annotation (single sign-on's state and the hosted MCP
endpoint's sessions are database rows); `strategy` SHALL be `Recreate`
by default and `RollingUpdate` by value, anything else refused at the
render.

The chart's `version` SHALL be the chart's own: it moves when the
chart's templates or values change, in that change's own commit — a
patch for a fix or a default that keeps every value's name and meaning,
a minor for a new template or value, a major for a removed or renamed
value or a changed default behaviour — and an app release that changes
nothing under `deploy/helm/` leaves it. `appVersion` SHALL be the
release tag with its `v`, and the default image tag (`image.tag` empty
means it). The tag SHALL be set per release by hand — `appVersion` is a
server-image reference and moves with the handbook's pinned tag, in the
commit ahead of the cut — and the release recipe (`_release-cut`) SHALL
write nothing under `deploy/helm/`. The release workflow's `tag-guard`
job SHALL verify it, by a step after its checkout that refuses a tag
whose chart `appVersion` differs from the tag, before any other job
spends a minute. The workflow never writes to the
repository.

#### Scenario: The chart's defaults are the page
- **WHEN** the chart renders with its default values
- **THEN** the Deployment is the page's (uid 65532, the read-only root, the two mounts, the address, the probes), the Service selects it on the port named `http`, the migrate Job carries the three hook annotations and the database Secret alone, and the Deployment's arguments read `serve` then `--no-migrate`; the Job on another tag, `--no-migrate` dropped, or the hook narrowed to one phase fails the pin

#### Scenario: Two replicas, no session affinity
- **WHEN** the chart renders at `replicaCount=2`, then with the strategy `RollingUpdate`, then with a strategy outside the two
- **THEN** the first reads `replicas: 2` and no render carries a `sessionAffinity` key or an affinity annotation, the second reads `type: RollingUpdate`, the third fails the render; a `sessionAffinity: ClientIP` on the Service, or a misspelled `replicaCount` in the template (lint alone stays green), fails the pin

#### Scenario: No secret is templated, every name is the binary's
- **WHEN** the templates and the two values files are read
- **THEN** no template renders a Secret, a ConfigMap or a ServiceAccount, every `TESTORAMA_*` name the templates and the files set is in the schema's names or cited by its reading site, and no client secret is set; a Secret template, a `TESTORAMA_OIDC_CLIENT_SECRET` entry, a misspelled variable, or an `appVersion` without its `v` fails the pin

#### Scenario: The production-shaped file is a shape, never a deployment
- **WHEN** `deploy/helm/values.production.yaml` renders
- **THEN** the render carries `pathstyle=1`, the single sign-on pair, `TESTORAMA_AUTH` `keys`, auto-create at `false`, `replicas: 2`, a claim on `/data`, a PodDisruptionBudget, the two nginx annotations and a trusted-proxies range, and the file pins no image tag and names no hostname of the reported deployment; `pathstyle=1` dropped, or a tag pinned in the file, fails the pin

#### Scenario: A release names itself in the chart
- **WHEN** a tag of either shape is pushed
- **THEN** `tag-guard` refuses the push before any other job when `Chart.yaml`'s `appVersion` is not the tag, naming the file, and a cut whose commit carries the hand-bumped line passes it; the guard's step removed, or placed before its checkout, fails the pin

### Requirement: The chart is valid at every tip
The `ci` workflow SHALL run a job `helm` on every pull request and
every push to `main`, with no `needs` and no `if` (it runs through the
fast path too), before the required `ci` gate closes: `runs-on:
ubuntu-latest`, an explicit `timeout-minutes`, the job-default shell
`bash` declared under `defaults.run`, NO job-level environment naming
the `runner` context (it exists at step level only), checkout with
`persist-credentials: false`, and no permission beyond the workflow's
`contents: read`. The job SHALL install Helm at a pinned version from
the release tarball, verified by `sha256sum -c` against the digest
recorded in the workflow (today v3.19.0), the way `just` and `sqlc` are
installed — no third-party action — and every `uses:` SHALL be a commit
SHA with its version comment. The job SHALL run ONE script,
`scripts/ci/helm-chart.sh`, and nothing else of the product. The script
SHALL require `helm` on `PATH` and fail naming it when absent (never a
skip), write its renders under
`${TMPDIR:-${RUNNER_TEMP:-/tmp}}/helm-chart/`, run `helm lint --strict`
over the default values and over the production-shaped file and
`helm template` over both, over `--set replicaCount=2` and over
`--set migrations.enabled=false`, and assert the rendered facts — the
migrate Job's order and image, the replicas without affinity, the
production shape, no `kind: Secret` in any render — each failure one
line naming the render and the fact. The exit code alone SHALL NOT be
the verdict: a misspelled value reference renders an empty field and
stays green on lint and template, so the rendered facts are read. The
`ci` aggregator's `needs` SHALL carry `helm`, and its always-required
loop SHALL name it. The letter a render cannot show — the chart's
kinds, the environment's names, the job's shape and the guard's step —
SHALL be a static read under `cmd/devtool`.

#### Scenario: A broken chart never merges
- **WHEN** a pull request carries a template that does not parse, a values file that does not parse, a Job without its hook, a Service with session affinity, or a production-shaped file without `pathstyle=1`
- **THEN** the `helm` job is red naming the file and the line, or the render and the fact, and the `ci` gate is red

#### Scenario: The job is shaped by the workflow laws
- **WHEN** `ci.yaml` is read by actionlint in `ci-checks` and by the static read
- **THEN** the job carries its laws and the aggregator names it; a job-level `env:` naming `runner.temp` is red by actionlint before any leg runs and by the static read, and the job dropped from the aggregator's `needs` or its required loop is red by the static read

#### Scenario: The script fails naming a missing Helm
- **WHEN** the script runs where `helm` is not on `PATH`
- **THEN** it exits non-zero naming the binary, and never skips
