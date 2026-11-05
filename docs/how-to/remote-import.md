# Import from a URL

The fourth ingest path (openspec `add-remote-import`): CI **publishes**
Allure artifacts over HTTP — a zip archive, a directory listing, or a
whole generated Allure 2 report — and Testorama takes the results
straight from the URL. No client install, no shared filesystem, no
re-download-and-re-push step in your job.

Two lanes, same formats:

| | `testo upload <URL>` (client) | `POST …/remote-import` (server job) |
|---|---|---|
| Who fetches | the machine running `testo` | the Testorama server |
| Works when CI network is private | yes — `testo` fetches locally (`--allow-private-hosts` makes the opt-in explicit) | only with `allow_private_hosts` | There is deliberately **no env-var form**: a sticky environment opt-in would erode the per-invocation say-so the flag exists to capture.
| Progress | stderr / JSON events | SSE `import.progress` + status route (the CLI's poll loop renders it as a live stderr line too — see below) |
| Report snapshot (`--include-report`) | uploaded after the batch | stored by the job |

## Source shapes

All formats classify automatically (add `--import-format` / `"format"` to
skip sniffing):

### Allure

- **Archive** — one `zip`/`tar.gz` containing `allure-results/…` (the
  common CI-artifact shape).
- **Directory listing** — an HTTP-indexed tree (Apache/nginx autoindex,
  GH-Pages with listings on); a `manifest.json` (`["file", …]`) is the
  escape hatch when listings are off.
- **Published Allure 2 report** — the browsable site itself:
  `data/test-cases/*.json` (per-test records with steps, parameters,
  labels), `data/attachments/*` (the actual bytes), `widgets/*`
  (executor, environment, summary). History depth beyond the report's
  own aggregates is absent, not synthesized.
- **Published Allure 3 report** — the `allure@3` CLI's tree (the same
  data shapes Testorama synthesizes for its embedded viewer):
  `data/test-results/*.json` (one flat record per attempt — retries
  included), `data/attachments/*` (content-hash-named bytes),
  `widgets/allure_environment.json`, and the shell `index.html`, whose
  options block carries the executor and run timing. On static hosts
  the report's own `test-results.json` index enumerates the results.
- **Raw Allure 3 results** — no separate format: the allure3 ecosystem
  writes allure2 result files (`*-result.json`, containers, executor,
  environment), which the **allure-results** importer above already
  covers (verified against the allure3 reader; its extra
  `*-globals.json` kind is ignored).

### JUnit

- **`junit`** — a directory, listing, or archive of JUnit XML reports,
  or one lone XML document: any `*.xml` whose root element is
  `testsuites`/`testsuite` (Maven Surefire/Failsafe, pytest, Jest,
  Cypress dialects; nested multi-module trees keep their relative
  paths). Files pass through byte-identical and are normalized by the
  same parser file-based JUnit uploads use; sibling `.xml` with other
  roots (`coverage.xml`, …) is ignored, not imported. A UTF-8 BOM
  before the XML declaration is tolerated everywhere a document is
  sniffed or parsed (editors and some CI toolchains emit one).

Unrecognized locations fail honestly — the error names every URL probed
and every format tried.

## Client lane: `testo upload <URL>`

```sh
testo upload --api-url http://testorama:8080 --project acme \
  --testrun-ref "ci#42" https://ci.example.test/artifacts/42/allure-report \
  --include-report            # also snapshot the report as a run artifact
```

**`--testrun-ref` is optional for URL sources** (add-remote-import-identity).
Omit it and the CLI takes the **server-assigned lane**: it enqueues the
project-scoped job (below) — the *server* fetches — and polls the job to
done, printing the resolved ref back:

```sh
testo upload --api-url http://testorama:8080 --project acme \
  https://ci.example.test/artifacts/42/allure-report
# … testrun l8f3… (shape-job#7) finished/failed — imported 4, deduped 0, quarantined 0
# Imported as ref shape-job#7 — reuse --testrun-ref shape-job#7 to add further imports to the same testrun.
```

