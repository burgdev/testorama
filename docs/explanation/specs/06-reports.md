# Spec 06 — Reports

Status: draft v1 · Depends on: 01, 02, 03 · Feeds: 07 (render hooks)

## Scope

Allure report integration in its three modes: link-only, artifact, dynamic (vendored shell);
server-side history synthesis; serving & deep links; branding; renderer hooks. We never write
a report viewer (architecture §2).

## Modes (per project: `report.mode: link | artifact | dynamic`)

**Serving surface (normative):** `/r/{launchId}/…` = report viewer mount (this spec);
`/files/{ref}` = raw blobs/attachments (spec 03). Cache semantics per mode: **artifact** =
`Cache-Control: immutable` + content-hash ETag (byte-identical until re-render); **dynamic** =
shell immutable, synthesized data files `no-store` with ETag from launch counters-hash;
**link** = not served by us at all.

### link (PoC mode, forever)

Launch carries `report_url` to an externally published report (Jenkins, file server, qameta
Report Storage). testorama links out; optionally indexes nothing extra. Zero coupling.

### artifact (default for integrated setups)

A rendered report is a launch artifact, produced by either:

* **CI build step** — the job runs `testorama publish` which (a) uploads results, (b)
  optionally runs the renderer (`allure` CLI, pinned version from config) with our synthesized
  history, (c) uploads the report dir to storage `…/report/`.
* **Renderer sidecar** (optional small Node image, per-project enable) — consumes results from
  storage at launch finish, renders, writes back. For teams that don't want render-in-CI.

Serving: `GET /r/{launchId}/…` immutable, cache headers, deep links `#testresult/{uid}` /
`#testcase/{id}` resolved via the stored report's history file (PoC `report_uid_map`,
server-side now). Report files = derived cache (03): deletable, re-renderable.

### dynamic (opt-in, vendored shell — architecture §2.4)

Prebuilt **vendored Awesome shell** (semver-pinned, shipped with testorama) served by the
backend; the data files it fetches (`widgets/…/tree.json`, test-case files, attachments;
singleFile inlines them) are **synthesized per request from storage/DB**, enabling:

* live report during a run (data files regenerate on demand while viewers watch),
* cross-branch / merged-shard history injected into trend + history widgets,
* baseline comparisons that a per-branch CI report cannot show.

Guardrails (what makes this shippable despite the internal contract):

1. **Freeze = version**: the shell changes only when testorama re-vendors, deliberately.
2. **Golden contract test**: per re-vendor, headless-run the build against a fixture, record
   every network fetch (file list + shapes); the synthesizer must cover the recorded set.
   The recording *is* the contract, versioned with the shell.
3. **Per-launch fallback**: synthesis gap → serve the artifact-mode report (or link) instead,
   with a UI notice; never a broken report.
4. **Branding without forking**: renderer options `logo`, `theme` (light/dark/auto),
   `reportName`, `reportLanguage` (first-class Awesome options) set per project at render /
   synthesis time. Extra tabs = a small owned patch set on the vendored build (iframe slot for
   plugin-provided tabs), maintained as a vendor branch — escape hatch, default off.

## History synthesis (the sanctioned input — works in ALL modes)

Before/at render: build `history.json` (allure2) or JSONL (allure3, `historyPath`) from DB
aggregates, per the project's history policy:

* `branch` — matches the launch's branch only (CI-parity),
* `baseline` — baseline branches list (per project) merged in,
* `all` / merged-shard — across branches or across matrix shards of one logical run
  (`parent_launch_id`), for the "one report for the whole pipeline" case.

Aggregates provide: per-case last N statuses, duration trend, flaky info, retry history —
the exact fields the history files carry; anything missing is omitted, never fabricated.
Reports are **derived cache**: not byte-reproducible across renderer re-vendoring or
normalizer upgrades (03 drift rules); synthesized history reflects aggregates at render time.

## Renderer hooks (plugins, → 07)

* `allure3_renderer_plugins`: per-project list of npm packages (private registry OK) the
  renderer installs before `allure generate` — the sanctioned way to *add content* into
  generated reports (extra widgets, custom data).
* `postprocess_report(launch, report_manifest)`: after render, before storage — e.g. inject
  company analytics, strip env details, sign the report dir.
* **Execution locus (normative):** hooks run wherever rendering runs. Sidecar path: the host
  invokes hooks (07). CI path: `testorama publish` fetches the project's registered hook
  config (renderer plugin list + postprocess endpoints) and invokes postprocess itself over
  HTTP; unreachable from the CI network → hook skipped, flagged `hooks_skipped` in report
  metadata + launch event. npm renderer plugins install identically in both paths.

## API

```text
GET  /r/{launchId}/…            serve report (artifact) or synthesized data (dynamic)
GET  /api/v1/projects/{p}/launches/{l}/report   {mode, ref, rendered_at, renderer_version,
                                                 history_policy, synthesis_ok}
POST /api/v1/projects/{p}/launches/{l}/report/render   force re-render (admin)
```

## Failure modes

| Failure | Behavior |
|---|---|
| Vendored shell upgrade breaks synthesis | Golden test blocks release; runtime gap → artifact fallback |
| Renderer sidecar down | Launch finishes fine; report status `pending`; retried by sidecar queue |
| History synthesis partially missing (old raw pruned) | Render with what exists; `synthesis_ok: partial` flag |
| External report URL dies (link mode) | Dead-link badge — HEAD check `link_check` **default off** (v1.x) |
| Report dir huge (attachments inlined) | Cap inline size; attachments served by ref from storage |

## Security notes

Report serving is read-scoped to the project. Synthesized JSON never includes properties
marked `secret-ish` (none by model — properties are env data; still filtered by visibility
policy 08). Uploaded report dirs (link/artifact from CI) are sanitized like any upload (02).
Renderer runs pinned versions (no latest); sidecar has storage-scoped credentials only.

## Open questions

1. Report retention vs. raw retention independently configurable? (03 defaults say yes.)
2. Export report as single-file (`singleFile`) for email/archive? Renderer option, expose per
   launch — trivial, v1.
3. Per-environment reports (same launch, filter by property, e.g. per-device)? That's a
   synthesized-data query in dynamic mode; artifact mode = render with filter flag — v1.x.
