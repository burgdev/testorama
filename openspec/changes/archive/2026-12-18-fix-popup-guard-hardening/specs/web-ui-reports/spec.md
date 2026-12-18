# web-ui-reports Specification (delta)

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
start-up guard before the bundle, the shell's own `window.open` and
`document.open` wrapper by which the embedded report opens no popup.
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
`window.open`, and on `document.open`, written before the viewer's bundle.
An open whose destination is empty or names the host
`trace.playwright.dev` returns null. THE GUARD READS WHAT THE CALL NAMES.
The destination is converted to a string once: an absent destination and an
empty string value are refused alike — a boxed empty string is empty — and
a conversion that throws throws to the caller as the browser's own open
would, and nothing opens either way. The host is compared after
normalization, the case folded and the trailing dots stripped — a
percent-encoded dot among them — so that `trace.playwright.dev.` spells
the host `trace.playwright.dev`. `document.open` is read by the same rule
when it is called with three or more arguments — a URL, a window name and
the window features open a window — and is the browser's own with fewer.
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

#### Scenario: The guard reads what the call names
- **WHEN** a script in the Awesome mount's own document first reads the
  open live — a same-origin `window.open` and a three-argument
  `document.open` to a same-origin URL each return a window and open a
  popup; then opens `https://trace.playwright.dev./` and
  `https://trace.playwright.dev%2e/` by `window.open`, and
  `foo://TRACE.PLAYWRIGHT.DEV./`, an opaque host the URL parser leaves in
  its case; opens a boxed empty string (`new String("")`), an empty array
  and an absent destination — `undefined`, then `null` — the same way, and
  a destination whose conversion throws; calls `document.open` with three
  arguments — the host, then an empty string, each with a window name and
  the features — and with four; and, in a same-origin window it opened from
  the mount to the mount's own document, in which a three-argument
  `document.open` to the host returns null, calls `document.open()` with no
  argument
- **THEN** each of the refused calls returns null, opens no window and
  leaves no request off the instance's origin, the throwing one throwing to
  the caller, and the last hands the document back and lands a write; with
  the normalization removed the dotted host opens, with the lower-casing
  removed the upper-case opaque host opens, with the empty test back on the
  raw value the boxed string opens, with the absent destination converted
  like any value a blank window opens, with the `document.open` wrap removed
  or keyed on three exactly the window-open form opens, and with the wrap
  keyed on every call the last returns null (each red)
