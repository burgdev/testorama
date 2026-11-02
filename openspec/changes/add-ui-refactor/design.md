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

**D0 — ONE wrapped viewer, used at the highest level.** `@allurereport/web-awesome`
(published, Apache-2.0, 3.16.0 — the vendored version) is the full
Awesome Report app (built chunks under `dist/multi/`): tree, timeline,
categories, quality gate, AND single-test detail — its router natively
deep-links to one test result. We wrap the WHOLE app once as a Vue
component (container boot: mount the built bundle, dispose boundary,
data fed from our API-served synthesized datasets — the exact files
the vendored mount serves) and use it at two zoom levels: the report
DIALOG (fullscreen toggle + external link) and the PER-TEST pane
(single-test route). We do NOT assemble our own detail pane from
lower-level components — no component surgery, no parallel design
system. Spike first (in-container boot against API data); fallback:
the proven `?embed=1` iframe. **The standalone `/testruns/{id}/report/` URL
joins the one-render model**: the server negotiates — if the testrun
carries an uploaded pre-generated report (the `report_snapshot`
artifact from add-remote-import `--include-report`, or any future
custom-report upload), THAT static report is served as-is; otherwise
the route serves the SPA shell, which mounts the same wrapped viewer
fed by the synthesized datasets. One render everywhere; the
server-vendored mount retires once the wrapper spike proves in-container
boot (it remains the spike's fallback only).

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
