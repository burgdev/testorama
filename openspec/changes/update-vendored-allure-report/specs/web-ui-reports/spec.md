# web-ui-reports Specification (delta)

## ADDED Requirements

### Requirement: The vendored viewer's licence inventory
Every third-party library embedded in the vendored viewer's bytes SHALL be
named in `VENDORED.md`'s licence section with its licence identifier and
its source package, the release's own `*.LICENSE.txt` files vendored beside
the bundles they belong to, and the notice files' names recorded with the
build's checksums. A copyleft marker in the vendored bytes that the
inventory does not name SHALL fail the contract check: the marker list names
the weak and strong copyleft families by their own strings (the Eclipse
Public License and elkjs's `org.eclipse.elk`, the GNU General Public,
Affero and Lesser Public Licenses). A library the owner has admitted by
name under one arm of a dual licence is written under that arm with the
ruling's date.

#### Scenario: The mermaid feature's libraries are inventoried
- **WHEN** the vendored tree carries the `attachment-mermaid` feature chunks
  (elkjs under `EPL-2.0 OR GPL-3.0-or-later`; mermaid, cytoscape, dagre and
  KaTeX under MIT; none with a notice file of its own in the release)
- **THEN** `VENDORED.md` names each with its licence and its source, elkjs
  under the EPL-2.0 arm of the owner's ruling of 2026-12-16, and the marker
  check passes; with one of them left out the check fails on its marker

#### Scenario: The notice files stay beside their bundles
- **WHEN** the vendored tree is compared with the release's static build
  file by file
- **THEN** every `*.LICENSE.txt` of the release is present byte-equal, and
  a bundle naming a library absent from every notice file is caught by the
  marker check

## MODIFIED Requirements

### Requirement: Embedded Allure viewer
The system SHALL serve a vendored, pinned Allure 3 Awesome shell at a per-test run route and
synthesize every data file it fetches from storage/DB, with no report build step anywhere.

PINNED SHALL MEAN THE MATCHING RELEASE: the vendored report is the Allure
Report release that ships the `@allurereport/web-components` version the
web app depends on (`web/package.json`; read from there, never a second
number kept by hand) — today 3.34.1 — taken as the WHOLE, unpruned static
build that release publishes for the Awesome viewer, verbatim. The
release's packaging is the release's to change and the vendoring follows
it, recorded in `VENDORED.md`: since 3.16.1 the viewer is no longer
published as `@allurereport/web-awesome`; it ships inside
`@allurereport/plugin-awesome` (at 3.34.1 as `dist/static/report.tar`: the
`web-awesome` package's `dist/multi` contents, packed by the plugin's own
build). The version lives in ONE place (`VendoredVersion` in
`internal/reports/vendor.go`), echoed by `VENDORED.md`, the recorded fetch
contract and the shell's `allureReportOptions.allureVersion`; a re-vendor
moves all four together.

THE SHELL MIRRORS THE RELEASE'S OWN SHELL. `ShellHTML` produces the shell
the vendored release's CLI writes — `@allurereport/core-api`'s loader
markup, loader styles, favicon and base-URL script, and the options
object with the release's keys in the release's order — with exactly
these recorded deviations and no others: no analytics tags; the
`brand.css` stylesheet link in the head; the per-request CSP nonce on
every inline script; and the `window.allure` shim omitted (no viewer
bundle reads it). The shell's content-security policy admits what the
release's own bytes need and nothing from the network: `font-src` admits
the viewer's embedded fonts (`data:`), because the 3.34.1 build carries
its fonts as data URIs and injects its CSS as styles at run time.

