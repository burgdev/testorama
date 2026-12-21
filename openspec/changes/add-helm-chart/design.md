# Design: add-helm-chart

One change, three parts of one class — a deploy artefact, its gate and
its page — over one zone map (§6). Every fact below was read on `main` at
`7edf5920` or measured in the lane's prototype under
`/home/tobias/.tmp-ci/helm-logs/proto/` (a throwaway chart the shape of
§2, linted and rendered with this box's Helm); the assembler and its
logs are under the same directory.

## 1. The facts, as the tree holds them

- **How the page deploys today** (`docs-site/docs/self-hosting/kubernetes.md`):
  one Deployment of the single binary (`args: ["serve"]`, uid 65532,
  read-only root, `emptyDir`s on `/tmp` and `/data`,
  `TESTORAMA_ADDR=0.0.0.0:8080`, `Recreate`, `/healthz` and `/readyz`
  on 8080) and one Service (80 → 8080, the port named `http`); the
  secrets by `secretKeyRef` (`testorama-db`/`url`, `testorama-oidc`/
  `client-id`, `testorama`/`key-pepper`, `testorama-s3`/`access-key-id`
  and `secret-access-key`); Postgres in the `C` collation (CloudNativePG's
  `bootstrap.initdb` among the three spellings); S3 with `pathstyle=1`;
  single sign-on as a public PKCE client (`TESTORAMA_OIDC_ISSUER_URL` +
  `TESTORAMA_OIDC_CLIENT_ID`, both or neither, with
  `TESTORAMA_AUTH=keys`); the migrate Job (`args: ["migrate"]`,
  `TESTORAMA_DB` alone) and `serve --no-migrate` at two or more replicas
  (`upgrade.md#controlled-migrations-fleets`); the replica truth —
  single sign-on's state (`oidc_flow_states`) and the hosted MCP
  endpoint's sessions (`mcp_sessions`) are database rows, so NO session
  affinity; the tus staging directory per replica unless on a volume
  every replica mounts; the UI image (`testorama-ui`) as the page's
  optional second Deployment — NOT this chart's (returned by name).
- **The environment's names**: the generated configuration schema
  (`schemas/config.v1.json`) names 57 `TESTORAMA_*` variables — a
  SUFFICIENT list (each is the binary's), never a complete one (counted:
  90 further `TESTORAMA_*` names are read at runtime outside it, server
  knobs among them — `TESTORAMA_LOG_LEVEL`, `TESTORAMA_AUTH_ALLOWED_HOSTS`,
  `TESTORAMA_UI_ORIGINS`). So the pin takes the schema as its source and
  CITES every name outside it by its reading site: the one the server's
  templates set (`TESTORAMA_TUS_STAGING_DIR`, `internal/server/tus.go`).
  An operator's `extraEnv` is the operator's: the pin reads the chart's
  own files.
- **`migrate` needs the database alone**: `MigrateCmd`
  (`internal/commands/full/migrate.go`) loads `config.FromEnv()`, opens
  `cfg.DBURL`, migrates, prints one line; `ValidateLoopbackBind` is
  serve's, not the loader's; and the command bounds itself at
  sixty seconds (`context.WithTimeout`) — a fact the Upgrade page does
  not state (queued, §7).
- **The images** (`release.yml`'s `docker` job): `ghcr.io/<repo>` (the
  server), `-ui`, `-srv`, `-client`, each under the raw tag on every
  cut and `X.Y`/`latest` on a stable one; `-client` is the CI job image
  (`ENTRYPOINT` the client, `CMD --version`, no listener,
  `docker/Dockerfile.client`). The handbook pins `v0.1.0-alpha.3` as its
  one tag value (thirteen files under `docs-site/docs/`, `README.md`,
  `DEVELOPMENT.md` and `examples/`).
- **Helm, measured** (v3.19.0 at `/usr/local/bin/helm`; the release
  tarball's published digest `a7f81ce08007091b86d8bd696eb4d86b8d0f2e1b9f6c714be62f82f96a594496`,
  read from `get.helm.sh`): `helm lint --strict` exits 0 with the
  chart's `[INFO] Chart.yaml: icon is recommended` (an INFO, never a
  failure); `helm template` renders hooks by default (the Job appears in
  the output — LAST: Service, Deployment, Job; no pin reads the output's
  order, the hook annotation is the order); `helm lint -f <file>` and
  `--set` work as expected. A
  template that does not parse reds both, naming the file and the line
  (`function "nosuchfn" not defined`); a values file that does not parse
  reds lint (`unable to parse YAML`). THE BLIND SPOT, measured: a
  misspelled value reference in a template (`.Values.replicaCountd`)
  renders an empty `replicas:` and stays GREEN on lint and template —
  so the gate asserts the rendered facts, never the exit code alone.
