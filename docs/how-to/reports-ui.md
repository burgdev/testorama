# Read reports in the UI

Selecting a test run opens **the report** directly: a two-panel,
Allure-grade surface — the results tree on the left, the selected test's
details on the right. There is no Reports section in the navigation and
no interstitial step: the report is where a run opens, at

```
/projects/{project}/testruns/{id}/report/
```

Selecting a test puts its id in the URL hash —
`…/report/#<result-hash>` — so any view of a run is shareable, and the
hash is exactly what back/forward and history deep-links use.

This guide covers the report layout, the filters, the run overview page,
and what works with external (link-mode) reports.

## The two-panel layout

**Left panel** — the only header (the run's title, verdict, lifecycle
and a 3-dot menu with *Open in Allure*, *Full size*, *Open external*
and *Hide run*), then:

- **Run-summary tabs** — *Summary* (pass rate + status counters, the
  flaky/new/known chips and the run's rendered links), *Infos* (the
  run's properties), *Defects* (defects linked to this run's failing
  cases), *Attachments* (attachments on the failing results). Each tab
carries an icon and a count badge; the panel is height-capped so long
lists scroll inside it, never push the tree. The verdict/finish story
lives in the header itself — there is deliberately no *Result* tab.
- A **search bar** that carries tags *inside* it: plain words match
  test names, `key:value` tokens (or the tag menu's picks) match the
  run's labels.
- **Quick filters** — Retry, Flaky, and a Transition dropdown
  (New / Fixed / Regressed / Malfunctioned, derived from each case's
  prior-run outcome).
- The **status counts row** (Total / Failed / Broken / Passed /
  Skipped) — click one to filter.
- **Order** (run order by default) and the **tree** with its
  hierarchy dropdown (Suites, Behaviors, Packages, Files, or any label
  key — the project's report-settings default applies). Changing the
  order re-sorts the tree **live** — open branches re-slot in place,
  no close/reopen.

**Right panel** — the selected test's details at full height, with
prev/next (`←`/`→` work too) and an `n / total` counter top right. With
nothing selected it shows a big *Select a test* empty state.

The tree opens **level 1** automatically, and when the run has a
failure it opens down to the first failed or broken result.

## The flat list

Search, a Transition filter, or picking **Flat** in the hierarchy
dropdown replaces the tree with the flat list — one row **per test**:

- A retried test collapses to its **last attempt** (start-time rule):
  the row carries that attempt's status and duration, a small
  **retry badge** (⟳ + the number of earlier attempts) beside the
  duration, and the test's **full ID** (`fullName`) as a small
  monospace subtitle under the name.
- The **Retry** quick filter reads the case level — it shows tests
  *with* retries, and the pager walks the collapsed rows.

## Live runs update as results stream in

While a run is live, the report rides the server's event stream: every
newly ingested result (and each counter tick) triggers one debounced
true-up — the counters, the flat set, the defect links and every open
tree branch re-read in the active order, so rows slide into place as
results arrive. The selection and your open branches are never yanked;
reconnects (proxies stripping SSE) true up through the same path.

## Beyond the two panels

- **Full size** (⤢) opens the details alone in a centered dialog.
- **Open external** renders one test's details on a chrome-free page —
  `…/report/external/{resultId}` — made to be sent to someone.
- **Open in Allure** opens the vendored Allure Awesome report for the
  same run, served with Testorama's theme tokens: the same run, the
  upstream rendering.
- **History deep-links**: every history entry (in a test's History tab,
  or the dots beside its status) opens the *exact same test* in the
  target run — the link carries `#<result-hash>`.
- **History power** (report v3): each attempt shows its **date**
  (absolute, the relative age on hover), and the toolbar filters the
  loaded attempts **client-side** with the same token grammar as the
  filter bar — `status==failed`, `label.platform==Elara`, a run
  property like `build.name==nightly`, or a date range
  (`created=ge=2026-11-01;created=le=2026-11-05`). The **columns**
  picker chooses which labels and properties render per attempt, from
  the union across the history's runs (runs can carry different
  keys); chosen labels double as one-click filter chips. The choice is
  yours alone and persists per project.

## Hiding a run from the report

The 3-dot menu holds **Hide run** (never delete — deletion lives on the
run overview). Hiding always asks first, then navigates back to the run
overview; maintainers unhide under `?show=hidden`.

## The run overview

The **Overview** button (top-left of the report) opens the run's
management page: identity cards (summary, trend, environment,
executor), the properties strip, and the results table with per-result
hide, status/flaky filters, search and two-row compare picks. Clicking
a row opens the report with that test selected.

Test runs that point at an **external report** and carry NO results
(uploaded with a link only) show a link card instead — Testorama never
proxies or embeds third-party reports. When the run HAS results and an
executor `report.url`, the composed view renders and the url shows as a
quiet **External report** chip in the header (embedded mode wins;
fix-link-mode-default).

## Metrics inside the report

If the project extracts [metric history](metrics.md), results that
carry metrics show a **Metric history** card inside their details —
a sparkline of the case's series with this run highlighted, plus a
*View series* deep link to the full metrics page.

## Theming

The report follows Testorama's theme toggle — light and dark — and uses
the Testorama accent for links, selection and focus. Status colors stay
**Allure-true** (failed red, broken salmon, passed green, skipped gray)
so reports read identically to upstream Allure.

## Keyboard and a11y notes

- Tree rows take focus: `↑`/`↓` walk rows, `→`/`←` expand and collapse,
  `Enter` selects; `←`/`→` on the details pane page through tests
  (prev/next).
- The run-summary tabs are a WAI-ARIA tab strip (`role=tab` /
  `role=tabpanel`); the detail's collapsible meta sections are real
  buttons with `aria-expanded`; the filter toggles carry `aria-pressed`;
  dialogs are `role=dialog` with `aria-modal` and `Esc` closes them.
- Reduced-motion preferences collapse every transition to an instant
  state change.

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

## Old report links

Report URLs used to live at `/testruns/{id}/report/` (the server's
report namespace). Those still work: the server keeps serving the
namespace (the vendored Awesome viewer, its data files, and artifact
negotiation), and app visits there redirect to the project-scoped
report URL — bookmarks keep working, `?layout=single#rid` included
(it maps onto the chrome-free external page). See
[report styles](report-styles.md) for the namespace's contract.
