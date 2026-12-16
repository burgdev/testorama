# web-ui-reports Specification (delta)

## ADDED Requirements

### Requirement: The vendored viewer's licence inventory
Every third-party library embedded in the vendored viewer's bytes SHALL be a
row of a checked-in inventory: name, version, licence identifier, copyright
line or the statement that none is stated, source, and a presence marker the
bundle carries. That inventory SHALL be the single source of two generated
files: `VENDORED.md`'s licence table, and a notice the binary serves on
every viewer mount as text/plain and the offline export writes beside the
shell. The notice SHALL carry for every row its full licence text (the
package's own licence file at the recorded version; else the repository's
text for that identifier, named as such) and, where the release ships one,
its `*.LICENSE.txt` beside it, vendored byte-equal. The rows' versions SHALL
be read from the release tag's lockfile, the tar carrying no dependency
metadata; a library the lockfile lists only through another package's
published bundle (`dagre` inside `dagre-d3-es`, `langium` inside
`@mermaid-js/parser`) SHALL name its carrier and version, and its own version
as the carrier's bytes state it or the statement that they state none. An
owner-admitted dual-licensed library SHALL be written under its arm with the
ruling's date, its version, the statement that it is distributed unmodified
and where its source lives. The contract check SHALL red on three facts: a
changed tree (file count, byte total or entry-bundle sha256 against the
inventory's record), a listed library whose presence marker the bytes no
longer carry, and a copyleft family string (the Eclipse Public License and
elkjs's `org.eclipse.elk`, the GNU General Public, Affero and Lesser Public
Licenses) the inventory does not name. The same check SHALL run under `just
security licenses` as the license gate's third leg.

#### Scenario: The mermaid feature's libraries are inventoried
- **WHEN** the vendored tree carries the `attachment-mermaid` feature chunks
  (elkjs under `EPL-2.0 OR GPL-3.0-or-later`; mermaid, cytoscape, dagre and
  KaTeX under MIT; none with a notice file of its own in the release)
- **THEN** the notice names each with its version, copyright line, source
  and licence text, elkjs under the EPL-2.0 arm of the owner's ruling of
  2026-12-16 as distributed unmodified; with one row removed the check
  fails on that library's missing presence marker (elkjs: org.eclipse.elk)

#### Scenario: The notice files stay beside their bundles
- **WHEN** the vendored tree is compared with the release's static build
  file by file
- **THEN** every *.LICENSE.txt of the release is present byte-equal, and a
  re-vendor that changes the tree's file count, byte total or entry bundle
  reds until the inventory is re-made

#### Scenario: The vendored tree's notice reaches a reader
- **WHEN** the served viewer mount is asked for the vendored tree's notice
- **THEN** it answers 200 as text/plain with elkjs's entry (0.9.3, the
  EPL-2.0 arm, "distributed unmodified", the Eclipse Public License text)
  and the mermaid feature's MIT libraries with their copyright lines, and
  the offline export carries the same file

## MODIFIED Requirements

### Requirement: Embedded Allure viewer
The system SHALL serve a vendored, pinned Allure 3 Awesome shell at a per-test run route and
synthesize every data file it fetches from storage/DB, with no report build step anywhere.

