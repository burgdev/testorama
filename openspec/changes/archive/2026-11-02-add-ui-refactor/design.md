## Context

The UI has three surfaces showing the same test: the custom Vue
`ResultReportPane`, the vendored full-report viewer, and the runs list.
The pane duplicates components that already exist in
`@allurereport/web-components` (v3.22.1) — the official Allure design
system, already a dependency, already half-adopted (icons via
`allureIcons`, status palette hexes, and brand.css mirroring its
light/dark variable blocks). The components themselves were never
imported.

## Goals / Non-Goals

**Goals:**

- Reuse-first: build the detail pane FROM the package's components;
  custom Vue exists only as composition glue.
- Allure-first look, Testorama brand — via the package's own CSS
  variable layers, not forks.
- One detail layout across the pane and the vendored report mount.
- Fix broken attachment viewing by adopting the package's
  `Attachment` component.

**Non-Goals:**

- Replacing the vendored full-report bundle (it stays byte-identical,
  themed by the same variable overrides).
- Forking or vendoring the package (dependency, pinned).

## Decisions

**D0 — Hybrid surfaces (user direction, round 2 — post-spike).** The
spike proved in-container boot unshippable for both zoom levels (one
`#app` + one `window.allureReportOptions` per document; dialog and pane
are CONCURRENT — see Implementation notes). The mix:

- **Full report = the wrapped viewer** (same-origin iframe of the
  server-vendored mount, behind `ReportViewer.vue`). The report DIALOG
  starts in SPLIT view — docked side-by-side with the runs context
  (~50%) — with fullscreen as the toggle; external link unchanged.
- **Test-detail pane = custom, composed from
  `@allurereport/web-components`** (the design system web-awesome is
  built on): no full-report boot per row — one API fetch renders the
  detail (status header, properties, error, steps, attachments via the
  package's own components; `Attachment` fixes inline opening; metric
  sparkline keeps its slot). Same design system = viewer-consistent
  look without being the same app.
- **Standalone `/testruns/{id}/report/`** keeps the viewer — and the
  SERVED SHELL carries the brand tokens itself (a style block with the
  same computed values the wrapper injects inline), so the external
  viewer follows our colors with nobody owning the frame. Negotiation
  (uploaded `report_snapshot` artifact takes over) unchanged.
- In-container remains possible future work ONLY behind an upstream
  mount API (`mount(target, options)`); the catch list for any attempt
  is recorded here: pushState/replaceState, popstate/hashchange,
  fetch/XHR remap, title writes, scroll locks, CSS bleed, localStorage
  keys, listener teardown — and single-instance stays the hard wall.

**D0.4 — Report styles: a /report/{style}/ namespace (user decision,
round 4).** Styles are short, meaningful, extensible nouns:
- `/testruns/{id}/report/testorama/` — OUR composed view (the DEFAULT):
  no hash -> full report with test selection (tree sidebar on the
  results-tree API + list + detail, Awesome-like); `#rid` -> the FULL
  report with that test selected (Awesome's own hash semantic — parity
  by construction); `?layout=single#rid` -> detail-only (the pane
  component standalone). Tabs: Overview (setup / run steps / teardown —
  all three stage groups + attachments inline), History (ours, with the
  D6 dimension filters), Retries, Metrics, Attachments.
