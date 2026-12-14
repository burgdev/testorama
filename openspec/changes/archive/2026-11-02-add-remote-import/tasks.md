# Tasks

## 1. Client slice — formats, fetch, CLI

- [x] 1.1 `internal/units`: ParseBytes (b/kb/mb/gb/tb, IEC 1024, bare
  number = MB, clean error text); unit tests incl. case/whitespace forms
- [x] 1.2 `internal/importfmt`: Location/Fetcher (archive transport with
  stream unzip + path rewrite; HTTP listing transport with best-effort
  HTML parse for apache/nginx/GH-Pages + `manifest.json` fallback);
  per-request timeouts and byte caps; probing returns what-was-tried
- [x] 1.3 `allure-results` format: raw dir/archive → existing
  ParseAllure2Result; fixture tests (dir, zip, tar.gz)
- [x] 1.4 `allure2-report` format: data/test-cases → model.Result
  (steps, params, labels, statusDetails, retries by historyId),
  data/attachments bytes, widgets executor/environment/summary → testrun
  props + timing; fidelity tests against a handcrafted shape-true report
  fixture (real format: source-named + uid-named case files, retries
  block, executors array, environment items, summary widget); missing
  fields stay missing — no synthesis
- [x] 1.5 Attachment gate: skip + record (skipped_attachments with
  name/size/limit), never fatal (gate lives in `internal/importfmt` +
  `internal/units`; the `--max-attachment` CLI flag and API mirror field
  land with 1.6 / 2.2–2.3)
- [x] 1.6 CLI: `testo upload <URL>` positional form alongside paths;
  `--import-format` (NOTE: the spec said `--format` — that flag is
  already the output format text|json, so the import format keeps the
  distinct name), `--include-report`, auth headers via env
  (`TESTORAMA_IMPORT_HEADER_<NAME>` / `--header`); classification error
  envelope; help + docs (how-to/remote-import.md)
- [x] 1.7 Report snapshot client path: stream location → zip → the
  remote-import snapshot lane (`POST …/remote-import/snapshot`; the tus
  lane is result-scoped by contract — an upload no result references is
  rejected, so a run-level zip cannot ride it); verify artifact
  round-trip on a seeded run
- [x] 1.8 Idempotency e2e: same URL twice → deduped counts, no duplicate
  rows (TestRemoteImportJobE2E)

## 2. Server slice — API job, SSRF, credentials, snapshot

- [x] 2.1 SSRF guard package: private-CIDR deny set, resolved-IP recheck
  (rebinding), same-host redirect policy, IPv6-mapped normalization;
  adversarial tests (rebinding sequence, redirect chains, mapped
  literals, DNS to private) — landed with slice 1 (internal/netguard,
  commit b3f4ddb); server-level default-deny pinned by
  TestRemoteImportSSRFDefaultDeny (refusal envelope + zero connections)
- [x] 2.2 `imports` config: `[imports]` in testorama.toml (caps +
  allow_private_hosts, credential-shaped keys refused with an
  imports.yaml pointer) + imports.yaml in the config dir (named
  credentials bearer/header, hot allow_private_hosts); strict
  validation; schema regen (ALPHA policy: config.v1.json +
  config.latest.json only — no minor floats)
- [x] 2.3 `POST …/remote-import` + job in the jobs registry (lease,
  restart-safe: durable jobs-table row answers status after a restart,
  interrupted runs report and re-POST dedupes), SSE import.progress +
  final report; GET status route; scope `imports:write`; audit rows;
  raw client secret values rejected (named-credential reference only)
- [x] 2.4 Server snapshot path: staging write → blob store → run-level
  artifact `report_snapshot` (upload_files ownership + property link,
  the add-ui-refactor D0 seam; raw-ladder GC-able). NOTE: the blob-sweep
  mark set draws from attachments rows only — a snapshot blob past the
  sweep grace window with no attachment ref can be swept while its
  upload_files row survives (stale-link error state, handled): the
  artifact-class GC marking belongs to the ops lane that owns gc.go
  (flagged in the slice-2 handoff). Static-host snapshots zip exactly
  what the import fetched (importfmt.Recorder — new additive file).
- [x] 2.5 OpenAPI + auth table + docs; demo recipe (publish a report via
  `python -m http.server`, import it, verify counts + snapshot —
  how-to/remote-import.md)
- [x] 2.6 Review fixes (fresh-context review, FIX FIRST verdict):
  URL userinfo refused at validation (url-credentials-refused — never
  fetched, never persisted); recursive secret-key scan + strict body
  decode (DisallowUnknownFields, pointed envelopes); `finish` body flag
  defaulting true (report import = complete snapshot, finish_reason
  implicit-batch; explicit false opts out) + docs; job status route
  bound to the owning project/run (404 on mismatch, live + durable via
  the accepted audit row); failed imports answer `error` from the
  pruned audit fallback (never done); snapshot version race retried on
  the unique index (no 500 on concurrent same-run uploads); over-cap
  snapshot aborts the pipe (no stranded zipping goroutine)

## 3. Plugin hook (deferred until add-plugin-system lands)

- [ ] 3.1 Register the ImportFormat extension point in the plugin  <!-- deferred: landed via add-import-formats (allure3-report proven) / followups -->
  registry (same pattern as the transform hook); example plugin doc for
  an internal report style
- [ ] 3.2 Allure 3 published-report format: verify the shipped shape,  <!-- deferred: landed via add-import-formats (allure3-report proven) / followups -->
  add `allure3-report` to the registry if it differs from allure2
