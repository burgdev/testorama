## Decisions

- Sections: settings (project defaults, pattern rules, case windows), defects +
  links, mutes, saved filters, plugin state. Excluded: api_keys, users, sessions,
  identities, audit_log, event_outbox, jobs (runtime), all raw/derived tables
  (rebuilt by ingest+reconcile).
- Writer: debounced job (jobs registry) subscribed to settings/triage/defect/mute
  mutation events; debounce 30s; writes state-v{n}.json + a latest pointer object.
  Explicit export CLI uses the same serializer (single source of truth).
- Restore documented path: fresh DB → migrate → re-ingest raw (or storage-scan
  reconcile) → `project import` snapshot → reconcile --repair. Import is
  idempotent upsert by stable IDs (defect ids, case names, filter names).
- Transformers: chain of vN→vN+1 functions run at import when
  snapshot.schema_version < current; unknown future version = hard error.
- Size guard: sections capped (filters 1k, defects 50k) with explicit truncation
  error — snapshot never silently incomplete.
