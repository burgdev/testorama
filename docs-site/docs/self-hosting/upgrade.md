# Upgrade

Testorama upgrades are image or binary replacements: there is no
in-place migration step to run by hand. Database migrations run
automatically on boot (forward-only, guarded).

## The basic upgrade

```console
$ docker pull ghcr.io/burgdev/testorama:v0.1.0-alpha.5   # the tag you move to (illustrated: from v0.1.0-alpha.4); or build your own: docker build -t testorama:v0.1.0-alpha.5 .
$ docker stop -t 60 testorama && docker rm testorama
$ docker run -d --name testorama … ghcr.io/burgdev/testorama:v0.1.0-alpha.5 serve   # same flags as before
```

(The bare-binary path is the same shape: replace the binary, restart
the server.) Replace the example's tags with yours: the commands show a
move between two tags that exist, never the next one. Tags follow the
version law (`DEVELOPMENT.md`, Bump rules): on the `0.x` line a breaking
release bumps the minor and everything else is a patch (a minor for
features is fine), so no `v1.x` tag is cut before the `1.0` line. The
release recipe counts from the latest full release's tag — from zero,
until the first one exists.

Upgrading the UI image (`testorama-ui`) from `v0.1.0-alpha.1` or
earlier: its container port moves from 80 to **8080** — the image runs
unprivileged now. The Compose examples keep the host port
(`8090:8080`); a port mapped by hand (`-p HOST:CONTAINER`, a
Deployment's `targetPort` or `containerPort`) must name 8080 on the
container side.

Two things to know:

- **If a migration fails, the server aborts boot and keeps the old
  schema**, restart with the previous image; nothing is half-applied.
- **After a successful boot on a new schema, rolling back to an older
  image is not supported** (the schema is ahead of it). Keep your
  [backup](database-storage.md#back-up) until the new version has
  served real traffic.

A straggler upload landing mid-upgrade is safe: batches are
idempotent, and only closed test runs reject them.

## Controlled migrations (fleets)

By default every `serve` boot migrates its own database, the
zero-ops single-binary contract. In cloud and rolling deploys
(Kubernetes included: [Kubernetes](kubernetes.md#migrations)) that
default cuts the other way: N replicas racing one migration, and a
version-skew window while old and new images roll. Turn it off and
own the migration as an explicit deploy step (`serve --no-migrate`,
`TESTORAMA_MIGRATE_ON_BOOT=0`, or `server.migrate_on_boot = false` in
`testorama.toml`):

```yaml
# 1) The migrate step, once per release, same image version as the
#    rollout (a k8s Job gated before the rollout, or an InitContainer
#    on every pod, pick one, not both).
apiVersion: batch/v1
kind: Job
metadata:
  name: testorama-migrate-v0-1-0-alpha-5
spec:
  template:
    spec:
      restartPolicy: Never
      containers:
        - name: migrate
          image: ghcr.io/burgdev/testorama:v0.1.0-alpha.5   # same version as the rollout
          args: ["migrate"]          # the standalone admin command
          env:
            - name: TESTORAMA_DB
              value: postgres://…    # same DSN as serve
```

```text
# 2) The replicas, same image, booting WITHOUT migrating:
#    args: ["serve", "--no-migrate"]
```

Every opt-out boot logs the skip loudly, carrying the schema the
database is on and the schema the binary ships:

```text
WARN migration skipped (server.migrate_on_boot=false) … schema_version=26 binary_version=27
```

(grep any replica log for `migration skipped` to see the posture and
any skew in log review).

**The failure mode is honest, not guarded.** If the migrate Job never
ran and the database is behind, the server still boots; the first
queries touching missing columns fail with the migrator's own errors.
There is deliberately no boot-time version guard: `testorama doctor`
and the readiness probe (`GET /readyz`) already report
`migrations-behind-binary` drift, and a behind replica fails readyz,
exactly the mechanism a k8s rollout uses to keep it out of rotation.
Alert on the WARN line or `/readyz` instead.

## Before you upgrade

1. Take the [backup](database-storage.md#back-up) (stop, copy, start
   for SQLite; a database dump for Postgres).
2. Read the [changelog](https://github.com/burgdev/testorama/blob/main/CHANGELOG.md).
3. After the rollout: `curl /readyz` on one replica, and watch the
   boot banner (`db=… storage=… auth=…`) for surprises.

## Post-upgrade data repairs

One-off collapse commands live under `testorama admin repair` (dry-run
by default, `--apply` to write, idempotent; re-run to confirm clean).

### Collapse upload-multiplied runs

Re-uploading the same report into the same test run used to land every
file as a new version whenever the filenames differed between uploads
(a fresh zip or directory name per session), multiplying the run's
results into phantom retries. Uploads now deduplicate by content hash
within the run, so identical files report as `deduped` in the upload
response, changed content (a real retry) still lands.

Runs that already multiplied keep their phantom retries until you
collapse them:

```console
$ testorama admin repair upload-duplicates            # dry-run: what would collapse
$ testorama admin repair upload-duplicates --apply    # collapse, keep earliest per attempt
$ testorama admin repair upload-duplicates --apply    # re-run: clean, exit 0
```

The pass keeps the earliest result per content identity, hides the
rest (soft-hidden, `hidden_reason=upload-duplicate-repair`, reversible
like any result hide), and recomputes the run's counters and case
aggregates. Real attempts (a retry re-ran the test, so its timing or
status differs) never collapse. `--project <id>` scopes the pass;
`--json` gives the machine report.
