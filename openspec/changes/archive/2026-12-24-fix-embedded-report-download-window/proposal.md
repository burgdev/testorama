# Proposal: fix-embedded-report-download-window

## Why

THE KNOWN WINDOW, as the alpha.7 release note names it (and the batched
confirmation's own ruling, `the-confirmation-s-ruling.txt`, F5): under the
landed lazy law (`fix-storage-trust-registered-blobs`) an attachment
removed from the storage behind the ledger's back stays listed until a
read or the nightly sweep flags it. Inside that window the server answers
the storage's not-found honestly (404, the `report-attachment-unavailable`
envelope), the app's own attachment views say so on the failed read (the
API client throws the server's message; the chip and the bare attachment
view render it as an alert), and THE EMBEDDED ALLURE REPORT'S OWN
DOWNLOAD does not: the vendored bundle's `fetch` then `blob()` reads no
status and saves the 404's JSON body as the attachment's file, silently.

THE CONFIRMATION'S RULING: the cure is the shell's (Q1 of
`fix-trace-missed-journey-under-trust`, returned to the queue by that
change): a shell-side `fetch` wrapper for the mount's `data/attachments/`
path that refuses the vendored path on a not-found answer, and the
notice's missed copy for an attachment of any type; a full UI review is
owed. Spec first, reviewed, then a separate implementer (the pipeline
law).

MEASURED FOR THIS SPEC (headless Chromium 1259, Playwright 1.66.0, no
server: the vendored functions copied verbatim, the envelope answered by
a route; `/home/tobias/.tmp-ci/window-logs/probe/refusal-probe.out`):
today's shape saves `<id><ext>` with the envelope's bytes and raises
nothing (A); a wrapper that REJECTS saves nothing but leaves its
rejection unhandled (B: a `pageerror`); a wrapper that rejects AND
consumes its own rejection saves nothing and leaves nothing (C); a
"marked response" cannot stop the save (D, design §1).

THE HARM's ROADS in the window, all through one fetch shape the shell
can wrap (design §1): the row's download (any type), the viewer's own
attachment modal's download and its open-external button (a tab of JSON),
and the trace notice's own primary, whose standing copy ("download the
file, then open it") is false for this reader.

## What changes

- **D8, THE ATTACHMENT FETCH GUARD (the shell's eighth recorded
  deviation).** `ShellHTML` writes one more script of ours in the boot
  slot, after the notice's script and before the bundle's `<script src>`
  (D3: six inline scripts where there were five), nonce'd where the shell
  carries one and bare in the export. It wraps `window.fetch`: on the
  mount's attachment path (an `http(s)` URL of the document's origin whose
  pathname ends in `/data/attachments/<segment>`) an answer that is not
  `ok` is refused: the vendored code's `await` throws before any file is
  armed, the guard tells the notice by an event (`tor:attachment-refused`),
  and the shell consumes its own marked rejection (an `unhandledrejection`
  listener). An `ok` answer passes untouched; every other URL is the
  browser's own fetch (design §2).
- **THE NOTICE GAINS ITS REFUSED STATE (D7 extended).** The standing
  `<dialog>` carries two more copies in its markup: the refused one for
  the storage's not-found answer (the title "This attachment is not
  available right now", the text naming what the storage did not give and
  its two causes the one envelope cannot tell apart, a file removed or a
  storage that did not answer; the row showing as not found after a
  reload, never by itself; and the way out: reload and try again, upload it
  again or ask the test run's owner) and the failed one for any other
  answer that is not ok (the title "This attachment could not be loaded",
  the text "Nothing was saved. Try again; ..."). Described by the text
  alone; the command and the primary hidden; Close alone focused; the
  focus returned to the element the refused action was pressed on; the
  vendored attachment modal neither hidden nor closed (design §3, §4).