PINNED SHALL MEAN THE MATCHING RELEASE: the vendored report is the Allure
Report release that ships the `@allurereport/web-components` version the
web app depends on (`web/package.json`, which the pin reads) — today
3.34.1. It is taken as the WHOLE, unpruned static build that release
publishes for the Awesome viewer, verbatim. The release's packaging is the
release's to change and the vendoring follows it, recorded in
`VENDORED.md`: since 3.16.1 the viewer is no longer published as
`@allurereport/web-awesome`; it ships inside `@allurereport/plugin-awesome`
(at 3.34.1 as `dist/static/report.tar`: the `web-awesome` package's
`dist/multi` contents, packed by the plugin's own build). The version
lives in ONE place (`VendoredVersion` in `internal/reports/vendor.go`),
echoed by `VENDORED.md`, the recorded fetch contract and the shell's
`allureReportOptions.allureVersion`; a re-vendor moves all four together.

THE SHELL MIRRORS THE RELEASE'S OWN SHELL. `ShellHTML` produces the shell
the vendored release's CLI writes — `@allurereport/core-api`'s loader
markup, loader styles, favicon and base-URL script, and the options
object with the release's keys in the release's order — with exactly
these recorded deviations and no others: no analytics tags; the
`brand.css` stylesheet link in the head; the per-request CSP nonce on
every inline script; the `window.allure` shim omitted (no viewer bundle
reads it); and a reduced-motion guard on the loader's spinner (the
release's styles carry none; hard rule 8 binds the shell we serve); and a
start-up guard before the bundle, the shell's own `window.open` wrapper by
which the embedded report opens no popup.
The shell's content-security policy admits what the release's own bytes need
and nothing from the network. font-src admits data: fonts (the house
baseline — the 3.34.1 build carries its fonts as data URIs, and a font is
bytes already inside the bundle: it cannot run script, fetch or read the
page). The policy refuses on purpose the inline scripts of the HTML
attachment preview (a sandboxed srcdoc document inherits this policy), a
recorded difference.

THE BRAND BINDING IS ORDER-INDEPENDENT. The viewer's brand stylesheet
(`internal/reports/assets/brand.css`) binds the app's palette and type
stack into the viewer so that it wins whatever order the viewer's own
styles arrive in — linked before 3.34.1, injected at run time and
appended to the head AFTER `brand.css` since — in the standalone mount
(`/testruns/{id}/report/awesome/`, which has no wrapper) and in the
wrapped one alike: every rule of it that meets a package rule at equal
specificity — its theme blocks, its chip seam rules and its tree status
bar rule — selects with a specificity above the package's own, never by
being later. The rules left at the package's specificity are a recorded
list. Its VALUES stay the synced copy of `web/src/styles/brand.css` (the
sync law); its selectors are the mount's own.

THE EMBEDDED REPORT SHALL NOT, BY AN ACTION OF ITS OWN, HAND AN
ATTACHMENT'S BYTES TO A PAGE OUTSIDE THE INSTANCE'S ORIGIN. To that end
every shell that boots the viewer — the served mount's and the offline
export's `index.html` alike — carries a guard on the shell's own
`window.open`, written before the viewer's bundle. An open whose
destination is empty or names the host `trace.playwright.dev` returns null.
Every other open, every link and every download of the viewer is untouched.
The Playwright trace opener, which on a click would open
`trace.playwright.dev` in a new window and hand it a trace attachment's
blob, is refused by it. The viewer then shows its own popup-blocked dialog.
The app shell keeps its own policy.

#### Scenario: Open embedded report
- **WHEN** a user opens the Report tab of a test run that has results
- **THEN** the vendored Awesome viewer renders inside the app with correct widgets, test
  cases, attachments, and synthesized history per the project's policy

#### Scenario: The vendored version is the app's components version
- **WHEN** the web app's `@allurereport/web-components` version
  (`web/package.json`) and the vendored pin (`VendoredVersion`) are read
- **THEN** the two strings are equal, and `VENDORED.md`, the recorded
  fetch contract and the shell's `allureVersion` name the same string; a
  components update landed without the re-vendor reds this pin (the
  monorepo's one-version law makes the two strings equal today; a release
  numbered differently from its components re-rules this pin, never
  loosens it)

#### Scenario: The shell equals the release's shell outside the recorded deviations
- **WHEN** the synthesized shell of the fixture testrun is compared with
  the shell the matching `allure` CLI writes for the same results (the
  reference report's `index.html`), the nonce attributes, the `brand.css`
  link, the reduced-motion block and the start-up guard's script REQUIRED
  PRESENT in ours, then
  removed, and the analytics block and the `window.allure` shim REQUIRED
  PRESENT in the CLI's, then removed, the title text and the options
  values treated as per-run values
- **THEN** the two are byte-equal elsewhere — whitespace, case and
  indentation mirrored, never normalized — and the options object carries
  the release's keys in the release's order; with the loader, the
  base-URL script or a key changed and not re-copied, or a recorded
  deviation missing from the shell that should carry it, the comparison
  fails

#### Scenario: The brand binding survives the viewer's injected styles
- **WHEN** the standalone Awesome mount of the fixture testrun loads in
  a real browser, in the light and in the dark theme, and computed
  values are read on the viewer's root, on a failed status chip and on
  the tree status bar
- **THEN** `--font-family` resolves to the app's type stack, the canvas
  and the primary-intent slots resolve to the app's palette for the
  theme, the failed chip paints the tinted pair
  (`--color-status-failed-bg-subtle` under `--color-status-failed-text`),
  and the tree status bar's computed font-size is 12px; with the brand
  stylesheet restored to the package's own specificity the package's
  values win and the read fails

#### Scenario: The trace action opens no popup
- **WHEN** a reader clicks the Playwright trace action of an attachment
  typed `application/vnd.allure.playwright-trace` in the Awesome mount
- **THEN** no popup opens, no request leaves the instance's origin, and the
  viewer shows its own popup-blocked dialog

### Requirement: Golden fetch contract
Each vendored Awesome build SHALL be covered by a recorded fetch-contract fixture; the
synthesizer SHALL satisfy every recorded path/shape, CI-enforced on every re-vendor.

THE RECORDING IS RE-MADE PER VENDORED RELEASE, against the matching
`allure` CLI, never an older one. (1) THE FETCH SET IS RECORDED: a
headless click-through of the newly vendored build over a real report
the matching CLI generated from the fixture results, every fetched path
recorded with its testrun-specific segments normalized. (2) THE
RECORDING IS SAME-ORIGIN AND NAMES ITS HOSTS: it contains same-origin
paths only, and the release's bytes are searched for third-party hosts
too — a fetch host reds, a link or handoff target is recorded by name
with its reason (`trace.playwright.dev`, the Playwright trace opener, is
the first), and any host outside the recorded list reds. (3) THE DATA
CONTRACT IS CHECKED: the reference report the matching CLI writes over
the frozen conformance corpus, our synthesized files compared with it
shape by shape under the documented deviation list. (4) THE BUILD'S
SHELL DEPENDENCIES ARE READ: the manifest's `main.js` resolves and
serves (a `main.css` serves when the manifest carries one; its absence
is not an error), and the loader element's id and the `<base>` the
bundle resolves against are those the bundle reads. (5) THE SHELL'S
OPTIONS CARRY THE RELEASE'S KEYS. A data path the viewer fetches that
Testorama has no data for is answered in the release's own shape with no
entries — the resolution-categories widget from 3.16.1 (`{"groups":[]}`,
and the reader sees what the CLI's own no-resolutions report shows: no
Resolutions surface, no error) and the metrics widget, which the viewer
fetches on every load (the release's keys with no entries: no Metrics
surface mounts and no 404 is logged) — or, where the release has no
shape to answer in, recorded as deliberately absent with its reason and
left to the viewer's own tolerated 404; recorded either way, never
silently.

#### Scenario: Re-vendor with a synthesizer gap
- **WHEN** a new Awesome build fetches a data file the synthesizer does not produce — nor records as deliberately absent with its reason
- **THEN** the golden contract test fails before release

#### Scenario: The recording carries a fetch outside the origin
- **WHEN** a vendored build requests an analytics, font or script host,
  a recording names any path that is not same-origin, or the vendored
  bytes name a host the fixture does not record
- **THEN** the contract test fails on the recording before release,
  naming the path or the host

#### Scenario: The synthesizer drifts from the matching CLI's reference
- **WHEN** the reference report is regenerated by the matching `allure`
  CLI and a synthesized file differs from it outside the documented
  deviation list
- **THEN** the conformance test fails naming the file and the key, and
  a deliberate difference is added to the list with its reason

#### Scenario: The widgets Testorama has no data for answer empty
- **WHEN** the viewer fetches `widgets/resolution-categories.json` and
  `widgets/metrics.json` on a testrun without resolutions or metrics
- **THEN** each answers 200 in the release's shape with no entries
  (`{"groups":[]}`; `{"current":[],"history":[]}`), no Resolutions or
  Metrics surface mounts, and no 404 is logged for either