- **The `ci` workflow** (`ci.yaml`): `plan` (the fast path: a
  `deploy/*` path is `*/*`, so a change there is never a fast-path
  skip), the legs, the `ci` aggregator (`needs` eight jobs; its first
  loop requires `plan` and `ci-checks` on every event; the fast-path
  legs are read as skipped or success); `ci-checks` lints every workflow
  with actionlint v1.7.12 (`-shellcheck='' -pyflakes=''`); the runner
  context is step-level only (a job-level `env:` naming it refused the
  whole file: run 50384710080); `shell: bash` only under
  `defaults.run`; binaries installed by curl + `sha256sum -c` (`just`,
  `sqlc`); every `uses:` a SHA with its version comment.
- **The release workflow** (`release.yml`): `tag-guard` is the first
  job — the tag-shape guard, the checkout (`persist-credentials:
  false`), `setup-go`, the heavy manifest; every other job needs it.
- **The release recipe** (`justfile`'s `_release-cut`): computes `$next`
  (the bump base, the prerelease number), runs git-cliff and the fold,
  a freshness gate (`go test ./internal/config -run
  TestSchemaGolden`), then `git add CHANGELOG.md`, `git add -A --
  changelogs`, `git commit -m "Release $next"`, the annotated tag; never
  pushes. Its doc comment enumerates the steps for DEVELOPMENT.md.
- **The release check** (`scripts/verify-release.sh after-publish`)
  counts EXACTLY the eleven goreleaser assets: a chart archive on the
  release is a change of its own.
- **The report's hostnames are absent from the tree** (`git grep`
  for each of the report's host names over the tracked tree: nothing —
  the names are read from the report at the review and written
  nowhere): the page's law holds, and the production-shaped file and
  this change's files keep it.
- **The examples tree is the gallery** (`docs` spec: exactly `demo/`,
  `config/`, `plugins/`, `README.md`): the production-shaped values
  file lives beside the chart under `deploy/helm/`, not in `examples/`.
- **No top-level `deploy/` exists**; `scripts/check-layout.sh` pins
  absences only (`.captures/`, `docs/`, `sdk/`, …), so the directory
  is free. No Go test reads `kubernetes.md`; `release_workflow_test.go`
  and `ci_fast_path_test.go` are the static-read precedents.

## 2. The chart

THE HOME. `deploy/helm/testorama/` — `Chart.yaml`, `values.yaml`,
`templates/` (`_helpers.tpl`, `deployment.yaml`, `migrate-job.yaml`,
`service.yaml`, `ingress.yaml`, `pdb.yaml`), no `README.md` (the
handbook page is its one
documentation; `Chart.yaml`'s `description` and the values' comments
carry the rest), no `.helmignore` needed. `Chart.yaml`: `apiVersion:
v2`, `name: testorama`, `type: application`, `version: 0.1.0`,
`appVersion: "v0.1.0-alpha.3"`, no `dependencies`, no `icon` (lint's
INFO line), no `kubeVersion` (nothing the templates use is younger than
any supported cluster: `policy/v1` since 1.21).

