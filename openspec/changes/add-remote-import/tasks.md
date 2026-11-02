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
- [ ] 1.6 CLI: `testo upload <URL>` positional form alongside paths;
  `--format`, `--include-report`, auth headers via env
  (`TESTORAMA_IMPORT_HEADER_<name>` / `--header`); classification error
  envelope; help + docs (how-to/remote-import.md)
- [ ] 1.7 Report snapshot client path: stream location → zip → tus lane
  over threshold; verify artifact round-trip on a seeded run
- [ ] 1.8 Idempotency e2e: same URL twice → deduped counts, no duplicate
  rows

## 2. Server slice — API job, SSRF, credentials, snapshot

- [ ] 2.1 SSRF guard package: private-CIDR deny set, resolved-IP recheck
  (rebinding), same-host redirect policy, IPv6-mapped normalization;
  adversarial tests (rebinding sequence, redirect chains, mapped
  literals, DNS to private)
- [ ] 2.2 `imports` config: credentials (server-held), allow_private
  hosts (default false), size defaults; strict validation + schema
  regen; export round-trip
- [ ] 2.3 `POST …/remote-import` + job in the jobs registry (lease,
  restart-safe), SSE import.progress + final report; scope
  `imports:write`; audit rows; raw client secret values rejected
  (named-credential reference only)
- [ ] 2.4 Server snapshot path: staging write → blob store → run-level
  artifact `report_snapshot`; retention ladder class + quota accounting
  tests
- [ ] 2.5 OpenAPI + auth table + docs; demo recipe (publish a report via
  `python -m http.server`, import it, verify counts + snapshot)

## 3. Plugin hook (deferred until add-plugin-system lands)

- [ ] 3.1 Register the ImportFormat extension point in the plugin
  registry (same pattern as the transform hook); example plugin doc for
  an internal report style
- [ ] 3.2 Allure 3 published-report format: verify the shipped shape,
  add `allure3-report` to the registry if it differs from allure2
