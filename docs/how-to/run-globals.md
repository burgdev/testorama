# Capture run-level globals (errors, stdout, attachments)

A suite that crashes before or after its tests loses its crash context in
the per-result plane — no result row carries it. Allure 3 fixed this with
the RUN-level globals plane (the report's **Global errors** and **Global
attachments** tabs); Testorama stores the same plane as *run artifacts*
and surfaces it everywhere a run is read.

| Kind | Carries | Where it comes from |
| --- | --- | --- |
| `error` | message + trace (+ expected/actual diff) | allure3 `*-globals.json`, `--global-error`, `testo run` exit capture |
| `stdout` / `stderr` | capped (1 MiB) text body | `--global-stdout/--global-stderr`, `testo run` tail capture |
| `attachment` | any file, on the content-addressed blob plane | allure3 `*-globals.json`, the multipart API |

## From the CLI — crash capture

The crash-capture lane needs no results dir at all: a ref resolves (or
creates) the run, the globals register, the run finishes.

```console
$ testorama upload --api-url http://testorama:8080 --project acme \
    --testrun-ref ci-tests#42 \
    --global-stderr crash.log --global-error 'runner segfaulted after teardown'
testorama upload: 2 run-level globals registered on run_7f3a…
```

- `--global-stdout FILE` / `--global-stderr FILE` — read as a **capped
  tail** (the diagnostic end of a log is the useful end)
- `--global-error 'message'` — repeatable; one error row each
- The flags also ride a normal `--results-dir` upload (globals land
  before the batch).

`testo run` captures automatically: when the wrapped command exits
non-zero, the exit code (signal context included) becomes a global error
and the command's stdout/stderr tails become the run's stdout/stderr
globals — best-effort, never blocking the finish.

## From results dirs — the allure3 convention

Any `*-globals.json` in an uploaded results dir (zip, multipart, the
`allure-results` import lane, remote imports) is parsed with the
[allure3 reader's](https://github.com/allure-framework/allure3/blob/master/packages/reader/src/allure2/index.ts)
shapes:

```json
{
  "attachments": [
    { "name": "ci-stdout.log", "type": "text/plain",
      "source": "b7d4…-attachment.log", "environment": "default" }
  ],
  "errors": [
    { "message": "environment bootstrap failed",
      "trace": "RuntimeError: DB unreachable",
      "expected": "", "actual": "", "environment": "default" }
  ]
}
```

Attachment bytes are the sibling file named by `source`; they may arrive
in the same batch, an earlier one, or a later one (late linking). A
source that never arrives stays an honestly *pending* row — never
fabricated bytes. Re-uploading the same batch is idempotent.

## From the API

```sh
# register a global error / stdout / stderr (JSON lane)
curl -X POST http://testorama:8080/api/v1/projects/acme/testruns/$RUN/artifacts \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"kind":"error","message":"bootstrap failed","trace":"DB unreachable","environment":"default"}'

# upload a global attachment (multipart lane, one file part each)
curl -X POST http://testorama:8080/api/v1/projects/acme/testruns/$RUN/artifacts \
  -H "Authorization: Bearer $KEY" -F "file=@ci-video.webm" -F "environment=ci"
```

Reads: `GET …/artifacts` answers the globals section (per-kind counts +
4 KiB previews — the same block the run detail envelope carries as
`globals`); `GET …/artifacts/{id}` serves the full body (inline text
verbatim; attachments stream under the same serving policy as result
attachments — allowlisted types render inline, active types download,
never execute). Writes need `results:write` (the CI key's lane); a
closed run refuses with 409. Foreign-org runs answer byte-identical
404s, like every route.

## Where they surface

- **Run detail envelope + API** — the `globals` section (counts +
  previews)
- **TUI** — the run detail's `[a]` fold: cursor-walkable rows, `enter`
  opens the full body (`EDITOR`/`PAGER` for text, `xdg-open`
  otherwise), `[O]` deep-links the web report
- **Web** — the Global errors / Global attachments fold on the run page
  (the report viewer's own globals tabs ride the report plane)
