# web-ui-reports Specification (delta)

## ADDED Requirements

### Requirement: A shell notice owns the keyboard while it is open

No keydown SHALL reach the vendored viewer while a notice of the embedded
report's shell is open, in any of its states (the standing, the missed, the
refused and the failed copy) and until its exit has ended: none of the
viewer's shortcuts acts behind the notice. The shell SHALL do this in one place for
every state, by the notice's own open state and never by a list of keys. It
SHALL prevent no key's default action, so the notice's keys are the
platform's: Escape closes the notice; Tab and Shift+Tab move between its
controls and never reach the page; Enter and Space press the focused button;
the browser's own keys stay the browser's. Escape SHALL close the notice
alone: a modal of the viewer's own beneath it stays, and hears the next
Escape. When the notice has closed, the viewer's shortcuts SHALL act as
before. THE SHIELD FOLLOWS THE ORACLE'S OWN RULE (parity's ruling): the
vendored viewer switches its shortcuts off while its own attachment modal is
open and cannot know the shell's dialog; it is part of the trace notice's
recorded deviation, never one more.

#### Scenario: No shortcut of the viewer acts behind the refused notice
- **WHEN** the refused notice is open, over a result and over the tree, and
  the reader presses the viewer's keys: the shortcuts panel's, the
  search's, the layout's, the panes', the tabs', the next and the previous
  result's, the tree's
- **THEN** a keydown counter on the document stays at zero, and the route,
  the tab, the layout, the tree's current row and the shortcuts panel do
  not move; with the shield removed, kept to Escape, or put on the document
  with a plain stop of the propagation, the panel opens and the tab
  changes (each red)

#### Scenario: The notice's own keys work on every surface
- **WHEN** the refused notice is open, over a result and over the tree, and
  the reader presses Escape, or Enter or Space on the focused Close, or
  Tab and Shift+Tab
- **THEN** each of the first three closes the notice and opens nothing, the
  focus back on the element the refused action was pressed on while that
  element is on the page, and Tab reaches no element of the page; with the
  shield removed Enter over the tree opens a result and leaves the notice
  open (red), and with the shield preventing the default no key closes the
  notice (red)

#### Scenario: The standing notice keeps the keyboard until its exit ends
- **WHEN** the standing notice is closed by Escape and, before its exit has
  ended, the reader presses Escape again, or another tab's key
- **THEN** the reader is still on the same result and tab; Enter on "Download
  trace" starts the one download; with the shield lifted when the close
  begins, or kept to the refused state, the reader is thrown out of the
  result or onto another tab (each red)

#### Scenario: The viewer's shortcuts return with the close
- **WHEN** the reader presses the shortcuts panel's key before any notice,
  and again after a notice has closed
- **THEN** the panel opens both times; with the shield never lifted the
  second press opens nothing (red)

#### Scenario: The shell carries one shield
- **WHEN** the served shell's and the export's notice script is read, and
  the vendored files are searched for key listeners
- **THEN** the script carries exactly one keydown listener, on the window,
  in the capture phase, reading the dialog's open state and stopping the
  immediate propagation, and the vendored files register no `keyup` and no
  `keypress` listener by `addEventListener`; with the listener dropped,
  doubled or moved to the document red, and at a re-vendor that hears
  another key event the search reds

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
`document.open` wrapper by which the embedded report opens no popup; and the
trace notice beside the guard, its style element, its closed dialog and its
script, which keeps the keyboard from the viewer while the notice is open;
and an attachment fetch guard after the notice's script, the
shell's own `window.fetch` wrapper by which an error answer on the mount's
attachment path never becomes a file, ours and never the release's.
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
blob, is refused by it. THE REFUSED ACTION SHALL SHOW A NOTICE OF
TESTORAMA'S OWN, and never the viewer's advice. The notice states that the
trace stays on the instance because the hosted viewer is not opened. It
names the alternative, download the attachment and open it with Playwright's
trace viewer locally, and offers the row's own download. The viewer's
popup-blocked dialog, whose advice cannot succeed under the guard, is not
shown while the notice is and is closed with it. The app shell keeps its
own policy.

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
  removed, together with the trace notice's style, dialog and script and
  the attachment fetch guard's script, and the analytics block and the
  `window.allure` shim REQUIRED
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
  notice of Testorama's own shows in place of the viewer's dialog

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

#### Scenario: The refused action shows the notice of Testorama's own
- **WHEN** a reader clicks the Playwright trace action of an attachment
  typed `application/vnd.allure.playwright-trace` in the Awesome mount
