# Design — storage analytics + retention

## Decisions (spec-review amendments baked in)

- **No second engines.** Usage = snapshots of the blobs ledger
  (00008) + quota gauges. Retention = the ops/retention.go ladder,
  extended with a pin rung. The sweep reuses the deletion machinery's
  purge path (tombstones included) — never a parallel deleter.
- **Pin semantics**: a pin on a run exempts it from purge_after/keep
  sweeps; it does NOT change visibility, does not resurrect, and does
  not bypass tombstones. Pinned bytes count toward quota.
- **Override direction**: project overrides may only SHORTEN retention
  relative to the org default (a project may keep less, never more).
  Enforced by Ladder.Validate on both write paths.
- **Migration**: 00030 = `usage_snapshots` (project_id, org_id
  nullable-pending-add-orgs-tenancy, bucket_day, blob_bytes, db_bytes,
  result_rows, attachment_count) + the pin column on testruns (or the
  pin as a run property — chosen at implementation: a BOOLEAN column
  `pinned` for index-friendly sweeps; properties are display-tier).
  Coordinate numbering with add-orgs-tenancy (this change takes 00030;
  orgs takes 00031+).
- **Sweep ordering**: retention sweep → quota evaluation → ingest
  admission. "Quota unreachable" = over quota AND all over-quota bytes
  are pinned → ingest refuses with quota-unreachable (not silent).
- **Mass-deletion guards**: org-level keep floor of 2 runs; any
  projected sweep deleting >50% of an org's runs requires an explicit
  confirm token in the dry-run response.

## Open dependencies

- Compare/history/gate "run purged" scenarios: RESOLVED — C3/L2 landed,
  and the follow-up pass delivered the surfaces (run_purge_tombstones
  migration 00032; compare 404 run-purged; history page.state=purged;
  gate baselines skip with a purged-naming reason).
- add-orgs-tenancy backfills org_id into usage_snapshots when it lands
  (its migration coordinates with this one).
