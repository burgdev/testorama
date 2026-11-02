# Resumable large-artifact uploads (tus)

Batch uploads (multipart/zip POST) are the right shape for *many small
files*: one request, journal retry, idempotent upserts. They are the wrong
shape for *one big file over a flaky link*: above ~10 MB a dropped
connection means re-sending everything. For that case Testorama mounts the
[tus 1.0.0 resumable-upload protocol](https://tus.io/protocols/resumable-upload)
— byte-level resume, offsets, end-to-end checksum verification — as a
library inside the same binary.

> **Client status**: **landed** — `testo upload` / `testo watch` /
> `testo run` route files above 10 MB (tunable, `--tus-threshold`) through
> the embedded [tusgo](https://github.com/tus/tusgo) client; smaller files
> stay on the batch POST. See [The client (`testo`)](#the-client-testo)
> below. `ci-upload.sh` stays batch-only (curl has no tus
> implementation — documented there).
>
> Browser clients (`tus-js-client` and friends) **cannot** talk to this
> mount cross-origin: the tus preflight `OPTIONS` carries no
> `Authorization` header (browsers do not let a preflight carry one), so
> the auth middleware 401s it before tusd can even answer discovery —
> cross-origin browser tus is broken here by design. Same-origin use
> from our own web UI would work if it ever needs large uploads;
> `curl` / `tusgo` / `testo` are the supported client paths.

## When tus, when batch

| Payload | Path | Why |
|---|---|---|
| 30 small result JSONs | batch POST | one request, per-file acks, journal retry |
| screenshot 300 KB | batch POST | retry cost is nothing |
| 2 GB video recording | **tus** | resume without re-sending, checksum verified |
| 800 MB Playwright trace over hotel wifi | **tus** | offset resume after every drop |

## The endpoint

Every testRun owns a protocol mount:

```
POST   /api/v1/projects/{p}/testruns/{id}/attachments/upload       create (+ optional first chunk)
HEAD   /api/v1/projects/{p}/testruns/{id}/attachments/upload/{tid}  current offset (resume anchor)
PATCH  /api/v1/projects/{p}/testruns/{id}/attachments/upload/{tid}  append bytes
DELETE /api/v1/projects/{p}/testruns/{id}/attachments/upload/{tid}  abandon (nothing is stored)
OPTIONS /api/v1/projects/{p}/testruns/{id}/attachments/upload[/…]   protocol discovery
```

- **Auth**: the whole mount requires the `testruns:write` scope and is
  project-isolated like every other project route (a viewer key gets 403,
  a foreign project's key a no-leak 404). Resume traffic (HEAD/PATCH) is
  part of the write session — viewer keys cannot probe or resume uploads.
- **Discovery**: `OPTIONS` on the mount answers `Tus-Version`,
  `Tus-Extension` (`creation, creation-with-upload, termination`) and
  `Tus-Max-Size` (default 5 GB, `TESTORAMA_TUS_MAX_MB`, `0` = unlimited).
- **Location**: creation answers a *mount-relative* `Location` header
  (`/api/v1/projects/…/upload/{tid}`) — proxy- and scheme-proof. Resolve
  it against the request URL; every tus client does this by default.
- **Id shape**: `{tid}` is a server-issued opaque token. Anything that is
  not server-shaped is rejected with 404 before it ever reaches the
  staging filesystem (defense in depth against path traversal — the
  filestore joins the id into a path).
- **Pre-create validation**: creation 404s for an unknown project/testRun
  and 409s for a closed testRun — the same error codes the batch lane
  uses. The (project, testRun) binding is stamped into the upload
  metadata durably; a staged upload can never be operated on through a
  different testRun's or project's URL.

## Upload-Metadata

Metadata rides the tus header format (`key base64value, …`):

| Key | Meaning |
|---|---|
| `filename` | required — the attachment name (sanitized like batch names) |
| `mime` | optional declared content type |
| `sha256` | optional but recommended — the 64-char **hex** digest, or the raw digest bytes (both accepted; the server normalizes to hex); verified against the finished file, across resume boundaries *and* server restarts |
| `resultfile` | optional — the source filename of the result whose declared attachment this is |

> tusd v2 (the embedded server) does not implement the tus 1.0.0
> *checksum* extension — it was deprecated in the protocol itself. The
> `sha256` metadata key is the replacement here: it is verified
> **end-to-end across resume boundaries** (stronger than per-chunk), and a
> mismatch rejects the whole upload: no blob, no attachment row, the
> staged bytes are deleted, and a `tus.upload_rejected` event lands on the
> SSE stream with `reason: "checksum-mismatch"`. The declared value is
> hex-normalized at creation: the staged `.info` is a JSON document and
> raw digest bytes are not UTF-8 — without normalization a checksum
> declared before a server restart could never verify after it
> (resume-after-restart keeps the guarantee; pinned by tests).

### Result linkage

Attachments reference a result row. Linkage resolves in this order:

1. **Explicit**: `resultfile` names the result's source file
   (e.g. `00-login-passed-result.json`) in the same testRun.
2. **By declaration**: the upload's filename is matched against the
   `attachments[].source` declarations of the testRun's results (the same
   late-attachment linking the batch lane uses — upload results first,
   then push the big artifacts).

If neither resolves, the upload cannot be linked (the schema requires a
result); the bytes are dropped and a `tus.upload_rejected` event explains
why. **Order matters**: upload results before or alongside the artifact.

## The client (`testo`)

The CLI lanes route automatically — nothing new to learn for the common
case:

```console
# 11 MB video + result JSONs: the video rides tus, the rest batches
$ testo upload --api-url https://testorama:8080 --project acme \
    --testrun-ref ci#42 --results-dir allure-results
…
$ testo upload … --format json     # tus progress as NDJSON events:
                                   # {"event":"tus","file":"video.mp4","offset":4194304,"total":11534336,"via":"tus"}
                                   # {"event":"tus.done","file":"video.mp4","sha256":"…","via":"tus"}
```

- **Threshold routing**: `--tus-threshold` (default `10MB`, env
  `TESTORAMA_TUS_THRESHOLD`) on `upload`, `watch` and `run`. Files
  strictly above it upload one-by-one via tus; everything else stays on
  the batch POST. `0` disables tus entirely (everything batches — the
  pre-tus behavior). Units: `B`, `KB`/`KiB`, `MB`/`MiB`, `GB`/`GiB`,
  `TB`/`TiB`; a bare number is bytes. Values that would overflow int64
  are rejected loudly (they used to wrap negative and silently disable
  tus forever).
- **Events**: `--format json` marks the lane on every event —
  `"via":"batch"` on batch events, `"via":"tus"` on tus progress
  (`offset`/`total` per ~2 MiB, `"resumed":true` when an upload picks up
  from a server offset) and `tus.done` (carries the end-to-end `sha256`),
  plus `heartbeat` events while a long transfer's liveness guard runs.
  Text mode prints per-file lines and an in-place progress line on a TTY.
- **Liveness during long transfers**: the server auto-finishes a live
  testrun whose last activity (batch, heartbeat) is older than
  `TESTORAMA_HEARTBEAT_TIMEOUT` (default 15 m). A multi-GB transfer
  blocks the client's single-threaded flow, so every long tus transfer
  runs under a side heartbeater: `watch`/`run` reuse their `--heartbeat`
  flag (default 60 s), `upload` beats every 60 s (env
  `TESTORAMA_TUS_HEARTBEAT`, `0` disables). Without this, a transfer
  slower than the server timeout would get its own testrun finished
  mid-flight — attachments would land on a finished run (or 409 once
  closed).
- **Per-request deadlines**: the tus lane's HTTP transport carries
  per-request deadlines — dial/TLS 30 s, response headers 120 s — so a
  silently stalled peer (connection accepted, then nothing) fails into
  the retry budget instead of hanging forever. Body streaming is
  deliberately unbounded: a slow-but-live link may take arbitrarily long
  to push one artifact, which is the point of the lane. `--timeout` does
  NOT bound tus transfers (a 2 GB upload legitimately outlasts any fixed
  per-attempt timeout); it bounds the batch POST and the control calls
  (testrun create, finish, heartbeats).
- **Retries & exit codes**: `upload --retries` governs the tus attempt
  budget too (each retry re-HEADs the offset and continues from the
  server's byte — confirmed bytes are never re-sent). Exit codes match
  the batch lane: `1` for API-shaped failures after the budget (a 4xx
  like a closed testrun, or 5xxs that never recovered), `2` when the
  server is unreachable after the budget. `watch`/`run` keep their fixed
  tus budget (9 attempts).
- **Ordering**: result JSONs always land before big attachments (a batch
  flushes first; `watch` defers a big file whose referencing result hasn't
  landed yet). Upload the results dir as a whole — the linkage works out.
  One residual race is accepted: the server promotes completions through
  a bounded worker pool, so ordering among *big* files (a >threshold
  result JSON followed by a big file referencing it) is not guaranteed
  server-side. It is accepted because that pairing is already lossy one
  level deeper — the tus consumer only writes attachment rows, never
  result rows, so the big result JSON itself is dropped as unlinked
  whatever the order (real-world results are KB-sized and land on the
  synchronous batch lane first). The server-side net is a tracked
  follow-up in the change's tasks.md.
- **Resume**: two layers. Every retry re-HEADs the offset and continues
  from the server's byte (in-process, automatic on 5xx/429/network
  errors). Across processes, the upload `Location` is journaled the
  moment it is created — SIGKILL `testo` mid-video, re-run the SAME
  command, and it resumes at the server offset instead of re-sending
  (a swept/expired staged upload falls back to a fresh create). The
  journal is the same offline queue the batch lane uses
  (`$TMPDIR/testorama-agent-<ref>.jsonl`, keyed by testrun ref).
- **Checksum**: the client streams the file once, declares the sha256 as
  tus metadata, and the server verifies it end-to-end at completion — a
  corrupted resume is rejected (`tus.upload_rejected`), never stored.
- **`ci-upload.sh` stays batch-only**: it is the zero-dependency
  curl+zip path by design; curl has no tus client. Large-artifact CI
  should use `testo upload` (or `testo run`) instead.

## Raw protocol

```console
# create with metadata (no body yet)
$ curl -i -X POST "$API/api/v1/projects/acme/testruns/$RUN/attachments/upload" \
    -H "Authorization: Bearer $KEY" -H "Tus-Resumable: 1.0.0" \
    -H "Upload-Length: 2147483648" \
    -H "Upload-Metadata: filename $(printf video.mp4|base64),sha256 $(printf %s $(sha256sum video.mp4|cut -d' ' -f1)|base64)"
HTTP/1.1 201 Created
Location: /api/v1/projects/acme/testruns/l…/attachments/upload/6d1a…

# after a connection drop: ask for the offset, resume from there
$ curl -I -H "Authorization: Bearer $KEY" -H "Tus-Resumable: 1.0.0" "$API<Location>"
Upload-Offset: 1288490188

$ curl -i -X PATCH "$API<Location>" \
    -H "Authorization: Bearer $KEY" -H "Tus-Resumable: 1.0.0" \
    -H "Upload-Offset: 1288490188" \
    -H "Content-Type: application/offset+octet-stream" \
    --data-binary @video.mp4.part2
HTTP/1.1 204 No Content
Upload-Offset: 2147483648
```

Completion is asynchronous: a bounded worker pool of consumers
(`TESTORAMA_TUS_WORKERS`, default 4) hashes the staged file, verifies the
checksum, promotes it into the content-addressed blob store
(put-if-absent — identical bytes dedupe with the batch lane's blobs),
writes the attachment row, and emits `attachment.stored` (payload carries
`"via":"tus"`) on the SSE stream. The pool matters: a completion's 204
is answered before promotion, but tusd's notify is unbuffered — with a
single consumer one multi-GB hash would stall every other upload's
completion.

## Server configuration

| Knob | Default | Meaning |
|---|---|---|
| `TESTORAMA_TUS_MAX_MB` | `5120` | max bytes per upload (`0` = unlimited); advertised as `Tus-Max-Size` |
| `TESTORAMA_TUS_TTL` | `24h` | staged (incomplete) uploads older than this are swept |
| `TESTORAMA_TUS_WORKERS` | `4` | parallel completion promotions — hash → verify → blob → rows (`1`–`64`) |
| `TESTORAMA_TUS_STAGING_DIR` | `{storage_root}/tus-staging` | staging plane override (needed only for non-filesystem storage backends, e.g. S3, where staging falls back to the OS temp dir with a loud warning) |

Staging lives as a **sibling of `blobs/`** under the storage root — never
inside it: blob sweeps, quotas and listings never see staged bytes, which
are raw, disposable and reaped by TTL. The sweep runs hourly on the jobs
registry (`tus-expire`) whenever the process owns the worker role;
completed uploads are cleaned up immediately by the consumer — except
failed promotes (blob-store or row-insert errors), which are deliberately
kept until the sweep reaps them, with a `tus.upload_rejected` event
explaining what happened (the bytes are recoverable, never silently
dropped).

> These knobs are env-only in this slice; folding them into the
> `limits.*` config surface is a tracked migration TODO (the config
> package is owned by a parallel change).
