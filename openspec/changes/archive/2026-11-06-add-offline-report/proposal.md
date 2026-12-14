# Offline report viewing: testo tui PATH (no server)

## Why

The user: "Should work without any server or so." The TUI should open
a local allure results dir (or report dir) directly — the fastest loop
for local development: run tests → testo tui ./allure-results → browse.
Also: "Why do you use report/awesome/data? Should not have awesome
dependency." The TUI reads the vendored viewer's synthesized document
today — the fix is OUR canonical endpoint, shared by TUI and web.

The user also asked: "Do we need sqlite for an offline report? Or can
we have it in memory? Might be an issue if too large." ANSWER: SQLite
— the synthesizer already loads ALL ResultRows into a memoized
Snapshot (store.go:280), so the memory cost is the snapshot, not the
DB file. A disk-backed scratch DB adds zero RAM; a pure in-memory path
would need a second ingest sink + a second store behind the synthesis
(duplicating case resolution, stats, history — the drift we avoid).
At 16k results the snapshot dominates either way.

## What Changes

1. **THE RESULT-DOCUMENT API** (shared by TUI + web):
   GET /api/v1/projects/{p}/testruns/{run}/results/{rid}/document
   + GET /api/v1/projects/{p}/testruns/{run}/results/{rid}/attachments/{hash}
   Both reuse handleResultAttachments' project-scope + run-visibility
   checks (NOT the viewer guard); the synthesis is already callable
   (Synthesizer.SnapshotFor → Snapshot.Data) — a thin handler. ETag
   from Snapshot.ETag() + If-None-Match (the lazy-fetch gain on
   revisit). OpenAPI entries + a golden test pinning the wire shape
   (the conformance_test pattern). Adversarial tests: cross-project
   run id, read-only key, hidden run. The old /report/awesome/data/
   routes STAY (the vendored viewer needs them — additive, not breaking).
2. **THE TUI SWAP**: reportDataPrefix → the new document endpoint;
   attachmentPath → the new attachments route. The TUI parser does NOT
   reshape (the document is byte-identical to awesome today — any
   reshape is a separate change). Modernc sqlite already in go.mod (no
   new dep for the CLI).
3. **OFFLINE MODE** (testo tui PATH): a scratch DIR (os.MkdirTemp)
   holding the SQLite file + a blobs dir (ingest needs storage.Storage);
   ingest in-process; synthesis in-process; the same views render.
   Removed on every exit (defer + SIGINT/SIGTERM handlers) + a
   stale-dir sweep on boot (the user's law: "just make sure sqlite is
   removed again on crash or close app"). RSS target: 16k results,
   ≤512 MB (measured; a lazy-ResultRow follow-up if exceeded).
   URL mode (testo tui https://...): rides the importfmt URL-tree
   walk; DEFERRED to a follow-up (the local-dir mode is the core).
3b. **WEB OFFLINE (testo report PATH)** — the user: "Since we do
   server side stuff with a report we need to serve it also in the
   offline version (just internally), and cannot generate a static
   report, like allure awesome can?" The composed viewer is
   server-driven BY DESIGN (RSQL filters, per-result lazy detail,
   live SSE) — offline web mode runs the same scratch-dir
   ingest+synthesis behind an ephemeral HTTP listener on
   127.0.0.1 with a random port serving the embedded SPA + the document
   API; `--open` launches the browser; cleanup identical to 3.
   allure-serve parity, with OUR viewer.
3c. **STATIC AWESOME EXPORT (testo report --export DIR)** — the
   user: "But we could generate an awesome static report?" YES: the
   synthesizer already emits the A2 data files the vendored shell
   loads (what /report/awesome/ serves today) — the export writes
   those synthesized files + the vendored shell dist into a static
   folder: allure-generate parity, hostable on any static server or
   CI artifact (file:// is NOT supported — same limitation as
   `allure generate`, which needs `allure open`/a static host).
   Scope honesty: the static export carries the A2 data model only
   (no Testorama-only surfaces — no compare, no triage, no verdicts
   beyond the A2 model); attachments copy from blobs (large at 16k —
   same as Allure itself).
4. **SPEED**: virtualized rendering (the viewport's rows build strings,
   not the full list — a Go render-cost test at 16k with generous
   thresholds); a deterministic 16k fixture generator (seeded, with
   steps + attachments). The web's upfront cost is the tree/list
   payload (the detail is already per-result) — a measured follow-up
   after L1 (the v3 detail rework) lands.
5. **TRIAGE DATA VIEWS** (speed-of-insight): failure-first landing,
   one-line status bar, defect-aware grouping, duration outliers.

## Sequencing (against add-report-v3)

(a) The Go endpoint + OpenAPI + golden + adversarial tests — independent
of v3. (b) The TUI path swap — after v3-L1 (both edit internal/tui).
(c) The web swap — after v3-L1 (both edit the detail component).
(d) The offline ingest — after the endpoint (it calls the same synthesis).
(e) Virtualization — last. Check: no route collision with C3's pairing
API (also under /api/v1/projects/{p}/testruns/{run}/...).

## Tasks

- [x] 1. The document + attachments API (handlers, ETag, OpenAPI golden, adversarial auth tests)
- [x] 2. The TUI path swap (reportDataPrefix → the API; after v3-L1)
- [x] 3. The web detail-fetch swap (after v3-L1)
- [x] 4. Offline mode: testo tui PATH (scratch dir + ingest + synthesis + cleanup + stale-sweep)
- [x] 4b. Web offline: testo report PATH (ephemeral 127.0.0.1 listener + embedded SPA + --open)
- [x] 4c. Static awesome export: testo report --export DIR (synthesized A2 data files + vendored shell; docs note file:// unsupported)
- [x] 5. The 16k fixture generator + the virtualized-rendering test
- [ ] 6. The triage views (failure-first, one-line status, defect grouping, duration outliers)
- [ ] 7. Docs how-to + zensical nav + specs deltas
- [ ] 8. Review (sonnet-5.5), fix round, commit, archive
