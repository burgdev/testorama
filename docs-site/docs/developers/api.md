# Use the API

Everything the web UI does is a documented REST endpoint under
`/api/v1`. This page gets you from zero to your first authenticated
call and teaches you the conventions; the endpoint-by-endpoint
reference is the [API reference](/api/testorama-api) over the live
OpenAPI spec; the same spec also renders in the
[full-screen explorer](pathname:///api-reference/).

## Get a credential

Three shapes, one header (`Authorization: Bearer …`), one model:

| Credential | Mint | Fits |
| --- | --- | --- |
| API key | admin: `POST /api/v1/admin/keys` | CI jobs, machines |
| Personal access token | you: `POST /api/v1/me/tokens` (capped at your own scopes) | scripts, agents |
| Login session token | `POST /api/v1/auth/login` | interactive tools |

```console
$ curl -s -X POST http://localhost:8080/api/v1/auth/login \
    -H 'Content-Type: application/json' \
    -d '{"login":"dev.one","password":"…"}' | jq -r .token
tor_…
```

Keys and PATs are minted with a scope set in the `resource:action`
grammar (`testruns:read`, `triage:write`, `read:*`, `*`). Ask for
exactly what you need; a wrong-scope call answers 403 **naming the
missing scope**. The role bundles and user management:
[Authentication](../self-hosting/auth.md).

## Your first calls

```console
$ API=http://localhost:8080
$ TOKEN=tor_…

$ curl -s "$API/api/v1/projects/demo/testruns?filter=verdict==failed&limit=5" \
    -H "Authorization: Bearer $TOKEN"
{"data":[…],"page":{"total":3,…}}

$ curl -s "$API/api/v1/projects/demo/testruns/lda32ac7…/results?status=failed" \
    -H "Authorization: Bearer $TOKEN" | jq '.data[].message'
```

## Conventions

**Versioning.** The URL major (`/api/v1`) is stable; behavior changes
cut dated versions. Each key carries a pinned default version, and
any request can preview another with the `Testorama-Version` header;
deprecated versions signal via response headers. Additive changes
(new fields, new endpoints) never bump. The dated-version cut waits for
the first customer: in alpha (no customer yet) a breaking change lands
in every version and the per-version golden fixtures regenerate under
review — "We are in alpha without customer, just add breaking api
changes"; from the first customer on, a breaking change cuts a dated
version and the earlier versions stay frozen.

**Errors** are JSON envelopes with a stable code and a fix:

```json
{"status":409,"error":"testrun-closed","message":"…",
 "guidance":"files were quarantined under the test run prefix; create a new test run",
 "batchId":"570a…"}
```

Internal errors are opaque with a correlation id.

**Pagination** is `limit`/`cursor` with a `page` envelope (`total`,
`nextCursor`); filters and sorts are RSQL; the field names,
operators, and examples live in the
[query language reference](../reference/query-language.md):
`?filter=verdict==failed;start=ge=2026-11-01&order=verdict`
(`order=verdict` sorts by severity, not alphabetically).

**The testrun view** (returned by create/finish and embedded in batch
responses) is the shape most integrations start from:

```json
{"id":"lda32ac7…","projectId":"demo","externalRef":"ci-tests#42",
 "lifecycle":"finished","verdict":"unstable","finishReason":"implicit-batch",
 "counters":{"passed":2,"failed":0,"broken":2,"skipped":0,"unknown":0,
             "total":4,"flaky":1,"knownFails":2,"newFails":0}}
```

`lifecycle` runs `live → finished → closed` (only closed runs reject
late batches); `verdict` is derived: `passed` (zero failing results),
`unstable` (every fail links to an open defect), `failed` (an unknown
fail). Counters are de-duplicated per testcase: latest attempt of a
retry chain wins, `flaky` counts cases whose attempts disagreed, and
the known/new-fail split is frozen at finish. Details:
[Concepts](../concepts.md).

## Go deeper

- **Ingest** without the CLI: the raw HTTP endpoints (zip, multipart,
  JSON), [Send results](../send-results/index.md).
- **Browse every endpoint**: the [API explorer](pathname:///api-reference/) is
  the interactive reference over the live spec, full-screen and outside
  the docs shell; it generates the client snippets (curl included) from
  the spec itself.
- **The machine-readable spec**: `api/openapi-v1.json` (the CLI prints
  it with `testo admin openapi`); the golden test in CI keeps it
  current.
- **SSE**: `GET /api/v1/events?topics=project.demo,testrun.ld29…`
  streams lifecycle and counter events (`Last-Event-ID` resumes).
- **CLI instead of curl**: the `testo` command family is the same API;
  see the [CLI reference](../reference/cli.md).
