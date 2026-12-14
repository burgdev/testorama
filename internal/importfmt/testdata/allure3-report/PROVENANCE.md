# Allure 3 fixtures — provenance and shape verification

Recorded 2026-11-02 for the `add-import-formats` change (openspec).
Everything here was produced with the **genuine `allure@3.16.0` CLI**
(`npx -y allure@3.16.0 generate <results> -o <dir>`) — the exact CLI
version matching the vendored `@allurereport/web-awesome@3.16.0` viewer.

## What was verified vs inferred

### (a) allure3 raw RESULTS — verified: same format as allure2 → covered by `allure-results`, no new format

Verified against the allure3 reader source
(`packages/reader/src/allure2/index.ts`, `allure-framework/allure3`) and
against the working `generate` runs above: the allure3 CLI consumes
**allure2 result files unchanged** — `*-result.json` (same v2 shape:
uuid, historyId, testCaseId, statusDetails{message,trace,actual,
expected,flaky,known,muted}, steps, attachments, parameters, labels,
links), `*-container.json` (befores/afters), `executor.json`,
`categories.json`, `environment.properties` / `environment.xml`,
`*-attachment` files — plus ONE new file kind, `*-globals.json`
(`{attachments:[{name,type,source,environment}], errors:[{message,trace,
expected,actual,environment}]}`), which our `allure-results` importer
counts as ignored. Conclusion: **no `allure3-results` format exists to
add** — publishing allure3-native adapters' output is already covered.

### (b) allure3 PUBLISHED reports — verified: genuinely different from allure2-report → new `allure3-report` format

The report the CLI writes (and the shapes our own synthesizer emits,
`internal/reports/synthesize.go` — same key set) is a different tree from
allure2's `data/test-cases/`:

- `data/test-results/<id>.json` — one **flat record per attempt**
  (retries ship as their own files AND inside the latest attempt's
  `retries[]` as full records): `id`, `name`, `fullName`, `start`,
  `stop`, `duration`, `status`, `historyId` (shared across attempts),
  `flaky`/`muted`/`known`, `isRetry`, `labels[]` + `groupedLabels`,
  `parameters[]` (`{name,value,excluded,hidden,masked}`), `links[]`,
  `steps[]`, `error{message,trace}`, `testCase{id,allureId,externalId,
  name,fullName}`, `environment`, `setup[]`/`teardown[]` (fixture
  entries `{id,type:before|after,name,status,steps[]}`), `history[]`,
  `retries[]`, `breadcrumbs`, `order`, `categories[]`.
- **steps[] is a mixed array**: entries with `type:"step"`
  (`{stepId,name,status,steps,parameters,start,stop,duration,message,
  trace,hasSimilarErrorInSubSteps}` — flat per-step message/trace) and
  entries with `type:"attachment"` (`{link:{id,content-hash,
  originalFileName,ext,contentType,contentLength,used,missed},type}`),
  interleaved in execution order.
- `data/attachments/<sha1-of-content>` — attachment bytes, hash-named.
- `data/test-env-groups/<id>.json` — derived case/env aggregates (not
  imported; recomputed downstream).
- `widgets/*` — runtime widgets; `widgets/allure_environment.json`
  (`[{name,values[]}]`, from the results dir's environment.properties) is
  the only one imported (→ environment.properties).
- `index.html` — the shell; its `window.allureReportOptions` JSON carries
  **`executor`** (the results dir's executor.json, verbatim), **`runSummary{start,stop}`** and `reportName` — recovered on import.
- `summary.json` / `test-results.json` — `stats`/byId index; statistics
  are deliberately not trusted (derived downstream), `byId` enumerates
  results on static hosts.

Fidelity limits (recorded, not invented): `flaky`/`muted`/`known` flags,
`description`/`descriptionHtml`, `hidden`/`masked` parameter flags and
`groupedLabels` have no allure2 result-file equivalent and are dropped;
per-fixture steps in `setup`/`teardown` fold to result-level attachment
refs (the model layer has no before/after-stage concept — same policy as
`allure2-report`).

## The two fixtures

| dir | input | exercises |
|---|---|---|
| this dir (`allure3-report/`) | `internal/ingest/testdata/allure2` (the repo's own fixture results) | retry pair (failed attempt + latest passed, `isRetry`), missed attachment link (`missed:true` → warning, no fetch), `ALLURE_ID` label, environment widget, executor + runSummary in `index.html` |
| `../allure3-rich/` | a handcrafted allure2 results dir (see its own PROVENANCE.md) | full step-tree conversion, setup/teardown folding, parameter round-trip |

The report bytes in both are 100% genuine CLI output; the handcrafted
part is only the `allure3-rich` **input** results. Trim: the bundled
webpack JS/CSS/font assets (`app-*.js`, `styles-*.css`, `*.woff*`) were
removed — the importer never fetches them (only `index.html`, the data
files and the widgets it reads). Commands:

```sh
npx -y allure@3.16.0 generate internal/ingest/testdata/allure2 -o allure3-report
npx -y allure@3.16.0 generate <rich-results-dir>          -o allure3-rich
```