- **THEN** the notice of Testorama's own shows: a modal alert dialog named
  by its title "This trace stays on the instance" and described by its text
  and its command (the text: Testorama keeps attachments on this instance
  and does not open the hosted Playwright trace viewer; download the file
  and open it with Playwright's trace viewer; the command:
  `npx playwright show-trace <file>`), with a "Download trace" button and
  a "Close" button; for a missed trace attachment (its file pruned) the
  title reads "This trace is no longer on the instance", the text "The
  attachment was pruned from this instance by retention, so there is no
  file to download or open.", the command and the primary are hidden,
  Close alone holds the focus, and the description names the text alone;
  the vendored popup-blocked dialog is in no reader's way, its overlay
  hidden before the first paint and absent from the accessibility tree;
  the notice's primary control holds the focus; Escape, the Close button
  and a tap on the backdrop each close it and the focus is back on the
  action, the same element — after a click that moves no focus, once with
  the document focused and once with another control focused, it still
  lands in the notice at the show and comes back to the action, never to
  the control that held it — and Tab never leaves the notice; a click
  inside the notice that is not one of its buttons closes nothing; the
  vendored dialog is gone and the page's scroll is free; the action refused again
  shows the notice again; with the notice's script removed no notice shows
  and the vendored dialog is visible, with the hide removed the vendored
  overlay is visible behind the notice, with the footer reversed the focus
  lands on the Close button, with the standing copy shown for a missed row
  the no-download copy is not read, with the trigger's memory removed the
  click that moves no focus returns the focus nowhere, with the explicit
  return removed it is not returned on that leg, and with the vendored
  close removed the vendored dialog is back on the page after the notice
  closes, and with the backdrop read as any click on the dialog a click
  inside the notice closes it (each red)

#### Scenario: The notice answers no other action
- **WHEN** a reader uses the attachment row's own download action, expands
  a text attachment or an image attachment (the viewer's own attachment
  modal opens), follows a result's issue link, presses Escape on the
  document with no notice open, or a script in the mount's document calls
  a refused `window.open` (the empty destination, the host)
- **THEN** no notice shows; the viewer's own attachment modal is visible
  and closes as before; the download starts and the link opens as before;
  with the notice keyed on the viewer's modal instead of its blocked
  dialog the text attachment's modal is answered by the notice, and with
  the notice wired to the guard's refusal a script's refused open raises
  it (each red)

#### Scenario: The notice downloads by its button alone and carries the house laws
- **WHEN** the notice is open and the reader presses "Download trace", or
  closes it by Escape, the Close button or the backdrop; and when it is
  opened from the keyboard, under `prefers-reduced-motion: reduce`, in the
  dark theme, and on a coarse pointer
- **THEN** "Download trace" starts the row's own download (the download the
  standing cell reads) and no close without it starts one; the focused
  control wears the house ring (one pixel of the focus-ring slot at a two
  pixel offset); under the preference the entrance is an 80ms fade that
  moves nothing (200ms, a 0.98 scale and a 4px rise otherwise); the
  surface, the primary and the type read the brand binding's slots; every
  text pair reads at least 4.5:1; each button's hit area is 44 pixels tall
  on a coarse pointer; the accessibility tree carries one alert dialog and
  the notice passes axe; with the download armed at every close an Escape
  starts a download, with the ring dropped the keyboard focus is
  invisible, with the reduced-motion re-step dropped the entrance moves
  under the preference, and with a raw surface the dark surface is not the
  binding's (each red)

#### Scenario: The shell carries the notice, its tokens and its wording
- **WHEN** the served shell and the export's `index.html` are read, the
  vendored entry bundle is searched for the four hooks the notice reads
  (`attachment-modal`, `pw-trace-popup-blocked`,
  `attachment-download-button`, `test-result-attachment` — the row the
  download is found in), each as its own attribute
  (`"data-testid":"<id>"`, never a substring), the notice's style is
  compared with `web/src/styles/tokens.css`, and the `<dialog>` element's
  markup alone is searched
- **THEN** the style element, the closed dialog and the nonce'd script are
  there, the script after the guard's and before the bundle's; the four
  hooks are in the bundle; every `--tor-*` line of the notice's style is a
  declaration of that file; the `<dialog>`'s text names the instance, the
  hosted viewer, the download and `show-trace`, and a case-insensitive
  search for popup, retry, blocked, allow and `trace.playwright.dev` finds
  nothing in it — never the whole shell; with a part dropped the mirror
  comparison fails, with a token line edited the sync fails, with the
  advice written into the dialog's text the wording fails, and at a
  re-vendor that drops a hook the hook's search fails (each red)