(`--format json` answers one object: `jobId`, `externalRef`, `testrunId`,
`lifecycle`, `verdict`, `counts`.) The CLI polls the job with a gentle
backoff (500 ms → 2 s) and bounds the overall wait at `--job-timeout`
(default 30 m, `0` = no bound; env `TESTORAMA_IMPORT_JOB_TIMEOUT`) —
past the bound it exits naming the job id and how to re-check, while
the server job keeps running (re-running the same command converges on
the same run; Ctrl-C is the same: the job continues server-side). While
it polls, stderr renders the job's live phase and counters instead of
sitting silent until the job finishes — one in-place line on a TTY
(`import: ↓ 1,234/~5,000 files (12.3 MB)` while the walk runs, then the
terminal `imported 230, deduped 12, quarantined 0` from the outcome), one
sparse line per phase transition on a non-TTY (CI logs).
Three constraints on the ref-less lane:
`--header` and `TESTORAMA_IMPORT_HEADER_<NAME>` are client-held and
cannot ride it (secrets never cross the
API — pass `--testrun-ref` to keep the client-side streaming lane, or
use a named credential on the API job), `--allow-private-hosts` is
refused outright (it opts in the **local** fetch; the server fetches
here and its SSRF guard answers to server config, never a CLI flag —
pass `--testrun-ref`, or set `allow_private_hosts` server-side), and
`--title` applies only to
`--testrun-ref` runs (the derived run titles itself with its ref). For
`--results-dir` uploads the ref stays **required** — a directory has no
report context to derive an identity from.

With a ref, the client classifies and transforms the location **locally** (same
format registry as the server), then **streams the results in bounded
batches** through the normal batch upload lane — `?live=1` on every
batch but the last, whose POST carries the implicit finish — so a
multi-GB report never buffers whole and no single request exceeds the
server's `max_body_mb` (the >100 MB one-shot 413 class is gone). On a
range-serving host a zip is indexed through its central directory over
`Range` requests and fetched member-by-member — nothing stages; disk
stays bounded at one batch (the spooled batch directory is deleted the
moment its POST lands). No server-side fetch happens. Flags:

| flag | meaning |
|---|---|
| `--import-format F` | force `allure-results` \| `allure2-report` \| `allure3-report` \| `junit` (skip sniffing); env `TESTORAMA_IMPORT_FORMAT` |
| `--max-attachment 512kb` | attachment cap in human units (`b/kb/mb/gb`, bare number = MB). Oversized attachments are **skipped and recorded**, never fatal; env `TESTORAMA_IMPORT_MAX_ATTACHMENT` |
| `--max-files N` / `--max-total 8gb` | import caps: the preflight refuses an over-cap source **before any report body is fetched**, with the projected numbers. `--max-files` means two different defaults depending on lane — see below |
| `--batch-files 256` / `--batch-bytes 64mb` | streaming batch bounds (files / bytes per batch, human units). Keep `--batch-bytes` under the server's `max_body_mb` (default 100 MB) |
| `--resume` | keep the per-source resume journal (default true; `--resume=false` re-imports everything — server idempotency makes re-uploads harmless) |
| `--header "NAME: VALUE"` | request header for private artifact hosts (repeatable); env `TESTORAMA_IMPORT_HEADER_<NAME>` adds more |
| `--allow-private-hosts` | the local fetch may reach **private destinations** (LAN/intranet artifact servers) — the per-invocation equivalent of the server's `allow_private_hosts` config, applied where `testo` runs: the fetch rides the same SSRF netguard with private destinations permitted (same-host redirects, no scheme downgrade, proxy env ignored). Needs `--testrun-ref` — the ref-less lane refuses it (the server fetches there) |
| `--include-report` | zip the fetched location and attach it as the run's report snapshot — the run's report URL then serves the original report |

