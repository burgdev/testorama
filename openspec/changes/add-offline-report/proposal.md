# Offline report viewing: testo tui PATH (no server)

## Why

The user: "Should work without any server or so." The TUI should open
a local allure results dir (or report dir) directly — the fastest loop
for local development: run tests → testo tui ./allure-results → browse.
Also raised: why does the TUI read /report/awesome/data (an awesome
dependency)? It should read OUR synthesized data, not the vendored
viewer's intermediate format.

## What Changes

1. **testo tui PATH/URL**: with a path argument (or --results-dir),
   the TUI ingests the local allure-results directory IN-PROCESS (the
   ingest package is importable; a scratch SQLite under /tmp) and
   renders the same views — no server, no network, no setup. With a
   URL, the TUI reads the remote dir via HTTP listing (the importfmt
   machinery already walks URL trees). THE SCRATCH DB IS TEMPORARY:
   created under os.MkdirTemp, removed on every exit path (defer
   cleanup, signal handlers for SIGINT/SIGTERM, and a stale-sweep on
   boot for orphaned dirs from a previous crash — the user's law:
   'just make sure sqlite is removed again on crash or close app').
2. **THE DATA SOURCE — the shared result-document API** (the user's
   architecture question, resolved): the server already synthesizes
   per-result documents (the step tree, error blocks, attachment links,
   labels, parameters) for the awesome viewer — the synthesis logic
   lives in ONE place. Rather than duplicating it client-side (which
   would drift between Go and TypeScript), expose it as OUR canonical
   endpoint:

   GET /api/v1/projects/{p}/testruns/{run}/results/{rid}/document

   This returns the SAME synthesized document the awesome data serves,
   but under OUR API namespace with OUR auth/scopes/OpenAPI spec.
   BOTH the TUI and the web consume this endpoint — the TUI's
   reportDataPrefix becomes this path; the web's detail fetch migrates
   from /report/awesome/data/ to this endpoint. The synthesis stays
   server-side (one implementation, cached); the document shape becomes
   OUR contract, not a vendored-viewer side-effect. The web GAINS from
   this: per-result lazy loading (fetch on selection, not upfront —
   the same pattern as the TUI's split view), which is the speed
   improvement for 16k+ results. The offline mode calls the same
   in-process synthesis to produce the identical document shape.
3. **SPEED (the user's headline concern)**: large reports (16k+ results)
   must be fast. Today the TUI paginates at 500 and the flat list is
   fully client-rendered. Improvements: (a) virtualized rendering
   (only visible rows build strings — the table renders the viewport,
   not the list); (b) streaming ingest (the TUI's local ingest writes
   batch-by-batch; results appear as they land); (c) prebuilt indexes
   (the scratch DB gets an index on seq/start for instant ordering);
   (d) lazy detail (the split view's right pane fetches on cursor
   settle, already done — verify at scale). The web has the same
   problem at 16k+ — the same virtualization principle applies (the
   journey suite's lazy-scroll already helps; the flat list could
   window).
4. **What data to show (the user asks for ideas)**: at 16k results, the
   TUI's value is triage-speed — (a) a failure-first landing (the known
   failures-first default from 2.2, plus a "new failures" quick filter
   chip); (b) the run summary as a one-line status bar (not 5 lines);
   (c) defect-aware grouping (group by linked defect, not just suite);
   (d) a duration-outlier view (top-N slowest, beyond threshold).

## Tasks

- [ ] 1. The offline ingest path (testo tui ./allure-results → scratch SQLite → the same views)
- [ ] 2. The data-source fix (our own endpoint or client-side synthesis — zero awesome-path reads)
- [ ] 3. Virtualized rendering at scale (16k+ results fast in the TUI)
- [ ] 4. The speed ideas above (streaming ingest, prebuilt indexes, lazy detail verification)
- [ ] 5. The triage-speed data views (failure-first, one-line status, defect grouping, duration outliers)
- [ ] 6. Review, commit, archive