#### Scenario: The two-argument classic form is the browser's own
- **WHEN** a script in a same-origin window the mount opened to the
  mount's own document, in which a three-argument `document.open` to
  the host has returned null, calls `document.open('', 'replace')` —
  the classic form with two arguments, an empty first argument
- **THEN** the call hands the document back (the return is the
  document, never null), a write lands, no window opens and no request
  leaves the instance's origin; with the wrap keyed on two or more
  arguments the call returns null (red) — a mis-key the standing legs
  cannot see, as they call `document.open` with no argument or with
  three or four (`fix-test-mechanics-batch-9`,
  `web/tests/journey/awesome-trace-opener.e2e.ts`)

### Requirement: The embedded report never saves an error answer as an attachment's file

The shell SHALL carry an attachment fetch guard on every document that
boots the viewer: a wrapper on the shell's own `window.fetch`, written
before the viewer's bundle (the eighth recorded deviation, after the trace
notice's script), nonce'd where the shell carries a nonce and bare in the
offline export's `index.html`. THE GUARD READS WHAT THE CALL NAMES: the
request's URL, resolved against the document's base URL, is in scope when
its protocol is `http:` or `https:`, its origin is the document's and its
pathname ends in `/data/attachments/<one segment>`; the query is not read.
An answer that is ok SHALL pass untouched, its body never read by the
guard. An answer that is not ok on the scoped path SHALL be refused: the
guard SHALL NOT hand the response to the caller (the vendored download
reads no status and would save an error body as the attachment's file),
SHALL tell the shell's notice by an event on the document
(`tor:attachment-refused`, carrying whether the answer was the storage's
not-found, the status and the file name), and SHALL reject with a marked
error; the shell SHALL consume its own marked rejection (the
`unhandledrejection` event's default prevented for the mark alone), so the
page carries no uncaught error of the shell's. Every other request SHALL
be the browser's own fetch. THE SERVER SHALL NOT CHANGE: the refused read
is a read through the server's store and flags the row as any read does
(the `storage` requirement "A registered-but-absent blob is flagged, never
probed for"); the API lists the attachment missed on the next read, and
the report's row follows the data files at the page's next fetch of them.
THE NOTICE on the refusal SHALL be the standing trace notice in a new
state: a modal alertdialog named by its title and described by its text
alone, the command and the primary hidden, Close the one control and
holding the focus; for the storage's not-found answer (the one envelope
for a file removed from the storage and for a storage that did not answer
alike: the guard cannot tell them apart) the title "This attachment is
not available right now" and the text "The instance's storage did not
give this attachment's file: it was removed, or the storage did not
answer. Nothing was saved. Reload the page and try again; if the file was
removed, the report shows it as not found after a reload (the browser
keeps a finished test run's data for five minutes). To get it back,
upload it again, or ask the test run's owner to."; for any other answer
that is not ok the title "This attachment could not be loaded" and the
text "Nothing was saved. Try again; if it still fails, ask the test run's
owner to.";
the focus SHALL return to the element the refused action was pressed on;
the viewer's own attachment modal SHALL be neither hidden nor closed by
the notice; the standing and the missed copies SHALL NOT show for a
refusal; a refusal that arrives while the notice is open or closing SHALL
show nothing again. THE COPY IS A RECORDED DIFFERENCE FROM THE ORACLE
(parity's ruling): the vendored report saves a 404's body as the
attachment's file under a vanished object, and Testorama's storage can
outlive its data under the lazy law, so the shell refuses the vendored
path and says what happened in Testorama's own words.

#### Scenario: A download answered not-found saves no file and shows the notice
- **WHEN** a reader, inside the window (an attachment removed from the
  storage behind the ledger's back, still listed present by the report's
  data), presses the row's own download of an attachment of ANY type in
  the Awesome mount
- **THEN** no file is saved (the `download` event never fires), the notice
  shows in its refused state: named by the refused title, described by the
  text alone, the standing, missed and failed copies and the command and
  the primary hidden, Close alone holding the focus, one alert dialog in
  the accessibility tree, axe clean; Close returns the focus to the same
  download button and no vendored modal is in the mount; the API lists the
  attachment missed after that read and the run's other removed attachment
  not; with the guard's script removed a file is saved with the envelope's
  bytes (red), with the scope narrowed to the trace's road the text
  attachment's file is saved (red), with the refused copy edited or the
  standing copy shown the wording legs fail (red), and with the shell's
  consumption removed the page carries an uncaught error (red)

#### Scenario: The notice's own primary road reaches the refused copy
- **WHEN** the row of a trace attachment inside the window offers the trace
  action, the reader presses it (the standing notice, its standing copy
  and "Download trace"), and presses "Download trace"
- **THEN** the notice closes, the row's download is pressed for the reader,
  no file is saved, and the notice shows again in its refused state;
  Escape closes it and the focus is on the row's download button the
  notice's script pressed; the API lists the trace attachment missed; with
  the notice not re-shown, or re-shown in its standing copy, red

#### Scenario: The vendored attachment modal stays under the refused notice
- **WHEN** inside the window the reader expands the attachment's row (the
  viewer's own attachment modal opens and its preview's read is refused),
  closes the notice by its Close button, presses that modal's own download
  (refused again), closes the notice by its Close button a second time,
  presses the modal's download a third time, presses Escape, and presses
  Escape again
- **THEN** the notice shows above the vendored modal with the overlay
  carrying no inline style; after the first Close the vendored modal is
  still open with its own "Failed to load attachment" state and the focus
  on the expand button; after the second refusal and its Close the modal
  is still open and the focus on that download button; after the first
  Escape the notice alone is closed, the modal still open and the focus on
  that download button; after the second Escape the vendored modal is
  closed, the scroll lock is released and the result stays on the screen;
  no file is saved; with the refused show hiding or closing the vendored
  modal red, and with the first Escape reaching the modal red

#### Scenario: The refusal's answer that is not the storage's not-found shows the failed copy
- **WHEN** the mount's attachment path answers a status that is not ok and
  not the `report-attachment-unavailable` envelope (a routed 500 on the
  attachment's URL)
- **THEN** no file is saved and the notice shows its failed copy: the
  failed title and text, the refused copy hidden, Close focused; with
  every refusal shown in the refused copy red

#### Scenario: The guard reads what the call names
- **WHEN** a script in the Awesome mount's document fetches through the
  shell's `window.fetch`, inside the window: the removed attachment's URL
  without the `?attachment` query; a `data:` URL; the mount's synthesized
  data files under a name that does not exist; a URL whose pathname
  carries `data/attachments/` with a segment after the file
- **THEN** only the first is refused (the notice shows, and the guard's
  list carries its 404 by name): the `data:` URL is out of scope (the
  served mount's CSP, `connect-src 'self'`, refuses it before any answer:
  a rejected promise the cell's script catches; no notice, no line in the
  guard's list), and the other two pass with their own 404 and no notice
  (the browser's own fetch, untouched); with the scope keyed on the query
  the first passes (red), with the scope keyed on a substring of the
  pathname the last is refused (red)

#### Scenario: The refused read is the lawful flag
- **WHEN** the guard refuses the storage's not-found answer for an
  attachment whose ledger row is unflagged
- **THEN** the server has flagged the row before that answer left
  (`blobstore.Reader`), the API lists the attachment missed on its next
  read, the report's row shows it as not found at the page's next fetch of
  the data files (a finished run's files are served `private,
  max-age=300`), and no server byte, route or envelope changed with this
  requirement; with the reader's not-found flag removed the API still
  lists the attachment present (red)

#### Scenario: The shell carries the guard and its notice state
- **WHEN** the served shell and the export's `index.html` are read, and the
  `<dialog>` element's markup alone is searched
- **THEN** the guard's script is there exactly once, by its marker, after
  the notice's script and before the bundle's tag, carrying the document's
  nonce when it has one and none when it has none; its body names the
  fetch it wraps, the path it scopes, the ok test, the storage's envelope,
  the event's name and the consumed rejection, and names neither the open
  guard's predicate (the host beside `window.open`) nor the notice's
  marker nor a script's closing tag; the notice's script carries the
  event's name too; the mirror comparison strips the guard's script
  REQUIRED PRESENT; the `<dialog>`'s markup carries the four new strings
  verbatim and the standing four, and the banned list finds nothing in
  it; the nonce is on six inline scripts and the shell carries seven
  script tags; with the guard dropped, late, unnonce'd, its event's name
  drifted, or a copy edited, each red