- **THE FLAG IS THE READ's.** The refused read is itself the lawful flag
  under the lazy law (`blobstore.Reader` flags the row before the 404
  leaves; the API lists the attachment missed on the next read). The
  guard changes no server byte (design §5); the copy says the row follows
  after a reload, never by itself (the open page's rows do not change on
  their own; the data files' freshness is what it is).
- **THE RECORDS.** `VENDORED.md` carries D8 beside D1 to D7 and D3's count
  of six; `shell.go`'s shell comment says eight deviations;
  `serveShell`'s comment counts six; the docs guide's sentence names the
  refusal.
- **THE CELLS AND THE PINS.** Three journey cells on a new fixture
  (`journey-trace#4`, a trace and a text attachment of its own bytes),
  the Go pins on the shell, the mutants MF1 to MF11 (design §7).

## What does NOT change

- **THE LAZY LAW**: no server byte, route, envelope, flag or sweep moves;
  `storage` "A registered-but-absent blob is flagged, never probed for"
  and `web-ui-reports` "Missing attachments follow the registry" stand as
  landed (the window's bounds are theirs; this change closes the harm
  inside it, not the window).
- **THE OPEN GUARD** (`openGuardBody`, byte for byte) and its pins; the
  CSP (the script is nonce'd like the guard's); the vendored bytes.
- **THE STANDING NOTICE'S TWO STATES** and every standing pin of the
  trace notice (P13 to P19), the open guard (P1, P2, P7 to P12) and the
  missed fixture's two cells: the standing copy, the missed copy, the
  order "the notice right after the guard", the four hooks.
- **THE HONEST ROADS**: the preview's own "Failed to load attachment"
  state stays in the viewer's modal beneath the notice and after it; the
  trace opener never fetches under the guard, as before.
- **THE JOURNEY GUARD's LAW**: no `DESIGNED_PROBES` entry; the cells read
  the guard's list by name (the `journey-battery` delta's letter).

## The acceptance (A4: behaviour, never mechanics)

The pins P20 to P26 join the standing P1 to P19; the mutants MF1 to MF11
join the standing ones (design §7 has the table).

| # | the pin | where | reds when |
|---|---|---|---|
| P20 | the row's download of an attachment removed behind the ledger, pressed inside the window: no `download` event, the notice in its refused state (named by the refused title, described by the text alone, the other copies, the command and the primary hidden, Close focused, one alertdialog in the tree, axe clean, no vendored overlay), Close returns the focus to the same download button; the API lists the attachment missed after the read; the text attachment's road and the trace attachment's road alike | the cell `attachment-download-refused` | a file saved; no notice; the standing or missed copy; a second dialog; the API still present (MF8) |
| P21 | the notice's own primary road: the standing copy shown for a row the data lists present, "Download trace" pressed, no file, the notice again in its refused state, Escape returns the focus to the row's download button the script pressed | the same cell | a file saved; the notice not re-shown; the standing copy on the re-show |
| P22 | the vendored attachment modal under the refusal: the expand's preview read refused raises the notice above the modal (the overlay carries no inline style); Close keeps the modal with its own "Failed to load attachment" state and the focus on the expand button; the modal's own download refused the same, the focus on that button; Escape closes the notice and the vendored modal together and the scroll lock is released; no file | the cell `attachment-refused-in-modal` | the modal hidden or closed by the notice (MF6); a file; the focus elsewhere |
| P23 | the refused read is the lawful flag: the API lists the refused attachment `missed: true` and the other one not; the open page's rows unchanged; nothing server-side moves (the diff under `internal/server` is `serveShell`'s one comment and its test's counts) | the cells; the diff | the API still present after the read (MF8) |
| P24 | the shell carries D8: the script once, by its marker, nonce'd where the shell carries one and bare in the export, after the notice's and before the bundle's, its law strings present, the event's name in both scripts; the mirror strips it REQUIRED PRESENT; the wording law reads the four new strings and the standing four; the nonce count six, the script tags seven | Go: `internal/reports`, `internal/server`, `internal/offline` | MF1, MF7, MF9, MF3 at the unit level |
| P25 | the guard's list read by name: exactly the designed lines (each refused read's status, method and URL; the routed 500; the passed 404s of cell 3), no PAGEERROR, no NETWORK; `clean` never called in these cells | the three cells | a PAGEERROR line (MF5); any other failure |
| P26 | the guard reads what the call names: inside the window, a script's fetch of the removed attachment's URL without the query is refused (the notice, a 404 line); a `data:` URL, the mount's nonexistent data file and a path with a segment after the file pass to the browser's own fetch (the `data:` URL refused there by the CSP), no notice | the cell `attachment-guard-scope` | the scope keyed on the query (the first passes) or on a substring of the pathname (the last is refused): MF11 |
| the pairs | before: the row before the flag and the harm's record (the saved file's name and sha256, equal to the envelope's); after: the refused notice at 1440 light, 390 light and 1440 dark, the modal under it, axe, the computed pairs; the idle mount pixel-identical | the cells' clips under `TRACE_NOTICE_PAIRS_DIR`, read by the UI review | a pixel outside the notice; a pair below 4.5:1; an axe violation |

