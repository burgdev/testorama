# Import from a URL

CI publishes Allure artifacts over HTTP (a zip, a directory listing,
a generated report) and Testorama takes the results straight from the
URL: no client install, no shared filesystem, no re-download step in
your job. Two paths, same formats:

| | `testo upload <URL>` (client) | `POST …/remote-import` (server job) |
| --- | --- | --- |
| Who fetches | the machine running `testo` | the Testorama server |
| Private CI network | yes (it fetches locally) | only with `allow_private_hosts` |
| Progress | stderr / JSON events | SSE frames + status route |
| Report snapshot | uploaded after the batch | stored by the job |

Accepted source shapes (classified automatically, `--import-format`
to skip sniffing): an archive (`zip`/`tar.gz` with `allure-results`),
an HTTP directory listing (autoindex, or a `manifest.json`), a
published **Allure 2 report** or **Allure 3 report** site, and JUnit
XML trees or a lone XML document. Unrecognized locations fail with a clear error
naming every URL probed and format tried.

## Client-side import

```console
$ testo upload --api-url http://testorama:8080 --project acme \
    --testrun-ref "ci#42" https://ci.example.test/artifacts/42/allure-report \
    --include-report
```

With a ref, `testo` classifies and streams the source **locally** in
bounded batches through the normal upload path: a multi-GB report
never buffers whole, and on a range-serving host a zip is fetched
member-by-member through `Range` requests. An interrupted re-run
skips completed files (a per-source resume journal); a re-run of a
fully-landed source no-ops through an explicit finish. A successful
`testo upload <URL>` always leaves the ref's run existing and
finished.

Without `--testrun-ref`, the client takes the **server-assigned
mode**: the server fetches (the job below), the CLI polls the job,
prints the resolved ref back, and later steps reuse it. Useful flags:
`--max-attachment 512kb` (oversized attachments are skipped and
recorded, never fatal), `--max-files` / `--max-total` (over-cap
sources are refused before any body is fetched, with the projection),
`--header "NAME: VALUE"` for private artifact hosts,
`--allow-private-hosts` (the local fetch may reach private
destinations; needs a ref).

`--include-report` zips what was fetched and attaches it as the run's
report snapshot: the run's report URL then serves the original
report as-is.

## Server-side import

```sh
curl -X POST "$API/api/v1/projects/acme/remote-import" \
  -H "Authorization: Bearer $KEY" \
  -d '{"url": "https://ci.example.test/artifacts/42/allure-report"}'
# 202 → {"jobId": "…", "statusUrl": "…/remote-import/<id>"}
```

The import runs as a restart-safe job: the run appears and grows live
in the UI during the import, progress streams over SSE as
`import.progress` frames, and the job status route carries phases and
counters for pollers. Server-side fetches refuse private destinations
by default (loopback, RFC1918, cloud metadata; DNS re-checked at dial
time). Opt in per deployment (`[imports] allow_private_hosts` in
`testorama.toml`); private hosts needing auth get a **named
credential** in `config/imports.yaml`, referenced by name (secrets
never cross the API).

The run identity resolves in tiers: an explicit `ref`
(resolve-or-create), the report's executor context
(`buildName`+`buildOrder` → `job#buildOrder`), or a server-assigned
`UP-<8hex>` hashed from the normalized URL (same URL → same run).
Two guards for CI reality: a `buildName` already ending in
`#<buildOrder>` is never re-appended (`#667#667`), and
`[imports] ref_salt_url = true` splits branch jobs that share one
buildName by salting the derived ref with the URL. A URL import is a
complete snapshot, so the job finishes the run unless you pass
`"finish": false`.

## Recurring imports (schedules)

A **schedule** re-imports a URL on its own cadence, no cron daemon:
nightly re-imports of a published report, periodic syncs. Every fire
enqueues the same remote-import job (a schedule only decides when);
the scheduler is lease-based, so two servers against one database
never double-fire.

```sh
curl -X POST "$API/api/v1/projects/payments/schedules" \
  -H "Authorization: Bearer $TOKEN" -d '{
    "name": "nightly-report",
    "every": "24h",
    "anchor": "02:00",
    "action": {"type": "import",
               "url": "https://ci.example.test/artifacts/payments/last/"}
  }'
```

The cadence is 5-field cron (local time), `every` (first fire one
interval after create), or `every` plus an `anchor` slot (the
maintenance-window shape). Enabling recomputes the next slot from now:
no catch-up for the disabled span. A slow import blocks its schedule's
next slot, never piles up. Consecutive failures alert through the
`schedule.failed` event (default threshold 3) exactly like any other
notification event; a slot missed while the server was down follows
the deployment policy (`skip`, the default, or `run-once`: one fire
after boot, never a replay stampede).

A stable URL with re-published content converges every fire onto one
growing run (the same assigned ref). Set a per-build ref (or publish
per-build URLs) when each fire should be its own run.
