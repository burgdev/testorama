# Report styles

How the `/testruns/{id}/report/` namespace works: which style serves at
which path, the hash semantics of the composed (testorama) style, how
before/after fixture stages reach the report, and how future styles join
the namespace.

## The style namespace

A run's report is a namespace of STYLES — short nouns, one route segment
each:

| Path | Serves |
| --- | --- |
| `/testruns/{id}/report/` | The **default**: an uploaded report-snapshot artifact when the run carries one (zip download), else the **testorama** style served directly — no redirect |
| `/testruns/{id}/report/testorama/` | **testorama** — the SPA shell; app visits REDIRECT to the project-scoped report (`/projects/{p}/testruns/{id}/report/`, the two-panel surface — old bookmarks keep working) |
| `/testruns/{id}/report/awesome/` | **awesome** — the vendored Allure Awesome app, always available (an artifact takeover never hides it) |
| `/testruns/{id}/report/compare-awesome-testorama/` | **compare-awesome-testorama** — dev-only parity page: awesome and testorama side-by-side, same `#rid` (the `compare` segment alone is **reserved** for future comparison features and 404s as an unknown style) |
| anything else | 404 naming the known styles |

Both styles share one synthesized dataset: data files
(`widgets/*.json`, `data/test-results/*.json`, `data/attachments/*`)
answer identically — bytes and ETag — under either style prefix, and the
awesome style keeps the `?dims=` filtered synthesis
([results-tree how-to](results-tree.md)). The metric augmentation hook
was RETIRED (user call, web parity round): the vendored pane renders
its own report, no injected metric cards — the per-result `testorama`
annotation still ships in the data files for the composed pane.

Unknown styles 404 rather than falling back onto a default: a typo'd
style should be discoverable, and future styles (`table`, `agent`, …)
join as additive route segments without touching the others — one
`case` in `routes_reports.go`'s style dispatch plus a client route.

## The testorama style's hash semantics

The testorama style (and the base path) now boots the app shell and
redirects onto **the report** — the two-panel surface at
`/projects/{p}/testruns/{id}/report/` (see [reports in the
UI](reports-ui.md)). The redirect preserves the `#rid` selection and
maps the old `?layout=single#rid` onto the chrome-free external page
(`…/report/external/{rid}`). The report's own URL grammar matches
Awesome's:

- **no hash** — the full report: tree sidebar (group by suites /
  behaviors / packages / any label key), the selected group's results
  list, nothing selected yet. Tree levels cap at 200 children (1000
  max): a truncated level shows a *showing N of M* indicator with a
  load-more affordance on **both** surfaces (the tree sidebar and the
  results list) — never a silent truncation.
- **`#rid`** — the full report WITH that test selected. The rid resolves
  through the loaded list when possible, else a one-row `id==` fetch
  (deep links work beyond the first page).
- **`#rid` on the report route** — that test selected, in the right
  panel.

Selecting a test updates the hash via `replaceState` — deep-linkable
without history spam. One detail implementation (the composed test
detail) renders in every mount: the report's right panel, the full-size
dialog, and the external page.

The detail's tabs:

- **Overview** — properties, links, error, and ALL THREE stage groups:
  *Set up* (`beforeStages`), *Test body* (the run steps), *Tear down*
  (`afterStages`), each with its own steps recursion and inline
  attachment opens.
- **History** — the case's attempts across runs, fetched server-side
  from the case history API; status chips drive the server-side filter
  (multiple chips OR — a result has one status, so ANDing two would
  match zero rows). The result's dimension chips (labels/params/env)
  render as context.
- **Retries** — the same-run attempt chain.
- **Metrics** — the case's series per reported metric (this result's
  points highlighted) with a link to the full case metrics.
- **Attachments** — every attachment of the result in one list
  (result-level and stage/step-nested, deduped by blob id).

## Before/after stages (setup and teardown)

Allure adapters record fixture setup/teardown as **containers** or
report-entity stages; Testorama's result model stores the test body
steps only. Producers that want stages ride them through the result
file's `steps` field as the **staged carrier**:

```json
{
  "steps": {
    "testStage":    [ {"name": "open dashboard", "status": "passed"} ],
    "beforeStages": [ {"name": "session", "status": "passed",
                        "steps": [ … ],
                        "attachments": [ {"name": "init.json", "source": "…", "type": "application/json"} ] } ],
    "afterStages":  [ … ]
  }
}
```

- A classic `steps` ARRAY parses exactly as before — existing uploads
  are byte-identical.
- With the carrier, synthesis splits the groups into the detail doc's
  `steps` / `setup` / `teardown`, and BOTH styles render all three
  (Awesome's own *Set up* / *Tear down* sections read the same fields).
- Stage attachment refs must also appear in the result-level
  `attachments` array (the model's only attachment concept) so the
  ingest links their bytes.

The demo suite produces the carrier for real
(`examples/python/conftest.py` folds each result's allure-pytest
containers into its result file at session finish); the
`dashboard_session` fixture on `test_cart_export_csv` is the stage-rich
demo result.

## The compare page (dev-only)

`/testruns/{id}/report/compare-awesome-testorama/` is the fullscreen
parity harness — a BARE page (no app nav spine or topbar; it carries its
own header with a theme toggle) in three columns:

- **NAV** — a testrun selector, the results tree (group_by picker), and
  the selected group's results list; picking a test here drives BOTH
  panes (tree result leaves are clickable too).
- **TESTORAMA** — the composed test detail rendered INLINE
  (`ComposedResultDetail`, no iframe, no chrome): the embeddable surface
  proof — the same Vue component drops into any view without a frame.
- **AWESOME** — the vendored web-awesome app (same-origin iframe) booted
  on the same `#rid`.

It is a development tool (not part of product navigation): trivially
removable.

Sync, honestly: nav clicks and address-bar hash changes re-sync both
panes (the awesome frame re-boots onto the new `#rid`), and a run switch
is one route navigation that resets selection. The vendored awesome app
cannot post back (never forked) — clicks inside it do not sync out, by
design.

## Serving contract notes

- The style paths sit behind the same viewer guard as the pre-namespace
  mount (`testRuns:read`, project isolation) — auth precedes any style
  dispatch or synthesis.
- The testorama style root serves the SPA shell with the app shell's
  exact CSP/cache headers (`script-src 'self'`, nosniff, revalidate) —
  the nonce'd inline-boot contract is the AWESOME shell's, unchanged.
- Traversal probes below the mount (incl. `%2e%2e`-escaped forms) are
  rejected with 400 before any style-dependent branch, exactly as
  before.

## The data contract (Allure spec conformance)

Every data file both styles serve is pinned against the OFFICIAL
generator: a frozen corpus of real allure-pytest output plus a JUnit XML
sample lives under `internal/reports/testdata/conformance/`, together
with a reference report generated from that corpus by `allure@<vendored
version> awesome` (`conformance/reference/`). The conformance tests
(`internal/reports/conformance_test.go`) ingest the corpus and assert
our synthesized files match the reference structurally — every
difference must appear in the test's DOCUMENTED DEVIATION LIST (ids are
our DB row ids, attachment links carry our blob hashes with a `missed`
flag, the `testorama` block, synthesized history, and a few more). Run
`TestConformanceAgainstReferenceReport` after any synthesis change; on a
re-vendor, regenerate the reference with the matching CLI version
(VENDORED.md step 2 records the fetch contract the same way).
