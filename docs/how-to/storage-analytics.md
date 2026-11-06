# Watch storage usage and steer retention

Testorama keeps a ledger of every stored byte and a retention ladder
that removes data tier by tier. This guide covers the analytics
surfaces that show **what is using space** (per org and per project),
the **retention ladder** and its **pin rung** for runs you must keep
forever, the **sweep and its mass-deletion guard**, and the explicit
**"run purged" state** that compare, history and gate baselines answer
when retention has removed the data they would have shown.

## The storage view

The web UI's **Storage** view (also `:storage` in the TUI) renders the
same payload as the admin API:

```
GET /api/v1/admin/usage?scope=org            # the whole org
GET /api/v1/admin/usage?scope=project&project=<id>
GET /api/v1/admin/usage?days=30              # trend length (default 14)
```

The read carries the `usage:read` admin scope and every read is
audited (`usage.read`). Two label laws are baked into the payload and
the UI:

- **Per-project blob bytes are not additive.** Blobs are
  content-addressed and deduplicated: two projects sharing one
  attachment each count it fully, and the org total is the *union* of
  distinct hashes — never the sum of the project rows
  (`blob_bytes_additive: false` rides every response).
- **Per-project DB bytes are estimates.** The org total is measured
  (`page_count * page_size` on SQLite, `pg_total_relation_size` on
  Postgres); a project's share is row-proportional and labeled as an
  estimate (`db_bytes_estimate: true`).

The payload also carries quota state (including
`quota_unreachable` — over quota with only pinned/kept data
remaining), the effective retention ladder per scope (with an
`override` flag for project overrides), the daily usage trend from the
`usage_snapshots` series, and a labeled **next-sweep estimate** from
the GC window anchor.

## The retention ladder

Retention removes data outer layer first; aggregates (run counters,
metric history, case aggregates) live forever:

| Layer | Default TTL | Env knob |
|---|---|---|
| Large attachment blobs (> `large_size_mb`) | 7 d | `TESTORAMA_RETENTION_ATTACHMENTS_LARGE_DAYS` |
| All attachment blobs | 30 d | `TESTORAMA_RETENTION_ATTACHMENTS_DAYS` |
| Raw of passed/skipped results | 14 d | `TESTORAMA_RETENTION_RAW_PASSED_DAYS` |
| Raw of failed/broken/unknown results | 180 d | `TESTORAMA_RETENTION_RAW_FAILED_DAYS` |
| Result rows | raw TTL + 30 d grace | `TESTORAMA_RETENTION_RESULT_GRACE_DAYS` |
| Test run rows | 365 d | `TESTORAMA_RETENTION_TESTRUN_DAYS` |

Attachment-pattern rules (`keep: true` / `purge_after: <days>` on name
globs) can only **shorten** the attachments tier — a `purge_after`
beyond the ladder floor refuses at load. Per-project ladders (the
config dir's retention plane) obey the same law: an override may keep
**less**, never more; a stale longer override clamps back to the org
default with a loud warning.

### Pin a run

The pin rung exempts one run from the TTL sweep and the quota tiers:

```
POST /api/v1/projects/{p}/testruns/{id}/pin    {"reason": "release evidence"}
POST /api/v1/projects/{p}/testruns/{id}/unpin
```

Pin semantics are strict: a pin **never** un-hides (a hidden pinned run
stays hidden), **never** resurrects purged data, and pinned bytes
**still count** toward quota — pin what you must keep, not what you
want to hide from the bill. The exemption is **TTL-only**: a run hidden
with DELETE intent is pin-blind — the delete lane completes after its
grace window regardless of the pin (a pin protects against time, not
against a human's delete). Both actions are audited and need
`testruns:write` (the close lane, not the hide bundle).

## The sweep and the mass-deletion guard

The GC job runs the ladder (sweep **before** quota evaluation), on the
server's schedule or as a one-shot for central scheduling:

```
testo admin job run gc --dry-run    # same code path, mutates nothing
testo admin job run gc              # enforcing run
```

Two guards protect bulk data:

- **Org keep-floor**: the sweep never takes the 2 newest non-live runs
  of the org (live runs are already exempt and never consume floor
  slots; hidden runs count — hidden ≠ retained).
- **>50% mass-deletion guard**: any sweep projected to delete more
  than half of the org's runs *refuses* and reports the projection
  (`mass_deletion: true`, `runs_projected`) plus a `confirm_token`
  bound to that exact projected run set.

Confirm the deliberate mass deletion by passing the token back — the
CLI flag (the ergonomic) or the one-shot env:

```
testo admin job run gc --confirm <token>     # wins over the env
TESTORAMA_GC_CONFIRM=<token> testo admin job run gc
```

A changed world (new runs, a different projection) invalidates the
token and the guard refuses again; re-run `--dry-run` for a fresh one.

## The "run purged" state

Retention is allowed to remove data that later surfaces would want to
show. Those surfaces answer an explicit state named **`purged`** —
never a 500, never a silently-empty listing, and never a generic 404
that reads as "never existed":

- **Compare** (`GET .../testruns/{run}/compare?base=X`): when the base
  run was purged, the API answers `404` with code `run-purged` and
  guidance (pick another base, or pin runs long-term). A truly unknown
  id keeps the generic miss.
- **Case history** (`GET .../testcases/{case}/results`): when every
  attempt of the case died with its runs, the (still-200) listing
  carries `page.state = "purged"` instead of an unexplained zero. A
  surviving hidden run is *not* purged — the state stays silent for
  view-shaped emptiness.
- **Gate baselines**: a `metricMaxDeltaPercent` rule whose previous-run
  baseline carrier was purged skips with the reason "the previous run
  carrying metric … was purged" — never the misleading "a first run
  cannot regress".

The evidence is the **run-purge tombstone** the sweep writes in the
same transaction that deletes the run row (plus, for history, the case
aggregate row proving attempts existed). Purged layers are gone for
good: re-importing the same `external_ref` creates a *new* run — a
re-import can never resurrect the old one.

## Quota interplay

The sweep runs before quota evaluation, so quota decisions see a
freshly-swept world. When the org is over quota and everything over
the line is pinned (or floor-shielded), the usage view and quota
surfaces answer `quota_unreachable` — a defined state with a clear
error at ingest, never a hang. Free the quota by unpinning what you no
longer need, or raising the ceiling; the retention ladder cannot help
with pinned bytes (they count by design).
