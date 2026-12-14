# allure3 globals fixtures — provenance

The `*-globals.json` convention recorded here is the **allure3 reader's**
shape, verified against the reader source
(`packages/reader/src/allure2/index.ts` + `model.ts`,
allure-framework/allure3 — the `processGlobals` path):

```ts
// reader: every file matching /-globals.json$/ parses as Globals
interface Globals {
  attachments: GlobalAttachment[];   // {name?, type?, source?, environment?}
  errors: GlobalStatusDetails[];     // {message?, trace?, expected?, actual?, environment?}
}
```

The reader maps each attachment to `{name, contentType←type,
originalFileName←source, environment}` (bytes fetched separately from the
results dir by `source`) and each error to `{message, trace, expected,
actual, environment}` — missing members read as empty, unknown fields are
tolerated, and an unparsable file is logged + skipped (never fatal).

The JSON bodies here are handcrafted to that verified shape (the
`npx allure@3.16.0` CLI cannot generate globals without a native
adapter emitting them; the READER side — which is what our ingest
convention must match — is fully pinned by the source above). The
fixture exercises, per file:

| file | exercises |
|---|---|
| `0f9b1f2e-…-globals.json` | one attachment with same-batch bytes (`b7d4b0b5-attachment.log`), one attachment whose bytes NEVER arrive (stays honestly pending), one plain error (message+trace), one diff error (expected/actual pair), two distinct `environment` tags |
| `late-77c1aa99-globals.json` | an attachment whose bytes (`late-77c1aa99-attachment.webm`) arrive in a LATER batch — the late-linking discipline (uploaded separately in tests) |

The parity pin: `internal/ingest/globals_test.go`
(TestParseRunGlobalsMatchesReaderShapes) asserts our parse against these
fixtures field-for-field.