THE BRAND BINDING IS ORDER-INDEPENDENT. The viewer's brand stylesheet
(`internal/reports/assets/brand.css`) binds the app's palette and type
stack into the viewer so that it wins whatever order the viewer's own
styles arrive in — linked before 3.34.1, injected at run time and
appended to the head AFTER `brand.css` since — in the standalone mount
(`/testruns/{id}/report/awesome/`, which has no wrapper) and in the
wrapped one alike: its theme blocks and chip seam rules select with a
specificity above the package's own blocks, never by being later. Its
VALUES stay the synced copy of `web/src/styles/brand.css` (the sync
law); its selectors are the mount's own.

#### Scenario: Open embedded report
- **WHEN** a user opens the Report tab of a test run that has results
- **THEN** the vendored Awesome viewer renders inside the app with correct widgets, test
  cases, attachments, and synthesized history per the project's policy

#### Scenario: The vendored version is the app's components version
- **WHEN** the web app's `@allurereport/web-components` version
  (`web/package.json`) and the vendored pin (`VendoredVersion`) are read
- **THEN** the two strings are equal, and `VENDORED.md`, the recorded
  fetch contract and the shell's `allureVersion` name the same string; a
  components update landed without the re-vendor reds this pin

#### Scenario: The shell equals the release's shell outside the recorded deviations
- **WHEN** the synthesized shell of the fixture testrun is compared with
  the shell the matching `allure` CLI writes for the same results (the
  reference report's `index.html`), the nonce attributes and the
  `brand.css` link removed from ours and the analytics block from the
  CLI's
- **THEN** the two are byte-equal outside the options object's per-run
  values, and the options object carries the release's keys in the
  release's order; with the loader, the base-URL script or a key changed
  and not re-copied the comparison fails

#### Scenario: The brand binding survives the viewer's injected styles
- **WHEN** the standalone Awesome mount of the fixture testrun loads in
  a real browser, in the light and in the dark theme, and computed
  values are read on the viewer's root and on a failed status chip
- **THEN** `--font-family` resolves to the app's type stack, the canvas
  and the primary-intent slots resolve to the app's palette for the
  theme, and the failed chip paints the tinted pair
  (`--color-status-failed-bg-subtle` under `--color-status-failed-text`);
  with the brand stylesheet restored to the package's own specificity
  the package's values win and the read fails

### Requirement: Golden fetch contract
Each vendored Awesome build SHALL be covered by a recorded fetch-contract fixture; the
synthesizer SHALL satisfy every recorded path/shape, CI-enforced on every re-vendor.

THE RECORDING IS RE-MADE PER VENDORED RELEASE, against the matching
`allure` CLI, never an older one: (1) the fetch set — a headless
click-through of the newly vendored build over a real report the
matching CLI generated from the fixture results, every fetched path
recorded with its testrun-specific segments normalized, containing
same-origin paths only (the release's bytes are searched for analytics,
font and script hosts too); (2) the data contract — the reference report
the matching CLI writes over the frozen conformance corpus, our
synthesized files compared with it shape by shape under the documented
deviation list; (3) the build's shell dependencies — the manifest's
`main.js` resolves and serves (a `main.css` serves when the manifest
carries one; its absence is not an error), and the loader element's id
and the `<base>` the bundle resolves against are those the bundle reads;
(4) the shell's options carry the release's keys. A data path the viewer
fetches that Testorama has no data for (the resolution-categories widget
from 3.16.1) answers the release's own shape with no entries, and is
recorded as such.

#### Scenario: Re-vendor with a synthesizer gap
- **WHEN** a new Awesome build fetches a data file the synthesizer does not produce
- **THEN** the golden contract test fails before release

#### Scenario: The recording carries a fetch outside the origin
- **WHEN** a vendored build requests an analytics, font or script host,
  or a recording names any path that is not same-origin
- **THEN** the contract test fails on the recording before release,
  naming the path

#### Scenario: The synthesizer drifts from the matching CLI's reference
- **WHEN** the reference report is regenerated by the matching `allure`
  CLI and a synthesized file differs from it outside the documented
  deviation list
- **THEN** the conformance test fails naming the file and the key, and
  a deliberate difference is added to the list with its reason