## Rulings (numbered; each with its why)

1. The refusal is a REJECTION the shell consumes, never a resolved marked
   response. Why: the vendored download reads no status (design §1); only
   a rejected `await` stops the save, and an unhandled one leaves an
   uncaught error in the page (measured B and D).
2. The scope is every attachment type and every road on the path shape.
   Why: a reader pressing ANY attachment's download in the window gets
   the silent bogus file (the brief's harm); the path is the one shape
   all roads share, so the rule is one and a re-vendor's new road is
   covered by construction.
3. The notice is the same dialog in a new state, a sibling of the missed
   one. Why: the standing missed copy is the trace action's for a row the
   data marks missed, and its cause is the queued copy item's (Q2); this
   trigger is the answer itself, of any type; a rename of the id would
   churn every standing pin for a word.
4. The preview's refusal raises the notice too (the trigger is the
   answer, not the unhandled rejection). Why: the answer is the one thing
   the shell controls; a re-vendor that adds a catch to a download
   handler would silence a rejection-keyed notice, and the vendored
   "Failed to load attachment" names no cause and no way out (it stays
   beneath the notice and after Close).
5. D8 is its own script after the notice's, never inside the open guard.
   Why: the standing pins read the notice right after the guard, and the
   open guard's body is pinned byte for byte; the order between the two
   of ours is immaterial at run time.
6. The copy says "after a reload": never "within a few minutes" (a change
   the open page never makes: the viewer fetches a result's data once, and
   the page's rows do not change by themselves), and never a bare "after
   the next refresh". Why: the reload is the screen's own road to the
   change; and a finished run's data files are served `private,
   max-age=300`, so a copy promising the next refresh would lie for up to
   five minutes: the copy names the browser's five minutes beside the
   reload.
7. A new fixture `journey-trace#4` with a sibling staging helper; #2 and
   its helper are untouched. Why: the standing cells' staging is the
   landed law's pin; #2 extended would red its shape check on every kept
   world until `just journey-clean`; the store is content-addressed per
   org, so the fixture's bytes must be its own.
8. Three cells, not one. Why: the row's roads, the viewer's modal and the
   guard's scope are different doors with different mutants (MF2 on the
   first, MF6 on the second, MF11 on the third); one cell per red.
9. The guard's list is read by name and `DESIGNED_PROBES` gains nothing.
   Why: the helper's exemptions are the product's standing contracts; a
   cell's staged condition is the cell's to assert exactly.
