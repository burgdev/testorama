# Proposal: add-helm-chart

## Why

THE USER'S REPORT on `v0.1.0-alpha.2` (forwarded by the owner on Dec 18
with "Make sure to implement all this. Run multiple lanes if possible
.."), the P2 list, item 13, verbatim (`_work/briefs/user-report-alpha3-1218.md`:

> 13. **Optional:** a Helm chart or Kustomize base in the repo.

The report's words carry two rulings in themselves: "in the repo" (a
chart a reader takes from a checkout, not a published chart repository)
and "or" (one deploy artefact satisfies the item). This change rules
HELM (the brief's ruling), and returns Kustomize to the queue (design
§7). The owner's earlier note "the Helm chart's home" is answered by the
brief: `deploy/helm/testorama/`. The brief of Dec 20 asked for the
reading, the chart's shape and its CI gate, the docs and the acceptance;
the facts were read on `main` at `7edf5920` (design §1); the assembler
and its logs are under `/home/tobias/.tmp-ci/helm-logs/`.

## The ruling

A LIBRARY-FREE SINGLE CHART at `deploy/helm/testorama/`: no subchart, no
library dependency, no `Chart.lock`; installed from a checkout of the
repository at a release tag (there is no chart repository and no OCI
chart — the release publishes exactly eleven assets and this change adds
none). The chart renders the Kubernetes page's manifests — the server
Deployment, the migrate Job, the Service — plus what a chart adds: an
Ingress stub, a PodDisruptionBudget and `resources`. It deploys the
SERVER image alone and renders NO Secret, ConfigMap or
ServiceAccount and manages no Postgres, no S3 store and no identity
provider: secrets arrive by NAME (`secretKeyRef` to a Secret the operator
created — the page's names are the defaults), and the three dependencies
are the operator's (the page's sections stay their documentation).

## What changes

### 1. The chart (`deploy/helm/testorama/`)

- **THE DEFAULTS ARE THE PAGE.** `values.yaml` at its defaults renders
  the page's Deployment, its Service and the Upgrade page's migrate Job:
  uid 65532, a read-only root filesystem, the `/tmp` `emptyDir` (every
  S3 put is spooled through it) and `/data` for
  `TESTORAMA_TUS_STAGING_DIR`; `TESTORAMA_ADDR=0.0.0.0:8080`; the
  `/healthz` and `/readyz` probes; `Recreate`; `TESTORAMA_AUTH=keys`;
  a Postgres URL by Secret; the page's S3 URL with `pathstyle=1`.
- **THE MIGRATE JOB BEFORE THE DEPLOYMENT.** A `batch/v1` Job at the
  Deployment's own image tag, `args: ["migrate"]`, carrying
  `TESTORAMA_DB` alone (the Upgrade page's Job: `MigrateCmd` loads the
  configuration and opens the database, nothing else — design §1),
  annotated `helm.sh/hook: pre-install,pre-upgrade` with
  `hook-weight: "0"` and `hook-delete-policy: before-hook-creation`
  (the last Job stays readable until the next one replaces it),
  `backoffLimit: 0` (a failed migration fails the release at once — the
  failure is not transient, and a pod Kubernetes retried would only
  repeat it; goose keeps applied the migrations it applied, and the
  upgrade re-run after the fix continues from there), `restartPolicy:
  Never`. While `migrations.enabled` (the default) the Deployment's
  arguments are `serve --no-migrate` (the Upgrade page's law at two or
  more replicas, applied at every count: one migrator, the Job); with it
  off, no Job and a `serve` that migrates at boot — the single-box
  contract.
- **THE SERVER ENVIRONMENT, BY THE BINARY'S OWN NAMES.** The chart sets
  `TESTORAMA_ADDR` (fixed), `TESTORAMA_AUTH` (`auth.mode`), `TESTORAMA_DB`
  (`database.existingSecret` + `secretKey`), `TESTORAMA_STORAGE`
  (`storage.url`), `TESTORAMA_TUS_STAGING_DIR` (`tusStagingDir`),
  `TESTORAMA_BASE_URL` and `TESTORAMA_TRUSTED_PROXIES` when set,
  `TESTORAMA_KEY_PEPPER` by Secret (always), `TESTORAMA_ADMIN_TOKEN` and
  `TESTORAMA_METRICS_TOKEN` by Secret when their Secret is named, the
  S3 pair `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` by Secret while
  `storage.s3.existingSecret` is set, and `TESTORAMA_OIDC_ISSUER_URL` +
  `TESTORAMA_OIDC_CLIENT_ID` (the client id by Secret) when
  `oidc.enabled` — both or neither, as the Authentication page says.
  Every other knob rides `extraEnv` (a plain list; a secret only as
  `valueFrom`). The chart never restates what a variable means: the
  values' comments cite the Configuration and Authentication pages, and
  a pin holds every `TESTORAMA_*` name the chart sets to the binary's
  own (P4).
