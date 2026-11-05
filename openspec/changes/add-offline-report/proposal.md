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
   machinery already walks URL trees).
2. **THE DATA SOURCE FIX**: the TUI currently fetches
   /report/awesome/data/test-results/{id}.json — the AWESOME viewer's
   synthesized document. This is a parity dependency. The TUI should
   read OUR data: either (a) a /api/v1/.../results/{id}/document
   endpoint returning our native synthesized doc, or (b) the TUI builds
   its step tree client-side from the results API (the data is already
   there — steps, attachments, error). Option (a) is one server route;
   option (b) is pure client-side. Either way: zero awesome-path
   coupling.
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
