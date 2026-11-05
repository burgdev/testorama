# Spec 06 — Reports

Status: draft v1 · Depends on: 01, 02, 03 · Feeds: 07 (render hooks)

## Scope

Allure report integration in its three modes: link-only, artifact, dynamic (vendored shell);
server-side history synthesis; serving & deep links; branding; renderer hooks. We never write
a report viewer (architecture §2).

## Modes (per project: `report.mode: link | embedded`)

**Default (fix-link-mode-default):** when the testrun carries ingested
results the mode is **embedded** — the composed view renders and the
executor's `report.url` (if any) rides as a quiet **External report**
chip in the header. Link mode applies only when there are NO results
and a url exists (the `--include-report`-only path), or when
`report.mode=link` is set explicitly.

**Reorientation (user decision, 2026-10-31):** Testorama does NOT build reports. The
integrated report view is the **Allure 3 Awesome UI vendored into our web app** — we ship the
pinned shell as static assets and **synthesize the data files it fetches** (widgets, tree,
test-cases, attachments, history) from storage/DB per testrun. Allure 2 could be embedded the
same way but is deprecated upstream — not supported; we re-vendor Awesome with every
Testorama release (results JSON spec is stable; the fetch contract is pinned per vendored
build). CI-step rendering and a renderer sidecar are REMOVED from scope; render hooks become
a future plugin concern only.

**Serving surface (normative):** `/r/{testrunId}/…` = report viewer mount (this spec);
`/files/{ref}` = raw blobs/attachments (spec 03). Cache semantics are the two-class
serving/caching policy: **attachments + raw blob serves** = content-addressed by
construction, `Cache-Control: private, immutable, max-age=31536000` + the content hash as
ETag (304 revalidation; `public` only via the `server.public_attachments` opt-in for
operator-fronted private CDNs); **synthesized data files** = validator always, lifecycle-
switched freshness — live runs `private, no-cache` (revalidate every fetch, 304s free),
finished runs `private, max-age=300` — with the ETag hashing counters, case-stats version,
policy, the properties digest and the vendored version; **shell** = immutable assets +
no-cache HTML (per-request nonce); **link** = not served by us at all.

### link (PoC mode, forever)

Test run carries `report_url` plus **named links** (`testrun.links`: label + URL list — an
Allure build, a Playwright/pytest-html report, a video bundle, a Jira ticket, anything a
user wants one click away). Links are **opaque user input**: any http(s) URL, any format,
never fetched/parsed/validated by Testorama (optional dead-link HEAD check stays off by
default). External links are rendered as links (noopener), **never iframed** — only our own
vendored viewer and plugin mounts get embedded. A user artifact can alternatively be
**uploaded as a test run attachment** — zips/HTML land in storage and ride the ENTIRE
attachment machinery: content-addressed dedup, compression skip-list (zips are already
deflate-compressed), the retention ladder (a 500 MB report zip hits `attachments.large`),
and per-project pattern rules (e.g. `report-*.zip purge_after: 7d` or `keep`). There is NO
separate report cleaner — one retention system for everything. Security note: user-supplied
HTML is **never rendered inline from our origin** (XSS) — the disposition allowlist serves
it as a download; viewable reports belong to `link` mode or the embedded viewer. Browsing
extracted zip reports in-app is a possible future lane (sandboxed origin/CSP required),
deliberately not in v1. Zero coupling — this is how
Allure 2 reports and any non-Allure artifact stay first-class.

### embedded (default for integrated setups)

The vendored Awesome shell is served at `/testruns/{testrunId}/` (static, immutable
per vendored version) and mounted inside our web UI (iframe; route
`test run → Report` tab). Its data files are **synthesized per test run by the backend**:

* `widgets/…` + tree + test-case JSONs from the DB (counters, aggregates, labels, steps from
  raw when present) — including **synthesized history** per the project's policy below, so
  trends work cross-branch/baseline/merged without any CI-side history juggling.
* Attachments served by ref from storage (decompress-on-get); missing/pruned → explicit
  placeholder objects, never fabricated.
* Caching: ETag from (test run counters + case stats hash + history policy + the run's
  properties digest + vendored version); the Cache-Control directive switches on the
  lifecycle (live = `private, no-cache`, finished = `private, max-age=300`) — the ETag
  always rides so revalidation is a free 304, and any `testrun_properties` edit moves the
  stamp immediately (no restart-window staleness). Live test runs re-synthesize on
  demand (data comes straight from the DB — no report build to invalidate).
* Guardrails (unchanged from the former dynamic mode): **pin & vendor** one Awesome build per
  Testorama release; **golden contract test** records every fetch of that exact build
  (headless fixture run) and asserts the synthesizer covers the set; per-test run fallback to a
  clear "report unavailable" view if synthesis misses; branding via Awesome's own options
  (logo/theme/reportName) applied at synthesis time.
* Allure 2: NOT embedded (deprecated upstream). v2-generated static reports remain usable via
  `link` mode like any external report.

## History synthesis (the sanctioned input — works in ALL modes)

Before/at render: build `history.json` (allure2) or JSONL (allure3, `historyPath`) from DB
aggregates, per the project's history policy:

* `branch` — matches the test run's branch only (CI-parity),
* `baseline` — baseline branches list (per project) merged in,
* `all` / merged-shard — across branches or across matrix shards of one logical run
  (`parent_testrun_id`), for the "one report for the whole pipeline" case.

Aggregates provide: per-case last N statuses, duration trend, flaky info, retry history —
the exact fields the history files carry; anything missing is omitted, never fabricated.
Reports are **derived cache**: not byte-reproducible across renderer re-vendoring or
normalizer upgrades (03 drift rules); synthesized history reflects aggregates at render time.

## Renderer hooks (plugins, → 07)

* `allure3_renderer_plugins`: per-project list of npm packages (private registry OK) the
  renderer installs before `allure generate` — the sanctioned way to *add content* into
  generated reports (extra widgets, custom data).
* `postprocess_report(test run, report_manifest)`: after render, before storage — e.g. inject
  company analytics, strip env details, sign the report dir.
* **Execution locus (normative):** hooks run wherever rendering runs. Sidecar path: the host
  invokes hooks (07). CI path: `testorama upload` fetches the project's registered hook
  config (renderer plugin list + postprocess endpoints) and invokes postprocess itself over
  HTTP; unreachable from the CI network → hook skipped, flagged `hooks_skipped` in report
  metadata + test run event. npm renderer plugins install identically in both paths.

## API

```text
GET  /r/{testrunId}/…            serve report (artifact) or synthesized data (dynamic)
GET  /api/v1/projects/{p}/testruns/{l}/report   {mode, ref, rendered_at, renderer_version,
                                                 history_policy, synthesis_ok}
POST /api/v1/projects/{p}/testruns/{l}/report/render   force re-render (admin)
```

## Failure modes

| Failure | Behavior |
|---|---|
| Vendored shell upgrade breaks synthesis | Golden test blocks release; runtime gap → artifact fallback |
| Renderer sidecar down | Test run finishes fine; report status `pending`; retried by sidecar queue |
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
   test run — trivial, v1.
3. Per-environment reports (same test run, filter by property, e.g. per-device)? That's a
   synthesized-data query in dynamic mode; artifact mode = render with filter flag — v1.x.