The URL lane posts batches through the batch upload lane only — the
tus routing threshold applies to `--results-dir` uploads (a URL batch
is bounded by `--batch-bytes`, so resumable per-file uploads are not
needed on this lane).

**Preflight line.** Before the first report body is fetched the CLI
prints what the transport knows — `source … (archive): 4,096 files,
1.2GiB` (exact numbers where the transport measures them, `~` where it
approximates, `unknown` where it cannot know) — and an over-cap source
refuses there, with the projection in the error.

**Zero-batch resume (the finish contract).** A re-run of a source whose
files all landed in a previous run (same ref, same spool) POSTs
nothing: the CLI resolves the ref's testrun and finishes it explicitly.
This is sound by the journal's invariant — `live=1` never rides a
final batch, so the run that landed the files finished with its own
last POST — and the explicit resolve+finish also covers a ref pointed
at a spool whose marks landed under a different one (the journal is
bound to source URL **and** ref; a new ref re-imports in full). The
contract: **a successful `testo upload <URL>` always leaves the ref's
run existing and finished.**

Exit codes match the dir form: `0` ok, `1` import/upload failure,
`2` server unreachable.

## Server lane: the API job

```sh
curl -X POST http://testorama:8080/api/v1/projects/acme/testruns/ci%2342/remote-import \
  -H "Authorization: Bearer $KEY" \
  -d '{"url": "https://ci.example.test/artifacts/42/allure-report", "include_report": true}'
# 202 → {"jobId": "…", "statusUrl": "…/remote-import/<id>"}
```

The `{testRun}` path segment is the run's **external ref**; the run must
exist. The import runs as a jobs-registry job (DB lease, restart-safe:
an interrupted import reports `interrupted` and a re-POST dedupes
idempotently). Progress rides the SSE stream as `import.progress` frames
on the `project.<id>` / `testRun.<id>` topics; the final frame carries
the report: imported/deduped counts, skipped attachments, warnings. Job
status: `GET …/remote-import/{id}` — bound to the owning project/run
(a wrong project or ref answers the same 404 as an unknown job id).

Phases: `fetch` → `preflight` (the sizing estimate below) → `classify`
→ `batch` (one frame per landed batch, with cumulative counts — the run
grows live in the UI during the import) → `import` (totals) → `finish` →
`snapshot` (when requested) → `done`. Failures surface as `phase:
failed` with the full error envelope. The fetch carries live `filesFetched`/`bytesFetched` counters (throttled — at
most one frame per 500 files or 2s, never one per file): on the SSE
stream as `fetch`-labeled `import.progress` frames; on the job status
route the same counters answer under the `import` phase (the fetch walk
and the emit loop are one phase server-side — a `fetch`-phase frame
with file counters never co-occurs there). The status route also carries the
`preflight` phase's size estimate once computed, so a poller sees
"discovered ~N / downloaded M" progress without subscribing to SSE at
all.

Body fields: `url`, `format`, `ref` (explicit identity override,
project-scoped route), `include_report`, `max_attachment_bytes`,
`max_files`, `credential`, `finish`. Unknown fields are a pointed 400 —
never a silent drop — and secret-shaped keys (`headers`, `token`,
`authorization`, `x-api-key`, …) are refused at **any** nesting depth.
URLs carrying user info (`user:pass@host`) are refused outright: Go's
HTTP client would send that as Basic auth on every fetch, and the URL
is persisted with the job (state, events, audit).

