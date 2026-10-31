## 1. Schema & storage

- [ ] 1.1 goose migrations: projects, launches, launch_properties, test_results, test_cases,
      users/sessions/identities (schema-only, spec 08 ownership: THIS change),
      test_labels, attachments, run-file registry, event_outbox, defects/triage/mutes tables
      (spec 09 schema), plugin state tables
- [ ] 1.2 storage pkg: fs + s3 backends, put-if-absent, atomic tmp+rename, /files/{ref} stub
- [ ] 1.3 serialized writer wrapper (WAL, busy_timeout, max-open-conns=1 for writes)

## 2. Ingest

- [ ] 2.1 allure2 parser (labels/parameters/steps/attachments/executor/env.properties) with
      PoC hardening + normalizer version recording
- [ ] 2.2 JUnit parser (dialect tolerance, flaky mapping, properties → launch properties)
- [ ] 2.3 upload APIs: launch create/resolve (external_ref normative), batch zip/multipart,
      per-result POST, finish endpoint, implicit batch finish, quarantine path
- [ ] 2.4 case resolution (stable key chain), counters, flaky flags, event_outbox writes
- [ ] 2.5 transform-pipeline no-op hook interface + chain recording

## 3. Ops paths

- [ ] 3.1 state snapshots (nightly + manual), rebuild command with rebuild.report
- [ ] 3.2 mark-and-sweep GC + disk cap alarm + manual delete

## 4. Tests & commit

- [ ] 4.1 Integration tests: real uploads of PoC-shaped allure dirs (idempotency, re-upload
      versioning, quarantine), Postgres via testcontainers parity run, rebuild golden test
- [ ] 4.2 Dual review (opus + second fresh reviewer), fix, commit
