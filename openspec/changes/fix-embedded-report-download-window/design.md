# Design: fix-embedded-report-download-window

The facts below were read from the vendored entry bundle (3.34.1,
`app-6b18034d27687d2999a4.js`, its modules named by their ids) and measured
in headless Chromium 1259 with the clone's Playwright 1.66.0, NO server: the
vendored functions copied verbatim into a page, the storage's not-found
answered by a route. Evidence: `/home/tobias/.tmp-ci/window-logs/probe/`
(`refusal-probe.cjs`, `refusal-probe.out`). The mount itself (the journey
cells, the pairs) is the implementer's and the UI review's to measure.

## 1. The harm, as the bundle's code has it

THE FETCH. Every attachment read of the viewer goes through one shape:
`globalThis.fetch(resolvedUrl)` with ONE argument, `globalThis.fetch` read
AT CALL TIME (as the bundle reads `window.open`): module 6062's `WC`
(the trace action's loader and the row's download), module 3156's `f`
(every other road through module 1984). The URL is
`data/attachments/<id><ext>?attachment`, resolved against the `<base>`
the shell pins, and a `data:` URL in a single-file report.

THE DOWNLOAD READS NO STATUS. Module 6062's `iQ` (the row's download) and
module 1984's `g` (the modal header's download) are one function: the
fetch, `await blob()`, `URL.createObjectURL`, an anchor with
`download = "<id><ext>"`, `click()`. A 404 that RESOLVES hands its JSON
body to `blob()` and the reader gets a file. Module 1984's `o` (the modal
header's open-external button) makes the same blob and calls
`globalThis.open(blobUrl, "_blank")`: the guard passes `blob:` to the
browser, and a tab opens on the error's JSON.