THE DEFAULTS ARE THE PAGE. `values.yaml` (commented, each comment
citing the handbook page that owns the knob): `replicaCount: 1`;
`strategy: Recreate`; `image.repository: ghcr.io/burgdev/testorama`,
`image.tag: ""` (the helper resolves `default .Chart.AppVersion
.Values.image.tag`), `image.pullPolicy: IfNotPresent`,
`imagePullSecrets: []` (names); `migrations.enabled: true`;
`auth.mode: keys`, `auth.keyPepper.{existingSecret: testorama,
secretKey: key-pepper}`, `auth.adminToken.{existingSecret: "",
secretKey: admin-token}`; `baseUrl: ""`; `trustedProxies: []`;
`database.{existingSecret: testorama-db, secretKey: url}`;
`storage.url` the page's S3 URL, `storage.s3.{existingSecret:
testorama-s3, accessKeyIdKey: access-key-id, secretAccessKeyKey:
secret-access-key}`; `tusStagingDir: /data/tus-staging`;
`persistence.existingClaim: ""`; `oidc.{enabled: false, issuerUrl: "",
clientId.{existingSecret: testorama-oidc, secretKey: client-id}}`;
`metrics.token.{existingSecret: "", secretKey: token}`; `extraEnv: []`;
`podAnnotations: {}`, `nodeSelector: {}`, `tolerations: []`,
`resources: {}`; `podDisruptionBudget.{enabled: false, minAvailable: "",
maxUnavailable: 1}` (one of the two when enabled, `fail` otherwise);
`service.port: 80`; `ingress.{enabled: false, className: "", annotations:
{}, host: "", tls: []}`. No `ui.*` value: the chart deploys the server
image alone (the master's ruling).

THE DEPLOYMENT (`deployment.yaml`): the page's pod spec verbatim in
shape — `securityContext` (uid and gid 65532, `runAsNonRoot`,
`seccompProfile: RuntimeDefault`), the container's (`allowPrivilegeEscalation:
false`, `readOnlyRootFilesystem: true`, `capabilities.drop: [ALL]`),
`ports: http/8080`, the probes (`/healthz` liveness, `/readyz`
readiness with `failureThreshold: 3`, every 10 s), the `tmp` `emptyDir`
on `/tmp`, `data` on `/data` (an `emptyDir`, or
`persistence.existingClaim` when set); the selector
`app.kubernetes.io/name` + `app.kubernetes.io/instance` (immutable);
the recommended labels plus `app.kubernetes.io/version:
.Chart.AppVersion`. `args`: `serve`, then `--no-migrate` while
`migrations.enabled`. The env, in the order of the proposal's list,
each from its value; `extraEnv` last; `strategy` by the value with a
`fail` on anything but the two; `replicas: .Values.replicaCount`.

THE MIGRATE JOB (`migrate-job.yaml`), while `migrations.enabled`: the
Upgrade page's Job under the hook annotations (`helm.sh/hook:
pre-install,pre-upgrade`, `helm.sh/hook-weight: "0"`,
`helm.sh/hook-delete-policy: before-hook-creation`), `backoffLimit: 0`,
`restartPolicy: Never`, the Deployment's security contexts, the
Deployment's image and tag, `args: ["migrate"]`, the env
`TESTORAMA_DB` from `database.existingSecret` alone, and the
Deployment's `imagePullSecrets`, `nodeSelector` and `tolerations` (a
private registry or a tainted pool would strand the hook otherwise).
THE CONSEQUENCE, stated for the page: on an upgrade the hook runs at
the NEW image before the rollout; the old pods serve the new schema from
the hook's completion to the recreate's end (seconds), and a failed
migration fails the release before the Deployment moves: the pods are
not replaced and keep serving, on the schema the migration set had
REACHED — goose applies each migration on its own (four carry `-- +goose
NO TRANSACTION`) and stops at the first failure (`(*db.DB).Migrate`,
`provider.Up`); fix the cause and re-run the upgrade, and `helm
rollback` brings the old binary back on that schema and runs no
migration. `helm template` shows the Job among the manifests; the
page says the release does not manage it after the hook (`helm status`
lists no Job).

THE SERVICE (`service.yaml`): `ClusterIP`, `port:
.Values.service.port` → `targetPort: 8080`, the port named `http` (the
ServiceMonitor's `endpoints.port`), the selector; NO `sessionAffinity`
key, and the template renders no annotation the values do not carry.

THE INGRESS STUB (`ingress.yaml`), while `ingress.enabled`:
`networking.k8s.io/v1`, `ingressClassName`, the annotations verbatim,
one rule (`host`, `/` prefix) to the server's Service, the `tls` list as
given. THE PDB (`pdb.yaml`): `policy/v1`, `minAvailable` or
`maxUnavailable`, the selector, while enabled. NO UI DEPLOYMENT: the
chart deploys the server image alone (the master's ruling; the optional
UI Deployment and its Ingress wiring are returned by name).

WHAT THE CHART NEVER RENDERS: a `Secret`, a `ConfigMap`, a
`ServiceAccount`, a CRD, a ServiceMonitor; no Postgres, no S3 store, no
identity provider; no `sessionAffinity`; no `TESTORAMA_OIDC_CLIENT_SECRET`
(the binary reads none: a public client). The templates set only the
names §1 counts; `extraEnv` is the reader's own list.

THE PRODUCTION-SHAPED FILE: `deploy/helm/values.production.yaml` — the
reported shape under the handbook's example hostnames (`replicaCount:
2`, `strategy: RollingUpdate`, `auth.mode: keys`, the example
`baseUrl`, `trustedProxies: ["10.0.0.0/8"]`, a Garage endpoint with
`pathstyle=1`, a claim on `/data`, `oidc.enabled` with the example
issuer, `extraEnv` `TESTORAMA_AUTO_CREATE_PROJECTS=false`, the PDB at
`maxUnavailable: 1`, the Ingress with nginx's `proxy-buffering: "off"`
and `proxy-read-timeout: "3600"`, `resources` as an example). No
`image.tag`.

## 3. The gate

THE SCRIPT: `scripts/ci/helm-chart.sh` (bash, `set -euo pipefail`,
`die` naming the fact) — the `e2e-pg-s3.sh` precedent. It takes the
chart's path as its argument (the workflow passes the repository's);
requires `helm` on `PATH` (fails naming it: never a skip); its work
directory `${TMPDIR:-${RUNNER_TEMP:-/tmp}}/helm-chart/`. It runs, in
order: `helm lint --strict <chart>` and `helm lint --strict -f
<production file> <chart>`; `helm template testorama <chart>` to
`default.yaml`, with `-f` to `production.yaml`, with `--set
replicaCount=2` to `two.yaml`, with `--set migrations.enabled=false`
to `nomigrate.yaml`; then the reads, each a counted grep or an absent
pattern over the renders, each failure one `::error::` line: P2 over
`default.yaml`, `production.yaml` and `two.yaml` (one Job; the hook
annotations; the Job's image equals the Deployment's; `args:
["migrate"]`; `backoffLimit: 0`; `restartPolicy: Never`; the Job's env
names are `TESTORAMA_DB` alone; the Deployment's `serve` then
`--no-migrate`); over `nomigrate.yaml` (no Job, no `--no-migrate`); P3
over `two.yaml` (`replicas: 2`; no `sessionAffinity`; no annotation
name holding `affinity`) and `default.yaml` (`replicas: 1`, `type:
Recreate`); a strategy outside the two (`--set strategy=Foo`) fails the
render; P8 over `production.yaml` (`pathstyle=1`, the issuer and the
client id's `secretKeyRef`, `TESTORAMA_AUTH` `keys`, the auto-create
variable at `false`, `replicas: 2`, the claim, a PodDisruptionBudget,
the two nginx annotations, a trusted-proxies value); and no render
carries `kind: Secret`. Exit 0 when every read holds. THE MECHANICS ARE
THE IMPLEMENTER'S (A4); the facts above are the pins.

THE JOB: `ci.yaml` gains `helm` (name `helm chart (lint, template,
render pins)`), `runs-on: ubuntu-latest`, `timeout-minutes: 10`,
`defaults.run.shell: bash`, no `permissions` block (the workflow's
`contents: read`), no `if`, no `needs`: it runs on every pull request
and every push to `main`, through the fast path too. Steps: the
checkout (`persist-credentials: false`); the Helm install — `curl
-fsSL -o "$RUNNER_TEMP/helm.tgz" https://get.helm.sh/helm-v3.19.0-linux-amd64.tar.gz`,
`echo "<digest>  $RUNNER_TEMP/helm.tgz" | sha256sum -c -`, `sudo tar
xzf "$RUNNER_TEMP/helm.tgz" --strip-components 1 -C /usr/local/bin
linux-amd64/helm` (Helm's archive is NESTED — `linux-amd64/helm`,
`LICENSE` and `README.md` under one directory — so the sqlc step's flat
member would install nothing; measured), `helm version` (the digest in
the line); `bash scripts/ci/helm-chart.sh deploy/helm/testorama`.
The aggregator: `needs` gains `helm`; `RES_HELM: ${{ needs.helm.result
}}`; the first loop (`plan`, `ci-checks`) gains `helm` — it is required
on every event. actionlint in `ci-checks` reads the file.

