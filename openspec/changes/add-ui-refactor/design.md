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

**D0 — Two packages, three surfaces.** `@allurereport/web-awesome`
(published, Apache-2.0, 3.16.0 — the vendored version) is the full
Awesome Report app: SolidJS + signal stores, own router with native
single-test deep-linking, SCSS palette/vars/day/night theming. It is
NOT component-interoperable with Vue. Therefore: (a) the FULL report
in the dialog boots web-awesome in-app against our API-served datasets
— spike task first; the proven `?embed=1` iframe is the fallback if
the built app resists in-container booting; (b) the test-detail pane
composes `@allurereport/web-components` (the design system web-awesome
is built on — Vue-interop via thin mount adapters) plus TestOps glue
(triage actions, links, metrics sparkline); (c) the standalone
`/testruns/{id}/report/` URL stays server-vendored for shareable,
JS-free contexts and the external-link button.

**D0.1 — Version pairing.** `web-components` (3.22.1) and `web-awesome`
(3.16.0) drift; they are pinned as a PAIR and the palette-parity test
(from add-web-brand) extends to pin both — upgrading either re-runs
parity + visual gates.

**D1 — Compose, don't duplicate (the pane).** The pane mounts
`@allurereport/web-components` exports through thin Vue adapter
components (imperative mount into a `ref` container + prop->render
bridging — they are JS components, not custom elements). The barrel is
enumerated at implementation start; every pane widget (test-result
card, steps/tree, labels/properties, attachments, code viewer) that
has a package counterpart is replaced by it; hand-built duplicates
(`StepTree`, the property list, attachment handling) are deleted.
Anything genuinely missing stays custom, recorded in design notes.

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

**D6 — Extensible detail surfaces (the pane's glue owns the data).**
Two built-in extensions ship with the refactor, both on registries so
future renderers/filters are additive:

- **MIME/result-dispatched attachments**: `TorAttachment` consults a
  renderer registry BEFORE the default web-components `Attachment` —
  an attachment carrying metric refs (from the snapshot's `testorama`
  metrics block; the `+metrics` MIME marker is dropped at serving, so
  the block is the source of truth) renders an inline chart + raw-data
  toggle (reuses the lazy echarts chunk); unknown types fall through to
  the default renderer. Future: HAR, diff, structured-log viewers —
  and plugin-registered renderers once the plugin system exposes a UI
  hook (js-actions-ui synergy).
- **Dimension-filtered history**: the pane's History tab gains filter
  chips over the label/env/param vocabulary (platform, serial number,
  environment) shared with the FilterBuilder and metrics group-by —
  driving the existing results filter API, so filtering is
  server-side, and rows stripe by the selected dimension. Same
  vocabulary, one mental model across filters, metrics, and history.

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
