# Fix the suggestions surface: the run's pending suggestions, their links, and the confirm flow

## Why

The owner's two connected reports (2026-11-17):

1. *"I still don't see defect suggestions. I have a test run which fails,
   but no defects, is this possible?"* — YES, and the UI never says so.
   Defects are CONFIRMED entities: a failing run whose failures matched no
   confirmed defect generates fingerprint SUGGESTIONS (the registry's
   "suggested" queue rows) pending triage confirmation. The test-detail
   Defects tab's "suggestions" section (landed 9f2219d) lists only MERGE
   candidates into this run's EXISTING defects — a run with zero confirmed
   defects renders an empty tab ("its failures triaged clean or still
   unconfirmed") while its pending suggestions sit invisible in the queue.
   Reproduced live on the owner's data: run `run_01M7MBMZB936GBHPXXGXEDE0QZ`
   (1 failed + 1 broken) shows zero defects and zero suggestions on the
   tab, while two open suggestions (`ceeb2bef…`, `0398ac85…`) carry 26 of
   that run's failure rows.

2. *"Defect link (e.g. …/defects/dfc_01M7MPBE8NM545VSDBCFBVMMZF) does not
   work"* — verified live: that defect id exists nowhere in the database
   (never minted into `defects`; no occurrence, link, or triage row names
   it), so the honest "Defect not found" pane renders — the URL surface
   itself is sound. The wrong space segment in the pasted example
   (`/spaces/avantgarde/` — no space carries that slug) heals server-side
   to the canonical (`/spaces/testing/`); our link builders read
   `projectParams` (route segment or the listing's spaceId) and are
   correct. The underlying complaint is the same gap as (1): the owner
   expected the failing run's failures to BE defects (or visible
   suggestions with working surfaces), and neither showed.

## What changes

### The queue API gains a run dimension

`GET /api/v1/projects/{project}/triage/queue?testrun=<id>` scopes the
feed to the suggestions claiming failures IN that run: fingerprint-kind
rows whose stored fingerprint equals a failed/broken result's fingerprint
computed under the project's effective config (the matcher's own tier-2
law); scope-kind rows whose case carries a failed/broken result in the
run. Each row answers `runOccurrences` (how many of the run's failures
ride it). A run with no failures answers the honest empty list.

### The run's Defects tab lists its PENDING suggestions

Beside the confirmed defects, the tab lists THIS RUN's pending
fingerprint suggestions (state=open): the sample message, the per-run
occurrence count (`N in this run · M total`), the confidence/candidate
mark for message-tier rows. Each row links to the suggestion's own
surface (the registry's `?s=` detail deep link) and keeps the registry's
confirm tier law: a T0 row (single occurrence, no merge candidate)
confirms in place — one click creates the defect, attaches the failures,
and the tab's lists update live (the new defect appears among the
confirmed rows); a tiered row routes to the registry detail where the
consequence strip lives (never a second strip implementation).

The tab's empty state answers the owner's question verbatim-in-meaning:
a failing run with no confirmed defects says its failures pend as
suggestions (and lists them), not just "still unconfirmed".

### The URL-truth law, pinned for every state and subject

- A `/defects/{id}` URL renders the detail for a defect in EVERY state
  (the detail fetches by id; the registry feeds are open+closed by
  design) and answers an honest not-found pane for an unknown id —
  pinned with tests, no behavior change needed.
- A suggestion's own URL (the registry route's `?s=` channel) renders
  its detail on a cold deep link with the confirm action available —
  pinned with tests.
- The defect links' space segment source stays `projectParams` (the
  route's own segment, else the listing's spaceId); the server heals a
  foreign segment — audited live, no change.

## Impact

- Specs: `report-surface` (the Defects tab requirement grows the pending
  lane + confirm), `triage-defects` (the queue's run dimension).
- Code: `internal/triage` (the run-scoped listing), the server route +
  openapi param doc, `web/src/views/TestRunReportView.vue` (the tab),
  registry helpers reused as-is.
- Docs: the defects how-to page grows the run-tab triage story.