- **REPLICAS WITHOUT SESSION AFFINITY.** `replicaCount` (default 1) and
  `strategy` (`Recreate` the default — the page's: no old binary on the
  new schema; `RollingUpdate` the operator's choice when the skew window
  is accepted; anything else fails the render). The Service carries no
  `sessionAffinity` at any count and no affinity annotation: single
  sign-on's state and the hosted MCP endpoint's sessions are database
  rows (the page's Replicas section) — the state stores' law.
- **THE REST.** `service` (port 80 → the image's 8080, named `http`: the
  ServiceMonitor's port); an Ingress stub (`networking.k8s.io/v1`,
  `ingressClassName`, one host, the annotations verbatim, a TLS list)
  routing to the server's Service; a PodDisruptionBudget
  (`policy/v1`, off by default: at one replica it would block every
  drain — the production-shaped file turns it on at two); `resources`
  (default `{}`: the operator sizes the pod, the page says what for);
  `podAnnotations`, `nodeSelector`, `tolerations`, `extraEnv`;
  `persistence.existingClaim` (empty: the page's `emptyDir` on `/data`;
  set: a claim the operator made ReadWriteMany, which every replica
  mounts — the page's tus law).
- **WHAT THE BRIEF CALLED "THE CLIENT" (the master's ruling).** The
  chart deploys the SERVER image; the client image
  (`ghcr.io/burgdev/testorama-client`) is a CI job image with no
  Deployment (no listener, `--version` its default command —
  `add-prerelease-client-assets`): the chart does NOT deploy it. Nor
  does it deploy the UI image: the chart's optional UI Deployment
  (`testorama-ui`, the Kubernetes page's own second Deployment) and its
  Ingress wiring are returned to the queue by name — RULED out of this
  change.
- **NO SECRET TEMPLATING.** No template renders a Secret; every secret
  is a `secretKeyRef` to a Secret the operator created, named by a
  value whose default is the page's (`testorama-db`/`url`, `testorama`/
  `key-pepper`, `testorama-s3`/`access-key-id` + `secret-access-key`,
  `testorama-oidc`/`client-id`; the admin token's and the metrics
  token's Secrets have no default: unset, nothing renders for them).
- **THE PRODUCTION-SHAPED VALUES FILE**, `deploy/helm/values.production.yaml`
  (beside the chart, never inside it: `helm package` ships the chart
  alone): the REPORTED DEPLOYMENT'S SHAPE, never its deployment — Postgres
  by Secret, a Garage endpoint with `pathstyle=1`, single sign-on on,
  `TESTORAMA_AUTH=keys`, `TESTORAMA_AUTO_CREATE_PROJECTS=false` through
  `extraEnv`, two replicas on a ReadWriteMany claim, the PDB, the Ingress
  with nginx's two SSE annotations, the trusted proxies — under the
  handbook's example hostnames, as the Kubernetes page's law requires;
  and NO `image.tag` (the file must not go stale: the tag is the
  chart's `appVersion`).

### 2. The chart's versioning

- **THE CHART VERSION IS THE CHART'S OWN.** `Chart.yaml`'s `version`
  starts at `0.1.0` and moves when the chart's templates or values
  change, in that change's own commit: a patch for a fix or a default
  that keeps every value's name and meaning, a minor for a new template
  or value, a major for a removed or renamed value or a changed default
  behaviour. An app release that changes nothing under `deploy/helm/`
  leaves it alone.
- **`appVersion` IS THE RELEASE TAG, WITH ITS `v`, AND IT IS THE DEFAULT
  IMAGE TAG.** `image.tag` is a value; empty (the default) means
  `.Chart.AppVersion`, so a default install pulls a tag that exists at
  every release. The tag is set per release BY HAND (the master's
  ruling): `appVersion` is a server-image reference and moves with the
  handbook's pinned tag (thirteen files), in the one commit ahead of the
  cut (`0d73e4b6` is the last); the release recipe is not touched by
  this change — its rewrite hunk is returned to the queue by name. And
  the release workflow's `tag-guard` job verifies it — a step after its
  checkout refuses a tag whose chart `appVersion` differs from
  `GITHUB_REF_NAME`, before any job spends a minute (the tag-shape
  guard's place and manner). The workflow never writes to the repository.
- **NO PUBLISHED CHART.** No `index.yaml`, no OCI artifact, no chart
  archive on the release: the release check counts exactly eleven assets
  (`verify-release.sh after-publish`) and this change touches nothing of
  it. The install path is a checkout at the tag (§4).

### 3. The gate

- **ONE JOB IN THE `ci` WORKFLOW**: `helm` (name `helm chart (lint,
  template, render pins)`), on every pull request and every push to
  `main`, with no `needs: plan` and no `if` (it costs seconds and runs
  through the fast path too), `runs-on: ubuntu-latest`,
  `timeout-minutes: 10`, `defaults.run.shell: bash`,
  `permissions` at the workflow's top level alone (`contents: read`),
  checkout with `persist-credentials: false`; no job-level environment
  names the `runner` context (it exists at step level only: the law the
  `e2e-pg-s3` requirement records). The `ci` aggregator's `needs` gains
  `helm`, and its always-required loop (today `plan` and `ci-checks`)
  names it: a red chart never merges. The release workflow runs nothing
  of the gate twice: a release tag's commit is a `main` commit the `ci`
  workflow already ran on.
- **HELM PINNED THE HOUSE WAY.** The job installs Helm v3.19.0 from the
  release tarball, `sha256sum -c` against the digest recorded in the
  workflow (`a7f81ce08007091b86d8bd696eb4d86b8d0f2e1b9f6c714be62f82f96a594496`,
  read from `get.helm.sh` at this spec's writing), into `/usr/local/bin`
  — the `just` and `sqlc` steps' pattern; no third-party action. Every
  `uses:` is a commit SHA with its version comment, as the file's are;
  actionlint in `ci-checks` reads the job as it reads every file.
- **ONE SCRIPT OWNS THE VERDICT**: `scripts/ci/helm-chart.sh` (the
  `e2e-pg-s3.sh` precedent: the workflow runs the script and nothing
  else of the product). It requires `helm` on `PATH` and fails naming
  it when absent (never a silent skip); it writes its renders under
  `${TMPDIR:-${RUNNER_TEMP:-/tmp}}/helm-chart/`; it runs `helm lint
  --strict` over the default values and over the production-shaped
  file, `helm template` over both and over `--set replicaCount=2` and
  `--set migrations.enabled=false`, and asserts the rendered facts
  (P2, P3, P8) — each failure one `::error::` line naming the render and
  the fact; exit 0 or 1. The letter a render cannot show (the chart's
  kinds, the environment's names, the workflow's shape, the guard's
  step) is a static Go read under `cmd/devtool` (`helm_chart_test.go`,
  the `release_workflow_test.go` precedent: the YAML files parsed, the
  templates read as text).

### 4. The docs

- **THE KUBERNETES PAGE GAINS `## With Helm`** (the anchor
  `#with-helm`, placed after "The Deployment" and before "Probes"; the
  page's first sentence says "from plain manifests or the Helm chart"):
  what the chart is and is not (one chart at `deploy/helm/testorama/`,
  from a checkout at the release tag; the three dependencies the
  operator's); the install (`git clone --depth 1 --branch <tag>` then
  `helm upgrade --install … -f values.yaml --create-namespace`); the
  upgrade (the hook runs the migrate Job at the new image BEFORE the
  rollout, the pods boot with `--no-migrate`, the old pods serve the new
  schema for the seconds between the hook and the recreate; a failed
  migration stops the release before the pods move, the database keeping
  the migrations already applied — fix the cause and re-run; `helm
  rollback` cannot undo a schema — the Upgrade page's law); the values
  that matter (one YAML block) and the Secrets table (the four default
  names and their keys, and the two optional Secrets without a default:
  six rows); replicas, the tus claim and the PDB; the Ingress stub and
  the trusted proxies; `helm template` as the preview; the
  chart version against `appVersion`. The page's tag stays the one value
  the handbook pins today (`v0.1.0-alpha.3`), in the clone line and the
  `--set image.tag` example.
- **THE PAGE'S STANDING GATES RUN ON IT.** The strict docs build; the
  docs mobile check (every route the build writes — the page is in by
  construction) and the hit-area check on the page (`--pages
  /self-hosting/kubernetes/`: the workflow's default set names other
  pages), run by the lane on its build with the logs under its logs dir.
- **THE SCREEN DECIDES (A18): the UI review is owed, in the cheap form**
  — the evidence pair of the changed page, ONE committed recipe (the
  `just docs mobile-check` recipe with `--pages
  /self-hosting/kubernetes/ --widths 390,1440 --shots <dir> --themes
  light,dark --json <file>`) run twice: the before at the change's base
  on `main` (`7edf5920`), the after at the reviewed tip; each side's log
  names its commit and its manifest every shot's sha256 (the Opus ruling
  on A18), both under the logs dir; the UI reviewer opens every shot
  that differs. An empty diff under `web/src` is no proof here.
- **THE MAINTAINER'S PAGE**: DEVELOPMENT.md's "What it does" list is
  untouched (the recipe is not); its release job table's `tag-guard`
  row names the chart check and the duty it enforces — `appVersion` is
  bumped by hand with the handbook's pinned tag, in the commit ahead of
  the cut.

## What does NOT change

- **THE PAGE'S MANIFESTS** (the Deployment, the Service, the migrate
  Job, the collation, the S3 and single sign-on sections): the chart
  mirrors them; the page stays the reference a reader applies by hand.
- **THE IMAGES** (four Dockerfiles, their tags, their jobs), the
  eleven-asset release check, `.goreleaser.yml`.
- **THE RELEASE's OBJECTS**: no chart archive, no `index.yaml`, no OCI.
- **THE `ci` WORKFLOW's OTHER LEGS** and the fast path's classification
  (`deploy/*` is a full-matrix path already).
- **NO PIXEL MOVES IN THE SPA**: the diff under `web/src` is empty; the
  docs page is the one screen (A18's cheap form, above).

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | where | reds when |
|---|---|---|---|
| P1 | the chart lints and renders: `helm lint --strict` rc 0 over the default values and over `-f deploy/helm/values.production.yaml`; `helm template` rc 0 over both, over `--set replicaCount=2` and over `--set migrations.enabled=false` | `scripts/ci/helm-chart.sh`; the lane's run with this box's Helm v3.19.0 and the CI job | a template that does not parse; a values file that does not parse |
| P2 | the migrate Job before the Deployment, in every render with migrations on: exactly one `kind: Job`, annotated `helm.sh/hook: pre-install,pre-upgrade`, `helm.sh/hook-weight: "0"`, `helm.sh/hook-delete-policy: before-hook-creation`; its image equals the Deployment's image; `args: ["migrate"]`; `backoffLimit: 0`; `restartPolicy: Never`; its env `TESTORAMA_DB` from `database.existingSecret` and nothing else; the Deployment's args `serve` then `--no-migrate`; with `migrations.enabled=false`: no Job and no `--no-migrate` | the script's reads of the three renders | the hook annotation gone or narrowed to one phase; `--no-migrate` gone; the Job on another tag; a second `TESTORAMA_*` on the Job |
| P3 | two replicas without a session affinity: at `--set replicaCount=2` the Deployment reads `replicas: 2`; no render carries a `sessionAffinity` key or an annotation whose name holds `affinity`; the default reads `replicas: 1` and `type: Recreate`; `--set strategy=RollingUpdate` reads `type: RollingUpdate`; any other strategy fails the render | the script | `sessionAffinity: ClientIP` on the Service; a misspelled `replicaCount` in the template (the render's `replicas:` empty — lint alone stays green, measured in design §1); the default strategy changed |
| P4 | the chart's letter, read statically: `Chart.yaml` carries `apiVersion: v2`, `name: testorama`, `type: application`, a semver `version` and an `appVersion` that is a `v`-prefixed tag, and no `dependencies`; no template renders a `Secret`, `ConfigMap`, `ServiceAccount` or CRD; the Deployment sets `TESTORAMA_ADDR` to `0.0.0.0:8080`, uid 65532, `readOnlyRootFilesystem: true`, the `/tmp` `emptyDir`, the two probes on 8080; every `TESTORAMA_*` name the templates and the two values files set is one the server binary reads (named in `schemas/config.v1.json`, or cited by its reading site: `TESTORAMA_TUS_STAGING_DIR` at `(*Server).tusStagingDir`, `internal/server/tus.go`); the Service template has no `sessionAffinity`; neither values file pins an image tag | `cmd/devtool/helm_chart_test.go` | a template of a Secret's kind; a `TESTORAMA_OIDC_CLIENT_SECRET` (not a name the binary reads: no client secret anywhere); a misspelled variable; `appVersion` without its `v`; a pinned tag in a values file |
| P5 | the job in `ci.yaml`: `helm` with its steps in order — checkout (`persist-credentials: false`), the pinned Helm install naming the pinned version (v3.19.0 today) and its digest, `bash scripts/ci/helm-chart.sh` — `timeout-minutes`, `defaults.run.shell: bash`, no job-level `env:`, no `if`, no `needs`; the `ci` aggregator's `needs` carries `helm` and its first required loop names it | the same static read | the job gone from the aggregator; the digest or the script step gone; a job-level environment naming `runner` (actionlint in `ci-checks` reds it first) |
| P6 | the release guard: `release.yml`'s `tag-guard` job carries, after its checkout and before its heavy-manifest read, the step that compares `Chart.yaml`'s `appVersion` with `GITHUB_REF_NAME` and fails naming the file | the same static read | the step gone or placed before the checkout |
| P8 | the production-shaped file renders the reported shape: Postgres by Secret (`database.existingSecret` set), `pathstyle=1` in the storage URL, the single sign-on pair (the issuer a value, the client id by Secret), `TESTORAMA_AUTH=keys`, `TESTORAMA_AUTO_CREATE_PROJECTS=false`, `replicas: 2`, a claim on `/data`, a PodDisruptionBudget, an Ingress with nginx's `proxy-buffering` and `proxy-read-timeout` annotations, a trusted-proxies range — and no `image.tag` | the script's read of the production render | `pathstyle=1` gone; single sign-on without its pair; one replica; the annotations gone |
| P10 | the migrate pod stands outside the Service: on the default and the production render the Job's pod labels and the Service's selector share no pair (the Job pod has no readiness probe — Ready as soon as its container starts — and runs `migrate`, listening on nothing; with the selector labels it would join the Service's ready endpoints for the whole pre-upgrade hook and refuse the traffic routed to it); the Job pod template carries `app.kubernetes.io/component: migrate`, not the selector labels; the Deployment's pod template keeps the selector labels (the Service selects the server pods) | the script's pair read over both renders; the static read (`migrate-job.yaml`'s pod template, `service.yaml`'s selector helper, `deployment.yaml`'s selector) | the selector labels on the Job's pod template (lint stays green — the defect is silent to lint); the component label gone; the Deployment's selector gone |

| # | the mutant | reds |
|---|---|---|
| M1 | a template that does not parse (an undefined function) | P1 (measured: lint and template name the file and the line) |
| M2 | a values file that does not parse | P1 (measured) |
| M3 | the Job's hook annotation removed, or `pre-install` alone | P2 |
| M4 | `--no-migrate` dropped from the Deployment | P2 |
| M5 | the Job on `:latest` or another tag than the Deployment's | P2 (and the docs' tag law) |
| M6 | `sessionAffinity: ClientIP` on the Service | P3, P4 |
| M7 | `.Values.replicaCountd` in the template | P3 (lint stays green — the measured blind spot) |
| M8 | the default strategy `RollingUpdate` | P3 |
| M9 | a `TESTORAMA_OIDC_CLIENT_SECRET` environment entry | P4 |
| M10 | a `templates/secret.yaml` | P4 |
| M11 | `TESTORAMA_ADDR` at `127.0.0.1:8080` | P4 |
| M12 | `helm` gone from the aggregator's `needs` or its required loop | P5 |
| M13 | a job-level `env:` naming `${{ runner.temp }}` on the job | P5; actionlint in `ci-checks` |
| M14 | the `appVersion` step dropped from `tag-guard` | P6 |
| M16 | `pathstyle=1` dropped from the production-shaped file | P8 |
| M17 | `image.tag` pinned to a tag in the production-shaped file | P4, P8 |
| M18 | the `With Helm` section removed | P9 |
| M19 | a Copy button on the page under the 44 px floor at 390 | P9 (the hit-area check) |
| M20 | `appVersion` written without its `v` | P4; P6 at a tag |
| M23 | the script run with `helm` off `PATH` | the delta's scenario "The script fails naming a missing Helm" (task 2.1's run) |
| M24 | the selector labels restored on the Job's pod template (`testorama.selectorLabels` back in `migrate-job.yaml`) | P10 (the script's pair read reds on the default and the production render; the static read reds; lint stays green — the defect is silent to lint) |

## What the owner rules, and what this spec could not decide

- **THE BRIEF's "CLIENT"** (RULED, design §8): the chart deploys the
  SERVER image; the client image is a CI job image with no Deployment:
  the chart does NOT deploy it. The chart's optional UI Deployment and
  its Ingress wiring are RULED out of this change, returned by name.
- **`appVersion` BY HAND, VERIFIED BY THE TAG GUARD** (the master's
  ruling): the release recipe is not touched by this change — a hand
  bump beside the handbook's pinned tags at each cut, in the commit
  ahead of it, and `tag-guard` refuses a tag the chart does not name;
  the recipe's rewrite hunk is returned to the queue below, by name.
- **HELM'S PIN**: v3.19.0, the version this box carries and the design's
  facts were measured on; the lane may re-pin WITHIN THE v3 LINE (the
  newest 3.x; the newest stable today is v4.3.3, a major whose render
  the design did not measure), recording the version and the digest it
  read; a move to v4 is its own change.
- **KUSTOMIZE** returns to the queue (the report's "or"): one artefact
  satisfies the item; a base would be a second of the same class.

## Queued (returned to the master, not absorbed)

- **THE RECIPE's `appVersion` REWRITE** (`justfile`'s `_release-cut`: one
  guarded rewrite of `deploy/helm/testorama/Chart.yaml` and one `git add`
  into the `Release <tag>` commit, with its static read): returned by the
  master's ruling; its own change.
- **THE CHART's OPTIONAL UI DEPLOYMENT AND ITS INGRESS WIRING** (the
  `testorama-ui` image as a second Deployment, the Ingress routing to it
  when on; a render, a pin and two mutants of its own): returned by the
  master's ruling; its own change.
- **THE CHART AS A RELEASE ARTEFACT**: a `helm package` archive on the
  release (a twelfth asset: the eleven-asset check moves with it), an
  OCI chart under `ghcr.io`, an `index.yaml` — each its own change.
- **A RENDERED-MANIFEST SCHEMA GATE** (kubeconform against the
  Kubernetes schemas) and a chart scanner (the nightly's tier).
- **THE SERVICEMONITOR IN THE CHART** (the monitoring page's shape; a
  CRD the chart would render without owning).
- **`MigrateCmd`'s SIXTY-SECOND BOUND** (`context.WithTimeout` in
  `internal/commands/full/migrate.go`): the Upgrade page's Job and the
  chart's inherit it; a large database's migration could hit it. A
  product observation, returned.
- **`automountServiceAccountToken: false`** on the page's and the
  chart's pods: a hardening neither carries today; the page and the
  chart move together.
- **THE HIT-AREA CHECK's DEFAULT PAGE SET** names the landing, one
  handbook page and the first API page; adding the Kubernetes page to
  the workflow's default run is the docs lane's call.
- **THE INSTALL PAGE's "Next steps" line** ("The same server as
  Kubernetes manifests") stays true; naming the chart there is a micro
  line.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/helm-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0 (0 lost
words); `openspec validate add-helm-chart --strict`; the vocabulary gate
over the files this spec wrote (the banned word absent); `./devtool
typos`; the design 400 lines or fewer. The implementation owes the code
review and, in the cheap form, the UI review (A18: the docs page is the
screen).
