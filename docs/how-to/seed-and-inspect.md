# Inspect uploads and health

Answer the questions that come up right after an upload: *did my files land?
what got quarantined? can I fetch the bytes back? is the box healthy?*

**Prerequisites:** a running server with at least one upload (see
[Quickstart](../tutorials/quickstart.md)). All examples verified against the
current binary.

## Check a batch's per-file outcomes

Every upload — zip, multipart, or JSON — gets a batch id. `GET /api/v1/uploads/{id}`
is the receipt, including for rejected uploads:

```console
$ curl -s http://localhost:8080/api/v1/uploads/e221d87a6ddec7ab0a836673fe126824
{"id":"e221d87a6ddec7ab0a836673fe126824","projectId":"demo",
 "testrunId":"lda32ac7f49378c440096ce74","createdAt":1793464197526,
 "files":[
   {"filename":"00-login-passed-result.json","status":"stored","version":1,"hash":"1a3f2f1c…"},
   {"filename":"01-checkout-failed-result.json","status":"stored","version":1,"hash":"a34e9471…"}]}
```

Per-file `status` meanings:

| Status | Meaning |
| --- | --- |
| `stored` | New content, indexed (or re-indexed as a new version — see `version`) |
| `noop` | Byte-identical re-upload of a known version; counters unchanged |
| `quarantined` | Unparsable or rejected; parked, not indexed (`detail` says why) |

`version` is the immutable raw version of that filename in the test run: `1`
first sight, `2+` after changed content under the same name. Unknown batch id
→ `404 batch-not-found`.

## Read quarantined meaning

Quarantine is Testorama's *never silently drop, never half-index* answer:

- **Parse failure** (one bad `*-result.json` inside a good batch): that file
  is stored under the test run's `quarantine/` prefix with
  `"detail":"unparsable; quarantined"`; the rest of the batch is indexed
  normally. The batch response still counts the file with status
  `quarantined` — a 200, not an error.
- **Upload to a closed test run**: the whole batch is rejected with
  `409 testrun-closed` **and** every file is quarantined under the test run
  prefix. The error body carries a `batchId` — query it (above) to see
  exactly what was parked:

  ```json
  {"status":409,"error":"testrun-closed",
   "message":"test run lda32ac7f4… is closed; results are rejected",
   "guidance":"files were quarantined under the test run prefix; create a new test run",
   "batchId":"570a4d648643b99afb8494f48e8eddeb"}
  ```

Quarantined files stay in storage (find them under
`p/<project>/l/<testrunId>/quarantine/…`) until you delete the test run
storage — or until the nightly GC job ages them out at the run's
`TESTORAMA_RETENTION_RAW_FAILED_DAYS` TTL (quarantine and context files
follow raw-failed, so the evidence window is the failed-raw window; 180 d
by default).

## Download stored files

Anything the server stored is readable back through `GET /files/{ref}`, where
`ref` is the storage key (the layout is documented in
[Self-host](../tutorials/self-host.md); the `/uploads/{id}` hashes plus
filename build it):

```console
$ curl -s -OJ http://localhost:8080/files/p/demo/l/lda32ac7f49378c440096ce74/raw/00-login-passed-result.json
$ curl -s -o screenshot.png http://localhost:8080/files/p/demo/l/lda32ac7f49378c440096ce74/raw/screenshot-1-attachment.png
```

Versioned files (changed content re-uploaded under the same name) live under
their version suffix:

```console
$ curl -s -OJ http://localhost:8080/files/p/demo/l/lda32ac7f49378c440096ce74/raw/01-checkout-failed-result.json-v2
```

Serving is defensive: images (`png/jpg/gif/webp`) and video (`mp4/webm`) are
served inline, everything else — including SVG and JSON — as a
`Content-Disposition: attachment` download, with `X-Content-Type-Options:
nosniff`. Unknown ref → `404 not-found`; malformed ref (empty or `..`
segments) → `400 bad-ref`.

## Watch server health

```console
$ curl -s http://localhost:8080/api/v1/health
{"db":"ok","disk":{"over":false,"usedRatio":0.86,"usedBytes":168537718784,
 "total":195722883072,"observed":true},"status":"ok"}
```

| Field | Meaning |
| --- | --- |
| `status` | `ok`, or `degraded` (then HTTP 503) when the DB is unreachable or the disk is over the cap |
| `db` | `ok` / `unreachable` (no driver details leak) |
| `disk.over` | Whether `usedRatio` reached `TESTORAMA_DISK_CAP` (default 0.9) |
| `disk.usedRatio` | Usage of the storage volume — with the fs backend, the volume holding `data/` |

When `disk.over` is true, ingest pauses: uploads answer
`507 disk-full` until space is freed or `TESTORAMA_DISK_CAP` is raised —
that is the guard against a CI box silently filling its disk. Use this
endpoint for container health checks.

## Free space from one test run (disk hygiene)

When a test run's raw files are big and no longer needed, drop its stored
objects — raw and quarantine — while the DB index keeps the history
(counters and queries survive):

```console
$ curl -s -X DELETE http://localhost:8080/api/v1/projects/demo/testruns/lda32ac7f49378c440096ce74/storage
{"prefix":"p/demo/l/lda32ac7f49378c440096ce74","deleted":2}
```

Attachments under `blobs/` are content-addressed and shared across test runs —
they are never deleted by this endpoint. This is the manual valve; the
nightly GC job (retention ladder, `TESTORAMA_RETENTION_*`) handles age-based
cleanup — see [Configure the server](configure-server.md#retention-and-maintenance-jobs).
