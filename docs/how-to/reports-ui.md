# Read reports in the UI

Every test run carries a full **Allure Awesome report**, rendered by the
same viewer Testorama serves standalone — but it opens **in place**, never
as a separate destination. There is no Reports section in the navigation:
reports live where the results live, on the test run.

This guide covers the report dialog, the single-test pane, the standalone
URL, theming, and what works with external (link-mode) reports.

## Open a run's report

On a test run's detail page (`Test runs → a run`), press **Open report**:

- The report opens in a **near-full-viewport dialog** over the page — your
  filters, selected row, and scroll position in the runs list are exactly
  as you left them when you close it (Esc, the ✕ button, or a backdrop
  click).
- The toolbar carries a **fullscreen** toggle (the report takes the whole
  viewport) and **Open standalone** — the canonical
  `/testruns/{id}/report/` URL in a new tab, same report, shareable.
- Test runs that point at an **external report** (uploaded with a link
  instead of results) open that link in a new tab instead — Testorama
  never proxies or embeds third-party reports.

## The single-test pane

Click any result row in the run's results table: the **right-hand pane
becomes the report viewer locked to that one test** — its native
single-test view, with Overview, History, Retries, Attachments and
Environments exactly as the standalone report renders them. The pane is
deep-linkable: the URL gains `?r={resultId}`, so a colleague opening your
link lands on the same test.

The pane's toolbar (status, test name, timing) is Testorama chrome around
the viewer; everything inside it is the report's own rendering. The
**expand** button opens the same single-test view in the report dialog,
and the external-link button opens it standalone in a new tab.

On narrow screens the pane opens as a modal dialog instead of a side
panel.

### History tab

The single-test view's **History** tab lists the case's attempts across
the project's prior runs (per the run's history policy — see
[report styles](report-styles.md)). Each entry carries the prior
attempt's status, duration and a date derived from its `stop` time
(start+duration fallback, run start fallback for timestamp-less
results) — the same fields the vendored viewer renders dates from, so an
entry never shows *Unknown date*. The synthesized mount also serves
`data/history-trend.json` (the Allure-2 trend-point shape: one point per
prior run, counters + time window, current run last) for trend consumers
that fetch it.

## Metrics inside the report

If the project extracts [metric history](metrics.md), results that
carry metrics show a **Metric history** card inside their single-test
view — a sparkline of the case's series with this run highlighted, plus a
*View series* deep link to the full metrics page. The card is injected
into the report view without forking it, so it appears in the pane, the
dialog, and the standalone report alike.

## Theming

The report viewer follows Testorama's theme toggle — light and dark — and
uses the Testorama accent color for links, selection and focus. Status
colors stay **Allure-true** (failed red, broken orange, passed green) so
reports read identically to upstream Allure.

## Keyboard and a11y notes

- `Esc` closes the report dialog; focus returns to the button that opened
  it.
- The dialog is a proper `role=dialog` with `aria-modal`.
- The viewer inside the frame is fully keyboard-navigable, as any Allure
  report is.

## Serving and caching

The report viewer serves two classes of content with different cache
contracts (the boundary is content-addressing, not media type):

- **Attachments** (`/testruns/{id}/report/*/data/attachments/{hash}` and
  comment attachments) are **content-addressed**: the URL id *is* the
  blob's sha256, and the same hash always means the same bytes. They
  serve `Cache-Control: private, immutable, max-age=31536000` with the
  content hash as the `ETag` — a revalidation (`If-None-Match`) is a free
  `304`, and there is no upload window to worry about. The inline
  rendering set covers png, jpeg, gif, webp, **bmp, tiff, svg** (via
  `<img>`) and mp4, webm, **ogg** (via `<video>`), each served with its
  natural content type; inline SVG additionally carries a script-blocking
  CSP (scripts never run in an `<img>` context, and a direct navigation
  is blocked too).
- **Synthesized report JSON** (widgets, tree, result details, history)
  is rebuilt from the database on demand and always carries a validator;
  the freshness window switches on the run's lifecycle, which the server
  knows exactly:

  | lifecycle | `Cache-Control` | semantics |
  |---|---|---|
  | live | `private, no-cache` | mutable-while-live — store, but revalidate every fetch (`304`s are free; the stamp moves with every ingest) |
  | finished | `private, max-age=300` | bounded-after-finish — the run is frozen; a five-minute freshness window, then revalidation |

  The `ETag` hashes every synthesis input — counters, result sequence,
  case-stats version, history policy, **the run's properties** (so a
  `report.url` or `report.mode` edit moves the stamp immediately), the
  vendored version, and the attachment stamp.

**CDN fronting (opt-in):** by default *every* response is `private` —
shared caches must not retain test artifacts (attachments can be
sensitive). If you front Testorama with an operator-controlled **private**
CDN that should cache and serve attachment bytes, set
`server.public_attachments = true` (or `TESTORAMA_PUBLIC_ATTACHMENTS=1`).
This flips exactly the attachment class to `public, immutable,
max-age=31536000`; synthesized report JSON stays private in both
positions, and authentication applies to every route either way — the
flag is a cache-visibility choice, never an access-control one.

## Troubleshooting

- **"No report available yet"** — the run is still live or has no
  ingested results; reports are derived views, they render once results
  exist.
- **"Failed to load attachment"** inside the viewer — the attachment blob
  may be pruned (retention) or the serving route rejected the request;
  check the run's attachment list via the API
  (`GET /api/v1/projects/{p}/testruns/{l}/results/{r}/attachments`),
  which flags pruned blobs honestly.
