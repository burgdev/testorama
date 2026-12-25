# security delta

## MODIFIED Requirements

### Requirement: Browser-driven security regressions run in CI
The repository SHALL run, in CI (chromium-only), real-browser
regressions against the real web/src tree: ingestor-controlled URLs
never bind javascript:/data: hrefs (and the payloads never execute,
under the shipped CSP variants AND without any CSP); stored widget
tooltip options render richText with no injected DOM; and the served
CSP is byte-equal to the shipped go and nginx policies (both carrying
`script-src 'self'`, with inline execution actually blocked).

The href-sink regression SHALL mount BOTH report href-sink surfaces —
the report menu's External report entry (`report.url`, read with the
menu open) AND the lazily-mounted
Meta tab links section (`report.links`) — asserting that hostile schemes
render as inert non-anchor elements while a legitimate `https:` control
link renders as a visible anchor, so neither an unvisited tab nor an
over-blocking guard can pass vacuously.

The stored-widget tooltip regression SHALL exercise BOTH sanitizer
legs on stored `verdict-pie` widgets carrying `renderMode: 'html'`:
one carrying the run-6 `javascript:` + HTML `formatter` (proving
`EVALISH` rejection falls back to the safe built option) AND one
carrying an HTML-only `formatter` with no `EVALISH` keywords (proving
`hardenTooltip` forces `renderMode: 'richText'` on accepted options).
For each widget, the regression SHALL scroll `<canvas>` into view,
hover a plotted slice, and verify a live canvas `richText` tooltip
rendered (ECharts instance `renderMode === 'richText'`, `confine ===
true`, and visible ZRender tooltip `TSpan` text on canvas) with zero
injected tooltip DOM elements and zero payload beacons.

The no-build transform server (`serve-src.mjs`) SHALL supply a
production `import.meta.env` binding to transpiled `/src/` ESM modules
and SHALL sandbox `/nm/` strictly to the resolved `web/node_modules`
directory (`realpathSync`), supporting symlinked lane checkouts while
refusing any traversal outside `web/node_modules` with `403`.

<!-- synthesized in sync-openspec-specs: scenario — no archived delta carries one -->
#### Scenario: Real-browser regressions gate CI
- **WHEN** CI runs the chromium-only security browser suite
- **THEN** the real-browser regressions execute and fail the build on regression

#### Scenario: Report href-sink surfaces are both mounted and non-vacuous
- **WHEN** the href-sink regression opens the seeded testrun report under `CSP=go`, `CSP=nginx` and `CSP=none` with its Meta tab active
- **THEN** `report.url` (`javascript:`) renders in the open menu as a visible, disabled, non-anchor entry, `report.links` renders `payload-link` (`javascript:`) and `data-link` (`data:`) as inert text and `ok-link` (`https://example.test/report`) as a visible anchor, zero anchors anywhere carry `javascript:`, `data:` or `vbscript:` hrefs, and clicking any slipped payload anchor opens zero popups and fires zero beacons
- **AND** bypassing `safeHref` reds the cell with hostile anchors bound and popups opened on click

#### Scenario: Stored widget tooltip options prove both sanitizer legs on canvas richText
- **WHEN** the tooltip regression opens the seeded dashboard under `CSP=none` and `CSP=go` and hovers the plotted donut ring of both `w-hostile` (run-6 `javascript:` + HTML payload with `renderMode: 'html'`) and `w-hostile-html` (HTML-only payload without `EVALISH` keywords with `renderMode: 'html'`)
- **THEN** both widgets render visible canvas `richText` tooltips (`renderMode === 'richText'`, `confine === true`, visible ZRender tooltip `TSpan` text on `<canvas>`) with zero injected DOM elements (`#tooltipPayloadLink`, `#tooltipHtmlImg`, `img[src="x"]`), zero payload beacons (`tooltip-img-ran`, `tooltip-link-ran`, `tooltip-html-img-ran`), and zero console errors
- **AND** dropping `sanitizeOption` in `WidgetRenderer` reds both widgets (`renderMode: 'html'`, DOM injection, and `tooltip-img-ran` firing under `CSP=none`), and dropping `hardenTooltip` in `metricCharts` (while keeping `walk()`) reds `w-hostile-html` (`renderMode: 'html'`, DOM injection, and `tooltip-html-img-ran` firing under `CSP=none`)

#### Scenario: The transform server supplies production import.meta.env and sandboxes node_modules
- **WHEN** `serve-src.mjs` serves `web/src` to Chromium over either a real or symlinked `web/node_modules`
- **THEN** modules reading `import.meta.env.DEV` mount cleanly in production mode with zero runtime errors, `/nm/` imports under the resolved `web/node_modules` directory serve `200`, and `/nm/` path traversals outside `web/node_modules` are refused with `403`