THE STATIC READ: `cmd/devtool/helm_chart_test.go` (the
`release_workflow_test.go` precedent: YAML parsed with
`go.yaml.in/yaml/v3`, templates as text): P4 over `Chart.yaml`, the
templates and the two values files (the names collected by a regexp
over every `- name: TESTORAMA_…` in the templates and the files,
compared with the schema's names read the same way plus the one cited
by its reading site — §1); P5 over `ci.yaml` (the job's keys and steps
in order, the aggregator's `needs` and loop); P6 over `release.yml`
(`tag-guard`'s steps: the guard, the checkout, the appVersion step,
`setup-go`).

THE RELEASE GUARD: `release.yml`'s `tag-guard` gains, after its
checkout, "The chart's appVersion names the tag":
`grep -q "^appVersion: \"$GITHUB_REF_NAME\"$" deploy/helm/testorama/Chart.yaml`,
else `::error::deploy/helm/testorama/Chart.yaml appVersion does not
name <tag> — the release commit must carry it` and exit 1. THE CUT:
`appVersion` is bumped by hand with the handbook's pinned tag (the
thirteen files; `0d73e4b6` is the last such commit), in the commit ahead
of the cut; the release recipe is not touched (the master's ruling), and
the pin commit — not the recipe — is where the chart's line moves.

## 4. The docs

THE PAGE. `kubernetes.md`: the first sentence reads "from plain
manifests or the Helm chart"; `## With Helm` sits after "The Deployment"
and before "Probes". Its paragraphs, in order: what it is (one chart at
`deploy/helm/testorama/`, from a checkout at the release tag — the
handbook's pinned tag — no chart repository, the three dependencies the
operator's); the install (`git clone --depth 1 --branch v0.1.0-alpha.3
https://github.com/burgdev/testorama`, `cd testorama`, `helm upgrade
--install testorama ./deploy/helm/testorama --namespace testorama
--create-namespace -f values.yaml`, `helm template` to preview); the
upgrade (the hook, `--no-migrate`, the seconds of skew, a failed
migration stopping the release before the pods move with the database
keeping what it applied — re-run after the fix — `helm rollback` and the
schema); the
values that matter (one YAML block: `image.tag`, `replicaCount`,
`auth.mode`, `database.existingSecret`, `storage.url` and the S3
Secret, `oidc`, `baseUrl`, `trustedProxies`, `migrations`,
`persistence.existingClaim`, `podDisruptionBudget`, `ingress`,
`resources`) and the Secrets table (name, keys, the
variable each feeds — six rows: the four default names, and the admin
token's and the metrics token's without a default); replicas and the tus
claim (the Replicas section's law, restated in one sentence with its
link); the Ingress stub and the trusted proxies (nginx's two SSE
annotations); the chart version against `appVersion`
(the two laws of the proposal's §2); the production-shaped file named
as the example to copy from. GATES: the strict docs build; `just docs
mobile-check --pages /self-hosting/kubernetes/` and `just docs hit-check
--pages /self-hosting/kubernetes/` on the lane's build (the workflow's
mobile check takes every route by construction; its hit check names
other pages by default); the evidence pair for the UI review (ONE
committed recipe, `just docs mobile-check --pages
/self-hosting/kubernetes/ --widths 390,1440 --shots <dir> --themes
light,dark --json <file>`; the before built at the change's base on
`main` (`7edf5920`), the after at the tip; each side's log naming its
commit and its manifest every shot's sha256 — the Opus ruling on A18).
THE MAINTAINER'S PAGE: DEVELOPMENT.md's "What it does" is untouched
(the recipe is not); the release job table's `tag-guard` row names the
check and the duty it enforces — `appVersion`
(`deploy/helm/testorama/Chart.yaml`) is bumped by hand with the
handbook's pinned tag, in the commit ahead of the cut.

## 5. The pins and their mutants

The tables are the proposal's (P1 to P10 with the gap at P7; M1 to M24
with the gaps at M15 and M21–M22). The readings: P1,
P2, P3 and P8 are the script's, run by the lane (its log under the logs
dir) and by the job; P4 to P6 are the static Go read; P10 is the
script's pair read over both renders plus the static read; P9 is review by
grep plus the docs gates and the pair. Every mutant is applied alone
in the lane's clone, its red line recorded in the handoff, and reverted
(M1, M2, M3, M4, M5, M6, M7, M8, M10, M11, M16, M17 in the chart and the
values file; M9 in a template; M12, M13 in `ci.yaml`; M14 in
`release.yml`; M18, M19 in the page; M23 by a run with `helm` off
`PATH`; M24 in `migrate-job.yaml`), never left in the tree.

## 6. The zone

IN: `deploy/helm/testorama/**` and `deploy/helm/values.production.yaml`
(new); `scripts/ci/helm-chart.sh` (new); `cmd/devtool/helm_chart_test.go`
(new); `.github/workflows/ci.yaml` (the `helm` job; the `ci`
aggregator's `needs`, its `RES_HELM` line and its first loop; the header
comment — no other job); `.github/workflows/release.yml` (`tag-guard`'s
one step and its comment — no other job); `DEVELOPMENT.md` (the release
job table's `tag-guard` row alone);
`docs-site/docs/self-hosting/kubernetes.md` (the first sentence; the
`With Helm` section); this change's files.

OUT, named: `justfile` (the recipe is not touched: the master's
ruling); `openspec/specs/**` (the master archives the deltas);
`web/**` (no pixel moves: an empty diff under `web/src`);
`Dockerfile*`, `docker/**`, `.goreleaser.yml`, `scripts/verify-release.sh`
(the eleven assets stand); `docker.yml`, `security.yml`, `build.yml`;
`examples/**` (the gallery law); `docs-site/docs/self-hosting/install.md`
and the other handbook pages; `_typos.toml`; `CHANGELOG.md`,
`changelogs/`; `scripts/ci-fast-path.sh`.

## 7. The letters left as they are, and the queue

`Container image` (the four images and their tags are unchanged; the
chart consumes them). `Postgres + S3 end to end in CI` (the runner-context
law it records is the one the new job obeys). `Tag-triggered release
automation` (the guard's step adds a refusal, changes no published
object). The `docs` letter's other requirements (the page's standing
laws; the snippet seam — the page's YAML blocks are the page's own, not
examples). QUEUED, each its own change or a micro line: the recipe's
`appVersion` rewrite (`_release-cut`) and the chart's optional UI
Deployment with its Ingress wiring (both the master's rulings, returned
by name); the chart as a
release artefact (an archive, OCI, `index.yaml`); a rendered-manifest
schema gate and a chart scanner; the ServiceMonitor; `MigrateCmd`'s
sixty-second bound (a product observation); `automountServiceAccountToken:
false` on the page and the chart; the hit-area check's default page set;
the install page's "Next steps" line; Kustomize (the report's "or").

## 8. What this spec could not decide

The brief's "client" (RULED: the chart deploys the SERVER image; the
client image is a CI job image with no Deployment — the chart
does NOT deploy it, nor the UI image: RULED out of this change).
`appVersion`'s home (RULED: by hand at each cut, beside the handbook's
pinned tag; the recipe is not touched).
Helm's pin (v3.19.0 today; re-pinned by the lane at the implementation
if a newer 3.x exists — never v4, a major the design did not measure on
— the version and the digest recorded). Each is the master's
ruling before the lane opens; the lane takes it in its brief.