10. The failed copy is added (my ruling, not the brief's). Why: the
    refusal rule is "an answer that is not ok never becomes a file", and
    a 401 of an expired session or a 500 would otherwise be refused
    silently, or with the refused copy, whose words are for the storage's
    own answer alone. One title and one text, one routed leg; kept by the
    master's ruling on the spec's review (each failure has its honest
    words).
11. The unit pin reads law strings, never the script's size. Why: the
    house's shape (`assertOpenGuardBeforeBundle`); the implementer's
    mechanics stay theirs.
12. The evidence pair is the cells' own clips. Why: one committed recipe
    for both sides; a capture script that starts a browser would need a
    vocabulary-gate entry, and the journey cell's shots already exist.
13. The refused copy is true for a removed file and for a storage that
    did not answer alike (the master's ruling, carried). Why: the server
    answers the same `report-attachment-unavailable` 404 on any read
    error (`Synthesizer.AttachmentLive` returns not-found when the store
    errors), so the guard cannot tell a vanished attachment from an
    outage, and a copy saying "gone" would lie through one. The title
    says "not available right now", the text names both causes, and the
    row's change is conditional ("if the file was removed"). The server's
    own distinction, a 503 for a failed read against the 404 for a
    vanished object, is queued by name (`attachment-read-failure-distinction`):
    not this change's.

## Queued (returned to the master, not absorbed)

- THE WINDOW ITSELF stays (the lazy law's, by the client's ruling): the
  row on screen says present until the page's next data fetch; the copy
  is honest about it, the product is not changed.
- THE OTHER ERROR ANSWERS' COPY: the 404 envelope's guidance ("retention
  removed the underlying object") and the notice's missed text ("pruned
  by retention") for a lifecycle rule or an operator: Q2, already queued.
- THE SERVER's DISTINCTION, `attachment-read-failure-distinction` (queued
  by name): a 503 for a failed read against the 404 for a vanished
  object. Today a storage outage answers the same
  `report-attachment-unavailable` 404 as a gone blob
  (`Synthesizer.AttachmentLive` returns not-found on any read error), so
  the refused copy is true for both (ruling 13); with the distinction the
  guard's flag and the copy narrow to the gone file. The server's item,
  not this change's.
- FIREFOX AND SAFARI: not measured (no engines on this box). The
  `unhandledrejection` event and `preventDefault` on it are standard; a
  re-check reads both where an engine is.
- THE WRAPPED MOUNTS (the SPA's iframes): the same `ShellHTML`, the same
  top layer as D7's queued note.

## Impact

- Spec deltas: `web-ui-reports` ("Embedded Allure viewer" MODIFIED: the
  deviations list names D8 and the mirror scenario strips it; one
  requirement ADDED: "The embedded report never saves an error answer as
  an attachment's file"); `journey-battery` ("The fetch guard judges a
  failure by its kind" MODIFIED: one scenario appended; "A journey states
  its own preconditions" MODIFIED: its staged-fixture scenario names the
  staging law for the fixtures the file stages through the prune and the
  repair (#2's landed clause kept; the sibling `journey-trace#4` by EVERY
  cell that stages it, whatever their number), its cells never counted,
  two clauses inserted). No other letter moves.
- Pixels: a new state of the mount's notice (the refused and the failed
  copy) and nothing else; the diff under `web/src` is empty and the idle
  mount is pixel-identical. THE UI REVIEW IS OWED IN THE FULL FORM (A18:
  a new notice state on a screen; the pair and the axe read, design §8).
- THE WEB GATES AT THE LANDING: the change touches `web/` (a journey
  file): `bash scripts/token-lint.sh` and the LAW specs by file in the
  committed-tree check; the journey battery in the quiet window.
- THE CHANGELOG line is the landing's (the master's), never the lane's.

## The gates this spec owes (evidence under `/home/tobias/.tmp-ci/window-logs/`)

The rooted assembler `build-deltas.py --check --root` rc 0, 0 lost words;
`openspec validate fix-embedded-report-download-window --strict`;
`bash scripts/check-vocabulary.sh` over the change's files;
`./devtool typos`; `design.md` at 400 lines or fewer; no `file:line`
citation; no em dash in a heading.