**`max_files` — a per-job override, not just a lower gate.**
`[imports] max_files` (default 10000) is the *deployment default* every
job inherits when the body carries no override. Unlike
`max_attachment_bytes` (a soft per-attachment skip gate, where a
request may only **lower** the deployment ceiling — the server owns
that cap), `max_files` governs a hard all-or-nothing refusal of the
*whole* import: a legitimate large source must not need a permanent
config change just to land once. A job's `max_files` therefore MAY
**raise** the effective cap for that job alone — bounded by a hard
ceiling (200000, importfmt's own generous fetch-cap default) that no
request can exceed, refused honestly (never silently clamped) when it
tries. `0` or absent means "use the deployment default." The CLI's
`testo upload <URL>` (no `--testrun-ref`) maps `--max-files N` onto
this field the same way; `--max-files 0` (its default) sends no
override at all.

**Finish semantics.** A URL import is a complete snapshot of the source,
so the job finishes the target run by default (`finish_reason:
implicit-batch`), exactly like a project-level batch upload. Pass
`"finish": false` to keep the run live — for pipelines that import
partial artifacts or several locations into one run and finish it
explicitly at CI step end (`POST …/testruns/{id}/finish`).

Scope: `imports:write` (mint a key for it — viewer keys cannot trigger
server-side fetches).

### Project-scoped identity (no run named)

The run-scoped route above requires an existing run. The
**project-scoped** route (add-remote-import-identity) needs neither —
`POST /api/v1/projects/{p}/remote-import` with the same body plus an
optional `ref` — and resolves the run identity **in tiers**, in order:

1. **Explicit `ref`** — resolve-or-create, exactly `--testrun-ref`
   semantics on the batch lane (a fresh ref provisions its run; a known
   ref converges on it).
2. **Executor-derived** — the report's executor context
   (`buildName`+`buildOrder` → `job#buildOrder`), read from the
   classified source *before* the stream starts: a results dir's
   `executor.json`, an Allure 2 report's `widgets/executor.json` |
   `widgets/executors.json`, an Allure 3 report's `index.html` options
   block. (The probe exists because those files ride a *late* batch in
   every report family — a report bigger than one batch would otherwise
   fall through to tier 3 before its executor ever lands.)
3. **Server-assigned** — `UP-<8hex>`, the first 8 hex of
   `sha256(normalized-url)`: same URL → same ref → same run, no caller
   action. `UP-` marks server-assigned provenance; it is a convention,
   not a reserved namespace (refs stay opaque strings).

**URL normalization** (the recorded decision, the hash input): scheme +
host lowercased; default ports (`:80`/`:443`) dropped, non-default kept;
path as-is (case-sensitive, never slash-folded — `/42/` and `/42` are
different artifacts); query re-encoded with sorted keys and values
(parameter order is not identity); fragment dropped.

**Probe cost, honestly.** The tier-2 probe makes its own one-to-three
bounded reads of the classified source (a results `executor.json`, the
`widgets/executor*.json` pair, or the allure3 shell `index.html`) before
the stream starts. Those fetches bypass the client lane's resume journal
and the preflight budget — the files are tiny, the re-fetch during the
import itself is cheap, and a source re-published between probe and
stream is harmless under idempotency (the landed executor merely rides
its batch). A merely *unavailable* executor source (5xx/timeout — not a
clean 404, which is genuine absence) gets one bounded retry; if it stays
unreadable the probe demotes to the assigned ref and **records the
demotion**: an `import.progress` frame with `"phase":"ref"`, the tier
that won and the unreadable paths, plus `probe_unavailable` in the job's
audit summary. That record matters because a healthy re-import would
then derive `job#buildOrder` and land a *second* run for the same source
— visible, debuggable, never silent.

```sh
curl -X POST http://testorama:8080/api/v1/projects/acme/remote-import \
  -H "Authorization: Bearer $KEY" \
  -d '{"url": "https://ci.example.test/artifacts/42/allure-report"}'
# 202 → {"jobId": "…", "statusUrl": "/api/v1/projects/acme/remote-import/<id>"}
#      ("ref" rides the 202 when given explicitly; otherwise it resolves during the job)
```

**The returned-ref contract**: the job status GET
(`GET /api/v1/projects/{p}/remote-import/{id}` — project-bound; the
run id is not knowable before the first batch resolves it) and the
final SSE `import.progress` done frame both carry `ref` explicitly,
resolved-or-assigned, alongside `testrunId`. While the serving process
owns the job in memory, the run-scoped status route serves it too once
the run resolved; after a restart only the project-scoped route answers
(the durable ownership record predates the run), and the run-scoped
route 404s. Re-importing the same URL (with or without a ref) converges
on one run — the ingest pipeline is idempotent — and the import finishes
the run (`implicit-batch`) unless `"finish": false`.

The assigned tier makes `testo upload <URL> --project P` work with zero
CI-side state: the first run prints the ref, later steps reuse it via
`--testrun-ref` (or just re-run the same URL — it converges).

### Ref collisions: `#order` doubling and branch splits

Two CI shapes break the naive `job#buildOrder` composition. Testorama
guards the first and offers a knob for the second.

**The `#667#667` doubling.** Some CI setups write the build number —
with its `#` — into the executor's `buildName` itself (`buildName:
"#667"`, `buildOrder: 667`; Jenkins pipelines commonly do this with
`currentBuild.displayName`). Composing `job#order` on top would append
the same order twice. The parser normalizes: when `buildName` already
ends with `#<buildOrder>` — or *is* the bare order — the ref is the
name unchanged (`#667`, `main #667`, `667`), never re-appended. A
trailing order that *differs* still composes (`main #666` + order 667 →
`main #666#667`) — the guard is exact, not a blind suffix strip.

**Branch splits: `ref_salt_url`.** The Allure-canonical `job#order` (TOML boot or the project-settings row - a config-dir overlay value is tracked but does not apply to this key.)
identity assumes the buildName identifies the *job*. When two branch
jobs of one pipeline share a bare buildName and buildOrder counts up per
branch (`buildName: "e2e", buildOrder: 667` on both `main` and
`release/1.8`, publishing at different artifact URLs), tier 2 collapses
them onto **one run** — their results interleave in a single timeline.
The opt-in split salts the executor-derived ref with the source URL:

```toml
# testorama.toml (boot) — global, default off
[imports]
ref_salt_url = true
```

With the knob on, a tier-2 ref becomes `<job>#<order>@<8hex>` — the
8hex is the same `sha256(normalized-url)` prefix the `UP-` assignment
mints, so the two branches (`e2e#667@4f2a91c3` vs `e2e#667@b73d0e15`)
land on two runs while re-imports of the *same* URL still converge.
Only the executor tier is salted: explicit refs and `UP-` assignments
pass through unchanged. A **per-project override** wins over the
global value — the project-settings key `imports.ref_salt_url` (JSON
`true`/`false`), read at tier resolution through the settings plane, so
only the colliding projects opt in (or opt out) while the fleet default
stays canonical.

**The CI-side fix** (recommended over the knob where you control the
pipeline): make `buildName` identify the job — Jenkins:

```groovy
currentBuild.displayName = "${env.BRANCH_NAME} #${env.BUILD_NUMBER}"
```

so the executor carries `main #667` and the derived ref
`main #667` (via the doubling guard above) is unique per branch with
the knob off. Use `ref_salt_url` when the CI side can't be changed.

### SSRF posture (default: deny)

Server-side fetches refuse private destinations (loopback, RFC1918,
link-local incl. cloud metadata, ULA, IPv6-mapped forms) by default,
re-check the resolved IP at dial time (DNS rebinding), and follow only
same-host redirects. To import from an intranet artifact host, opt in:

```toml
# testorama.toml (boot) — or allow_private_hosts in config/imports.yaml (hot)
[imports]
allow_private_hosts = true
```

**The client lane's flag.** `testo upload <URL> --testrun-ref <ref>
--allow-private-hosts` is the per-invocation equivalent — scoped to the
machine running `testo`, where the human typing the command is
vouching for their own network. The flag wires the local fetch through
the same netguard with private destinations permitted; it never crosses
the API and can never lift the server's guard (the ref-less lane
refuses it with a pointer at both remedies). No flag is needed to
reach a private host on the client lane today — the machine running
`testo` fetches with its own network access — the flag makes that
opt-in explicit and applies the guard's redirect discipline to it.

### Credentials (server-held, referenced by name)

Private artifact hosts that need auth get a **named** credential in
`config/imports.yaml` (0600 config dir — the secret surface; never
testorama.toml, never the API):

```yaml
# config/imports.yaml
credentials:
  ci-artifacts:
    bearer: ghp_your_token          # → Authorization: Bearer …
  internal-reports:
    headers:
      X-Custom-Auth: s3cret-value   # sent verbatim on every fetch
```

Reference it by name: `{"url": "…", "credential": "ci-artifacts"}`. Raw
secret values in a request body are a pointed `400` — scanned at any
nesting depth — and so is any URL with embedded user info
(`user:pass@host`): secrets never cross the API.

## Size caps

`[imports]` in testorama.toml (schema-documented, hot override for
`allow_private_hosts` via imports.yaml): `max_file_mb` (64),
`max_total_mb` (512), `max_files` (10000), `request_timeout` (`"30s"`),
`max_attachment_mb` (0 = no attachment gate). Requests may **lower** the
attachment gate (`max_attachment_bytes`), never raise it above the
deployment ceiling. `max_files` is the one exception: the server-lane
body's `max_files` may **raise** the effective cap for that job alone
(bounded by a hard ceiling — see the server-lane section above), since
it is a hard refusal of the whole import rather than a soft per-file
skip gate. Over-cap files fail the import with a typed error — never a
silent truncation.

The walk's fetch concurrency is env-only in v1:
`TESTORAMA_IMPORT_CONCURRENCY` (default 6, bounds 1..16, validated at
boot — a typo fails startup, not the first import). The import engine
fetches walked files with a bounded worker pool while emitting them
strictly in walk order; `1` restores the exactly-serial fetch path for
troubleshooting a fragile source host.

## Preflight sizing (fail fast, transport-honest)

After classification is knowable and **before any report body is
fetched**, the import asks the transport what it can know about the
source's size — and refuses (HTTP `413`, code `cap-exceeded`, the
projected numbers in the message) when the projection is over the
caps. What each transport can say, honestly marked:

| Source | File count | Total bytes |
|---|---|---|
| zip on a range-serving host | **exact** (central directory over `Range` requests — no body) | **exact** (uncompressed sum) |
| zip without range support | unknown | compressed total from `HEAD` (a lower bound) |
| tar.gz | **exact** — streamed once, no staging, aborting at the cap crossing | **exact** (uncompressed) |
| Apache-style listing (sizes) | **exact** | **exact** (sum) |
| bare/nginx-style listing | **exact** | unknown |
| listing with unlistable subdirectories | **~counted pages** (skipped subtrees named in the notes) | unknown |
| static report host | **~approximate** (the report's own index, attachments sampled and extrapolated) | unknown |
| `manifest.json` | **exact** | unknown |
| lone JUnit XML | 1 | `HEAD` length |

What the transport cannot tell stays unknown — the mid-stream caps
remain the backstop either way (an over-cap source fails with the same
typed errors at the first offending file). A `tar.gz` preflight streams
the archive once to count without materializing it, and stops at the
cap crossing — a gzip bomb refuses at cap bytes. **Honest cost:** for
an in-cap `tar.gz` the count pass IS a full transfer of the compressed
bytes, and the import then downloads the archive again — a deliberate
double transfer (over-cap sources stop at the crossing and never pay
the second download; counting during the real pass would commit
batches before the caps are proven). Two estimate honesty rules since
the concurrency change: a listing walk that cannot list a subdirectory
keeps counting every other page and marks the result `~` (never a
partial count claiming exactness), and static-report projections sample
a few index-named cases to extrapolate attachment files (a 757-case
report with ~20 attachments per case projects ~16k files, not ~757 —
the sampled evidence rides the notes).

## Streaming batches, bounded disk

The import lands in **bounded batches** (default 256 files / 64 MiB)
through the same idempotent ingest path as every other transport:

- **Live by construction** — every batch commit fires an SSE
  `import.progress` frame with cumulative counts; the run appears and
  grows in the web UI during a multi-GB upload, and finishes
  (`implicit-batch`) when the last batch commits. Run-level lifecycle
  remains the completeness contract — there is no per-result uploaded
  flag (it would lie during retries).
- **Zip over ranges** — a zip on a range-serving host (nginx, S3, GH
  Pages, …) is indexed through its central directory over `Range`
  requests and every member is fetched as its own byte range: nothing
  stages, disk stays bounded at one batch, and a hostile/lying
  central directory is refused (offsets validated with overflow-safe
  checks, the directory read capped at 64 MiB, decompression bounded
  by the declared sizes). No-range hosts fall back to the staged
  download (bounded by `max_file_mb` as ever).
- **Memory bounded at two batches** — the streaming engine holds the
  current batch plus the held-back one (≤ ~2× the batch byte cap);
  disk holds one spooled batch directory at a time.
- **Bounded member reads at scale** — the zip range index carries a
  path map and a sorted offset list built once, so opening each of
  200k members is O(log n), not a rescan of the index per open.
- **Concurrent walk fetches (bounded pool)** — the listing-walk and
  report fetch passes run up to 6 fetches in parallel
  (`TESTORAMA_IMPORT_CONCURRENCY`, bounds 1..16), emitted strictly in
  walk order through a bounded reorder window: the resume journal,
  batch composition and report counters see the exact sequence a
  serial import produced. Every worker fetch passes the same
  per-request timeout, path-safety checks and SSRF netguard; a byte
  damper keeps in-flight bodies inside the batch budget (big files
  degrade toward serial instead of multiplying resident memory); a
  cancelled import drains in-flight fetches through their request
  contexts and aborts without emitting. A 16,897-file LAN import that
took 23 minutes serially lands in ~4 minutes at the default width.

## Resume journal (client lane)

The import engine (`internal/importfmt`) keeps an on-disk journal in
a **per-source spool directory** (a hash-of-URL directory under the
spool parent — `os.TempDir()/testorama-import`, or `TESTORAMA_IMPORT_SPOOL`
to relocate it): every landed batch marks its files, so an interrupted
`testo upload <URL>` re-run skips completed files and fetches only the
remainder, and a fully-completed re-run no-ops through the zero-batch
finish path above (server idempotency makes any re-upload harmless).
The journal is bound to the source URL **and** the testrun ref: a
re-run under a different ref starts a fresh import ("already landed"
is a claim about one run, not the server); a different source in the
same dir is refused with a pointer at the mismatch.

`--include-report` / `"include_report": true` zips **exactly what the
import fetched** (for static report hosts: the report tree the import
exercised, including the browsable `index.html`) into content-addressed
blob storage, registered for the run and linked as its `report_snapshot`
— the run's report URL then serves the original report as-is, and the
snapshot is GC-able through the run-file retention ladder. Concurrent
snapshots of one run version-race safely (distinct `version` rows, no
500s), and an over-cap snapshot fails the job with the typed size error
immediately — never a silent truncation, never a stalled fetch.

## Demo

```sh
cd internal/importfmt/testdata/report && python3 -m http.server 8123
# then, from another terminal:
testo upload --api-url http://127.0.0.1:8670 --project demo --testrun-ref report#1 \
  http://127.0.0.1:8123/ --include-report
```

(Serve the fixture from its own directory so `index.html` answers at the
root — the GH-Pages shape.)
