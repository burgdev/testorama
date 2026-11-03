# tasks

## 1. Schema & storage

- [x] 1.1 goose migrations: projects, launches, launch_properties, test_results, test_cases,
      users/sessions/identities (schema-only, spec 08 ownership: THIS change),
      test_labels, attachments, run-file registry, event_outbox, defects/triage/mutes tables
      (spec 09 schema), plugin state tables
- [x] 1.2 storage pkg: fs + s3 backends, put-if-absent, atomic tmp+rename, /files/{ref} stub
- [x] 1.3 serialized writer wrapper (WAL, busy_timeout, max-open-conns=1 for writes)

## 2. Ingest

- [x] 2.1 allure2 parser (labels/parameters/steps/attachments/executor/env.properties) with
      PoC hardening + normalizer version recording
- [x] 2.2 JUnit parser (dialect tolerance, flaky mapping, properties → launch properties)
- [x] 2.3 upload APIs: launch create/resolve (external_ref normative), batch zip/multipart,
      per-result POST, finish endpoint, implicit batch finish, quarantine path
- [x] 2.4 case resolution (stable key chain), counters, flaky flags, event_outbox writes
- [x] 2.5 transform-pipeline no-op hook interface + chain recording

## 3. Ops paths

- [ ] 3.1 state snapshots (nightly + manual), rebuild command with rebuild.report  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      — deferred to add-storage-ops per this change's storage delta ("full
      GC/rebuild/snapshots land in add-storage-ops"); ids are already
      deterministic (launch/case/result derive from content) so rebuild parity
      will hold when it lands
- [ ] 3.2 mark-and-sweep GC + disk cap alarm + manual delete  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      — disk-cap alarm (507 + storage.disk_alarm event + /health state) and
      manual per-launch storage delete SHIPPED here; mark-and-sweep GC is
      normatively deferred to add-storage-ops (spec delta "Disk hygiene floor")

## 4. Tests & commit

- [x] 4.1 Integration tests: real uploads of PoC-shaped allure dirs (idempotency, re-upload
      versioning, quarantine), Postgres via testcontainers parity run (incl. concurrent
      first-sighting race), rebuild golden test (deferred with 3.1 to add-storage-ops);
      S3 backend conformance via MinIO testcontainer (skips with a clear note where the
      image is not pullable — compile-time interface conformance always runs)
- [x] 4.2 Dual review (opus + second fresh reviewer), fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