- `/testruns/{id}/report/awesome/` — the vendored web-awesome app
  (today's mount, relocated; always available — free, Allure-first).
- Future styles are additive (`table`, `agent`, ...) — each a route
  segment, never a fork.
- Base `/testruns/{id}/report/` -> artifact takeover wins, else the
  testorama style.
- `/testruns/{id}/report/compare-awesome-testorama/#rid` — dev-only
  parity page: Awesome and ours side-by-side, same hash (two frames;
  trivially removable). The bare `compare` segment is RESERVED for
  future comparison features (e.g. result-compare) — the parity page
  answers only at its full name.
One implementation, three mounts: pane, dialog, and the testorama
style share the composed components.

**D0.3 — Composed viewer is the product direction (user decision, round 3).
** The long game: OUR report surfaces are composed from
`@allurereport/web-components` (the hard rendering parts — primitives,
theming, Attachment/CodeViewer/Tree/Timeline/Tag/StatusLabel) with OUR
integration (SPA routing, FilterBuilder vocabulary, tree API, metrics).
Staged:
- Now: detail pane composed (in flight); standalone /report/ keeps the
  vendored web-awesome app (branded via shell tokens, artifact
  negotiation unchanged).
- Next: the composed pane grows into a composed full-report SPA view —
  tree sidebar on the results tree API (landed), stats header
  (Counter/StatusLabel), Timeline component, categories from our data.
- Swap the standalone URL to the composed view at honest parity
  (search/filters/i18n assessed); web-awesome remains for uploaded
  artifact reports and as reference. End state: one codebase, one
  theming, custom attachment viewers everywhere, no iframe.
Not a fork: the library is a pinned dependency; we never modify it.

**D0.1 — Version pinning.** web-awesome is pinned (3.16.0);
`@allurereport/web-components` remains a dep for icons/palette only.
Upgrades re-run palette parity + visual gates.

**D0.2 — TestOps glue lives AROUND the viewer.** Triage actions,
link-template buttons, and metrics entries compose at the CONTAINER
level (header/toolbar chrome above/beside the wrapper), never inside
the viewer. Where behavior must reach INTO the viewer, the proven
augmentation hook applies (metric-s2's fetch+XHR pre-bundle hook:
`createElement`/`textContent` DOM injection, no fork) — that mechanism
is reused for the wrapped mount, giving "View series" cards and future
extensions without touching web-awesome internals.

**D2 — Brand through their variables.** The package themes via layer-2
CSS custom properties; our `brand.css` already mirrors those blocks.
Testorama's tokens (teal accent ramp, elevation, IBM Plex) are applied
by overriding those variables in our app root AND injected into the
vendored report mount via the existing nonce'd shell — one override
set, both surfaces. Allure-true status colors (failed/broken/passed)
stay untouched.

**D3 — Lazy-load the pane.** The package is already in the dependency
tree; importing its components must not grow the main chunk — the
detail pane route-chunks like `MetricHistoryPanel` (echarts precedent:
609KB lazy, main unchanged).

**D4 — Attachment viewing = package component.** The current broken
inline open retires; `Attachment` renders through the served
attachment mount with correct content types.

**D6 — Extensible surfaces, without forking.** With one high-level
viewer, extensions attach at three sanctioned seams (never inside
web-awesome internals):

- **Augmentation hook** (proven in metric-s2): the pre-bundle fetch
  hook injects DOM via createElement/textContent — "View series"
  cards, and metric-attachment chart cards (keyed off the snapshot
  metrics block; `+metrics` MIME marker is dropped at serving, so the
  block is the source of truth) render from the lazy echarts chunk.
- **Container chrome**: TestOps toolbar (triage actions, link buttons,
  dimension filters) above/beside the wrapper.
- **Server-side filtered synthesis**: dimension filters (platform,
  serial, env — the label/env/param vocabulary shared with the Filter
  Builder and metrics) pass a query param to the synthesis, producing
  a filtered dataset for the viewer — filtering stays server-side and
  the viewer stays untouched.

**D7 — Tree grouping stays server-side.** Grouping (suite/behaviors/
package/file/any-label) is an API concern (counts + verdict mix per
node, lazy children); the tree UI may reuse the package's `Grid`/
tree primitives where they fit, but scale lives in the server.

## Risks / Trade-offs

- **Package component gaps**: some pane widgets may have no package
  counterpart — glue stays; enumerated honestly at implementation.
- **Minified barrel ergonomics**: the package ships bundled exports;
  discovery (names/props) is an implementation-task with the package's
  Storybook/docs as reference.
- **Version pinning**: statusPalette hexes and icon sets must track the
  pinned package version (upgrade = re-verify palette parity test).

## Server-slice decisions (implementation, slice 1)

**D8 — Report-snapshot serving = zip download, never extracted.**
The brief's two sanctioned options were extracted-under-temp serve or
zip-download. Decision: **zip download** at the mount root (and its
`index.html` alias), inert by construction (`attachment` disposition,
`nosniff`, `default-src 'none'`, content-addressed ETag). An extracted
serve would execute arbitrary uploaded HTML/JS on OUR origin (stored
XSS against viewer sessions — the spec-06 rule "user HTML is never
rendered inline from our origin" exists for this class), and a
functional pre-generated report needs its scripts, so a
script-blocking CSP would render a blank page anyway. The download is
the honest as-is serve: byte-identical round-trip, which is the
artifact requirement's own wording ("downloadable … bytes round-trip").
Sub-paths below the mount answer 404 naming the snapshot. The per-
result viewer mount is NOT negotiated (single-result datasets are
synthesized by definition). The seam is one function —
`Synthesizer.ReportArtifact` — swapping in a hardened static serve
later (e.g. a sandboxed sub-origin) is one branch.

**D8.1 — Provisional snapshot link contract.** add-remote-import (the
artifact's producer) has not landed; zero migrations were spent. A run
carries a snapshot iff the testRun property `report_snapshot` names a
content-addressed storage key AND that key is registered in
`upload_files` FOR THAT RUN (ownership: storage keys are global and
guessable-by-hash, so a property alone would let a project-A uploader
link a foreign blob into their run). A link failing ownership or
existence is a STALE link — explicit 404 with guidance at the mount,
never a silent fallback to the synthesized viewer (status would
otherwise disagree with the mount). When the import lane lands its
artifact registry, `ReportArtifact` is the single swap point.

**D9 — Tree semantics.** Grouping runs server-side over the indexed
`test_labels` joins (mirroring the metrics group_by machinery); levels
are fixed per grouper (`suite` = parentSuite/suite/subSuite,
`behaviors` = epic/feature/story, `package`/`file`/any-label = one
level); after the last level the children are result leaves. One level
per request (`?node=`), nodes addressable by an OPAQUE escaped path
(`/`-joined group values with backslash escapes — empty values escape
as `\e` so an "Unknown" chain never collapses onto the root). The tree
shows latest attempts only (retry chains stay per-result detail — the
viewer's own tree semantics); multi-value labels group under the
lexicographically first value so per-node counts stay
one-result-one-count. Unknown groups (missing labels) sort last.
Filter-empty nodes 404 (`tree-node-not-found`) — the client refetches
the root when its filter moves. Children cap 200 default / 1000 max,
with `truncated` + `totalChildren` (counts per node are pre-cap over
the full subtree).

**D10 — Filtered synthesis is a derived view.** `?dims=` (bare
key=label-or-param; `label:`/`param:`/`env:` prefixes; env is run-level)
builds a derived snapshot per request sharing the memoized build —
filtered ETags carry the filter digest (no 304 aliasing across filter
sets), status aggregates on the filtered path derive from the filtered
set (the run's own counters would over-count), and the unfiltered
default returns the memoized snapshot unchanged — byte-identical by
construction (pinned by tests). Trend/history stay run-level: a filter
narrows the run's tree, it does not fabricate a different history.

## Implementation notes — web slice (slice 1)

### Spike outcome (task 0): in-container boot renders, but is unshippable — iframe engine shipped inside the same wrapper boundary

A genuine in-container attempt was made against the real pinned build
(`@allurereport/web-awesome@3.16.0` added as a dep; its `dist/multi` is
byte-identical to `internal/reports/vendor/awesome`), booted inside the
live SPA document against the demo server's synthesized datasets, driven
in a real browser (evidence: `.demo/shot-*` captures + console/network
traces, 2026-11-02):

- **What worked**: the full report renders inside the SPA document —
  boot needs (a) lending the global `#app` id to a viewer container (the
  bundle grabs `document.getElementById("app")` at eval time), (b) a
  document-wide `<base href="/testruns/{id}/report/">`, (c)
  `window.allureReportOptions` (one per document), and (d)
  `window.allureReportDataReady = true` after the bundle loads (its data
  layer polls that flag every 30 ms — the shell contract).
- **What breaks it** (all three are structural, in the pinned build):
  1. **Router hijack**: the viewer drives the SHARED `window.location`
     via `pushState` resolved against the `<base>` — clicking one test
     rewrote the SPA URL from `/projects/demo/testruns/{id}?r=…` to
     `/testruns/{id}/report/spike-awesome?lid=…#r2a1072…` (observed):
     out of the SPA's route space, destroying the deep-link/runs-context
     requirement, back-button interleaving, and reload semantics.
  2. **No second instance**: one global `#app` mount, one options
     object, one `<base>` per document — the dialog + pane contract
     (D0's two zoom levels, concurrently) is impossible.
  3. **No dispose boundary**: the bundle is a boot-once IIFE; window
     listeners (popstate/hashchange/pushState/replaceState) outlive any
     container teardown.

  Fixing any of these means history-API interception, base-tag juggling
  and global lending — fork-level surgery D0 forbids. **Engine = the
  proven same-origin iframe** of the server-vendored mount, wrapped by
  `web/src/components/report/ReportViewer.vue` — the component boundary
  is identical either way; a future engine slots behind the same props.
  The spike dependency was **removed** after the verdict (the runtime
  source stays the server-vendored 3.16.0 build; re-add the pinned dep
  if an in-container engine is re-attempted).

### Slice-1 implementation decisions

- **One wrapper, two zoom levels** (`components/report/`): `ReportViewer`
  (iframe + loading + theme/brand sync), `ReportDialog` (custom
  body-level overlay — fullscreen toggle, `target=_blank` standalone
  link, Esc/backdrop/✕ close, focus return), `ResultViewerPane` (the
  single-test pane: container-level toolbar per D0.2 + the viewer on its
  **native single-test deep-link** `…/report/#{resultId}` — it boots
  straight into the test detail, tabs/metric card included). All lazy
  chunks (D3): ReportViewer 0.87 kB, ReportDialog 2.07 kB,
  ResultViewerPane 2.77 kB; main chunk unchanged (445 kB, echarts still
  lazy at 613 kB).
- **Hand-built pane retired**: `ResultReportPane.vue`, `StepTree.vue`,
  `AttachmentChips.vue` deleted (last consumers gone); metric sparklines
  retire with it — the **metric-s2 hook keeps working inside the wrapped
  viewer** (it lives in the served shell; verified: the "View series"
  card + `?embed=1` mini-plot render in the pane, both themes).
- **Theming (task 5)**: the served shell's brand.css rebinds accents
  with a plain `:root` block, which LOSES to the viewer's own
  `:root:not([data-theme=dark])` blocks (the same specificity trap
  web-side brand.css documents) — measured indigo `rgb(47,95,197)` in
  the frame. Fixed from the wrapper (web zone): `viewerTheme.ts` writes
  the app's **computed accent tokens as inline custom properties** on
  the viewer's `<html>` (inline beats every stylesheet rule; the brand
  ramp rides along so `var()` references resolve). Verified teal
  `#046c73` light / `#27ca85` dark in dialog + pane; statuses never
  touched. **Flag for the internal/server lane**: the served
  `internal/reports/assets/brand.css` needs the specificity-correct
  selectors for the standalone URL (out of this slice's zone).
- **Per-pane scroll (task 4)**: pane is a fixed-height column
  (`calc(100dvh - 88px)` = sticky 16 + topbar 48 + content padding 24);
  the viewer scrolls inside its own frame. Pinned by
  `tests/scrollLaw.spec.ts` (jsdom does not apply SFC styles and vitest
  stubs CSS — even `?raw` — so the spec pins the overflow model at its
  source: raw style text of base.css/App.vue/detail/dialog + DOM
  structure: body-level fixed dialog, in-pane frame). Browser-verified:
  no document-level scrollbar on run detail, pane open, dialog open.
- **Attachment open (the reported bug) — verified, NOT fixed by this
  slice, root cause is server-side**: the viewer requests
  `data/attachments/{hash}.png?attachment` (mime extension appended by
  the pinned build); `internal/server/routes_reports.go` serves
  attachments by bare hash only → 404 "Failed to load attachment" on
  BOTH mounts (reproduced; the bare-hash URL answers 200 image/png).
  One-line fix + test belongs to the internal/server lane; flagged.