THE HANDLERS DO NOT CATCH. Each of the three button sites hands the
road to an `async` handler that awaits it and catches nothing (the two
download sites stop the click's propagation first) — a rejected fetch
propagates out of the handler and is left unhandled. NOTHING in the
vendored code is an error path for the download: the shell's notice is.

THE ROADS THAT ARE HONEST ALREADY. The preview loader (module 1984's
consumer, the modal's preview `C`) reads `if (!n.ok) throw new
Error("Failed to fetch")` inside a try and renders its own "Failed to load
attachment" state. The trace opener `kl` calls `window.open("", "_blank")`
first and returns false under the guard before its loader ever fetches.

MEASURED, the vendored download under a route answering the storage's
404 envelope (`refusal-probe.out`):

| the wrapper | a file saved | `pageerror` | read |
|---|---|---|---|
| A none (alpha.7) | `abc.zip` (the envelope's bytes) | none | the harm: silent |
| B rejects on not-ok | none | `Error: tor:attachment-refused` | the rejection is unhandled |
| C rejects and the shell consumes its own rejection | none | none | the cure |
| D resolves a response whose body stream errors | none | `TypeError: Failed to fetch` | the envelope unreadable; worse |

So: the cure is a REJECTION (the `await` throws before `createObjectURL`),
and the shell must consume its own rejection (an `unhandledrejection`
listener that prevents the default for the marked reason alone), or the
page carries an uncaught error (the journey guard's `pageerror` leg counts
one). A resolved "marked response" cannot stop the save: only a body that
errors makes `blob()` reject, and that hides the envelope (D).

## 2. D8: the attachment fetch guard

THE EIGHTH RECORDED DEVIATION, its own script in the boot slot (a ninth
part would be a miscount: D7 keeps its three). `ShellHTML` writes it
AFTER the notice's script and BEFORE the bundle's `<script src>` (D3: six
inline scripts where there were five). Why after the notice and not
between the guard and it: the standing pins read the notice right after
the guard (`TestShellTraceNoticeParts`, the export's leg) and stay as
they are; the order between the two of ours is immaterial at run time
(the guard's refusal is an event the notice's script hears; both exist
before any of the viewer's code runs). Why its own script and not
`openGuardBody`'s: that body is pinned byte for byte by the hardening's
pins, and a guard on `window.fetch` is another platform function.

THE SCOPE, read from what the CALL names (the guard's own rule): the
request's URL (a string, a `URL` or a `Request`'s `url`), resolved
against the document's base URL; in scope when its protocol is `http:`
or `https:`, its origin is the document's, and its pathname ends in
`/data/attachments/<one segment>` (the `?attachment` query is not
required). Every attachment type and every road ride that one path shape:
the row's download, the modal's download and open-external, the preview,
the trace loader. Out of scope by construction: a `data:` URL (the
single-file report; the export served from `file:`), another origin, the
synthesized data files, the vendored chunks.

THE RULE: the native fetch runs first; an answer that is `ok` is returned
untouched (its body is never read by the guard). An answer that is NOT
`ok` on the scoped path is refused, whatever its status: an error body
never becomes the attachment's file. The guard reads the envelope
(`response.json()`; a body that is not JSON reads as none), tells the
notice by an event, and throws its marked rejection. THE MARK is a flag
property on a fresh `Error` per refusal; the `unhandledrejection`
listener prevents the default for that mark alone and for nothing else
(a vendored error of another kind stays the browser's own report).

THE EVENT: `document.dispatchEvent(new CustomEvent('tor:attachment-refused',
{ detail }))` with `unavailable` (true when the envelope's `error` is
`report-attachment-unavailable`: the one answer the mount's attachment
door gives for a blob that is gone AND for a store that errored,
`server.serveAttachmentMissing`; the guard cannot tell them apart),
`status` and the attachment's file name (the path's last segment). The
name is pinned in BOTH scripts (`TestShellAttachmentFetchGuard` reads it
in the guard's body, the notice pin in D7's): a name that drifts between
them is a refusal nobody announces (MF9).

THE MARKER: the script's body carries `tor-attachment-fetch-guard` and
carries neither `window.open` with the host (D6's predicate finds the
open guard alone), nor `tor-trace-notice` (D7's finds the notice alone),
nor `</script>`. The mirror strips it by its marker, REQUIRED PRESENT.

A REJECTION THE VIEWER'S OWN CODE HANDLES is unchanged by the guard: a
`data:` URL, a network failure and an abort propagate as before.

## 3. D7 extended: the refused state

THE NOTICE IS THE SAME `<dialog>` (its id and test id keep their names: a
rename churns every standing pin for a word). It gains ONE state,
`is-refused`, and a variant of it, `is-refused is-refused-failed`:

| the state | the title shown | the text shown | hidden |
|---|---|---|---|
| `is-refused` (the storage's not-found envelope: a file removed, or a storage that did not answer) | refused-title | refused-text | the standing, missed and failed copies; the command; the primary |
| `is-refused is-refused-failed` (any other answer that is not ok) | failed-title | failed-text | the standing, missed and refused copies; the command; the primary |

Four spans join the markup (`data-notice-copy="refused-title"`,
`refused-text`, `failed-title`, `failed-text`); both copies are static
text, so the Go wording law reads them as it reads the standing two.
`aria-describedby` names the text alone; Close is the one control and
holds the focus at the show (the platform's focusing steps skip the
hidden primary). No `--tor-*` token is added: the state's rules are
selectors over the standing declarations, and the token sync pin reads
the style as before.

THE ENTRY: the notice's script listens for `tor:attachment-refused` on
the document and opens the refused state through the standing machinery:
the trigger memo (the capture-phase click record) names the element to
return the focus to, the `cancel`/Close/backdrop closes and the exit are
the standing ones. WHAT IT DOES NOT DO: no vendored overlay is hidden and
none is clicked at the close (there is no blocked dialog); the viewer's
attachment modal, when the refusal rose inside it, stays as the viewer
left it. A refusal that arrives while the notice is open or closing
shows nothing again (the page is inert under a modal dialog; the reader
has the message).

THE FOCUS RETURN is to the element the refused action was pressed on:
the row's download button, the modal's download button, the row's expand
button (the preview's refusal), or, on the notice's own primary road,
the row's download button that D7's script clicked for the reader (a
programmatic `click()` dispatches through the document, and the memo
records it). The standing fallbacks stand (the element focused at the
show; a disconnected element returns nothing).

## 4. The copy (verbatim; the wording law pins it)

- refused-title: "This attachment is not available right now"
- refused-text: "The instance's storage did not give this attachment's
  file: it was removed, or the storage did not answer. Nothing was saved.
  Reload the page and try again; if the file was removed, the report shows
  it as not found after a reload (the browser keeps a finished test run's
  data for five minutes). To get it back, upload it again, or ask the test
  run's owner to."
- failed-title: "This attachment could not be loaded"
- failed-text: "Nothing was saved. Try again; if it still fails, ask the
  test run's owner to."

THE LAWS: sentence case; no em dash; "test run" is the vocabulary's; the
viewer's words are echoed where they exist (its missed row's tooltip
reads "Attachment not found", so the text says "not found", never
"missed"); errors say what happened and what to do next. The copy never
reads popup, retry, blocked or allow (the standing banned list holds on
the whole `<dialog>`). WHY "removed, or the storage did not answer": the
server gives the one `report-attachment-unavailable` envelope for a file
that is gone and for a store that errored alike
(`Synthesizer.AttachmentLive` returns not-found on any read error), so
the guard cannot tell them apart and a copy saying "gone" would lie
through an outage (the proposal's ruling 13; the server's distinction is
queued, not this change's): the title says "not available right now" and
the row's change is conditional ("if the file was removed"). WHY "after
a reload", never "within a few minutes": the open page never changes by
itself (§5: the viewer fetches a result's data once), so the copy names
the reload and promises no change of its own; and the report's row
follows the DATA files, which a finished run serves `private,
max-age=300` (`server.serveSynthesized`): the browser may answer the next
reload from its cache for up to five minutes (the copy's parenthetical),
and a live run turns at once. The sentence is true for a finished and for
a live run alike. WHY these two ways out: the repair door is
the lone re-send of the attachment's own bytes through the ingest (the
`ingest` letter "Lone re-send of linked attachment bytes is a blob-plane
noop"), which the uploader or the owner can make; the docs guide names
the road for whoever can. WHY the sibling and not the missed copy: the
standing missed copy is the trace action's, for a row the data already
marks missed, and its cause ("pruned by retention") is the queued copy
item's (Q2 of `fix-trace-missed-journey-under-trust`); this state is
another trigger (the answer itself) and any type.

## 5. The flag: nothing server-side moves

The refused read IS a read through the server's store: `serveAttachment`
to `Synthesizer.AttachmentLive` to `blobstore.Reader`, whose not-found
flags the ledger's row before the 404 leaves (`storage` "A
registered-but-absent blob is flagged, never probed for"). The guard
changes no server byte, no route, no envelope, no CSP; the API lists the
attachment `missed: true` on the next read (`reports.store.attStamp`
folds the run's flagged set). The open page's rows do not change by
themselves (the viewer fetches a result's data once); the window on
screen ends at the page's next fetch of the data (§4).

## 6. Parity's ruling (D8's why)

The oracle's download reads no status and saves a 404's body as the
attachment's file under a vanished object: a harm the vendored report
itself has wherever its data outlives its storage. Testorama's storage
can outlive its data (the lazy law: an object removed behind the
ledger's back stays listed until a read or the sweep), so the harm is
reachable here by a reader's ordinary press. The ruling: the shell
refuses the vendored path on an error answer and says what happened in
Testorama's own words, as D6 and D7 rule the popup. A recorded
difference, never silent drift (hard rule 6).

## 7. The acceptance (A4: behaviour, never mechanics)

THE FIXTURE `journey-trace#4` (the window's), in the file's project,
idempotent by ref: ONE failed result (`trace/window`) carrying TWO
attachments whose bytes are the fixture's OWN (the store is
content-addressed per org: a byte-identical attachment would be #2's
blob, and a prune or a repair of one would be the other's): the padded
trace-typed zip and a padded `text/plain` (`console.log`), each at or
above the pack ceiling (a standalone blob object, the file a prune can
move; the size pinned against the knob as the missed fixture's is).

THE STAGING is the missed fixture's, over two attachments, through the
public doors, each step read back (the make and the prune before the
listing's first read; on a kept world the lone re-send of each flagged
attachment, the prune of each stored one; the staged state read back
for both: the store holds no file and the API lists each not missed). A
sibling helper beside `stageRemovedTraceFixture`, which stays as it is
(the two standing cells' staging is the landed law's pin): a new
fixture, never #2 extended (its shape check on a kept world would red
the standing cells until `just journey-clean`).

THE CELLS (`web/tests/journey/awesome-trace-opener.e2e.ts`):

1. `attachment-download-refused`: the window on screen (the mount opened
   BEFORE any flag: both rows present, both downloads enabled); the text
   row's download pressed: NO `download` event, the notice in its refused
   state (named by the refused title, described by the text alone, the
   other three copies, the command and the primary hidden, Close
   focused, one alertdialog in the tree, axe clean, no vendored overlay),
   Close returns the focus to the same download button; the guard's list
   read by name (exactly the one 404 line of the refused read, no
   PAGEERROR); the API lists the text attachment missed and the trace
   still not; the trace road through the notice's own primary (the
   standing copy, "Download trace", no file, the notice again in its
   refused state, Escape returns the focus to the row's download, the
   API lists the trace missed, the guard's second 404 line); the failed
   copy by a routed 500 on the same URL (the failed title and text, the
   refused copy hidden, the guard's 500 line); the end: no download ever,
   nothing left the instance.
2. `attachment-refused-in-modal`: the text row's expand opens the
   viewer's own attachment modal and its preview's read is refused: the
   notice above the modal, the overlay with no inline style; Close: the
   modal stays with its own "Failed to load attachment" state, the focus
   on the expand button; the modal's own download pressed: the notice
   again, Close, the modal stays, the focus on that download button;
   the third refusal closed by Escape: the notice AND the vendored modal
   close together (the modal's own document key listener answers the
   same key) and the scroll lock is released; three 404 lines by name,
   no download; the API lists the text attachment missed.
3. `attachment-guard-scope`: script-made calls through the mount's
   `window.fetch`, inside the window: the removed attachment's URL
   WITHOUT the query (refused: the notice, a 404 line by name); a `data:`
   URL (out of scope, and the served mount's CSP, `connect-src 'self'`,
   refuses it before any answer: a rejected promise the cell's script
   catches, no notice, no line in the guard's list); the mount's
   nonexistent data file and a path with a segment after the file (pass
   with their own 404, no notice; two 404 lines by name).

THE GUARD READ IS THE CELLS' OWN (`journey-battery`, the delta): the
`fetchFailures` fixture's live list, asserted equal to the designed
lines and nothing else; `clean` is never called in these cells, and
no `DESIGNED_PROBES` entry is added (the helper's exemptions are the
product's standing contracts, never one cell's staged condition).

THE UNIT PINS (Go, `internal/reports`, `internal/server`,
`internal/offline`; the implementer names them):

- P24a the guard's script: present exactly once by its marker, nonce'd
  where the shell carries one and bare in the export, after the notice's
  script and before the bundle's tag, on both shapes; its law strings
  (`window.fetch`, `data/attachments/`, `.ok`,
  `report-attachment-unavailable`, `tor:attachment-refused`,
  `unhandledrejection`, `preventDefault`, `location.origin`); naming
  neither `window.open` with the host, nor `tor-trace-notice`, nor
  `</script>`; the notice's script carries the event's name too.
- P24b the mirror strips D8 by its marker, REQUIRED PRESENT.
- P24c the wording law reads the four new strings verbatim and the
  standing four unchanged; the banned list finds nothing in the
  `<dialog>`'s markup.
- P24d the nonce count six and the script tags seven in the served
  shell; the export's script order and count.

THE MUTANTS, each with the pin that reds:

| # | the mutant | reds |
|---|---|---|
| MF1 | the guard's script dropped from the shell | cell 1: the file is saved (`<hash>.log` recorded); P24a, P24b |
| MF2 | the scope narrowed to the trace's road (keyed on `.zip`, or raised only when the notice armed the download) | cell 1's text road: the file is saved |
| MF3 | the refused copy edited, or the standing or missed copy shown for a refusal | cell 1's wording legs; P24c |
| MF4 | the guard resolves a marked response instead of rejecting | cell 1: the file is saved (or, with an erroring body, a PAGEERROR line: P25) |
| MF5 | the shell's consumption removed (no `preventDefault` on the mark) | cell 1 and 2: the guard's list carries a PAGEERROR line (measured B) |
| MF6 | the refused show hides or closes the vendored attachment modal | cell 2: the overlay styled or gone |
| MF7 | the guard placed after the bundle | P24a (a browser may stay green: the bundle reads `globalThis.fetch` at call time) |
| MF8 | the reader's not-found flag removed (`blobstore.Reader`) | cell 1: the API still lists the attachment present (the reviewers', by mutation; the landed unit pins hold it) |
| MF9 | the event's name drifting between the two scripts | P24a's coupling leg; cell 1: no notice |
| MF10 | the failed copy never shown (every refusal in the refused copy) | cell 1's routed leg |
| MF11 | the scope keyed on the `?attachment` query, or on a substring of the pathname | cell 3: the query-less URL passes; the longer path is refused |

## 8. The evidence the UI review reads (A18's full form)

THE PAIR by ONE committed recipe: the cells' own clips under
`TRACE_NOTICE_PAIRS_DIR` (the standing precedent: one capture, two
copies, the log naming each sha256). BEFORE (alpha.7, the base): the rows
before the flag (the standing `clipRowBeforeTheFlag`'s shape over #4's
rows), the press, and the harm's
record in the log: the `download` event's file name and the saved
bytes' sha256, equal to the envelope's (the base's cell reds at its
first assertion; the record is written before it). AFTER (the tip): the
notice in its refused state at 1440 light and at 390, and at 1440 dark
(the surface's law; the refused text is a new pair on it), the modal
under the notice (cell 2), axe on the notice, and the computed pairs
(the standing table's slots: title and text on the surface, 16.46:1
light and 12.24:1 dark; re-read, never assumed). The idle mount stays
pixel-identical (the dialog closed renders nothing: the standing sixteen
pairs' law).

## 9. The zone

`internal/reports/shell.go` (the guard's constant and its write, the
shell comment's eighth deviation, `ShellOptions.Nonce`'s count), the
notice's style, dialog and script in the same file (the refused state);
`internal/reports/shell_mirror_test.go` (D8's strip), `internal/reports/shell_trace_notice_test.go` (the wording pin's four strings; its parts and hooks pins untouched) and the new pin file beside them;
`internal/server/it_reports_test.go` and `internal/offline/export_test.go`
(the counts); `internal/server/routes_reports.go` (`serveShell`'s
comment: "five" to six; the comment alone); `web/tests/journey/
awesome-trace-opener.e2e.ts` (the fixture, the staging helper, the three
cells, the header's fixture note and mutants list);
`internal/reports/vendor/awesome/VENDORED.md` (D8, D3's count, the
re-vendor recipe's "eight deviations"); `docs-site/docs/guides/
testruns.md` (the sentence). OUT: `openGuardBody` and its comment (byte
for byte), the CSP, the vendored bytes, `web/src` (an empty diff),
`brand.css`, `tokens.css`, the server's attachment doors and envelopes,
the standing cells' bodies (their assertions may gain nothing; the
staging helper they share is untouched).

## 10. The laws: met, or waived with the reason

The notice's standing reading (the `add-trace-blocked-notice` design,
§7) holds for the new state: it changes no value, adds selectors over
the same declarations, and the mount has no `ui/` primitive. The copy
laws bind by hard rule 8 and are met (§4). The guard is D6's class: a
wrapper on a platform function, read at call time, written before the
bundle, nonce'd, mirror-stripped by its marker. L19 (nothing in the URL)
and L20 (no inventory change) hold. A NEW RULING of this design: the
guard's scope is the PATH SHAPE and the document's origin, never a list
of roads (a re-vendor that adds a road is covered by construction); its
acceptance is the standing hook pin for `attachment-download-button`
(already one of its four) and the cell's own locator for
`attachment-expand-button` (the cell's hook, not the notice's: the bundle
spells its attribute `data-testId`, which the pin's exact
`"data-testid":"…"` search cannot carry, and the browser lowercases in
the DOM, which is why the cell finds it); the standing hook pin stays at
four.
